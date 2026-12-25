package orchestrator

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/kandev/kandev/internal/orchestrator/executor"
	"github.com/kandev/kandev/internal/orchestrator/messagequeue"
	"github.com/kandev/kandev/internal/task/models"
	wfmodels "github.com/kandev/kandev/internal/workflow/models"
)

func (f *quotaResumeFixture) queue(t *testing.T, content, queuedBy string, autoRun bool) {
	t.Helper()
	ctx := context.Background()
	_, err := f.svc.messageQueue.QueueMessage(ctx, "s1", "t1", content, "", queuedBy, false, nil)
	require.NoError(t, err)
	identity, err := f.svc.messageQueue.ResolveSessionIdentity(ctx, "t1", "s1")
	require.NoError(t, err)
	require.NoError(t, f.svc.messageQueue.SetAutoRunForSession(ctx, identity, autoRun))
}

func TestQuotaResumeDispatchSendsOneMessageInSameConversation(t *testing.T) {
	f := newQuotaResumeFixture(t)
	f.svc.rememberTurnPrompt("s1", "the interrupted request", "", false, nil)
	record := f.waiting(t)

	f.tick(record.ResumeAt.Add(-time.Second))
	require.Empty(t, f.prompts(), "nothing is sent before the resume time")

	f.tick(record.ResumeAt)
	f.tick(record.ResumeAt.Add(time.Hour))
	require.Equal(t, []string{quotaResumePrompt}, f.prompts())
	require.Equal(t, "execution-1", f.mgr.capturedPromptCalls[0].ExecutionID)
	require.Empty(t, f.mgr.stopAgentWithReasonArgs)
	require.Equal(t, models.QuotaResumeResumed, f.record(t).State)
	require.NotEqual(t, models.QuotaResumeWaiting, f.shown(t).State, "clients stop showing the wait")
	require.Len(t, f.messages.userMessages, 1)
	require.Equal(t, quotaResumePrompt, f.messages.userMessages[0].content)
	require.Equal(t, record.ID, f.messages.userMessages[0].metadata[quotaResumeMetadataID])
}

func TestQuotaResumeDispatchRestoresLostRuntime(t *testing.T) {
	f := newQuotaResumeFixture(t)
	record := f.waiting(t)
	f.loseRuntime(t)
	var launched *executor.LaunchAgentRequest
	launch := f.mgr.launchAgentFunc
	f.mgr.launchAgentFunc = func(ctx context.Context, req *executor.LaunchAgentRequest) (*executor.LaunchAgentResponse, error) {
		launched = req
		f.mgr.currentPromptExecutionID = "replacement-1"
		return launch(ctx, req)
	}

	f.tick(record.ResumeAt)
	require.NotNil(t, launched)
	require.Equal(t, "provider-session", launched.ACPSessionID)
	require.Equal(t, []string{quotaResumePrompt}, f.prompts())
	require.Equal(t, models.QuotaResumeResumed, f.record(t).State)
}

func (f *quotaResumeFixture) loseRuntime(t *testing.T) {
	t.Helper()
	require.NoError(t, f.svc.repo.DeleteExecutorRunningBySessionID(context.Background(), "s1"))
	f.mgr.isAgentRunning = false
}

func TestQuotaResumeDispatchStopsAfterFailedAttempts(t *testing.T) {
	f := newQuotaResumeFixture(t)
	record := f.waiting(t)
	f.loseRuntime(t)
	f.mgr.launchAgentFunc = func(context.Context, *executor.LaunchAgentRequest) (*executor.LaunchAgentResponse, error) {
		return nil, errors.New("the worktree is gone")
	}
	at := record.ResumeAt
	for attempt := 1; attempt < quotaResumeMaxAttempts; attempt++ {
		f.tick(at)
		current := f.record(t)
		require.Equal(t, models.QuotaResumeWaiting, current.State)
		require.Equal(t, attempt, current.Attempts)
		require.Equal(t, models.TaskSessionStateWaitingForInput, f.session(t).State, "the user can still write")
		require.Equal(t, at.Add(quotaResumeRetryDelay), current.ResumeAt)
		at = current.ResumeAt
	}
	f.tick(at)
	require.Equal(t, models.QuotaResumeStopped, f.record(t).State)
	require.Equal(t, models.QuotaResumeReasonNotResumed, f.record(t).Reason)
	require.False(t, f.scheduled())
	require.Empty(t, f.prompts())
	require.Empty(t, f.messages.userMessages)
}

func TestQuotaResumeDispatchUnknownDeliveryIsNotRepeated(t *testing.T) {
	f := newQuotaResumeFixture(t)
	record := f.waiting(t)
	f.mgr.promptErr = errors.New("connection reset by peer")

	f.tick(record.ResumeAt)
	require.Len(t, f.prompts(), 1)
	require.Equal(t, models.QuotaResumeStopped, f.record(t).State)
	require.Equal(t, models.QuotaResumeReasonDeliveryUnknown, f.record(t).Reason)
	f.tick(record.ResumeAt.Add(time.Hour))
	require.Len(t, f.prompts(), 1)
}

func TestQuotaResumeDispatchRepeatedLimit(t *testing.T) {
	f := newQuotaResumeFixture(t)
	first := f.waiting(t)
	f.tick(first.ResumeAt)
	require.Len(t, f.prompts(), 1)

	later := f.now.Add(5 * time.Hour)
	f.failWithQuota(&later)
	second := f.record(t)
	require.Equal(t, models.QuotaResumeWaiting, second.State)
	require.Equal(t, later, second.ResetAt)
	require.NotEqual(t, first.ID, second.ID)

	f.tick(second.ResumeAt)
	require.Len(t, f.prompts(), 2)
	f.failWithQuota(nil)
	stopped := f.record(t)
	require.Equal(t, models.QuotaResumeStopped, stopped.State)
	require.Equal(t, models.QuotaResumeReasonNoNewResetTime, stopped.Reason)
	f.tick(f.now.Add(48 * time.Hour))
	require.Len(t, f.prompts(), 2, "a limit without a new time never retries")
}

