package orchestrator

import (
	"context"
	"errors"
	"slices"
	"time"

	"go.uber.org/zap"

	dynamicruntime "github.com/kandev/kandev/internal/agent/runtime/dynamic"
	"github.com/kandev/kandev/internal/agent/runtime/routingerr"
	"github.com/kandev/kandev/internal/orchestrator/executor"
	"github.com/kandev/kandev/internal/task/models"
)

const (
	quotaResumeRetryDelay     = time.Minute
	quotaResumeMaxAttempts    = 3
	quotaResumePrepareTimeout = 5 * time.Minute
	quotaResumeMetadataID     = "quota_resume_id"
	quotaResumePrompt         = "Your previous turn was interrupted because the provider's usage limit was reached. " +
		"The limit has reset. Check what is already done before you repeat anything, then continue."
)

var (
	errQuotaResumeStoreUnavailable = errors.New("atomic session metadata update is unavailable")
	errQuotaResumeChanged          = errors.New("quota resume changed")
	errQuotaResumeNotReady         = errors.New("agent runtime is not ready for a quota resume")
)

type quotaResumeVerdict int

const (
	quotaResumeReady quotaResumeVerdict = iota
	// quotaResumeLater keeps the wait without counting an attempt.
	quotaResumeLater
	quotaResumeOver
	// quotaResumeFailed counts an attempt, because the reason can be permanent.
	quotaResumeFailed
)

// quotaResumeDelivery follows one resume message to the provider.
type quotaResumeDelivery struct {
	session  *models.TaskSession
	waiting  models.QuotaResumeRecord
	started  bool
	accepted bool
	// releaseTimeout stops the preparation timeout once the provider accepted.
	releaseTimeout func() bool
}

func (d *quotaResumeDelivery) record(state models.QuotaResumeState) models.QuotaResumeRecord {
	record := d.waiting
	record.State = state
	return record
}

// resumeAfterQuotaReset ends one due wait: with queued work, with the resume
// message, or without either.
func (s *Service) resumeAfterQuotaReset(ctx context.Context, sessionID string) {
	session, err := s.repo.GetTaskSession(ctx, sessionID)
	if err != nil {
		if !errors.Is(err, models.ErrTaskSessionNotFound) {
			s.retryQuotaResumeLater(ctx, sessionID)
		}
		return
	}
	record, ok := models.LoadQuotaResumeRecord(session.Metadata)
	if !ok || record.State != models.QuotaResumeWaiting {
		return
	}
	if s.quotaResumeNow().Before(record.ResumeAt) {
		s.scheduleQuotaResume(sessionID, record.ResumeAt)
		return
	}
	delivery := &quotaResumeDelivery{session: session, waiting: *record}
	switch s.quotaResumeVerdict(ctx, session, record) {
	case quotaResumeOver:
		s.endSettledQuotaResume(ctx, sessionID)
		return
	case quotaResumeLater:
		s.retryQuotaResumeLater(ctx, sessionID)
		return
	case quotaResumeFailed:
		s.settleQuotaResumeDelivery(ctx, delivery, errQuotaResumeNotReady)
		return
	case quotaResumeReady:
	}
	queued, err := s.quotaResumeQueueGoesFirst(ctx, session)
	if err != nil {
		s.retryQuotaResumeLater(ctx, sessionID)
		return
	}
	if queued {
		s.drainQueueAfterQuotaReset(ctx, delivery)
		return
	}
	s.settleQuotaResumeDelivery(ctx, delivery, s.deliverQuotaResume(ctx, delivery))
}

func (s *Service) retryQuotaResumeLater(ctx context.Context, sessionID string) {
	if ctx.Err() == nil {
		s.scheduleQuotaResume(sessionID, s.quotaResumeNow().Add(quotaResumeRetryDelay))
	}
}

