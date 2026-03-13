package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/coldwater-tech/tana-tui/internal/mcp"
	"github.com/coldwater-tech/tana-tui/internal/theme"
)

type Focus int

const (
	FocusSidebar Focus = iota
	FocusDetail
)

type CalendarNodeMsg struct {
	NodeID string
}

type TagAppliedMsg struct {
	NodeID string
}

type NodeMovedMsg struct{}

type NodeTrashedMsg struct {
	NodeID string
}

type App struct {
	sidebar Sidebar
	detail  Detail
	search  Search
	create  Create
	edit    Edit
	tags    Tags
	help    HelpOverlay
	focus   Focus
	width   int
	height  int
	client  *mcp.Client
	status  string

	// Mode flags (only one overlay active at a time)
	searching bool
	creating  bool
	editing   bool
	tagging   bool // tag management (T)

	// Trash confirmation
	confirmTrash bool
	trashNodeID  string

	// Move mode
	moving     bool
	moveNodeID string

	// Tag picker for individual nodes (t)
	tagPicking    bool
	tagPickNode   string
	tagPickTags   []tagPickEntry
	tagPickCursor int

	// g prefix for gt (go to today)
	pendingG bool
}

func NewApp(client *mcp.Client) App {
	return App{
		sidebar: NewSidebar(client),
		detail:  NewDetail(client),
		search:  NewSearch(client),
		create:  NewCreate(client),
		edit:    NewEdit(client),
		tags:    NewTags(client),
		client:  client,
		focus:   FocusSidebar,
	}
}

func (a App) Init() tea.Cmd {
	return tea.Batch(a.sidebar.Init(), a.loadTagColors())
}

