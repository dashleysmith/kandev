package orchestrator

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kandev/kandev/internal/agentctl/types/streams"
	"github.com/kandev/kandev/internal/orchestrator/executor"
	"github.com/kandev/kandev/internal/orchestrator/messagequeue"
	"github.com/kandev/kandev/internal/task/models"
	sqliterepo "github.com/kandev/kandev/internal/task/repository/sqlite"
)

type queuedSteerFixture struct {
	service  *Service
	agentMgr *mockAgentManager
	messages *mockMessageCreator
	identity messagequeue.QueueSessionIdentity
}

// newQueuedSteerFixture builds a steerable running session over the durable
// queue, so a test sees the claim that a restart would find.
func newQueuedSteerFixture(t *testing.T) *queuedSteerFixture {
	t.Helper()
	const taskID, sessionID = "task-queued-steer", "session-queued-steer"
	svc, agentMgr := steerDispatchService(t, taskID, sessionID)
	repo, ok := svc.repo.(*sqliterepo.Repository)
	require.True(t, ok)
	database := sqlx.NewDb(repo.DB(), "sqlite3")
	queueRepo, err := messagequeue.NewSQLiteRepository(database, database)
	require.NoError(t, err)
	svc.messageQueue = messagequeue.NewService(queueRepo, messagequeue.DefaultMaxPerSession, testLogger())
	messages := &mockMessageCreator{}
	svc.messageCreator = messages
	svc.turnService = &repoTurnService{repo: repo}
	require.NotEmpty(t, svc.startTurnForSession(t.Context(), sessionID))
	identity, err := svc.messageQueue.ResolveSessionIdentity(t.Context(), taskID, sessionID)
	require.NoError(t, err)
	return &queuedSteerFixture{service: svc, agentMgr: agentMgr, messages: messages, identity: identity}
}

func (f *queuedSteerFixture) queued(t *testing.T) []messagequeue.QueuedMessage {
	t.Helper()
	status, err := f.service.messageQueue.Snapshot(t.Context(), f.identity)
	require.NoError(t, err)
	return status.Entries
}

func (f *queuedSteerFixture) activeTurn(t *testing.T) *models.Turn {
	t.Helper()
	turn, err := f.service.turnService.GetActiveTurn(t.Context(), f.identity.SessionID)
	require.NoError(t, err)
	return turn
}

func (f *queuedSteerFixture) endTurn(t *testing.T) {
	t.Helper()
	require.NoError(t, f.service.turnService.CompleteTurn(t.Context(), f.activeTurn(t).ID))
	f.service.activeTurns.Delete(f.identity.SessionID)
}

func (f *queuedSteerFixture) steer(t *testing.T, prompt string) *SteeredMessage {
	t.Helper()
	steered, err := f.service.QueueAndSteerForPeerMessage(t.Context(), f.identity, prompt,
		map[string]interface{}{"sender_task_id": "sender"})
	require.NoError(t, err)
	_, occupied := f.service.steerInFlight.Load(f.identity.SessionID)
	require.False(t, occupied, "the steer slot must be free again")
	claims, err := f.service.messageQueue.ListPendingQueueDispatches(t.Context())
	require.NoError(t, err)
	require.Empty(t, claims, "an open claim would block the session after a restart")
	return steered
}

// TestQueueAndSteer_DeliversOnceOrKeepsTheMessage pins what each answer of the
// agent means for the accepted message: it is either gone from the queue with
// its outcome shown, or still queued. It is never both and never neither.
func TestQueueAndSteer_DeliversOnceOrKeepsTheMessage(t *testing.T) {
	for name, tc := range map[string]struct {
		steerErr error
		status   models.MessageSteerStatus
	}{
		"accepted":     {status: models.MessageSteerStatusSent},
		"unconfirmed":  {steerErr: streams.ErrSteerUncertain, status: models.MessageSteerStatusUncertain},
		"refused":      {steerErr: errors.New("rejected"), status: models.MessageSteerStatusNotDelivered},
		"no turn left": {steerErr: executor.ErrSteerNotDispatched},
	} {
		t.Run(name, func(t *testing.T) {
			f := newQueuedSteerFixture(t)
			f.agentMgr.steerErr = tc.steerErr

			steered := f.steer(t, "use the other branch")

			require.Equal(t, tc.status, steered.Status)
			require.Len(t, f.agentMgr.getCapturedSteerCalls(), 1)
			require.Contains(t, f.agentMgr.getCapturedSteerCalls()[0].Prompt, "use the other branch")
			require.Len(t, f.messages.userMessages, 1)
			require.Equal(t, "sender", f.messages.userMessages[0].metadata["sender_task_id"])
			if tc.status != "" {
				require.Empty(t, f.queued(t))
				require.NotEmpty(t, steered.MessageID)
				require.Equal(t, tc.status, f.messages.steerStatuses[f.identity.SessionID+"/"+steered.MessageID])
				return
			}
			entries := f.queued(t)
			require.Len(t, entries, 1)
			require.Equal(t, messagequeue.QueuedByAgent, entries[0].QueuedBy)
			require.Equal(t, true, entries[0].Metadata[metaKeyUserMessageRecorded],
				"the queued entry must not write the transcript row again")
			require.Empty(t, f.messages.steerStatuses)
		})
	}
}

