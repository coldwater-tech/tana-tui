package theme

import "charm.land/lipgloss/v2"

var (
	// Panel borders
	SidebarBorder = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62"))

	DetailBorder = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62"))

	FocusedBorder = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("86"))

	// Status bar
	StatusBar = lipgloss.NewStyle().
		Background(lipgloss.Color("236")).
		Foreground(lipgloss.Color("252")).
		Padding(0, 1)

	StatusBarKey = lipgloss.NewStyle().
		Background(lipgloss.Color("62")).
		Foreground(lipgloss.Color("230")).
		Padding(0, 1).
		Bold(true)

	// Node display
	TagBadge = lipgloss.NewStyle().
		Foreground(lipgloss.Color("86")).
		Bold(true)

	FieldName = lipgloss.NewStyle().
		Foreground(lipgloss.Color("172")).
		Bold(true)

	FieldValue = lipgloss.NewStyle().
		Foreground(lipgloss.Color("252"))

	NodeDone = lipgloss.NewStyle().
		Foreground(lipgloss.Color("242")).
		Strikethrough(true)

	// Title
	Title = lipgloss.NewStyle().
		Foreground(lipgloss.Color("230")).
		Bold(true).
		Padding(0, 1)

	// Subtle text
	Subtle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("242"))

	// Node reference (linked nodes like "Friedrich Nietzsche")
	NodeRef = lipgloss.NewStyle().
		Foreground(lipgloss.Color("111")).
		Underline(true)

	// Selected link (currently highlighted navigable item)
	SelectedLink = lipgloss.NewStyle().
		Background(lipgloss.Color("62")).
		Foreground(lipgloss.Color("230")).
		Bold(true)

	// Error
	ErrorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("196")).
		Bold(true)
)
