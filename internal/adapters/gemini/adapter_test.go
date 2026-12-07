package gemini

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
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
			if len(out) != 1 || out[0].Path != "GEMINI.md" || out[0].Mode != 0644 || !out[0].Managed {
				t.Fatalf("unexpected outputs: %+v", out)
			}
			for _, want := range []string{
				"<!-- managed by bagent: test-id -->", tc.section,
				"- id: test-id", "- name: Test name", "- version: 1.2.3",
				"- description: colon: in description", "body text from canonical resource",
			} {
				if !strings.Contains(string(out[0].Data), want) {
					t.Errorf("output missing %q:\n%s", want, out[0].Data)
				}
			}
		})
	}
}

func TestStrictUnsupportedFeature(t *testing.T) {
	r := resource(domain.TypeRule)
	r.Manifest.Compatibility.Harnesses = []domain.HarnessCapability{
		{Name: "gemini", Features: []domain.Feature{domain.FeatureModel}},
	}
	if _, err := New().Render(context.Background(), r, domain.RenderConfig{Strict: true}); !errors.Is(err, domain.ErrUnsupportedFeature) {
		t.Fatalf("strict Render() error = %v, want ErrUnsupportedFeature", err)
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
	if c.SupportsFeature(domain.FeatureModel) {
		t.Error("gemini markdown sections cannot declare a model")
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