func (a *App) loadTagColors() tea.Cmd {
	return func() tea.Msg {
		// We need the workspace ID first, but sidebar loads it.
		// Use a simple approach: try to list tags from first workspace.
		var workspaces []struct {
			ID string `json:"id"`
		}
		err := a.client.CallToolJSON("list_workspaces", nil, &workspaces)
		if err != nil || len(workspaces) == 0 {
			return nil
		}

		var tags []struct {
			Name  string `json:"name"`
			Color string `json:"color"`
		}
		err = a.client.CallToolJSON("list_tags", map[string]any{
			"workspaceId": workspaces[0].ID,
			"limit":       200,
		}, &tags)
		if err != nil {
			return nil
		}

		colors := make(map[string]string)
		for _, t := range tags {
			if t.Color != "" {
				colors[t.Name] = t.Color
			}
		}
		return TagColorsMsg{Colors: colors}
	}
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.layout()
		return a, nil

	// Handle result messages from all sub-models
	case NodeCheckedMsg:
		// Update the node in the sidebar tree
		a.updateNodeDone(msg.NodeID, msg.Done)
		a.status = "Node updated"
		return a, nil

	case NodeEditedMsg:
		a.editing = false
		a.updateNodeName(msg.NodeID, msg.NewName)
		a.status = "Node renamed"
		return a, a.detail.LoadNode(msg.NodeID)

	case NodeCreatedMsg:
		a.creating = false
		a.status = "Node created"
		return a, a.sidebar.loadRootChildren()

	case NodeTrashedMsg:
		a.status = "Node trashed"
		return a, a.sidebar.loadRootChildren()

	case NodeMovedMsg:
		a.moving = false
		a.moveNodeID = ""
		a.status = "Node moved"
		return a, a.sidebar.loadRootChildren()

	case TagAppliedMsg:
		a.tagPicking = false
		a.status = "Tag applied"
		return a, a.detail.LoadNode(msg.NodeID)

	case CalendarNodeMsg:
		a.status = "Today's node"
		return a, a.detail.LoadNode(msg.NodeID)

	case tagPickerTagsMsg:
		a.tagPickTags = msg.Tags
		return a, nil

	case OpenLinkMsg:
		if msg.Link.TanaID != "" {
			// Node reference — load it in detail
			a.status = "Opening " + msg.Link.Text
			return a, a.detail.LoadNode(msg.Link.TanaID)
		}
		if msg.Link.TagName != "" {
			// Tag — search for nodes with this tag
			a.searching = true
			a.search = a.search.SetSize(a.width-4, a.height-4)
			cmd := a.search.ActivateWithQuery("#" + msg.Link.TagName)
			a.status = "Searching #" + msg.Link.TagName
			return a, cmd
		}
		return a, nil

	case tea.MouseClickMsg:
		sidebarWidth := a.width * 30 / 100
		if msg.X < sidebarWidth {
			a.focus = FocusSidebar
		} else {
			a.focus = FocusDetail
		}
		return a, nil

	case tea.MouseWheelMsg:
		sidebarWidth := a.width * 30 / 100
		if msg.X >= sidebarWidth {
			// Route wheel to detail
			var cmd tea.Cmd
			a.detail, cmd = a.detail.Update(msg)
			return a, cmd
		}
		// Route wheel to sidebar
		var cmd tea.Cmd
		a.sidebar, cmd = a.sidebar.Update(msg)
		return a, cmd

	case tea.KeyPressMsg:
		return a.handleKey(msg)
	}

	// Route non-key messages to all sub-models
	var cmd tea.Cmd
	a.sidebar, cmd = a.sidebar.Update(msg)
	cmds = append(cmds, cmd)
	a.detail, cmd = a.detail.Update(msg)
	cmds = append(cmds, cmd)

	if a.searching {
		a.search, cmd = a.search.Update(msg)
		cmds = append(cmds, cmd)
		if !a.search.active {
			a.searching = false
		}
	}
	if a.creating {
		a.create, cmd = a.create.Update(msg)
		cmds = append(cmds, cmd)
		if !a.create.active {
			a.creating = false
		}
	}
	if a.editing {
		a.edit, cmd = a.edit.Update(msg)
		cmds = append(cmds, cmd)
		if !a.edit.active {
			a.editing = false
		}
	}
	if a.tagging {
		a.tags, cmd = a.tags.Update(msg)
		cmds = append(cmds, cmd)
		if !a.tags.active {
			a.tagging = false
		}
	}

	return a, tea.Batch(cmds...)
}

