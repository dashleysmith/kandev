---
id: "01-message-status"
specification_version: 1
title: "Status of a steered message"
status: done
wave: 1
depends_on: []
finishes_after: []
plan: plan.md
requirements:
  - REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-001
  - REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-002
acceptance_criteria:
  - AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.1
  - AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.2
  - AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.3
  - AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.4
  - AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.5
  - AC-PLATFORM-STEERED-MESSAGE-OUTCOME-002.1
  - AC-PLATFORM-STEERED-MESSAGE-OUTCOME-002.2
system_design:
  - ../../specs/platform/system-design/steered-message-outcome.md
---

# Task 01: Status of a steered message

## Summary

Give a message that was sent into a running turn a status of its own, and let an adapter own the way into the turn.

## In scope

- The adapter contract, the outcome event and the error kinds between agentctl and the backend.
- The status on the user message and its label in every supported language.
- One ordinary prompt or queue entry after a proven refusal, and nothing after an unknown outcome.
- The description of `features.claudeMidTurnSteering`.

## Out of scope

- Any adapter that implements the contract.
- Eligibility, queue order and the default of the switch.

## Acceptance

1. The status never claims more than the agent proved, in any order of arrival.
2. A steer leaves the running turn, its outcome and its pending requests alone.

## Scenarios

```json
{
  "version": 1,
  "inputs": [
    "apps/backend/internal/agentctl/types/streams/steer.go",
    "apps/backend/internal/agentctl/server/adapter/adapter.go",
    "apps/backend/internal/agentctl/server/api/steer.go",
    "apps/backend/internal/agentctl/server/api/steer_test.go",
    "apps/backend/internal/agent/runtime/agentctl/steer.go",
    "apps/backend/internal/agent/runtime/agentctl/steer_test.go",
    "apps/backend/internal/agent/runtime/lifecycle/session.go",
    "apps/backend/internal/agent/runtime/lifecycle/session_steer_test.go",
    "apps/backend/internal/orchestrator/steer.go",
    "apps/backend/internal/orchestrator/steer_test.go",
    "apps/backend/internal/orchestrator/turn_activity.go",
    "apps/backend/internal/runtimeflags/registry.go",
    "apps/backend/internal/task/handlers/message_handlers.go",
    "apps/backend/internal/task/handlers/message_steer_status_test.go",
    "apps/backend/internal/task/models/models.go",
    "apps/backend/internal/task/service/service_messages.go",
    "apps/backend/internal/task/service/service_message_steer_status_test.go",
    "apps/web/components/task/chat/messages/chat-message.tsx",
    "apps/web/components/task/chat/messages/chat-message.test.tsx",
    "apps/web/components/task/chat/messages/steer-status-badge.tsx",
    "apps/web/src/locales/en/task.json",
    "apps/web/src/locales/en/chat.json",
    "apps/backend/internal/agent/runtime/agentctl/agent.go",
    "apps/backend/internal/agent/runtime/lifecycle/event_types.go",
    "apps/backend/internal/agent/runtime/lifecycle/events.go",
    "apps/backend/internal/agentctl/ADAPTERS.md",
    "apps/backend/internal/agentctl/server/api/agent.go",
    "apps/backend/internal/agentctl/types/streams/agent.go",
    "apps/backend/internal/backendapp/adapters.go",
    "apps/backend/internal/integration/test_server_test.go",
    "apps/backend/internal/orchestrator/event_handlers_streaming.go",
    "apps/backend/internal/orchestrator/service.go",
    "apps/backend/internal/orchestrator/task_operations_test.go",
    "apps/backend/internal/task/repository/sqlite/agent_delivery_retention_proof.go",
    "apps/web/components/task/chat/use-chat-input-container.test.ts",
    "docs/decisions/2026-12-25-steered-message-outcome.md",
    "docs/specs/platform/requirements/mid-turn-steering.md",
    "apps/web/src/locales/fr/chat.json",
    "apps/web/src/locales/fr/task.json",
    "apps/web/src/locales/ja/chat.json",
    "apps/web/src/locales/ja/task.json",
    "apps/web/src/locales/ko/chat.json",
    "apps/web/src/locales/ko/task.json",
    "apps/web/src/locales/pseudo/chat.json",
    "apps/web/src/locales/pseudo/task.json",
    "apps/web/src/locales/pt-pt/chat.json",
    "apps/web/src/locales/pt-pt/task.json",
    "apps/web/src/locales/zh-cn/chat.json",
    "apps/web/src/locales/zh-cn/task.json",
    "apps/web/src/locales/zh-hk/chat.json",
    "apps/web/src/locales/zh-hk/task.json",
    "apps/web/src/locales/zh-tw/chat.json",
    "apps/web/src/locales/zh-tw/task.json"
  ],
  "scenarios": [
    {
      "id": "refusal-and-uncertainty",
      "ac": [
        "AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.3",
        "AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.4",
        "AC-PLATFORM-STEERED-MESSAGE-OUTCOME-002.1",
        "AC-PLATFORM-STEERED-MESSAGE-OUTCOME-002.2"
      ],
      "owner": "01-message-status",
      "setup": "Script the agent and agentctl to accept, refuse, fail and not answer a steer.",
      "action": "Send one message into a running turn for each case.",
      "expected": "A proven refusal leads to one ordinary prompt or one queue entry. An unknown outcome leads to neither. The running turn gets no event from a failed steer.",
      "check": "(cd apps/backend && go test -trimpath ./internal/agentctl/server/api ./internal/agent/runtime/agentctl ./internal/agent/runtime/lifecycle ./internal/task/handlers -run 'Steer' -count=1)",
      "surfaces": []
    },
    {
      "id": "status-order",
      "ac": [
        "AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.1",
        "AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.2",
        "AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.5"
      ],
      "owner": "01-message-status",
      "setup": "Record answers and evidence for one stored user message in every order.",
      "action": "Read the message back after each pair of writes.",
      "expected": "The most specific status stays, an established outcome never changes, and a message of another session is not marked.",
      "check": "(cd apps/backend && go test -trimpath ./internal/task/service ./internal/orchestrator -run 'SteerStatus|SteerOutcomeEvent|SteerEligible' -count=1)",
      "surfaces": []
    },
    {
      "id": "status-label",
      "ac": [
        "AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.1",
        "AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.2",
        "AC-PLATFORM-STEERED-MESSAGE-OUTCOME-001.5"
      ],
      "owner": "01-message-status",
      "setup": "Render user messages with each stored status.",
      "action": "Read the label and its state attribute.",
      "expected": "Each status has its own label, an unknown value has none, and \"sent\" makes no claim about the turn.",
      "check": "(cd apps && pnpm --filter @kandev/web exec vitest run components/task/chat/messages/chat-message.test.tsx)",
      "surfaces": []
    }
  ]
}
```

