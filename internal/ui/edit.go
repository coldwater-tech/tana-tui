package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/textinput"
	"github.com/coldwater-tech/tana-tui/internal/mcp"
	"github.com/coldwater-tech/tana-tui/internal/theme"
)

type NodeEditedMsg struct {
	NodeID  string
	NewName string
}

type EditErrMsg struct {
	Err error
}

type Edit struct {
	input   textinput.Model
	nodeID  string
	oldName string
	active  bool
	client  *mcp.Client
	err     string
}

func NewEdit(client *mcp.Client) Edit {
	ti := textinput.New()
	ti.CharLimit = 500
	return Edit{
		input:  ti,
		client: client,
	}
}

func (e Edit) Update(msg tea.Msg) (Edit, tea.Cmd) {
	if !e.active {
		return e, nil
	}

	switch msg := msg.(type) {
	case NodeEditedMsg:
		e.active = false
		e.err = ""
		return e, nil

	case EditErrMsg:
		e.err = msg.Err.Error()
		return e, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			e.active = false
			return e, nil
		case "enter":
			newName := e.input.Value()
			if newName != "" && newName != e.oldName {
				return e, e.submit(newName)
			}
			e.active = false
			return e, nil
		}

		var cmd tea.Cmd
		e.input, cmd = e.input.Update(msg)
		return e, cmd
	}

	return e, nil
}

func (e Edit) View() string {
	if !e.active {
		return ""
	}

	out := theme.FieldName.Render("Edit: ") + e.input.View()
	if e.err != "" {
		out += "\n" + theme.ErrorStyle.Render(e.err)
	}
	return out
}

func (e *Edit) Activate(nodeID, currentName string) tea.Cmd {
	e.active = true
	e.nodeID = nodeID
	e.oldName = currentName
	e.input.SetValue(currentName)
	e.err = ""
	return e.input.Focus()
}

func (e *Edit) submit(newName string) tea.Cmd {
	nodeID := e.nodeID
	oldName := e.oldName
	return func() tea.Msg {
		_, err := e.client.CallTool("edit_node", map[string]any{
			"nodeId":  nodeID,
			"search":  oldName,
			"replace": newName,
		})
		if err != nil {
			return EditErrMsg{Err: err}
		}
		return NodeEditedMsg{NodeID: nodeID, NewName: newName}
	}
}
