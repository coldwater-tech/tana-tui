package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/coldwater-tech/tana-tui/internal/theme"
)

type HelpOverlay struct {
	visible bool
	width   int
	height  int
}

func (h HelpOverlay) View() string {
	if !h.visible {
		return ""
	}

	entries := []struct{ key, desc string }{
		{"j/k, up/down", "Move up/down"},
		{"l/h, right/left", "Expand/collapse"},
		{"Enter", "Open/toggle node"},
		{"Tab", "Switch panel / next link"},
		{"Shift+Tab", "Prev link / back to sidebar"},
		{"Enter", "Open selected link"},
		{"/", "Search"},
		{"n", "Create node"},
		{"e", "Edit node"},
		{"t", "Tag/untag node"},
		{"x", "Check/uncheck (todo)"},
		{"d", "Trash node"},
		{"m", "Move node"},
		{"o", "Open in Tana desktop"},
		{"gt", "Go to today"},
		{"T", "Tag management"},
		{"1/2/3", "Home / Inbox / Library"},
		{"?", "Toggle this help"},
		{"q", "Quit"},
	}

	var b strings.Builder
	b.WriteString(theme.Title.Render("Keybindings"))
	b.WriteString("\n\n")

	for _, e := range entries {
		key := lipgloss.NewStyle().
			Width(16).
			Foreground(lipgloss.Color("86")).
			Bold(true).
			Render(e.key)
		b.WriteString("  " + key + "  " + e.desc + "\n")
	}

	b.WriteString("\n" + theme.Subtle.Render("Press ? or Esc to close"))

	content := b.String()
	boxWidth := 44
	boxHeight := len(entries) + 6

	box := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(1, 2).
		Width(boxWidth).
		Height(boxHeight).
		Render(content)

	// Center the overlay
	return lipgloss.Place(h.width, h.height, lipgloss.Center, lipgloss.Center, box)
}
