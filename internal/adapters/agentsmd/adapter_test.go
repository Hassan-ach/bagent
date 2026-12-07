package agentsmd

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func resource(id string, typ domain.ResourceType, category string) domain.Resource {
	return domain.Resource{
		Manifest: domain.Manifest{
			ID: id, Name: "Test " + id, Version: "1.2.3", Type: typ,
			Category: category, Description: "does " + id, Files: []string{"SKILL.md"},
		},
		Content: domain.Content{Body: "body of " + id + "\n", Files: map[string][]byte{"SKILL.md": []byte("body of " + id)}},
	}
}

func renderAll(t *testing.T, cfg domain.RenderConfig, resources ...domain.Resource) string {
	t.Helper()
	out, err := New().RenderAll(context.Background(), resources, cfg)
	if err != nil {
		t.Fatalf("RenderAll() error = %v", err)
	}
	if len(out) != 1 || out[0].Path != "AGENTS.md" || out[0].Mode != 0o644 || !out[0].Managed {
		t.Fatalf("unexpected output: %+v", out)
	}
	return string(out[0].Data)
}

func TestRenderAllIsARoutingEntrypoint(t *testing.T) {
	body := renderAll(t, domain.RenderConfig{},
		resource("golang-patterns", domain.TypeSkill, "languages/go"),
		resource("planner", domain.TypeAgent, "planning"),
		resource("git-rule", domain.TypeRule, "rules/common"),
	)
	for _, want := range []string{
		"<!-- managed by bagent -->",
		"# AGENTS.md",
		"## Routing",
		"| languages/go | `.agents/skills/golang-patterns/SKILL.md` |",
		"| planning | `.agents/agents/planner/SKILL.md` |",
		"## Rules (always apply)",
		"- **git-rule**: does git-rule (`.agents/rules/git-rule/SKILL.md`)",
		"## Installed capabilities",
		"### Skills",
		"### Agents",
		"## Loading policy",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("AGENTS.md missing %q:\n%s", want, body)
		}
	}
	// The entrypoint routes; it must not inline the full resource bodies.
	if strings.Contains(body, "body of golang-patterns") {
		t.Errorf("AGENTS.md should not inline resource bodies:\n%s", body)
	}
}

func TestRenderAllSingleResourceAndEmptyCategory(t *testing.T) {
	body := renderAll(t, domain.RenderConfig{}, resource("lone", domain.TypeCommand, ""))
	if !strings.Contains(body, "| general | `.agents/commands/lone/SKILL.md` |") {
		t.Fatalf("empty category not normalized:\n%s", body)
	}
	if !strings.Contains(body, "- Follow the project conventions in `.agents/`.") {
		t.Fatalf("missing default rule:\n%s", body)
	}
}

func TestStrictAndLenientUnsupportedType(t *testing.T) {
	automation := resource("hooks", domain.TypeAutomation, "automation/hooks")
	if _, err := New().RenderAll(context.Background(), []domain.Resource{automation}, domain.RenderConfig{Strict: true}); !errors.Is(err, domain.ErrUnsupportedFeature) {
		t.Fatalf("strict error = %v, want ErrUnsupportedFeature", err)
	}
	body := renderAll(t, domain.RenderConfig{}, automation, resource("keep", domain.TypeSkill, "general"))
	if strings.Contains(body, "hooks") || !strings.Contains(body, "keep") {
		t.Fatalf("lenient output should skip unsupported and keep supported:\n%s", body)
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
	if c.Supports(domain.TypeAutomation) {
		t.Error("agentsmd must not claim automation support")
	}
	if c.SupportsFeature(domain.FeatureTools) {
		t.Error("agentsmd must not claim tool support")
	}
	if got := New().Name(); got != "agentsmd" {
		t.Errorf("Name() = %q", got)
	}
}

func TestUnsafeIDStaysInsideRoot(t *testing.T) {
	r := resource("../../evil", domain.TypeRule, "rules/common")
	body := renderAll(t, domain.RenderConfig{}, r)
	if strings.Contains(body, "`.agents/../") || strings.Contains(body, "`.agents/rules/../") {
		t.Fatalf("unsafe path leaked:\n%s", body)
	}
	if !strings.Contains(body, ".agents/rules/") {
		t.Fatalf("missing safe path:\n%s", body)
	}
}

func TestCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := New().RenderAll(ctx, nil, domain.RenderConfig{}); err == nil {
		t.Fatal("expected context error")
	}
}
