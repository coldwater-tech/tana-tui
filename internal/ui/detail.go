package ui

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/coldwater-tech/tana-tui/internal/mcp"
	"github.com/coldwater-tech/tana-tui/internal/tana"
	"github.com/coldwater-tech/tana-tui/internal/theme"
)

// NodeLoadedMsg carries the content of a read_node call
type NodeLoadedMsg struct {
	NodeID  string
	Content string
}

type DetailLoadErrMsg struct {
	Err error
}

// OpenLinkMsg is emitted when the user presses Enter on a link in the detail view
type OpenLinkMsg struct {
	Link tana.ContentLink
}

// Detail is the main panel showing node content
type Detail struct {
	nodeID    string
	content   string
	parsed    tana.ParsedContent
	scroll    int
	linkIdx   int // currently selected link (-1 = none)
	width     int
	height    int
	client    *mcp.Client
	loading   bool
	err       string
	tagColors map[string]string // tagName → hex color
}

func NewDetail(client *mcp.Client) Detail {
	return Detail{
		client:    client,
		linkIdx:   -1,
		tagColors: make(map[string]string),
	}
}

func (d Detail) Update(msg tea.Msg) (Detail, tea.Cmd) {
	switch msg := msg.(type) {
	case NodeLoadedMsg:
		d.nodeID = msg.NodeID
		d.content = msg.Content
		d.parsed = tana.ParseNodeContent(msg.Content)
		d.scroll = 0
		d.linkIdx = -1
		d.loading = false
		d.err = ""
		return d, nil

	case DetailLoadErrMsg:
		d.err = msg.Err.Error()
		d.loading = false
		return d, nil

	case TagColorsMsg:
		d.tagColors = msg.Colors
		return d, nil

	case tea.KeyPressMsg:
		return d.handleKey(msg)

	case tea.MouseWheelMsg:
		if msg.Button == tea.MouseWheelUp {
			d.scrollUp(3)
		} else if msg.Button == tea.MouseWheelDown {
			d.scrollDown(3)
		}
	}

	return d, nil
}

func (d *Detail) handleKey(msg tea.KeyPressMsg) (Detail, tea.Cmd) {
	switch msg.String() {
	case "j", "down":
		d.scrollDown(1)
	case "k", "up":
		d.scrollUp(1)
	case "g":
		d.scroll = 0
	case "G":
		if max := d.maxScroll(); max > 0 {
			d.scroll = max
		}
	case "tab":
		// Move to next link
		if len(d.parsed.Links) > 0 {
			d.linkIdx++
			if d.linkIdx >= len(d.parsed.Links) {
				d.linkIdx = 0
			}
			d.scrollToLink()
		}
	case "shift+tab":
		// Move to previous link
		if len(d.parsed.Links) > 0 {
			d.linkIdx--
			if d.linkIdx < 0 {
				d.linkIdx = len(d.parsed.Links) - 1
			}
			d.scrollToLink()
		}
	case "enter":
		if d.linkIdx >= 0 && d.linkIdx < len(d.parsed.Links) {
			link := d.parsed.Links[d.linkIdx]
			return *d, func() tea.Msg { return OpenLinkMsg{Link: link} }
		}
	case "esc":
		d.linkIdx = -1
	}

	return *d, nil
}

func (d *Detail) scrollUp(n int) {
	d.scroll -= n
	if d.scroll < 0 {
		d.scroll = 0
	}
}

func (d *Detail) scrollDown(n int) {
	if max := d.maxScroll(); d.scroll+n <= max {
		d.scroll += n
	} else if max > 0 {
		d.scroll = max
	}
}

func (d *Detail) maxScroll() int {
	max := len(d.parsed.Lines) - d.height
	if max < 0 {
		return 0
	}
	return max
}

func (d *Detail) scrollToLink() {
	if d.linkIdx < 0 || d.linkIdx >= len(d.parsed.Links) {
		return
	}
	linkLine := d.parsed.Links[d.linkIdx].Line
	if linkLine < d.scroll {
		d.scroll = linkLine
	} else if linkLine >= d.scroll+d.height {
		d.scroll = linkLine - d.height + 1
	}
}

func (d Detail) View() string {
	if d.err != "" {
		return theme.ErrorStyle.Render(d.err)
	}
	if d.loading {
		return theme.Subtle.Render("Loading...")
	}
	if d.content == "" {
		return theme.Subtle.Render("Select a node to view")
	}

	end := d.scroll + d.height
	if end > len(d.parsed.Lines) {
		end = len(d.parsed.Lines)
	}
	start := d.scroll
	if start > len(d.parsed.Lines) {
		start = len(d.parsed.Lines)
	}

	// Build a set of links on visible lines for fast lookup
	type linkOnLine struct {
		link    tana.ContentLink
		idx     int
	}
	linksPerLine := make(map[int][]linkOnLine)
	for i, link := range d.parsed.Links {
		if link.Line >= start && link.Line < end {
			linksPerLine[link.Line] = append(linksPerLine[link.Line], linkOnLine{link, i})
		}
	}
	// Sort links on each line by column position (descending for safe replacement)
	for line := range linksPerLine {
		sort.Slice(linksPerLine[line], func(i, j int) bool {
			return linksPerLine[line][i].link.Col > linksPerLine[line][j].link.Col
		})
	}

	var rendered []string
	for lineNum := start; lineNum < end; lineNum++ {
		line := d.parsed.Lines[lineNum]
		links := linksPerLine[lineNum]

		if len(links) == 0 {
			rendered = append(rendered, line)
			continue
		}

		// Apply styling to links (process right-to-left to preserve column positions)
		result := []byte(line)
		for _, ll := range links {
			col := ll.link.Col
			endCol := col + ll.link.Len
			if col < 0 || endCol > len(result) {
				continue
			}

			segment := string(result[col:endCol])
			var styled string

			if ll.link.TagName != "" {
				// Tag — use tag color if available
				styled = d.styleTag(segment, ll.link.TagName)
			} else {
				// Node reference
				styled = theme.NodeRef.Render(segment)
			}

			// Highlight if this is the selected link
			if ll.idx == d.linkIdx {
				styled = theme.SelectedLink.Render(segment)
			}

			result = append(result[:col], append([]byte(styled), result[endCol:]...)...)
		}

		rendered = append(rendered, string(result))
	}

	return strings.Join(rendered, "\n")
}

func (d *Detail) styleTag(text, tagName string) string {
	if color, ok := d.tagColors[tagName]; ok {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color(color)).
			Bold(true).
			Render(text)
	}
	return theme.TagBadge.Render(text)
}

func (d Detail) SetSize(w, h int) Detail {
	d.width = w
	d.height = h
	return d
}

func (d *Detail) SetTagColors(colors map[string]string) {
	d.tagColors = colors
}

func (d *Detail) LoadNode(nodeID string) tea.Cmd {
	d.loading = true
	return func() tea.Msg {
		text, err := d.client.CallTool("read_node", map[string]any{
			"nodeId": nodeID,
		})
		if err != nil {
			return DetailLoadErrMsg{Err: fmt.Errorf("read node: %w", err)}
		}
		return NodeLoadedMsg{NodeID: nodeID, Content: text}
	}
}

// TagColorsMsg delivers tag color data to the detail view
type TagColorsMsg struct {
	Colors map[string]string
}
