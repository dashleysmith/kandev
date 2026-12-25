---
status: draft
system: platform
requirements:
  - REQ-PLATFORM-QUOTA-RESUME-001
  - REQ-PLATFORM-QUOTA-RESUME-002
  - REQ-PLATFORM-QUOTA-RESUME-003
  - REQ-PLATFORM-QUOTA-RESUME-004
  - REQ-PLATFORM-QUOTA-RESUME-005
---

# Resume After Quota Reset System Design

## Purpose and boundaries

The orchestrator owns the wait and the resume. It consumes the provider
classification that Agents owns
([Claude limits](../../agents/system-design/claude-session-limit-classification.md))
and adds no classifier rule. It follows the shape of
[storage auto-resume](delivery-storage-auto-resume.md): one session metadata
record with compare-and-set writes, one short message and user precedence.
The [decision record](../../../decisions/2026-12-25-opt-in-resume-after-quota-reset.md)
explains why this is separate from continuation and from dynamic routing.

## Requirement mapping

| Requirement | Design section |
| --- | --- |
| `REQ-PLATFORM-QUOTA-RESUME-001` | [Option](#option), [Reset time](#reset-time), [Starting a wait](#starting-a-wait) |
| `REQ-PLATFORM-QUOTA-RESUME-002` | [Worker](#worker), [Dispatch](#dispatch), [Restart](#restart) |
| `REQ-PLATFORM-QUOTA-RESUME-003` | [Ending a wait](#ending-a-wait), [Queued messages](#queued-messages), [Provider wait](#provider-wait) |
| `REQ-PLATFORM-QUOTA-RESUME-004` | [Starting a wait](#starting-a-wait) |
| `REQ-PLATFORM-QUOTA-RESUME-005` | [Session notice](#session-notice), [Provider wait](#provider-wait) |

## Option

`resume_after_quota_reset` is a boolean column of `agent_profiles`, `false` by
default. It travels with the profile through the settings API, the external
management API, duplication and the profile editor. The editor hides it for
passthrough profiles. The profile step of the Office setup does not offer it,
because Office is excluded. `ResolveAgentProfile` gives the orchestrator the
current value, so a change also applies to a running wait.

## Reset time

The wait uses the reset hint of the classification. Agents owns its sources: the
[structured reset time](../../agents/system-design/claude-session-limit-classification.md#structured-reset-time)
in the error data, and the clock in the message text as a fallback. Both exist
without the option.

## Record

The session metadata key `quota_resume` holds `models.QuotaResumeRecord`:

| Field | Meaning |
| --- | --- |
| `id` | Identity of this wait, for compare-and-set and the cancel action |
| `state` | `waiting`, `sending`, `resumed` or `stopped` |
| `reset_at`, `resume_at` | Reported reset, and the earliest resume |
| `workflow_step_id` | Step in which the turn stopped |
| `native_conversation_id` | Provider conversation to resume |
| `attempts` | Failed preparations for this wait. Each one also moves `resume_at` |
| `reason` | Why a `stopped` record stopped |

```mermaid
stateDiagram-v2
  [*] --> waiting: usage limit, known reset
  waiting --> sending: last check before the provider call
  sending --> resumed: provider accepted
  sending --> stopped: outcome unknown
  waiting --> stopped: conversation cannot be restored
  resumed --> waiting: limit again, later reset
  resumed --> stopped: limit again, no later reset
  resumed --> [*]: turn completed
  waiting --> [*]: user action
  stopped --> [*]: user action
```

## Starting a wait

Both failure paths settle an interactive session in `WAITING_FOR_INPUT`: the
retained turn, whose runtime stays alive, and the recoverable failure, whose
runtime is torn down. Each calls `armQuotaResume` just before it writes that
state, so the state event already carries the record.

A wait needs `CodeQuotaLimited` with `ConfHigh`, a reset time that is in the
future and at most 32 days ahead, the option, and a known provider conversation.
The rule does not name providers. Office, automation, dynamic and passthrough
sessions and archived tasks are excluded, and so is a session with a cancellation
in flight or a [wakeup hold](../../agents/system-design/wakeup-hold.md).

A record that is still `waiting` or `stopped` belongs to a repeated delivery of
the same failure and stays unchanged, because any accepted prompt removes it.

If the existing record says `sending` or `resumed`, this failure belongs to a turn that
Kandev resumed. The new reset must then be later than the recorded one. A time
inferred from a clock without a date also counts as repeated when it falls 23 to
25 hours after the recorded reset, because the parser moves an elapsed clock time
to the next day. A repeated or missing time stores `stopped` with the reason
`no_new_reset_time`. The existing turn-failure notification still fires.

## Worker

One goroutine, started and joined with the other recovery workers, ticks every 5
seconds. It keeps the resume times in memory, compares them with the wall clock,
and starts at most one due session per tick. That gives the distance between
sessions, and a machine that slept resumes on its first tick. Each start runs in
its own tracked goroutine, so a slow restoration does not hold up other sessions.

## Dispatch

At the resume time the worker reads the session again and ends the wait, or
tries again a minute later, according to this table:

| Condition | Result |
| --- | --- |
| Session finished or held by a Stop, option off, task archived, step changed, or conversation replaced | End the wait |
| Task or profile cannot be read | Count an attempt |
| Open question, permission request or recovery block | End the wait |
| Session busy, no session capacity, or provider suspended with a known end | Try again after a minute |
| Provider account held until its owner releases it | Count an attempt |
| Queue that runs automatically and holds a user message | Drain it in place of the resume message |
| Runtime alive | `promptTask` with the live execution fence |
| Runtime gone | Resume with `RequiredNativeConversationID`, then `promptTask` |

`promptTask` runs with `disableDispatchRetry`, which excludes the fallback to a
fresh conversation. Its `afterDispatchAdmission` hook changes `waiting` to
`sending` by compare-and-set and stores the visible message on the reserved turn.
This is the last step before provider I/O, so a user action that ends the wait
first makes the change fail and nothing is sent. Provider acceptance changes the
record to `resumed`.

An error before `sending` proves that nothing was sent. The worker retries it
after a minute, three times in all, and then stores `stopped` with the reason
`not_resumed`. Missing capacity and a provider suspension with a known end do not
count as attempts. A failed restoration returns the session to
`WAITING_FOR_INPUT`, so the user can write between attempts. An error after
`sending` stores `stopped` with the reason `delivery_unknown`.

The message is fixed English text, as all agent input from Kandev:

> Your previous turn was interrupted because the provider's usage limit was
> reached. The limit has reset. Check what is already done before you repeat
> anything, then continue.

## Queued messages

A wait holds every automatic queue drain of its session, because a queued message
would run into the limit. The hold sits beside the existing wakeup hold in the
shared drain and in the drain for a known queue identity. A CI automation prompt
joins the queue instead of starting a turn. Explicit actions such as **Send now**
are not held.

At the resume time a queue with a message of the user goes first: the record
becomes `resumed` and the ordinary drain sends the next message. A drain that
sends nothing counts as a failed attempt. Entries that Kandev added, such as a CI
prompt, do not replace the resume message and follow the resumed turn. When
Auto-run is off, the user parked the queue. The queue then stays parked and the
resume message is sent, which matches an uninterrupted turn.

## Provider wait

With `features.dynamicAgentRouting` on, a usage limit can also suspend the
[provider resource](../../agents/system-design/dynamic-circuit-health.md) of a
fixed profile. That wait belongs to the resource and holds messages, but it never
asks a stopped session to go on. This wait belongs to the session. Both can exist
at once, and they share one notice and send one message:

- A failure that starts this wait also records the provider wait, if the resource
  is suspended, so that **Try now** is available.
- The end of the provider wait requests an ordinary queue drain. The hold above
  stops it until `resume_at`, when the worker sends one message.
- **Try now** permits one turn. The hold yields to that permission, and the
  accepted message ends this wait. With an empty or parked queue nothing is sent,
  and this wait goes on.
- A message that the user sends ends this wait. It stays queued for the provider
  wait, which delivers it.

The reset time comes from the failure of the session. The retry time of the
resource can be a backoff, so it never starts a wait.

## Ending a wait

The record ends with the events that end a storage auto-resume: user prompt
acceptance and queue admission, stop, cancel, context reset, session deletion and
workflow step changes. Stopping a session or a task ends the wait first, because
a session can wait without a runtime to stop. Normal completion removes only a
`resumed` record, since a restored runtime also reports ready without a turn. In
addition, any other prompt that the provider accepts during a wait ends it, and
the dispatch check covers an archived task.

The WebSocket action `session.quota_resume.cancel` takes `session_id` and
`quota_resume_id`. It removes a `waiting` or `stopped` record, and does nothing
when the wait already ended or the identity names an older one. It needs the same
session control permission as **Stop**.

The action does not drain the queue, because the limit has not reset at that
moment. It only lifts the hold, and the queue follows its usual rules again. With
Auto-run on and a live runtime, the idle queue sweep (`drainIdleQueues`) sends
the next held message. The sweep spaces its attempts for one session, and those
during the wait count, so this can take up to 15 minutes. When that message
reaches the limit, a new wait starts.

## Restart

At startup the worker loads the records of active sessions. A `waiting` record is
scheduled for its stored time, or for the first tick when that has passed. A
`sending` record cannot be decided and becomes `stopped` with the reason
`delivery_unknown`. The message is never sent a second time.

## Session notice

`QuotaResumeNotice` renders the record from the session metadata above the
composer, with the other status notices. It shows the local resume time and
**Cancel** while waiting, and the reason and **Dismiss** when stopped. States
`sending` and `resumed` show nothing. Changes reach the browser through
`session.state_changed`, which carries the session metadata. A record that ended is
sent as `null`, because the browser merges metadata by key. The quota card in
the transcript is history and stays unchanged.

`ProviderWaitNotice` renders the same text and button as a line of its own while
it is visible, and `QuotaResumeNotice` renders nothing then. Both read
`useVisibleProviderWait`, so exactly one of them shows the record.

The row wraps on phones, and its button uses the shared touch size.

## Persistence

The record is part of the session metadata, so there is no new table. The option
is an additive column with a replayable migration.

## Security

The record holds times and identities only. No provider payload, prompt or
credential is stored. The resume runs with the authority of the session, as the
storage auto-resume does.

## Observability

Info logs record a wait that starts, resumes, ends or stops, with the session,
the resume time and the reason. Failed preparations log a sanitized warning.

## Related decisions

- [Opt-in resume after a quota reset](../../../decisions/2026-12-25-opt-in-resume-after-quota-reset.md)
- [Safe interrupted conversation continuation](../../../decisions/2026-10-02-safe-interrupted-conversation-continuation.md)
