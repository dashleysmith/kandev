---
id: "01-profile-option"
specification_version: 1
title: "Profile option"
status: pending
wave: 1
depends_on: []
finishes_after: []
plan: "plan.md"
requirements:
  - REQ-PLATFORM-QUOTA-RESUME-001
acceptance_criteria:
  - AC-PLATFORM-QUOTA-RESUME-001.1
system_design:
  - ../../specs/platform/system-design/quota-reset-resume.md
---

# Task 01: Profile option

## Summary

Add `resume_after_quota_reset` to the agent profile, from storage to the profile editor. It is off by default and has no effect yet.

## In scope

- Storage, migration, settings API, external management API and duplication.
- The switch in the profile editor, with all locales. The Office setup uses another editor and does not offer it, because Office is excluded.

## Out of scope

- Reading the option in the orchestrator.

## Acceptance

- A saved value survives a reload, an upgrade and a duplication. Older profiles read as off.

## ASCII UI preview

Excerpt of `UI-02` in [the plan](plan.md#ascii-ui-preview), for `AC-PLATFORM-QUOTA-RESUME-001.1`:

```text
Resume after quota reset                                       ( o)
When a usage limit with a known reset time stops the agent, wait
and ask it to continue in the same conversation about one minute
after the reset. This uses quota while you are away, and the agent
can repeat a step.
```

Task 03 checks the rendered control.

## Scenarios

```json
{"version":1,"inputs":["apps/backend/internal/agent/runtime/lifecycle/profile_resolver.go","apps/backend/internal/agent/runtime/lifecycle/types.go","apps/backend/internal/agent/settings/controller/agent_crud.go","apps/backend/internal/agent/settings/controller/profile_contract.go","apps/backend/internal/agent/settings/controller/profile_crud.go","apps/backend/internal/agent/settings/dto/dto.go","apps/backend/internal/agent/settings/dto/profile_contract.go","apps/backend/internal/agent/settings/handlers/handlers.go","apps/backend/internal/agent/settings/models/models.go","apps/backend/internal/agent/settings/store/sqlite.go","apps/backend/internal/backendapp/adapters.go","apps/backend/internal/externalagent/apiv1/contract.gen.go","apps/backend/internal/externalagent/apiv1/openapi.yaml","apps/backend/internal/externalagent/profiles/service.go","apps/backend/internal/orchestrator/executor/executor.go","apps/backend/internal/settingscatalog/defaults.go","apps/backend/internal/task/handlers/external_management_profiles.go","apps/web/app/actions/agents.ts","apps/web/app/settings/agents/[agentId]/agent-save-helpers.test.ts","apps/web/app/settings/agents/[agentId]/agent-save-helpers.ts","apps/web/components/settings/agent-profile-dirty.ts","apps/web/components/settings/agent-profile-page-state.ts","apps/web/components/settings/agent-profile-page.tsx","apps/web/components/settings/agent-profile-reconciliation.ts","apps/web/components/settings/profile-form-fields.test.tsx","apps/web/components/settings/profile-form-fields.tsx","apps/web/e2e/helpers/api-client.ts","apps/web/lib/api/domains/agent-profile-normalize.test.ts","apps/web/lib/api/domains/agent-profile-normalize.ts","apps/web/lib/settings-discovery/contract.generated.json","apps/web/lib/settings-discovery/coverage-inventory.ts","apps/web/lib/settings-discovery/profile-contract.generated.json","apps/web/lib/settings-discovery/profile-contract.ts","apps/web/lib/types/agent-profile.ts","apps/web/lib/types/backend.ts","apps/web/src/locales/en/settings.json","apps/web/src/locales/fr/settings.json","apps/web/src/locales/ja/settings.json","apps/web/src/locales/ko/settings.json","apps/web/src/locales/pseudo/settings.json","apps/web/src/locales/pt-pt/settings.json","apps/web/src/locales/zh-cn/settings.json","apps/web/src/locales/zh-hk/settings.json","apps/web/src/locales/zh-tw/settings.json","apps/backend/internal/agent/settings/controller/quota_resume_option_test.go","apps/backend/internal/agent/settings/store/quota_resume_option_test.go","apps/web/components/settings/quota-resume-field.tsx"],"scenarios":[{"id":"option-roundtrip","ac":["AC-PLATFORM-QUOTA-RESUME-001.1"],"setup":"a legacy database without the column, and a new profile","action":"migrate twice, then create, update, duplicate and read profiles","expected":"legacy and new profiles read off; a saved value survives each step","check":"TestQuotaResumeOption in store and controller","surfaces":[],"owner":"01-profile-option"}]}
```

## Verification

```bash
(cd apps/backend && go test -trimpath ./internal/agent/settings/... -run QuotaResumeOption -count=1)
make -C apps/backend check-external-openapi
```

The likely failure is a field that one of the profile copies drops. The round trip reads the value back after each step.

## Files likely touched

- `apps/backend/internal/agent/runtime/lifecycle/profile_resolver.go`
- `apps/backend/internal/agent/runtime/lifecycle/types.go`
- `apps/backend/internal/agent/settings/controller/agent_crud.go`
- `apps/backend/internal/agent/settings/controller/profile_contract.go`
- `apps/backend/internal/agent/settings/controller/profile_crud.go`
- `apps/backend/internal/agent/settings/dto/dto.go`
- `apps/backend/internal/agent/settings/dto/profile_contract.go`
- `apps/backend/internal/agent/settings/handlers/handlers.go`
- `apps/backend/internal/agent/settings/models/models.go`
- `apps/backend/internal/agent/settings/store/sqlite.go`
- `apps/backend/internal/backendapp/adapters.go`
- `apps/backend/internal/externalagent/apiv1/contract.gen.go`
- `apps/backend/internal/externalagent/apiv1/openapi.yaml`
- `apps/backend/internal/externalagent/profiles/service.go`
- `apps/backend/internal/orchestrator/executor/executor.go`
- `apps/backend/internal/settingscatalog/defaults.go`
- `apps/backend/internal/task/handlers/external_management_profiles.go`
- `apps/web/app/actions/agents.ts`
- `apps/web/app/settings/agents/[agentId]/agent-save-helpers.test.ts`
- `apps/web/app/settings/agents/[agentId]/agent-save-helpers.ts`
- `apps/web/components/settings/agent-profile-dirty.ts`
- `apps/web/components/settings/agent-profile-page-state.ts`
- `apps/web/components/settings/agent-profile-page.tsx`
- `apps/web/components/settings/agent-profile-reconciliation.ts`
- `apps/web/components/settings/profile-form-fields.test.tsx`
- `apps/web/components/settings/profile-form-fields.tsx`
- `apps/web/e2e/helpers/api-client.ts`
- `apps/web/lib/api/domains/agent-profile-normalize.test.ts`
- `apps/web/lib/api/domains/agent-profile-normalize.ts`
- `apps/web/lib/settings-discovery/contract.generated.json`
- `apps/web/lib/settings-discovery/coverage-inventory.ts`
- `apps/web/lib/settings-discovery/profile-contract.generated.json`
- `apps/web/lib/settings-discovery/profile-contract.ts`
- `apps/web/lib/types/agent-profile.ts`
- `apps/web/lib/types/backend.ts`
- `apps/web/src/locales/en/settings.json`
- `apps/web/src/locales/fr/settings.json`
- `apps/web/src/locales/ja/settings.json`
- `apps/web/src/locales/ko/settings.json`
- `apps/web/src/locales/pseudo/settings.json`
- `apps/web/src/locales/pt-pt/settings.json`
- `apps/web/src/locales/zh-cn/settings.json`
- `apps/web/src/locales/zh-hk/settings.json`
- `apps/web/src/locales/zh-tw/settings.json`
- `apps/backend/internal/agent/settings/controller/quota_resume_option_test.go`
- `apps/backend/internal/agent/settings/store/quota_resume_option_test.go`
- `apps/web/components/settings/quota-resume-field.tsx`

## Dependencies

None.

## Risks

- The table rebuild migration copies columns by name and must list the new one.

## Parallelism

`sequential`

## Inputs

- [System design](../../specs/platform/system-design/quota-reset-resume.md).
- [Decision](../../decisions/2026-12-25-opt-in-resume-after-quota-reset.md).

## Results

Pending.
