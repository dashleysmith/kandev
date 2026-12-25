---
id: "03-session-notice"
specification_version: 1
title: "Session notice and journey"
status: pending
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
{"version":1,"inputs":["apps/backend/cmd/mock-agent/SCENARIOS.md","apps/backend/cmd/mock-agent/main.go","apps/web/components/task/chat/composer-status-notices.tsx","apps/web/lib/api/domains/session-api.ts","apps/web/src/locales/en/task.json","apps/web/src/locales/fr/task.json","apps/web/src/locales/ja/task.json","apps/web/src/locales/ko/task.json","apps/web/src/locales/pseudo/task.json","apps/web/src/locales/pt-pt/task.json","apps/web/src/locales/zh-cn/task.json","apps/web/src/locales/zh-hk/task.json","apps/web/src/locales/zh-tw/task.json","docs/public/agents-and-profiles.md","docs/public/sessions-and-review.md","docs/public/websocket-api.md","apps/backend/cmd/mock-agent/usage_limit.go","apps/backend/cmd/mock-agent/usage_limit_test.go","apps/web/components/task/chat/quota-resume-notice.test.tsx","apps/web/components/task/chat/quota-resume-notice.tsx","apps/web/e2e/helpers/quota-resume.ts","apps/web/e2e/tests/session/mobile-quota-reset-resume.spec.ts","apps/web/e2e/tests/session/quota-reset-resume.spec.ts","apps/backend/internal/agent/runtime/lifecycle/profile_resolver.go","apps/backend/internal/agent/runtime/lifecycle/types.go","apps/backend/internal/agent/settings/controller/agent_crud.go","apps/backend/internal/agent/settings/controller/profile_contract.go","apps/backend/internal/agent/settings/controller/profile_crud.go","apps/backend/internal/agent/settings/dto/dto.go","apps/backend/internal/agent/settings/dto/profile_contract.go","apps/backend/internal/agent/settings/handlers/handlers.go","apps/backend/internal/agent/settings/models/models.go","apps/backend/internal/agent/settings/store/sqlite.go","apps/backend/internal/backendapp/adapters.go","apps/backend/internal/externalagent/apiv1/contract.gen.go","apps/backend/internal/externalagent/apiv1/openapi.yaml","apps/backend/internal/externalagent/profiles/service.go","apps/backend/internal/orchestrator/executor/executor.go","apps/backend/internal/settingscatalog/defaults.go","apps/backend/internal/task/handlers/external_management_profiles.go","apps/web/app/actions/agents.ts","apps/web/app/settings/agents/[agentId]/agent-save-helpers.test.ts","apps/web/app/settings/agents/[agentId]/agent-save-helpers.ts","apps/web/components/settings/agent-profile-dirty.ts","apps/web/components/settings/agent-profile-page-state.ts","apps/web/components/settings/agent-profile-page.tsx","apps/web/components/settings/agent-profile-reconciliation.ts","apps/web/components/settings/profile-form-fields.test.tsx","apps/web/components/settings/profile-form-fields.tsx","apps/web/e2e/helpers/api-client.ts","apps/web/lib/api/domains/agent-profile-normalize.test.ts","apps/web/lib/api/domains/agent-profile-normalize.ts","apps/web/lib/settings-discovery/contract.generated.json","apps/web/lib/settings-discovery/coverage-inventory.ts","apps/web/lib/settings-discovery/profile-contract.generated.json","apps/web/lib/settings-discovery/profile-contract.ts","apps/web/lib/types/agent-profile.ts","apps/web/lib/types/backend.ts","apps/web/src/locales/en/settings.json","apps/web/src/locales/fr/settings.json","apps/web/src/locales/ja/settings.json","apps/web/src/locales/ko/settings.json","apps/web/src/locales/pseudo/settings.json","apps/web/src/locales/pt-pt/settings.json","apps/web/src/locales/zh-cn/settings.json","apps/web/src/locales/zh-hk/settings.json","apps/web/src/locales/zh-tw/settings.json","apps/backend/internal/agent/settings/controller/quota_resume_option_test.go","apps/backend/internal/agent/settings/store/quota_resume_option_test.go","apps/web/components/settings/quota-resume-field.tsx","apps/backend/internal/agentctl/server/adapter/transport/acp/opencode_stderr.go","apps/backend/internal/agentctl/server/adapter/transport/acp/provider_error_metadata.go","apps/backend/internal/orchestrator/ci_automation_dispatch.go","apps/backend/internal/orchestrator/event_handlers_agent.go","apps/backend/internal/orchestrator/event_handlers_turn_failure.go","apps/backend/internal/orchestrator/event_handlers_workflow.go","apps/backend/internal/orchestrator/handlers/handlers.go","apps/backend/internal/orchestrator/low_disk_resume.go","apps/backend/internal/orchestrator/low_disk_resume_settlement.go","apps/backend/internal/orchestrator/service.go","apps/backend/internal/orchestrator/task_operations.go","apps/backend/internal/task/models/models.go","apps/backend/pkg/websocket/actions.go","apps/backend/internal/orchestrator/handlers/quota_resume.go","apps/backend/internal/orchestrator/handlers/quota_resume_test.go","apps/backend/internal/orchestrator/quota_resume.go","apps/backend/internal/orchestrator/quota_resume_dispatch.go","apps/backend/internal/orchestrator/quota_resume_dispatch_test.go","apps/backend/internal/orchestrator/quota_resume_test.go","apps/backend/internal/orchestrator/quota_resume_worker.go","apps/backend/internal/task/models/quota_resume.go","docs/decisions/2026-10-02-safe-interrupted-conversation-continuation.md","docs/decisions/2026-12-25-opt-in-resume-after-quota-reset.md","docs/plans/claude-quota-recovery-surface/plan.md","docs/specs/agents/system-design/claude-session-limit-classification.md"],"scenarios":[{"id":"notice-states","ac":["AC-PLATFORM-QUOTA-RESUME-005.1","AC-PLATFORM-QUOTA-RESUME-005.3"],"setup":"waiting, sending, resumed, stopped and malformed records","action":"render the notice and press its control","expected":"time with Cancel, reason with Dismiss, otherwise nothing","check":"quota-resume-notice.test.tsx","surfaces":[],"owner":"03-session-notice"},{"id":"resume-journey","cadence":"integrated","ac":["AC-PLATFORM-QUOTA-RESUME-001.1","AC-PLATFORM-QUOTA-RESUME-002.3","AC-PLATFORM-QUOTA-RESUME-002.6","AC-PLATFORM-QUOTA-RESUME-005.1"],"setup":"mock agent profile with the option switched on in the settings","action":"hit the limit, reload, restart the backend, wait","expected":"the notice shows the time throughout; one resume message appears and the agent answers in the same conversation","check":"quota-reset-resume.spec.ts in chromium","surfaces":["desktop/settings","desktop/waiting","desktop/resumed"],"owner":"03-session-notice"},{"id":"cancel-journey","cadence":"integrated","ac":["AC-PLATFORM-QUOTA-RESUME-001.1","AC-PLATFORM-QUOTA-RESUME-005.1","AC-PLATFORM-QUOTA-RESUME-005.2"],"setup":"the same profile on a phone","action":"tap Cancel in the notice","expected":"the notice disappears without horizontal overflow and no resume message is sent","check":"mobile-quota-reset-resume.spec.ts in mobile-chrome","surfaces":["phone/settings","phone/waiting"],"owner":"03-session-notice"}]}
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

Pending.
