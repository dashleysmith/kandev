package api

import (
	"context"
	"errors"
	"time"

	"github.com/kandev/kandev/internal/agentctl/server/adapter"
	"github.com/kandev/kandev/internal/agentctl/types/streams"
	ws "github.com/kandev/kandev/pkg/websocket"
	"go.uber.org/zap"
)

// steerAnswerTimeout bounds how long an adapter may take to hand a message
// over. It stays below the backend's own bound on the request, so the backend
// receives a classified answer instead of a lost one.
const steerAnswerTimeout = 4 * time.Second

func turnSteererFor(adpt adapter.AgentAdapter, req PromptRequest) (adapter.TurnSteerer, bool) {
	if !req.Steer {
		return nil, false
	}
	steerer, ok := adpt.(adapter.TurnSteerer)
	return steerer, ok && steerer.SupportsTurnSteering()
}

// steerRunningTurn hands a message to the agent without touching the running
// turn: the turn's outcome slot, its pending permissions and its completion
// owner stay as they are, whatever becomes of the message.
func (s *Server) steerRunningTurn(
	ctx context.Context, msg *ws.Message, steerer adapter.TurnSteerer, req PromptRequest,
) *ws.Message {
	steerCtx, cancel := context.WithTimeout(streams.WithSteerID(context.WithoutCancel(ctx), req.SteerID), steerAnswerTimeout)
	defer cancel()
	err := steerer.SteerTurn(steerCtx, req.Text, req.Attachments)
	if err == nil {
		resp, _ := ws.NewResponse(msg.ID, msg.Action, PromptResponse{Success: true})
		return resp
	}
	s.logger.Info("message was not handed into the running turn", zap.Error(err))
	var details map[string]interface{}
	switch {
	case errors.Is(err, streams.ErrSteerNotAdmitted):
		details = map[string]interface{}{"kind": streams.SteerRefusalNotAdmitted}
	case errors.Is(err, streams.ErrSteerUncertain):
		details = map[string]interface{}{"kind": streams.SteerRefusalUncertain}
	}
	resp, _ := ws.NewError(msg.ID, msg.Action, ws.ErrorCodeConflict, err.Error(), details)
	return resp
}
