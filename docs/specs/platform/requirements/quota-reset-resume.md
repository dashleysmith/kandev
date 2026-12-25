---
status: draft
system: platform
created: 2026-12-25
owners:
  - Kandev
---

# Resume After Quota Reset Requirements

## Overview

A provider usage limit can end a turn hours before anyone looks at the task
again. An opted-in agent profile lets Kandev wait until the reported reset time
and then ask the agent to go on in the same conversation.

Platform owns this contract because it is session recovery: scheduling, prompt
admission, user precedence and restart behavior. Agents owns the provider
classification and the reset time that this capability consumes. The option is
off by default, and without it every usage limit keeps its existing behavior.

## Terminology

- **Usage limit:** A provider failure classified with high confidence as an
  exhausted quota. A short-lived rate limit is not a usage limit.
- **Reset time:** The future instant at which the provider says the quota
  returns.
- **Wait:** The period between a usage limit and the automatic resume.
- **Resume message:** The one short message that Kandev sends after the wait.

## Requirements

### REQ-PLATFORM-QUOTA-RESUME-001: Opt-in wait

**Intent:** Only a user who asked for it gets an unattended resume.

#### Acceptance criteria

- **AC-PLATFORM-QUOTA-RESUME-001.1:** Each agent profile shall offer an option
  to resume after the quota resets. It shall be off for new and existing
  profiles.
- **AC-PLATFORM-QUOTA-RESUME-001.2:** When an interactive task session of an
  opted-in profile stops at a usage limit with a known reset time, the system
  shall start a wait for that session.
- **AC-PLATFORM-QUOTA-RESUME-001.3:** When the option is off, the reset time is
  unknown, in the past or more than 32 days ahead, or the failure is a rate
  limit, a missing sign-in or a blocked account, the system shall not start a
  wait and shall keep the existing failure behavior.
- **AC-PLATFORM-QUOTA-RESUME-001.4:** Office, automation, dynamic-profile and
  passthrough sessions shall not start a wait.

### REQ-PLATFORM-QUOTA-RESUME-002: Resume in the same conversation

**Intent:** Work goes on without repeating the interrupted request.

#### Acceptance criteria

- **AC-PLATFORM-QUOTA-RESUME-002.1:** During a wait the system shall send
  nothing to the provider conversation on its own, including messages that were
  queued before the limit.
- **AC-PLATFORM-QUOTA-RESUME-002.2:** The system shall resume no earlier than 60
  seconds after the reset time, and shall start due sessions at least 5 seconds
  apart.
- **AC-PLATFORM-QUOTA-RESUME-002.3:** The resume message shall say that the usage
  limit interrupted the agent and that it should check what is done before it
  repeats anything. It shall not contain the interrupted prompt.
- **AC-PLATFORM-QUOTA-RESUME-002.4:** The system shall send the resume message
  only to the provider conversation that was interrupted. When that conversation
  cannot be restored, the system shall not start another one, and shall stop and
  tell the user.
- **AC-PLATFORM-QUOTA-RESUME-002.5:** The system shall send at most one resume
  message per wait. When it cannot tell whether the message arrived, it shall
  stop and tell the user instead of sending it again.
- **AC-PLATFORM-QUOTA-RESUME-002.6:** A wait shall survive a backend restart. A
  wait that became due while the backend was down shall resume after startup.
- **AC-PLATFORM-QUOTA-RESUME-002.7:** While the
  [provider resource](../../agents/requirements/dynamic-circuit-health.md) of the
  profile is still suspended at the resume time, the system shall keep waiting
  until the suspension ends. That shall not count as a failed attempt.

### REQ-PLATFORM-QUOTA-RESUME-003: User precedence

**Intent:** An automatic message never overrides what the user does.

#### Acceptance criteria

- **AC-PLATFORM-QUOTA-RESUME-003.1:** When the user sends or queues a message
  during a wait, stops or resets the session, archives the task or moves it to
  another workflow step, the system shall end the wait.
- **AC-PLATFORM-QUOTA-RESUME-003.2:** When the user had already queued messages at
  the usage limit and the queue runs automatically, the system shall send the next
  queued message at the resume time in place of the resume message.
- **AC-PLATFORM-QUOTA-RESUME-003.3:** When the option is off at the resume time,
  or the session waits for an answer, a permission or a recovery decision, the
  system shall end the wait without sending a resume message.
- **AC-PLATFORM-QUOTA-RESUME-003.4:** While an explicit Stop holds the session, the
  system shall not start a wait, and shall end an existing one without sending
  anything.
- **AC-PLATFORM-QUOTA-RESUME-003.5:** When the user selects **Try now** during a
  provider wait, the queued message that is sent shall end the wait. When no
  message is sent, the wait shall go on.

### REQ-PLATFORM-QUOTA-RESUME-004: Repeated limits

**Intent:** An unattended resume never becomes a retry loop.

#### Acceptance criteria

- **AC-PLATFORM-QUOTA-RESUME-004.1:** When a resumed turn stops at a usage limit
  with a later reset time, the system shall wait for the new time.
- **AC-PLATFORM-QUOTA-RESUME-004.2:** When a resumed turn stops at a usage limit
  without a later reset time, the system shall stop and tell the user. A clock
  time without a date that only repeats the previous reset on the next day is
  not a later reset time.

### REQ-PLATFORM-QUOTA-RESUME-005: Visible and cancellable wait

**Intent:** The user can see what will happen and prevent it.

#### Acceptance criteria

- **AC-PLATFORM-QUOTA-RESUME-005.1:** During a wait the session shall show the
  time at which it resumes and a control that cancels the wait, on desktop and
  phone layouts, also after a page reload.
- **AC-PLATFORM-QUOTA-RESUME-005.2:** When the user cancels a wait, the system
  shall remove the notice and send no resume message. Queued messages shall
  follow the usual rules of the queue again: with Auto-run on and a running
  agent, the next one is sent without another user action. The session stays
  usable.
- **AC-PLATFORM-QUOTA-RESUME-005.3:** When the system stops as described in
  `002.4`, `002.5` or `004.2`, the session shall show why, and the user can
  dismiss that notice.
- **AC-PLATFORM-QUOTA-RESUME-005.4:** While the session also shows a provider wait,
  that notice shall contain the resume time, or the reason for the stop, and its
  control. The session shall not show a second notice.

## Out of scope

- Sending the interrupted prompt again, or a guarantee that the agent repeats no
  completed action.
- Switching the model, the profile or the account.
- Limits whose reset time the provider does not report.
- Dynamic profiles, which own a separate reset policy.
- A default for the whole installation.
