package opencode

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/automation"
	"github.com/Hassan-ach/bagent/internal/domain"
)

func TestConfigOutput(t *testing.T) {
	out, err := ConfigOutput(Config{
		Instructions: []string{"b.md", "a.md", "a.md"},
		MCP: &MCP{Servers: map[string]map[string]any{
			"playwright": {"type": "local", "enabled": true},
		}},
		Plugins: []string{"./.opencode/plugins/b.ts", "./.opencode/plugins/a.ts"},
	})
	if err != nil {
		t.Fatalf("ConfigOutput() error = %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("got %d outputs, want 1", len(out))
	}
	f := out[0]
	if f.Path != configPath || f.Mode != 0644 || !f.Managed {
		t.Fatalf("unexpected output metadata: %+v", f)
	}
	var parsed map[string]any
	if err := json.Unmarshal(f.Data, &parsed); err != nil {
		t.Fatalf("config is not valid JSON: %v", err)
	}
	instructions := parsed["instructions"].([]any)
	if len(instructions) != 2 || instructions[0] != "a.md" || instructions[1] != "b.md" {
		t.Fatalf("instructions not sorted/deduped: %v", instructions)
	}
	mcp, ok := parsed["mcp"].(map[string]any)
	if !ok {
		t.Fatalf("mcp missing: %v", parsed)
	}
	if _, ok := mcp["servers"].(map[string]any)["playwright"]; !ok {
		t.Fatalf("mcp.servers.playwright missing: %v", mcp)
	}
}

func TestConfigOutputEmpty(t *testing.T) {
	out, err := ConfigOutput(Config{})
	if err != nil || len(out) != 1 || string(out[0].Data) != "{}\n" {
		t.Fatalf("ConfigOutput(empty) = %+v, %v", out, err)
	}
}

func TestMCPServersShape(t *testing.T) {
	b := automation.Bundle{Servers: []automation.Server{
		{Name: "local", Command: "bunx", Args: []string{"mcp"}, Env: map[string]string{"K": "V"}},
		{Name: "remote", URL: "https://example.com/mcp"},
	}}
	servers := MCPServers(b)
	if servers["local"]["type"] != "local" || servers["remote"]["type"] != "remote" {
		t.Fatalf("servers = %+v", servers)
	}
	cmd := servers["local"]["command"].([]string)
	if len(cmd) != 2 || cmd[0] != "bunx" || cmd[1] != "mcp" {
		t.Fatalf("command = %v", cmd)
	}
}

func TestInstructionsForRule(t *testing.T) {
	r := domain.Resource{Manifest: domain.Manifest{
		ID: "my-rule", Type: domain.TypeRule, Files: []string{"b.md", "a.md"},
	}}
	got := InstructionsFor(r)
	if len(got) != 2 || got[0] != ".agents/rules/my-rule/a.md" || got[1] != ".agents/rules/my-rule/b.md" {
		t.Fatalf("instructions = %v", got)
	}
	if !strings.HasPrefix(got[0], ".agents/rules/") {
		t.Fatalf("unexpected path %q", got[0])
	}
}
