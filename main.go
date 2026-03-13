package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/coldwater-tech/tana-tui/internal/mcp"
	"github.com/coldwater-tech/tana-tui/internal/ui"
)

func main() {
	token, err := mcp.ReadToken()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading MCP token: %v\n", err)
		fmt.Fprintf(os.Stderr, "Make sure Tana desktop is running and configured for Claude Code.\n")
		os.Exit(1)
	}

	client := mcp.NewClient(token)
	app := ui.NewApp(client)

	p := tea.NewProgram(app)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
