package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/textinput"
	"github.com/coldwater-tech/tana-tui/internal/mcp"
	"github.com/coldwater-tech/tana-tui/internal/tana"
	"github.com/coldwater-tech/tana-tui/internal/theme"
)

type CreateStep int

const (
	StepName CreateStep = iota
	StepTag
	StepFields
)

type TagsListMsg struct {
	Tags []tana.Tag
}

type TagSchemaMsg struct {
	Schema tana.TagSchema
}

type NodeCreatedMsg struct{}

type CreateErrMsg struct {
	Err error
}

type Create struct {
	step         CreateStep
	nameInput    textinput.Model
	fieldInputs  []textinput.Model
	fieldNames   []string
	tags         []tana.Tag
	tagCursor    int
	selectedTag  *tana.Tag
	targetNodeID string
	active       bool
	width        int
	height       int
	client       *mcp.Client
	err          string
}

func NewCreate(client *mcp.Client) Create {
	ni := textinput.New()
	ni.Placeholder = "Node name..."
	ni.CharLimit = 500
	return Create{
		nameInput: ni,
		client:    client,
	}
}

func (c Create) Update(msg tea.Msg) (Create, tea.Cmd) {
	if !c.active {
		return c, nil
	}

	switch msg := msg.(type) {
	case TagsListMsg:
		c.tags = msg.Tags
		return c, nil

	case TagSchemaMsg:
		c.fieldInputs = make([]textinput.Model, len(msg.Schema.Fields))
		c.fieldNames = make([]string, len(msg.Schema.Fields))
		for i, f := range msg.Schema.Fields {
			ti := textinput.New()
			ti.Placeholder = f.Name + "..."
			ti.CharLimit = 500
			c.fieldInputs[i] = ti
			c.fieldNames[i] = f.Name
		}
		c.step = StepFields
		if len(c.fieldInputs) > 0 {
			c.fieldInputs[0].Focus()
		}
		return c, nil

	case NodeCreatedMsg:
		c.active = false
		c.err = ""
		return c, nil

	case CreateErrMsg:
		c.err = msg.Err.Error()
		return c, nil

	case tea.KeyPressMsg:
		return c.handleKey(msg)
	}

	return c, nil
}

func (c Create) handleKey(msg tea.KeyPressMsg) (Create, tea.Cmd) {
	key := msg.String()

	switch key {
	case "esc":
		c.active = false
		return c, nil
	}

	switch c.step {
	case StepName:
		if key == "enter" {
			if c.nameInput.Value() != "" {
				c.step = StepTag
				c.nameInput.Blur()
				return c, c.loadTags()
			}
		}
		var cmd tea.Cmd
		c.nameInput, cmd = c.nameInput.Update(msg)
		return c, cmd

	case StepTag:
		switch key {
		case "j", "down":
			if c.tagCursor < len(c.tags)-1 {
				c.tagCursor++
			}
		case "k", "up":
			if c.tagCursor > 0 {
				c.tagCursor--
			}
		case "enter":
			if c.tagCursor < len(c.tags) {
				c.selectedTag = &c.tags[c.tagCursor]
				return c, c.loadTagSchema(c.selectedTag.ID)
			}
		case "s":
			// Skip tag selection
			c.step = StepFields
			return c, nil
		}

	case StepFields:
		switch key {
		case "tab":
			// Move to next field
			for i, fi := range c.fieldInputs {
				if fi.Focused() {
					c.fieldInputs[i].Blur()
					if i+1 < len(c.fieldInputs) {
						c.fieldInputs[i+1].Focus()
					}
					break
				}
			}
		case "enter":
			// Submit if no field focused
			allBlurred := true
			for _, fi := range c.fieldInputs {
				if fi.Focused() {
					allBlurred = false
					break
				}
			}
			if allBlurred || len(c.fieldInputs) == 0 {
				return c, c.submit()
			}
			// Blur current and move on
			for i, fi := range c.fieldInputs {
				if fi.Focused() {
					c.fieldInputs[i].Blur()
					break
				}
			}
		default:
			for i, fi := range c.fieldInputs {
				if fi.Focused() {
					var cmd tea.Cmd
					c.fieldInputs[i], cmd = fi.Update(msg)
					return c, cmd
				}
			}
		}
	}

	return c, nil
}

