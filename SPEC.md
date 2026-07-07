# wabox-tui — Spec (v2)

**Status:** Draft v2.0 · 2026-07-06 (supersedes the fzf-based v0.1, discarded — insufficient interactivity for configuration workflows)
**Repo:** standalone sibling project (`wabox-tui`), separate from `wabox-core` and `wabox-bot`
**Stack:** Go 1.22+, Bubble Tea + Bubbles + Lipgloss; fsnotify for refresh triggers. Single static binary, no runtime deps.

## Problem Statement

Operating a wabox installation means juggling two CLIs (`wabox`, `wabox-bot`), a bash config file, WhatsApp slash commands, and log tailing. There is no single interactive surface to watch conversations, chat locally, answer permission requests, edit configuration, manage the allow list, or maintain workdirs. The v1 fzf design could observe but not *manage* — forms, multi-pane layouts, and stateful editing are beyond glue-script territory.

## Goals

1. One full-screen terminal app to run the whole environment: conversations + local chat, permissions, bot & core status, bot config, allow list, workdir maintenance.
2. Stay a **client**: all reads/writes go through the two CLIs' stable contracts. The TUI never parses `$STATE_DIR` or core's data dir directly.
3. Interactive but safe: every destructive action (deny, `gc --yes`, `rm`, allow-list removal) gets an explicit confirm step; nothing is one-keystroke destructive.
4. Ship as a single binary (`go install` / goreleaser artifacts) that works over SSH.

## Non-Goals

- Replacing either CLI — scripting stays on `wabox-bot …` / `wabox …`.
- A daemon or server component. The TUI is a foreground process; when it exits, nothing of it remains running.
- wabox-core *pairing* flows (QR rendering) in v1 — `wabox config`/`pair` remain terminal-interactive on their own; the TUI shows pairing status and tells you which command to run. (P1 candidate: embedded QR via `pair` passthrough.)
- Editing wabox-core's `config.json` (paths/folders). Display-only; changing gateway paths mid-flight is a reinstall-grade operation.
- Windows terminal support beyond what Bubble Tea gives for free.

## Architecture

```
┌───────────────────────── wabox-tui (Go/Bubble Tea) ─────────────────────────┐
│  exec: wabox-bot state --json --sizes · transcript --json · answer · cmd    │
│        send · prompt · gc · rm · config get/set/list --json                 │
│  exec: wabox allow list/add/remove · wabox status                           │
│  watch (fsnotify, paths from state --json): inbox/ outbox/ sessions/        │
└──────────────────────────────────────────────────────────────────────────────┘
```

- **Contract rule (binding):** filesystem *watching* (to trigger refresh) is allowed on paths `state --json` reports; filesystem *reading* of internal layouts is not. Data always comes from CLI stdout. CI greps the Go code for `STATE_DIR`-shaped path literals.
- **Version gate:** on startup run `wabox-bot version` and `state --json`; `version` field > known ⇒ warn-and-continue, missing verbs ⇒ feature-degrade with a visible notice (e.g. no `gc` verb ⇒ Maintenance tab shows "requires wabox-bot ≥ X").
- All CLI calls are context-timeout wrapped; a hung call never freezes the UI (Bubble Tea `tea.Cmd` async pattern).

### Companion change required in wabox-bot (prerequisite PR, own design doc)

**`wabox-bot config list --json | get <VAR> | set <VAR> <value> | unset <VAR>`** — the config file is sourced bash; the TUI must not rewrite it heuristically. `list --json` returns the known vars with masked secrets; `set`/`unset` validate against the known set and rewrite the config file atomically; `get` prints the effective value. Exit codes: 0 ok, 1 unknown var/usage.

Additive and useful beyond the TUI. `transcript` already emits versioned JSON (no change needed); `state --sizes` lands with the workdir-lifecycle plan.

## UI Design

Global layout: header (daemon ● running/stopped · backend · version · pending-permission count), left sidebar (conversation list), main pane (tab per mode), footer (context keybindings + help).

**Screens/tabs:**

