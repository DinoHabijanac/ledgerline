# ADR 002: Transactional outbox for payment events

Status: accepted 10 Nov 2026, written up 29 Nov 2026.

## Context

When a payment is created, other services need to hear about it. The ledger,
for one, has to book it. So payments has to do two things: save the payment
in Postgres and send an event (later over NATS).

Those are two different systems, and nothing makes two writes to two systems
happen together. The process can crash between them, the network can drop the
second one, and either way the database and the event stream now tell
different stories. For money, that is not acceptable: a payment nobody hears
about never reaches the ledger.

## Decision

Don't send the event directly. Write it as a row in an `outbox` table, **in
the same Postgres transaction as the payment**.

```
BEGIN
  INSERT INTO payments ...            -- the payment
  INSERT INTO outbox ... 'payment.created'   -- the event, as a row
COMMIT                                -- both exist, or neither does
```

A separate relay (not built yet) will later read the rows where
`published_at IS NULL`, publish them to NATS, and set `published_at`. The
partial index `outbox_unpublished` keeps that lookup cheap however large the
table gets.

The same rule covers every later status change: `SetOutcome` updates the
payment and inserts `payment.authorized` or `payment.failed` in one
transaction ([ADR-003](003-provider-outcomes.md)).

## Alternatives

- **Publish right after the commit.** If the pod dies between the commit and
  the publish, the payment exists and its event is lost for good.
- **Publish before the commit.** If the commit then fails, the world has heard
  about a payment that never existed.
- **A distributed transaction (two-phase commit) across Postgres and NATS.**
  NATS doesn't support it, and 2PC adds a coordinator that can itself fail and
  leave both sides locked.

## Consequences

- An event can never be lost or invented: it exists exactly when its payment
  does.
- Events arrive **at least once**, not exactly once. If the relay publishes
  and crashes before setting `published_at`, it publishes the same row again
  after restart. Every consumer has to ignore duplicates, for example by
  remembering the outbox `id` it has already processed.
- Events arrive later than a direct publish would: as late as the relay's
  polling interval.
- The relay is a new component that has to be written, deployed and
  monitored. Until it exists, events are only written, never sent.
- The outbox table only grows. Published rows will need cleaning up.
