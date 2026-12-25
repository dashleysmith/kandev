---
id: "02-acp-v2"
specification_version: 1
title: "ACP v2"
status: done
wave: 2
depends_on:
  - "01-message-status"
finishes_after: []
plan: plan.md
requirements:
  - REQ-AGENTS-ACP-V2-002
acceptance_criteria:
  - AC-AGENTS-ACP-V2-002.7
  - AC-AGENTS-ACP-V2-002.8
system_design:
  - ../../specs/agents/system-design/acp-v2-preview.md
---

# Task 02: ACP v2

## Summary

Send a message into a running ACP v2 turn and read from the updates when the agent took it in.

## In scope

- `SteerTurn` for the v2 adapter, the count of foreground idles as evidence, and the bounded hold of a finished turn.
- Two mock-agent prompts that take the next prompt in during the turn or after it.

## Out of scope

- Forcing an agent to take a message in at once.
- The pinned version of any adapter.

## Acceptance

1. The message reaches the agent once, and its status follows the updates in both orders of arrival.
2. The turn completes once, after the work on the message.

## Scenarios

```json
{
  "version": 1,
  "inputs": [
    "apps/backend/internal/agentctl/server/adapter/transport/acpv2/adapter.go",
    "apps/backend/internal/agentctl/server/adapter/transport/acpv2/prompt.go",
    "apps/backend/internal/agentctl/server/adapter/transport/acpv2/steer.go",
    "apps/backend/internal/agentctl/server/adapter/transport/acpv2/steer_test.go",
    "apps/backend/internal/agentctl/server/adapter/transport/acpv2/turn.go",
    "apps/backend/internal/agentctl/server/adapter/transport/acpv2/updates.go",
    "apps/backend/cmd/mock-agent/acp_preview.go",
    "apps/backend/cmd/mock-agent/acp_preview_steer.go",
    "apps/web/e2e/helpers/acp-v2-steering.ts",
    "apps/web/e2e/tests/chat/acp-v2-steering.spec.ts",
    "apps/web/e2e/tests/chat/mobile-acp-v2-steering.spec.ts",
    "apps/backend/cmd/mock-agent/SCENARIOS.md",
    "apps/backend/internal/agentctl/server/adapter/transport/acpv2/adapter_test.go"
  ],
  "scenarios": [
    {
      "id": "v2-adapter",
      "ac": [
        "AC-AGENTS-ACP-V2-002.7",
        "AC-AGENTS-ACP-V2-002.8"
      ],
      "owner": "02-acp-v2",
      "setup": "Connect the adapter to a scripted v2 agent.",
      "action": "Steer a running turn while the agent joins, defers, refuses, fails or disconnects, with answer and updates in either order.",
      "expected": "The outcome matches the updates, the prompt is sent once, and the turn completes once.",
      "check": "(cd apps/backend && go test -race -trimpath ./internal/agentctl/server/adapter/transport/acpv2 -run 'Steer' -count=1)",
      "surfaces": []
    },
    {
      "id": "v2-browser",
      "ac": [
        "AC-AGENTS-ACP-V2-002.7",
        "AC-AGENTS-ACP-V2-002.8"
      ],
      "owner": "02-acp-v2",
      "setup": "Start a task on the v2 mock agent with the switch on.",
      "action": "Send a second message while the agent works, once per way of taking it in.",
      "expected": "The message shows \"Taken in during the turn\" or \"Taken in after the turn\", appears once, is answered once and leaves no queue entry.",
      "check": "(cd apps/web && pnpm e2e:run --host --no-build tests/chat/acp-v2-steering.spec.ts && pnpm e2e:run --host --no-build --project mobile-chrome tests/chat/mobile-acp-v2-steering.spec.ts)",
      "surfaces": [
        "desktop",
        "phone"
      ]
    }
  ]
}
```

## Verification

```bash
(cd apps/backend && go test -race -trimpath ./internal/agentctl/server/adapter/transport/acpv2 -run 'Steer' -count=1)
(cd apps/web && pnpm e2e:run --host --no-build tests/chat/acp-v2-steering.spec.ts && pnpm e2e:run --host --no-build --project mobile-chrome tests/chat/mobile-acp-v2-steering.spec.ts)
```

## Results

```json
[
  {
    "id": "v2-adapter",
    "attempt": 1,
    "revision": "bd14ac96b",
    "digest": "3310fc424ed019ba52aaa5fda6b81044626212b95b1d18ad1f28cad3226aa988",
    "observed": "The outcome followed the updates in both orders of arrival, an answer sent right after the end of the turn did not overtake it, each message was sent once, and every turn completed once.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/v2-adapter.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/v2-adapter.txt": "4b30b46b94d35e08d6ee1b00f132144951a5ff0542b430b7b734c5c5f07c2fd9"
    },
    "verdict": "pass"
  },
  {
    "id": "v2-browser",
    "attempt": 1,
    "revision": "bd14ac96b",
    "digest": "3310fc424ed019ba52aaa5fda6b81044626212b95b1d18ad1f28cad3226aa988",
    "observed": "Desktop and phone showed \"Taken in during the turn\" and \"Taken in after the turn\" for the two agent behaviors. The message and its answer appeared once and no queue entry was left. The specs ran with a private browser and port range.",
    "evidence": [
      "~/.cache/kdev-control/runs/steered-message-outcome/browser-desktop.txt",
      "~/.cache/kdev-control/runs/steered-message-outcome/browser-phone.txt"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/steered-message-outcome/browser-desktop.txt": "bce919b3163a2093cb5001f12f7e4ea482f6091a1f791e3e0157b7ce264ad507",
      "~/.cache/kdev-control/runs/steered-message-outcome/browser-phone.txt": "468fd6af23bacec8fd99f9f645f744370bed8803646669112b06875dac0e12c9",
      "~/.cache/kdev-control/runs/steered-message-outcome/desktop.png": "e0b3f492ccfd3212e35b4d7d779d5ca659e7c00ea4bf99f2ea1fe5898dfc541a",
      "~/.cache/kdev-control/runs/steered-message-outcome/phone.png": "6ec98f09356be0d200888dea85f84a0d731464b1256c38d74509a0589e826fc5"
    },
    "verdict": "pass",
    "review": {
      "desktop": {
        "capture": "~/.cache/kdev-control/runs/steered-message-outcome/desktop.png",
        "simplicity_verdict": "pass",
        "simplicity": "One short label on the message; no new control or step.",
        "visual_verdict": "pass",
        "visual": "The label sits above the message, is readable and is not clipped."
      },
      "phone": {
        "capture": "~/.cache/kdev-control/runs/steered-message-outcome/phone.png",
        "simplicity_verdict": "pass",
        "simplicity": "One short label on the message; no new control or step.",
        "visual_verdict": "pass",
        "visual": "The label sits above the message, is readable and is not clipped."
      }
    }
  }
]
```
