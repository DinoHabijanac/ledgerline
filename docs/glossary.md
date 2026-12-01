# Glossary

The domain terms Ledgerline uses, one meaning each. Code, commits, ADRs and
reviews use these words and no synonyms. Definitions are the author's own.
A new term (e.g. from a design grill) gets an entry before it's used.

## Payments

| Term | Definition | Where |
| --- | --- | --- |
| payment | A row in `payments`, one per idempotency key, holding the account, amount and currency the client asked to move. It exists from the moment it's created as `pending`; a declined payment is still a payment, with status `failed`. | `payments` table, `services/payments/store.go` |
| idempotency key | A value the client chooses and sends in the `Idempotency-Key` header, one per payment it means to make. Payments stores it (unique per row), so a retry with the same key gets the existing payment back instead of creating and charging a second one. | `Idempotency-Key` header, `payments.idempotency_key` |
| request hash | A SHA-256 of the normalised request (account, amount, currency), stored with the payment. If the same idempotency key comes back with a different hash, payments refuses it with 422 instead of returning the old payment, so the client can't believe €1000 was sent when the key belongs to a €10 payment. | `payments.request_hash`, `CreatePayment` |
| replay | A request whose idempotency key is already stored and whose request hash matches. Payments returns the stored payment as it is now, with 200, and doesn't call the provider again. A replay is not a duplicate: a duplicate creates a second payment, a replay returns the first. | `services/payments/handler.go`, `docs/STATUS.md` phases B and F |
| pending | The status a payment is created with, kept until a terminal status is recorded. It means our database doesn't say yet whether the card was charged: the charge is still in progress (~75 ms normally), the provider timed out, or the provider answered but we couldn't save the result. | `payments.status`, ADR-003 |
| authorized | The provider answered 200 with a `psp_ref`, meaning the card was charged, and we saved that `psp_ref`. The `payment.authorized` event is written in the same database transaction, so an authorized payment always has one. | `payments.status`, `outcomeAuthorized` |
| failed | The provider answered 503, its promise that the card was not charged. 503 is the only answer that produces `failed`; a 500 or a timeout does not. No `psp_ref`; the `payment.failed` event is written in the same transaction. | `payments.status`, `outcomeFailed` |
| terminal status | `authorized` or `failed`, a status that never changes once written. `SetOutcome` only updates rows `WHERE status = 'pending'`, so a second call matches zero rows and does nothing; without that clause it would overwrite the status and write a second terminal event. | `handler.go`, `docs/STATUS.md` phase E |
| outcome | What the provider told us, translated into the rows we write: status, `psp_ref` and event, bundled so they can't mismatch (e.g. `authorized` with `payment.failed`). The code builds only two: `outcomeAuthorized` and `outcomeFailed`. | `outcome` in `store.go`, ADR-003 |
| unknown outcome | The provider gave no answer we can trust either way: a timeout, a connection error, an unreadable 200, or any status other than 200 or 503. Nothing is written: the payment stays `pending`, no event is written, and the client gets 202. It must never be written as `failed`: the charge may have gone through, and a customer told "failed" retries with a new key and gets charged twice. | `errPSPUnknown` in `psp.go`, ADR-003 |
| reconciliation | A job (not built yet) that takes payments stuck in `pending`, asks the provider whether it charged them, and writes the outcome through `SetOutcome`. | ADR-003 (not built yet) |

## Provider

| Term | Definition | Where |
| --- | --- | --- |
| PSP | Payment service provider, the outside company that actually charges the card for us (e.g. PBZ's online payments). `psp-sim` is our fake one; its env vars (`PSP_LATENCY_MS`, `PSP_JITTER_MS`, `PSP_ERROR_RATE`) make it slow or failing on demand, without a rebuild. | `services/psp-sim/`, `psp.go` |
| charge | The provider taking the money. It lives at the provider; a payment is our row in our database. Payments asks for one through `pspCharger.Charge`, at most once per payment (replays skip it). | `pspCharger.Charge` |
| `psp_ref` | The provider's ID for the charge, created by the provider and returned in its 200. `NULL` unless the payment is `authorized`. | `payments.psp_ref`, `chargeResponse` |

## Events

| Term | Definition | Where |
| --- | --- | --- |
| outbox | A table where events are saved in the same transaction as the payment, so a payment can never exist without its event, and an event can never exist without its payment. A relay (not built yet) will send them to NATS later. | `outbox` table, ADR-002 |
| event | A message that a payment was created or changed: `payment.created`, `payment.authorized` or `payment.failed`. Meant for other services, the ledger first, which books the money from them. Stored as an outbox row. | `outbox.event_type`: `payment.created`, `payment.authorized`, `payment.failed` |
| terminal event | `payment.authorized` or `payment.failed`, only one per payment. It's written in the same transaction as the terminal status: the status is our row saying the payment is settled, and the terminal event is the message telling other services. A payment has both or neither, and an unknown outcome has neither, because nothing has been settled. | `payment.authorized` / `payment.failed`, `docs/STATUS.md` phase E |
| published | An outbox row whose event has been sent to NATS. `published_at` is when the relay sent it (not when the payment happened; that's `created_at`). `NULL` means not sent yet. Nothing sets it until the relay is built, so today every row is `NULL`. | `outbox.published_at` |

## Ledger

Filled in by the ledger grill.
