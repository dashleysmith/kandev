---
created: 2026-12-25
status: implemented
requirements:
  - REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-001
  - REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-002
  - REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-003
  - REQ-AGENTS-ACP-V2-002
  - REQ-TASKS-PARENT-CHILD-MESSAGE-INTERRUPT-001
  - REQ-INTEGRATIONS-EXTERNAL-MCP-004
system_design:
  - ../../specs/platform/system-design/steered-message-outcome.md
  - ../../specs/agents/system-design/acp-v2-preview.md
  - ../../specs/tasks/system-design/parent-child-message-interrupt.md
  - ../../specs/integrations/system-design/external-mcp-task-conversation.md
legacy_specs: []
---

# Let a message reach the running turn and show what became of it

## Overview

With mid-turn steering on, a message sent while the agent works reaches the agent at once
over ACP v2, over ACP v1 where the agent advertises `_session/steering`, and from other
tasks and scripts through MCP. The message shows what Kandev knows about it.

Task 01 is the shared base. Tasks 02, 03 and 04 are independent of each other, and each
can be left out or proposed separately. This plan covers all four, so leaving one out also
removes its work order and its lines here.

## Scope

### In scope

- A status on the message, set only from the agent's evidence.
- The two protocol ways into a running turn and the MCP delivery mode `steer`.
- The description of the existing switch, which stays off by default.

### Out of scope

- A newer pinned Claude ACP adapter. The status is correct with any version, because it
  follows from the agent's updates.
- A `steer` mode in the external HTTP API of `kandev remote`.
- The explicit same-turn mode and Codex `turn/steer`.

## Technical approach

An adapter that implements `TurnSteerer` hands the message over and reports the outcome as an
event on the message. agentctl, the lifecycle manager and the orchestrator carry the message
ID through, and tell a proven refusal from an unknown outcome. Queue order, admission and the
single steer slot stay as they are. The MCP mode accepts the message into the queue and takes
the same entry out again under the admission lock, so no other drain can send it as well.

| Agent | Way into the turn | Evidence |
| --- | --- | --- |
| ACP v2 | `session/prompt` | During or after the turn, from the order of updates |
| ACP v1 with `_session/steering` | That method | None for `injected`; the message stays at "sent" |
| ACP v1 with `promptQueueing` only | Concurrent `session/prompt`, unchanged | None; the message stays at "sent" |
| Any other agent | None | The message is queued, as before |

## ASCII UI preview

Desktop and phone use the same component above the message.

```text
                            [Taken in during the turn]
                         +-----------------------------+
                         | use the other branch        |
                         +-----------------------------+
```

The label is one of "Sent. The agent has not confirmed it.", "Taken in during the turn",
"Taken in after the turn", "Not delivered. Send it again." and "Delivery unknown. Kandev did
not send it again." The last two use the warning color.

## Work orders

- [x] [Task 01: Status of a steered message](task-01-message-status.md)
- [x] [Task 02: ACP v2](task-02-acp-v2.md)
- [x] [Task 03: ACP v1 steering extension](task-03-acp-v1-extension.md)
- [x] [Task 04: MCP delivery mode](task-04-mcp-delivery-mode.md)

## Verification results

- All scenario checks of the four orders pass. The existing mid-turn steering browser tests
  also pass, including queueing with the switch off.
- Three checks first failed to build, because a file vanished from the shared Go build cache.
  They passed unchanged on the next run. Their first attempt in the Results is that next run.
- A second attempt in the Results is a repeat after a rebase and after two corrections to
  Task 04: a steer always checks what was queued behind it, and it opens no turn.
- Tasks 02, 03 and 04 were each reverted on a copy, and each applied alone to Task 01. The
  packages they touch vet cleanly and their steering tests pass.
- The pinned `golangci-lint` could not read the export data of the local Go toolchain. The
  complexity and length limits were compared with the base by standalone tools: no function
  newly exceeds one. The full Go lint and the web type check are left to CI.

## Risks

A message to an agent that only advertises `promptQueueing` stays at "sent". The label says
that the agent has not confirmed it, which is all the protocol tells.

An ACP v2 turn can stay open for up to 10 seconds after its end while the agent still owes
work on a steered message.
