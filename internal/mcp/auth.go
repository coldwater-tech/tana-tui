package mcp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// claudeConfig represents the relevant parts of ~/.claude.json
type claudeConfig struct {
	MCPServers map[string]struct {
		Headers map[string]string `json:"headers"`
	} `json:"mcpServers"`
}

// ReadToken reads the tana-local Bearer token from ~/.claude.json
func ReadToken() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}

	// Try both possible config paths
	paths := []string{
		filepath.Join(home, ".claude.json"),
		filepath.Join(home, ".claude", ".config.json"),
	}

	for _, path := range paths {
		token, err := readTokenFromFile(path)
		if err == nil {
			return token, nil
		}
	}

	return "", fmt.Errorf("tana-local MCP token not found in %v", paths)
}

func readTokenFromFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	var cfg claudeConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return "", err
	}

	server, ok := cfg.MCPServers["tana-local"]
	if !ok {
		return "", fmt.Errorf("tana-local not found in %s", path)
	}

	auth, ok := server.Headers["Authorization"]
	if !ok {
		return "", fmt.Errorf("no Authorization header in tana-local config")
	}

	token := strings.TrimPrefix(auth, "Bearer ")
	if token == auth {
		return "", fmt.Errorf("Authorization header is not a Bearer token")
	}

	return token, nil
}
