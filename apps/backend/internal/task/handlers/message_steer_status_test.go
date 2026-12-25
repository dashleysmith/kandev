package handlers

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/kandev/kandev/internal/agentctl/types/streams"
	"github.com/kandev/kandev/internal/common/logger"
	"github.com/kandev/kandev/internal/orchestrator"
	"github.com/kandev/kandev/internal/orchestrator/messagequeue"
	"github.com/kandev/kandev/internal/task/models"
	"github.com/kandev/kandev/internal/task/service"
	v1 "github.com/kandev/kandev/pkg/api/v1"
	"github.com/stretchr/testify/require"
)

type scriptedSteerOrchestrator struct {
	*steerCapacityOrchestrator
	result  *orchestrator.PromptResult
	err     error
	steerID string
	// stopID is the observed Stop that the last call may end.
	stopID string
}

func (o *scriptedSteerOrchestrator) SteerTask(
	ctx context.Context, _, _, _, _ string, _ bool, _ []v1.MessageAttachment,
) (*orchestrator.PromptResult, error) {
	o.steerID, o.stopID = streams.SteerID(ctx), messagequeue.ResumeStopIDFromContext(ctx)
	return o.result, o.err
}

func (o *scriptedSteerOrchestrator) QueueComposerPrompt(
	ctx context.Context, taskID, sessionID, prompt, model string, planMode bool,
	attachments []v1.MessageAttachment, metadata map[string]interface{}, recorded bool, resume orchestrator.UserQueueResume,
) error {
	o.stopID = resume.StopID
	return o.QueueUserPrompt(ctx, taskID, sessionID, prompt, model, planMode, attachments, metadata, recorded)
}

func newSteerStatusFixture(t *testing.T, orch *scriptedSteerOrchestrator) (*MessageHandlers, *messageAddSwitchRepo) {
	t.Helper()
	now := time.Now().UTC()
	repo := &messageAddSwitchRepo{
		tasks: map[string]*models.Task{"t1": {ID: "t1", State: v1.TaskStateInProgress, UpdatedAt: now}},
		sessions: map[string]*models.TaskSession{
			"s1": {ID: "s1", TaskID: "t1", State: models.TaskSessionStateRunning, UpdatedAt: now},
		},
		primaryID: "s1",
		idempotentMessage: &models.Message{
			ID: "message-1", TaskSessionID: "s1", TaskID: "t1", AuthorType: models.MessageAuthorUser, Content: "steer this",
		},
	}
	log, err := logger.NewLogger(logger.LoggingConfig{Level: "error", Format: "json"})
	require.NoError(t, err)
	svc := service.NewService(service.Repos{
		Workspaces: repo, Tasks: repo, TaskRepos: repo, Workflows: repo, Messages: repo, Turns: repo,
		Sessions: repo, GitSnapshots: repo, RepoEntities: repo, Executors: repo, Environments: repo,
		TaskEnvironments: repo, Reviews: repo,
	}, nil, log, service.RepositoryDiscoveryConfig{})
	orch.steerCapacityOrchestrator = &steerCapacityOrchestrator{
		switchingTurnStartOrchestrator: &switchingTurnStartOrchestrator{repo: repo},
		promptError:                    fmt.Errorf("%w, please wait for completion", orchestrator.ErrAgentPromptInProgress),
	}
	return NewMessageHandlers(svc, orch, log), repo
}

// The message says what Kandev knows about it, and a message that may have
// arrived is never sent or queued again.
func TestForwardMessageAsSteer_RecordsWhatIsKnown(t *testing.T) {
	for name, tc := range map[string]struct {
		result     *orchestrator.PromptResult
		err        error
		wantStatus any
		wantErrors int
	}{
		"handed over": {
			result: &orchestrator.PromptResult{StopReason: "dispatched"}, wantStatus: "sent",
		},
		"queued behind pending work": {result: &orchestrator.PromptResult{StopReason: "steer_queued"}},
		"no answer": {
			err: fmt.Errorf("steer request failed: %w", streams.ErrSteerUncertain), wantStatus: "uncertain",
		},
		"refused": {err: errors.New("attachment is not readable"), wantStatus: "not_delivered", wantErrors: 1},
	} {
		t.Run(name, func(t *testing.T) {
			orch := &scriptedSteerOrchestrator{result: tc.result, err: tc.err}
			h, repo := newSteerStatusFixture(t, orch)

			h.forwardMessageAsSteer(t.Context(), "t1", "s1", "steer this", "", false, nil, "message-1", orchestrator.UserQueueResume{StopID: "stop-1"})

			require.Equal(t, "message-1", orch.steerID)
			require.Equal(t, "stop-1", orch.stopID)
			require.Equal(t, tc.wantStatus, repo.idempotentMessage.Metadata[models.MessageMetaKeySteerStatus])
			require.Equal(t, tc.wantErrors, repo.messageCount())
			require.Zero(t, orch.promptCalls)
			require.Zero(t, orch.queueCalls)
		})
	}
}

// The turn can end between the steer and the ordinary prompt that replaces it.
// While the session still counts as running, the message waits in the queue.
func TestForwardMessageAsSteer_QueuesOnceWhileTheTurnStillCloses(t *testing.T) {
	orch := &scriptedSteerOrchestrator{err: orchestrator.ErrSteerNotEligible}
	h, repo := newSteerStatusFixture(t, orch)

	h.forwardMessageAsSteer(t.Context(), "t1", "s1", "steer this", "", false, nil, "message-1", orchestrator.UserQueueResume{StopID: "stop-1"})

	require.Equal(t, 1, orch.promptCalls)
	require.Equal(t, 1, orch.queueCalls)
	require.True(t, orch.queuedUserRecorded)
	require.Equal(t, "stop-1", orch.stopID)
	require.Equal(t, "message-1", orch.queuedMetadata[messagequeue.MetadataDurableTranscriptMessageID])
	require.NotContains(t, repo.idempotentMessage.Metadata, models.MessageMetaKeySteerStatus)
	require.Zero(t, repo.messageCount(), "a queued message is not a failure")
}
