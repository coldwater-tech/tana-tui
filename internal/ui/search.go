package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/bubbles/v2/textinput"
	"github.com/coldwater-tech/tana-tui/internal/mcp"
	"github.com/coldwater-tech/tana-tui/internal/tana"
	"github.com/coldwater-tech/tana-tui/internal/theme"
)

type SearchResultsMsg struct {
	Results []tana.SearchResult
}

type SearchErrMsg struct {
	Err error
}

type Search struct {
	input   textinput.Model
	results []tana.SearchResult
	cursor  int
	active  bool
	width   int
	height  int
	client  *mcp.Client
	loading bool
	err     string
}

func NewSearch(client *mcp.Client) Search {
	ti := textinput.New()
	ti.Placeholder = "Search nodes..."
	ti.CharLimit = 200
	return Search{
		input:  ti,
		client: client,
	}
}

func (s Search) Update(msg tea.Msg) (Search, tea.Cmd) {
	if !s.active {
		return s, nil
	}

	switch msg := msg.(type) {
	case SearchResultsMsg:
		s.results = msg.Results
		s.cursor = 0
		s.loading = false
		s.err = ""
		return s, nil

	case SearchErrMsg:
		s.err = msg.Err.Error()
		s.loading = false
		return s, nil

	case tea.KeyPressMsg:
		key := msg.String()
		switch key {
		case "esc":
			s.active = false
			s.input.Blur()
			return s, nil
		case "enter":
			if s.input.Focused() {
				query := s.input.Value()
				if query != "" {
					s.loading = true
					s.input.Blur()
					return s, s.doSearch(query)
				}
			}
		case "j", "down":
			if !s.input.Focused() && s.cursor < len(s.results)-1 {
				s.cursor++
			}
		case "k", "up":
			if !s.input.Focused() && s.cursor > 0 {
				s.cursor--
			}
		case "/":
			s.input.Focus()
			return s, nil
		}

		if s.input.Focused() {
			var cmd tea.Cmd
			s.input, cmd = s.input.Update(msg)
			return s, cmd
		}
	}

	return s, nil
}

func (s Search) View() string {
	if !s.active {
		return ""
	}

	var b strings.Builder
	b.WriteString(theme.Title.Render("Search"))
	b.WriteString("\n")
	b.WriteString(s.input.View())
	b.WriteString("\n")
	if s.width > 2 {
		b.WriteString(strings.Repeat("─", s.width-2))
	}
	b.WriteString("\n")

	if s.err != "" {
		b.WriteString(theme.ErrorStyle.Render(s.err))
		return b.String()
	}

	if s.loading {
		b.WriteString(theme.Subtle.Render("Searching..."))
		return b.String()
	}

	if len(s.results) == 0 && s.input.Value() != "" {
		b.WriteString(theme.Subtle.Render("No results"))
		return b.String()
	}

	visibleHeight := s.height - 5
	start := 0
	if s.cursor >= visibleHeight {
		start = s.cursor - visibleHeight + 1
	}

	for i := start; i < len(s.results) && i < start+visibleHeight; i++ {
		r := s.results[i]
		line := r.Name
		if len(r.Tags) > 0 {
			var tagNames []string
			for _, t := range r.Tags {
				tagNames = append(tagNames, t.Name)
			}
			tags := theme.TagBadge.Render(" #" + strings.Join(tagNames, " #"))
			line += tags
		}

		if i == s.cursor {
			line = lipgloss.NewStyle().
				Background(lipgloss.Color("62")).
				Foreground(lipgloss.Color("230")).
				Width(s.width - 2).
				Render(line)
		}

		b.WriteString(line + "\n")
	}

	return b.String()
}

func (s *Search) Activate() tea.Cmd {
	s.active = true
	s.results = nil
	s.cursor = 0
	s.err = ""
	s.input.SetValue("")
	return s.input.Focus()
}

func (s *Search) ActivateWithQuery(query string) tea.Cmd {
	s.active = true
	s.results = nil
	s.cursor = 0
	s.err = ""
	s.loading = true
	s.input.SetValue(query)
	s.input.Blur()
	return s.doSearch(query)
}

func (s *Search) SelectedResult() *tana.SearchResult {
	if s.cursor < len(s.results) {
		return &s.results[s.cursor]
	}
	return nil
}

func (s Search) SetSize(w, h int) Search {
	s.width = w
	s.height = h
	s.input.SetWidth(w - 4)
	return s
}

func (s *Search) doSearch(query string) tea.Cmd {
	return func() tea.Msg {
		// Build structured query based on input
		var searchQuery any
		if strings.HasPrefix(query, "#") {
			// Tag search — use textContains to find by tag name
			searchQuery = map[string]any{
				"textContains": query,
			}
		} else {
			searchQuery = map[string]any{
				"textContains": query,
			}
		}

		var results []tana.SearchResult
		err := s.client.CallToolJSON("search_nodes", map[string]any{
			"query": searchQuery,
			"limit": 50,
		}, &results)
		if err != nil {
			return SearchErrMsg{Err: fmt.Errorf("search: %w", err)}
		}
		return SearchResultsMsg{Results: results}
	}
}
