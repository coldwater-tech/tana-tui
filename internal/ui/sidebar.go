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

// TreeNode is a node in the sidebar tree
type TreeNode struct {
	ID          string
	Name        string
	HasChildren bool
	IsDone      bool
	Tags        []tana.TagRef
	Depth       int
	Expanded    bool
	Children    []TreeNode
	Loaded      bool // whether children have been fetched
}

// SidebarMode determines the root entry point
type SidebarMode int

const (
	ModeHome SidebarMode = iota
	ModeInbox
	ModeLibrary
)

// Sidebar is the left panel tree navigation model
type Sidebar struct {
	nodes       []TreeNode
	flat        []flatEntry // flattened visible nodes for rendering
	cursor      int
	width       int
	height      int
	mode        SidebarMode
	workspaceID string
	homeNodeID  string
	client      *mcp.Client
	loading     bool
	err         string
}

type flatEntry struct {
	node  *TreeNode
	depth int
	index []int // path in the tree for locating the node
}

// Messages
type WorkspacesLoadedMsg struct {
	Workspace tana.Workspace
}

type ChildrenLoadedMsg struct {
	ParentPath []int
	Children   []tana.ChildNode
}

type SidebarErrMsg struct {
	Err error
}

func NewSidebar(client *mcp.Client) Sidebar {
	return Sidebar{
		client: client,
	}
}

func (s Sidebar) Init() tea.Cmd {
	return s.loadWorkspaces()
}

func (s Sidebar) Update(msg tea.Msg) (Sidebar, tea.Cmd) {
	switch msg := msg.(type) {
	case WorkspacesLoadedMsg:
		s.workspaceID = msg.Workspace.ID
		s.homeNodeID = msg.Workspace.HomeNodeID
		s.loading = false
		return s, s.loadRootChildren()

	case ChildrenLoadedMsg:
		s.applyChildren(msg.ParentPath, msg.Children)
		s.flatten()
		s.loading = false
		return s, nil

	case SidebarErrMsg:
		s.err = msg.Err.Error()
		s.loading = false
		return s, nil

	case tea.MouseWheelMsg:
		if msg.Button == tea.MouseWheelUp {
			for i := 0; i < 3 && s.cursor > 0; i++ {
				s.cursor--
			}
		} else if msg.Button == tea.MouseWheelDown {
			for i := 0; i < 3 && s.cursor < len(s.flat)-1; i++ {
				s.cursor++
			}
		}
		return s, nil

	case tea.KeyPressMsg:
		return s.handleKey(msg)
	}

	return s, nil
}

func (s Sidebar) handleKey(msg tea.KeyPressMsg) (Sidebar, tea.Cmd) {
	key := msg.String()
	switch key {
	case "j", "down":
		if s.cursor < len(s.flat)-1 {
			s.cursor++
		}
	case "k", "up":
		if s.cursor > 0 {
			s.cursor--
		}
	case "l", "right", "enter":
		if s.cursor < len(s.flat) {
			entry := s.flat[s.cursor]
			if entry.node.HasChildren {
				if !entry.node.Expanded {
					entry.node.Expanded = true
					if !entry.node.Loaded {
						s.loading = true
						return s, s.loadChildren(entry.node.ID, entry.index)
					}
					s.flatten()
				} else {
					entry.node.Expanded = false
					s.flatten()
				}
			}
		}
	case "h", "left":
		if s.cursor < len(s.flat) {
			entry := s.flat[s.cursor]
			if entry.node.Expanded {
				entry.node.Expanded = false
				s.flatten()
			}
		}
	case "1":
		s.mode = ModeHome
		return s, s.loadRootChildren()
	case "2":
		s.mode = ModeInbox
		return s, s.loadRootChildren()
	case "3":
		s.mode = ModeLibrary
		return s, s.loadRootChildren()
	}
	return s, nil
}

func (s *Sidebar) SelectedNode() *TreeNode {
	if s.cursor < len(s.flat) {
		return s.flat[s.cursor].node
	}
	return nil
}

func (s Sidebar) View() string {
	var b strings.Builder

	// Mode header
	modes := []string{"Home", "Inbox", "Library"}
	for i, m := range modes {
		if SidebarMode(i) == s.mode {
			b.WriteString(theme.Title.Render(m))
		} else {
			b.WriteString(theme.Subtle.Render(" " + m + " "))
		}
	}
	b.WriteString("\n")
	if s.width > 2 {
		b.WriteString(strings.Repeat("─", s.width-2))
	}
	b.WriteString("\n")

	if s.err != "" {
		b.WriteString(theme.ErrorStyle.Render(s.err))
		return b.String()
	}

	if s.loading && len(s.flat) == 0 {
		b.WriteString(theme.Subtle.Render("Loading..."))
		return b.String()
	}

	// Render visible tree entries
	visibleHeight := s.height - 3 // header + separator + padding
	start := 0
	if s.cursor >= visibleHeight {
		start = s.cursor - visibleHeight + 1
	}

	for i := start; i < len(s.flat) && i < start+visibleHeight; i++ {
		entry := s.flat[i]
		indent := strings.Repeat("  ", entry.depth)

		prefix := "  "
		if entry.node.HasChildren {
			if entry.node.Expanded {
				prefix = "▾ "
			} else {
				prefix = "▸ "
			}
		}

		name := entry.node.Name
		if entry.node.IsDone {
			name = theme.NodeDone.Render(name)
		}

		line := indent + prefix + name

		// Truncate to display width (rune-aware for emojis)
		maxW := s.width - 2
		if lipgloss.Width(line) > maxW {
			line = truncateToWidth(line, maxW-1) + "…"
		}

		if i == s.cursor {
			line = lipgloss.NewStyle().
				Background(lipgloss.Color("62")).
				Foreground(lipgloss.Color("230")).
				Width(s.width - 2).
				Render(line)
		}

		b.WriteString(line)
		b.WriteString("\n")
	}

	return b.String()
}

