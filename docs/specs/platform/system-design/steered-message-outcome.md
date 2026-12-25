---
status: draft
updated: 2026-12-25
system: platform
requirements:
  - REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-001
  - REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-002
  - REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-003
---

# Steered message outcome system design

## Boundary

The orchestrator owns admission and the message status. The agentctl adapter owns the
protocol. They exchange the message, an answer and one event.
[The decision](../../../decisions/2026-12-25-steered-message-outcome.md) records the
alternatives.

| Requirement | Design |
| --- | --- |
| `REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-001` | [Message status](#message-status), [Refusal and unknown outcome](#refusal-and-unknown-outcome) |
| `REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-002` | [Adapter contract](#adapter-contract) |
| `REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-003` | [ACP v1 steering extension](#acp-v1-steering-extension) |

## Adapter contract

An adapter that can hand a message over during a turn implements `adapter.TurnSteerer`.
`SupportsTurnSteering` feeds `supports_turn_steering` on the capability event, which makes
the session eligible beside the existing `promptQueueing` advertisement. It never enables
the prompt handoff of `claudeBackgroundPromptHandoff`.

agentctl routes a prompt request with `steer: true` to `SteerTurn` and answers with its
result. It does not touch the outcome slot of the running turn, its pending requests or its
completion owner. An adapter without the interface keeps the concurrent prompt described in
[mid-turn steering](../requirements/mid-turn-steering.md).

The request carries `steer_id`, the ID of the user message. The adapter reports evidence as
a `steer_outcome` event with that ID and `in_turn`, `after_turn`, `not_delivered` or
`uncertain`. The event belongs to the message and never starts, ends or fails a turn.

## ACP v1 steering extension

The v1 adapter implements the contract when the initialize response carries
`_meta.steering.supported: true`. It calls `_session/steering` with the session ID, the
prompt blocks and `_meta.steering.idleBehavior: "promptRequired"`, so an agent without a
running turn hands the message back and an ordinary prompt owns the answer.

| Answer | Result |
| --- | --- |
| `injected` | No outcome; the message stays at `sent` |
| `startedNewTurn` | `after_turn` |
| `promptRequired` | `ErrSteerNotAdmitted` |
| `failed` | `not_delivered` |
| JSON-RPC error `-32601` or `-32602` | `not_delivered` |
| Any other error, an unreadable answer or an unknown outcome | `ErrSteerUncertain` |

An agent that advertises both this extension and `promptQueueing` is steered through the
extension. The open `session/prompt` keeps the turn, so no handoff takes place.

## Refusal and unknown outcome

| Result of `SteerTurn` | Meaning | What Kandev does |
| --- | --- | --- |
| no error | The message was handed over. | Records `sent`. |
| `streams.ErrSteerNotAdmitted` | Nothing reached the agent. | Sends an ordinary prompt, or queues the message while the turn still closes. |
| `streams.ErrSteerUncertain` | The message may have arrived. | Records `uncertain` and sends nothing. |
| any other error | The agent did not take the message in. | Records `not_delivered` and shows the error. |

A lost connection or an expired wait after the request was written counts as uncertain. The
adapter has 4 seconds to answer, which is less than the backend waits, so the backend
normally receives a classified result.

## Message status

`steer_status` in the metadata of the user message holds the status.
`MessageSteerStatus.Supersedes` orders the writes, because the answer and the event travel
separately: `sent` replaces nothing, `uncertain` replaces only `sent`, and an established
outcome is final. The write checks that the message belongs to the session of the event.

The chat shows the status above the message with the same component on desktop and phone.
`not_delivered` and `uncertain` use the warning color. The delivery status of ordinary
prompts stays separate, because other flows read it as the fate of a prompt that owns a
turn.
