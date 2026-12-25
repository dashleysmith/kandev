---
id: "02-wait-and-resume"
specification_version: 1
title: "Wait and resume"
status: done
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
  - AC-PLATFORM-QUOTA-RESUME-002.7
  - AC-PLATFORM-QUOTA-RESUME-003.1
  - AC-PLATFORM-QUOTA-RESUME-003.2
  - AC-PLATFORM-QUOTA-RESUME-003.3
  - AC-PLATFORM-QUOTA-RESUME-003.4
  - AC-PLATFORM-QUOTA-RESUME-003.5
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
{"version":1,"inputs":["apps/backend/internal/agentctl/server/adapter/transport/acp/opencode_stderr.go","apps/backend/internal/agentctl/server/adapter/transport/acp/provider_error_metadata.go","apps/backend/internal/orchestrator/ci_automation_dispatch.go","apps/backend/internal/orchestrator/event_handlers_agent.go","apps/backend/internal/orchestrator/event_handlers_turn_failure.go","apps/backend/internal/orchestrator/event_handlers_workflow.go","apps/backend/internal/orchestrator/fixed_profile_attempt.go","apps/backend/internal/orchestrator/fixed_profile_queue.go","apps/backend/internal/orchestrator/handlers/handlers.go","apps/backend/internal/orchestrator/handlers/quota_resume.go","apps/backend/internal/orchestrator/handlers/quota_resume_test.go","apps/backend/internal/orchestrator/low_disk_resume.go","apps/backend/internal/orchestrator/low_disk_resume_settlement.go","apps/backend/internal/orchestrator/quota_resume.go","apps/backend/internal/orchestrator/quota_resume_dispatch.go","apps/backend/internal/orchestrator/quota_resume_dispatch_test.go","apps/backend/internal/orchestrator/quota_resume_provider_wait_test.go","apps/backend/internal/orchestrator/quota_resume_test.go","apps/backend/internal/orchestrator/quota_resume_worker.go","apps/backend/internal/orchestrator/service.go","apps/backend/internal/orchestrator/silent_cancellation_settlement_test.go","apps/backend/internal/orchestrator/task_operations.go","apps/backend/internal/task/models/models.go","apps/backend/internal/task/models/quota_resume.go","apps/backend/pkg/websocket/actions.go","docs/decisions/2026-10-02-safe-interrupted-conversation-continuation.md","docs/decisions/2026-12-25-opt-in-resume-after-quota-reset.md","docs/plans/claude-quota-recovery-surface/plan.md","docs/specs/agents/system-design/claude-session-limit-classification.md"],"scenarios":[{"id":"start-wait","ac":["AC-PLATFORM-QUOTA-RESUME-001.2","AC-PLATFORM-QUOTA-RESUME-001.3","AC-PLATFORM-QUOTA-RESUME-001.4","AC-PLATFORM-QUOTA-RESUME-004.1","AC-PLATFORM-QUOTA-RESUME-004.2"],"setup":"quota, rate-limit and sign-in failures on eligible and excluded sessions","action":"settle the failure on both paths, also after a resume","expected":"a wait starts only for the eligible failure; a repeated time stops it","check":"TestQuotaResumeArm","surfaces":[],"owner":"02-wait-and-resume"},{"id":"one-message","risk":"high","cadence":"early","ac":["AC-PLATFORM-QUOTA-RESUME-002.2","AC-PLATFORM-QUOTA-RESUME-002.3","AC-PLATFORM-QUOTA-RESUME-002.4","AC-PLATFORM-QUOTA-RESUME-002.5","AC-PLATFORM-QUOTA-RESUME-002.6"],"setup":"due waits with a live runtime, a reclaimed runtime, an unknown delivery and a restart","action":"tick the worker with a controlled clock","expected":"one message in the recorded conversation, 5 seconds between sessions, no second message after a restart","check":"TestQuotaResumeDispatch","surfaces":[],"owner":"02-wait-and-resume"},{"id":"user-first","ac":["AC-PLATFORM-QUOTA-RESUME-002.1","AC-PLATFORM-QUOTA-RESUME-003.1","AC-PLATFORM-QUOTA-RESUME-003.2","AC-PLATFORM-QUOTA-RESUME-003.3"],"setup":"waits with queued messages and with every ending action","action":"queue, write, stop, archive, move, cancel, switch the option off, then tick and sweep","expected":"queued messages are held and then go first; an ended wait sends no resume message; after a cancel the queue runs again","check":"TestQuotaResumeEnds, TestQuotaResumeQueue and TestQuotaResumeCancelReleasesQueue","surfaces":[],"owner":"02-wait-and-resume"},{"id":"provider-wait","risk":"high","cadence":"early","ac":["AC-PLATFORM-QUOTA-RESUME-002.7","AC-PLATFORM-QUOTA-RESUME-003.4","AC-PLATFORM-QUOTA-RESUME-003.5"],"setup":"waits whose provider resource is also suspended, with an empty, a running and a parked queue, and a session held by a Stop","action":"tick before and after the suspension ends, write, select Try now, stop","expected":"one message reaches the agent in every case, and none after a Stop","check":"TestQuotaResumeWithProviderWaitSendsOneMessage, TestQuotaResumeYieldsToMessageOfProviderWait, TestQuotaResumeTryNow and TestQuotaResumeNeverWakesStoppedSession","surfaces":[],"owner":"02-wait-and-resume"}]}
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

