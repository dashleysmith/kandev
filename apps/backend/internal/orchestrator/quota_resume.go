package orchestrator

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kandev/kandev/internal/agent/runtime/routingerr"
	"github.com/kandev/kandev/internal/orchestrator/watcher"
	"github.com/kandev/kandev/internal/task/models"
)

const (
	// quotaResumeDelay leaves the provider time to apply the reset.
	quotaResumeDelay        = time.Minute
	quotaResumeMaxWait      = 32 * 24 * time.Hour
	quotaResumeWriteTimeout = 5 * time.Second
	quotaResumeWriteTries   = 3
)

// quotaResumeSettled are the states that the session notice shows. No Kandev
// prompt is in flight in either of them.
var quotaResumeSettled = []models.QuotaResumeState{models.QuotaResumeWaiting, models.QuotaResumeStopped}

// armQuotaResume records the wait for a reported quota reset while a failed
// turn settles. It reports whether it stored a record.
func (s *Service) armQuotaResume(ctx context.Context, data watcher.AgentEventData) bool {
	if s.repo == nil || data.SessionID == "" || data.RecoveryDisposition == stopReasonCancelled ||
		s.isCancelInFlight(data.SessionID) {
		return false
	}
	failure := s.classifyKanbanFailure(data)
	if !isCertainQuotaFailure(failure) {
		return false
	}
	session, err := s.repo.GetTaskSession(ctx, data.SessionID)
	if err != nil || session == nil {
		return false
	}
	previous, _ := models.LoadQuotaResumeRecord(session.Metadata)
	record, ok := nextQuotaResumeRecord(previous, failure, s.quotaResumeNow())
	if !ok {
		return false
	}
	stepID, eligible, err := s.quotaResumeEligible(ctx, session)
	if err != nil {
		s.logger.Warn("failed to check quota resume", zap.String("session_id", session.ID), zap.Error(err))
	}
	if err != nil || !eligible {
		return false
	}
	record.ID = uuid.NewString()
	record.WorkflowStepID = stepID
	record.NativeConversationID = continuationNativeID(session)
	stored, err := s.storeQuotaResume(ctx, session, record)
	if err != nil || !stored {
		s.logger.Warn("failed to store quota resume",
			zap.String("session_id", session.ID), zap.Bool("changed", err == nil), zap.Error(err))
		return false
	}
	s.logger.Info("quota resume recorded",
		zap.String("task_id", session.TaskID), zap.String("session_id", session.ID),
		zap.String("state", string(record.State)), zap.String("reason", string(record.Reason)),
		zap.Time("resume_at", record.ResumeAt))
	if record.State == models.QuotaResumeWaiting {
		s.scheduleQuotaResume(session.ID, record.ResumeAt)
	}
	return true
}

func isCertainQuotaFailure(failure *routingerr.Error) bool {
	return failure != nil && failure.Code == routingerr.CodeQuotaLimited && failure.Confidence == routingerr.ConfHigh
}

// nextQuotaResumeRecord decides what a usage limit means for the session. A
// limit that stops a turn resumed by Kandev needs a later reset time, so that
// the session cannot resume in a loop.
func nextQuotaResumeRecord(
	previous *models.QuotaResumeRecord,
	failure *routingerr.Error,
	now time.Time,
) (models.QuotaResumeRecord, bool) {
	// An accepted prompt removes a settled record, so one that is still here
	// belongs to a repeated delivery of this failure.
	if previous != nil && slices.Contains(quotaResumeSettled, previous.State) {
		return models.QuotaResumeRecord{}, false
	}
	known := failure.ResetHint != nil && failure.ResetHint.After(now) &&
		!failure.ResetHint.After(now.Add(quotaResumeMaxWait))
	if previous != nil && (!known || !laterQuotaReset(previous.ResetAt, failure)) {
		return models.QuotaResumeRecord{
			State: models.QuotaResumeStopped, ResetAt: previous.ResetAt, ResumeAt: previous.ResumeAt,
			Reason: models.QuotaResumeReasonNoNewResetTime,
		}, true
	}
	if !known {
		return models.QuotaResumeRecord{}, false
	}
	resetAt := failure.ResetHint.UTC()
	return models.QuotaResumeRecord{
		State: models.QuotaResumeWaiting, ResetAt: resetAt, ResumeAt: resetAt.Add(quotaResumeDelay),
	}, true
}

// laterQuotaReset compares the reported reset with the one already waited for.
// A clock time without a date that has passed is read as the next day, so the
// same clock time a day later is not a new reset.
func laterQuotaReset(previous time.Time, failure *routingerr.Error) bool {
	distance := failure.ResetHint.Sub(previous)
	if distance <= 0 {
		return false
	}
	return !failure.ResetHintInferred || distance < 23*time.Hour || distance > 25*time.Hour
}

// quotaResumeEligible checks what must hold when a wait starts and when it
// ends. A session that the user stopped waits for the user. It returns the
// current workflow step of the task.
func (s *Service) quotaResumeEligible(ctx context.Context, session *models.TaskSession) (string, bool, error) {
	if session.IsPassthrough || continuationNativeID(session) == "" ||
		s.agentManager == nil || s.isDynamicPromptSession(session) || sessionHasWakeupHold(session) {
		return "", false, nil
	}
	task, err := s.repo.GetTask(ctx, session.TaskID)
	if err != nil || task == nil || task.ArchivedAt != nil || task.IsFromOffice ||
		models.IsAutomationTaskOrigin(task.Origin) {
		return "", false, err
	}
	profile, err := s.agentManager.ResolveAgentProfile(ctx, session.AgentProfileID)
	if err != nil || profile == nil || !profile.ResumeAfterQuotaReset {
		return "", false, err
	}
	return task.WorkflowStepID, true, nil
}

