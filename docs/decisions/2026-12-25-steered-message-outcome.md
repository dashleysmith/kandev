# ADR-2026-12-25-steered-message-outcome: Report What Became of a Steered Message

**Status:** proposed
**Date:** 2026-12-25
**Area:** backend, frontend, protocol

## Context

[Mid-turn steering](2026-08-04-mid-turn-steering.md) sends a message to an agent
that is still working. The agent decides whether the message joins the running
turn or runs after it. Kandev treated both as success and showed neither, so a
person could not tell whether a correction arrived in time.

That decision also knew only one way in: a second `session/prompt` that takes
over the prompt gate from the first. ACP v2 and the ACP v1 steering extension
let an agent take a message without a second turn owner, and their answers say
more about its fate.

## Decision

- **The message carries its own status.** `steer_status` in the metadata of the
  user message is `sent`, `in_turn`, `after_turn`, `not_delivered` or
  `uncertain`. It is separate from the delivery status, which describes a prompt
  that owns a turn.
- **Only evidence from the agent moves a message beyond `sent`.** Kandev does not
  derive the outcome from an agent name, a version or a capability. An agent that
  gives no evidence leaves the message at `sent`, which claims nothing more.
- **An adapter can own steering.** An adapter that implements `TurnSteerer` hands
  the message over itself. The running turn keeps its only completion owner and
  the prompt gate is not involved. The outcome follows as a `steer_outcome` event
  that belongs to the message and never starts, ends or fails a turn. Other
  adapters keep the concurrent prompt and its handoff.
- **A refusal and an unknown outcome are different answers.** A refusal proves that
  nothing reached the agent, so the message goes once as an ordinary prompt or
  waits in the queue. After an unknown outcome the person is told and nothing is
  sent again.
- **A restart never sends again by itself.** If Kandev stops after it sent a queued
  message and before the send is acknowledged, it does not know the outcome and
  does not send the message again. The message can reach the agent twice only when
  a person then starts the session recovery, which puts it back into the queue as
  it does with any queued message.
- **The existing switch covers it.** `features.claudeMidTurnSteering` keeps its key,
  its default (off) and its meaning: send while the turn runs. Its description now
  names every agent that offers a way in, because eligibility was already
  negotiated and not tied to a provider.

## Consequences

A person sees when a correction came too late and can react. Support for another
protocol is one adapter method and one event, with no change to admission, queue
order or the page.

A message can stay at `sent` for good. This is the case for agents that only
advertise `promptQueueing`, because their protocol does not tell when a prompt was
taken in.

The [explicit same-turn mode](2026-09-27-explicit-same-turn-steering.md) stays a
separate, unimplemented contract. It targets one exact turn and passes the queue
on request. This decision does neither.

## Alternatives Considered

- **Show "steered" once the agent accepts the request.** Rejected: acceptance does
  not tell whether the turn was still running when the message was taken in.
- **Require an adapter version that always takes the message in at once.** Rejected:
  the outcome can be read from the protocol, so no version has to be trusted.
- **Use the existing delivery status.** Rejected: other flows read it as the fate of
  the prompt that owns a turn and would offer a retry.
- **Add a switch of its own.** Rejected: the behavior a person turns on is the same,
  and two switches for it would allow combinations nobody needs.
