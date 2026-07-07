# wabox-tui

A full-screen terminal app for operating a [wabox](https://github.com/wabox-app)
installation — watch conversations, answer the agent's permission requests, and
keep an eye on the daemon, all from one keyboard-driven surface.

wabox-tui is a **client**: every read and write goes through the stable
`wabox-bot` and `wabox` CLIs. It runs no daemon of its own, and it never reads
wabox's internal on-disk state directly.

> **Status:** early. Phase 1 (conversations, live chat transcript, permission
> approve/deny, daemon status, fsnotify auto-refresh) is working. Sending
> messages, config editing, allow-list and maintenance screens depend on
> `wabox-bot` verbs that are still landing — see [Roadmap](#roadmap).

## Requirements

- **Go 1.22+** (built and tested with the current toolchain).
- A working **[`wabox-bot`](https://github.com/wabox-app) ≥ 0.6.0** install on
  `PATH`, exposing `state --json`, `transcript`, `cmd`, and `answer`.
- The **`wabox`** CLI on `PATH` (used for status / allow-list screens).

The TUI talks to whatever daemon `wabox-bot` is configured against; start the
daemon separately as usual.

## Install

```bash
go install github.com/wabox-app/wabox-tui@latest
```

Or from a checkout:

```bash
git clone https://github.com/wabox-app/wabox-tui
cd wabox-tui
go build -o wabox-tui .
./wabox-tui
```

## Usage

Run it in a terminal with `wabox-bot` reachable on `PATH`:

```bash
wabox-tui
```

### Keys

| Key        | Action                                             |
| ---------- | -------------------------------------------------- |
| `↑` / `k`  | Previous conversation                              |
| `↓` / `j`  | Next conversation                                  |
| `a`        | Approve the selected conversation's permission     |
| `d`        | Deny the selected conversation's permission        |
| `r`        | Manual refresh                                     |
| `q` / `^C` | Quit                                               |

The transcript reloads on its own when messages arrive: wabox-tui watches the
inbox/outbox directories the daemon reports and refreshes on change (the footer
shows `live` when this is active). `r` is there for when you want to force it.

## Design

```
┌──────────────── wabox-tui (Go · Bubble Tea) ────────────────┐
│  exec: wabox-bot state --json · transcript · cmd · answer   │
│  exec: wabox status · allow …                               │
│  watch (fsnotify): inbox/ outbox/ state_dir/  → refresh     │
└─────────────────────────────────────────────────────────────┘
```

Two rules shape the codebase:

- **CLI-only data.** All data comes from CLI stdout. The app never parses
  `$STATE_DIR`, the core data dir, or the sourced-bash config. Filesystem
  *watching* (to trigger a refresh) is allowed only on paths `state --json`
  reports; filesystem *reading* of those layouts is not.
- **Nothing is one-keystroke destructive**, and every CLI call is
  timeout-wrapped so a hung binary never freezes the UI.

Layout:

- `internal/wabox/` — the CLI client (timeout-bounded exec, typed
  `state`/`transcript` decoding) and the fsnotify watcher.
- `internal/ui/` — the Bubble Tea model, views, and async commands.
- `main.go` — wires the client into the program.

See [`SPEC.md`](SPEC.md) for the full product spec and [`CLAUDE.md`](CLAUDE.md)
for contributor guidance.

## Development

```bash
go build ./...                        # build
go run .                              # run against a live wabox-bot
go test ./...                         # all tests
go test -run TestName ./internal/...  # a single test
go vet ./... && gofmt -l .            # vet + format check
```

The `internal/wabox/testdata/` fixtures are captured verbatim from a live
`wabox-bot`; the decode tests fail loudly if the CLI's JSON contract drifts.

## Roadmap

Phased per [`SPEC.md`](SPEC.md):

- **Phase 1 (in progress):** conversation sidebar, Chat transcript, permission
  approve/deny, daemon status, version gate, fsnotify auto-refresh. ✅ mostly done
- **Next:** message send + prompt mode, Info tab (overrides + workdir via `cmd`),
  Status screen with log tail, allow-list screen.
- **Later:** Config screen and Maintenance (`gc`/`rm`) — these require the
  companion `wabox-bot config …--json`, `send`, `prompt`, `gc`, and `rm` verbs.
- **P1:** embedded pairing (QR), transcript search, remote installs over SSH,
  theming.

## License

MIT — see [LICENSE](LICENSE). Copyright (c) 2026 Rodrigo Couto.
