package acpv2

import (
	"testing"
	"time"

	"github.com/kandev/kandev/internal/agentctl/types/streams"
	"github.com/stretchr/testify/require"
)

const steerFixtureID = "message-7"

// runningTurn starts a turn the agent accepted and echoed.
func (f *wireFixture) runningTurn() <-chan error {
	f.t.Helper()
	f.initialize()
	f.newSession(fixtureSession)
	done, request := f.prompt()
	f.state("running", "")
	f.userMessage("first")
	f.reply(request, map[string]any{"messageId": "first"})
	f.chunk(fixtureSession, "answer", "working")
	f.event(streams.EventTypeMessageChunk)
	require.Eventually(f.t, func() bool { return f.adapter.GetOperationID() == "first" }, time.Second, time.Millisecond)
	return done
}

func (f *wireFixture) userMessage(id string) {
	f.t.Helper()
	f.update(fixtureSession, map[string]any{
		"sessionUpdate": "user_message", "messageId": id,
		"content": []map[string]any{{"type": "text", "text": "prompt"}},
	})
}

func (f *wireFixture) steer() peerFrame {
	f.t.Helper()
	require.NoError(f.t, f.adapter.SteerTurn(streams.WithSteerID(f.ctx, steerFixtureID), "use the other file", nil))
	request := f.read("session/prompt")
	require.Equal(f.t, steerFixtureID, request.Params["idempotencyKey"])
	require.Equal(f.t, fixtureSession, request.Params["sessionId"])
	return request
}

func (f *wireFixture) steerOutcome(want streams.SteerOutcome) {
	f.t.Helper()
	id, outcome, ok := streams.SteerOutcomeFromData(f.event(streams.EventTypeSteerOutcome).Data)
	require.True(f.t, ok)
	require.Equal(f.t, steerFixtureID, id)
	require.Equal(f.t, want, outcome)
}

// completes asserts the turn ends exactly once, on the generation it started
// with, and that the adapter accepts the next prompt.
func (f *wireFixture) completes(done <-chan error, reason string) {
	f.t.Helper()
	outcome := f.event(streams.EventTypeComplete)
	require.Equal(f.t, uint64(27), outcome.PromptGeneration)
	require.Equal(f.t, "first", outcome.OperationID)
	require.Equal(f.t, reason, outcome.Data["stop_reason"])
	require.NoError(f.t, f.wait(done))
	next, request := f.prompt()
	f.userMessage("next")
	f.reply(request, map[string]any{"messageId": "next"})
	f.state("running", "")
	f.state("idle", "end_turn")
	f.event(streams.EventTypeComplete)
	require.NoError(f.t, f.wait(next))
}

func (f *wireFixture) stillRuns(done <-chan error) {
	f.t.Helper()
	select {
	case err := <-done:
		f.t.Fatalf("turn ended early: %v", err)
	case event := <-f.adapter.Updates():
		f.t.Fatalf("unexpected event while the turn is open: %+v", event)
	case <-time.After(30 * time.Millisecond):
	}
}

// goesIdleAndHolds sends an idle that must not end the turn yet.
func (f *wireFixture) goesIdleAndHolds(done <-chan error) {
	f.t.Helper()
	f.state("idle", "end_turn")
	require.Eventually(f.t, func() bool {
		f.adapter.mu.Lock()
		defer f.adapter.mu.Unlock()
		return f.adapter.turn != nil && f.adapter.turn.held
	}, 2*time.Second, time.Millisecond)
	f.stillRuns(done)
}

