---
id: "04-mcp-delivery-mode"
specification_version: 1
title: "MCP delivery mode"
status: done
wave: 2
depends_on:
  - "01-message-status"
finishes_after: []
plan: plan.md
requirements:
  - REQ-TASKS-PARENT-CHILD-MESSAGE-INTERRUPT-001
  - REQ-INTEGRATIONS-EXTERNAL-MCP-004
acceptance_criteria:
  - AC-TASKS-PARENT-CHILD-MESSAGE-INTERRUPT-001.7
  - AC-TASKS-PARENT-CHILD-MESSAGE-INTERRUPT-001.8
  - AC-INTEGRATIONS-EXTERNAL-MCP-004.6
system_design:
  - ../../specs/tasks/system-design/parent-child-message-interrupt.md
  - ../../specs/integrations/system-design/external-mcp-task-conversation.md
---

# Task 04: MCP delivery mode

## Summary

Let other tasks and scripts ask for a message to reach the running turn.

## In scope

- `delivery_mode: "steer"` for `message_task_kandev` and `send_task_message_kandev`.
- Taking the accepted queue entry out for the running turn in the same step.

## Out of scope

- The external HTTP API of `kandev remote`.
- Any change for callers that do not ask for it.

## Acceptance

1. The message is sent once or stays queued, and an unknown outcome is reported without a second delivery.
2. The default delivery mode behaves as before.

## Scenarios

```json
{
  "version": 1,
  "inputs": [
    "apps/backend/internal/orchestrator/steer.go",
    "apps/backend/internal/orchestrator/steer_queued.go",
    "apps/backend/internal/orchestrator/steer_queued_test.go",
    "apps/backend/internal/orchestrator/external_user_follow_up.go",
    "apps/backend/internal/orchestrator/pending_move_reaper.go",
    "apps/backend/internal/mcp/handlers/message_task_steer.go",
    "apps/backend/internal/mcp/handlers/message_task_steer_test.go",
    "apps/backend/internal/mcp/handlers/message_task_operation.go",
    "apps/backend/internal/mcp/handlers/external_task_message.go",
    "apps/backend/internal/mcp/handlers/handlers.go",
    "apps/backend/internal/mcp/server/server.go",
    "apps/backend/internal/mcp/server/external_task_message.go",
    "apps/backend/internal/mcp/server/external_mcp_task_messages_test.go",
    "apps/backend/internal/sysprompt/sysprompt.go",
    "apps/web/e2e/tests/chat/mcp-steer-delivery.spec.ts",
    "apps/backend/internal/mcp/server/handlers_test.go",
    "apps/backend/internal/sysprompt/mcp_discovery_test.go",
    "docs/public/agent-communication.md",
    "docs/public/automation-and-mcp.md",
    "docs/public/coordination.md"
  ],
  "scenarios": [
    {
      "id": "queue-and-steer",
      "ac": [
        "AC-TASKS-PARENT-CHILD-MESSAGE-INTERRUPT-001.7",
        "AC-TASKS-PARENT-CHILD-MESSAGE-INTERRUPT-001.8"
      ],
      "owner": "04-mcp-delivery-mode",
      "setup": "Store a running session and script the dispatch result, older entries, a pending permission and an occupied steer slot.",
      "action": "Accept one message for the running turn in each case.",
      "expected": "The message is sent once or stays queued in order, and an unknown outcome leaves neither a queue entry nor a second send.",
      "check": "(cd apps/backend && go test -race -trimpath ./internal/orchestrator -run 'QueueAndSteer|ExternalUserFollowUp_Steer' -count=1)",
      "surfaces": []
    },
    {
      "id": "mcp-tools",
      "ac": [
        "AC-TASKS-PARENT-CHILD-MESSAGE-INTERRUPT-001.7",
        "AC-TASKS-PARENT-CHILD-MESSAGE-INTERRUPT-001.8",
        "AC-INTEGRATIONS-EXTERNAL-MCP-004.6"
      ],
      "owner": "04-mcp-delivery-mode",
      "setup": "Call both tools with a scripted launcher.",
      "action": "Ask for steer with and without a running turn.",
      "expected": "The answer says sent or queued, or fails with advice that matches the outcome.",
      "check": "(cd apps/backend && go test -trimpath ./internal/mcp/handlers ./internal/mcp/server ./internal/sysprompt -run 'Steer|DeliveryMode|TaskMessage|Discovery' -count=1)",
      "surfaces": []
    },
    {
      "id": "mcp-browser",
      "ac": [
        "AC-INTEGRATIONS-EXTERNAL-MCP-004.6"
      ],
      "owner": "04-mcp-delivery-mode",
      "setup": "Start a task that works for a minute, with the switch on.",
      "action": "Send one message with steer and one without a mode through the external MCP endpoint.",
      "expected": "The first appears once with its status and without a queue entry. The second waits in the queue.",
      "check": "(cd apps/web && pnpm e2e:run --host --no-build tests/chat/mcp-steer-delivery.spec.ts)",
      "surfaces": []
    }
  ]
}
```

