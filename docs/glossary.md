# Glossary

The domain terms Ledgerline uses, one meaning each. Code, commits, ADRs and
reviews use these words and no synonyms. Definitions are the author's own.
A new term (e.g. from a design grill) gets an entry before it's used.

## Payments

| Term | Definition | Where |
| --- | --- | --- |
| payment | _to write_ | `payments` table, `services/payments/store.go` |
| idempotency key | _to write_ | `Idempotency-Key` header, `payments.idempotency_key` |
| request hash | _to write_ | `payments.request_hash`, `CreatePayment` |
| replay | _to write_ | `services/payments/handler.go`, `docs/STATUS.md` phases B and F |
| pending | _to write_ | `payments.status`, ADR-003 |
| authorized | _to write_ | `payments.status`, `outcomeAuthorized` |
| failed | _to write_ | `payments.status`, `outcomeFailed` |
| terminal status | _to write_ | `handler.go`, `docs/STATUS.md` phase E |
| outcome | _to write_ | `outcome` in `store.go`, ADR-003 |
| unknown outcome | _to write_ | `errPSPUnknown` in `psp.go`, ADR-003 |
| reconciliation | _to write_ | ADR-003 (not built yet) |

## Provider

| Term | Definition | Where |
| --- | --- | --- |
| PSP | _to write_ | `services/psp-sim/`, `psp.go` |
| charge | _to write_ | `pspCharger.Charge` |
| `psp_ref` | _to write_ | `payments.psp_ref`, `chargeResponse` |

## Events

| Term | Definition | Where |
| --- | --- | --- |
| outbox | _to write_ | `outbox` table, ADR-002 |
| event | _to write_ | `outbox.event_type`: `payment.created`, `payment.authorized`, `payment.failed` |
| terminal event | _to write_ | `payment.authorized` / `payment.failed`, `docs/STATUS.md` phase E |
| published | _to write_ | `outbox.published_at` |

## Ledger

Filled in by the ledger grill.
