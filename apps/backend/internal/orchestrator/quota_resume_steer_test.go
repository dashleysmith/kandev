package orchestrator

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kandev/kandev/internal/orchestrator/executor"
	"github.com/kandev/kandev/internal/task/models"
	sqliterepo "github.com/kandev/kandev/internal/task/repository/sqlite"
)

// TestQuotaResumeAfterSteerIntoFailingTurn covers a turn that reaches the usage
// limit while a message of another task is on its way into it. The message is
// sent once: into the turn, or after the turn that resumes the work.
func TestQuotaResumeAfterSteerIntoFailingTurn(t *testing.T) {
	for name, tc := range map[string]struct {
		steerErr error
		status   models.MessageSteerStatus
		queued   int
	}{
		"sent":          {status: models.MessageSteerStatusSent},
		"back to queue": {steerErr: executor.ErrSteerNotDispatched, queued: 1},
	} {
		t.Run(name, func(t *testing.T) {
			f := newQuotaResumeFixture(t)
			f.addStep()
			ctx := context.Background()
			f.svc.config.ClaudeMidTurnSteering = true
			repo, ok := f.svc.repo.(*sqliterepo.Repository)
			require.True(t, ok)
			f.svc.turnService = &repoTurnService{repo: repo}
			advertisePromptQueueingForTest(t, f.svc, "s1")
			f.svc.registerBackgroundTask("s1", "bg-1")
			f.svc.markForegroundIdle("s1")
			f.svc.completeBackgroundTask("s1", "bg-1")
			require.NotEmpty(t, f.svc.startTurnForSession(ctx, "s1"))
			identity, err := f.svc.messageQueue.ResolveSessionIdentity(ctx, "t1", "s1")
			require.NoError(t, err)
			f.mgr.steerErr = tc.steerErr
			f.mgr.steerStarted, f.mgr.steerRelease = make(chan struct{}), make(chan struct{})
			steered := make(chan *SteeredMessage, 1)
			go func() {
				result, steerErr := f.svc.QueueAndSteerForPeerMessage(ctx, identity, "use the other branch", nil)
				assert.NoError(t, steerErr)
				steered <- result
			}()
			select {
			case <-f.mgr.steerStarted:
			case result := <-steered:
				t.Fatalf("the steer was not sent: %+v", result)
			}

			record := f.waiting(t)
			close(f.mgr.steerRelease)
			require.Equal(t, tc.status, (<-steered).Status)
			require.Empty(t, f.prompts(), "nothing is sent before the reset")
			require.Equal(t, models.QuotaResumeWaiting, f.record(t).State)

			f.tick(record.ResumeAt)
			require.Equal(t, []string{quotaResumePrompt}, f.prompts())
			require.Len(t, f.mgr.getCapturedSteerCalls(), 1)
			require.Equal(t, tc.queued, f.svc.messageQueue.GetStatus(ctx, "s1").Count)

			f.endTurn(t)
			f.svc.drainQueuedMessageForPromptableSession(ctx, "s1")
			require.Eventually(t, func() bool { return len(f.prompts()) == 1+tc.queued }, 5*time.Second, 10*time.Millisecond)
			if tc.queued > 0 {
				require.Contains(t, f.prompts()[1], "use the other branch")
			}
			require.Zero(t, f.svc.messageQueue.GetStatus(ctx, "s1").Count)
			f.tick(record.ResumeAt.Add(time.Hour))
			require.Len(t, f.prompts(), 1+tc.queued)
		})
	}
}
