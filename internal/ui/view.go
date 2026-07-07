package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/wabox-app/wabox-tui/internal/wabox"
)

func (m Model) View() string {
	if m.width == 0 {
		return "loading…"
	}
	body := lipgloss.JoinHorizontal(
		lipgloss.Top,
		m.sidebarView(),
		m.mainView(),
	)
	return lipgloss.JoinVertical(lipgloss.Left,
		m.headerView(),
		body,
		m.footerView(),
	)
}

func (m Model) headerView() string {
	dot := styleDanger.Render("●") + " stopped"
	backend, version := "—", "—"
	if m.state != nil {
		if m.state.Daemon.Running {
			dot = styleAccent.Render("●") + " running"
		}
		if m.state.Daemon.Backend != "" {
			backend = m.state.Daemon.Backend
		}
		if m.state.Daemon.WaboxBotVersion != "" {
			version = m.state.Daemon.WaboxBotVersion
		}
	}
	left := fmt.Sprintf("wabox-tui  %s  ·  %s  ·  v%s", dot, backend, version)

	right := ""
	if n := m.pendingCount(); n > 0 {
		right = styleWarn.Render(fmt.Sprintf("⚠ %d pending", n))
	}

	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right) - 2
	if gap < 1 {
		gap = 1
	}
	line := left + strings.Repeat(" ", gap) + right
	head := styleHeader.Width(m.width).Render(line)
	if m.versionNote != "" {
		head = lipgloss.JoinVertical(lipgloss.Left, head, styleWarn.Render(" "+m.versionNote))
	}
	return head
}

func (m Model) sidebarView() string {
	h := m.bodyHeight()
	var b strings.Builder
	b.WriteString(styleMuted.Render(" CONVERSATIONS"))
	b.WriteString("\n\n")

	if m.state == nil || len(m.state.Conversations) == 0 {
		b.WriteString(styleMuted.Render("  (none)"))
	}
	for i := range orDefault(m.state) {
		c := m.state.Conversations[i]
		line := m.sidebarItem(c, i == m.selected)
		b.WriteString(line + "\n")
	}
	return styleSidebar.Width(sidebarWidth).Height(h).Render(b.String())
}

func (m Model) sidebarItem(c wabox.Conversation, selected bool) string {
	flags := ""
	if c.Pending != nil {
		flags += "⚠"
	}
	if c.Locked {
		flags += "🔒"
	}
	name := truncate(c.DisplayName(), sidebarWidth-8)
	when := relTime(lastAt(c))
	head := fmt.Sprintf("%-*s %s", sidebarWidth-6, name, when)
	preview := ""
	if c.LastMessage != nil {
		preview = truncate(c.LastMessage.Preview, sidebarWidth-4)
	}

	st := styleSidebarItem
	if selected {
		st = styleSidebarItemSelected
	}
	body := head
	if flags != "" {
		body = flags + " " + head
	}
	if preview != "" {
		body += "\n" + styleMuted.Render("  "+preview)
	}
	return st.Width(sidebarWidth - 2).Render(body)
}

func (m Model) mainView() string {
	w := m.width - sidebarWidth - 1
	if w < 10 {
		w = 10
	}
	cur := m.current()
	if cur == nil {
		return lipgloss.NewStyle().Width(w).Height(m.bodyHeight()).
			Render(styleMuted.Render("\n  No conversation selected."))
	}

	var top string
	if cur.Pending != nil {
		top = m.permBanner(*cur.Pending, w)
	}

	title := styleAccent.Render(" "+cur.DisplayName()) +
		styleMuted.Render("  ·  "+truncate(cur.Workdir, w/2))

	transcriptH := m.bodyHeight() - lipgloss.Height(title)
	if top != "" {
		transcriptH -= lipgloss.Height(top)
	}
	if transcriptH < 1 {
		transcriptH = 1
	}
	m.viewport.Height = transcriptH
	m.viewport.Width = w

	parts := []string{title}
	if top != "" {
		parts = append(parts, top)
	}
	parts = append(parts, m.viewport.View())
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func (m Model) permBanner(p wabox.PendingPermission, w int) string {
	tools := make([]string, 0, len(p.Denials))
	for _, d := range p.Denials {
		if d.ToolName != "" {
			tools = append(tools, d.ToolName)
		}
	}
	toolStr := "a blocked tool"
	if len(tools) > 0 {
		toolStr = strings.Join(tools, ", ")
	}
	msg := styleWarn.Render("⚠ permission request") + "  " +
		fmt.Sprintf("agent wants: %s", toolStr) + "\n" +
		styleMuted.Render(truncate(p.OriginalPrompt, w-6)) + "\n" +
		styleAccent.Render("[a]") + "pprove  " + styleDanger.Render("[d]") + "eny"
	return stylePermBanner.Width(w - 4).Render(msg)
}

func (m Model) footerView() string {
	keys := "↑/↓ move · a approve · d deny · r refresh · q quit"
	if m.watcher != nil {
		keys = "↑/↓ move · a approve · d deny · " + styleMuted.Render("live") + " · r refresh · q quit"
	}
	if m.notice != "" {
		keys = m.notice + styleMuted.Render("   —   "+keys)
	} else if m.err != nil {
		keys = styleDanger.Render("error: " + truncate(m.err.Error(), m.width-10))
	}
	return styleFooter.Width(m.width).Render(keys)
}

func (m Model) bodyHeight() int {
	h := m.height - lipgloss.Height(m.headerView()) - lipgloss.Height(m.footerView())
	if h < 1 {
		return 1
	}
	return h
}

// renderTranscript formats the loaded transcript into the viewport.
func (m *Model) renderTranscript() {
	if !m.ready {
		return
	}
	if m.loadingTr {
		m.viewport.SetContent(styleMuted.Render("\n  loading transcript…"))
		return
	}
	if m.transcript == nil || len(m.transcript.Turns) == 0 {
		m.viewport.SetContent(styleMuted.Render("\n  (no messages yet)"))
		return
	}
	var b strings.Builder
	for _, t := range m.transcript.Turns {
		b.WriteString(m.renderTurn(t))
		b.WriteString("\n")
	}
	m.viewport.SetContent(strings.TrimRight(b.String(), "\n"))
	m.viewport.GotoBottom()
}

func (m *Model) renderTurn(t wabox.Turn) string {
	who := "them"
	st := styleTurnIn
	if t.Direction == "out" {
		who, st = "bot", styleTurnOut
	}
	if t.Name != nil && *t.Name != "" {
		who = *t.Name
	}
	head := st.Render(who) + styleMuted.Render("  "+relTime(t.At))
	text := t.Text
	if text == "" && t.Media != nil {
		text = styleMuted.Render("[" + *t.Media + "]")
	}
	if text == "" {
		text = styleMuted.Render("[empty]")
	}
	return head + "\n" + text + "\n"
}

func lastAt(c wabox.Conversation) int64 {
	if c.LastMessage != nil {
		return c.LastMessage.At
	}
	return 0
}

// orDefault returns a range-able slice length guard for a possibly-nil state.
func orDefault(s *wabox.State) []wabox.Conversation {
	if s == nil {
		return nil
	}
	return s.Conversations
}
