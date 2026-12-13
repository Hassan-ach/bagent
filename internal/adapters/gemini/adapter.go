// Package gemini renders canonical resources into a root GEMINI.md.
package gemini

import (
	"context"
	"fmt"
	"strings"

	"github.com/Hassan-ach/bagent/internal/adapters"
	"github.com/Hassan-ach/bagent/internal/domain"
)

// Adapter renders all resource types as sections of a single GEMINI.md.
type Adapter struct{}

var _ domain.Adapter = (*Adapter)(nil)

func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string { return "gemini" }

func (a *Adapter) Capabilities() domain.Capabilities {
	return domain.Capabilities{Types: []domain.ResourceType{
		domain.TypeSkill, domain.TypeAgent, domain.TypeCommand, domain.TypeRule, domain.TypeWorkflow,
	}}
}

// Layout declares GEMINI.md as the instructions entrypoint and
// .gemini/settings.json as the automation config.
func (a *Adapter) Layout() domain.Layout {
	types := []domain.ResourceType{
		domain.TypeSkill, domain.TypeAgent, domain.TypeCommand, domain.TypeRule, domain.TypeWorkflow,
	}
	l := domain.Layout{Harness: a.Name(), Instructions: []string{"GEMINI.md"}, ConfigFile: ".gemini/settings.json"}
	for _, t := range types {
		l.Placements = append(l.Placements, domain.Placement{Type: t, Form: domain.FormInstructions, Strategy: domain.StrategyNative})
	}
	l.Placements = append(l.Placements, domain.Placement{Type: domain.TypeAutomation, Form: domain.FormConfig, ConfigKey: "mcpServers", Strategy: domain.StrategyNative})
	return l
}

func (a *Adapter) Render(ctx context.Context, r domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("gemini render: %w", err)
	}
	if err := adapters.CheckSupport(a.Name(), a.Capabilities(), r, cfg.Strict); err != nil {
		return nil, err
	}

	var b strings.Builder
	b.WriteString(adapters.ManagedMarker(r.Manifest.ID))
	b.WriteString("\n\n# GEMINI.md\n\n")
	b.WriteString(section(r))

	out, err := adapters.NewOutput("GEMINI.md", []byte(b.String()))
	if err != nil {
		return nil, fmt.Errorf("gemini render: %w", err)
	}
	return []domain.OutputFile{out}, nil
}

func section(r domain.Resource) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s\n\n", title(r.Manifest.Type))
	fmt.Fprintf(&b, "### %s (%s)\n\n", r.Manifest.Name, adapters.SafeID(r.Manifest.ID))
	fmt.Fprintf(&b, "- id: %s\n- name: %s\n- version: %s\n- description: %s\n\n",
		r.Manifest.ID, r.Manifest.Name, r.Manifest.Version, r.Manifest.Description)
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
