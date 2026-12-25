---
id: "02-wait-and-resume"
specification_version: 1
title: "Wait and resume"
status: pending
wave: 2
depends_on: ["01-profile-option"]
finishes_after: []
plan: "plan.md"
requirements:
  - REQ-PLATFORM-QUOTA-RESUME-001
  - REQ-PLATFORM-QUOTA-RESUME-002
  - REQ-PLATFORM-QUOTA-RESUME-003
  - REQ-PLATFORM-QUOTA-RESUME-004
acceptance_criteria:
  - AC-PLATFORM-QUOTA-RESUME-001.2
  - AC-PLATFORM-QUOTA-RESUME-001.3
  - AC-PLATFORM-QUOTA-RESUME-001.4
  - AC-PLATFORM-QUOTA-RESUME-002.1
  - AC-PLATFORM-QUOTA-RESUME-002.2
  - AC-PLATFORM-QUOTA-RESUME-002.3
  - AC-PLATFORM-QUOTA-RESUME-002.4
  - AC-PLATFORM-QUOTA-RESUME-002.5
  - AC-PLATFORM-QUOTA-RESUME-002.6
  - AC-PLATFORM-QUOTA-RESUME-003.1
  - AC-PLATFORM-QUOTA-RESUME-003.2
  - AC-PLATFORM-QUOTA-RESUME-003.3
  - AC-PLATFORM-QUOTA-RESUME-004.1
  - AC-PLATFORM-QUOTA-RESUME-004.2
system_design:
  - ../../specs/platform/system-design/quota-reset-resume.md
---

# Task 02: Wait and resume

## Summary

Keep a durable wait until the reported reset time, and send one message in the same conversation when it ends.

## In scope

- Record, worker, dispatch, queue hold, endings and restart.
- The cancel action over WebSocket.

## Out of scope

- Classifier rules and the structured reset time, which exist without this package.
- Rendering the wait.

## Acceptance

- One wait leads to at most one message, never to a replay or a new conversation.
- Every user action listed in the requirements ends the wait.

## Scenarios

```json
{"version":1,"inputs":["apps/backend/internal/agentctl/server/adapter/transport/acp/opencode_stderr.go","apps/backend/internal/agentctl/server/adapter/transport/acp/provider_error_metadata.go","apps/backend/internal/orchestrator/ci_automation_dispatch.go","apps/backend/internal/orchestrator/event_handlers_agent.go","apps/backend/internal/orchestrator/event_handlers_turn_failure.go","apps/backend/internal/orchestrator/event_handlers_workflow.go","apps/backend/internal/orchestrator/handlers/handlers.go","apps/backend/internal/orchestrator/low_disk_resume.go","apps/backend/internal/orchestrator/low_disk_resume_settlement.go","apps/backend/internal/orchestrator/service.go","apps/backend/internal/orchestrator/task_operations.go","apps/backend/internal/task/models/models.go","apps/backend/pkg/websocket/actions.go","apps/backend/internal/orchestrator/handlers/quota_resume.go","apps/backend/internal/orchestrator/handlers/quota_resume_test.go","apps/backend/internal/orchestrator/quota_resume.go","apps/backend/internal/orchestrator/quota_resume_dispatch.go","apps/backend/internal/orchestrator/quota_resume_dispatch_test.go","apps/backend/internal/orchestrator/quota_resume_test.go","apps/backend/internal/orchestrator/quota_resume_worker.go","apps/backend/internal/task/models/quota_resume.go","docs/decisions/2026-10-02-safe-interrupted-conversation-continuation.md","docs/decisions/2026-12-25-opt-in-resume-after-quota-reset.md","docs/plans/claude-quota-recovery-surface/plan.md","docs/specs/agents/system-design/claude-session-limit-classification.md"],"scenarios":[{"id":"start-wait","ac":["AC-PLATFORM-QUOTA-RESUME-001.2","AC-PLATFORM-QUOTA-RESUME-001.3","AC-PLATFORM-QUOTA-RESUME-001.4","AC-PLATFORM-QUOTA-RESUME-004.1","AC-PLATFORM-QUOTA-RESUME-004.2"],"setup":"quota, rate-limit and sign-in failures on eligible and excluded sessions","action":"settle the failure on both paths, also after a resume","expected":"a wait starts only for the eligible failure; a repeated time stops it","check":"TestQuotaResumeArm","surfaces":[],"owner":"02-wait-and-resume"},{"id":"one-message","risk":"high","cadence":"early","ac":["AC-PLATFORM-QUOTA-RESUME-002.2","AC-PLATFORM-QUOTA-RESUME-002.3","AC-PLATFORM-QUOTA-RESUME-002.4","AC-PLATFORM-QUOTA-RESUME-002.5","AC-PLATFORM-QUOTA-RESUME-002.6"],"setup":"due waits with a live runtime, a reclaimed runtime, an unknown delivery and a restart","action":"tick the worker with a controlled clock","expected":"one message in the recorded conversation, 5 seconds between sessions, no second message after a restart","check":"TestQuotaResumeDispatch","surfaces":[],"owner":"02-wait-and-resume"},{"id":"user-first","ac":["AC-PLATFORM-QUOTA-RESUME-002.1","AC-PLATFORM-QUOTA-RESUME-003.1","AC-PLATFORM-QUOTA-RESUME-003.2","AC-PLATFORM-QUOTA-RESUME-003.3"],"setup":"waits with queued messages and with every ending action","action":"queue, write, stop, archive, move, cancel, switch the option off, then tick and sweep","expected":"queued messages are held and then go first; an ended wait sends no resume message; after a cancel the queue runs again","check":"TestQuotaResumeEnds, TestQuotaResumeQueue and TestQuotaResumeCancelReleasesQueue","surfaces":[],"owner":"02-wait-and-resume"}]}
```

