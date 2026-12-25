package orchestrator

import (
	"context"
	"errors"

	"github.com/kandev/kandev/internal/agentctl/types/streams"
	"github.com/kandev/kandev/internal/orchestrator/messagequeue"
	"github.com/kandev/kandev/internal/task/models"
	"go.uber.org/zap"
)

// SteeredMessage tells what became of an accepted message that asked to reach
// the running turn.
type SteeredMessage struct {
	// Entry is the queue entry the message was accepted as.
	Entry *messagequeue.QueuedMessage
	// Status is empty while the message waits in the queue. Otherwise the
	// message left the queue for good and MessageID names its transcript row.
	Status    models.MessageSteerStatus
	MessageID string
}

// steerClaim is one queue entry taken out for the running turn. Its holder owns
// the session's only steer slot until steerClaimedEntry returns.
type steerClaim struct {
	identity messagequeue.QueueSessionIdentity
	session  *models.TaskSession
	entry    *messagequeue.QueuedMessage
}

// QueueAndSteerForPeerMessage accepts prompt into the target's queue and, when
// the running turn can take it, sends it there instead of waiting for the end
// of the turn. The message stays queued behind older entries, or when nothing
// was sent. An error means that the message was not accepted.
func (s *Service) QueueAndSteerForPeerMessage(
	ctx context.Context,
	identity messagequeue.QueueSessionIdentity,
	prompt string,
	metadata map[string]interface{},
) (*SteeredMessage, error) {
	if s.messageQueue == nil {
		return nil, errors.New("message queue not available")
	}
	if err := s.authorizeSessionPrompt(ctx, identity.SessionID); err != nil {
		return nil, err
	}
	entry, claim, err := s.admitForSteer(ctx, identity,
		func(admittedCtx context.Context) (*messagequeue.QueuedMessage, bool, error) {
			queued, queueErr := s.messageQueue.QueueMessageWithMetadataForSession(
				admittedCtx, identity, prompt, "", messagequeue.QueuedByAgent, false, nil, metadata,
			)
			return queued, true, queueErr
		})
	if err != nil {
		return nil, err
	}
	return s.steerAdmittedEntry(ctx, identity, entry, claim), nil
}

