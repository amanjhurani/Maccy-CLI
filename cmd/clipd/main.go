package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/you/clipd/internal/clipboard"
	"github.com/you/clipd/internal/history"
	"github.com/you/clipd/internal/ui"
)

func main() {
	store, err := history.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "clipd: failed to open history: %v\n", err)
		os.Exit(1)
	}
	defer store.Close()

	watcher := clipboard.NewWatcher()
	watcher.Start()

	model := ui.New(store, watcher)

	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),       // full-screen TUI, restores terminal on exit
		tea.WithMouseCellMotion(), // optional mouse support
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "clipd: %v\n", err)
		os.Exit(1)
	}
}
