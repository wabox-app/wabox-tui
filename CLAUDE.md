# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Current state

Greenfield. The repo currently contains only `SPEC.md` (Spec v2.0) — no Go code, no `go.mod` yet. **`SPEC.md` is the source of truth**; read it before implementing anything. When scaffolding, follow the phasing in SPEC.md §Phasing rather than building screens ad hoc.

## What this is

`wabox-tui` is a single-binary, full-screen terminal app (Go 1.22+, Bubble Tea + Bubbles + Lipgloss, fsnotify) for operating a wabox installation: watching conversations, local chat, answering permission requests, editing bot config, managing the allow list, and workdir maintenance. It is a **client** of two existing CLIs — it never runs a daemon or server of its own.

It lives alongside sibling repos (not vendored here): `../wabox-core` (the `wabox` CLI + WhatsApp inbox/outbox gateway) and `../wabox-bot` (the bash bridge daemon exposing the `wabox-bot` verbs this TUI drives).

## Binding architectural constraints

These are non-negotiable rules from the spec — violating them is a design error, not a style nit:

- **CLI-only data access.** All reads and writes go through `wabox-bot …` and `wabox …` stdout/exit codes. The TUI must **never** parse `$STATE_DIR`, the core data dir, the sourced-bash config file, or any internal on-disk layout. filesystem *watching* (fsnotify, to trigger a refresh) is allowed **only** on paths that `wabox-bot state --json` reports; filesystem *reading* of those layouts is forbidden. CI greps the Go source for `STATE_DIR`-shaped path literals — keep it clean.
- **Every CLI call is context-timeout wrapped** and runs as an async `tea.Cmd`. A hung or slow CLI call must never freeze the UI.
- **Nothing is one-keystroke destructive.** Every mutating/destructive action (deny, `gc --yes`, `rm`, allow-list removal, clear session) requires an explicit confirm step, and the confirm dialog shows the exact CLI command it is about to run (transparency doubles as user training).
- **Version/feature gating.** On startup, run `wabox-bot version` and `state --json`. Newer-than-known version ⇒ warn and continue; a missing verb ⇒ degrade that feature gracefully with a visible notice (e.g. no `gc` verb ⇒ Maintenance tab shows "requires wabox-bot ≥ X"), never a crash.

## CLI contract this TUI consumes

Drive these verbs (see SPEC.md §Architecture for the authoritative list):

- `wabox-bot`: `state --json [--sizes]`, `transcript <slug> --json`, `answer`, `cmd`, `send`, `prompt`, `gc [--yes]`, `rm <slug>`, `config list --json | get <VAR> | set <VAR> <value>`, `version`.
- `wabox`: `allow list|add|remove`, `status`.

`send` posts a plain WhatsApp reply; `prompt` runs an agent turn (a distinct mode the UI must visually separate). `cmd` issues slash commands (`/cwd`, `/clear`, `/model`, `/mode`, `/system`, …).

**Companion prerequisite:** `config get/set/list --json` and `transcript --json` are new `wabox-bot` verbs added by a companion PR in the `wabox-bot` repo (Phase 0). The Config tab (P0 #4) cannot be finished until that PR merges. Verify the verbs exist against the installed `wabox-bot` before assuming them.

## Development

No build system is committed yet. Once `go.mod` exists, this is a standard Go module — use the ordinary toolchain:

```bash
go build ./...          # build
go run .                # run the TUI (needs a live wabox-bot install to exercise)
go test ./...           # all tests
go test -run TestName ./path/to/pkg   # a single test
go vet ./... && gofmt -l .            # vet + formatting check
```

Distribution is a single static binary via `go install` / goreleaser (Phase 4). Exercising the app end-to-end requires an installed, running `wabox-bot` gateway on the machine.
