package tana

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	// Matches: <!-- node-id: xxx --> HTML comment markers
	nodeIDMarkerRe = regexp.MustCompile(`\s*<!--\s*node-id:\s*[^>]*-->`)
	// Matches: [text](tana:id) → extracts text and id
	tanaLinkRe = regexp.MustCompile(`\[([^\]]*)\]\(tana:([^)]+)\)`)
	// Matches: standalone (tana:id) references
	tanaRefRe = regexp.MustCompile(`\(tana:[^)]+\)`)
	// Matches: #tagname (word chars, hyphens)
	tagRe = regexp.MustCompile(`#([\w][\w-]*)`)
	// Matches bold markdown **text**
	boldRe = regexp.MustCompile(`\*\*([^*]+)\*\*`)
)

// ContentLink represents a navigable element in the detail view
type ContentLink struct {
	Line    int    // line index in cleaned content
	Col     int    // column in cleaned line
	Len     int    // length of the display text
	Text    string // display text
	TanaID  string // node ID for references (empty for tags)
	TagName string // tag name for tags (empty for references)
}

// ParsedContent holds cleaned content lines and extracted navigable links
type ParsedContent struct {
	Lines []string
	Links []ContentLink
}

// ParseNodeContent extracts structured content from read_node markdown output.
func ParseNodeContent(content string) ParsedContent {
	rawLines := strings.Split(content, "\n")
	var pc ParsedContent

	for lineIdx, line := range rawLines {
		// Extract [text](tana:id) references before cleaning
		var refs []struct {
			fullMatch string
			text      string
			tanaID    string
		}
		for _, m := range tanaLinkRe.FindAllStringSubmatch(line, -1) {
			refs = append(refs, struct {
				fullMatch string
				text      string
				tanaID    string
			}{m[0], m[1], m[2]})
		}

		// Clean the line
		line = nodeIDMarkerRe.ReplaceAllString(line, "")
		// Replace [text](tana:id) with just text
		line = tanaLinkRe.ReplaceAllString(line, "$1")
		line = tanaRefRe.ReplaceAllString(line, "")
		// Clean bold markers
		line = boldRe.ReplaceAllString(line, "$1")
		line = strings.TrimRight(line, " ")

		// Find node references in the cleaned line
		for _, ref := range refs {
			// The display text (without tags) is what we look for in the cleaned line
			displayText := ref.text
			// Remove tags from display text for matching
			cleanDisplay := tagRe.ReplaceAllString(displayText, "")
			cleanDisplay = strings.TrimSpace(cleanDisplay)
			if cleanDisplay == "" {
				continue
			}
			col := strings.Index(line, cleanDisplay)
			if col >= 0 {
				pc.Links = append(pc.Links, ContentLink{
					Line:   lineIdx,
					Col:    col,
					Len:    len(cleanDisplay),
					Text:   cleanDisplay,
					TanaID: ref.tanaID,
				})
			}
		}

		// Find #tags in the cleaned line
		for _, m := range tagRe.FindAllStringSubmatchIndex(line, -1) {
			tagName := line[m[2]:m[3]]
			pc.Links = append(pc.Links, ContentLink{
				Line:    lineIdx,
				Col:     m[0],
				Len:     m[1] - m[0],
				Text:    "#" + tagName,
				TagName: tagName,
			})
		}

		pc.Lines = append(pc.Lines, line)
	}

	return pc
}

// RenderNodeContent is a convenience wrapper that returns just the cleaned text.
func RenderNodeContent(content string) string {
	pc := ParseNodeContent(content)
	return strings.Join(pc.Lines, "\n")
}

// FormatField renders a single field line
func FormatField(name, value string) string {
	return fmt.Sprintf("%s:: %s", name, value)
}

// FormatTags renders tag badges
func FormatTags(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	parts := make([]string, len(tags))
	for i, t := range tags {
		parts[i] = "#" + t
	}
	return strings.Join(parts, " ")
}
