# Ledgerline

@AGENTS.md

The instructions shared by every coding agent live in `AGENTS.md`, imported above. This file holds only what is specific to Claude Code.

## Hooks

Two hooks in `.claude/settings.json` (ADR-005) give feedback without being asked: after every edit, `gofmt` on the file and `go vet` on its package; at the end of every turn, `go test -race ./...` while Go files differ from `origin/main`. Go's test cache keeps an unchanged re-run at ~0.4 s (single sample). Other agents don't have these hooks, which is why `AGENTS.md` tells them to run the checks themselves.
