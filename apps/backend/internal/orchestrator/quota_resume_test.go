package orchestrator

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/kandev/kandev/internal/agent/runtime/routingerr"
	"github.com/kandev/kandev/internal/events"
	"github.com/kandev/kandev/internal/orchestrator/executor"
	"github.com/kandev/kandev/internal/orchestrator/watcher"
	"github.com/kandev/kandev/internal/task/models"
	sqliterepo "github.com/kandev/kandev/internal/task/repository/sqlite"
)

var quotaResumeTestStart = time.Date(2026, 12, 24, 17, 0, 0, 0, time.UTC)

// quotaResumeFixture holds a running session with a live runtime, whose profile
// resumes after a quota reset, and a clock that the test moves.
type quotaResumeFixture struct {
	svc      *Service
	mgr      *mockAgentManager
	messages *mockMessageCreator
	events   *mockEventBus
	now      time.Time
}

func newQuotaResumeFixture(t *testing.T) *quotaResumeFixture {
	t.Helper()
	svc, messages, _ := continuationFailureFixture(t)
	f := &quotaResumeFixture{svc: svc, messages: messages, events: &mockEventBus{}, now: quotaResumeTestStart}
	svc.eventBus = f.events
	f.mgr = installContinuationRestoreFixture(t, svc)
	f.mgr.currentPromptExecutionID = "execution-1"
	f.mgr.resolveProfileInfo = &executor.AgentProfileInfo{SupportsMCP: true, ResumeAfterQuotaReset: true}
	f.mgr.getACPSessionIDForSessionFunc = func(string) (string, bool) { return "provider-session", true }
	svc.quotaResume.now = func() time.Time { return f.now }
	require.NoError(t, svc.repo.UpsertExecutorRunning(context.Background(), &models.ExecutorRunning{
		ID: "runtime-original", TaskID: "t1", SessionID: "s1", AgentExecutionID: "execution-1",
		ResumeToken: "provider-session", Resumable: true, Status: "ready",
	}))
	return f
}

// failWithQuota stops the current turn at a usage limit that resets at reset.
func (f *quotaResumeFixture) failWithQuota(reset *time.Time) {
	f.fail(func(data *watcher.AgentEventData) { data.ProviderError.ResetAt = reset })
}

func (f *quotaResumeFixture) fail(change func(*watcher.AgentEventData)) {
	data := claudeQuotaTurnFailureData()
	data.TurnID = f.svc.startTurnForSession(context.Background(), "s1")
	data.PromptGeneration = f.mgr.currentPromptGeneration.Load()
	data.ProviderError.Message = "You've hit your usage limit"
	data.ProviderError.OccurredAt = f.now
	change(&data)
	f.svc.beginPromptAttempt("s1", "execution-1", data.PromptGeneration, false)
	f.svc.handleAgentTurnFailed(context.Background(), data)
}

func (f *quotaResumeFixture) session(t *testing.T) *models.TaskSession {
	t.Helper()
	session, err := f.svc.repo.GetTaskSession(context.Background(), "s1")
	require.NoError(t, err)
	return session
}

func (f *quotaResumeFixture) record(t *testing.T) *models.QuotaResumeRecord {
	t.Helper()
	record, ok := models.LoadQuotaResumeRecord(f.session(t).Metadata)
	if !ok {
		return nil
	}
	return record
}

// shown returns the record that clients hold after the events so far.
func (f *quotaResumeFixture) shown(t *testing.T) *models.QuotaResumeRecord {
	t.Helper()
	f.events.mu.Lock()
	defer f.events.mu.Unlock()
	for i := len(f.events.events) - 1; i >= 0; i-- {
		if f.events.events[i].Subject != events.TaskSessionStateChanged {
			continue
		}
		data, ok := f.events.events[i].Event.Data.(map[string]interface{})
		require.True(t, ok)
		metadata, _ := data["session_metadata"].(map[string]interface{})
		if _, sent := metadata[models.SessionMetaKeyQuotaResume]; !sent {
			continue
		}
		record, _ := models.LoadQuotaResumeRecord(metadata)
		return record
	}
	return nil
}

// waiting starts a wait of one hour and returns its record.
func (f *quotaResumeFixture) waiting(t *testing.T) models.QuotaResumeRecord {
	t.Helper()
	reset := f.now.Add(time.Hour)
	f.failWithQuota(&reset)
	record := f.record(t)
	require.NotNil(t, record)
	require.Equal(t, models.QuotaResumeWaiting, record.State)
	require.Equal(t, record, f.shown(t))
	return *record
}

