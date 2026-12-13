// Package codex renders canonical rules and skills into AGENTS.md sections.
package codex

import (
	"context"
	"fmt"
	"strings"

	"github.com/Hassan-ach/bagent/internal/adapters"
	"github.com/Hassan-ach/bagent/internal/domain"
)

// Adapter renders rules and skills natively as AGENTS.md sections. Other types
// are degraded into the same file in lenient mode.
type Adapter struct{}

var _ domain.Adapter = (*Adapter)(nil)

func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string { return "codex" }

func (a *Adapter) Capabilities() domain.Capabilities {
	return domain.Capabilities{Types: []domain.ResourceType{domain.TypeRule, domain.TypeSkill}}
}

// Layout declares AGENTS.md as Codex's instructions entrypoint. Codex has no
// native agent/command discovery, so those stay unsupported.
func (a *Adapter) Layout() domain.Layout {
	return domain.Layout{
		Harness:      a.Name(),
		Instructions: []string{"AGENTS.md"},
		Placements: []domain.Placement{
			{Type: domain.TypeSkill, Form: domain.FormInstructions, Strategy: domain.StrategyNative},
			{Type: domain.TypeRule, Form: domain.FormInstructions, Strategy: domain.StrategyNative},
			{Type: domain.TypeAgent, Form: domain.FormUnsupported, Strategy: domain.StrategyUnsupported},
			{Type: domain.TypeCommand, Form: domain.FormUnsupported, Strategy: domain.StrategyUnsupported},
			{Type: domain.TypeWorkflow, Form: domain.FormUnsupported, Strategy: domain.StrategyUnsupported},
			{Type: domain.TypeAutomation, Form: domain.FormConfig, ConfigKey: "mcp_servers", Strategy: domain.StrategyNative},
		},
	}
}

func (a *Adapter) Render(ctx context.Context, r domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("codex render: %w", err)
	}
	if err := adapters.CheckSupport(a.Name(), a.Capabilities(), r, cfg.Strict); err != nil {
		return nil, err
	}

	degraded := !a.Capabilities().Supports(r.Manifest.Type)
	var b strings.Builder
	b.WriteString(adapters.ManagedMarker(r.Manifest.ID))
	b.WriteString("\n\n# AGENTS.md\n\n")
	b.WriteString(section(r, degraded))

	out, err := adapters.NewOutput("AGENTS.md", []byte(b.String()))
	if err != nil {
		return nil, fmt.Errorf("codex render: %w", err)
	}
	return []domain.OutputFile{out}, nil
}

func section(r domain.Resource, degraded bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s\n\n", title(r.Manifest.Type))
	fmt.Fprintf(&b, "### %s (%s)\n\n", r.Manifest.Name, adapters.SafeID(r.Manifest.ID))
	fmt.Fprintf(&b, "- id: %s\n- name: %s\n- version: %s\n- description: %s\n\n",
		r.Manifest.ID, r.Manifest.Name, r.Manifest.Version, r.Manifest.Description)
	if degraded {
		b.WriteString("degraded: Codex has no native representation for this resource type; it is rendered as documentation only.\n\n")
	}
	b.WriteString(strings.TrimRight(r.Content.Body, "\n"))
	b.WriteString("\n")
	return b.String()
}

func title(t domain.ResourceType) string {
	switch t {
	case domain.TypeSkill:
		return "Skills"
	case domain.TypeAgent:
		return "Agents"
	case domain.TypeCommand:
		return "Commands"
	case domain.TypeRule:
		return "Rules"
	case domain.TypeWorkflow:
		return "Workflows"
	default:
		return "Resources"
	}
}