## Verification

```bash
(cd apps/backend && go test -trimpath -race ./internal/orchestrator -run 'QuotaResume|LowDiskResume' -count=1)
```

The highest risk is a second message or a replayed prompt. The dispatch tests count every prompt that reaches the agent manager.

## Files likely touched

- `apps/backend/internal/orchestrator/ci_automation_dispatch.go`
- `apps/backend/internal/orchestrator/event_handlers_agent.go`
- `apps/backend/internal/orchestrator/event_handlers_turn_failure.go`
- `apps/backend/internal/orchestrator/event_handlers_workflow.go`
- `apps/backend/internal/orchestrator/handlers/handlers.go`
- `apps/backend/internal/orchestrator/low_disk_resume.go`
- `apps/backend/internal/orchestrator/low_disk_resume_settlement.go`
- `apps/backend/internal/orchestrator/service.go`
- `apps/backend/internal/orchestrator/task_operations.go`
- `apps/backend/internal/task/models/models.go`
- `apps/backend/pkg/websocket/actions.go`
- `apps/backend/internal/orchestrator/handlers/quota_resume.go`
- `apps/backend/internal/orchestrator/handlers/quota_resume_test.go`
- `apps/backend/internal/orchestrator/quota_resume.go`
- `apps/backend/internal/orchestrator/quota_resume_dispatch.go`
- `apps/backend/internal/orchestrator/quota_resume_dispatch_test.go`
- `apps/backend/internal/orchestrator/quota_resume_test.go`
- `apps/backend/internal/orchestrator/quota_resume_worker.go`
- `apps/backend/internal/task/models/quota_resume.go`
- `docs/decisions/2026-10-02-safe-interrupted-conversation-continuation.md`
- `docs/decisions/2026-12-25-opt-in-resume-after-quota-reset.md`
- `docs/plans/claude-quota-recovery-surface/plan.md`
- `docs/specs/agents/system-design/claude-session-limit-classification.md`

## Dependencies

Tasks 01-profile-option.

## Risks

- A user action can land between the last check and provider acceptance.

## Parallelism

`sequential`

## Inputs

- [System design](../../specs/platform/system-design/quota-reset-resume.md).
- [Decision](../../decisions/2026-12-25-opt-in-resume-after-quota-reset.md).

## Results

Pending.