// surfaceQuotaResumeSuspension records the provider suspension that the same
// failure opened, so that the session shows one notice with both of them.
func (s *Service) surfaceQuotaResumeSuspension(ctx context.Context, sessionID string) {
	s.queueDrainBlockedByFixedProfile(ctx, sessionID)
}

// CancelQuotaResume ends a wait, or dismisses its result. It does nothing when
// the wait already ended or id names an older one.
func (s *Service) CancelQuotaResume(ctx context.Context, sessionID, id string) error {
	if err := s.authorizeSessionControl(ctx, sessionID); err != nil {
		return err
	}
	return s.removeQuotaResume(ctx, sessionID, func(record *models.QuotaResumeRecord) bool {
		return id == record.ID && slices.Contains(quotaResumeSettled, record.State)
	})
}

// endQuotaResume forgets the wait and also that the current turn was resumed.
func (s *Service) endQuotaResume(ctx context.Context, sessionID string) {
	s.endQuotaResumeWhere(ctx, sessionID, func(*models.QuotaResumeRecord) bool { return true })
}

// endPendingQuotaResume ends a wait before its session is stopped, because a
// session can wait without a runtime to stop.
func (s *Service) endPendingQuotaResume(ctx context.Context, sessionID string) {
	if s.quotaResumePending(sessionID) {
		s.endQuotaResume(ctx, sessionID)
	}
}

// endSettledQuotaResume ends a wait that has not reached the provider and
// leaves the record of a turn that Kandev resumed.
func (s *Service) endSettledQuotaResume(ctx context.Context, sessionID string) {
	s.endQuotaResumeWhere(ctx, sessionID, func(record *models.QuotaResumeRecord) bool {
		return slices.Contains(quotaResumeSettled, record.State)
	})
}

// endResumedQuotaTurn forgets that Kandev resumed the turn that completed. A
// runtime that becomes ready without a turn does not end a wait.
func (s *Service) endResumedQuotaTurn(ctx context.Context, sessionID string) {
	s.endQuotaResumeWhere(ctx, sessionID, func(record *models.QuotaResumeRecord) bool {
		return record.State == models.QuotaResumeResumed
	})
}

func (s *Service) endQuotaResumeWhere(
	ctx context.Context, sessionID string, ends func(*models.QuotaResumeRecord) bool,
) {
	if s.repo == nil || sessionID == "" {
		return
	}
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), quotaResumeWriteTimeout)
	defer cancel()
	if err := s.removeQuotaResume(writeCtx, sessionID, ends); err != nil {
		s.logger.Warn("failed to end quota resume", zap.String("session_id", sessionID), zap.Error(err))
	}
}

func (s *Service) removeQuotaResume(
	ctx context.Context, sessionID string, ends func(*models.QuotaResumeRecord) bool,
) error {
	for range quotaResumeWriteTries {
		session, err := s.repo.GetTaskSession(ctx, sessionID)
		if errors.Is(err, models.ErrTaskSessionNotFound) || (err == nil && session == nil) {
			return nil
		}
		if err != nil {
			return err
		}
		record, ok := models.LoadQuotaResumeRecord(session.Metadata)
		if !ok || !ends(record) {
			return nil
		}
		store, ok := s.repo.(lowDiskResumeMetadataCAS)
		if !ok {
			return errQuotaResumeStoreUnavailable
		}
		removed, err := store.RemoveSessionMetadataKeyIfJSONValue(
			ctx, sessionID, models.SessionMetaKeyQuotaResume, session.Metadata[models.SessionMetaKeyQuotaResume],
		)
		if err != nil {
			return err
		}
		if !removed {
			continue
		}
		s.logger.Info("quota resume ended",
			zap.String("session_id", sessionID), zap.String("state", string(record.State)))
		if slices.Contains(quotaResumeSettled, record.State) {
			s.unscheduleQuotaResume(sessionID)
			s.publishQuotaResume(ctx, sessionID)
		}
		return nil
	}
	return errQuotaResumeChanged
}

// storeQuotaResume replaces the record that session was loaded with.
func (s *Service) storeQuotaResume(
	ctx context.Context, session *models.TaskSession, record models.QuotaResumeRecord,
) (bool, error) {
	store, ok := s.repo.(lowDiskResumeMetadataCAS)
	if !ok {
		return false, errQuotaResumeStoreUnavailable
	}
	current, exists := session.Metadata[models.SessionMetaKeyQuotaResume]
	if !exists {
		return store.SetSessionMetadataKeyIfAbsent(ctx, session.ID, models.SessionMetaKeyQuotaResume, record)
	}
	return store.SetSessionMetadataKeyIfJSONValue(ctx, session.ID, models.SessionMetaKeyQuotaResume, current, record)
}

// publishQuotaResume sends the record to clients without a state change. An
// absent record is sent as null, so that a client drops the one it holds.
func (s *Service) publishQuotaResume(ctx context.Context, sessionID string) {
	session, err := s.repo.GetTaskSession(ctx, sessionID)
	if err != nil || session == nil {
		return
	}
	published := *session
	published.Metadata = make(map[string]interface{}, len(session.Metadata)+1)
	published.Metadata[models.SessionMetaKeyQuotaResume] = nil
	for key, value := range session.Metadata {
		published.Metadata[key] = value
	}
	s.publishTaskSessionStateChanged(ctx, session.TaskID, session.ID, session.State, session.State,
		session.ErrorMessage, &published.UpdatedAt, &published)
}
