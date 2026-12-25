package streams

import (
	"context"
	"errors"
)

// EventTypeSteerOutcome reports what became of one message that was sent into
// a running turn. Its Data carries the steer ID and a SteerOutcome. It belongs
// to the message, not to the turn: it never starts, ends or fails a turn.
const EventTypeSteerOutcome = "steer_outcome"

const (
	steerDataID      = "steer_id"
	steerDataOutcome = "steer_outcome"
)

// SteerOutcome is what the adapter could establish about a steered message.
type SteerOutcome string

const (
	// SteerOutcomeInTurn means the agent took the message in before the turn it
	// was sent into ended.
	SteerOutcomeInTurn SteerOutcome = "in_turn"
	// SteerOutcomeAfterTurn means the agent took the message in only after that
	// turn had ended.
	SteerOutcomeAfterTurn SteerOutcome = "after_turn"
	// SteerOutcomeNotDelivered means the agent did not take the message in.
	SteerOutcomeNotDelivered SteerOutcome = "not_delivered"
	// SteerOutcomeUncertain means the message was sent and no answer proves
	// what became of it. Such a message must never be sent again.
	SteerOutcomeUncertain SteerOutcome = "uncertain"
)

// Valid reports whether the outcome is one this build knows.
func (o SteerOutcome) Valid() bool {
	switch o {
	case SteerOutcomeInTurn, SteerOutcomeAfterTurn, SteerOutcomeNotDelivered, SteerOutcomeUncertain:
		return true
	default:
		return false
	}
}

// ErrSteerNotAdmitted means there was no turn to steer into and the message
// was not handed to the agent. Sending it as an ordinary prompt is safe.
var ErrSteerNotAdmitted = errors.New("no running turn accepts the message")

// ErrSteerUncertain means the message may have reached the agent. The caller
// must report it and must not send the message again.
var ErrSteerUncertain = errors.New("delivery into the running turn is unconfirmed")

// Error-detail kinds agentctl answers a refused steer with.
const (
	SteerRefusalNotAdmitted = "steer_not_admitted"
	SteerRefusalUncertain   = "steer_uncertain"
)

type steerIDKey struct{}

// WithSteerID names the steered message so its outcome can be correlated.
func WithSteerID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, steerIDKey{}, id)
}

// SteerID returns the identity set by WithSteerID, or an empty string.
func SteerID(ctx context.Context) string {
	id, _ := ctx.Value(steerIDKey{}).(string)
	return id
}

// NewSteerOutcomeEvent builds the event for one steered message.
func NewSteerOutcomeEvent(sessionID, steerID string, outcome SteerOutcome) AgentEvent {
	return AgentEvent{
		Type: EventTypeSteerOutcome, SessionID: sessionID,
		Data: map[string]any{steerDataID: steerID, steerDataOutcome: string(outcome)},
	}
}

// SteerOutcomeFromData reads the payload of an EventTypeSteerOutcome event.
func SteerOutcomeFromData(data any) (string, SteerOutcome, bool) {
	fields, ok := data.(map[string]any)
	if !ok {
		return "", "", false
	}
	id, _ := fields[steerDataID].(string)
	raw, _ := fields[steerDataOutcome].(string)
	outcome := SteerOutcome(raw)
	return id, outcome, id != "" && outcome.Valid()
}
