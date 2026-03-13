package tana

// Workspace from list_workspaces
type Workspace struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	HomeNodeID string `json:"homeNodeId"`
}

// TagRef is a tag reference on a node (id + name)
type TagRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ChildNode from get_children
type ChildNode struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Tags       []TagRef `json:"tags,omitempty"`
	TagIDs     []string `json:"tagIds,omitempty"`
	ChildCount int      `json:"childCount"`
	DocType    string   `json:"docType,omitempty"`
	Created    string   `json:"created,omitempty"`
	InTrash    bool     `json:"inTrash,omitempty"`
}

// ChildrenResponse from get_children
type ChildrenResponse struct {
	Children []ChildNode `json:"children"`
	Total    int         `json:"total"`
	HasMore  bool        `json:"hasMore"`
}

// Tag from list_tags
type Tag struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count,omitempty"`
	Color string `json:"color,omitempty"`
}

// TagField from get_tag_schema
type TagField struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	DataType string `json:"dataType,omitempty"`
}

// TagSchema from get_tag_schema
type TagSchema struct {
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	Fields []TagField `json:"fields"`
}

// SearchResult from search_nodes
type SearchResult struct {
	ID   string   `json:"id"`
	Name string   `json:"name"`
	Tags []TagRef `json:"tags,omitempty"`
}
