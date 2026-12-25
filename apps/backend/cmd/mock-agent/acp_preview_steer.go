package main

import (
	"context"
	"strings"
	"time"

	acp "github.com/coder/acp-go-sdk"
	wire "github.com/coder/acp-go-sdk/experimental/v2"
	"github.com/google/uuid"
)

// An ACP v2 agent decides itself when it takes in a prompt that arrives during
// a turn. The first prompt selects one of the two ways for the next prompt.
const (
	previewSteerInTurn    = "/e2e:acp-v2-steer-in-turn"
	previewSteerAfterTurn = "/e2e:acp-v2-steer-after-turn"
)

// previewSteerIdleDelay leaves the client time to see the answer before the
// turn ends.
const previewSteerIdleDelay = 300 * time.Millisecond

// startSteerTurn opens a turn that ends only after the next prompt.
func (p *previewFixture) startSteerTurn(
	ctx context.Context, promptText string,
) (wire.PromptResponse, *acp.RequestError) {
	p.busy, p.steerMode = true, previewSteerInTurn
	if strings.Contains(promptText, previewSteerAfterTurn) {
		p.steerMode = previewSteerAfterTurn
	}
	entry := previewHistoryEntry{ID: uuid.NewString(), Text: "Working on the first message."}
	if err := p.state(ctx, wire.StateRunning, ""); err != nil {
		return wire.PromptResponse{}, err
	}
	if err := p.answer(ctx, entry); err != nil {
		return wire.PromptResponse{}, err
	}
	return wire.PromptResponse{MessageID: wire.MessageID(entry.ID + "-prompt")}, nil
}

// takeSteer inserts a prompt that arrived during the turn, either at once or
// after that turn has ended.
func (p *previewFixture) takeSteer(
	ctx context.Context, promptText string,
) (wire.PromptResponse, *acp.RequestError) {
	traceACP("prompt", string(p.session), map[string]string{"prompt": promptText})
	afterTurn := p.steerMode == previewSteerAfterTurn
	p.steerMode = ""
	if afterTurn {
		if err := p.state(ctx, wire.StateIdle, wire.StopReasonEndTurn); err != nil {
			return wire.PromptResponse{}, err
		}
		if err := p.state(ctx, wire.StateRunning, ""); err != nil {
			return wire.PromptResponse{}, err
		}
	}
	entry := previewHistoryEntry{ID: uuid.NewString(), Text: "The agent got the second message."}
	messageID := wire.MessageID(entry.ID + "-prompt")
	if err := p.update(ctx, wire.MessageUpdate{
		Kind: wire.UpdateUserMessage, MessageID: messageID,
		Content: acp.OptionalValue([]wire.ContentBlock{wire.TextBlock(promptText)}),
	}); err != nil {
		return wire.PromptResponse{}, err
	}
	if err := p.answer(ctx, entry); err != nil {
		return wire.PromptResponse{}, err
	}
	go p.endSteerTurn(p.session)
	return wire.PromptResponse{MessageID: messageID}, nil
}

func (p *previewFixture) endSteerTurn(session wire.SessionID) {
	time.Sleep(previewSteerIdleDelay)
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.busy || p.session != session {
		return
	}
	p.busy = false
	_ = p.state(p.lifecycleCtx, wire.StateIdle, wire.StopReasonEndTurn)
}