// TestQueueAndSteer_WaitsWhereTheTurnCannotTakeIt covers the reasons to queue
// without sending anything.
func TestQueueAndSteer_WaitsWhereTheTurnCannotTakeIt(t *testing.T) {
	for name, block := range map[string]func(*testing.T, *queuedSteerFixture){
		"switch off": func(_ *testing.T, f *queuedSteerFixture) {
			f.service.config.ClaudeMidTurnSteering = false
		},
		"older message waits": func(t *testing.T, f *queuedSteerFixture) {
			_, err := f.service.messageQueue.QueueMessageWithMetadataForSession(
				t.Context(), f.identity, "older", "", messagequeue.QueuedByUser, false, nil, nil)
			require.NoError(t, err)
		},
		"turn has just ended": func(t *testing.T, f *queuedSteerFixture) {
			f.endTurn(t)
		},
		"user stops the turn": func(t *testing.T, f *queuedSteerFixture) {
			_, owner := f.service.claimCancellation(f.identity.SessionID, cancellationKindExplicit)
			require.True(t, owner)
		},
		"Stop holds the session": func(t *testing.T, f *queuedSteerFixture) {
			session, err := f.service.repo.GetTaskSession(t.Context(), f.identity.SessionID)
			require.NoError(t, err)
			_, err = f.service.beginWakeupHold(t.Context(), session, "", 1)
			require.NoError(t, err)
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newQueuedSteerFixture(t)
			f.service.messageQueue.SetAutoMergeEnabled(false)
			block(t, f)
			turnBefore := f.activeTurn(t)

			steered := f.steer(t, "newer")

			require.Equal(t, turnBefore, f.activeTurn(t), "a message that waits must not open a turn")

			require.Empty(t, steered.Status)
			require.Empty(t, f.agentMgr.getCapturedSteerCalls())
			require.Empty(t, f.messages.userMessages)
			entries := f.queued(t)
			require.Equal(t, "newer", entries[len(entries)-1].Content)
		})
	}

	t.Run("another steer is on its way", func(t *testing.T) {
		f := newQueuedSteerFixture(t)
		f.service.steerInFlight.Store(f.identity.SessionID, struct{}{})
		steered, err := f.service.QueueAndSteerForPeerMessage(t.Context(), f.identity, "second", nil)
		require.NoError(t, err)
		require.Empty(t, steered.Status)
		require.Empty(t, f.agentMgr.getCapturedSteerCalls())
		require.Len(t, f.queued(t), 1)
		require.True(t, f.service.isSteerInFlight(f.identity.SessionID), "the slot belongs to the first steer")
	})
}

// A message of the user does not join a turn that the user is stopping either.
// The caller then sends it as an ordinary prompt, which waits for the Stop.
func TestSteerTask_NotIntoAStoppingTurn(t *testing.T) {
	f := newQueuedSteerFixture(t)
	_, owner := f.service.claimCancellation(f.identity.SessionID, cancellationKindExplicit)
	require.True(t, owner)

	_, err := f.service.SteerTask(t.Context(), f.identity.TaskID, f.identity.SessionID, "new plan", "", false, nil)

	require.ErrorIs(t, err, ErrSteerNotEligible)
	require.Empty(t, f.agentMgr.getCapturedSteerCalls())
	require.Empty(t, f.queued(t))
}

// TestQueueAndSteer_SendsWhatWaitedForTheSteer covers a turn that ends while a
// steer is on its way: the drain of the ended turn backs off, so the steer has
// to deliver what was queued meanwhile, also after its caller has gone.
func TestQueueAndSteer_SendsWhatWaitedForTheSteer(t *testing.T) {
	f := newQueuedSteerFixture(t)
	sessionID := f.identity.SessionID
	f.agentMgr.steerStarted, f.agentMgr.steerRelease = make(chan struct{}), make(chan struct{})
	callerCtx, callerLeaves := context.WithCancel(t.Context())
	steered := make(chan *SteeredMessage, 1)
	go func() {
		result, err := f.service.QueueAndSteerForPeerMessage(callerCtx, f.identity, "first", nil)
		assert.NoError(t, err)
		steered <- result
	}()
	<-f.agentMgr.steerStarted

	_, err := f.service.messageQueue.QueueMessageWithMetadataForSession(
		t.Context(), f.identity, "second", "", messagequeue.QueuedByUser, false, nil, nil)
	require.NoError(t, err)
	f.endTurn(t)
	require.NoError(t, f.service.repo.UpdateTaskSessionState(
		t.Context(), sessionID, models.TaskSessionStateWaitingForInput, ""))
	require.False(t, f.service.drainQueuedMessageForPromptableSession(t.Context(), sessionID))
	callerLeaves()
	close(f.agentMgr.steerRelease)

	require.Equal(t, models.MessageSteerStatusSent, (<-steered).Status)
	require.Empty(t, f.queued(t))
}

