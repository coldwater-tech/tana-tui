package mcp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCallTool(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("wrong auth header: %s", r.Header.Get("Authorization"))
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("wrong content type: %s", r.Header.Get("Content-Type"))
		}

		var req Request
		json.NewDecoder(r.Body).Decode(&req)
		if req.Method != "tools/call" {
			t.Errorf("expected tools/call, got %s", req.Method)
		}

		// Send response
		result, _ := json.Marshal(ToolResult{
			Content: []ContentBlock{{Type: "text", Text: "hello world"}},
		})
		resp := Response{JSONRPC: "2.0", Result: result, ID: req.ID}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-token")
	client.endpoint = server.URL

	text, err := client.CallTool("test_tool", map[string]any{"key": "value"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if text != "hello world" {
		t.Fatalf("expected 'hello world', got '%s'", text)
	}
}

func TestCallTool_RPCError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Request
		json.NewDecoder(r.Body).Decode(&req)

		resp := Response{
			JSONRPC: "2.0",
			Error:   &RPCError{Code: -32601, Message: "method not found"},
			ID:      req.ID,
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-token")
	client.endpoint = server.URL

	_, err := client.CallTool("bad_tool", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Error() != "method not found" {
		t.Fatalf("expected 'method not found', got '%s'", err.Error())
	}
}

func TestCallTool_ServerDown(t *testing.T) {
	client := NewClient("test-token")
	client.endpoint = "http://127.0.0.1:1" // nothing listening

	_, err := client.CallTool("test_tool", nil)
	if err == nil {
		t.Fatal("expected error for unreachable server")
	}
}
