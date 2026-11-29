# Ledgerline

A small Go payments platform built to be broken and audited.

The plan: break it on purpose in chaos game days and measure time to detect
and time to recover, then audit it with SBOMs, signed releases and VEX,
mapped to EU DORA (Reg. (EU) 2022/2554) and the CRA (Reg. (EU) 2024/2847).
The evidence lives in this repo, and every claim points to a script that
reproduces it.

Status: Gate 1 met (22 Nov 2026). Gates, dates and verified contracts are in
[`docs/STATUS.md`](docs/STATUS.md).

## One payment, end to end

![One payment traced across gateway, payments, psp-sim and Postgres in Jaeger](docs/evidence/gate1-trace.png)

This is one `POST /v1/payments` as a single trace: 15 spans, 76.2 ms (single
sample). The two Postgres transactions sit on either side of the provider call.
Text version: [`docs/evidence/gate1-trace.txt`](docs/evidence/gate1-trace.txt).

## What it does today

```
client ──► gateway ──► payments ──► psp-sim (fake card provider)
           3 s budget     │  2 s provider timeout
                          ▼
                    Postgres (CloudNativePG)
                    payments + outbox, one transaction

every service ──► OpenTelemetry Collector ──► Jaeger
```

- **Idempotent payments.** An `Idempotency-Key` replay returns the original
  result and never charges twice. The same key with a different body gets 422.
- **Provider outcomes handled honestly.** A 200 means authorized and a 503
  means failed. A timeout means *unknown*: the payment stays `pending` and no
  terminal event is published, because the card may have been charged.
  See [ADR-003](docs/adr/003-provider-outcomes.md).
- **Transactional outbox.** A payment and its event are written in one
  transaction, so neither exists without the other.
- **Distributed tracing.** W3C `traceparent` propagation across all services
  and SQL spans. The gateway returns `X-Trace-Id` so a request can be looked
  up directly. See [ADR-004](docs/adr/004-tracing.md).

`scripts/smoke.sh` asserts all of this against the running cluster: 27/27 on
22 Nov 2026.

## Run it

Requirements: Docker, [kind](https://kind.sigs.k8s.io/), kubectl,
[ko](https://ko.build/) and Go 1.27. It runs on an 8 GB laptop with WSL2
capped at 5 GB.

```bash
./scripts/up.sh       # cluster, Postgres, migrations, services (~3 min)
./scripts/smoke.sh    # end-to-end contract checks
./scripts/trace.sh    # one payment, asserts a complete trace in Jaeger
kind delete cluster --name ledgerline
```

Make the provider sick without a rebuild:

```bash
kubectl -n ledgerline set env deploy/psp-sim PSP_LATENCY_MS=3000   # timeouts -> pending
kubectl -n ledgerline set env deploy/psp-sim PSP_ERROR_RATE=1      # every charge 503
```

## Repository

| Path | What |
| --- | --- |
| `services/gateway` | Edge reverse proxy with a 3 s request budget |
| `services/payments` | Payments API: idempotency, provider call, outbox |
| `services/psp-sim` | Fake payment provider with injectable latency and errors |
| `pkg/telemetry` | OpenTelemetry setup shared by all services |
| `migrations/` | Numbered SQL migrations, applied by `scripts/migrate.sh` |
| `deploy/` | Kubernetes manifests for kind |
| `docs/adr/` | Architecture decision records |
| `docs/evidence/` | Captured proof (traces, test output) behind each gate |

## Decisions

| ADR | Decision |
| --- | --- |
| [001](docs/adr/001-local-platform-kind-ko.md) | kind + ko as the local platform |
| [002](docs/adr/002-transactional-outbox.md) | Payment and its event in one transaction (outbox) |
| [003](docs/adr/003-provider-outcomes.md) | A provider timeout is unknown, not failed |
| [004](docs/adr/004-tracing.md) | OpenTelemetry → Collector → Jaeger; tracing never breaks payments |
| [005](docs/adr/005-claude-code-hooks.md) | What the Claude Code hooks block on |

## Stack

Go 1.27 · Kubernetes (kind) · ko · PostgreSQL (CloudNativePG) ·
OpenTelemetry Collector 0.165 · Jaeger 2.23 · GitHub Actions (tests with
`-race`, golangci-lint, govulncheck, end-to-end on kind).

Budget: €0. Everything here is open source on the GitHub free tier.

## Roadmap

Five gates, from one trace end to end (met) to SLOs and chaos tooling, a
published game-day postmortem, signed releases with SBOMs, and upstream
contributions. Dates and current state: [`docs/STATUS.md`](docs/STATUS.md).
