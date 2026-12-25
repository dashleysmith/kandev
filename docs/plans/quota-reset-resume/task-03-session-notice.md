---
id: "03-session-notice"
specification_version: 1
title: "Session notice and journey"
status: done
wave: 3
depends_on: ["01-profile-option", "02-wait-and-resume"]
finishes_after: []
plan: "plan.md"
requirements:
  - REQ-PLATFORM-QUOTA-RESUME-001
  - REQ-PLATFORM-QUOTA-RESUME-002
  - REQ-PLATFORM-QUOTA-RESUME-005
acceptance_criteria:
  - AC-PLATFORM-QUOTA-RESUME-001.1
  - AC-PLATFORM-QUOTA-RESUME-002.3
  - AC-PLATFORM-QUOTA-RESUME-002.6
  - AC-PLATFORM-QUOTA-RESUME-005.1
  - AC-PLATFORM-QUOTA-RESUME-005.2
  - AC-PLATFORM-QUOTA-RESUME-005.3
  - AC-PLATFORM-QUOTA-RESUME-005.4
system_design:
  - ../../specs/platform/system-design/quota-reset-resume.md
---

# Task 03: Session notice and journey

## Summary

Show the wait above the composer with its time and a cancel control, and prove the journey with the mock agent on desktop and phone.

## In scope

- The notice, its cancel request, the locales and the public documentation.
- A mock agent scenario that reports a reset time.

## Out of scope

- Changes to the quota card in the transcript.

## Acceptance

- The time, the cancel control and the stop reason are visible and usable on both layouts.

## ASCII UI preview