func (s *Service) quotaResumeVerdict(
	ctx context.Context, session *models.TaskSession, record *models.QuotaResumeRecord,
) quotaResumeVerdict {
	if isTerminalSessionState(session.State) {
		return quotaResumeOver
	}
	stepID, eligible, err := s.quotaResumeEligible(ctx, session)
	if err != nil {
		return quotaResumeFailed
	}
	if !eligible || stepID != record.WorkflowStepID ||
		continuationNativeID(session) != record.NativeConversationID {
		return quotaResumeOver
	}
	if session.State != models.TaskSessionStateWaitingForInput || s.isCancelInFlight(session.ID) ||
		s.isSessionResetInProgress(session.ID) || s.isQueuedDispatchInFlight(session.ID) {
		return quotaResumeLater
	}
	if verdict := s.quotaResumeUserVerdict(ctx, session.ID); verdict != quotaResumeReady {
		return verdict
	}
	if verdict := s.quotaResumeProviderVerdict(ctx, session); verdict != quotaResumeReady {
		return verdict
	}
	if turnID, err := s.peekActiveTurnID(ctx, session.ID); err != nil || turnID != "" {
		return quotaResumeLater
	}
	if !s.sessionCeiling.turnCapacityAvailableForSession(ctx, session.ID) {
		return quotaResumeLater
	}
	return quotaResumeReady
}

// quotaResumeProviderVerdict yields to a suspension of the provider, unless the
// user chose to try the provider now.
func (s *Service) quotaResumeProviderVerdict(ctx context.Context, session *models.TaskSession) quotaResumeVerdict {
	suspension, known := s.fixedProfileSuspensionForSession(ctx, session)
	if !known || !suspension.Blocked() {
		return quotaResumeReady
	}
	if covered, _ := s.fixedProfileAttemptState(session, suspension); covered {
		return quotaResumeReady
	}
	return quotaResumeSuspensionVerdict(suspension)
}

// quotaResumeSuspensionVerdict waits for a suspension that ends by itself. One
// without an end needs the owner of the account.
func quotaResumeSuspensionVerdict(suspension dynamicruntime.Suspension) quotaResumeVerdict {
	if suspension.Until.IsZero() {
		return quotaResumeFailed
	}
	return quotaResumeLater
}

// quotaResumeUserVerdict yields to a decision that only the user can make.
func (s *Service) quotaResumeUserVerdict(ctx context.Context, sessionID string) quotaResumeVerdict {
	questions, err := s.repo.FindActiveClarificationMessagesBySessionID(ctx, sessionID)
	if err != nil {
		return quotaResumeLater
	}
	block, err := s.GetOpenSessionRecoveryBlock(ctx, sessionID)
	if err != nil {
		return quotaResumeLater
	}
	if len(questions) > 0 || block != nil {
		return quotaResumeOver
	}
	if s.executor == nil {
		return quotaResumeReady
	}
	permissions, err := s.executor.ListPendingPermissions(ctx, sessionID)
	if err != nil && !errors.Is(err, executor.ErrExecutionNotFound) {
		return quotaResumeLater
	}
	if len(permissions) > 0 {
		return quotaResumeOver
	}
	return quotaResumeReady
}

// quotaResumeQueueGoesFirst reports a message of the user in a queue that runs
// by itself. Entries that Kandev added follow the resumed turn, and a queue
// that the user parked stays parked.
func (s *Service) quotaResumeQueueGoesFirst(ctx context.Context, session *models.TaskSession) (bool, error) {
	if s.messageQueue == nil {
		return false, nil
	}
	identity, err := s.resolveQueueIdentityForSession(ctx, session)
	if err != nil {
		return false, err
	}
	status, err := s.messageQueue.Snapshot(ctx, identity)
	if err != nil {
		return false, err
	}
	return status.AutoRun && slices.ContainsFunc(status.Entries, isUserQueuedEntry), nil
}

