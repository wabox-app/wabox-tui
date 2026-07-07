package ui

import "github.com/charmbracelet/lipgloss"

// Palette — kept small and adaptive so it reads on light and dark terminals.
var (
	colAccent  = lipgloss.AdaptiveColor{Light: "#1a7f37", Dark: "#3fb950"}
	colMuted   = lipgloss.AdaptiveColor{Light: "#57606a", Dark: "#8b949e"}
	colWarn    = lipgloss.AdaptiveColor{Light: "#9a6700", Dark: "#d29922"}
	colDanger  = lipgloss.AdaptiveColor{Light: "#cf222e", Dark: "#f85149"}
	colBorder  = lipgloss.AdaptiveColor{Light: "#d0d7de", Dark: "#30363d"}
	colInBubb  = lipgloss.AdaptiveColor{Light: "#0969da", Dark: "#58a6ff"}
	colOutBubb = colAccent
)

var (
	styleHeader = lipgloss.NewStyle().
			Padding(0, 1).
			Border(lipgloss.NormalBorder(), false, false, true, false).
			BorderForeground(colBorder)

	styleFooter = lipgloss.NewStyle().
			Padding(0, 1).
			Foreground(colMuted).
			Border(lipgloss.NormalBorder(), true, false, false, false).
			BorderForeground(colBorder)

	styleSidebar = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), false, true, false, false).
			BorderForeground(colBorder)

	styleSidebarItem         = lipgloss.NewStyle().Padding(0, 1)
	styleSidebarItemSelected = lipgloss.NewStyle().
					Padding(0, 1).
					Foreground(lipgloss.Color("#ffffff")).
					Background(colAccent).
					Bold(true)

	styleMuted  = lipgloss.NewStyle().Foreground(colMuted)
	styleAccent = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	styleWarn   = lipgloss.NewStyle().Foreground(colWarn)
	styleDanger = lipgloss.NewStyle().Foreground(colDanger).Bold(true)

	styleTurnIn  = lipgloss.NewStyle().Foreground(colInBubb).Bold(true)
	styleTurnOut = lipgloss.NewStyle().Foreground(colOutBubb).Bold(true)

	stylePermBanner = lipgloss.NewStyle().
			Padding(0, 1).
			Margin(0, 1).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colWarn)
)
