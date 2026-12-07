package codex

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func TestRenderSupportedTypes(t *testing.T) {
	tests := []struct {
		name    string
		typ     domain.ResourceType
		section string
	}{
		{"rule", domain.TypeRule, "## Rules"},
		{"skill", domain.TypeSkill, "## Skills"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := New().Render(context.Background(), resource(tc.typ), domain.RenderConfig{Strict: true})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if len(out) != 1 || out[0].Path != "AGENTS.md" || out[0].Mode != 0644 || !out[0].Managed {
				t.Fatalf("unexpected outputs: %+v", out)
			}
			body := string(out[0].Data)
			for _, want := range []string{
				"<!-- managed by bagent: test-id -->", tc.section,
				"- id: test-id", "- name: Test name", "- version: 1.2.3",
				"- description: colon: in description", "body text from canonical resource",
			} {
				if !strings.Contains(body, want) {
					t.Errorf("output missing %q:\n%s", want, body)
				}
			}
		})
	}
}

func TestUnsupportedTypes(t *testing.T) {
	for _, typ := range []domain.ResourceType{domain.TypeAgent, domain.TypeCommand, domain.TypeWorkflow} {
		t.Run(string(typ), func(t *testing.T) {
			r := resource(typ)
			if _, err := New().Render(context.Background(), r, domain.RenderConfig{Strict: true}); !errors.Is(err, domain.ErrUnsupportedFeature) {
				t.Fatalf("strict Render() error = %v, want ErrUnsupportedFeature", err)
			}
			out, err := New().Render(context.Background(), r, domain.RenderConfig{})
			if err != nil || len(out) != 1 || out[0].Path != "AGENTS.md" {
				t.Fatalf("lenient Render() = %+v, %v", out, err)
			}
			if !strings.Contains(string(out[0].Data), "degraded") || !strings.Contains(string(out[0].Data), "- id: test-id") {
				t.Fatalf("degraded output lost metadata:\n%s", out[0].Data)
			}
		})
	}
}

func TestCapabilities(t *testing.T) {
	c := New().Capabilities()
	if !c.Supports(domain.TypeRule) || !c.Supports(domain.TypeSkill) {
		t.Fatalf("codex must support rules and skills: %+v", c)
	}
	if c.Supports(domain.TypeAgent) || c.Supports(domain.TypeCommand) || c.Supports(domain.TypeWorkflow) {
		t.Fatalf("codex must not claim agent/command/workflow support: %+v", c)
	}
	if c.SupportsFeature(domain.FeatureTools) {
		t.Error("codex must not claim tool support")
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