## Verification

```bash
(cd apps/backend && go test -trimpath ./internal/agentctl/server/api ./internal/agent/runtime/agentctl ./internal/agent/runtime/lifecycle ./internal/task/handlers -run 'Steer' -count=1)
(cd apps/backend && go test -trimpath ./internal/task/service ./internal/orchestrator -run 'SteerStatus|SteerOutcomeEvent|SteerEligible' -count=1)
(cd apps && pnpm --filter @kandev/web exec vitest run components/task/chat/messages/chat-message.test.tsx)
```

## Results

```json
[
  {
    "id": "refusal-and-uncertainty",
    "attempt": 1,
    "revision": "bd14ac96b",
    "digest": "64b2af2aa484c25fdb98b93fa2de95d7b8df6c121aa34832c523ca118089ab27",
    "observed": "A proven refusal came back as not dispatched and led to one ordinary prompt or one queue entry. A lost answer was recorded as uncertain and led to neither. No event reached the running turn.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/refusal-and-uncertainty.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/refusal-and-uncertainty.txt": "ded3e96f0145fed06c43954bd9fe052f208bc1e06ea05c8c0ab2e48b23f88107"
    },
    "verdict": "pass"
  },
  {
    "id": "status-order",
    "attempt": 1,
    "revision": "bd14ac96b",
    "digest": "64b2af2aa484c25fdb98b93fa2de95d7b8df6c121aa34832c523ca118089ab27",
    "observed": "The most specific status stayed in every order of writes. A message of another session was not marked.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/status-order.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/status-order.txt": "aa7a7a27fe678c900575a170d0554178446d78e94b7d1c305f5818041e330420"
    },
    "verdict": "pass"
  },
  {
    "id": "status-label",
    "attempt": 1,
    "revision": "bd14ac96b",
    "digest": "64b2af2aa484c25fdb98b93fa2de95d7b8df6c121aa34832c523ca118089ab27",
    "observed": "Each status showed its own label and an unknown value showed none.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/status-label.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/status-label.txt": "b25ef011a08a44e618620dc1ed1b7eda4e070d115620526f32825303316ee95b"
    },
    "verdict": "pass"
  },
  {
    "id": "refusal-and-uncertainty",
    "attempt": 2,
    "revision": "a38fffc6c",
    "digest": "041c1ef276ded2ae15fbfdb82f16254f5fb0ef26190af281ff293e81dcbde875",
    "observed": "A proven refusal came back as not dispatched and led to one ordinary prompt or one queue entry. A lost answer was recorded as uncertain and led to neither. No event reached the running turn.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/after-rebase/refusal-and-uncertainty.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/after-rebase/refusal-and-uncertainty.txt": "df590b56197a0d2177ba507314aed677d92727981c91047f07ab0e7898eeaf67"
    },
    "verdict": "pass",
    "resolution": "Repeated after a rebase and a review: the earlier result was for older inputs."
  },
  {
    "id": "status-order",
    "attempt": 2,
    "revision": "a38fffc6c",
    "digest": "041c1ef276ded2ae15fbfdb82f16254f5fb0ef26190af281ff293e81dcbde875",
    "observed": "The most specific status stayed in every order of writes. A message of another session was not marked.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/after-rebase/status-order.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/after-rebase/status-order.txt": "cc5b2ca9102a9d2ccdeebdbb5fd518241c96598f63c5e61c42ef986899ad50e6"
    },
    "verdict": "pass",
    "resolution": "Repeated after a rebase and a review: the earlier result was for older inputs."
  },
  {
    "id": "status-label",
    "attempt": 2,
    "revision": "a38fffc6c",
    "digest": "041c1ef276ded2ae15fbfdb82f16254f5fb0ef26190af281ff293e81dcbde875",
    "observed": "Each status showed its own label and an unknown value showed none.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/after-rebase/status-label.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/after-rebase/status-label.txt": "2c014c80993cd34bd619c8338c0c9031b3a5aebe86b0b4dec243e022c6c4fb38"
    },
    "verdict": "pass",
    "resolution": "Repeated after a rebase and a review: the earlier result was for older inputs."
  },
  {
    "id": "refusal-and-uncertainty",
    "attempt": 3,
    "revision": "96005d300",
    "digest": "57a2229b665f609cb2138828ad0c9f85d1e05175cebf0ed355f524aa6e5e9ea1",
    "observed": "A proven refusal came back as not dispatched and led to one ordinary prompt or one queue entry. A lost answer was recorded as uncertain and led to neither. No event reached the running turn.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/after-status/refusal-and-uncertainty.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/after-status/refusal-and-uncertainty.txt": "4f251b7441fcd61297e3c27ccc696e0bb30ece40fa0673619f3724408c311045"
    },
    "verdict": "pass",
    "resolution": "Repeated because the status of the decision record changed to proposed. No code changed."
  },
  {
    "id": "status-order",
    "attempt": 3,
    "revision": "96005d300",
    "digest": "57a2229b665f609cb2138828ad0c9f85d1e05175cebf0ed355f524aa6e5e9ea1",
    "observed": "The most specific status stayed in every order of writes. A message of another session was not marked.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/after-status/status-order.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/after-status/status-order.txt": "7591189ed85e126d08dda51c82ae1114ba1774e3aea51e2c17a92b3534b470f7"
    },
    "verdict": "pass",
    "resolution": "Repeated because the status of the decision record changed to proposed. No code changed."
  },
  {
    "id": "status-label",
    "attempt": 3,
    "revision": "96005d300",
    "digest": "57a2229b665f609cb2138828ad0c9f85d1e05175cebf0ed355f524aa6e5e9ea1",
    "observed": "Each status showed its own label and an unknown value showed none.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/after-status/status-label.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/after-status/status-label.txt": "374a37d3d94bd0867325ec8e9f8bace8299832ea14e2c86458be2eb7353ce13d"
    },
    "verdict": "pass",
    "resolution": "Repeated because the status of the decision record changed to proposed. No code changed."
  }
]
```