// drainQueueAfterQuotaReset releases the queue before it drains it, because a
// waiting record holds every automatic drain.
func (s *Service) drainQueueAfterQuotaReset(ctx context.Context, delivery *quotaResumeDelivery) {
	session, resumed := delivery.session, delivery.record(models.QuotaResumeResumed)
	stored, err := s.replaceQuotaResume(ctx, session.ID, delivery.waiting, resumed)
	if err != nil {
		s.retryQuotaResumeLater(ctx, session.ID)
		return
	}
	if !stored {
		return
	}
	if s.drainQueuedMessageForPromptableSession(ctx, session.ID) {
		s.logger.Info("quota reset reached; sending queued messages",
			zap.String("task_id", session.TaskID), zap.String("session_id", session.ID))
		s.publishQuotaResume(ctx, session.ID)
		return
	}
	stored, err = s.replaceQuotaResume(ctx, session.ID, resumed, delivery.waiting)
	if err != nil || !stored {
		return
	}
	s.settleQuotaResumeDelivery(ctx, delivery, errQuotaResumeNotReady)
}

// quotaResumeHoldsQueue keeps automatic messages away from a provider whose
// limit has not reset. Messages that the user sends explicitly are not held,
// and neither is the queue after the user chose to try the provider now.
func (s *Service) quotaResumeHoldsQueue(ctx context.Context, sessionID string) bool {
	if s.repo == nil {
		return false
	}
	session, err := s.repo.GetTaskSession(ctx, sessionID)
	if err != nil || session == nil {
		return false
	}
	record, ok := models.LoadQuotaResumeRecord(session.Metadata)
	if !ok || record.State != models.QuotaResumeWaiting {
		return false
	}
	suspension, known := s.fixedProfileSuspensionForSession(ctx, session)
	if !known || !suspension.Blocked() {
		return true
	}
	permitted, _ := s.fixedProfileAttemptState(session, suspension)
	return !permitted
}

func (s *Service) deliverQuotaResume(ctx context.Context, delivery *quotaResumeDelivery) error {
	sessionID := delivery.session.ID
	s.recoverAgentPromptStreamIfNeeded(ctx, sessionID)
	executionID, disposition := s.quotaResumeRuntime(ctx, sessionID)
	switch disposition {
	case retainedRuntimeRetryUsable:
		return s.promptQuotaResume(ctx, delivery, promptTaskOptions{
			liveExecutionFence: &promptTaskLiveExecutionFence{
				executionID:    executionID,
				nativeID:       delivery.waiting.NativeConversationID,
				identity:       continuationSessionIdentity(delivery.session),
				workflowStepID: delivery.waiting.WorkflowStepID,
			},
		})
	case retainedRuntimeRetryLost:
		if executionID != "" {
			if err := s.stopContinuationPredecessor(ctx, delivery.session.TaskID, sessionID, executionID); err != nil {
				return err
			}
		}
		return s.restoreForQuotaResume(ctx, delivery)
	default:
		return errQuotaResumeNotReady
	}
}

func (s *Service) quotaResumeRuntime(
	ctx context.Context, sessionID string,
) (string, retainedRuntimeRetryDisposition) {
	executionID, err := s.agentManager.GetExecutionIDForSession(ctx, sessionID)
	if err != nil {
		executionID = ""
	}
	return executionID, s.retainedRuntimeExecutionDisposition(ctx, sessionID, executionID)
}

// restoreForQuotaResume starts a runtime on the recorded provider conversation.
// It fails rather than start a new conversation.
func (s *Service) restoreForQuotaResume(ctx context.Context, delivery *quotaResumeDelivery) error {
	taskID, sessionID := delivery.session.TaskID, delivery.session.ID
	prepareCtx, cancel := context.WithCancel(context.WithValue(ctx, continuationOwnedContextKey{}, true))
	delivery.releaseTimeout = time.AfterFunc(quotaResumePrepareTimeout, cancel).Stop
	defer func() {
		// The accepted turn outlives this call and keeps the context.
		if !delivery.accepted {
			delivery.releaseTimeout()
			cancel()
		}
	}()
	restored := ""
	execution, err := s.resumeTaskSessionWithContinuation(prepareCtx, taskID, sessionID,
		executor.ResumeOptions{
			RequiredNativeConversationID: delivery.waiting.NativeConversationID,
			Origin:                       string(launchOriginAutomatic),
		},
		func(promptCtx context.Context, attempt *resumeAttempt, _ *executor.TaskExecution) error {
			restored = attempt.execution()
			return s.promptQuotaResume(promptCtx, delivery, promptTaskOptions{resumeAttempt: attempt})
		})
	if execution != nil {
		restored = execution.AgentExecutionID
	}
	if err != nil && !delivery.started && ctx.Err() == nil {
		s.parkAfterFailedQuotaRestore(ctx, taskID, sessionID, restored)
	}
	return err
}

