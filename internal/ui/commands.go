package ui

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wabox-app/wabox-tui/internal/wabox"
)

// Async messages flowing back into Update. Every CLI call runs as a tea.Cmd so
// the UI never blocks on a slow or hung binary.

type stateMsg struct {
	state *wabox.State
	err   error
}

type transcriptMsg struct {
	slug string
	tr   *wabox.Transcript
	err  error
}

type answeredMsg struct {
	slug    string
	approve bool
	err     error
}

// watcherReadyMsg carries the fsnotify watcher built from the daemon's paths.
type watcherReadyMsg struct {
	w *wabox.Watcher
}

// fsEventMsg fires when the watcher reports (debounced) filesystem activity.
type fsEventMsg struct{}

// loadState fetches a fresh daemon + conversation snapshot.
func loadState(c *wabox.Client) tea.Cmd {
	return func() tea.Msg {
		s, err := c.State(context.Background())
		return stateMsg{state: s, err: err}
	}
}

// loadTranscript fetches the transcript for one conversation.
func loadTranscript(c *wabox.Client, slug string, limit int) tea.Cmd {
	return func() tea.Msg {
		tr, err := c.Transcript(context.Background(), slug, limit)
		return transcriptMsg{slug: slug, tr: tr, err: err}
	}
}

// answerPermission resolves a parked permission request.
func answerPermission(c *wabox.Client, slug string, approve bool) tea.Cmd {
	return func() tea.Msg {
		err := c.Answer(context.Background(), slug, approve)
		return answeredMsg{slug: slug, approve: approve, err: err}
	}
}

// startWatcher builds an fsnotify watcher over the daemon's inbox/outbox/state
// dir (paths reported by state --json — the only dirs the contract lets us
// watch). A nil watcher is fine: the app falls back to manual refresh.
func startWatcher(d wabox.Daemon) tea.Cmd {
	return func() tea.Msg {
		w, err := wabox.NewWatcher(d.Inbox, d.Outbox, d.StateDir)
		if err != nil {
			return watcherReadyMsg{w: nil}
		}
		return watcherReadyMsg{w: w}
	}
}

// waitForFS blocks until the watcher signals, then yields one fsEventMsg. It is
// re-issued after each event to keep the subscription alive.
func waitForFS(w *wabox.Watcher) tea.Cmd {
	if w == nil {
		return nil
	}
	return func() tea.Msg {
		<-w.C()
		return fsEventMsg{}
	}
}
