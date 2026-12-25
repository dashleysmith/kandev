---
id: "01-profile-option"
specification_version: 1
title: "Profile option"
status: done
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

- Settings store, controller, DTO, handler, external management, settings catalog
  and lifecycle tests pass. The store conformance suite passes with the race
  detector on SQLite. PostgreSQL was not run.
- The generated settings catalog and external OpenAPI contract match their sources.
- The Vitest cases for profile saving, dirty state and normalization pass. The
  browser journeys of Task 03 set the switch in the settings page and reload it.

```json
[
  {
    "id": "option-roundtrip",
    "attempt": 1,
    "observed": "Legacy and new profiles read off. A saved value survived create, update, duplicate, a repeated migration and the table rebuild.",
    "revision": "8fc299751a70c794de5ce68d84787d4aa2e4d313 (since rewritten) plus the implementation of this package",
    "digest": "f464ba51581206d63b03edc6d4f79bb2c19df2f7149744ebb1bb840cf3e79370",
    "verdict": "pass",
    "evidence": [
      ".kandev/proof/quota-reset-resume/option.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/option.log": "b496c699795e2e82e69d23dfb6f93dd1e314a72b7396d962c07228bd3e7c57c1"
    }
  },
  {
    "id": "option-roundtrip",
    "attempt": 2,
    "observed": "Legacy and new profiles read off. A saved value survived create, update, duplicate, a repeated migration and the table rebuild.",
    "revision": "295305842679a9280da25607aec5f21f5e894310 plus the structured reset time and this package",
    "digest": "719b8e2c8cadae752347df7767823d516e6775e2960e078d437e033c37336536",
    "verdict": "pass",
    "resolution": "Rechecked after the reset time became a separate change and the requirement for Cancel was reworded.",
    "evidence": [
      ".kandev/proof/quota-reset-resume/run2/option.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/run2/option.log": "148b3d6524e12a001a33f22c8a266c58674e966ddf7fb1800588eff8097c0a45"
    }
  },
  {
    "id": "option-roundtrip",
    "attempt": 3,
    "observed": "Legacy and new profiles read off. A saved value survived create, update, duplicate, a repeated migration and the table rebuild.",
    "revision": "295305842679a9280da25607aec5f21f5e894310 plus the structured reset time and this package",
    "digest": "0ac3bb1e75aec52356ee928807148dffb4a95fac8dda3fa2744e5fa5852907e0",
    "verdict": "pass",
    "resolution": "Rechecked after the timing of the queue after Cancel was corrected.",
    "evidence": [
      ".kandev/proof/quota-reset-resume/run3/option.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/run3/option.log": "b214aad42a66d550287abeb588bd7b0f3b75b826f92ac37e56a00f4cfb78d756"
    }
  }
]
```
