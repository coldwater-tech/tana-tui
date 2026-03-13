package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

const (
	DefaultEndpoint = "http://127.0.0.1:8262/mcp"
	DefaultTimeout  = 5 * time.Second
)

type Client struct {
	endpoint   string
	token      string
	httpClient *http.Client
	nextID     atomic.Int64
}

func NewClient(token string) *Client {
	return &Client{
		endpoint: DefaultEndpoint,
		token:    token,
		httpClient: &http.Client{
			Timeout: DefaultTimeout,
		},
	}
}

// CallTool invokes an MCP tool and returns the text content from the response.
func (c *Client) CallTool(name string, args map[string]any) (string, error) {
	id := int(c.nextID.Add(1))

	if args == nil {
		args = map[string]any{}
	}

	req := Request{
		JSONRPC: "2.0",
		Method:  "tools/call",
		Params:  ToolCallParams{Name: name, Arguments: args},
		ID:      id,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", c.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json, text/event-stream")
	httpReq.Header.Set("Authorization", "Bearer "+c.token)

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("mcp request failed (is Tana running?): %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("mcp returned status %d", httpResp.StatusCode)
	}

	var resp Response
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	if resp.Error != nil {
		return "", resp.Error
	}

	var result ToolResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return "", fmt.Errorf("decode tool result: %w", err)
	}

	if result.IsError {
		if len(result.Content) > 0 {
			return "", fmt.Errorf("tool error: %s", result.Content[0].Text)
		}
		return "", fmt.Errorf("tool returned error")
	}

	if len(result.Content) == 0 {
		return "", nil
	}

	return result.Content[0].Text, nil
}

// CallToolJSON calls a tool and unmarshals the text content as JSON into dst.
func (c *Client) CallToolJSON(name string, args map[string]any, dst any) error {
	text, err := c.CallTool(name, args)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(text), dst)
}
