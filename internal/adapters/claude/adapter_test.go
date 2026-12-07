package claude

import (
	"context"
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
		{"agent", domain.TypeAgent, ".claude/agents/test-id.md", []string{"mode: subagent"}},
		{"command", domain.TypeCommand, ".claude/commands/test-id.md", []string{"$ARGUMENTS"}},
		{"skill", domain.TypeSkill, ".claude/skills/test-id/SKILL.md", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := New().Render(context.Background(), resource(tc.typ), domain.RenderConfig{Strict: true})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if len(out) != 1 || out[0].Path != tc.path || out[0].Mode != 0644 || !out[0].Managed {
				t.Fatalf("unexpected outputs: %+v", out)
			}
			body := string(out[0].Data)
			for _, want := range append([]string{
				"id: test-id", "name: Test name", "version: 1.2.3",
				"description: \"colon: in description\"", "body text from canonical resource",
			}, tc.contains...) {
				if !strings.Contains(body, want) {
					t.Errorf("output missing %q:\n%s", want, body)
				}
			}
		})
	}
}

func TestRuleRendersClaudeMD(t *testing.T) {
	out, err := New().Render(context.Background(), resource(domain.TypeRule), domain.RenderConfig{Strict: true})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if len(out) != 1 || out[0].Path != "CLAUDE.md" {
		t.Fatalf("unexpected outputs: %+v", out)
	}
	for _, want := range []string{"<!-- managed by bagent: test-id -->", "## Rules", "- id: test-id", "body text from canonical resource"} {
		if !strings.Contains(string(out[0].Data), want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestWorkflowStrictAndLenient(t *testing.T) {
	r := resource(domain.TypeWorkflow)
	if _, err := New().Render(context.Background(), r, domain.RenderConfig{Strict: true}); !errors.Is(err, domain.ErrUnsupportedFeature) {
		t.Fatalf("strict Render() error = %v, want ErrUnsupportedFeature", err)
	}
	out, err := New().Render(context.Background(), r, domain.RenderConfig{})
	if err != nil || len(out) != 1 || out[0].Path != "CLAUDE.md" {
		t.Fatalf("lenient Render() = %+v, %v", out, err)
	}
	if !strings.Contains(string(out[0].Data), "degraded") || !strings.Contains(string(out[0].Data), "- id: test-id") {
		t.Fatalf("degraded output lost metadata:\n%s", out[0].Data)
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
		t.Error("claude must not claim native workflow support")
	}
	if !c.SupportsFeature(domain.FeaturePermissions) {
		t.Error("claude must declare permissions support")
	}
}

func TestRenderAgentWithTools(t *testing.T) {
	r := resource(domain.TypeAgent)
	r.Manifest.Requirements.Tools = []string{"bash"}
	out, err := New().Render(context.Background(), r, domain.RenderConfig{Strict: true})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, want := range []string{"tools:", "- bash", "permission-mode: default", "mode: subagent"} {
		if !strings.Contains(string(out[0].Data), want) {
			t.Errorf("output missing %q:\n%s", want, out[0].Data)
		}
	}
}

func TestCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := New().Render(ctx, resource(domain.TypeRule), domain.RenderConfig{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Render() error = %v, want context.Canceled", err)
	}
}

func TestTitle(t *testing.T) {
	tests := []struct {
		typ  domain.ResourceType
		want string
	}{
		{domain.TypeSkill, "Skills"},
		{domain.TypeAgent, "Agents"},
		{domain.TypeCommand, "Commands"},
		{domain.TypeRule, "Rules"},
		{domain.TypeWorkflow, "Workflows"},
		{domain.ResourceType("unknown"), "Resources"},
	}
	for _, tc := range tests {
		if got := title(tc.typ); got != tc.want {
			t.Errorf("title(%q) = %q, want %q", tc.typ, got, tc.want)
		}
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