func TestSteerJoinsTheRunningTurn(t *testing.T) {
	for name, answer := range map[string]func(*wireFixture, peerFrame){
		"echo first": func(f *wireFixture, request peerFrame) {
			f.userMessage("second")
			f.reply(request, map[string]any{"messageId": "second"})
		},
		"answer first": func(f *wireFixture, request peerFrame) {
			f.reply(request, map[string]any{"messageId": "second"})
			f.steerOutcome(streams.SteerOutcomeInTurn)
			f.userMessage("second")
		},
		"no echo": func(f *wireFixture, request peerFrame) {
			f.reply(request, map[string]any{"messageId": "second"})
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newWireFixture(t)
			done := f.runningTurn()
			answer(f, f.steer())
			if name != "answer first" {
				f.steerOutcome(streams.SteerOutcomeInTurn)
			}
			f.stillRuns(done)
			f.state("idle", "end_turn")
			f.completes(done, "end_turn")
		})
	}
}

// The agent may answer after the idle although it folded the message in before.
// The echo places it, and the turn needs no further idle.
func TestSteerAnsweredAfterIdleButEchoedBefore(t *testing.T) {
	f := newWireFixture(t)
	done := f.runningTurn()
	request := f.steer()
	f.userMessage("second")
	f.goesIdleAndHolds(done)
	f.reply(request, map[string]any{"messageId": "second"})
	f.steerOutcome(streams.SteerOutcomeInTurn)
	f.completes(done, "end_turn")
}

// An agent may keep the message until the turn is over. Its answer then still
// belongs to the open turn, and the message is not reported as taken in.
func TestSteerRunsAfterTheTurn(t *testing.T) {
	for name, takeIn := range map[string]func(*wireFixture, peerFrame){
		"inserted before running": func(f *wireFixture, request peerFrame) {
			f.userMessage("second")
			f.reply(request, map[string]any{"messageId": "second"})
			f.steerOutcome(streams.SteerOutcomeAfterTurn)
			f.state("running", "")
		},
		"running before inserted": func(f *wireFixture, request peerFrame) {
			f.state("running", "")
			f.reply(request, map[string]any{"messageId": "second"})
			f.userMessage("second")
			f.steerOutcome(streams.SteerOutcomeAfterTurn)
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newWireFixture(t)
			done := f.runningTurn()
			request := f.steer()
			f.goesIdleAndHolds(done)
			f.state("idle", "end_turn")
			f.stillRuns(done)
			require.ErrorIs(t, f.adapter.SteerTurn(f.ctx, "third", nil), streams.ErrSteerNotAdmitted)
			takeIn(f, request)
			f.chunk(fixtureSession, "second-answer", "done")
			require.Equal(t, uint64(27), promptGenerationOf(f))
			f.state("idle", "end_turn")
			f.completes(done, "end_turn")
		})
	}
}

// The agent's answer can follow the end of the turn at once. It must not
// overtake that end, or the message would count as taken in during the turn.
func TestSteerAnswerDoesNotOvertakeTheEndOfTheTurn(t *testing.T) {
	for range 25 {
		f := newWireFixture(t)
		done := f.runningTurn()
		request := f.steer()
		f.state("idle", "end_turn")
		f.reply(request, map[string]any{"messageId": "second"})
		f.userMessage("second")
		f.steerOutcome(streams.SteerOutcomeAfterTurn)
		f.state("running", "")
		f.state("idle", "end_turn")
		f.completes(done, "end_turn")
	}
}

func promptGenerationOf(f *wireFixture) uint64 {
	chunk := f.event(streams.EventTypeMessageChunk)
	require.Equal(f.t, "done", chunk.Text)
	return chunk.PromptGeneration
}

func TestSteerRefusedByTheAgentLeavesTheTurnRunning(t *testing.T) {
	for _, idleFirst := range []bool{false, true} {
		f := newWireFixture(t)
		done := f.runningTurn()
		request := f.steer()
		if idleFirst {
			f.goesIdleAndHolds(done)
		}
		f.send(map[string]any{"id": request.ID, "error": map[string]any{"code": -32800, "message": "cancelled"}})
		f.steerOutcome(streams.SteerOutcomeNotDelivered)
		if !idleFirst {
			f.stillRuns(done)
			f.state("idle", "end_turn")
		}
		f.completes(done, "end_turn")
	}
}

