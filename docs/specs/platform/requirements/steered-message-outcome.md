---
status: draft
system: platform
created: 2026-12-25
owners:
  - kandev
---

# Steered message outcome requirements

## Overview

A person can send a message while the agent works. The agent decides whether the message
joins the running turn or runs after it. The person needs to know which of the two
happened, and that the message was neither lost nor sent twice.

[Mid-turn steering](mid-turn-steering.md) owns eligibility, queue order and the runtime
switch. Everything here applies only while `features.claudeMidTurnSteering` is on.

## Terms

- **Steered message:** a message that Kandev sent to the agent during a running turn.
- **Evidence:** an answer or update of the agent that shows when it took the message in.

## Requirements

### REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-001: Status of a steered message

- **AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.1:** While there is no evidence, the message shall say only that it was sent and that the agent has not confirmed it.
- **AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.2:** When there is evidence, the message shall say whether the agent took it in during the turn or after it. The order in which the answer and the evidence arrive shall not matter, and an established outcome shall not change.
- **AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.3:** When the outcome of sending is unknown, the message shall say so. Kandev shall not send it again, queue it or start a turn with it.
- **AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.4:** When the message provably did not reach the agent because no turn accepts it any more, Kandev shall send it once as an ordinary prompt. While the old turn still closes, it shall wait in the queue instead.
- **AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.5:** The status shall belong to the message, survive a reload, and be readable on desktop and phone.

### REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-002: One owner for the running turn

- **AC-PLATFORM-STEERED-MESSAGE-OUTCOME-002.1:** When the adapter hands the message over itself, the running turn shall keep its only completion.
- **AC-PLATFORM-STEERED-MESSAGE-OUTCOME-002.2:** A steer that fails shall not end the running turn, mark it as failed or withdraw its pending requests.

### REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-003: Steering extension of ACP v1

- **AC-PLATFORM-STEERED-MESSAGE-OUTCOME-003.1:** When a v1 agent advertises `_session/steering`, a message sent during its turn shall go through that method. Other v1 agents shall keep their existing behavior.
- **AC-PLATFORM-STEERED-MESSAGE-OUTCOME-003.2:** When the agent answers `promptRequired`, no turn runs any more, and Kandev shall send the message once as an ordinary prompt.
- **AC-PLATFORM-STEERED-MESSAGE-OUTCOME-003.3:** When the agent answers with an error after it may have taken the message in, or with an outcome Kandev does not know, the outcome shall count as unknown.
- **AC-PLATFORM-STEERED-MESSAGE-OUTCOME-003.4:** When the agent answers `injected`, the message shall stay at "sent", because the agent can give that answer before it reads the message.

## Exclusions

- Evidence for agents that only accept overlapping prompts. Their messages stay at "sent".
- Making an agent take a message in at once.
- Targeting one exact turn or passing the queue on request, which belongs to
  [explicit steering](explicit-turn-steering.md).

## Related documents

- [System design](../system-design/steered-message-outcome.md)
- [Decision](../../../decisions/2026-12-25-steered-message-outcome.md)
