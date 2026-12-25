package acpv2

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"time"

	acp "github.com/coder/acp-go-sdk"
	wire "github.com/coder/acp-go-sdk/experimental/v2"
	"github.com/kandev/kandev/internal/agentctl/server/adapter/transport/shared"
	"github.com/kandev/kandev/internal/agentctl/types/streams"
	v1 "github.com/kandev/kandev/pkg/api/v1"
)

// steerHoldTimeout bounds how long an idle turn waits for the agent to start
// on a steered message it has not finished yet.
const steerHoldTimeout = 10 * time.Second

// steeredMessage is one prompt sent while a turn was running. The agent decides
// whether it joins that turn or runs after it, and its answer to the request
// says only that the message entered the conversation. When it did follows from
// the number of foreground idles seen before the first proof of insertion.
type steeredMessage struct {
	id        string
	turn      *promptTurn
	sentAt    uint64
	messageID string
	// insertedAt is the idle count at insertion, or an upper bound of it while
	// placed is false.
	insertedAt uint64
	placed     bool
}

// steering tracks the steered messages of one adapter.
type steering struct {
	// idles counts the ends of foreground activity.
	idles    uint64
	messages []*steeredMessage
	// echoes holds the idle count at which each user message appeared. It is
	// kept only while messages are tracked.
	echoes map[string]uint64
	// inserted holds the native IDs of all steered messages, so a late echo is
	// never taken for the prompt of a turn.
	inserted map[string]bool
}

// SupportsTurnSteering reports whether the agent takes a prompt while a turn
// runs. Protocol version 2 requires that of every agent with sessions, so there
// is no capability to negotiate.
func (a *Adapter) SupportsTurnSteering() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.info != nil && a.info.ProtocolVersion == 2 &&
		a.info.Capabilities != nil && a.info.Capabilities.Session != nil
}

// SteerTurn sends a message into the running turn. The turn stays the only
// owner of its completion. What the agent did with the message follows as a
// steer outcome event.
func (a *Adapter) SteerTurn(ctx context.Context, message string, attachments []v1.MessageAttachment) error {
	if err := a.acquire(ctx); err != nil {
		return fmt.Errorf("%w: %w", streams.ErrSteerNotAdmitted, err)
	}
	defer a.release()
	a.mu.Lock()
	turn, session := a.steerableTurnLocked(), a.session
	a.mu.Unlock()
	if turn == nil {
		return streams.ErrSteerNotAdmitted
	}
	blocks, err := a.promptContent(session, message, attachments)
	if err != nil {
		return err
	}
	steered := &steeredMessage{id: streams.SteerID(ctx), turn: turn}
	a.mu.Lock()
	if a.steerableTurnLocked() != turn {
		a.mu.Unlock()
		return streams.ErrSteerNotAdmitted
	}
	steered.sentAt = a.steering.idles
	a.steering.messages = append(a.steering.messages, steered)
	a.mu.Unlock()
	go a.sendSteer(steered, blocks)
	return nil
}

// steerableTurnLocked returns the turn a message can join. A turn the agent has
// not accepted yet, or one that already went idle, is not running.
func (a *Adapter) steerableTurnLocked() *promptTurn {
	turn := a.turn
	if turn == nil || turn.messageID == "" || turn.terminal || turn.held ||
		a.blocked || a.attach != nil || turn.ctx.Err() != nil {
		return nil
	}
	return turn
}

func (a *Adapter) sendSteer(steered *steeredMessage, blocks []wire.ContentBlock) {
	key := steered.id
	if key == "" {
		key = rand.Text()
	}
	ctx, span := shared.TraceProtocolRequest(a.ctx, shared.ProtocolACP, a.cfg.AgentID, "prompt")
	defer span.End()
	reply, err := a.client.Prompt(ctx, wire.PromptRequest{
		SessionID: steered.turn.session, Prompt: blocks, IdempotencyKey: &key,
	})
	a.project(func(batch *eventBatch) {
		if err != nil {
			a.dropSteer(steered)
			a.reportSteer(steered, steerFailureOutcome(err), batch)
		} else {
			a.acceptSteer(steered, string(reply.MessageID), batch)
		}
		a.releaseHold(batch)
	})
}

// steerFailureOutcome trusts only an answer from the agent. Every other failure
// leaves open whether the message arrived.
func steerFailureOutcome(err error) streams.SteerOutcome {
	var rpcErr *acp.RequestError
	if errors.As(err, &rpcErr) && rpcErr.IsRemoteResponse() {
		return streams.SteerOutcomeNotDelivered
	}
	return streams.SteerOutcomeUncertain
}