func (a App) handleKey(msg tea.KeyPressMsg) (App, tea.Cmd) {
	key := msg.String()

	// Handle g prefix
	if a.pendingG {
		a.pendingG = false
		if key == "t" {
			return a, a.goToToday()
		}
		// Not a valid combo, fall through
	}

	// Help overlay intercepts all keys when visible
	if a.help.visible {
		if key == "?" || key == "esc" {
			a.help.visible = false
		}
		return a, nil
	}

	// Trash confirmation
	if a.confirmTrash {
		switch key {
		case "y":
			a.confirmTrash = false
			nodeID := a.trashNodeID
			return a, func() tea.Msg {
				_, err := a.client.CallTool("trash_node", map[string]any{"nodeId": nodeID})
				if err != nil {
					return SidebarErrMsg{Err: err}
				}
				return NodeTrashedMsg{NodeID: nodeID}
			}
		default:
			a.confirmTrash = false
			a.status = ""
			return a, nil
		}
	}

	// Tag picker mode
	if a.tagPicking {
		return a.handleTagPicker(msg)
	}

	// Move mode — enter confirms target
	if a.moving {
		if key == "esc" {
			a.moving = false
			a.moveNodeID = ""
			a.status = ""
			return a, nil
		}
		if key == "enter" {
			if target := a.sidebar.SelectedNode(); target != nil {
				srcID := a.moveNodeID
				dstID := target.ID
				return a, func() tea.Msg {
					_, err := a.client.CallTool("move_node", map[string]any{
						"nodeId":   srcID,
						"targetId": dstID,
					})
					if err != nil {
						return SidebarErrMsg{Err: err}
					}
					return NodeMovedMsg{}
				}
			}
		}
		// Allow sidebar navigation in move mode
		var cmd tea.Cmd
		a.sidebar, cmd = a.sidebar.Update(msg)
		return a, cmd
	}

	// Route to active overlay
	if a.searching {
		var cmd tea.Cmd
		a.search, cmd = a.search.Update(msg)
		if !a.search.active {
			a.searching = false
		}
		// If enter on a result, load it in detail
		if key == "enter" && !a.search.input.Focused() {
			if r := a.search.SelectedResult(); r != nil {
				return a, a.detail.LoadNode(r.ID)
			}
		}
		return a, cmd
	}
	if a.creating {
		var cmd tea.Cmd
		a.create, cmd = a.create.Update(msg)
		if !a.create.active {
			a.creating = false
		}
		return a, cmd
	}
	if a.editing {
		var cmd tea.Cmd
		a.edit, cmd = a.edit.Update(msg)
		if !a.edit.active {
			a.editing = false
		}
		return a, cmd
	}
	if a.tagging {
		var cmd tea.Cmd
		a.tags, cmd = a.tags.Update(msg)
		if !a.tags.active {
			a.tagging = false
		}
		return a, cmd
	}

	// Global keys
	switch key {
	case "q", "ctrl+c":
		return a, tea.Quit
	case "tab":
		if a.focus == FocusSidebar {
			a.focus = FocusDetail
			return a, nil
		}
		// In detail view, Tab navigates links — handled by detail.Update
	case "shift+tab":
		if a.focus == FocusDetail {
			// shift+tab in detail either goes to prev link or back to sidebar
			if d := &a.detail; d.linkIdx <= 0 {
				a.focus = FocusSidebar
				d.linkIdx = -1
				return a, nil
			}
			// Otherwise, let detail handle it
		}
	case "?":
		a.help.visible = true
		return a, nil
	case "/":
		a.searching = true
		cmd := a.search.Activate()
		a.search = a.search.SetSize(a.width-4, a.height-4)
		return a, cmd
	case "n":
		a.creating = true
		targetID := ""
		if node := a.sidebar.SelectedNode(); node != nil {
			targetID = node.ID
		}
		cmd := a.create.Activate(targetID)
		return a, cmd
	case "e":
		if node := a.sidebar.SelectedNode(); node != nil {
			a.editing = true
			cmd := a.edit.Activate(node.ID, node.Name)
			return a, cmd
		}
	case "o":
		if node := a.sidebar.SelectedNode(); node != nil {
			return a, a.openInTana(node.ID)
		}
	case "x":
		if node := a.sidebar.SelectedNode(); node != nil {
			return a, a.toggleCheck(node)
		}
	case "d":
		if node := a.sidebar.SelectedNode(); node != nil {
			a.confirmTrash = true
			a.trashNodeID = node.ID
			a.status = "Trash this node? (y/n)"
			return a, nil
		}
	case "m":
		if node := a.sidebar.SelectedNode(); node != nil {
			a.moving = true
			a.moveNodeID = node.ID
			a.status = "Move: select target and press Enter (Esc to cancel)"
			return a, nil
		}
	case "t":
		if node := a.sidebar.SelectedNode(); node != nil {
			a.tagPicking = true
			a.tagPickNode = node.ID
			a.tagPickCursor = 0
			return a, a.loadTagsForPicker()
		}
	case "T":
		a.tagging = true
		cmd := a.tags.Activate()
		a.tags = a.tags.SetSize(a.width-4, a.height-4)
		return a, cmd
	case "g":
		a.pendingG = true
		return a, nil
	}

	// Route to focused panel
	var cmds []tea.Cmd
	if a.focus == FocusSidebar {
		var cmd tea.Cmd
		prevSelected := a.sidebar.SelectedNode()
		a.sidebar, cmd = a.sidebar.Update(msg)
		cmds = append(cmds, cmd)

		// If selection changed, load new node in detail
		if newSelected := a.sidebar.SelectedNode(); newSelected != nil &&
			(prevSelected == nil || prevSelected.ID != newSelected.ID) {
			cmds = append(cmds, a.detail.LoadNode(newSelected.ID))
		}
	} else {
		var cmd tea.Cmd
		a.detail, cmd = a.detail.Update(msg)
		cmds = append(cmds, cmd)
	}
	return a, tea.Batch(cmds...)
}

