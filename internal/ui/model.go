package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/wabox-app/wabox-tui/internal/wabox"
)

// KnownBotVersion is the highest wabox-bot version this build was written
// against. A newer daemon triggers a warn-and-continue notice (SPEC version
// gate); missing verbs degrade features individually.
const KnownBotVersion = "0.6.0"

const (
	sidebarWidth   = 34
	transcriptTurn = 200 // turns fetched per conversation
)

// Model is the root Bubble Tea model.
type Model struct {
	client *wabox.Client

	state      *wabox.State
	selected   int
	transcript *wabox.Transcript
	loadingTr  bool

	viewport viewport.Model
	ready    bool
	width    int
	height   int

	watcher         *wabox.Watcher
	watcherStarting bool

	notice      string // transient status line (cleared on next action)
	versionNote string // sticky version-gate warning
	err         error
}

// New builds the root model.
func New(c *wabox.Client) Model {
	return Model{client: c}
}

// Close releases the fsnotify watcher. Call it on the model returned by
// tea.Program.Run.
func (m Model) Close() {
	m.watcher.Close()
}

// Init kicks off the first state load (which also drives the version gate).
func (m Model) Init() tea.Cmd {
	return loadState(m.client)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout()
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case stateMsg:
		return m.handleState(msg)

	case transcriptMsg:
		m.loadingTr = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		if cur := m.current(); cur != nil && cur.Slug == msg.slug {
			m.transcript = msg.tr
			m.renderTranscript()
		}
		return m, nil

	case answeredMsg:
		if msg.err != nil {
			m.notice = styleDanger.Render("answer failed: " + msg.err.Error())
			return m, nil
		}
		verb := "denied"
		if msg.approve {
			verb = "approved"
		}
		m.notice = styleAccent.Render("permission " + verb)
		return m, loadState(m.client) // refresh pending state

	case watcherReadyMsg:
		m.watcher = msg.w
		if msg.w == nil {
			// Paths weren't watchable (daemon down?); allow a retry on a later
			// snapshot rather than giving up forever.
			m.watcherStarting = false
			return m, nil
		}
		return m, waitForFS(m.watcher)

	case fsEventMsg:
		// Filesystem changed: refresh state + the open transcript, then keep
		// listening. The reloads are guarded/coalesced by their own handlers.
		cmds := []tea.Cmd{loadState(m.client), waitForFS(m.watcher)}
		if cur := m.current(); cur != nil {
			cmds = append(cmds, loadTranscript(m.client, cur.Slug, transcriptTurn))
		}
		return m, tea.Batch(cmds...)
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m *Model) handleState(msg stateMsg) (Model, tea.Cmd) {
	if msg.err != nil {
		m.err = msg.err
		return *m, nil
	}
	m.err = nil
	m.state = msg.state
	m.applyVersionGate()

	if m.selected >= len(m.state.Conversations) {
		m.selected = len(m.state.Conversations) - 1
	}
	if m.selected < 0 {
		m.selected = 0
	}

	var cmds []tea.Cmd
	// Start watching the daemon's paths once, on the first snapshot that has them.
	if m.watcher == nil && !m.watcherStarting && m.state.Daemon.Inbox != "" {
		m.watcherStarting = true
		cmds = append(cmds, startWatcher(m.state.Daemon))
	}
	// Load the transcript for the current selection if we don't have it.
	if cur := m.current(); cur != nil {
		if m.transcript == nil || m.transcript.Slug != cur.Slug {
			cmds = append(cmds, m.selectTranscript())
		}
	}
	return *m, tea.Batch(cmds...)
}

func (m *Model) handleKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	m.notice = ""
	switch msg.String() {
	case "q", "ctrl+c":
		return *m, tea.Quit
	case "r":
		return *m, loadState(m.client)
	case "j", "down":
		if m.moveSelection(1) {
			return *m, m.selectTranscript()
		}
	case "k", "up":
		if m.moveSelection(-1) {
			return *m, m.selectTranscript()
		}
	case "a":
		if cur := m.current(); cur != nil && cur.Pending != nil {
			return *m, answerPermission(m.client, cur.Slug, true)
		}
	case "d":
		if cur := m.current(); cur != nil && cur.Pending != nil {
			return *m, answerPermission(m.client, cur.Slug, false)
		}
	}
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return *m, cmd
}

// current returns the selected conversation, or nil.
func (m *Model) current() *wabox.Conversation {
	if m.state == nil || m.selected < 0 || m.selected >= len(m.state.Conversations) {
		return nil
	}
	return &m.state.Conversations[m.selected]
}

func (m *Model) moveSelection(delta int) bool {
	if m.state == nil || len(m.state.Conversations) == 0 {
		return false
	}
	next := m.selected + delta
	if next < 0 || next >= len(m.state.Conversations) {
		return false
	}
	m.selected = next
	return true
}

// selectTranscript clears the stale transcript and loads the current one.
func (m *Model) selectTranscript() tea.Cmd {
	cur := m.current()
	if cur == nil {
		return nil
	}
	m.transcript = nil
	m.loadingTr = true
	m.renderTranscript()
	return loadTranscript(m.client, cur.Slug, transcriptTurn)
}

func (m *Model) applyVersionGate() {
	if m.state == nil {
		return
	}
	got := m.state.Daemon.WaboxBotVersion
	if got != "" && got != KnownBotVersion && compareVersions(got, KnownBotVersion) > 0 {
		m.versionNote = fmt.Sprintf("wabox-bot %s is newer than this build knows (%s) — continuing", got, KnownBotVersion)
	} else {
		m.versionNote = ""
	}
}

func (m *Model) pendingCount() int {
	if m.state == nil {
		return 0
	}
	n := 0
	for i := range m.state.Conversations {
		if m.state.Conversations[i].Pending != nil {
			n++
		}
	}
	return n
}

// layout sizes the viewport to the current window.
func (m *Model) layout() {
	if m.width == 0 || m.height == 0 {
		return
	}
	headerH := lipgloss.Height(m.headerView())
	footerH := lipgloss.Height(m.footerView())
	bodyH := m.height - headerH - footerH
	if bodyH < 1 {
		bodyH = 1
	}
	mainW := m.width - sidebarWidth - 1
	if mainW < 10 {
		mainW = 10
	}
	if !m.ready {
		m.viewport = viewport.New(mainW, bodyH)
		m.ready = true
	} else {
		m.viewport.Width = mainW
		m.viewport.Height = bodyH
	}
	m.renderTranscript()
}

func relTime(ts int64) string {
	if ts == 0 {
		return ""
	}
	d := time.Since(time.Unix(ts, 0))
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

func truncate(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) <= n {
		return s
	}
	if n <= 1 {
		return s[:n]
	}
	return s[:n-1] + "…"
}