// tick runs one round of the worker at the given time and waits for it.
func (f *quotaResumeFixture) tick(at time.Time) {
	f.now = at
	f.svc.startDueQuotaResume(context.Background())
	f.svc.stopQuotaResumeWorker()
}

func (f *quotaResumeFixture) prompts() []string {
	f.mgr.mu.Lock()
	defer f.mgr.mu.Unlock()
	return append([]string(nil), f.mgr.capturedPrompts...)
}

func (f *quotaResumeFixture) scheduled() bool {
	f.svc.quotaResume.mu.Lock()
	defer f.svc.quotaResume.mu.Unlock()
	_, ok := f.svc.quotaResume.due["s1"]
	return ok
}

func TestQuotaResumeArm(t *testing.T) {
	f := newQuotaResumeFixture(t)
	record := f.waiting(t)

	require.Equal(t, quotaResumeTestStart.Add(time.Hour), record.ResetAt)
	require.Equal(t, quotaResumeTestStart.Add(time.Hour+time.Minute), record.ResumeAt)
	require.Equal(t, "step1", record.WorkflowStepID)
	require.Equal(t, "provider-session", record.NativeConversationID)
	require.Equal(t, models.TaskSessionStateWaitingForInput, f.session(t).State)
	require.True(t, f.scheduled())
	require.Len(t, f.messages.sessionMessages, 1, "the quota card stays")
	require.Empty(t, f.prompts())
}

func TestQuotaResumeArmRequiresKnownResetAndOption(t *testing.T) {
	inAnHour := quotaResumeTestStart.Add(time.Hour)
	past := quotaResumeTestStart.Add(-time.Minute)
	tooFar := quotaResumeTestStart.Add(33 * 24 * time.Hour)
	failure := func(change func(*watcher.AgentEventData)) func(*testing.T, *quotaResumeFixture) {
		return func(_ *testing.T, f *quotaResumeFixture) {
			f.fail(func(data *watcher.AgentEventData) {
				data.ProviderError.ResetAt = &inAnHour
				change(data)
			})
		}
	}
	taskChange := func(change func(*models.Task)) func(*testing.T, *quotaResumeFixture) {
		return func(t *testing.T, f *quotaResumeFixture) {
			task, err := f.svc.repo.GetTask(context.Background(), "t1")
			require.NoError(t, err)
			change(task)
			require.NoError(t, f.svc.repo.UpdateTask(context.Background(), task))
			f.failWithQuota(&inAnHour)
		}
	}
	for name, run := range map[string]func(*testing.T, *quotaResumeFixture){
		"option off": func(_ *testing.T, f *quotaResumeFixture) {
			f.mgr.resolveProfileInfo.ResumeAfterQuotaReset = false
			f.failWithQuota(&inAnHour)
		},
		"unknown time": failure(func(data *watcher.AgentEventData) { data.ProviderError.ResetAt = nil }),
		"past time":    failure(func(data *watcher.AgentEventData) { data.ProviderError.ResetAt = &past }),
		"distant time": failure(func(data *watcher.AgentEventData) { data.ProviderError.ResetAt = &tooFar }),
		"missing sign-in": failure(func(data *watcher.AgentEventData) {
			data.ProviderError.RPCCode = -32000
			data.ProviderError.ErrorKind = "authentication_failed"
			data.ProviderError.Message = "Authentication required"
		}),
		"unknown conversation": func(t *testing.T, f *quotaResumeFixture) {
			session := f.session(t)
			session.DownstreamACPSessionID = ""
			session.Metadata = nil
			require.NoError(t, f.svc.repo.UpdateTaskSession(context.Background(), session))
			require.NoError(t, f.svc.repo.UpsertExecutorRunning(context.Background(), &models.ExecutorRunning{
				ID: "runtime-original", TaskID: "t1", SessionID: "s1", AgentExecutionID: "execution-1", Status: "ready",
			}))
			f.failWithQuota(&inAnHour)
		},
		"automation": taskChange(func(task *models.Task) { task.Origin = models.TaskOriginAutomationTask }),
	} {
		t.Run(name, func(t *testing.T) {
			f := newQuotaResumeFixture(t)
			run(t, f)
			require.Nil(t, f.record(t))
			require.False(t, f.scheduled())
			f.tick(quotaResumeTestStart.Add(40 * 24 * time.Hour))
			require.Empty(t, f.prompts())
		})
	}
}

