package opencode

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func TestRenderNativeTypes(t *testing.T) {
	tests := []struct {
		name     string
		typ      domain.ResourceType
		path     string
		contains []string
	}{
		{
			name: "agent", typ: domain.TypeAgent, path: ".opencode/agents/test-id.md",
			contains: []string{"name: test-id", "description: \"colon: in description\"", "mode: subagent", "permissions:", "- action: bash", `resource: "*"`, "effect: allow"},
		},
		{
			name: "command", typ: domain.TypeCommand, path: ".opencode/commands/test-id.md",
			contains: []string{"name: Test name", "description: \"colon: in description\"", "$ARGUMENTS"},
		},
		{
			name: "skill", typ: domain.TypeSkill, path: ".opencode/skills/test-id/SKILL.md",
			contains: []string{"name: Test name", "description: \"colon: in description\""},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := resource(tc.typ)
			if tc.typ == domain.TypeAgent {
				r.Manifest.Requirements.Tools = []string{"bash"}
			}
			out, err := New().Render(context.Background(), r, domain.RenderConfig{Strict: true})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if len(out) != 1 {
				t.Fatalf("got %d outputs, want 1", len(out))
			}
			f := out[0]
			if f.Path != tc.path || f.Mode != 0644 || !f.Managed {
				t.Fatalf("unexpected output metadata: %+v", f)
			}
			body := string(f.Data)
			for _, want := range append([]string{
				"id: test-id", "version: 1.2.3", "body text from canonical resource",
			}, tc.contains...) {
				if !strings.Contains(body, want) {
					t.Errorf("output missing %q:\n%s", want, body)
				}
			}
		})
	}
}

// Rules have no native file in OpenCode V2; they are wired through the
// instructions array in opencode.json.
func TestRenderRuleUsesInstructions(t *testing.T) {
	r := resource(domain.TypeRule)
	r.Manifest.Files = []string{"rule.md"}
	out, err := New().Render(context.Background(), r, domain.RenderConfig{Strict: true})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if len(out) != 1 || out[0].Path != configPath {
		t.Fatalf("outputs = %+v", out)
	}
	want := ".agents/rules/test-id/rule.md"
	if !strings.Contains(string(out[0].Data), want) {
		t.Errorf("instructions missing %q:\n%s", want, out[0].Data)
	}
}

func TestRenderAllEmitsFilesAndInstructions(t *testing.T) {
	resources := []domain.Resource{
		resource(domain.TypeSkill),
		resource(domain.TypeAgent),
		resource(domain.TypeRule),
	}
	resources[2].Manifest.Files = []string{"a.md", "b.md"}
	out, err := New().RenderAll(context.Background(), resources, domain.RenderConfig{})
	if err != nil {
		t.Fatalf("RenderAll() error = %v", err)
	}
	paths := map[string]bool{}
	for _, f := range out {
		paths[f.Path] = true
	}
	for _, want := range []string{
		".opencode/skills/test-id/SKILL.md",
		".opencode/agents/test-id.md",
		configPath,
	} {
		if !paths[want] {
			t.Errorf("RenderAll missing %q: %v", want, paths)
		}
	}
}

func TestRenderAutomationMCP(t *testing.T) {
	r := domain.Resource{
		Manifest: domain.Manifest{ID: "mcp", Type: domain.TypeAutomation, Files: []string{"mcp.json"}},
		Content: domain.Content{Files: map[string][]byte{
			"mcp.json": []byte(`{"mcpServers":{"pw":{"command":"bunx","args":["@playwright/mcp"]}}}`),
		}},
	}
	out, err := New().RenderAutomation(context.Background(), r, domain.RenderConfig{})
	if err != nil {
		t.Fatalf("RenderAutomation() error = %v", err)
	}
	if len(out) != 1 || out[0].Path != configPath {
		t.Fatalf("outputs = %+v", out)
	}
	var parsed struct {
		MCP struct {
			Servers map[string]map[string]any `json:"servers"`
		} `json:"mcp"`
	}
	if err := json.Unmarshal(out[0].Data, &parsed); err != nil {
		t.Fatalf("config is not valid JSON: %v", err)
	}
	if parsed.MCP.Servers["pw"]["type"] != "local" {
		t.Fatalf("mcp.servers.pw = %+v", parsed.MCP.Servers)
	}
}