// parkAfterFailedQuotaRestore returns the session to the state that it had
// while it waited, so that the user can write and a later attempt can run.
func (s *Service) parkAfterFailedQuotaRestore(ctx context.Context, taskID, sessionID, executionID string) {
	if executionID != "" {
		if err := s.stopContinuationPredecessor(ctx, taskID, sessionID, executionID); err != nil {
			s.logger.Warn("failed to stop runtime after quota resume",
				zap.String("session_id", sessionID), zap.Error(routingerr.SanitizeError(err)))
		}
	}
	guard := s.lockCancelInFlightGuard(sessionID)
	defer guard.release()
	s.updateTaskSessionState(ctx, taskID, sessionID, models.TaskSessionStateWaitingForInput, "", false)
}

func (s *Service) promptQuotaResume(
	ctx context.Context, delivery *quotaResumeDelivery, options promptTaskOptions,
) error {
	options.internalContinuation = true
	options.preservePromptContext = true
	options.disableDispatchRetry = true
	options.requireNonterminalSession = true
	options.reserveTurnUntilDispatch = true
	options.deliverySubmissionID = "quota-resume:" + delivery.waiting.ID
	options.afterDispatchAdmission = func() error { return s.beginQuotaResumeDelivery(ctx, delivery) }
	options.onAccepted = func(string) { s.acceptQuotaResumeDelivery(ctx, delivery) }
	_, err := s.promptTask(ctx, delivery.session.TaskID, delivery.session.ID, quotaResumePrompt, "",
		false, nil, true, launchOriginAutomatic, options)
	return err
}

// beginQuotaResumeDelivery is the last step before provider I/O. The stored
// state decides between this message and a user action that ends the wait.
func (s *Service) beginQuotaResumeDelivery(ctx context.Context, delivery *quotaResumeDelivery) error {
	session := delivery.session
	release := s.acquireLowDiskResumeAdmissionLock(session.ID)
	defer release()
	stored, err := s.replaceQuotaResume(ctx, session.ID, delivery.waiting, delivery.record(models.QuotaResumeSending))
	if err != nil {
		return err
	}
	if !stored {
		return errQuotaResumeChanged
	}
	// The record identity is the message identity, so a repeated attempt does
	// not add a second message to the transcript.
	if s.messageCreator != nil {
		err = s.messageCreator.CreateUserMessageIdempotent(ctx, delivery.waiting.ID, session.TaskID,
			quotaResumePrompt, session.ID, s.reservedPromptTurnID(session.ID),
			map[string]interface{}{quotaResumeMetadataID: delivery.waiting.ID})
	}
	if err != nil {
		_, restoreErr := s.replaceQuotaResume(context.WithoutCancel(ctx), session.ID,
			delivery.record(models.QuotaResumeSending), delivery.waiting)
		return errors.Join(err, restoreErr)
	}
	delivery.started = true
	// The turn cannot end before this returns, so clients never get an older
	// session state after a newer one.
	s.publishQuotaResume(ctx, session.ID)
	return nil
}

