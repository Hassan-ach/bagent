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

type entryAdapter struct{ name string }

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
	reg, err := NewRegistry(entryAdapter{name: "agentsmd"}, entryAdapter{name: "claude"}, plainAdapter{})
	if err != nil {
		t.Fatal(err)
	}
	if !reg.IsEntrypoint("agentsmd") || !reg.IsEntrypoint("claude") || reg.IsEntrypoint("plain") {
		t.Fatalf("entrypoint detection is wrong")
	}
	if got := reg.DefaultEntrypoint(); got != "agentsmd" {
		t.Fatalf("default entrypoint = %q", got)
	}
	if got := reg.WithoutEntrypoints([]string{"agentsmd", "claude", "plain"}); len(got) != 1 || got[0] != "plain" {
		t.Fatalf("without entrypoints = %v", got)
	}
	if !reg.HasEntrypoint([]string{"plain", "agentsmd"}) || reg.HasEntrypoint([]string{"plain"}) {
		t.Fatalf("HasEntrypoint is wrong")
	}
	if got := reg.EntrypointNames(); len(got) != 2 || got[0] != "agentsmd" || got[1] != "claude" {
		t.Fatalf("entrypoint names = %v", got)
	}
	if got := Unique([]string{"b", "a", "b", "c", "a"}); len(got) != 3 || got[0] != "b" || got[1] != "a" || got[2] != "c" {
		t.Fatalf("unique = %v", got)
	}
}
