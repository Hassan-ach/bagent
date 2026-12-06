package agentsmd

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/bagi/bagent/internal/domain"
)

func TestRenderSections(t *testing.T) {
	tests := []struct {
		name    string
		typ     domain.ResourceType
		section string
	}{
		{"skill", domain.TypeSkill, "## Skills"},
		{"agent", domain.TypeAgent, "## Agents"},
		{"command", domain.TypeCommand, "## Commands"},
		{"rule", domain.TypeRule, "## Rules"},
		{"workflow", domain.TypeWorkflow, "## Workflows"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := New().Render(context.Background(), resource(tc.typ), domain.RenderConfig{Strict: true})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if len(out) != 1 {
				t.Fatalf("got %d outputs, want 1", len(out))
			}
			f := out[0]
			if f.Path != "AGENTS.md" || f.Mode != 0644 || !f.Managed {
				t.Fatalf("unexpected output metadata: %+v", f)
			}
			body := string(f.Data)
			for _, want := range []string{
				"<!-- managed by bagent: test-id -->",
				tc.section,
				"- id: test-id",
				"- name: Test name",
				"- version: 1.2.3",
				"- description: colon: in description",
				"body text from canonical resource",
			} {
				if !strings.Contains(body, want) {
					t.Errorf("output missing %q:\n%s", want, body)
				}
			}
		})
	}
}

func TestStrictUnsupportedFeature(t *testing.T) {
	r := resource(domain.TypeRule)
	r.Manifest.Compatibility.Harnesses = []domain.HarnessCapability{
		{Name: "agentsmd", Features: []domain.Feature{domain.FeatureTools}},
	}
	if _, err := New().Render(context.Background(), r, domain.RenderConfig{Strict: true}); !errors.Is(err, domain.ErrUnsupportedFeature) {
		t.Fatalf("strict Render() error = %v, want ErrUnsupportedFeature", err)
	}
	out, err := New().Render(context.Background(), r, domain.RenderConfig{})
	if err != nil || len(out) != 1 || !strings.Contains(string(out[0].Data), "- id: test-id") {
		t.Fatalf("lenient Render() = %v, %v; want degraded output with metadata", out, err)
	}
}

func TestCapabilities(t *testing.T) {
	c := New().Capabilities()
	for _, typ := range []domain.ResourceType{
		domain.TypeSkill, domain.TypeAgent, domain.TypeCommand, domain.TypeRule, domain.TypeWorkflow,
	} {
		if !c.Supports(typ) {
			t.Errorf("capabilities missing type %q", typ)
		}
	}
	if c.SupportsFeature(domain.FeatureTools) {
		t.Error("agentsmd must not claim tool support")
	}
	if got := New().Name(); got != "agentsmd" {
		t.Errorf("Name() = %q", got)
	}
}

func TestUnsafeIDStaysInsideRoot(t *testing.T) {
	r := resource(domain.TypeRule)
	r.Manifest.ID = "../../evil"
	out, err := New().Render(context.Background(), r, domain.RenderConfig{})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if out[0].Path != "AGENTS.md" || strings.Contains(out[0].Path, "..") {
		t.Fatalf("unsafe path %q", out[0].Path)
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
