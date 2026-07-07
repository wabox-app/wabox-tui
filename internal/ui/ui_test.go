package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wabox-app/wabox-tui/internal/wabox"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.6.0", "0.6.0", 0},
		{"0.7.0", "0.6.0", 1},
		{"0.6.0", "0.7.0", -1},
		{"0.6.1", "0.6.0", 1},
		{"1.0.0", "0.9.9", 1},
		{"v0.6.0", "0.6.0", 0},
		{"0.6", "0.6.0", 0},
		{"0.7.0-rc1", "0.6.0", 1},
	}
	for _, c := range cases {
		if got := compareVersions(c.a, c.b); got != c.want {
			t.Errorf("compareVersions(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

// sampleState builds a state with one pending-permission conversation.
func sampleState() *wabox.State {
	model := "sonnet"
	return &wabox.State{
		Version: 1,
		Daemon:  wabox.Daemon{Running: true, Backend: "claude-code", WaboxBotVersion: "0.6.0"},
		Conversations: []wabox.Conversation{
			{
				Slug:        "abc",
				ConvKey:     "123@lid",
				Workdir:     "/home/x",
				LastMessage: &wabox.LastMessage{At: 1783392027, Direction: "in", Preview: "hi"},
				Overrides:   wabox.Overrides{Model: &model},
				Pending: &wabox.PendingPermission{
					OriginalPrompt: "read a file",
					Denials:        []wabox.Denial{{ToolName: "Read"}},
				},
			},
			{Slug: "def", ConvKey: "456@lid", LastMessage: &wabox.LastMessage{At: 1783392027, Direction: "out", Preview: "bye"}},
		},
	}
}

func TestViewRendersHeadless(t *testing.T) {
	m := New(wabox.NewClient())
	// Feed a size, then a state; View must not panic and should reflect data.
	tm, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = tm.(Model)
	tm, _ = m.Update(stateMsg{state: sampleState()})
	m = tm.(Model)

	out := m.View()
	if !strings.Contains(out, "running") {
		t.Error("header should show running daemon")
	}
	if !strings.Contains(out, "1 pending") {
		t.Error("header should show pending count")
	}
	if !strings.Contains(out, "permission request") {
		t.Error("selected pending conversation should show the permission banner")
	}
}

func TestWatcherStartsOnceWithPaths(t *testing.T) {
	m := New(wabox.NewClient())
	tm, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = tm.(Model)

	st := sampleState()
	st.Daemon.Inbox = "/some/inbox" // presence of paths triggers watcher startup

	tm, cmd := m.Update(stateMsg{state: st})
	m = tm.(Model)
	if !m.watcherStarting {
		t.Fatal("watcher should be marked starting after first state with paths")
	}
	if cmd == nil {
		t.Fatal("expected a batched startup command")
	}

	// A second snapshot before the watcher is ready must not re-trigger startup.
	before := m.watcherStarting
	tm, _ = m.Update(stateMsg{state: st})
	m = tm.(Model)
	if m.watcherStarting != before {
		t.Error("watcher startup should not fire twice")
	}

	// A nil watcher (unwatchable paths) must reset so a later snapshot retries.
	tm, _ = m.Update(watcherReadyMsg{w: nil})
	m = tm.(Model)
	if m.watcherStarting {
		t.Error("nil watcher should reset watcherStarting for retry")
	}
}

func TestFSEventTriggersReload(t *testing.T) {
	m := New(wabox.NewClient())
	tm, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = tm.(Model)
	tm, _ = m.Update(stateMsg{state: sampleState()})
	m = tm.(Model)

	_, cmd := m.Update(fsEventMsg{})
	if cmd == nil {
		t.Fatal("fs event should produce a reload command")
	}
}

func TestPendingCountAndSelectionClamp(t *testing.T) {
	m := New(wabox.NewClient())
	tm, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = tm.(Model)
	m.selected = 99 // out of range on purpose
	tm, _ = m.Update(stateMsg{state: sampleState()})
	m = tm.(Model)
	if m.selected != 1 {
		t.Errorf("selection should clamp to last index, got %d", m.selected)
	}
	if m.pendingCount() != 1 {
		t.Errorf("pendingCount=%d want 1", m.pendingCount())
	}
}