// A limit after a resumed turn waits again only for a later reset.
func TestNextQuotaResumeRecordNeedsLaterReset(t *testing.T) {
	now := quotaResumeTestStart
	previous := func(state models.QuotaResumeState) *models.QuotaResumeRecord {
		return &models.QuotaResumeRecord{State: state, ResetAt: now.Add(-time.Hour), ResumeAt: now.Add(-59 * time.Minute)}
	}
	for _, tc := range []struct {
		name     string
		previous *models.QuotaResumeRecord
		reset    time.Duration
		inferred bool
		state    models.QuotaResumeState
		stored   bool
	}{
		{"first limit", nil, time.Hour, true, models.QuotaResumeWaiting, true},
		{"first limit without time", nil, 0, false, "", false},
		{"later reset", previous(models.QuotaResumeResumed), 4 * time.Hour, true, models.QuotaResumeWaiting, true},
		{"no new time", previous(models.QuotaResumeResumed), 0, false, models.QuotaResumeStopped, true},
		{"same clock time read as tomorrow", previous(models.QuotaResumeResumed), 23 * time.Hour, true, models.QuotaResumeStopped, true},
		{"exact time tomorrow", previous(models.QuotaResumeResumed), 23 * time.Hour, false, models.QuotaResumeWaiting, true},
		{"limit before acceptance was recorded", previous(models.QuotaResumeSending), 0, false, models.QuotaResumeStopped, true},
		{"failure delivered twice", previous(models.QuotaResumeWaiting), time.Hour, true, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			failure := &routingerr.Error{ResetHintInferred: tc.inferred}
			if tc.reset != 0 {
				reset := now.Add(tc.reset)
				failure.ResetHint = &reset
			}
			record, stored := nextQuotaResumeRecord(tc.previous, failure, now)
			require.Equal(t, tc.stored, stored)
			require.Equal(t, tc.state, record.State)
		})
	}
}

func TestQuotaResumeEnds(t *testing.T) {
	ctx := context.Background()
	for name, end := range map[string]func(*testing.T, *quotaResumeFixture, models.QuotaResumeRecord){
		"cancel": func(t *testing.T, f *quotaResumeFixture, record models.QuotaResumeRecord) {
			require.NoError(t, f.svc.CancelQuotaResume(ctx, "s1", record.ID))
		},
		"session stop": func(_ *testing.T, f *quotaResumeFixture, _ models.QuotaResumeRecord) {
			_ = f.svc.StopSession(ctx, "s1", "user", false)
		},
		"task stop": func(_ *testing.T, f *quotaResumeFixture, _ models.QuotaResumeRecord) {
			_ = f.svc.StopTask(ctx, "t1", "user", false)
		},
		"next step": func(_ *testing.T, f *quotaResumeFixture, _ models.QuotaResumeRecord) {
			f.svc.clearLowDiskResumeForTaskStep(ctx, "t1", "step1")
		},
		"user queues a message": func(t *testing.T, f *quotaResumeFixture, _ models.QuotaResumeRecord) {
			require.NoError(t, f.svc.WithUserQueueAdmission(ctx, "s1", func() (bool, error) { return true, nil }))
		},
		"user writes": func(t *testing.T, f *quotaResumeFixture, _ models.QuotaResumeRecord) {
			_, err := f.svc.PromptTask(ctx, "t1", "s1", "do this instead", "", false, nil, true)
			require.NoError(t, err)
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newQuotaResumeFixture(t)
			record := f.waiting(t)
			end(t, f, record)
			require.Nil(t, f.record(t))
			require.Nil(t, f.shown(t))
			require.False(t, f.scheduled())
			before := len(f.prompts())
			f.svc.scheduleQuotaResume("s1", record.ResumeAt)
			f.tick(record.ResumeAt.Add(time.Hour))
			require.Len(t, f.prompts(), before, "a wait that ended sends nothing")
		})
	}
}

