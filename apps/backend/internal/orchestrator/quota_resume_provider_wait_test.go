package orchestrator

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	agentruntime "github.com/kandev/kandev/internal/agent/runtime"
	dynamic "github.com/kandev/kandev/internal/agent/runtime/dynamic"
	"github.com/kandev/kandev/internal/agent/runtime/lifecycle"
	"github.com/kandev/kandev/internal/agent/runtime/routingerr"
	"github.com/kandev/kandev/internal/orchestrator/messagequeue"
	"github.com/kandev/kandev/internal/orchestrator/watcher"
	"github.com/kandev/kandev/internal/task/models"
)

var quotaResumeTestResource = dynamic.ResourceKey(dynamic.ScopeProfile, "profile-1")

// suspendedQuotaFixture is a quota fixture whose usage limit also suspends the
// provider resource of the profile, as the shared circuit does.
type suspendedQuotaFixture struct {
	*quotaResumeFixture
	resolver *agentruntime.ProfileExecutionResolver
	resetAt  time.Time
}

func newSuspendedQuotaFixture(t *testing.T) *suspendedQuotaFixture {
	t.Helper()
	f := &suspendedQuotaFixture{quotaResumeFixture: newQuotaResumeFixture(t)}
	f.addStep()
	// The circuit reads the clock of the machine.
	f.now = time.Now().UTC().Truncate(time.Second)
	f.resetAt = f.now.Add(time.Hour)
	f.resolver = newExplicitOnlyProfileExecutionResolver(t, "profile-1")
	f.svc.SetProfileExecutionResolver(f.resolver)
	session := f.session(t)
	session.AgentExecutionID = "execution-1"
	require.NoError(t, f.svc.repo.UpdateTaskSession(context.Background(), session))
	require.NoError(t, f.svc.repo.UpsertExecutorRunning(context.Background(), &models.ExecutorRunning{
		ID: "runtime-original", TaskID: "t1", SessionID: "s1", AgentExecutionID: "execution-1",
		ResumeToken: "provider-session", Resumable: true, Status: "ready",
		Metadata: map[string]interface{}{lifecycle.MetadataKeyResourceCircuitIdentity: map[string]interface{}{
			"execution_id": "execution-1", "profile_id": "profile-1", "key": quotaResumeTestResource,
		}},
	}))
	return f
}

// reachLimit opens the shared circuit, as a session on the same account does,
// and stops the turn of this session at the same limit.
func (f *suspendedQuotaFixture) reachLimit(t *testing.T) models.QuotaResumeRecord {
	t.Helper()
	f.resolver.RecordFixedProfileFailure(context.Background(), "profile-1", quotaResumeTestResource, &routingerr.Error{
		Code: routingerr.CodeQuotaLimited, Confidence: routingerr.ConfHigh, ResetHint: &f.resetAt,
	})
	f.fail(func(data *watcher.AgentEventData) {
		data.AgentProfileID = "profile-1"
		data.ProviderError.ResetAt = &f.resetAt
	})
	record := f.record(t)
	require.NotNil(t, record)
	require.Equal(t, models.QuotaResumeWaiting, record.State)
	return *record
}

// reset lets the provider suspension end and runs the sweep that follows.
func (f *suspendedQuotaFixture) reset() {
	f.resolver.SetEnabled(false)
	f.svc.resumeFixedProfileWaits(context.Background())
}

func (f *suspendedQuotaFixture) sent(t *testing.T, want string) {
	t.Helper()
	require.Eventually(t, func() bool { return len(f.prompts()) == 1 }, 5*time.Second, 10*time.Millisecond)
	require.Contains(t, f.prompts()[0], want)
}

func (f *suspendedQuotaFixture) endTurn(t *testing.T) {
	t.Helper()
	require.Eventually(t, func() bool { return !f.svc.isQueuedDispatchInFlight("s1") }, 5*time.Second, 10*time.Millisecond)
	f.svc.completeTurnForSession(context.Background(), "s1")
	require.NoError(t, f.svc.repo.UpdateTaskSessionState(
		context.Background(), "s1", models.TaskSessionStateWaitingForInput, ""))
}