- The orchestrator package passes with the race detector.
- The executor and WebSocket handler tests pass.
- The browser journey found that clients kept showing a wait after its message was
  sent. The record is now published before provider I/O, and the dispatch test
  checks what clients hold.
- After **Cancel**, the next queue sweep sends a held message and no resume message
  follows.

```json
[
  {
    "id": "start-wait",
    "attempt": 1,
    "observed": "Both settlement paths started a wait only for an eligible quota failure with a known reset. A repeated reset time stopped it.",
    "revision": "8fc299751a70c794de5ce68d84787d4aa2e4d313 (since rewritten) plus the implementation of this package",
    "digest": "da29356c3437bd35dbe9ee86c51285a5d8b8b5064e3dc8ae9925dcacf29d5b74",
    "verdict": "pass",
    "evidence": [
      ".kandev/proof/quota-reset-resume/orchestrator-race.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/orchestrator-race.log": "b90e82cb3d666407bcfbca6f1b72b6c1dc77d47aeaa88ac6e8bdc84966e8b698"
    }
  },
  {
    "id": "start-wait",
    "attempt": 2,
    "observed": "Both settlement paths started a wait only for an eligible quota failure with a known reset. A repeated reset time stopped it.",
    "revision": "295305842679a9280da25607aec5f21f5e894310 plus the structured reset time and this package",
    "digest": "9b9adad4b051800e0bf8c28c7c6df61e63059d32d691372664061aba4a3b1347",
    "verdict": "pass",
    "resolution": "Rechecked after the reset time became a separate change and the requirement for Cancel was reworded.",
    "evidence": [
      ".kandev/proof/quota-reset-resume/run2/orchestrator.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/run2/orchestrator.log": "57ba69022314d9e9558492d5097ca1e2dc067e1d17a1274f4c861be7b988cb5b"
    }
  },
  {
    "id": "start-wait",
    "attempt": 3,
    "observed": "Both settlement paths started a wait only for an eligible quota failure with a known reset. A repeated reset time stopped it.",
    "revision": "295305842679a9280da25607aec5f21f5e894310 plus the structured reset time and this package",
    "digest": "72ff0672e30777d0ff10bd45fafbf05e51733cfb3c69ecac64aa367a9e15d14e",
    "verdict": "pass",
    "resolution": "Rechecked after the timing of the queue after Cancel was corrected.",
    "evidence": [
      ".kandev/proof/quota-reset-resume/run3/orchestrator.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/run3/orchestrator.log": "06d2c7cda5dbbad4a9bfbe1419ba70326f0475244d0ac2b6350b4277b5a3cb1e"
    }
  },
  {
    "id": "one-message",
    "attempt": 1,
    "observed": "One message was sent in the recorded conversation, also after a runtime was lost. Clients stopped showing the wait. A delivery with an unknown outcome was not repeated.",
    "revision": "8fc299751a70c794de5ce68d84787d4aa2e4d313 (since rewritten) plus the implementation of this package",
    "digest": "da29356c3437bd35dbe9ee86c51285a5d8b8b5064e3dc8ae9925dcacf29d5b74",
    "verdict": "pass",
    "evidence": [
      ".kandev/proof/quota-reset-resume/orchestrator-race.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/orchestrator-race.log": "b90e82cb3d666407bcfbca6f1b72b6c1dc77d47aeaa88ac6e8bdc84966e8b698"
    }
  },
  {
    "id": "one-message",
    "attempt": 2,
    "observed": "One message was sent in the recorded conversation, also after a runtime was lost. Clients stopped showing the wait. A delivery with an unknown outcome was not repeated.",
    "revision": "295305842679a9280da25607aec5f21f5e894310 plus the structured reset time and this package",
    "digest": "9b9adad4b051800e0bf8c28c7c6df61e63059d32d691372664061aba4a3b1347",
    "verdict": "pass",
    "resolution": "Rechecked after the reset time became a separate change and the requirement for Cancel was reworded.",
    "evidence": [
      ".kandev/proof/quota-reset-resume/run2/orchestrator.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/run2/orchestrator.log": "57ba69022314d9e9558492d5097ca1e2dc067e1d17a1274f4c861be7b988cb5b"
    }
  },
  {
    "id": "one-message",
    "attempt": 3,
    "observed": "One message was sent in the recorded conversation, also after a runtime was lost. Clients stopped showing the wait. A delivery with an unknown outcome was not repeated.",
    "revision": "295305842679a9280da25607aec5f21f5e894310 plus the structured reset time and this package",
    "digest": "72ff0672e30777d0ff10bd45fafbf05e51733cfb3c69ecac64aa367a9e15d14e",
    "verdict": "pass",
    "resolution": "Rechecked after the timing of the queue after Cancel was corrected.",
    "evidence": [
      ".kandev/proof/quota-reset-resume/run3/orchestrator.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/run3/orchestrator.log": "06d2c7cda5dbbad4a9bfbe1419ba70326f0475244d0ac2b6350b4277b5a3cb1e"
    }
  },
  {
    "id": "user-first",
    "attempt": 1,
    "observed": "Messages of the user went first. Every ending action removed the wait, and nothing was sent afterwards.",
    "revision": "8fc299751a70c794de5ce68d84787d4aa2e4d313 (since rewritten) plus the implementation of this package",
    "digest": "da29356c3437bd35dbe9ee86c51285a5d8b8b5064e3dc8ae9925dcacf29d5b74",
    "verdict": "pass",
    "evidence": [
      ".kandev/proof/quota-reset-resume/orchestrator-race.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/orchestrator-race.log": "b90e82cb3d666407bcfbca6f1b72b6c1dc77d47aeaa88ac6e8bdc84966e8b698"
    }
  },
  {
    "id": "user-first",
    "attempt": 2,
    "observed": "Messages of the user went first. Every ending action removed the wait, and no resume message followed. After a cancel the next queue sweep sent the held message.",
    "revision": "295305842679a9280da25607aec5f21f5e894310 plus the structured reset time and this package",
    "digest": "9b9adad4b051800e0bf8c28c7c6df61e63059d32d691372664061aba4a3b1347",
    "verdict": "pass",
    "resolution": "Rechecked after the reset time became a separate change and the requirement for Cancel was reworded.",
    "evidence": [
      ".kandev/proof/quota-reset-resume/run2/orchestrator.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/run2/orchestrator.log": "57ba69022314d9e9558492d5097ca1e2dc067e1d17a1274f4c861be7b988cb5b"
    }
  },
  {
    "id": "user-first",
    "attempt": 3,
    "observed": "Messages of the user went first. Every ending action removed the wait, and no resume message followed. After a cancel the next queue sweep sent the held message.",
    "revision": "295305842679a9280da25607aec5f21f5e894310 plus the structured reset time and this package",
    "digest": "72ff0672e30777d0ff10bd45fafbf05e51733cfb3c69ecac64aa367a9e15d14e",
    "verdict": "pass",
    "resolution": "Rechecked after the timing of the queue after Cancel was corrected.",
    "evidence": [
      ".kandev/proof/quota-reset-resume/run3/orchestrator.log"
    ],
    "sha256": {
      ".kandev/proof/quota-reset-resume/run3/orchestrator.log": "06d2c7cda5dbbad4a9bfbe1419ba70326f0475244d0ac2b6350b4277b5a3cb1e"
    }
  }
]
```
