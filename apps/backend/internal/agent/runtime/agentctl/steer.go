package client

import (
	"errors"
	"fmt"

	"github.com/kandev/kandev/internal/agentctl/types/streams"
	ws "github.com/kandev/kandev/pkg/websocket"
)

// steerRequestError classifies a steer request without an answer. Only a
// request that was provably never written may be sent again.
func steerRequestError(err error) error {
	var notSent *RequestNotSentError
	if errors.As(err, &notSent) {
		return fmt.Errorf("steer request failed: %w", err)
	}
	return fmt.Errorf("steer request failed: %w: %w", streams.ErrSteerUncertain, err)
}

// steerRefusalError maps agentctl's answer to a refused steer, or returns nil
// when the answer carries another kind of error.
func steerRefusalError(payload ws.ErrorPayload) error {
	kind, _ := payload.Details["kind"].(string)
	switch kind {
	case streams.SteerRefusalNotAdmitted:
		return &RequestNotSentError{Err: streams.ErrSteerNotAdmitted}
	case streams.SteerRefusalUncertain:
		return fmt.Errorf("steer failed: %s: %w", payload.Message, streams.ErrSteerUncertain)
	default:
		return nil
	}
}
