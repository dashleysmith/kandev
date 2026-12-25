# ADR-2026-12-25-opt-in-resume-after-quota-reset: Opt-in resume after a quota reset

**Status:** proposed
**Date:** 2026-12-25
**Area:** backend, frontend

## Context

A usage limit stops an interactive session until the user comes back, also when
the provider reported a reset that passed hours ago. Three earlier decisions
exclude an automatic answer:

- The [Claude quota recovery plan](../plans/claude-quota-recovery-surface/plan.md)
  shows the reset time and excludes waking a task at that time.
- [Safe interrupted conversation continuation](2026-10-02-safe-interrupted-conversation-continuation.md)
  separates replay of a prompt from continuation of a conversation. It leaves
  completed writes and uncertain tools to the user, and rejects a second durable
  scheduler. It names an opt-in after completed writes as useful, provided that
  the accepted risk has its own contract.
- Model-capacity continuation ends after 30 minutes. A quota can take days.

## Decision

An agent profile can opt in to resuming after a quota reset. The option is off by
default. With it:

- Kandev waits for the reported reset and then sends one new instruction to the
  interrupted provider conversation. It never replays the interrupted prompt,
  and never falls back to a new conversation.
- The instruction tells the agent to check what is done first. The user who opts
  in accepts that the agent makes that judgment after writes or tools with an
  unknown outcome. This is the separate risk contract that the continuation
  decision asked for. It applies only to usage limits, and changes nothing in
  the evidence rules for transport loss and model capacity.
- The wait is a durable session record with one timer worker. It is not a general
  scheduler: a session has at most one record, and it holds a time, never a
  prompt.
- The next attempt needs a later reset time from the provider. Kandev never
  derives one from a retry interval.

This goes beyond the quota recovery plan on purpose. That plan was a display fix
that had to be right for every user, without a way to express consent. The option
adds the consent, and the card stays as that plan left it.

## Consequences

Work goes on overnight for users who want that, and nothing changes for others.

An agent can still repeat an action, because the instruction is guidance and not
an exactly-once guarantee. An unattended resume also spends quota while the user
is away. The profile option states both.

A durable wait needs its own ending rules. They follow the storage auto-resume,
so a new user action that ends one must end the other.

## Alternatives Considered

- **Extend provider-interruption continuation.** Its evidence rules refuse turns
  with writes or pending tools, which most turns at a usage limit have. Its state
  is process-local by decision.
- **Reuse the reset wait of dynamic routing.** `resetWaitDeadline` belongs to a
  saved route policy and an experimental flag. It chooses a candidate for a new
  attempt, and does not go on in one conversation.
- **Extend the 30-minute capacity retry.** It probes with growing delays. A quota
  has a known end, so probing only spends requests.
- **Queue a message with a future time.** The queue has no due time, and its idle
  sweep and drains would need one everywhere. The user would also see a message
  that they did not write in their queue.
- **Turn it on for everyone.** Unattended work spends quota and can repeat
  actions. That needs consent.