func TestQuotaResumeWithProviderWaitSendsOneMessage(t *testing.T) {
	for _, tc := range []struct {
		name, queued string
		autoRun      bool
		want         string
		left         int
	}{
		{name: "empty queue", want: quotaResumePrompt},
		{name: "queued message", queued: "the queued request", autoRun: true, want: "the queued request"},
		{name: "parked queue", queued: "the queued request", want: quotaResumePrompt, left: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newSuspendedQuotaFixture(t)
			if tc.queued != "" {
				f.queue(t, tc.queued, messagequeue.QueuedByUser, tc.autoRun)
			}
			record := f.reachLimit(t)
			wait := fixedProfileWaitOf(f.session(t))
			require.NotNil(t, wait, "the provider wait carries the notice")
			require.Equal(t, record.ResetAt.Format(time.RFC3339), wait[waitResetAtKey])

			f.tick(record.ResumeAt)
			require.Empty(t, f.prompts(), "the provider is still suspended")
			require.Zero(t, f.record(t).Attempts, "waiting for the provider is not a failed attempt")

			f.reset()
			f.svc.drainQueuedMessageForPromptableSession(context.Background(), "s1")
			require.Nil(t, fixedProfileWaitOf(f.session(t)))
			require.Empty(t, f.prompts(), "the end of the provider wait sends nothing by itself")

			f.tick(record.ResumeAt.Add(quotaResumeRetryDelay))
			f.sent(t, tc.want)
			f.endTurn(t)
			f.svc.resumeFixedProfileWaits(context.Background())
			f.tick(record.ResumeAt.Add(time.Hour))
			require.Len(t, f.prompts(), 1)
			require.Equal(t, tc.left, f.svc.messageQueue.GetStatus(context.Background(), "s1").Count)
		})
	}
}

func TestQuotaResumeYieldsToMessageOfProviderWait(t *testing.T) {
	ctx := context.Background()
	f := newSuspendedQuotaFixture(t)
	record := f.reachLimit(t)

	require.NoError(t, f.svc.QueueUserPrompt(ctx, "t1", "s1", "do this instead", "", false, nil, nil, true))
	require.Nil(t, f.record(t), "the message replaces the automatic resume")
	require.NotNil(t, fixedProfileWaitOf(f.session(t)))
	require.Empty(t, f.prompts())

	f.reset()
	f.sent(t, "do this instead")
	f.endTurn(t)
	f.svc.scheduleQuotaResume("s1", record.ResumeAt)
	f.tick(record.ResumeAt)
	require.Len(t, f.prompts(), 1, "no resume message follows")
}

func TestQuotaResumeTryNow(t *testing.T) {
	ctx := context.Background()
	t.Run("sends the queued message and ends the wait", func(t *testing.T) {
		f := newSuspendedQuotaFixture(t)
		f.queue(t, "the queued request", messagequeue.QueuedByUser, true)
		record := f.reachLimit(t)

		_, err := f.svc.retryFixedProfileWait(ctx, "s1")
		require.NoError(t, err)
		f.sent(t, "the queued request")
		require.Eventually(t, func() bool { return f.record(t) == nil }, 5*time.Second, 10*time.Millisecond)
		f.endTurn(t)
		f.svc.scheduleQuotaResume("s1", record.ResumeAt)
		f.tick(record.ResumeAt)
		require.Len(t, f.prompts(), 1)
	})
	t.Run("keeps the wait when nothing is queued", func(t *testing.T) {
		f := newSuspendedQuotaFixture(t)
		record := f.reachLimit(t)

		_, err := f.svc.retryFixedProfileWait(ctx, "s1")
		require.NoError(t, err)
		require.Empty(t, f.prompts())
		require.Nil(t, fixedProfileWaitOf(f.session(t)))
		require.Equal(t, record, *f.record(t))

		f.reset()
		f.tick(record.ResumeAt)
		f.sent(t, quotaResumePrompt)
	})
}

func TestQuotaResumeNeverWakesStoppedSession(t *testing.T) {
	ctx := context.Background()
	hold := &models.WakeupHold{Revision: "stopped", State: models.WakeupHoldStateHeld}
	stop := func(t *testing.T, f *quotaResumeFixture) {
		t.Helper()
		require.NoError(t, f.svc.repo.SetSessionMetadataKey(ctx, "s1", models.SessionMetaKeyWakeupHold, hold))
	}
	t.Run("limit after the stop", func(t *testing.T) {
		f := newQuotaResumeFixture(t)
		stop(t, f)
		reset := f.now.Add(time.Hour)
		f.failWithQuota(&reset)
		require.Nil(t, f.record(t))
		require.False(t, f.scheduled())
	})
	t.Run("stop during the wait", func(t *testing.T) {
		f := newQuotaResumeFixture(t)
		record := f.waiting(t)
		stop(t, f)
		f.tick(record.ResumeAt)
		require.Nil(t, f.record(t))
		require.Empty(t, f.prompts())
	})
}
