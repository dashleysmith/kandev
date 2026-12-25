package acp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"
	"time"

	sdk "github.com/coder/acp-go-sdk"
	"github.com/kandev/kandev/internal/agentctl/types/streams"
	"github.com/stretchr/testify/require"
)

// steeringFakeAgent keeps its first prompt open and answers the steering
// extension as scripted.
type steeringFakeAgent struct {
	*handoffFakeAgent
	advertise bool
	answer    any
	failure   error
	steers    chan json.RawMessage
}

func (f *steeringFakeAgent) Initialize(ctx context.Context, params sdk.InitializeRequest) (sdk.InitializeResponse, error) {
	response, err := f.concurrencyFakeAgent.Initialize(ctx, params)
	if f.advertise {
		response.Meta = map[string]any{"steering": map[string]any{"supported": true}}
	}
	return response, err
}

func (f *steeringFakeAgent) HandleExtensionMethod(ctx context.Context, method string, params json.RawMessage) (any, error) {
	if method != "_session/steering" {
		return nil, sdk.NewMethodNotFound(method)
	}
	f.steers <- params
	if f.answer == nil && f.failure == nil {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return f.answer, f.failure
}

func startSteeringTurn(t *testing.T, fake *steeringFakeAgent) (*Adapter, <-chan error) {
	t.Helper()
	fake.handoffFakeAgent = &handoffFakeAgent{
		entered: make(chan handoffPromptCall, 4), replacementIn: make(chan struct{}), release: make(chan struct{}),
	}
	fake.steers = make(chan json.RawMessage, 4)
	a := newTestAdapter()
	a.agentID = claudeAgentID
	a.normalizer = NewNormalizer(claudeAgentID)
	agentIn, clientOut := io.Pipe()
	clientIn, agentOut := io.Pipe()
	require.NoError(t, a.Connect(clientOut, clientIn))
	_ = sdk.NewAgentSideConnection(fake, agentOut, agentIn)
	t.Cleanup(func() {
		fake.releasePrompts()
		_ = a.Close()
		_ = clientOut.Close()
		_ = agentOut.Close()
	})
	require.NoError(t, a.Initialize(t.Context()))
	_, err := a.NewSession(t.Context(), nil)
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() { done <- a.Prompt(context.Background(), "long running work", nil, 71) }()
	require.Equal(t, 1, awaitPromptCall(t, fake.handoffFakeAgent, "the first prompt").number)
	return a, done
}

func steerOutcomes(a *Adapter) []streams.SteerOutcome {
	var outcomes []streams.SteerOutcome
	for {
		select {
		case event := <-a.updatesCh:
			if id, outcome, ok := streams.SteerOutcomeFromData(event.Data); ok && id == "message-1" {
				outcomes = append(outcomes, outcome)
			}
		default:
			return outcomes
		}
	}
}

func TestSteeringExtensionOutcomes(t *testing.T) {
	for name, tc := range map[string]struct {
		answer  any
		failure error
		want    []streams.SteerOutcome
		wantErr error // nil with refused=false means success
		refused bool
	}{
		// The answer comes before the agent reads the message, so it proves no outcome.
		"injected": {answer: map[string]any{"outcome": "injected"}},
		"started a new turn": {
			answer: map[string]any{"outcome": "startedNewTurn"},
			want:   []streams.SteerOutcome{streams.SteerOutcomeAfterTurn},
		},
		"no turn runs": {
			answer:  map[string]any{"outcome": "promptRequired", "reason": "noRunningTurn"},
			wantErr: streams.ErrSteerNotAdmitted,
		},
		"failed":            {answer: map[string]any{"outcome": "failed"}, refused: true},
		"method is missing": {failure: sdk.NewMethodNotFound("_session/steering"), refused: true},
		"unknown outcome":   {answer: map[string]any{"outcome": "later"}, wantErr: streams.ErrSteerUncertain},
		"unreadable answer": {answer: "injected", wantErr: streams.ErrSteerUncertain},
		// The agent can fail after it took the message in.
		"internal error": {failure: sdk.NewInternalError("boom"), wantErr: streams.ErrSteerUncertain},
		"no answer":      {wantErr: streams.ErrSteerUncertain},
	} {
		t.Run(name, func(t *testing.T) {
			fake := &steeringFakeAgent{advertise: true, answer: tc.answer, failure: tc.failure}
			a, done := startSteeringTurn(t, fake)
			ctx, cancel := context.WithTimeout(streams.WithSteerID(t.Context(), "message-1"), 300*time.Millisecond)
			defer cancel()

			err := a.SteerTurn(ctx, "change of plan", nil)

			switch {
			case tc.wantErr != nil:
				require.ErrorIs(t, err, tc.wantErr)
			case tc.refused:
				require.Error(t, err)
				require.False(t, errors.Is(err, streams.ErrSteerUncertain) || errors.Is(err, streams.ErrSteerNotAdmitted))
			default:
				require.NoError(t, err)
			}
			require.Equal(t, tc.want, steerOutcomes(a))
			require.JSONEq(t, `{
				"sessionId": "session-handoff",
				"prompt": [{"type": "text", "text": "change of plan"}],
				"_meta": {"steering": {"idleBehavior": "promptRequired"}}
			}`, string(<-fake.steers))

			// The running prompt still owns the turn, and nothing else was sent.
			require.Empty(t, fake.steers)
			require.Empty(t, fake.entered)
			select {
			case err := <-done:
				t.Fatalf("the steer ended the running turn: %v", err)
			default:
			}
			fake.releasePrompts()
			require.NoError(t, awaitPromptErr(t, done, "the running turn"))
		})
	}
}

func TestSteeringExtensionIsNegotiated(t *testing.T) {
	a, _ := startSteeringTurn(t, &steeringFakeAgent{})
	require.False(t, a.SupportsTurnSteering())
	require.True(t, a.SupportsSteering(), "prompt queueing stays available")

	for name, meta := range map[string]map[string]any{
		"absent": nil, "wrong shape": {"steering": true}, "not supported": {"steering": map[string]any{"supported": false}},
	} {
		require.False(t, agentAdvertisesSteering(meta), name)
	}
}
