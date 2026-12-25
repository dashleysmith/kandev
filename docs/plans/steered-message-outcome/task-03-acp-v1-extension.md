---
id: "03-acp-v1-extension"
specification_version: 1
title: "ACP v1 steering extension"
status: done
wave: 2
depends_on:
  - "01-message-status"
finishes_after: []
plan: plan.md
requirements:
  - REQ-PLATFORM-STEERED-MESSAGE-OUTCOME-003
acceptance_criteria:
  - AC-PLATFORM-STEERED-MESSAGE-OUTCOME-003.1
  - AC-PLATFORM-STEERED-MESSAGE-OUTCOME-003.2
  - AC-PLATFORM-STEERED-MESSAGE-OUTCOME-003.3
  - AC-PLATFORM-STEERED-MESSAGE-OUTCOME-003.4
system_design:
  - ../../specs/platform/system-design/steered-message-outcome.md
---

# Task 03: ACP v1 steering extension

## Summary

Use `_session/steering` for ACP v1 agents that advertise it.

## In scope

- Reading the advertisement and mapping every answer of the method to the contract.

## Out of scope

- Agents without the advertisement, which keep their behavior.

## Acceptance

1. `promptRequired` sends the message once as an ordinary prompt.
2. An error that may follow the insertion counts as an unknown outcome.

## Scenarios

```json
{
  "version": 1,
  "inputs": [
    "apps/backend/internal/agentctl/server/adapter/transport/acp/adapter.go",
    "apps/backend/internal/agentctl/server/adapter/transport/acp/turn_steering.go",
    "apps/backend/internal/agentctl/server/adapter/transport/acp/turn_steering_test.go",
    "apps/backend/internal/agentctl/ADAPTERS.md"
  ],
  "scenarios": [
    {
      "id": "v1-extension",
      "ac": [
        "AC-PLATFORM-STEERED-MESSAGE-OUTCOME-003.1",
        "AC-PLATFORM-STEERED-MESSAGE-OUTCOME-003.2",
        "AC-PLATFORM-STEERED-MESSAGE-OUTCOME-003.3",
        "AC-PLATFORM-STEERED-MESSAGE-OUTCOME-003.4"
      ],
      "owner": "03-acp-v1-extension",
      "setup": "Connect the adapter to a scripted v1 agent with and without the advertisement.",
      "action": "Steer a running turn for every answer of the method.",
      "expected": "Only an advertising agent gets the method, and every answer leads to the documented outcome.",
      "check": "(cd apps/backend && go test -race -trimpath ./internal/agentctl/server/adapter/transport/acp -run 'SteeringExtension' -count=1)",
      "surfaces": []
    }
  ]
}
```

## Verification

```bash
(cd apps/backend && go test -race -trimpath ./internal/agentctl/server/adapter/transport/acp -run 'SteeringExtension' -count=1)
```

## Results

```json
[
  {
    "id": "v1-extension",
    "attempt": 1,
    "revision": "bd14ac96b",
    "digest": "0e051af1609bfe1f0a0911d9accd870307c3f3a9eddbf765033b30595c24516d",
    "observed": "Only an advertising agent received the method. The answer injected left the message at sent, and every other answer led to the documented outcome.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/v1-extension.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/v1-extension.txt": "fb1221a8aff5aeff69aef75fea21e8b1c879fb1dec33b2457ec611544863d41f"
    },
    "verdict": "pass"
  }
]
```
