package cursor

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func TestRenderRule(t *testing.T) {
	out, err := New().Render(context.Background(), resource(domain.TypeRule), domain.RenderConfig{Strict: true})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if len(out) != 1 || out[0].Path != ".cursor/rules/test-id.mdc" || out[0].Mode != 0644 || !out[0].Managed {
		t.Fatalf("unexpected outputs: %+v", out)
	}
	for _, want := range []string{
		"---", "id: test-id", "name: Test name", "version: 1.2.3",
		"description: \"colon: in description\"", "body text from canonical resource",
	} {
		if !strings.Contains(string(out[0].Data), want) {
			t.Errorf("output missing %q:\n%s", want, out[0].Data)
		}
	}
}

func TestRenderSkillDegraded(t *testing.T) {
	out, err := New().Render(context.Background(), resource(domain.TypeSkill), domain.RenderConfig{Strict: true})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if len(out) != 1 || out[0].Path != ".cursor/skills/test-id/SKILL.md" {
		t.Fatalf("unexpected outputs: %+v", out)
	}
	for _, want := range []string{"id: test-id", "degraded", "body text from canonical resource"} {
		if !strings.Contains(string(out[0].Data), want) {
			t.Errorf("output missing %q", want)
		}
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
			if err != nil || len(out) != 1 || strings.Contains(out[0].Path, "..") {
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
		t.Fatalf("cursor must support rules and skills: %+v", c)
	}
	if c.Supports(domain.TypeAgent) || c.Supports(domain.TypeCommand) || c.Supports(domain.TypeWorkflow) {
		t.Fatalf("cursor must not claim agent/command/workflow support: %+v", c)
	}
	if !c.SupportsFeature(domain.FeatureFrontmatter) {
		t.Error("cursor .mdc files support frontmatter")
	}
	if c.SupportsFeature(domain.FeatureTools) || c.SupportsFeature(domain.FeaturePermissions) {
		t.Error("cursor must not claim tool/permission support")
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