// TestExternalUserFollowUp_SteerIsSentOnce pins the idempotency key for a
// message that left the queue: a retry returns the first admission and does not
// reach the agent again.
func TestExternalUserFollowUp_SteerIsSentOnce(t *testing.T) {
	f := newQueuedSteerFixture(t)
	req := ExternalUserFollowUpRequest{
		Identity:        f.identity,
		QueueID:         messagequeue.ExternalQueueAdmissionIDPrefix + uuid.NewString(),
		ClientMessageID: uuid.NewString(),
		UserID:          "external-user",
		Content:         "from a script",
		DeliveryMode:    ExternalFollowUpDeliverySteer,
	}

	first, err := f.service.SendExternalUserFollowUp(t.Context(), req)
	require.NoError(t, err)
	require.Equal(t, models.MessageSteerStatusSent, first.SteerStatus)
	require.True(t, first.DispatchRequested)
	require.False(t, first.Deferred)

	replay, err := f.service.SendExternalUserFollowUp(t.Context(), req)
	require.NoError(t, err)
	require.True(t, replay.Replayed)
	require.Equal(t, first.QueueEntryID, replay.QueueEntryID)
	require.Len(t, f.agentMgr.getCapturedSteerCalls(), 1)
	require.Empty(t, f.queued(t))
	require.Len(t, f.messages.userMessages, 1)
}

// TestQueueAndSteer_WorkflowMoveWaitsForTheSteer covers a turn that ends with an
// armed workflow move while a steer is on its way. The open claim of the steer
// must not block the session for recovery, and the move applies afterwards.
func TestQueueAndSteer_WorkflowMoveWaitsForTheSteer(t *testing.T) {
	for name, tc := range map[string]struct {
		steerErr error
		status   models.MessageSteerStatus
	}{
		"sent":          {status: models.MessageSteerStatusSent},
		"back to queue": {steerErr: executor.ErrSteerNotDispatched},
	} {
		t.Run(name, func(t *testing.T) {
			sc := buildPendingMoveScenarioWithQueue(t, true)
			svc, queue := sc.svc, sc.svc.messageQueue
			// A steer needs an empty queue.
			for _, entry := range queue.GetStatus(sc.ctx, sc.reviewSessionID).Entries {
				require.NoError(t, queue.RemoveEntry(sc.ctx, sc.reviewSessionID, entry.ID))
			}
			svc.config.ClaudeMidTurnSteering = true
			svc.messageCreator = &mockMessageCreator{}
			svc.turnService = &repoTurnService{repo: sc.repo}
			advertisePromptQueueingForTest(t, svc, sc.reviewSessionID)
			svc.registerBackgroundTask(sc.reviewSessionID, "bg-1")
			svc.markForegroundIdle(sc.reviewSessionID)
			svc.completeBackgroundTask(sc.reviewSessionID, "bg-1")
			seedExecutorRunning(t, sc.repo, sc.reviewSessionID, "task-1", "ae-review")
			require.NotEmpty(t, svc.startTurnForSession(sc.ctx, sc.reviewSessionID))
			identity, err := queue.ResolveSessionIdentity(sc.ctx, "task-1", sc.reviewSessionID)
			require.NoError(t, err)
			sc.agentMgr.steerErr = tc.steerErr
			sc.agentMgr.steerStarted, sc.agentMgr.steerRelease = make(chan struct{}), make(chan struct{})
			steered := make(chan *SteeredMessage, 1)
			go func() {
				result, steerErr := svc.QueueAndSteerForPeerMessage(sc.ctx, identity, "steered", nil)
				assert.NoError(t, steerErr)
				steered <- result
			}()
			select {
			case <-sc.agentMgr.steerStarted:
			case result := <-steered:
				t.Fatalf("the steer was not sent: %+v", result)
			}

			sc.finishReviewTurn()

			_, armed := queue.GetPendingMove(sc.ctx, sc.reviewSessionID)
			require.True(t, armed, "the move must wait for the steer")
			block, err := svc.GetOpenSessionRecoveryBlock(sc.ctx, sc.reviewSessionID)
			require.NoError(t, err)
			require.Nil(t, block)

			close(sc.agentMgr.steerRelease)
			require.Equal(t, tc.status, (<-steered).Status)
			require.True(t, sc.waitForAgentStart(5*time.Second), "the move must start its target step")
			_, armed = queue.GetPendingMove(sc.ctx, sc.reviewSessionID)
			require.False(t, armed)
			require.Len(t, sc.agentMgr.getCapturedSteerCalls(), 1)
			require.Empty(t, capturedPromptsForExecution(sc.agentMgr, "ae-review"))
		})
	}
}