func TestRenderAutomationHooksBecomeNote(t *testing.T) {
	r := domain.Resource{
		Manifest: domain.Manifest{ID: "hooks", Type: domain.TypeAutomation, Files: []string{"hooks.json"}},
		Content: domain.Content{Files: map[string][]byte{
			"hooks.json": []byte(`{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"command":"guard.sh"}]}]}}`),
		}},
	}
	out, err := New().RenderAutomation(context.Background(), r, domain.RenderConfig{})
	if err != nil {
		t.Fatalf("RenderAutomation() error = %v", err)
	}
	if len(out) != 1 || out[0].Path != ".opencode/hooks/README.md" {
		t.Fatalf("outputs = %+v", out)
	}
	if !strings.Contains(string(out[0].Data), "plugin") {
		t.Errorf("hook note should point at plugins:\n%s", out[0].Data)
	}
}

func TestRenderAutomationPlugin(t *testing.T) {
	r := domain.Resource{
		Manifest: domain.Manifest{ID: "guard", Type: domain.TypeAutomation, Files: []string{"guard.ts", "notes.md"}},
		Content: domain.Content{Files: map[string][]byte{
			"guard.ts": []byte("export const GuardPlugin = async () => ({})\n"),
			"notes.md": []byte("# guard notes\n"),
		}},
	}
	out, err := New().RenderAutomation(context.Background(), r, domain.RenderConfig{})
	if err != nil {
		t.Fatalf("RenderAutomation() error = %v", err)
	}
	paths := map[string][]byte{}
	for _, f := range out {
		paths[f.Path] = f.Data
	}
	if _, ok := paths[".opencode/plugins/guard.ts"]; !ok {
		t.Errorf("missing plugin file: %v", paths)
	}
	if _, ok := paths[".agents/automations/guard/notes.md"]; ok {
		t.Errorf("canonical markdown should not be duplicated by the adapter: %v", paths)
	}
	var cfg struct {
		Plugins []string `json:"plugins"`
	}
	if err := json.Unmarshal(paths[configPath], &cfg); err != nil {
		t.Fatalf("config is not valid JSON: %v", err)
	}
	if len(cfg.Plugins) != 1 || cfg.Plugins[0] != "./.opencode/plugins/guard.ts" {
		t.Fatalf("plugins = %v", cfg.Plugins)
	}
}

func TestRenderAutomationPluginWithoutNativeFile(t *testing.T) {
	r := domain.Resource{
		Manifest: domain.Manifest{ID: "opaque", Type: domain.TypeAutomation, Files: []string{"run.sh"}},
		Content:  domain.Content{Files: map[string][]byte{"run.sh": []byte("#!/bin/sh\n")}},
	}
	out, err := New().RenderAutomation(context.Background(), r, domain.RenderConfig{})
	if err != nil {
		t.Fatalf("RenderAutomation() error = %v", err)
	}
	if len(out) != 1 || out[0].Path != ".agents/automations/opaque/README.md" {
		t.Fatalf("outputs = %+v", out)
	}
}

