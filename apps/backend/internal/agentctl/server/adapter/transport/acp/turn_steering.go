package acp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/coder/acp-go-sdk"
	"github.com/kandev/kandev/internal/agentctl/server/adapter/transport/shared"
	"github.com/kandev/kandev/internal/agentctl/types/streams"
	v1 "github.com/kandev/kandev/pkg/api/v1"
	"go.uber.org/zap"
)

// The steering extension of ACP v1. An agent advertises it in the metadata of
// its initialize response:
//
//	{"_meta": {"steering": {"supported": true}}}
const (
	steeringMethod       = "_session/steering"
	steeringMetaKey      = "steering"
	steeringSupportedKey = "supported"

	steeringOutcomeInjected       = "injected"
	steeringOutcomePromptRequired = "promptRequired"
	steeringOutcomeStartedNewTurn = "startedNewTurn"
	steeringOutcomeFailed         = "failed"
)

const (
	rpcMethodNotFound = -32601
	rpcInvalidParams  = -32602
)

type steeringRequest struct {
	SessionID string             `json:"sessionId"`
	Prompt    []acp.ContentBlock `json:"prompt"`
	Meta      steeringMeta       `json:"_meta"`
}

type steeringMeta struct {
	Steering steeringOptions `json:"steering"`
}

// steeringOptions asks the agent to hand the message back when no turn runs,
// so an ordinary prompt can own the turn that answers it.
type steeringOptions struct {
	IdleBehavior string `json:"idleBehavior"`
}

type steeringResponse struct {
	Outcome string `json:"outcome"`
	Reason  string `json:"reason,omitempty"`
}

// agentAdvertisesSteering fails closed on a missing or differently shaped
// advertisement.
func agentAdvertisesSteering(meta map[string]any) bool {
	steering, ok := meta[steeringMetaKey].(map[string]any)
	if !ok {
		return false
	}
	supported, _ := steering[steeringSupportedKey].(bool)
	return supported
}

// SupportsTurnSteering reports the negotiated steering extension.
func (a *Adapter) SupportsTurnSteering() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.turnSteering
}

// SteerTurn sends a message into the running turn through the steering
// extension. The running session/prompt stays open and keeps owning the
// completion, so no prompt gate and no handoff is involved.
func (a *Adapter) SteerTurn(ctx context.Context, message string, attachments []v1.MessageAttachment) error {
	blocks, err := a.buildPromptContentBlocks(message, attachments)
	if err != nil {
		return err
	}
	conn, sessionID, ready := a.steeringTarget()
	if !ready || ctx.Err() != nil {
		return streams.ErrSteerNotAdmitted
	}

	ctx, span := shared.TraceProtocolRequest(ctx, shared.ProtocolACP, a.agentID, "steering")
	defer span.End()
	raw, err := conn.CallExtension(ctx, steeringMethod, steeringRequest{
		SessionID: sessionID, Prompt: blocks,
		Meta: steeringMeta{Steering: steeringOptions{IdleBehavior: steeringOutcomePromptRequired}},
	})
	if err != nil {
		span.RecordError(err)
		return steeringCallError(err)
	}
	var response steeringResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		return fmt.Errorf("%w: unreadable steering answer: %w", streams.ErrSteerUncertain, err)
	}
	a.logger.Info("steering answered",
		zap.String("session_id", sessionID),
		zap.String("outcome", response.Outcome),
		zap.String("reason", response.Reason))
	switch response.Outcome {
	case steeringOutcomeInjected:
		// The agent has the message, but may read it only after its current work.
		return nil
	case steeringOutcomeStartedNewTurn:
		a.reportSteerOutcome(ctx, sessionID, streams.SteerOutcomeAfterTurn)
		return nil
	case steeringOutcomePromptRequired:
		return streams.ErrSteerNotAdmitted
	case steeringOutcomeFailed:
		return errors.New("the agent did not take the message in")
	default:
		return fmt.Errorf("%w: unknown steering outcome", streams.ErrSteerUncertain)
	}
}

// steeringTarget returns the connection and session that can take a message
// now. A session that is loading or fenced for a retry cannot.
func (a *Adapter) steeringTarget() (*acp.ClientSideConnection, string, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	conn, sessionID := a.acpConn, a.sessionID
	ready := conn != nil && sessionID != "" && !a.closed && !a.isLoadingSession &&
		(a.nativeRetryFencedConn != conn || a.nativeRetryFencedSessionID != sessionID)
	return conn, sessionID, ready
}

// steeringCallError trusts only answers that rule out any processing. An agent
// can also fail after it took the message in.
func steeringCallError(err error) error {
	var rpcErr *acp.RequestError
	if errors.As(err, &rpcErr) && rpcErr.IsRemoteResponse() &&
		(rpcErr.Code == rpcMethodNotFound || rpcErr.Code == rpcInvalidParams) {
		return errors.New("the agent rejected the steering request")
	}
	return fmt.Errorf("%w: %w", streams.ErrSteerUncertain, err)
}

func (a *Adapter) reportSteerOutcome(ctx context.Context, sessionID string, outcome streams.SteerOutcome) {
	if id := streams.SteerID(ctx); id != "" {
		a.sendUpdate(streams.NewSteerOutcomeEvent(sessionID, id, outcome))
	}
}
