// Package agentsmd renders canonical resources into a root AGENTS.md.
package agentsmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/bagi/bagent/internal/adapters"
	"github.com/bagi/bagent/internal/domain"
)

// Adapter renders all resource types as sections of a single AGENTS.md.
type Adapter struct{}

var _ domain.Adapter = (*Adapter)(nil)

func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string { return "agentsmd" }

func (a *Adapter) Capabilities() domain.Capabilities {
	return domain.Capabilities{Types: []domain.ResourceType{
		domain.TypeSkill, domain.TypeAgent, domain.TypeCommand, domain.TypeRule, domain.TypeWorkflow,
	}}
}

func (a *Adapter) Render(ctx context.Context, r domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("agentsmd render: %w", err)
	}
	if err := adapters.CheckSupport(a.Name(), a.Capabilities(), r, cfg.Strict); err != nil {
		return nil, err
	}

	var b strings.Builder
	b.WriteString(adapters.ManagedMarker(r.Manifest.ID))
	b.WriteString("\n\n# AGENTS.md\n\n")
	b.WriteString(section(r))

	out, err := adapters.NewOutput("AGENTS.md", []byte(b.String()))
	if err != nil {
		return nil, fmt.Errorf("agentsmd render: %w", err)
	}
	return []domain.OutputFile{out}, nil
}

func section(r domain.Resource) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s\n\n", title(r.Manifest.Type))
	fmt.Fprintf(&b, "### %s (%s)\n\n", r.Manifest.Name, adapters.SafeID(r.Manifest.ID))
	b.WriteString(metadata(r))
	b.WriteString("\n")
	b.WriteString(strings.TrimRight(r.Content.Body, "\n"))
	b.WriteString("\n")
	return b.String()
}

func metadata(r domain.Resource) string {
	return fmt.Sprintf("- id: %s\n- name: %s\n- version: %s\n- description: %s\n",
		r.Manifest.ID, r.Manifest.Name, r.Manifest.Version, r.Manifest.Description)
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