func TestWorkflowStrictAndLenient(t *testing.T) {
	r := resource(domain.TypeWorkflow)
	if _, err := New().Render(context.Background(), r, domain.RenderConfig{Strict: true}); !errors.Is(err, domain.ErrUnsupportedFeature) {
		t.Fatalf("strict Render() error = %v, want ErrUnsupportedFeature", err)
	}
	out, err := New().Render(context.Background(), r, domain.RenderConfig{})
	if err != nil {
		t.Fatalf("lenient Render() error = %v", err)
	}
	if len(out) != 1 || out[0].Path != ".opencode/degraded/test-id.md" {
		t.Fatalf("lenient outputs = %+v", out)
	}
	for _, want := range []string{"- id: test-id", "degraded", "body text from canonical resource"} {
		if !strings.Contains(string(out[0].Data), want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestUnsafeIDNeverEscapes(t *testing.T) {
	r := resource(domain.TypeAgent)
	r.Manifest.ID = "../../../../etc/passwd"
	out, err := New().Render(context.Background(), r, domain.RenderConfig{})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if strings.Contains(out[0].Path, "..") || !strings.HasPrefix(out[0].Path, ".opencode/agents/") {
		t.Fatalf("unsafe path %q", out[0].Path)
	}
}

func TestCapabilities(t *testing.T) {
	c := New().Capabilities()
	for _, typ := range []domain.ResourceType{domain.TypeSkill, domain.TypeAgent, domain.TypeCommand, domain.TypeRule} {
		if !c.Supports(typ) {
			t.Errorf("capabilities missing type %q", typ)
		}
	}
	if c.Supports(domain.TypeWorkflow) {
		t.Error("opencode must not claim native workflow support")
	}
	for _, f := range []domain.Feature{domain.FeatureFrontmatter, domain.FeatureTools, domain.FeaturePermissions} {
		if !c.SupportsFeature(f) {
			t.Errorf("capabilities missing feature %q", f)
		}
	}
}

func TestLayoutMatchesDiscovery(t *testing.T) {
	l := New().Layout()
	if !l.ReadsInstructions() {
		t.Error("opencode reads AGENTS.md")
	}
	if l.ConfigFile != configPath {
		t.Errorf("config file = %q", l.ConfigFile)
	}
	for _, typ := range []domain.ResourceType{domain.TypeSkill, domain.TypeAgent, domain.TypeCommand, domain.TypeRule, domain.TypeAutomation} {
		if !l.Supports(typ) {
			t.Errorf("layout missing type %q", typ)
		}
	}
	skill, _ := l.For(domain.TypeSkill)
	if skill.Form != domain.FormDir || skill.Dir != ".opencode/skills" {
		t.Errorf("skill placement = %+v", skill)
	}
}

func TestCopyIsNotAliased(t *testing.T) {
	r := resource(domain.TypeSkill)
	r.Content.Files = map[string][]byte{"extra.md": []byte("original")}
	out, err := New().Render(context.Background(), r, domain.RenderConfig{})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	data := out[0].Data
	data[0] = 'X'
	if !strings.Contains(string(out[0].Data), "id: test-id") {
		t.Fatal("output data mutated unexpectedly")
	}
}

func resource(typ domain.ResourceType) domain.Resource {
	return domain.Resource{
		Manifest: domain.Manifest{
			ID:          "test-id",
			Name:        "Test name",
			Version:     "1.2.3",
			Type:        typ,
			Description: "colon: in description",
		},
		Content: domain.Content{Body: "body text from canonical resource\n"},
	}
}

// A mixed MCP + hooks resource writes both its config and the hook note.
func TestRenderAutomationMixedMCPAndHooks(t *testing.T) {
	r := domain.Resource{
		Manifest: domain.Manifest{ID: "mixed", Type: domain.TypeAutomation, Files: []string{"mixed.json"}},
		Content: domain.Content{Files: map[string][]byte{
			"mixed.json": []byte(`{"mcpServers":{"demo":{"command":"demo"}},"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"command":"guard.sh"}]}]}}`),
		}},
	}
	out, err := New().RenderAutomation(context.Background(), r, domain.RenderConfig{})
	if err != nil {
		t.Fatalf("RenderAutomation() error = %v", err)
	}
	paths := map[string][]byte{}
	for _, f := range out {
		paths[f.Path] = f.Data
	}
	if _, ok := paths[".opencode/hooks/README.md"]; !ok {
		t.Errorf("missing hook note: %v", paths)
	}
	var cfg struct {
		MCP struct {
			Servers map[string]map[string]any `json:"servers"`
		} `json:"mcp"`
	}
	if err := json.Unmarshal(paths[configPath], &cfg); err != nil {
		t.Fatalf("config is not valid JSON: %v", err)
	}
	if cfg.MCP.Servers["demo"]["type"] != "local" {
		t.Fatalf("mcp.servers = %+v", cfg.MCP.Servers)
	}
}
