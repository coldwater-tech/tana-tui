package ui

import (
	"github.com/coldwater-tech/tana-tui/internal/theme"
)

type KeyHint struct {
	Key  string
	Desc string
}

func renderStatusBar(width int, hints []KeyHint, message string) string {
	var parts string
	for i, h := range hints {
		if i > 0 {
			parts += "  "
		}
		parts += theme.StatusBarKey.Render(h.Key) + " " + h.Desc
	}

	if message != "" {
		parts += "  " + theme.Subtle.Render(message)
	}

	return theme.StatusBar.Width(width).Render(parts)
}

func defaultHints() []KeyHint {
	return []KeyHint{
		{"j/k", "navigate"},
		{"Tab", "detail"},
		{"Enter", "expand"},
		{"/", "search"},
		{"?", "help"},
	}
}

func detailHints() []KeyHint {
	return []KeyHint{
		{"j/k", "scroll"},
		{"Tab", "next link"},
		{"Enter", "open link"},
		{"Esc", "deselect"},
		{"Shift+Tab", "back"},
	}
}
