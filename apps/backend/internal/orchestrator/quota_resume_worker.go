package orchestrator

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/kandev/kandev/internal/task/models"
)

// quotaResumeInterval is also the distance between two sessions that resume.
const quotaResumeInterval = 5 * time.Second

// quotaResumeWorker holds the resume times of waiting sessions. The session
// metadata is authoritative; this map only says when to look at it.
type quotaResumeWorker struct {
	mu  sync.Mutex
	due map[string]time.Time
	// resuming holds the sessions that were taken from due and are not settled.
	resuming map[string]struct{}
	workers  sync.WaitGroup
	now      func() time.Time
}

// quotaResumeNow reads the wall clock, because a wait can outlast the sleep of
// the machine.
func (s *Service) quotaResumeNow() time.Time {
	if s.quotaResume.now != nil {
		return s.quotaResume.now().UTC()
	}
	return time.Now().Round(0).UTC()
}

func (s *Service) scheduleQuotaResume(sessionID string, at time.Time) {
	s.quotaResume.mu.Lock()
	defer s.quotaResume.mu.Unlock()
	if s.quotaResume.due == nil {
		s.quotaResume.due = make(map[string]time.Time)
	}
	s.quotaResume.due[sessionID] = at
}

func (s *Service) unscheduleQuotaResume(sessionID string) {
	s.quotaResume.mu.Lock()
	defer s.quotaResume.mu.Unlock()
	delete(s.quotaResume.due, sessionID)
}

// quotaResumePending reports a wait without reading the session.
func (s *Service) quotaResumePending(sessionID string) bool {
	s.quotaResume.mu.Lock()
	defer s.quotaResume.mu.Unlock()
	_, waiting := s.quotaResume.due[sessionID]
	_, resuming := s.quotaResume.resuming[sessionID]
	return waiting || resuming
}

// takeDueQuotaResume returns the session that has waited longest past its time.
// The caller settles it with finishQuotaResume.
func (s *Service) takeDueQuotaResume(now time.Time) (string, bool) {
	s.quotaResume.mu.Lock()
	defer s.quotaResume.mu.Unlock()
	next := ""
	for sessionID, at := range s.quotaResume.due {
		if !at.After(now) && (next == "" || at.Before(s.quotaResume.due[next])) {
			next = sessionID
		}
	}
	if next == "" {
		return "", false
	}
	delete(s.quotaResume.due, next)
	if s.quotaResume.resuming == nil {
		s.quotaResume.resuming = make(map[string]struct{})
	}
	s.quotaResume.resuming[next] = struct{}{}
	return next, true
}

func (s *Service) finishQuotaResume(sessionID string) {
	s.quotaResume.mu.Lock()
	defer s.quotaResume.mu.Unlock()
	delete(s.quotaResume.resuming, sessionID)
}

func (s *Service) startQuotaResumeWorker(ctx context.Context) {
	if s.repo == nil || ctx == nil {
		return
	}
	s.loadQuotaResumes(ctx)
	s.quotaResume.workers.Add(1)
	go func() {
		defer s.quotaResume.workers.Done()
		ticker := time.NewTicker(quotaResumeInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.startDueQuotaResume(ctx)
			}
		}
	}()
}

// stopQuotaResumeWorker joins the worker. Its context must be cancelled first.
func (s *Service) stopQuotaResumeWorker() {
	s.quotaResume.workers.Wait()
}

// startDueQuotaResume starts at most one session. The resume has its own
// goroutine, because restoring a runtime can take minutes.
func (s *Service) startDueQuotaResume(ctx context.Context) {
	sessionID, ok := s.takeDueQuotaResume(s.quotaResumeNow())
	if !ok {
		return
	}
	s.quotaResume.workers.Add(1)
	go func() {
		defer s.quotaResume.workers.Done()
		defer s.finishQuotaResume(sessionID)
		s.resumeAfterQuotaReset(ctx, sessionID)
	}()
}

func (s *Service) loadQuotaResumes(ctx context.Context) {
	sessions, err := s.repo.ListActiveTaskSessions(ctx)
	if err != nil {
		s.logger.Warn("failed to load quota resumes at startup", zap.Error(err))
		return
	}
	for _, session := range sessions {
		if session == nil {
			continue
		}
		record, ok := models.LoadQuotaResumeRecord(session.Metadata)
		if !ok {
			continue
		}
		switch record.State {
		case models.QuotaResumeWaiting:
			s.scheduleQuotaResume(session.ID, record.ResumeAt)
		case models.QuotaResumeSending:
			s.stopQuotaResume(ctx, session, *record, models.QuotaResumeReasonDeliveryUnknown)
		case models.QuotaResumeResumed, models.QuotaResumeStopped:
		}
	}
}
