package main

import (
	"fmt"
	"os"

	"apichg/cmd"
	"apichg/internal/agent"
	"apichg/internal/store"
	"apichg/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// Open database
	db, err := store.Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	s := store.NewStore(db)
	registry := agent.NewRegistry()

	// If arguments are provided, run CLI mode
	if len(os.Args) > 1 {
		rootCmd := cmd.NewRootCmd(s, registry)
		if err := rootCmd.Execute(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// No arguments -> launch TUI
	m := tui.NewModel(s, registry)
	p := tea.NewProgram(
		m,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