func (s *Service) acceptQuotaResumeDelivery(ctx context.Context, delivery *quotaResumeDelivery) {
	delivery.accepted = true
	if delivery.releaseTimeout != nil {
		delivery.releaseTimeout()
	}
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), quotaResumeWriteTimeout)
	defer cancel()
	stored, err := s.replaceQuotaResume(writeCtx, delivery.session.ID,
		delivery.record(models.QuotaResumeSending), delivery.record(models.QuotaResumeResumed))
	if err != nil {
		s.logger.Warn("failed to record accepted quota resume",
			zap.String("session_id", delivery.session.ID), zap.Error(err))
		return
	}
	s.logger.Info("session resumed after quota reset",
		zap.String("task_id", delivery.session.TaskID), zap.String("session_id", delivery.session.ID),
		zap.Bool("recorded", stored))
}

func (s *Service) settleQuotaResumeDelivery(ctx context.Context, delivery *quotaResumeDelivery, err error) {
	sessionID := delivery.session.ID
	if delivery.accepted || ctx.Err() != nil {
		return
	}
	if delivery.started {
		s.stopQuotaResume(ctx, delivery.session, delivery.record(models.QuotaResumeSending),
			models.QuotaResumeReasonDeliveryUnknown)
		return
	}
	if errors.Is(err, errQuotaResumeChanged) {
		// The user action that ended the wait can have left a queued message.
		s.drainQueuedMessageForPromptableSession(ctx, sessionID)
		return
	}
	if err == nil || IsMessageTurnCapacityRefusal(err) || quotaResumeSuspended(err) {
		s.retryQuotaResumeLater(ctx, sessionID)
		return
	}
	s.logger.Warn("quota resume was not sent",
		zap.String("session_id", sessionID), zap.Int("attempt", delivery.waiting.Attempts+1),
		zap.Error(routingerr.SanitizeError(err)))
	if delivery.waiting.Attempts+1 >= quotaResumeMaxAttempts {
		s.stopQuotaResume(ctx, delivery.session, delivery.waiting, models.QuotaResumeReasonNotResumed)
		return
	}
	retry := delivery.waiting
	retry.Attempts++
	retry.ResumeAt = s.quotaResumeNow().Add(quotaResumeRetryDelay)
	stored, storeErr := s.replaceQuotaResume(ctx, sessionID, delivery.waiting, retry)
	if storeErr != nil {
		s.retryQuotaResumeLater(ctx, sessionID)
		return
	}
	if stored {
		s.scheduleQuotaResume(sessionID, retry.ResumeAt)
		s.publishQuotaResume(ctx, sessionID)
	}
}

// quotaResumeSuspended reports that the provider was suspended after the
// session was found ready, and that the suspension ends by itself.
func quotaResumeSuspended(err error) bool {
	var suspended *FixedProfileSuspendedError
	return errors.As(err, &suspended) &&
		quotaResumeSuspensionVerdict(suspended.Suspension) == quotaResumeLater
}

func (s *Service) stopQuotaResume(
	ctx context.Context, session *models.TaskSession,
	current models.QuotaResumeRecord, reason models.QuotaResumeReason,
) {
	stopped := current
	stopped.State = models.QuotaResumeStopped
	stopped.Reason = reason
	stored, err := s.replaceQuotaResume(ctx, session.ID, current, stopped)
	if err != nil || !stored {
		s.logger.Warn("failed to record stopped quota resume",
			zap.String("session_id", session.ID), zap.Bool("changed", err == nil), zap.Error(err))
		return
	}
	s.logger.Info("quota resume stopped", zap.String("task_id", session.TaskID),
		zap.String("session_id", session.ID), zap.String("reason", string(reason)))
	s.publishQuotaResume(ctx, session.ID)
}

func (s *Service) replaceQuotaResume(
	ctx context.Context, sessionID string, current, next models.QuotaResumeRecord,
) (bool, error) {
	store, ok := s.repo.(lowDiskResumeMetadataCAS)
	if !ok {
		return false, errQuotaResumeStoreUnavailable
	}
	return store.SetSessionMetadataKeyIfJSONValue(
		ctx, sessionID, models.SessionMetaKeyQuotaResume, current, next,
	)
}