func (c Create) View() string {
	if !c.active {
		return ""
	}

	var b strings.Builder
	b.WriteString(theme.Title.Render("Create Node"))
	b.WriteString("\n\n")

	// Step 1: Name
	b.WriteString(theme.FieldName.Render("Name: "))
	if c.step == StepName {
		b.WriteString(c.nameInput.View())
	} else {
		b.WriteString(c.nameInput.Value())
	}
	b.WriteString("\n\n")

	// Step 2: Tag
	if c.step >= StepTag {
		b.WriteString(theme.FieldName.Render("Tag: "))
		if c.selectedTag != nil {
			b.WriteString(theme.TagBadge.Render("#" + c.selectedTag.Name))
		} else if c.step == StepTag {
			b.WriteString(theme.Subtle.Render("(select tag or 's' to skip)"))
			b.WriteString("\n")
			for i, t := range c.tags {
				prefix := "  "
				if i == c.tagCursor {
					prefix = "> "
				}
				b.WriteString(prefix + t.Name + "\n")
			}
		}
		b.WriteString("\n")
	}

	// Step 3: Fields
	if c.step == StepFields && len(c.fieldInputs) > 0 {
		b.WriteString(theme.FieldName.Render("Fields:"))
		b.WriteString("\n")
		for i, fi := range c.fieldInputs {
			b.WriteString(fmt.Sprintf("  %s: %s\n", c.fieldNames[i], fi.View()))
		}
		b.WriteString("\n")
		b.WriteString(theme.Subtle.Render("Tab to next field, Enter to submit, Esc to cancel"))
	}

	if c.err != "" {
		b.WriteString("\n" + theme.ErrorStyle.Render(c.err))
	}

	return b.String()
}

func (c *Create) Activate(targetNodeID string) tea.Cmd {
	c.active = true
	c.step = StepName
	c.nameInput.SetValue("")
	c.selectedTag = nil
	c.fieldInputs = nil
	c.fieldNames = nil
	c.tagCursor = 0
	c.targetNodeID = targetNodeID
	c.err = ""
	return c.nameInput.Focus()
}

func (c Create) SetSize(w, h int) Create {
	c.width = w
	c.height = h
	c.nameInput.SetWidth(w - 10)
	return c
}

func (c *Create) loadTags() tea.Cmd {
	return func() tea.Msg {
		var tags []tana.Tag
		err := c.client.CallToolJSON("list_tags", nil, &tags)
		if err != nil {
			return CreateErrMsg{Err: err}
		}
		return TagsListMsg{Tags: tags}
	}
}

func (c *Create) loadTagSchema(tagID string) tea.Cmd {
	return func() tea.Msg {
		var schema tana.TagSchema
		err := c.client.CallToolJSON("get_tag_schema", map[string]any{"tagId": tagID}, &schema)
		if err != nil {
			return CreateErrMsg{Err: err}
		}
		return TagSchemaMsg{Schema: schema}
	}
}

func (c *Create) submit() tea.Cmd {
	name := c.nameInput.Value()
	targetID := c.targetNodeID
	if targetID == "" {
		targetID = "INBOX"
	}

	// Build tana paste format
	var lines []string
	lines = append(lines, "- "+name)

	if c.selectedTag != nil {
		lines = append(lines, "  - #"+c.selectedTag.Name)
	}

	for i, fi := range c.fieldInputs {
		val := fi.Value()
		if val != "" {
			lines = append(lines, fmt.Sprintf("  - %s:: %s", c.fieldNames[i], val))
		}
	}

	content := strings.Join(lines, "\n")

	return func() tea.Msg {
		_, err := c.client.CallTool("import_tana_paste", map[string]any{
			"content":  content,
			"targetId": targetID,
		})
		if err != nil {
			return CreateErrMsg{Err: err}
		}
		return NodeCreatedMsg{}
	}
}
