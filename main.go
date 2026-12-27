package main

import (
	"fmt"
	"os"

	"com.stochX/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	m := tui.NewModel("RELIANCE.NS", 30, 1000)
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Printf("error: %v\n", err)
		os.Exit(1)
	}
}
