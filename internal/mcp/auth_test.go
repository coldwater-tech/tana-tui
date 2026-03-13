package mcp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadTokenFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "claude.json")

	content := `{
		"mcpServers": {
			"tana-local": {
				"type": "http",
				"url": "http://127.0.0.1:8262/mcp",
				"headers": {
					"Authorization": "Bearer mcp_abc123"
				}
			}
		}
	}`

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	token, err := readTokenFromFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "mcp_abc123" {
		t.Fatalf("expected mcp_abc123, got %s", token)
	}
}

func TestReadTokenFromFile_Missing(t *testing.T) {
	_, err := readTokenFromFile("/nonexistent/path")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestReadTokenFromFile_NoTanaLocal(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "claude.json")

	content := `{"mcpServers": {}}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := readTokenFromFile(path)
	if err == nil {
		t.Fatal("expected error for missing tana-local")
	}
}