// acceptSteer applies the agent's answer. An answer before any idle proves that
// the message joined the turn. A later one proves nothing by itself, because
// answers and updates have no fixed order; the message's own echo does.
func (a *Adapter) acceptSteer(steered *steeredMessage, messageID string, batch *eventBatch) {
	steered.messageID = messageID
	if messageID != "" {
		if a.steering.inserted == nil {
			a.steering.inserted = make(map[string]bool)
		}
		a.steering.inserted[messageID] = true
	}
	if seen, ok := a.steering.echoes[messageID]; ok {
		a.placeSteer(steered, seen, batch)
		return
	}
	if a.steering.idles == steered.sentAt {
		a.placeSteer(steered, steered.sentAt, batch)
		return
	}
	steered.insertedAt = a.steering.idles
	a.pruneSteers()
}

func (a *Adapter) placeSteer(steered *steeredMessage, idles uint64, batch *eventBatch) {
	steered.insertedAt, steered.placed = idles, true
	outcome := streams.SteerOutcomeAfterTurn
	if idles == steered.sentAt {
		outcome = streams.SteerOutcomeInTurn
	}
	a.reportSteer(steered, outcome, batch)
	a.pruneSteers()
}

func (a *Adapter) reportSteer(steered *steeredMessage, outcome streams.SteerOutcome, batch *eventBatch) {
	if steered.id == "" {
		return
	}
	batch.add(streams.NewSteerOutcomeEvent(string(steered.turn.session), steered.id, outcome))
}

// observeUserMessage attributes a new user message. The first one of a turn is
// its own prompt; with steered messages around, only a message the agent named
// in an answer is attributed to a turn.
func (a *Adapter) observeUserMessage(messageID string, batch *eventBatch) {
	if a.steering.inserted[messageID] || len(a.steering.messages) > 0 {
		a.observeSteerEcho(messageID, batch)
		return
	}
	if a.turn != nil && a.turn.userMessage == "" {
		a.turn.userMessage = messageID
		a.settleTurn(a.turn, batch)
	}
}

func (a *Adapter) observeSteerEcho(messageID string, batch *eventBatch) {
	if len(a.steering.messages) == 0 {
		return
	}
	if a.steering.echoes == nil {
		a.steering.echoes = make(map[string]uint64)
	}
	a.steering.echoes[messageID] = a.steering.idles
	for _, steered := range a.steering.messages {
		if steered.messageID == messageID && !steered.placed {
			a.placeSteer(steered, a.steering.idles, batch)
			break
		}
	}
	a.releaseHold(batch)
}

func (a *Adapter) dropSteer(steered *steeredMessage) {
	a.steering.messages = slices.DeleteFunc(a.steering.messages, func(other *steeredMessage) bool {
		return other == steered
	})
	a.pruneSteers()
}

// pruneSteers forgets answered messages whose turn is over.
func (a *Adapter) pruneSteers() {
	a.steering.messages = slices.DeleteFunc(a.steering.messages, func(steered *steeredMessage) bool {
		return a.turn != steered.turn && steered.messageID != ""
	})
	if len(a.steering.messages) == 0 {
		a.steering.echoes = nil
	}
}

// steersPending reports whether the agent still owes work on a message sent
// into the turn: it was not answered, or no idle followed its insertion.
func (a *Adapter) steersPending(turn *promptTurn) bool {
	return slices.ContainsFunc(a.steering.messages, func(steered *steeredMessage) bool {
		return steered.turn == turn && (steered.messageID == "" || steered.insertedAt >= a.steering.idles)
	})
}

// holdForSteers keeps a cleanly finished turn open while the agent still owes
// work on a steered message, so that work ends in the same single completion.
// Any other outcome ends the turn at once.
func (a *Adapter) holdForSteers(turn *promptTurn) bool {
	if turn.holdExpired || wire.StopReason(turn.stopReason) != wire.StopReasonEndTurn || !a.steersPending(turn) {
		return false
	}
	turn.held, turn.active, turn.terminal = true, false, false
	turn.holds++
	hold := turn.holds
	time.AfterFunc(a.steerHold, func() {
		a.project(func(batch *eventBatch) {
			if a.turn == turn && turn.held && turn.holds == hold {
				turn.holdExpired = true
				a.releaseHold(batch)
			}
		})
	})
	return true
}

// releaseHold finishes a held turn with its original outcome once no steered
// message keeps it open.
func (a *Adapter) releaseHold(batch *eventBatch) {
	turn := a.turn
	if turn == nil || !turn.held || (!turn.holdExpired && a.steersPending(turn)) {
		return
	}
	turn.held, turn.terminal = false, true
	a.settleTurn(turn, batch)
}
