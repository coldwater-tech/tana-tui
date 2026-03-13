package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/coldwater-tech/tana-tui/internal/mcp"
	"github.com/coldwater-tech/tana-tui/internal/tana"
	"github.com/coldwater-tech/tana-tui/internal/theme"
)

type AllTagsMsg struct {
	Tags []tana.Tag
}

type TagSchemaLoadedMsg struct {
	Schema tana.TagSchema
}

type Tags struct {
	tags    []tana.Tag
	schema  *tana.TagSchema
	cursor  int
	active  bool
	width   int
	height  int
	client  *mcp.Client
	loading bool
	err     string
}

func NewTags(client *mcp.Client) Tags {
	return Tags{client: client}
}

func (t Tags) Update(msg tea.Msg) (Tags, tea.Cmd) {
	if !t.active {
		return t, nil
	}

	switch msg := msg.(type) {
	case AllTagsMsg:
		t.tags = msg.Tags
		t.loading = false
		return t, nil

	case TagSchemaLoadedMsg:
		t.schema = &msg.Schema
		t.loading = false
		return t, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			if t.schema != nil {
				t.schema = nil
			} else {
				t.active = false
			}
			return t, nil
		case "j", "down":
			if t.cursor < len(t.tags)-1 {
				t.cursor++
			}
		case "k", "up":
			if t.cursor > 0 {
				t.cursor--
			}
		case "enter":
			if t.cursor < len(t.tags) {
				t.loading = true
				tag := t.tags[t.cursor]
				return t, func() tea.Msg {
					var schema tana.TagSchema
					err := t.client.CallToolJSON("get_tag_schema", map[string]any{"tagId": tag.ID}, &schema)
					if err != nil {
						return SidebarErrMsg{Err: err}
					}
					return TagSchemaLoadedMsg{Schema: schema}
				}
			}
		}
	}

	return t, nil
}

func (t Tags) View() string {
	if !t.active {
		return ""
	}

	var b strings.Builder
	b.WriteString(theme.Title.Render("Tag Management"))
	b.WriteString("\n\n")

	if t.loading {
		b.WriteString(theme.Subtle.Render("Loading..."))
		return b.String()
	}

	if t.err != "" {
		b.WriteString(theme.ErrorStyle.Render(t.err))
		return b.String()
	}

	if t.schema != nil {
		// Show tag schema detail
		b.WriteString(theme.TagBadge.Render("#" + t.schema.Name))
		b.WriteString("\n\n")
		if len(t.schema.Fields) == 0 {
			b.WriteString(theme.Subtle.Render("No fields defined"))
		} else {
			b.WriteString(theme.FieldName.Render("Fields:"))
			b.WriteString("\n")
			for _, f := range t.schema.Fields {
				dt := f.DataType
				if dt == "" {
					dt = "text"
				}
				b.WriteString(fmt.Sprintf("  %s (%s)\n", f.Name, dt))
			}
		}
		b.WriteString("\n" + theme.Subtle.Render("Esc to go back"))
		return b.String()
	}

	// Show tag list
	for i, tag := range t.tags {
		line := fmt.Sprintf("#%-20s %d nodes", tag.Name, tag.Count)
		if i == t.cursor {
			line = lipgloss.NewStyle().
				Background(lipgloss.Color("62")).
				Foreground(lipgloss.Color("230")).
				Width(t.width - 4).
				Render(line)
		}
		b.WriteString(line + "\n")
	}

	b.WriteString("\n" + theme.Subtle.Render("Enter to view schema, Esc to close"))
	return b.String()
}

func (t *Tags) Activate() tea.Cmd {
	t.active = true
	t.cursor = 0
	t.schema = nil
	t.loading = true
	t.err = ""
	return func() tea.Msg {
		var tags []tana.Tag
		err := t.client.CallToolJSON("list_tags", nil, &tags)
		if err != nil {
			return SidebarErrMsg{Err: err}
		}
		return AllTagsMsg{Tags: tags}
	}
}

func (t Tags) SetSize(w, h int) Tags {
	t.width = w
	t.height = h
	return t
}