func (a App) View() tea.View {
	// Help overlay replaces everything
	if a.help.visible {
		a.help.width = a.width
		a.help.height = a.height
		hv := tea.NewView(a.help.View())
		hv.AltScreen = true
		hv.MouseMode = tea.MouseModeAllMotion
		return hv
	}

	sidebarWidth := a.width * 30 / 100
	detailWidth := a.width - sidebarWidth

	// Apply borders based on focus
	var sidebarStyle, detailStyle lipgloss.Style
	if a.focus == FocusSidebar {
		sidebarStyle = theme.FocusedBorder.Width(sidebarWidth - 2).Height(a.height - 3)
		detailStyle = theme.DetailBorder.Width(detailWidth - 2).Height(a.height - 3)
	} else {
		sidebarStyle = theme.SidebarBorder.Width(sidebarWidth - 2).Height(a.height - 3)
		detailStyle = theme.FocusedBorder.Width(detailWidth - 2).Height(a.height - 3)
	}

	// Detail panel content — overlay views replace the right panel
	var detailContent string
	switch {
	case a.searching:
		detailContent = a.search.View()
	case a.creating:
		detailContent = a.create.View()
	case a.editing:
		detailContent = a.edit.View() + "\n\n" + a.detail.View()
	case a.tagging:
		detailContent = a.tags.View()
	case a.tagPicking:
		detailContent = a.tagPickerView()
	default:
		detailContent = a.detail.View()
	}

	sidebar := sidebarStyle.Render(a.sidebar.View())
	detail := detailStyle.Render(detailContent)

	panels := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, detail)

	hints := defaultHints()
	if a.focus == FocusDetail {
		hints = detailHints()
	}
	statusBar := renderStatusBar(a.width, hints, a.status)

	content := lipgloss.JoinVertical(lipgloss.Left, panels, statusBar)

	v := tea.NewView(content)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeAllMotion
	return v
}

func (a *App) layout() {
	sidebarWidth := a.width * 30 / 100
	detailWidth := a.width - sidebarWidth
	contentHeight := a.height - 3 // status bar + borders

	a.sidebar = a.sidebar.SetSize(sidebarWidth-2, contentHeight-2)
	a.detail = a.detail.SetSize(detailWidth-2, contentHeight-2)
	a.search = a.search.SetSize(detailWidth-2, contentHeight-2)
	a.create = a.create.SetSize(detailWidth-2, contentHeight-2)
	a.tags = a.tags.SetSize(detailWidth-2, contentHeight-2)
}

// MCP action commands

func (a *App) openInTana(nodeID string) tea.Cmd {
	return func() tea.Msg {
		_, err := a.client.CallTool("open_node", map[string]any{"nodeId": nodeID})
		if err != nil {
			return SidebarErrMsg{Err: fmt.Errorf("open in tana: %w", err)}
		}
		return nil
	}
}

type NodeCheckedMsg struct {
	NodeID string
	Done   bool
}

func (a *App) toggleCheck(node *TreeNode) tea.Cmd {
	toolName := "check_node"
	if node.IsDone {
		toolName = "uncheck_node"
	}
	newState := !node.IsDone
	nodeID := node.ID
	return func() tea.Msg {
		_, err := a.client.CallTool(toolName, map[string]any{"nodeId": nodeID})
		if err != nil {
			return SidebarErrMsg{Err: err}
		}
		return NodeCheckedMsg{NodeID: nodeID, Done: newState}
	}
}