Excerpt of `UI-01` in [the plan](plan.md#ascii-ui-preview), for `AC-PLATFORM-QUOTA-RESUME-005.1` to `.3`:

```text
| (clock) Usage limit reached. Resumes automatically at 8:01 PM. [Cancel] |
```

On a phone the text wraps and the button keeps the touch height.

## Scenarios

```json
{"version":1,"inputs":["apps/backend/cmd/mock-agent/SCENARIOS.md","apps/backend/cmd/mock-agent/main.go","apps/backend/cmd/mock-agent/usage_limit.go","apps/backend/cmd/mock-agent/usage_limit_test.go","apps/backend/internal/agent/runtime/lifecycle/profile_resolver.go","apps/backend/internal/agent/runtime/lifecycle/types.go","apps/backend/internal/agent/settings/controller/agent_crud.go","apps/backend/internal/agent/settings/controller/profile_contract.go","apps/backend/internal/agent/settings/controller/profile_crud.go","apps/backend/internal/agent/settings/controller/quota_resume_option_test.go","apps/backend/internal/agent/settings/dto/dto.go","apps/backend/internal/agent/settings/dto/profile_contract.go","apps/backend/internal/agent/settings/handlers/handlers.go","apps/backend/internal/agent/settings/models/models.go","apps/backend/internal/agent/settings/store/quota_resume_option_test.go","apps/backend/internal/agent/settings/store/sqlite.go","apps/backend/internal/agentctl/server/adapter/transport/acp/opencode_stderr.go","apps/backend/internal/agentctl/server/adapter/transport/acp/provider_error_metadata.go","apps/backend/internal/backendapp/adapters.go","apps/backend/internal/externalagent/apiv1/contract.gen.go","apps/backend/internal/externalagent/apiv1/openapi.yaml","apps/backend/internal/externalagent/profiles/service.go","apps/backend/internal/orchestrator/ci_automation_dispatch.go","apps/backend/internal/orchestrator/event_handlers_agent.go","apps/backend/internal/orchestrator/event_handlers_turn_failure.go","apps/backend/internal/orchestrator/event_handlers_workflow.go","apps/backend/internal/orchestrator/executor/executor.go","apps/backend/internal/orchestrator/fixed_profile_attempt.go","apps/backend/internal/orchestrator/fixed_profile_queue.go","apps/backend/internal/orchestrator/handlers/handlers.go","apps/backend/internal/orchestrator/handlers/quota_resume.go","apps/backend/internal/orchestrator/handlers/quota_resume_test.go","apps/backend/internal/orchestrator/low_disk_resume.go","apps/backend/internal/orchestrator/low_disk_resume_settlement.go","apps/backend/internal/orchestrator/quota_resume.go","apps/backend/internal/orchestrator/quota_resume_dispatch.go","apps/backend/internal/orchestrator/quota_resume_dispatch_test.go","apps/backend/internal/orchestrator/quota_resume_provider_wait_test.go","apps/backend/internal/orchestrator/quota_resume_test.go","apps/backend/internal/orchestrator/quota_resume_worker.go","apps/backend/internal/orchestrator/service.go","apps/backend/internal/orchestrator/silent_cancellation_settlement_test.go","apps/backend/internal/orchestrator/task_operations.go","apps/backend/internal/settingscatalog/defaults.go","apps/backend/internal/task/handlers/external_management_profiles.go","apps/backend/internal/task/models/models.go","apps/backend/internal/task/models/quota_resume.go","apps/backend/pkg/websocket/actions.go","apps/web/app/actions/agents.ts","apps/web/app/settings/agents/[agentId]/agent-save-helpers.test.ts","apps/web/app/settings/agents/[agentId]/agent-save-helpers.ts","apps/web/components/settings/agent-profile-dirty.ts","apps/web/components/settings/agent-profile-page-state.ts","apps/web/components/settings/agent-profile-page.tsx","apps/web/components/settings/agent-profile-reconciliation.ts","apps/web/components/settings/profile-form-fields.test.tsx","apps/web/components/settings/profile-form-fields.tsx","apps/web/components/settings/quota-resume-field.tsx","apps/web/components/task/chat/composer-status-notices.tsx","apps/web/components/task/chat/provider-wait-notice.test.tsx","apps/web/components/task/chat/provider-wait-notice.tsx","apps/web/components/task/chat/quota-resume-notice.test.tsx","apps/web/components/task/chat/quota-resume-notice.tsx","apps/web/components/task/chat/use-visible-provider-wait.ts","apps/web/e2e/helpers/api-client.ts","apps/web/e2e/helpers/quota-resume.ts","apps/web/e2e/tests/session/mobile-quota-reset-resume.spec.ts","apps/web/e2e/tests/session/quota-reset-resume.spec.ts","apps/web/lib/api/domains/agent-profile-normalize.test.ts","apps/web/lib/api/domains/agent-profile-normalize.ts","apps/web/lib/api/domains/session-api.ts","apps/web/lib/settings-discovery/contract.generated.json","apps/web/lib/settings-discovery/coverage-inventory.ts","apps/web/lib/settings-discovery/profile-contract.generated.json","apps/web/lib/settings-discovery/profile-contract.ts","apps/web/lib/types/agent-profile.ts","apps/web/lib/types/backend.ts","apps/web/src/locales/en/settings.json","apps/web/src/locales/en/task.json","apps/web/src/locales/fr/settings.json","apps/web/src/locales/fr/task.json","apps/web/src/locales/ja/settings.json","apps/web/src/locales/ja/task.json","apps/web/src/locales/ko/settings.json","apps/web/src/locales/ko/task.json","apps/web/src/locales/pseudo/settings.json","apps/web/src/locales/pseudo/task.json","apps/web/src/locales/pt-pt/settings.json","apps/web/src/locales/pt-pt/task.json","apps/web/src/locales/zh-cn/settings.json","apps/web/src/locales/zh-cn/task.json","apps/web/src/locales/zh-hk/settings.json","apps/web/src/locales/zh-hk/task.json","apps/web/src/locales/zh-tw/settings.json","apps/web/src/locales/zh-tw/task.json","docs/decisions/2026-10-02-safe-interrupted-conversation-continuation.md","docs/decisions/2026-12-25-opt-in-resume-after-quota-reset.md","docs/plans/claude-quota-recovery-surface/plan.md","docs/public/agents-and-profiles.md","docs/public/sessions-and-review.md","docs/public/websocket-api.md","docs/specs/agents/system-design/claude-session-limit-classification.md"],"scenarios":[{"id":"notice-states","ac":["AC-PLATFORM-QUOTA-RESUME-005.1","AC-PLATFORM-QUOTA-RESUME-005.3"],"setup":"waiting, sending, resumed, stopped and malformed records","action":"render the notice and press its control","expected":"time with Cancel, reason with Dismiss, otherwise nothing","check":"quota-resume-notice.test.tsx","surfaces":[],"owner":"03-session-notice"},{"id":"one-notice","ac":["AC-PLATFORM-QUOTA-RESUME-005.4"],"setup":"a session with a provider wait and a waiting or stopped record","action":"render both notices","expected":"one notice with the reset time, Try now, the resume time and Cancel","check":"provider-wait-notice.test.tsx","surfaces":[],"owner":"03-session-notice"},{"id":"resume-journey","cadence":"integrated","ac":["AC-PLATFORM-QUOTA-RESUME-001.1","AC-PLATFORM-QUOTA-RESUME-002.3","AC-PLATFORM-QUOTA-RESUME-002.6","AC-PLATFORM-QUOTA-RESUME-005.1"],"setup":"mock agent profile with the option switched on in the settings","action":"hit the limit, reload, restart the backend, wait","expected":"the notice shows the time throughout; one resume message appears and the agent answers in the same conversation","check":"quota-reset-resume.spec.ts in chromium","surfaces":["desktop/settings","desktop/waiting","desktop/resumed"],"owner":"03-session-notice"},{"id":"cancel-journey","cadence":"integrated","ac":["AC-PLATFORM-QUOTA-RESUME-001.1","AC-PLATFORM-QUOTA-RESUME-005.1","AC-PLATFORM-QUOTA-RESUME-005.2"],"setup":"the same profile on a phone","action":"tap Cancel in the notice","expected":"the notice disappears without horizontal overflow and no resume message is sent","check":"mobile-quota-reset-resume.spec.ts in mobile-chrome","surfaces":["phone/settings","phone/waiting"],"owner":"03-session-notice"}]}
```

## Verification

```bash
(cd apps/web && pnpm exec vitest run components/task/chat/quota-resume-notice.test.tsx)
scripts/run-quiet e2e --summary -- pnpm --dir apps/web e2e:run --host --project chromium e2e/tests/session/quota-reset-resume.spec.ts
scripts/run-quiet e2e --summary -- pnpm --dir apps/web e2e:run --host --reuse-build --project mobile-chrome e2e/tests/session/mobile-quota-reset-resume.spec.ts
```

The likely failure is a notice that stays after the wait ended, because no event reached the browser. The journeys do not reload before that check.

## Files likely touched

- `apps/backend/cmd/mock-agent/SCENARIOS.md`
- `apps/backend/cmd/mock-agent/main.go`
- `apps/web/components/task/chat/composer-status-notices.tsx`
- `apps/web/lib/api/domains/session-api.ts`
- `apps/web/src/locales/en/task.json`
- `apps/web/src/locales/fr/task.json`
- `apps/web/src/locales/ja/task.json`
- `apps/web/src/locales/ko/task.json`
- `apps/web/src/locales/pseudo/task.json`
- `apps/web/src/locales/pt-pt/task.json`
- `apps/web/src/locales/zh-cn/task.json`
- `apps/web/src/locales/zh-hk/task.json`
- `apps/web/src/locales/zh-tw/task.json`
- `docs/public/agents-and-profiles.md`
- `docs/public/sessions-and-review.md`
- `docs/public/websocket-api.md`
- `apps/backend/cmd/mock-agent/usage_limit.go`
- `apps/backend/cmd/mock-agent/usage_limit_test.go`
- `apps/web/components/task/chat/quota-resume-notice.test.tsx`
- `apps/web/components/task/chat/quota-resume-notice.tsx`
- `apps/web/e2e/helpers/quota-resume.ts`
- `apps/web/e2e/tests/session/mobile-quota-reset-resume.spec.ts`
- `apps/web/e2e/tests/session/quota-reset-resume.spec.ts`

The scenario inputs also list the files of tasks 01 and 02.

## Dependencies

Tasks 01-profile-option, 02-wait-and-resume.

## Risks

- The journey waits for the real minute, so it is slower than most.

## Parallelism

`sequential`

## Inputs

- [System design](../../specs/platform/system-design/quota-reset-resume.md).
- [Decision](../../decisions/2026-12-25-opt-in-resume-after-quota-reset.md).

## Results

- `quota-reset-resume.spec.ts` passes in `chromium`: the option, the wait, a backend
  restart, and one message in the same conversation.
- `mobile-quota-reset-resume.spec.ts` passes in `mobile-chrome`: the notice, its
  touch target, and a cancelled wait that sends no resume message.
- The notice tests, the locale check and the public documentation tests pass.

```json
[
  {
    "id": "notice-states",
    "attempt": 1,
    "observed": "The notice showed the time with Cancel, or the reason with Dismiss, and nothing for other records.",
    "revision": "8fc299751a70c794de5ce68d84787d4aa2e4d313 (since rewritten) plus the implementation of this package",
    "digest": "f7666df74f1a877149df338d72f5b6021fcdc6c8b72b2bd7d64d2f6425ccbe40",
    "verdict": "pass",
    "evidence": [
      ".kandev/proof/quota-reset-resume/notice.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/notice.log": "8c1166933da2d1806b2a04d933d01fb8d83048f657d17d2908865e0d5dfa152e"
    }
  },
  {
    "id": "notice-states",
    "attempt": 2,
    "observed": "The notice showed the time with Cancel, or the reason with Dismiss, and nothing for other records.",
    "revision": "295305842679a9280da25607aec5f21f5e894310 plus the structured reset time and this package",
    "digest": "487caed12640cc5709c128b5564ac7290445c5efabd61904a59e5c027f479cb6",
    "verdict": "pass",
    "resolution": "Rechecked after the reset time became a separate change and the requirement for Cancel was reworded.",
    "evidence": [
      ".kandev/proof/quota-reset-resume/run2/notice.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/run2/notice.log": "9caa2a22de76af85026d9d2fada7b69ca738794becd0112850c3536e8c89fc7a"
    }
  },
  {
    "id": "notice-states",
    "attempt": 3,
    "observed": "The notice showed the time with Cancel, or the reason with Dismiss, and nothing for other records.",
    "revision": "295305842679a9280da25607aec5f21f5e894310 plus the structured reset time and this package",
    "digest": "95372dcc6546d9cf0634dc68b50bd133a39fc61149ca32534703ca44d9f04cea",
    "verdict": "pass",
    "resolution": "Rechecked after the timing of the queue after Cancel was corrected.",
    "evidence": [
      ".kandev/proof/quota-reset-resume/run3/notice.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/run3/notice.log": "4a8698c46c5b240dd51edee0f853e9cf4440a4792a4f51d48ac1433ff0b2eeec"
    }
  },
  {
    "id": "resume-journey",
    "attempt": 1,
    "observed": "The resume message was sent once and at the right time, but the notice stayed visible because clients did not learn that the wait was over.",
    "revision": "8fc299751a70c794de5ce68d84787d4aa2e4d313 (since rewritten) plus the implementation of this package",
    "digest": "Historical failed run, input snapshot unavailable",
    "verdict": "fail",
    "evidence": [
      ".kandev/proof/quota-reset-resume/chromium-attempt-1.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/chromium-attempt-1.log": "2192b3bb2cc18637f72d54d9833ff4bd5bbc4ece5bbbe9276a3490ff038588d7"
    }
  },
  {
    "id": "resume-journey",
    "attempt": 2,
    "observed": "The wait kept its time across a reload and a backend restart. One resume message appeared about one minute after the reset, and the agent answered below it.",
    "revision": "8fc299751a70c794de5ce68d84787d4aa2e4d313 (since rewritten) plus the implementation of this package",
    "digest": "f7666df74f1a877149df338d72f5b6021fcdc6c8b72b2bd7d64d2f6425ccbe40",
    "verdict": "pass",
    "evidence": [
      ".kandev/proof/quota-reset-resume/chromium.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/chromium.log": "9f463b49817f830f7162b864e4bc54232bb153412e8100791eae11f50974a408",
      ".kandev/proof/quota-reset-resume/quota-reset-resume--quota-reset-resume-option.png": "5bbeeb8e62cdee64b123806567c922ab79d1b31b4f27967d626e2b9829cde235",
      ".kandev/proof/quota-reset-resume/quota-reset-resume--quota-reset-resume-waiting.png": "1f1a9fe7912741cb662b360f3ae3a84703735779c622b2a3ef0c0a4e94dfdc69",
      ".kandev/proof/quota-reset-resume/quota-reset-resume--quota-reset-resume-resumed.png": "70894a0e89a568e938a479a46584ad7574ac5cede3d73c58290b1ad2ed50c37c"
    },
    "review": {
      "desktop/settings": {
        "capture": ".kandev/proof/quota-reset-resume/quota-reset-resume--quota-reset-resume-option.png",
        "simplicity": "One switch in the list of profile options. The text says what it does and what it costs.",
        "visual": "The card matches its neighbors in spacing, type and switch position.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      },
      "desktop/waiting": {
        "capture": ".kandev/proof/quota-reset-resume/quota-reset-resume--quota-reset-resume-waiting.png",
        "simplicity": "One row states the reason and the time, with one action.",
        "visual": "The amber row aligns with the composer and does not compete with the error above it.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      },
      "desktop/resumed": {
        "capture": ".kandev/proof/quota-reset-resume/quota-reset-resume--quota-reset-resume-resumed.png",
        "simplicity": "The notice is gone. The transcript shows one resume message and the answer.",
        "visual": "The resume message uses the normal message style and stays readable at full width.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      }
    },
    "resolution": "The record is published before provider I/O, and the dispatch test checks what clients hold."
  },
  {
    "id": "resume-journey",
    "attempt": 3,
    "observed": "The wait kept its time across a reload and a backend restart. One resume message appeared about one minute after the reset, and the agent answered below it.",
    "revision": "295305842679a9280da25607aec5f21f5e894310 plus the structured reset time and this package",
    "digest": "487caed12640cc5709c128b5564ac7290445c5efabd61904a59e5c027f479cb6",
    "verdict": "pass",
    "resolution": "Rechecked after the reset time became a separate change and the requirement for Cancel was reworded.",
    "evidence": [
      ".kandev/proof/quota-reset-resume/run2/chromium.log"
    ],
    "review": {
      "desktop/settings": {
        "capture": ".kandev/proof/quota-reset-resume/run2/quota-reset-resume--quota-reset-resume-option.png",
        "simplicity": "One switch in the list of profile options. The text says what it does and what it costs.",
        "visual": "The card matches its neighbors in spacing, type and switch position.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      },
      "desktop/waiting": {
        "capture": ".kandev/proof/quota-reset-resume/run2/quota-reset-resume--quota-reset-resume-waiting.png",
        "simplicity": "One row states the reason and the time, with one action.",
        "visual": "The amber row aligns with the composer and does not compete with the error above it.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      },
      "desktop/resumed": {
        "capture": ".kandev/proof/quota-reset-resume/run2/quota-reset-resume--quota-reset-resume-resumed.png",
        "simplicity": "The notice is gone. The transcript shows one resume message and the answer.",
        "visual": "The resume message uses the normal message style and stays readable at full width.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      }
    },
    "sha256": {
      ".kandev/proof/quota-reset-resume/run2/chromium.log": "c7944bcc40a549229210bf0f9be7078ede0e5c6983ddb6051bdb41b777b7b5b0",
      ".kandev/proof/quota-reset-resume/run2/quota-reset-resume--quota-reset-resume-option.png": "5bbeeb8e62cdee64b123806567c922ab79d1b31b4f27967d626e2b9829cde235",
      ".kandev/proof/quota-reset-resume/run2/quota-reset-resume--quota-reset-resume-waiting.png": "4652a7228e5056ab4e184732bbffde39cc05217f0214ee2cae1f739c2748026b",
      ".kandev/proof/quota-reset-resume/run2/quota-reset-resume--quota-reset-resume-resumed.png": "9f4e54c4b1830c028b6a13312338f753a3885d480005165d25e1a6b7438a6f1f"
    }
  },
  {
    "id": "resume-journey",
    "attempt": 4,
    "observed": "The wait kept its time across a reload and a backend restart. One resume message appeared about one minute after the reset, and the agent answered below it.",
    "revision": "295305842679a9280da25607aec5f21f5e894310 plus the structured reset time and this package",
    "digest": "95372dcc6546d9cf0634dc68b50bd133a39fc61149ca32534703ca44d9f04cea",
    "verdict": "pass",
    "resolution": "Rechecked after the timing of the queue after Cancel was corrected.",
    "evidence": [
      ".kandev/proof/quota-reset-resume/run3/chromium.log"
    ],
    "review": {
      "desktop/settings": {
        "capture": ".kandev/proof/quota-reset-resume/run3/quota-reset-resume--quota-reset-resume-option.png",
        "simplicity": "One switch in the list of profile options. The text says what it does and what it costs.",
        "visual": "The card matches its neighbors in spacing, type and switch position.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      },
      "desktop/waiting": {
        "capture": ".kandev/proof/quota-reset-resume/run3/quota-reset-resume--quota-reset-resume-waiting.png",
        "simplicity": "One row states the reason and the time, with one action.",
        "visual": "The amber row aligns with the composer and does not compete with the error above it.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      },
      "desktop/resumed": {
        "capture": ".kandev/proof/quota-reset-resume/run3/quota-reset-resume--quota-reset-resume-resumed.png",
        "simplicity": "The notice is gone. The transcript shows one resume message and the answer.",
        "visual": "The resume message uses the normal message style and stays readable at full width.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      }
    },
    "sha256": {
      ".kandev/proof/quota-reset-resume/run3/chromium.log": "e74c3aaa8b4f01ad5e440d630e2532f65687344f9b1f7ac99f52daa59c16a409",
      ".kandev/proof/quota-reset-resume/run3/quota-reset-resume--quota-reset-resume-option.png": "5bbeeb8e62cdee64b123806567c922ab79d1b31b4f27967d626e2b9829cde235",
      ".kandev/proof/quota-reset-resume/run3/quota-reset-resume--quota-reset-resume-waiting.png": "e17b7a53a2d0322b9b6350315d7ec950348b0040937a6fae5e53fbf47871c8f5",
      ".kandev/proof/quota-reset-resume/run3/quota-reset-resume--quota-reset-resume-resumed.png": "387d2e1debf6c747033a09b776a722be90e3d8be5677833ff8e68bf3fd82e163"
    }
  },
  {
    "id": "cancel-journey",
    "attempt": 1,
    "observed": "The test did not send its message, because the keyboard shortcut does not submit on a touch layout.",
    "revision": "8fc299751a70c794de5ce68d84787d4aa2e4d313 (since rewritten) plus the implementation of this package",
    "digest": "Historical failed run, input snapshot unavailable",
    "verdict": "fail",
    "evidence": [
      ".kandev/proof/quota-reset-resume/mobile-chrome-attempt-1.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/mobile-chrome-attempt-1.log": "842aa079e58e1484fa44d286b230533de746cfae96dd1466199fbbbc74aa3814"
    }
  },
  {
    "id": "cancel-journey",
    "attempt": 2,
    "observed": "Cancel removed the notice, and nothing was sent after the resume time. The document had no horizontal overflow.",
    "revision": "8fc299751a70c794de5ce68d84787d4aa2e4d313 (since rewritten) plus the implementation of this package",
    "digest": "f7666df74f1a877149df338d72f5b6021fcdc6c8b72b2bd7d64d2f6425ccbe40",
    "verdict": "pass",
    "evidence": [
      ".kandev/proof/quota-reset-resume/mobile-chrome.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/mobile-chrome.log": "d7c6bf10a2a13e62e4e1ca905bd6afce4af745faaffc3148e90ebcb928bc8a3a",
      ".kandev/proof/quota-reset-resume/mobile-quota-reset-resume--quota-reset-resume-mobile-option.png": "3c4545b591ecb8feaee84348269af96def1c906eb5cde615d9d8cce60f5ade25",
      ".kandev/proof/quota-reset-resume/mobile-quota-reset-resume--quota-reset-resume-mobile.png": "504aad6419e007b736e4b8776fb61b9e66aab400f879c9b3bfb547db66914431"
    },
    "review": {
      "phone/settings": {
        "capture": ".kandev/proof/quota-reset-resume/mobile-quota-reset-resume--quota-reset-resume-mobile-option.png",
        "simplicity": "The switch is reachable by scrolling the same form as the other options.",
        "visual": "The text wraps inside the card and leaves the switch clear.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      },
      "phone/waiting": {
        "capture": ".kandev/proof/quota-reset-resume/mobile-quota-reset-resume--quota-reset-resume-mobile.png",
        "simplicity": "The time and Cancel are visible without scrolling, just above the composer.",
        "visual": "The text wraps to two lines and the control keeps its touch height.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      }
    },
    "resolution": "The helper submits with the send button, as other phone tests do."
  },
  {
    "id": "cancel-journey",
    "attempt": 3,
    "observed": "Cancel removed the notice, and no resume message was sent after the resume time. The document had no horizontal overflow.",
    "revision": "295305842679a9280da25607aec5f21f5e894310 plus the structured reset time and this package",
    "digest": "487caed12640cc5709c128b5564ac7290445c5efabd61904a59e5c027f479cb6",
    "verdict": "pass",
    "resolution": "Rechecked after the reset time became a separate change and the requirement for Cancel was reworded.",
    "evidence": [
      ".kandev/proof/quota-reset-resume/run2/mobile-chrome.log"
    ],
    "review": {
      "phone/settings": {
        "capture": ".kandev/proof/quota-reset-resume/run2/mobile-quota-reset-resume--quota-reset-resume-mobile-option.png",
        "simplicity": "The switch is reachable by scrolling the same form as the other options.",
        "visual": "The text wraps inside the card and leaves the switch clear.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      },
      "phone/waiting": {
        "capture": ".kandev/proof/quota-reset-resume/run2/mobile-quota-reset-resume--quota-reset-resume-mobile.png",
        "simplicity": "The time and Cancel are visible without scrolling, just above the composer.",
        "visual": "The text wraps to two lines and the control keeps its touch height.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      }
    },
    "sha256": {
      ".kandev/proof/quota-reset-resume/run2/mobile-chrome.log": "2d06d04658a0a178d6810162f0883242f9a223ca5654fe5224ca3f794ea078ad",
      ".kandev/proof/quota-reset-resume/run2/mobile-quota-reset-resume--quota-reset-resume-mobile-option.png": "3c4545b591ecb8feaee84348269af96def1c906eb5cde615d9d8cce60f5ade25",
      ".kandev/proof/quota-reset-resume/run2/mobile-quota-reset-resume--quota-reset-resume-mobile.png": "252c215e42bb2006e3d032f67781a5b925006a3e1aba8fec6da2c0eb9a87e823"
    }
  },
  {
    "id": "cancel-journey",
    "attempt": 4,
    "observed": "Cancel removed the notice, and no resume message was sent after the resume time. The document had no horizontal overflow.",
    "revision": "295305842679a9280da25607aec5f21f5e894310 plus the structured reset time and this package",
    "digest": "95372dcc6546d9cf0634dc68b50bd133a39fc61149ca32534703ca44d9f04cea",
    "verdict": "pass",
    "resolution": "Rechecked after the timing of the queue after Cancel was corrected.",
    "evidence": [
      ".kandev/proof/quota-reset-resume/run3/mobile-chrome.log"
    ],
    "review": {
      "phone/settings": {
        "capture": ".kandev/proof/quota-reset-resume/run3/mobile-quota-reset-resume--quota-reset-resume-mobile-option.png",
        "simplicity": "The switch is reachable by scrolling the same form as the other options.",
        "visual": "The text wraps inside the card and leaves the switch clear.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      },
      "phone/waiting": {
        "capture": ".kandev/proof/quota-reset-resume/run3/mobile-quota-reset-resume--quota-reset-resume-mobile.png",
        "simplicity": "The time and Cancel are visible without scrolling, just above the composer.",
        "visual": "The text wraps to two lines and the control keeps its touch height.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      }
    },
    "sha256": {
      ".kandev/proof/quota-reset-resume/run3/mobile-chrome.log": "85b46004c9ae6b1de96b1c17a3bfde3706d6047730d53ed2948f7c0df4d51272",
      ".kandev/proof/quota-reset-resume/run3/mobile-quota-reset-resume--quota-reset-resume-mobile-option.png": "3c4545b591ecb8feaee84348269af96def1c906eb5cde615d9d8cce60f5ade25",
      ".kandev/proof/quota-reset-resume/run3/mobile-quota-reset-resume--quota-reset-resume-mobile.png": "3ac19d9bfd961b7598700b6125de6505857e47a2debc9e259a22064c47c68426"
    }
  }
]
```
