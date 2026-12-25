package client

import (
	"errors"
	"testing"

	"github.com/kandev/kandev/internal/agentctl/types/streams"
	ws "github.com/kandev/kandev/pkg/websocket"
	"github.com/stretchr/testify/require"
)

// Only a request that provably never left may be sent again.
func TestSteerRequestErrorSeparatesUnsentFromUnanswered(t *testing.T) {
	var notSent *RequestNotSentError

	unsent := steerRequestError(&RequestNotSentError{Err: ErrAgentStreamNotConnected})
	require.ErrorAs(t, unsent, &notSent)
	require.NotErrorIs(t, unsent, streams.ErrSteerUncertain)

	unanswered := steerRequestError(errors.New("stream disconnected while waiting for response"))
	require.ErrorIs(t, unanswered, streams.ErrSteerUncertain)
	require.False(t, errors.As(unanswered, &notSent))
}

func TestSteerRefusalError(t *testing.T) {
	refusal := func(kind string) error {
		return steerRefusalError(ws.ErrorPayload{Message: "refused", Details: map[string]interface{}{"kind": kind}})
	}
	var notSent *RequestNotSentError
	require.ErrorAs(t, refusal(streams.SteerRefusalNotAdmitted), &notSent)
	require.ErrorIs(t, refusal(streams.SteerRefusalNotAdmitted), streams.ErrSteerNotAdmitted)
	require.ErrorIs(t, refusal(streams.SteerRefusalUncertain), streams.ErrSteerUncertain)
	require.NoError(t, refusal(streams.PromptRefusalAdmissionDeferred))
}