func (a *App) goToToday() tea.Cmd {
	return func() tea.Msg {
		text, err := a.client.CallTool("get_or_create_calendar_node", nil)
		if err != nil {
			return SidebarErrMsg{Err: fmt.Errorf("go to today: %w", err)}
		}
		// The tool returns the node ID or content — try to extract ID
		return CalendarNodeMsg{NodeID: text}
	}
}

// Tag picker for individual nodes

func (a *App) loadTagsForPicker() tea.Cmd {
	return func() tea.Msg {
		var tags []tagPickEntry
		err := a.client.CallToolJSON("list_tags", nil, &tags)
		if err != nil {
			return SidebarErrMsg{Err: err}
		}
		return tagPickerTagsMsg{Tags: tags}
	}
}

type tagPickEntry struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type tagPickerTagsMsg struct {
	Tags []tagPickEntry
}

func (a App) handleTagPicker(msg tea.KeyPressMsg) (App, tea.Cmd) {
	key := msg.String()
	switch key {
	case "esc":
		a.tagPicking = false
		return a, nil
	case "j", "down":
		if a.tagPickCursor < len(a.tagPickTags)-1 {
			a.tagPickCursor++
		}
	case "k", "up":
		if a.tagPickCursor > 0 {
			a.tagPickCursor--
		}
	case "enter":
		if a.tagPickCursor < len(a.tagPickTags) {
			tag := a.tagPickTags[a.tagPickCursor]
			nodeID := a.tagPickNode
			return a, func() tea.Msg {
				_, err := a.client.CallTool("tag", map[string]any{
					"nodeId": nodeID,
					"tagId":  tag.ID,
				})
				if err != nil {
					return SidebarErrMsg{Err: err}
				}
				return TagAppliedMsg{NodeID: nodeID}
			}
		}
	case "u":
		if a.tagPickCursor < len(a.tagPickTags) {
			tag := a.tagPickTags[a.tagPickCursor]
			nodeID := a.tagPickNode
			return a, func() tea.Msg {
				_, err := a.client.CallTool("untag", map[string]any{
					"nodeId": nodeID,
					"tagId":  tag.ID,
				})
				if err != nil {
					return SidebarErrMsg{Err: err}
				}
				return TagAppliedMsg{NodeID: nodeID}
			}
		}
	}
	return a, nil
}

func (a *App) tagPickerView() string {
	var b []byte
	b = append(b, []byte(theme.Title.Render("Tag Picker")+"\n\n")...)
	for i, tag := range a.tagPickTags {
		prefix := "  "
		if i == a.tagPickCursor {
			prefix = "> "
		}
		b = append(b, []byte(prefix+"#"+tag.Name+"\n")...)
	}
	b = append(b, []byte("\n"+theme.Subtle.Render("Enter to apply, u to remove, Esc to cancel"))...)
	return string(b)
}

// Node state helpers

func (a *App) updateNodeDone(nodeID string, done bool) {
	for i := range a.sidebar.nodes {
		if updateNodeDoneRecursive(&a.sidebar.nodes[i], nodeID, done) {
			return
		}
	}
}

func updateNodeDoneRecursive(n *TreeNode, nodeID string, done bool) bool {
	if n.ID == nodeID {
		n.IsDone = done
		return true
	}
	for i := range n.Children {
		if updateNodeDoneRecursive(&n.Children[i], nodeID, done) {
			return true
		}
	}
	return false
}

func (a *App) updateNodeName(nodeID, newName string) {
	for i := range a.sidebar.nodes {
		if updateNodeNameRecursive(&a.sidebar.nodes[i], nodeID, newName) {
			return
		}
	}
}

func updateNodeNameRecursive(n *TreeNode, nodeID, newName string) bool {
	if n.ID == nodeID {
		n.Name = newName
		return true
	}
	for i := range n.Children {
		if updateNodeNameRecursive(&n.Children[i], nodeID, newName) {
			return true
		}
	}
	return false
}