func (s Sidebar) SetSize(w, h int) Sidebar {
	s.width = w
	s.height = h
	return s
}

// flatten rebuilds the flat list from the tree
func (s *Sidebar) flatten() {
	s.flat = nil
	for i := range s.nodes {
		s.flattenNode(&s.nodes[i], 0, []int{i})
	}
}

func (s *Sidebar) flattenNode(n *TreeNode, depth int, path []int) {
	s.flat = append(s.flat, flatEntry{node: n, depth: depth, index: append([]int{}, path...)})
	if n.Expanded {
		for i := range n.Children {
			s.flattenNode(&n.Children[i], depth+1, append(path, i))
		}
	}
}

func (s *Sidebar) applyChildren(path []int, children []tana.ChildNode) {
	// Sort by created descending (newest first)
	sort.Slice(children, func(i, j int) bool {
		return children[i].Created > children[j].Created
	})

	// Filter out system/internal nodes
	filtered := filterVisibleChildren(children)

	if len(path) == 0 {
		// Root level
		s.nodes = make([]TreeNode, len(filtered))
		for i, c := range filtered {
			s.nodes[i] = TreeNode{
				ID: c.ID, Name: c.Name, HasChildren: c.ChildCount > 0,
				Tags: c.Tags,
			}
		}
		return
	}

	// Navigate to parent node
	node := &s.nodes[path[0]]
	for _, idx := range path[1:] {
		node = &node.Children[idx]
	}

	node.Children = make([]TreeNode, len(filtered))
	for i, c := range filtered {
		node.Children[i] = TreeNode{
			ID: c.ID, Name: c.Name, HasChildren: c.ChildCount > 0,
			Tags: c.Tags, Depth: node.Depth + 1,
		}
	}
	node.Loaded = true
}

// filterVisibleChildren removes internal Tana nodes that aren't useful to display
func filterVisibleChildren(children []tana.ChildNode) []tana.ChildNode {
	var out []tana.ChildNode
	for _, c := range children {
		// Skip tuple nodes (field values), trashed nodes, and empty unnamed nodes
		if c.DocType == "tuple" {
			continue
		}
		if c.InTrash {
			continue
		}
		if c.Name == "" && c.ChildCount == 0 {
			continue
		}
		// Skip system nodes (SYS_ prefix IDs without meaningful content)
		if strings.HasPrefix(c.ID, "SYS_") {
			continue
		}
		out = append(out, c)
	}
	return out
}

func (s *Sidebar) rootNodeID() string {
	switch s.mode {
	case ModeInbox:
		return s.workspaceID + "_CAPTURE_INBOX"
	case ModeLibrary:
		return s.workspaceID + "_STASH"
	default:
		return s.homeNodeID
	}
}

// MCP commands
func (s *Sidebar) loadWorkspaces() tea.Cmd {
	return func() tea.Msg {
		var workspaces []tana.Workspace
		err := s.client.CallToolJSON("list_workspaces", nil, &workspaces)
		if err != nil {
			return SidebarErrMsg{Err: err}
		}
		if len(workspaces) == 0 {
			return SidebarErrMsg{Err: fmt.Errorf("no workspaces found")}
		}
		return WorkspacesLoadedMsg{Workspace: workspaces[0]}
	}
}

func (s *Sidebar) loadRootChildren() tea.Cmd {
	rootID := s.rootNodeID()
	return func() tea.Msg {
		var resp tana.ChildrenResponse
		err := s.client.CallToolJSON("get_children", map[string]any{
			"nodeId": rootID,
			"limit":  50,
		}, &resp)
		if err != nil {
			return SidebarErrMsg{Err: err}
		}
		return ChildrenLoadedMsg{ParentPath: nil, Children: resp.Children}
	}
}

func (s *Sidebar) loadChildren(nodeID string, path []int) tea.Cmd {
	return func() tea.Msg {
		var resp tana.ChildrenResponse
		err := s.client.CallToolJSON("get_children", map[string]any{
			"nodeId": nodeID,
			"limit":  50,
		}, &resp)
		if err != nil {
			return SidebarErrMsg{Err: err}
		}
		return ChildrenLoadedMsg{ParentPath: path, Children: resp.Children}
	}
}

// truncateToWidth truncates a string to fit within maxWidth display columns.
func truncateToWidth(s string, maxWidth int) string {
	w := 0
	for i, r := range s {
		rw := lipgloss.Width(string(r))
		if w+rw > maxWidth {
			return s[:i]
		}
		w += rw
	}
	return s
}
