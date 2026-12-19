# Ledgerline

A small Go payments platform with a double-entry ledger, built to be broken (chaos game days) and audited (SBOMs, signing, VEX, mappings to EU DORA and CRA). The code, ADRs and `docs/STATUS.md` hold the details; this file only covers what they don't.

These are the instructions for every coding agent in this repo (Claude Code, Copilot CLI, OpenCode). `CLAUDE.md` imports this file and adds only what is specific to Claude Code.

## Constraints

- €0 budget: open source, the GitHub free tier and the Codespaces quota only. Don't add paid services or hosts; the evidence in the repo is the demo.
- Dev machine: an 8 GB laptop with WSL2 capped at 5 GB. Docker Desktop has to be running before bring-up (`up.sh` checks).
- Lean profile on the laptop: single-node kind, 1 replica per service (gateway 2), NATS with 1 node, Jaeger in-memory. Chaos Mesh only from week 9 (28 Dec 2026), the Sigstore policy-controller from week 12 (18 Jan 2027), and Dependency-Track never on the laptop.
- Heavy work (game days, Dependency-Track, re-runs) goes to a 4-core / 16 GB Codespace. Delete it once the results are pushed.
- Close browser tabs before bring-up; check `docker stats --no-stream` when memory is in doubt.

## Every session starts from zero

The cluster is deleted at the end of each session. Bring-up takes about 3 minutes:

```bash
./scripts/up.sh            # cluster, CNPG, Postgres, migrations, services
./scripts/up.sh --deploy   # rebuild and redeploy the Go services only
kind delete cluster --name ledgerline   # end of session
```

Jaeger is in-memory: capture any trace evidence into `docs/evidence/` before teardown.

## When a change is done

- Go code: `gofmt -l .` prints nothing, and `go vet ./...` and `go test -race ./...` pass. Run them yourself and paste the last lines; only Claude Code has hooks that run them automatically. `golangci-lint` and `govulncheck` run in CI.
- Money paths (`services/payments/`, the ledger, `migrations/`, anything touching idempotency or the outbox) start with a failing test. Paste its failure before writing the implementation, then its pass. A test written after the code tends to just confirm what the code does; seeing it fail first proves it can catch the bug.
- Anything that touches the running platform: `./scripts/smoke.sh` and `./scripts/trace.sh` pass against a fresh bring-up. Paste their final lines into the session.
- A design decision gets an ADR in `docs/adr/` (next free number).
- Migrations: never edit one that has been applied (anything on `main`); add a new numbered file. `migrate.sh` skips applied files by name, so an edit silently never runs on an existing database, and `e2e` starts from an empty one, so it can't catch that. Each file runs in one transaction, so nothing that can't run inside one (e.g. `CREATE INDEX CONCURRENTLY`).
- Work goes on a branch and lands through a PR with green CI.

## Agents other than Claude Code

Claude Code is the main agent. Other agents (Copilot CLI, OpenCode) take the chores, where a check decides whether the work is right:

- Good fits: tests for code that already exists, lint and vet fixes, CI workflows, `deploy/` manifests, `scripts/`, renames, docs formatting, commit messages and PR descriptions.
- Don't change the money paths (`services/payments/`, the ledger, `migrations/`, anything touching idempotency or the outbox), and don't write ADRs. If a task needs either, stop and say so.
- If a task can't be done within its own rules, stop and explain why. Don't bend a rule, and don't quietly deliver a weaker version. Example: "raise coverage without testing `main()`" can't work when every function but `main()` is already at 100%.
- A test must be able to fail: assert a status code, body, header or value, never just "no error". Coverage is not the goal. To check a test, break the code under test for a moment and confirm the test fails.
- Don't add dependencies to `go.mod` unless the task asks for it. Every dependency shows up in the SBOM and `govulncheck`.
- Don't bring up the cluster (`up.sh`, `kind`, `kubectl`). If a change needs `smoke.sh` or `trace.sh`, say so; the author runs them.
- Leave changes uncommitted unless the task says to commit; the reviewer reads `git diff`. Never push, merge a PR, or change GitHub settings.

## Commits and PRs

PRs are squash-merged, so each PR becomes one commit on `main`: the PR title is its subject, and the branch's commit messages are its body.

- One concern per PR. Split a docs change from a code change rather than mixing them.
- PR title: `area: what changed`, lower-case area and summary (proper nouns keep their capitals), no trailing period, at most 72 characters. The area is the part of the repo, e.g. `gateway`, `payments`, `psp-sim`, `ledger`, `platform`, `tracing`, `migrations`, `ci`, `docs`, `labs`, `dev`. The `pr-title` CI check enforces the format.
- Commit bodies say why, not just what: the decision and its alternative, the failure it prevents, what was measured, and how it was verified (tests, `smoke.sh` 27/27). Wrap at 72 columns.
- No diary prefixes (`day-05: ...`) and no `wip` / `fix stuff` / `address review` commits: fold fix-ups into the commit they fix before opening the PR.
- Keep `Co-Authored-By` trailers on AI-assisted commits.
- Never rewrite `main`. It's protected; history was cleaned once, on 26 Nov 2026.

## Writing

- Domain terms mean what `docs/glossary.md` says. Use those words in code, commits and docs, and don't invent synonyms. A new term gets an entry there before it's used.
- Numbers, not adjectives: latency, memory, time to detect, time to recover. Say when a number is a single sample.
- Regulation: cite EUR-Lex article numbers (DORA = Reg. (EU) 2022/2554, CRA = Reg. (EU) 2024/2847). Write "maps to" or "provides evidence for", not "compliant". Write "EU DORA" in full, because "DORA metrics" is an unrelated DevOps term.