func TestSteerIsUncertainWhenTheAgentDisconnects(t *testing.T) {
	f := newWireFixture(t)
	done := f.runningTurn()
	f.steer()
	require.NoError(t, f.peer.Close())
	kinds := map[string]bool{}
	for range 2 {
		event := <-f.adapter.Updates()
		kinds[event.Type] = true
		if event.Type == streams.EventTypeSteerOutcome {
			_, outcome, _ := streams.SteerOutcomeFromData(event.Data)
			require.Equal(t, streams.SteerOutcomeUncertain, outcome)
		}
	}
	require.Equal(t, map[string]bool{streams.EventTypeSteerOutcome: true, streams.EventTypeError: true}, kinds)
	require.ErrorAs(t, f.wait(done), new(*streams.ReportedPromptFailure))
}

func TestSteerHoldEnds(t *testing.T) {
	t.Run("cancelled", func(t *testing.T) {
		f := newWireFixture(t)
		done := f.runningTurn()
		request := f.steer()
		f.goesIdleAndHolds(done)
		cancel := asyncCall(func() error { return f.adapter.Cancel(f.ctx) })
		f.read("session/cancel")
		require.NoError(t, f.wait(cancel))
		f.state("idle", "cancelled")
		f.event(streams.EventTypeComplete)
		require.NoError(t, f.wait(done))
		f.send(map[string]any{"id": request.ID, "error": map[string]any{"code": -32800, "message": "cancelled"}})
		f.steerOutcome(streams.SteerOutcomeNotDelivered)
	})
	t.Run("agent never starts on the message", func(t *testing.T) {
		f := newWireFixture(t)
		f.adapter.steerHold = 20 * time.Millisecond
		done := f.runningTurn()
		f.steer()
		f.state("idle", "end_turn")
		f.event(streams.EventTypeComplete)
		require.NoError(t, f.wait(done))
	})
}

// A failed turn ends at once. The message it left behind must not be taken for
// the prompt of the next turn.
func TestSteerOutlivesAFailedTurn(t *testing.T) {
	f := newWireFixture(t)
	done := f.runningTurn()
	request := f.steer()
	f.state("idle", "error")
	f.event(streams.EventTypeError)
	require.ErrorAs(t, f.wait(done), new(*streams.ReportedPromptFailure))

	next, nextRequest := f.prompt()
	f.userMessage("second")
	f.reply(request, map[string]any{"messageId": "second"})
	f.steerOutcome(streams.SteerOutcomeAfterTurn)
	f.userMessage("next")
	f.reply(nextRequest, map[string]any{"messageId": "next"})
	f.state("running", "")
	f.state("idle", "end_turn")
	require.Equal(t, "next", f.event(streams.EventTypeComplete).OperationID)
	require.NoError(t, f.wait(next))
}

func TestSteerNeedsAnAcceptedRunningTurn(t *testing.T) {
	f := newWireFixture(t)
	require.False(t, f.adapter.SupportsTurnSteering())
	f.initialize()
	require.True(t, f.adapter.SupportsTurnSteering())
	f.newSession(fixtureSession)
	require.ErrorIs(t, f.adapter.SteerTurn(f.ctx, "text", nil), streams.ErrSteerNotAdmitted, "no turn")

	done, request := f.prompt()
	require.ErrorIs(t, f.adapter.SteerTurn(f.ctx, "text", nil), streams.ErrSteerNotAdmitted, "turn not accepted yet")
	f.reply(request, map[string]any{"messageId": "first"})
	f.state("running", "")
	f.state("idle", "end_turn")
	f.event(streams.EventTypeComplete)
	require.NoError(t, f.wait(done))
	require.ErrorIs(t, f.adapter.SteerTurn(f.ctx, "text", nil), streams.ErrSteerNotAdmitted, "turn over")
}
