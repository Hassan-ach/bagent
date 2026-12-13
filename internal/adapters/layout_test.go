package adapters

import (
	"context"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

type plainAdapter struct{}

func (plainAdapter) Name() string { return "plain" }
func (plainAdapter) Capabilities() domain.Capabilities {
	return domain.Capabilities{Types: []domain.ResourceType{domain.TypeSkill}}
}
func (plainAdapter) Render(context.Context, domain.Resource, domain.RenderConfig) ([]domain.OutputFile, error) {
	return nil, nil
}

type entryAdapter struct {
	name     string
	subsumes []string
}

func (e entryAdapter) Name() string { return e.name }
func (e entryAdapter) Capabilities() domain.Capabilities {
	return domain.Capabilities{Types: []domain.ResourceType{domain.TypeSkill}}
}
func (e entryAdapter) Render(context.Context, domain.Resource, domain.RenderConfig) ([]domain.OutputFile, error) {
	return nil, nil
}
func (e entryAdapter) Layout() domain.Layout {
	return domain.Layout{
		Harness:      e.name,
		Instructions: []string{"AGENTS.md"},
		Subsumes:     e.subsumes,
		Placements: []domain.Placement{
			{Type: domain.TypeSkill, Form: domain.FormInstructions, Strategy: domain.StrategyNative},
		},
	}
}

func TestLayoutOfFallback(t *testing.T) {
	l := LayoutOf(plainAdapter{})
	if l.Harness != "plain" || len(l.Placements) != 1 || l.Placements[0].Type != domain.TypeSkill {
		t.Fatalf("layout = %+v", l)
	}
}

func TestEntrypointHelpers(t *testing.T) {
	reg, err := NewRegistry(entryAdapter{name: "agentsmd"}, entryAdapter{name: "generic", subsumes: []string{"agentsmd"}}, plainAdapter{})
	if err != nil {
		t.Fatal(err)
	}
	if !reg.IsEntrypoint("agentsmd") || !reg.IsEntrypoint("generic") || reg.IsEntrypoint("plain") {
		t.Fatalf("entrypoint detection is wrong")
	}
	if got := reg.DefaultEntrypoint(); got != "agentsmd" {
		t.Fatalf("default entrypoint = %q", got)
	}
	if got := reg.SubsumedBy([]string{"agentsmd", "generic", "plain"}); len(got) != 2 || got[0] != "generic" || got[1] != "plain" {
		t.Fatalf("subsumed = %v", got)
	}
	if got := reg.WithoutEntrypoints([]string{"agentsmd", "generic", "plain"}); len(got) != 1 || got[0] != "plain" {
		t.Fatalf("without entrypoints = %v", got)
	}
	if !reg.HasEntrypoint([]string{"plain", "agentsmd"}) || reg.HasEntrypoint([]string{"plain"}) {
		t.Fatalf("HasEntrypoint is wrong")
	}
}
