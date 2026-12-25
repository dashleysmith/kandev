package handlers

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"github.com/kandev/kandev/internal/orchestrator/dto"
	"github.com/kandev/kandev/internal/task/repository/repoerrors"
	taskservice "github.com/kandev/kandev/internal/task/service"
	ws "github.com/kandev/kandev/pkg/websocket"
)

// wsCancelQuotaResume ends the wait for a quota reset, or dismisses its result.
func (h *Handlers) wsCancelQuotaResume(ctx context.Context, msg *ws.Message) (*ws.Message, error) {
	var req struct {
		SessionID     string `json:"session_id"`
		QuotaResumeID string `json:"quota_resume_id"`
	}
	if err := msg.ParsePayload(&req); err != nil {
		return ws.NewError(msg.ID, msg.Action, ws.ErrorCodeBadRequest, "Invalid payload: "+err.Error(), nil)
	}
	if req.SessionID == "" || req.QuotaResumeID == "" {
		return ws.NewError(msg.ID, msg.Action, ws.ErrorCodeValidation, "session_id and quota_resume_id are required", nil)
	}
	err := h.service.CancelQuotaResume(ctx, req.SessionID, req.QuotaResumeID)
	switch {
	case err == nil:
		return ws.NewResponse(msg.ID, msg.Action, dto.SuccessResponse{Success: true})
	case taskservice.IsForbidden(err):
		return ws.NewError(msg.ID, msg.Action, ws.ErrorCodeForbidden, "Session control permission required", nil)
	case errors.Is(err, repoerrors.ErrTaskNotFound):
		return ws.NewError(msg.ID, msg.Action, ws.ErrorCodeNotFound, "Session not found", nil)
	default:
		h.logger.Error("failed to cancel quota resume", zap.String("session_id", req.SessionID), zap.Error(err))
		return ws.NewError(msg.ID, msg.Action, ws.ErrorCodeInternalError, "Failed to cancel the wait for the quota reset", nil)
	}
}
