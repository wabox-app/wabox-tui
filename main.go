// Command wabox-tui is a full-screen terminal client for a wabox installation.
// It drives the wabox-bot and wabox CLIs; it never reads wabox's internal
// on-disk state directly (see SPEC.md, Contract rule).
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wabox-app/wabox-tui/internal/ui"
	"github.com/wabox-app/wabox-tui/internal/wabox"
)

func main() {
	client := wabox.NewClient()
	p := tea.NewProgram(ui.New(client), tea.WithAltScreen())
	final, err := p.Run()
	if m, ok := final.(ui.Model); ok {
		m.Close()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "wabox-tui:", err)
		os.Exit(1)
	}
}