## Verification

```bash
(cd apps/backend && go test -race -trimpath ./internal/orchestrator -run 'QueueAndSteer|ExternalUserFollowUp_Steer' -count=1)
(cd apps/backend && go test -trimpath ./internal/mcp/handlers ./internal/mcp/server ./internal/sysprompt -run 'Steer|DeliveryMode|TaskMessage|Discovery' -count=1)
(cd apps/web && pnpm e2e:run --host --no-build tests/chat/mcp-steer-delivery.spec.ts)
```

## Results

```json
[
  {
    "id": "queue-and-steer",
    "attempt": 1,
    "revision": "bd14ac96b",
    "digest": "ef121f46d89127f39bf054883e3cb54b59693d78486382d330db9b6af76703b0",
    "observed": "Each message was sent once or stayed queued in order. An unknown outcome left neither a queue entry nor a second send.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/queue-and-steer.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/queue-and-steer.txt": "a7eea043d6a059061d8dd926ade0b4fdb6421802cfaa452a38c2469ce28f24f0"
    },
    "verdict": "pass"
  },
  {
    "id": "mcp-tools",
    "attempt": 1,
    "revision": "bd14ac96b",
    "digest": "ef121f46d89127f39bf054883e3cb54b59693d78486382d330db9b6af76703b0",
    "observed": "Both tools reported sent, queued, uncertain and not delivered as documented. The default mode was unchanged.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/mcp-tools.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/mcp-tools.txt": "4bc6d7453f3b6c9ad3aae1ddf15533cab92084f858b38e382b6f1eef01a1211f"
    },
    "verdict": "pass"
  },
  {
    "id": "mcp-browser",
    "attempt": 1,
    "revision": "bd14ac96b",
    "digest": "ef121f46d89127f39bf054883e3cb54b59693d78486382d330db9b6af76703b0",
    "observed": "A message with steer reached the running turn, appeared once with its status and left no queue entry. A message without a mode waited in the queue, and a later steer waited behind it.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/browser-desktop.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/browser-desktop.txt": "bce919b3163a2093cb5001f12f7e4ea482f6091a1f791e3e0157b7ce264ad507"
    },
    "verdict": "pass"
  },
  {
    "id": "queue-and-steer",
    "attempt": 2,
    "revision": "a38fffc6c",
    "digest": "129a0fc157840c4c32e76e1cc9204dde0379cc709f067a010e56a00f7db2f99b",
    "observed": "Each message was sent once or stayed queued in order. An unknown outcome left neither a queue entry nor a second send.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/after-rebase/queue-and-steer.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/after-rebase/queue-and-steer.txt": "d18b975de3484d07a554d9b11211dc59cf463f5a837f59b4d607da03904ecb93"
    },
    "verdict": "pass",
    "resolution": "Repeated after a rebase and a review: the earlier result was for older inputs."
  },
  {
    "id": "mcp-tools",
    "attempt": 2,
    "revision": "a38fffc6c",
    "digest": "129a0fc157840c4c32e76e1cc9204dde0379cc709f067a010e56a00f7db2f99b",
    "observed": "Both tools reported sent, queued, uncertain and not delivered as documented. The default mode was unchanged.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/after-rebase/mcp-tools.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/after-rebase/mcp-tools.txt": "6e4a6b489566a8e5a8f6343f4aa798072478489775bb2b04fa9d890f3465d0ec"
    },
    "verdict": "pass",
    "resolution": "Repeated after a rebase and a review: the earlier result was for older inputs."
  },
  {
    "id": "mcp-browser",
    "attempt": 2,
    "revision": "a38fffc6c",
    "digest": "129a0fc157840c4c32e76e1cc9204dde0379cc709f067a010e56a00f7db2f99b",
    "observed": "A message with steer reached the running turn, appeared once with its status and left no queue entry. A message without a mode waited in the queue, and a later steer waited behind it.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/after-rebase/browser-desktop.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/after-rebase/browser-desktop.txt": "f18857fe63ff493a5aa293391bf0acd4c299bc4768d0b431533fefd2a68d86b8"
    },
    "verdict": "pass",
    "resolution": "Repeated after a rebase and a review: the earlier result was for older inputs."
  }
]
```