// admitForSteer runs admit under the queue admission lock and, when the entry
// it added is the only one and the turn can be steered, takes it out again in
// the same step. No ordinary drain can therefore send the entry as well, and a
// later message cannot overtake it. admit reports whether the entry is new.
func (s *Service) admitForSteer(
	ctx context.Context,
	identity messagequeue.QueueSessionIdentity,
	admit func(context.Context) (*messagequeue.QueuedMessage, bool, error),
) (*messagequeue.QueuedMessage, *steerClaim, error) {
	session := s.steerableSession(ctx, identity)
	var entry *messagequeue.QueuedMessage
	var claim *steerClaim
	err := s.messageQueue.WithSessionAdmission(ctx, identity.SessionID, func(admittedCtx context.Context) error {
		steerable := false
		if session != nil {
			status, statusErr := s.messageQueue.Snapshot(admittedCtx, identity)
			steerable = statusErr == nil && status != nil && status.Count == 0
		}
		admitted, isNew, admitErr := admit(admittedCtx)
		if admitErr != nil {
			return admitErr
		}
		entry = admitted
		if !steerable || !isNew || admitted == nil {
			return nil
		}
		if _, occupied := s.steerInFlight.LoadOrStore(identity.SessionID, struct{}{}); occupied {
			return nil
		}
		taken, found, takeErr := s.messageQueue.TakeQueuedEntryForSession(admittedCtx, identity, admitted.ID)
		if takeErr != nil || !found {
			s.steerInFlight.Delete(identity.SessionID)
			return nil //nolint:nilerr // the entry is accepted and stays queued
		}
		claim = &steerClaim{identity: identity, session: session, entry: taken}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return entry, claim, nil
}

// steerableSession returns the session when its running turn can take a message
// now, and nil otherwise. A turn that waits for an answer of the user keeps
// other messages queued.
func (s *Service) steerableSession(
	ctx context.Context,
	identity messagequeue.QueueSessionIdentity,
) *models.TaskSession {
	session, err := s.repo.GetTaskSession(ctx, identity.SessionID)
	if err != nil || session == nil || session.TaskID != identity.TaskID ||
		session.QueueIncarnationID != identity.SessionIncarnationID {
		return nil
	}
	if !s.SteerEligible(session.ID, session.State) || s.turnIsBeingStopped(session) ||
		s.sessionHasLivePendingPermission(ctx, session.ID) ||
		s.sessionHasPendingClarification(ctx, session.ID) ||
		s.checkSessionRecoveryBlock(ctx, session.ID) != nil {
		return nil
	}
	return session
}

// steerAdmittedEntry sends a claimed entry into the turn and otherwise leaves
// the entry to ordinary queue delivery.
func (s *Service) steerAdmittedEntry(
	ctx context.Context,
	identity messagequeue.QueueSessionIdentity,
	entry *messagequeue.QueuedMessage,
	claim *steerClaim,
) *SteeredMessage {
	steered := &SteeredMessage{Entry: entry}
	if claim != nil {
		// The caller's deadline must not cut off a message on its way, nor the
		// check for what was queued behind it.
		ctx = context.WithoutCancel(ctx)
		steered.Status, steered.MessageID = s.steerClaimedEntry(ctx, claim)
	}
	// Queue drains and workflow moves back off while a steer is on its way. If
	// the turn ended meanwhile, only these checks continue the session. A move
	// goes first, because the messages that wait belong to its target step.
	if claim == nil || !s.applyMoveHeldBySteer(ctx, identity) {
		s.CheckQueueAdmissionReadiness(ctx, identity)
	}
	s.publishQueueStatusEventForIdentity(ctx, identity)
	return steered
}

// applyMoveHeldBySteer applies a workflow move that the end of the turn left
// armed because the steer's claim was open. It reports whether the move owns
// what happens to the session next.
func (s *Service) applyMoveHeldBySteer(ctx context.Context, identity messagequeue.QueueSessionIdentity) bool {
	lock, release := s.acquireCancelInFlightGuard(identity.SessionID)
	defer release()
	lock.Lock()
	defer lock.Unlock()
	if s.isCancelInFlight(identity.SessionID) || s.hasOpenTurn(ctx, identity.SessionID) {
		return false
	}
	session, err := s.repo.GetTaskSession(ctx, identity.SessionID)
	if err != nil || session == nil || session.TaskID != identity.TaskID ||
		session.QueueIncarnationID != identity.SessionIncarnationID ||
		session.State != models.TaskSessionStateWaitingForInput ||
		s.checkSessionRecoveryBlock(ctx, session.ID) != nil {
		return false
	}
	guardedCtx := withWorkflowProfileSwitchGuardHeld(ctx, session.ID, "")
	return s.handlePendingMoveAtAgentReady(guardedCtx, identity.TaskID, session.ID, session, nil)
}

// steerClaimedEntry sends the entry once. The entry returns to the head of the
// queue only when nothing was sent. The queue's own claim on the entry is held
// until the outcome is known, so a restart in between leaves the message to the
// session's recovery instead of losing or repeating it.
func (s *Service) steerClaimedEntry(ctx context.Context, claim *steerClaim) (models.MessageSteerStatus, string) {
	entry, sessionID := claim.entry, claim.identity.SessionID
	defer s.steerInFlight.Delete(sessionID)

	// Recording a message without an open turn would open one that no prompt owns.
	if !s.hasOpenTurn(ctx, sessionID) {
		return s.returnSteerToQueue(ctx, claim, "")
	}
	if err := s.recordQueuedUserMessage(ctx, entry, nil); err != nil {
		return s.returnSteerToQueue(ctx, claim, "")
	}
	messageID := queuedTranscriptMessageID(entry, []string{entry.ID})
	_, err := s.sendSteer(
		streams.WithSteerID(ctx, messageID), entry.TaskID, sessionID,
		queuedMessagePromptContent(entry), entry.PlanMode, nil, claim.session,
	)
	if errors.Is(err, ErrSteerNotEligible) {
		return s.returnSteerToQueue(ctx, claim, messageID)
	}
	status := models.MessageSteerStatusSent
	switch {
	case errors.Is(err, streams.ErrSteerUncertain):
		status = models.MessageSteerStatusUncertain
	case err != nil:
		status = models.MessageSteerStatusNotDelivered
	}
	s.acknowledgeOrdinaryQueueEntry(ctx, sessionID, entry)
	s.recordSteerStatus(ctx, sessionID, messageID, status)
	return status, messageID
}

// hasOpenTurn reports whether the session has a turn that is not complete. It
// never opens one.
func (s *Service) hasOpenTurn(ctx context.Context, sessionID string) bool {
	if s.turnService == nil {
		return false
	}
	turn, err := s.turnService.GetActiveTurn(ctx, sessionID)
	return err == nil && turn != nil
}

// returnSteerToQueue puts an entry that was not sent back in front of younger
// ones. A message that cannot return is shown as not delivered.
func (s *Service) returnSteerToQueue(
	ctx context.Context, claim *steerClaim, messageID string,
) (models.MessageSteerStatus, string) {
	if err := s.requeueMessageForSession(ctx, claim.identity, claim.entry, claim.entry.QueuedBy); err != nil {
		s.recordSteerStatus(ctx, claim.identity.SessionID, messageID, models.MessageSteerStatusNotDelivered)
		return models.MessageSteerStatusNotDelivered, messageID
	}
	return "", ""
}

func (s *Service) recordSteerStatus(
	ctx context.Context, sessionID, messageID string, status models.MessageSteerStatus,
) {
	if s.messageCreator == nil || messageID == "" {
		return
	}
	found, err := s.messageCreator.SetUserMessageSteerStatus(ctx, messageID, sessionID, status)
	if err != nil || !found {
		s.logger.Warn("could not record the status of a steered message",
			zap.String("session_id", sessionID),
			zap.String("message_id", messageID),
			zap.String("status", string(status)),
			zap.Bool("message_found", found),
			zap.Error(err))
	}
}