1. **Conversations (default).** Sidebar: pretty conv_key/pushName, relative time, unread-style badge for fresh activity, ⚠ for pending permission, 🔒 busy. Main pane tabs per conversation:
   - **Chat** — transcript (live, fsnotify-triggered reload), input box at the bottom. Enter sends via `send`; `Ctrl+P` toggles *prompt mode* (input goes to `prompt` — an agent turn — visually distinct so you always know which one you're doing). Permission banner renders inline with `[a]pprove / [d]eny` when pending.
   - **Info** — workdir (+ sizes, editable via `/cwd`-through-`cmd` with a path input), model/mode/system overrides (select/edit → `cmd`), session id, `[c]lear session` with confirm.
2. **Status.** `wabox status` + `state --json` daemon block: service state, paths, pairing status, log file location; `[l]` opens an in-app log tail (`tail -f` of the reported log_file — display-only stream).
3. **Config.** Form over `config list --json`: grouped vars (core loop, backend, transcription, rich-reply, proactive), current vs default, inline edit → `config set`, restart-required flag surfaced ("daemon restart needed for X"). Secrets shown masked with explicit reveal.
4. **Allow list.** `wabox allow list` table; add (input with number normalization preview) / remove (confirm) → `wabox allow add/remove`.
5. **Maintenance.** Per-conversation and global: `gc` dry-run rendered as a reclaimable-space table → confirm → `gc --yes`; `rm <slug>` with the same preserved-path semantics the verb enforces (shows what will and won't be deleted); prune legacy symlinks note.

**Interaction principles:** every action reachable by keyboard only; `?` overlay lists bindings; all mutations show the CLI command they're about to run in the confirm dialog (transparency = trainability — users learn the CLI by using the TUI).

## Requirements

### P0 — cannot ship without

1. Conversation sidebar + Chat tab: live transcript (`transcript --json` + fsnotify refresh), send, prompt mode, permission approve/deny (with expired-request handling).
2. Info tab: overrides + workdir view/edit, clear session (all via `cmd`).
3. Status screen incl. log tail.
4. Config screen backed by the new `config` verb (companion PR merged first).
5. Allow-list screen.
6. Maintenance screen (`gc` dry-run→apply, `rm` with confirm) — degrade gracefully if verbs absent.
7. Version/feature gating; every CLI call timeout-wrapped; no direct state reads (CI-enforced).
8. Confirm dialogs for all destructive actions showing the underlying command.

### P1 — fast follow

- Embedded pairing (`wabox pair` passthrough with QR rendering).
- Transcript search; conversation filtering in the sidebar.
- Multiple installations (`--config` profiles / SSH remotes via `wabox-tui --exec-prefix "ssh host"`).
- Theming (Lipgloss adaptive palettes).

### P2 — future

- Heartbeat/scheduled-task management UI (edit crontab entries it recognizes).
- wabox-tui as a `wabox` plugin subcommand (`wabox tui`) if the org wants one entrypoint.

## Success Criteria

Cold start to interactive < 500 ms with 50 conversations (one `state --json` + lazy transcripts). A permission request is answerable in ≤ 3 keystrokes from app focus. Config edit round-trip (`set` + reload) < 1 s. Zero direct internal-layout reads (CI grep). The operator can go from fresh install to configured allow list + first local chat without touching another terminal.

## Open Questions

1. **(product, non-blocking)** Group conversations in prompt mode: `prompt` runs a turn visible to the whole group — should prompt mode be disabled for groups by default?
2. **(engineering, non-blocking)** Log tail: raw `tail -f` vs parsing log levels for coloring — start raw, revisit.
3. **(engineering, blocking for Config tab only)** Does `config set` need daemon reload semantics (SIGHUP handler in wabox-bot) or is "restart required" labeling enough for v1? Current lean: labeling only.

## Phasing

1. **Phase 0 (wabox-bot companion PR):** `config get/set/list --json` + `transcript --json`.
2. **Phase 1:** app skeleton (Bubble Tea model, CLI runner with timeouts, version gate) + Conversations/Chat/permissions.
3. **Phase 2:** Info, Status (+log tail), Allow list.
4. **Phase 3:** Config + Maintenance.
5. **Phase 4:** polish — goreleaser, install docs, README demo GIF.
