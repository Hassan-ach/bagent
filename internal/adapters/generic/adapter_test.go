package generic

import (
	"context"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func TestRenderDelegatesToAgentsMD(t *testing.T) {
	r := domain.Resource{
		Manifest: domain.Manifest{
			ID: "alpha", Name: "Alpha", Version: "1.0.0",
			Type: domain.TypeSkill, Category: "general", Files: []string{"SKILL.md"},
		},
		Content: domain.Content{Body: "# alpha\n"},
	}
	out, err := New().Render(context.Background(), r, domain.RenderConfig{})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if len(out) != 1 || out[0].Path != "AGENTS.md" || !strings.Contains(string(out[0].Data), "alpha") {
		t.Fatalf("outputs = %+v", out)
	}
}

func TestLayoutSubsumesAgentsMD(t *testing.T) {
	l := New().Layout()
	if l.Harness != "generic" {
		t.Fatalf("harness = %q", l.Harness)
	}
	if len(l.Subsumes) != 1 || l.Subsumes[0] != "agentsmd" {
		t.Fatalf("subsumes = %v", l.Subsumes)
	}
	if !l.Supports(domain.TypeAutomation) || !l.Supports(domain.TypeSkill) {
		t.Fatalf("layout missing types: %+v", l.Placements)
	}
}
