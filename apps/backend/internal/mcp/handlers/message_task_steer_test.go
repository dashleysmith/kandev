package handlers

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kandev/kandev/internal/orchestrator"
	"github.com/kandev/kandev/internal/orchestrator/messagequeue"
	"github.com/kandev/kandev/internal/task/models"
	ws "github.com/kandev/kandev/pkg/websocket"
)

// steeringOrchestrator answers a steer with a fixed status.
type steeringOrchestrator struct {
	*fakeOrchestrator
	status models.MessageSteerStatus
	steers int
}

func (o *steeringOrchestrator) QueueAndSteerForPeerMessage(
	_ context.Context, identity messagequeue.QueueSessionIdentity, prompt string, metadata map[string]interface{},
) (*orchestrator.SteeredMessage, error) {
	o.steers++
	return &orchestrator.SteeredMessage{
		Entry: &messagequeue.QueuedMessage{
			ID: "entry-1", SessionID: identity.SessionID, Content: prompt, Metadata: metadata,
		},
		Status: o.status, MessageID: "message-1",
	}, nil
}

// TestHandleMessageTask_Steer pins what a sender is told. It never hears that
// the agent took the message in, because at that point nobody knows.
func TestHandleMessageTask_Steer(t *testing.T) {
	for name, tc := range map[string]struct {
		status      models.MessageSteerStatus
		wantStatus  string
		wantError   string
		failureCode string
	}{
		"sent":          {status: models.MessageSteerStatusSent, wantStatus: "sent"},
		"kept in queue": {wantStatus: "queued"},
		"unconfirmed": {
			status: models.MessageSteerStatusUncertain, wantError: "do not send it again",
			failureCode: models.SendOperationFailureOutcomeUnknown,
		},
		"not delivered": {
			status: models.MessageSteerStatusNotDelivered, wantError: "could not be delivered",
			failureCode: models.SendOperationFailureDispatchRejected,
		},
	} {
		t.Run(name, func(t *testing.T) {
			svc, repo := newTestTaskService(t)
			// Any sender may ask, not only the parent.
			sender, target, _ := seedTaskWithSession(t, svc, repo, models.TaskSessionStateRunning)
			h, fake := newMessageTaskHandler(t, svc, repo)
			h.SetSendOperationStore(repo)
			steering := &steeringOrchestrator{fakeOrchestrator: fake, status: tc.status}
			h.sessionLauncher = steering

			payload := senderPayloadWithMode(target.ID, "use the other branch", sender.ID, "steer")
			payload["operation_id"] = "steer-1"
			resp, err := h.handleMessageTask(
				sendOperationTestContext(sender.ID, "sender-sess-1"),
				makeWSMessage(t, ws.ActionMCPMessageTask, payload),
			)
			require.NoError(t, err)
			assert.Equal(t, 1, steering.steers)
			assert.Empty(t, fake.interruptCalls)

			if tc.wantError == "" {
				var got map[string]interface{}
				require.NoError(t, json.Unmarshal(resp.Payload, &got))
				assert.Equal(t, tc.wantStatus, got["status"])
				return
			}
			require.Equal(t, ws.MessageTypeError, resp.Type)
			assert.Contains(t, string(resp.Payload), tc.wantError)
			operation, err := repo.GetSendOperation(t.Context(), sender.ID, "sender-sess-1", "steer-1")
			require.NoError(t, err)
			assert.Equal(t, tc.failureCode, operation.FailureCode)
			assert.Equal(t, "message-1", operation.MessageID)
		})
	}
}

// TestHandleMessageTask_SteerWithoutRunningTurnPrompts covers an idle target:
// there is no turn to reach, so the message starts one.
func TestHandleMessageTask_SteerWithoutRunningTurnPrompts(t *testing.T) {
	svc, repo := newTestTaskService(t)
	sender, target, _ := seedTaskWithSession(t, svc, repo, models.TaskSessionStateIdle)
	h, fake := newMessageTaskHandler(t, svc, repo)
	steering := &steeringOrchestrator{fakeOrchestrator: fake}
	h.sessionLauncher = steering

	resp, err := h.handleMessageTask(t.Context(), makeWSMessage(t, ws.ActionMCPMessageTask,
		senderPayloadWithMode(target.ID, "carry on", sender.ID, "steer")))
	require.NoError(t, err)
	require.Equal(t, ws.MessageTypeResponse, resp.Type)
	assert.Zero(t, steering.steers)
	assert.Len(t, fake.promptCalls, 1)
}