func TestQuotaResumeEndsWhenTaskChangedMeanwhile(t *testing.T) {
	ctx := context.Background()
	for name, change := range map[string]func(*testing.T, *quotaResumeFixture){
		"archived": func(t *testing.T, f *quotaResumeFixture) {
			require.NoError(t, f.svc.repo.(*sqliterepo.Repository).ArchiveTask(ctx, "t1"))
		},
		"moved": func(t *testing.T, f *quotaResumeFixture) {
			task, err := f.svc.repo.GetTask(ctx, "t1")
			require.NoError(t, err)
			task.WorkflowStepID = "step2"
			require.NoError(t, f.svc.repo.UpdateTask(ctx, task))
		},
		"option off": func(_ *testing.T, f *quotaResumeFixture) {
			f.mgr.resolveProfileInfo.ResumeAfterQuotaReset = false
		},
		"other conversation": func(t *testing.T, f *quotaResumeFixture) {
			require.NoError(t, f.svc.repo.UpsertExecutorRunning(ctx, &models.ExecutorRunning{
				ID: "runtime-original", TaskID: "t1", SessionID: "s1", AgentExecutionID: "execution-1",
				ResumeToken: "other-session", Resumable: true, Status: "ready",
			}))
			session := f.session(t)
			session.DownstreamACPSessionID = "other-session"
			require.NoError(t, f.svc.repo.UpdateTaskSession(ctx, session))
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newQuotaResumeFixture(t)
			record := f.waiting(t)
			change(t, f)
			f.tick(record.ResumeAt)
			require.Empty(t, f.prompts())
			require.Nil(t, f.record(t))
		})
	}
}

func TestCancelQuotaResumeIgnoresOlderWait(t *testing.T) {
	f := newQuotaResumeFixture(t)
	record := f.waiting(t)
	require.NoError(t, f.svc.CancelQuotaResume(context.Background(), "s1", "an-older-wait"))
	require.Equal(t, record.ID, f.record(t).ID)
}

func TestQuotaResumeSurvivesRestart(t *testing.T) {
	f := newQuotaResumeFixture(t)
	record := f.waiting(t)

	restarted := newQuotaResumeRestart(t, f)
	require.Equal(t, record, *restarted.record(t))
	restarted.tick(record.ResumeAt.Add(-time.Second))
	require.Empty(t, restarted.prompts())
	restarted.tick(record.ResumeAt.Add(3 * time.Hour))
	require.Equal(t, []string{quotaResumePrompt}, restarted.prompts())
}

func TestQuotaResumeRestartDuringDeliveryStops(t *testing.T) {
	f := newQuotaResumeFixture(t)
	record := f.waiting(t)
	sending := record
	sending.State = models.QuotaResumeSending
	stored, err := f.svc.replaceQuotaResume(context.Background(), "s1", record, sending)
	require.NoError(t, err)
	require.True(t, stored)

	restarted := newQuotaResumeRestart(t, f)
	require.Equal(t, models.QuotaResumeStopped, restarted.record(t).State)
	require.Equal(t, models.QuotaResumeReasonDeliveryUnknown, restarted.record(t).Reason)
	restarted.tick(record.ResumeAt.Add(time.Hour))
	require.Empty(t, restarted.prompts())
}

// newQuotaResumeRestart builds a second service on the same repository, with
// nothing but the stored records.
func newQuotaResumeRestart(t *testing.T, f *quotaResumeFixture) *quotaResumeFixture {
	t.Helper()
	repo := f.svc.repo.(*sqliterepo.Repository)
	svc := createTestServiceWithScheduler(repo, newMockStepGetter(), newMockTaskRepo(), f.mgr)
	svc.messageCreator = f.messages
	installInterruptionTurnService(t, svc)
	next := &quotaResumeFixture{svc: svc, mgr: f.mgr, messages: f.messages, now: f.now}
	svc.quotaResume.now = func() time.Time { return next.now }
	svc.loadQuotaResumes(context.Background())
	return next
}

// A failure that tears the runtime down settles through another path.
func TestQuotaResumeArmAfterRuntimeWasStopped(t *testing.T) {
	f := newQuotaResumeFixture(t)
	reset := f.now.Add(time.Hour)
	data := claudeQuotaTurnFailureData()
	data.PromptFailureDisposition = ""
	data.PromptGeneration = f.mgr.currentPromptGeneration.Load()
	data.ErrorMessage = "You've hit your usage limit"
	data.ProviderError.Message = data.ErrorMessage
	data.ProviderError.ResetAt = &reset
	data.TurnID = f.svc.startTurnForSession(context.Background(), "s1")
	f.svc.beginPromptAttempt("s1", "execution-1", data.PromptGeneration, false)

	require.True(t, f.svc.handleAgentFailed(context.Background(), data))
	require.Equal(t, models.TaskSessionStateWaitingForInput, f.session(t).State)
	require.NotNil(t, f.record(t))
	require.Equal(t, models.QuotaResumeWaiting, f.record(t).State)
	require.True(t, f.scheduled())
}