func TestQuotaResumeDispatchYieldsWhileBusy(t *testing.T) {
	f := newQuotaResumeFixture(t)
	record := f.waiting(t)
	f.svc.setSessionResetInProgress("s1", true)
	f.tick(record.ResumeAt)
	require.Empty(t, f.prompts())
	require.Equal(t, record, *f.record(t), "a busy session does not use up an attempt")

	f.svc.setSessionResetInProgress("s1", false)
	f.tick(record.ResumeAt.Add(quotaResumeRetryDelay))
	require.Equal(t, []string{quotaResumePrompt}, f.prompts())
}

func TestQuotaResumeDispatchStartsSessionsApart(t *testing.T) {
	svc := &Service{}
	at := quotaResumeTestStart
	svc.scheduleQuotaResume("second", at.Add(time.Second))
	svc.scheduleQuotaResume("first", at)
	svc.scheduleQuotaResume("not-due", at.Add(time.Hour))

	for _, want := range []string{"first", "second", ""} {
		sessionID, ok := svc.takeDueQuotaResume(at.Add(time.Minute))
		require.Equal(t, want != "", ok)
		require.Equal(t, want, sessionID)
	}
}

func TestQuotaResumeQueue(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name, queuedBy string
		autoRun        bool
		want           string
	}{
		{"user message goes first", messagequeue.QueuedByUser, true, "the queued request"},
		{"parked queue stays parked", messagequeue.QueuedByUser, false, quotaResumePrompt},
		{"entry of Kandev follows", messagequeue.QueuedByWorkflow, true, quotaResumePrompt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newQuotaResumeFixture(t)
			f.addStep()
			f.queue(t, "the queued request", tc.queuedBy, tc.autoRun)
			record := f.waiting(t)

			require.False(t, f.svc.drainQueuedMessageForPromptableSession(ctx, "s1"))
			identity, err := f.svc.messageQueue.ResolveSessionIdentity(ctx, "t1", "s1")
			require.NoError(t, err)
			dispatched, err := f.svc.drainQueuedMessageForPromptableSessionForIdentity(ctx, identity)
			require.NoError(t, err)
			require.False(t, dispatched)
			require.Empty(t, f.prompts(), "queued messages wait for the reset")

			f.tick(record.ResumeAt)
			require.Eventually(t, func() bool { return len(f.prompts()) == 1 }, 5*time.Second, 10*time.Millisecond)
			require.Contains(t, f.prompts()[0], tc.want)
			require.Equal(t, models.QuotaResumeResumed, f.record(t).State)
		})
	}
}

func TestQuotaResumeCancelReleasesQueue(t *testing.T) {
	ctx := context.Background()
	f := newQuotaResumeFixture(t)
	f.addStep()
	f.queue(t, "the queued request", messagequeue.QueuedByUser, true)
	record := f.waiting(t)

	f.svc.drainIdleQueues(ctx)
	require.Empty(t, f.prompts(), "the sweep respects the wait")

	require.NoError(t, f.svc.CancelQuotaResume(ctx, "s1", record.ID))
	require.Empty(t, f.prompts(), "a cancel does not run the queue")

	// The sweep during the wait counts as an attempt and delays the next one.
	f.svc.idleQueueDrain = idleQueueDrainBackoff{}
	f.svc.drainIdleQueues(ctx)
	require.Eventually(t, func() bool { return len(f.prompts()) == 1 }, 5*time.Second, 10*time.Millisecond)
	require.Contains(t, f.prompts()[0], "the queued request")
	f.tick(record.ResumeAt)
	require.Len(t, f.prompts(), 1, "no resume message follows")
}

func (f *quotaResumeFixture) addStep() {
	f.svc.workflowStepGetter.(*mockStepGetter).steps["step1"] = &wfmodels.WorkflowStep{
		ID: "step1", WorkflowID: "wf1", Name: "Work",
	}
}

func TestQuotaResumeQueueThatCannotRunCountsAsAttempt(t *testing.T) {
	f := newQuotaResumeFixture(t)
	f.addStep()
	f.queue(t, "the queued request", messagequeue.QueuedByUser, true)
	record := f.waiting(t)

	f.svc.steerInFlight.Store("s1", struct{}{})
	f.tick(record.ResumeAt)
	require.Empty(t, f.prompts())
	require.Equal(t, models.QuotaResumeWaiting, f.record(t).State)
	require.Equal(t, 1, f.record(t).Attempts)
	require.Equal(t, 1, f.svc.messageQueue.GetStatus(context.Background(), "s1").Count)

	f.svc.steerInFlight.Delete("s1")
	f.tick(f.record(t).ResumeAt)
	require.Eventually(t, func() bool { return len(f.prompts()) == 1 }, 5*time.Second, 10*time.Millisecond)
	require.Contains(t, f.prompts()[0], "the queued request")
}

func TestQuotaResumeQueueHoldsCIAutomation(t *testing.T) {
	f := newQuotaResumeFixture(t)
	f.addStep()
	record := f.waiting(t)

	result, err := f.svc.dispatchCIAutomationPrompt(context.Background(), f.session(t), ciAutomationDispatchParams{
		ChatPrompt: "fix the failing check", CoalesceKey: "ci", AllowNewRound: true,
	})
	require.NoError(t, err)
	require.Equal(t, ciAutomationDispatchQueuedInsert, result.kind)
	require.Empty(t, f.prompts())
	require.Equal(t, record, *f.record(t), "the wait goes on")
}
