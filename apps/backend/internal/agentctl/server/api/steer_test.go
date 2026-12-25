package api

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kandev/kandev/internal/agentctl/types/streams"
	v1 "github.com/kandev/kandev/pkg/api/v1"
	ws "github.com/kandev/kandev/pkg/websocket"
	"github.com/stretchr/testify/require"
)

type turnSteererAdapter struct {
	promptErrorAdapter
	supported bool
	steerErr  error
	steers    []string
}

func (a *turnSteererAdapter) SupportsTurnSteering() bool { return a.supported }

func (a *turnSteererAdapter) SteerTurn(ctx context.Context, message string, _ []v1.MessageAttachment) error {
	a.steers = append(a.steers, streams.SteerID(ctx)+": "+message)
	return a.steerErr
}

// A steer must never end or fail the turn it was sent into, so its result is
// the answer to the request and nothing on the event stream.
func TestHandleWSPrompt_SteerLeavesTheRunningTurnAlone(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		kind any
	}{
		"handed over":  {},
		"not admitted": {err: streams.ErrSteerNotAdmitted, kind: streams.SteerRefusalNotAdmitted},
		"uncertain":    {err: streams.ErrSteerUncertain, kind: streams.SteerRefusalUncertain},
		"refused":      {err: errors.New("attachment is not readable")},
	} {
		t.Run(name, func(t *testing.T) {
			s := newTestServer(t)
			prompted := make(chan uint64, 1)
			adpt := &turnSteererAdapter{
				promptErrorAdapter: promptErrorAdapter{sessionID: "session-123", prompted: prompted},
				supported:          true, steerErr: tc.err,
			}
			s.procMgr.SetAdapterForTest(adpt)
			msg, _ := ws.NewRequest("req-1", "agent.prompt", PromptRequest{
				Text: "use the other file", PromptGeneration: 42, Steer: true, SteerID: "message-1",
			})

			resp := s.handleWSPrompt(context.Background(), msg)

			require.Equal(t, []string{"message-1: use the other file"}, adpt.steers)
			if tc.err == nil {
				require.Equal(t, ws.MessageTypeResponse, resp.Type)
			} else {
				require.Equal(t, ws.MessageTypeError, resp.Type)
				var payload ws.ErrorPayload
				require.NoError(t, resp.ParsePayload(&payload))
				require.Equal(t, tc.kind, payload.Details["kind"])
			}
			select {
			case event := <-s.procMgr.GetUpdates():
				t.Fatalf("steer emitted an event on the running turn: %+v", event)
			case generation := <-prompted:
				t.Fatalf("steer also ran an ordinary prompt for generation %d", generation)
			case <-time.After(30 * time.Millisecond):
			}
		})
	}
}

func TestTurnSteererForNeedsRequestAndCapability(t *testing.T) {
	capable := &turnSteererAdapter{supported: true}
	_, ok := turnSteererFor(capable, PromptRequest{Steer: true})
	require.True(t, ok)
	_, ok = turnSteererFor(capable, PromptRequest{})
	require.False(t, ok, "an ordinary prompt is never steered")
	_, ok = turnSteererFor(&turnSteererAdapter{}, PromptRequest{Steer: true})
	require.False(t, ok, "an agent without the capability keeps the ordinary path")
}
