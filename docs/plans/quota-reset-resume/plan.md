---
created: 2026-12-25
status: implemented
requirements:
  - REQ-PLATFORM-QUOTA-RESUME-001
  - REQ-PLATFORM-QUOTA-RESUME-002
  - REQ-PLATFORM-QUOTA-RESUME-003
  - REQ-PLATFORM-QUOTA-RESUME-004
  - REQ-PLATFORM-QUOTA-RESUME-005
system_design:
  - ../../specs/platform/system-design/quota-reset-resume.md
legacy_specs: []
---

# Implementation Plan: Resume after quota reset

## Overview

Let an opted-in agent profile go on by itself after a usage limit resets. Task 01
adds the option, because the wait depends on it. Task 02 adds the durable wait and
the resume. Task 03 shows the wait in the session and proves the
whole journey in a browser.

## Reason for the change

A session that stops at a usage limit waits for its user, also when the limit
ended hours ago. The [quota recovery plan](../claude-quota-recovery-surface/plan.md)
shows the reset time and deliberately does not act on it. This package goes
beyond that plan because an option can carry the consent that a display fix
could not. [The decision record](../../decisions/2026-12-25-opt-in-resume-after-quota-reset.md)
holds the reasons and the rejected alternatives.

## Scope

### In scope

- A profile option, off by default, in the settings, the external management API
  and the documentation.
- A durable wait, one resume message, user precedence and the repeated limit.
- A session notice with the time and a cancel control, on desktop and phone.

### Out of scope

- Replay of the interrupted prompt, model or account switching.
- The [structured reset time](../../specs/agents/system-design/claude-session-limit-classification.md#structured-reset-time),
  a separate change that this package builds on.
- Dynamic, Office, automation and passthrough sessions.
- New classifier rules, including limits of a single model.
- Publication and the release highlight, which need a pull request number.

## Technical approach

The package copies the shape of storage auto-resume instead of adding a
scheduler, a table or a queue feature:

- `internal/agent/settings`: the additive column and its API fields.
- `internal/task/models/quota_resume.go`: the typed record.
- `internal/orchestrator/quota_resume*.go`: start, worker, dispatch and endings.
- `apps/web/components/task/chat/quota-resume-notice.tsx`: the notice.

| Provider and transport | Reset time | Behavior with the option | Evidence |
| --- | --- | --- | --- |
| Claude, ACP v1 and v2, structured data | `resetsAt` or `rateLimit.resetsAt` | Waits | Adapter tests |
| Claude, older adapter, session or five-hour limit | Zoned clock in the text | Waits | Existing classifier tests, orchestrator tests |
| Claude, older adapter, weekly limit | None | As without the option | Orchestrator test for an unknown time |
| Any other provider with a high-confidence quota and a time | Structured or text hint | Waits | Mock agent journey |
| Any provider, rate limit | Any | As without the option | Orchestrator test |

## ASCII UI preview

`UI-01: Session notice`, above the composer, `AC-PLATFORM-QUOTA-RESUME-005.1`
to `.3`. The icon, the sentence and one button are required. Spacing is
illustrative.

Desktop, waiting:

```text
+----------------------------------------------------------------------+
| (clock) Usage limit reached. Resumes automatically at 8:01 PM. [Cancel] |
+----------------------------------------------------------------------+
| Continue working on the task...                               [Send] |
+----------------------------------------------------------------------+
```

Phone, waiting. The text wraps and the button keeps the touch height:

```text
+--------------------------------+
| (clock) Usage limit reached.   |
| Resumes automatically at       |
| 8:01 PM.              [Cancel] |
+--------------------------------+
| Continue working...     [Send] |
+--------------------------------+
```

Stopped, on both:

```text
| (alert) The usage limit was reached again without a new reset time.      |
| Send a message to continue.                                   [Dismiss] |
```

With a provider wait, `AC-PLATFORM-QUOTA-RESUME-005.4`, its notice gets one more
line on both layouts:

```text
| (clock) Claude usage limit reached                           [Try now] |
|         Resets at 8:00 PM. Messages you send will wait until then.     |
|         Resumes automatically at 8:01 PM.                     [Cancel] |
```

`UI-02: Profile option`, in the profile editor below the model fallback fields,
`AC-PLATFORM-QUOTA-RESUME-001.1`. The phone layout is the same column:

```text
Resume after quota reset                                       ( o)
When a usage limit with a known reset time stops the agent, wait
and ask it to continue in the same conversation about one minute
after the reset. This uses quota while you are away, and the agent
can repeat a step.
```

## Tests

| Criteria | Evidence |
| --- | --- |
| 001.1 | Profile store, migration replay, controller and contract tests |
| 001.2-001.4, 004.1-004.2 | `quota_resume_test.go`: start, eligibility and repeated limits |
| 002.1-002.6 | `quota_resume_dispatch_test.go`: timing, distance, one message, native identity, unknown delivery, restart |
| 003.1-003.3 | `quota_resume_dispatch_test.go`: endings and queued messages |
| 002.7, 003.4-003.5 | `quota_resume_provider_wait_test.go`: one message with both waits, **Try now**, a stopped session |
| 005.1-005.3 | `quota-resume-notice.test.tsx` and the browser journey |
| 005.4 | `provider-wait-notice.test.tsx` |

## E2E tests

`apps/web/e2e/tests/session/quota-reset-resume.spec.ts` in `chromium` and
`mobile-quota-reset-resume.spec.ts` in `mobile-chrome`, with the mock agent and
the real delay of one minute.

## Work orders

- [x] [Task 01: Profile option](task-01-profile-option.md)
- [x] [Task 02: Wait and resume](task-02-wait-and-resume.md)
- [x] [Task 03: Session notice and journey](task-03-session-notice.md)

## Verification results

All three work orders passed their checks. Their results are in
[Task 01](task-01-profile-option.md#results),
[Task 02](task-02-wait-and-resume.md#results) and
[Task 03](task-03-session-notice.md#results). No real provider account was used.
The backend lint and the PostgreSQL matrix are left to CI.

## Risks

- A user action can race the resume. The compare-and-set just before provider I/O
  decides, so a wait that ended first sends nothing.
- A runtime can be gone after hours, because idle runtimes are reclaimed. The
  resume then restores the recorded conversation or stops.
- The agent can repeat an action in spite of the message. The option says so.
