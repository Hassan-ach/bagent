// Package cursor renders canonical rules and skills for Cursor. Support is
// degraded: Cursor has no native agent, command, or workflow representation.
package cursor

import (
	"context"
	"fmt"
	"strings"

	"github.com/Hassan-ach/bagent/internal/adapters"
	"github.com/Hassan-ach/bagent/internal/domain"
)

// Adapter renders rules as .mdc files and skills as documentation-only files.
type Adapter struct{}

var _ domain.Adapter = (*Adapter)(nil)

func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string { return "cursor" }

func (a *Adapter) Capabilities() domain.Capabilities {
	return domain.Capabilities{
		Types:    []domain.ResourceType{domain.TypeRule, domain.TypeSkill},
		Features: []domain.Feature{domain.FeatureFrontmatter},
	}
}

// Layout declares .cursor/rules for rules and .cursor/skills for skills.
// Agents, commands and workflows have no native Cursor representation.
func (a *Adapter) Layout() domain.Layout {
	return domain.Layout{
		Harness:    a.Name(),
		ConfigFile: ".cursor/mcp.json",
		Placements: []domain.Placement{
			{Type: domain.TypeRule, Form: domain.FormFile, Dir: ".cursor/rules", Ext: ".mdc", Strategy: domain.StrategyNative},
			{Type: domain.TypeSkill, Form: domain.FormDir, Dir: ".cursor/skills", File: "SKILL.md", Strategy: domain.StrategyDegraded},
			{Type: domain.TypeAgent, Form: domain.FormUnsupported, Strategy: domain.StrategyUnsupported},
			{Type: domain.TypeCommand, Form: domain.FormUnsupported, Strategy: domain.StrategyUnsupported},
			{Type: domain.TypeWorkflow, Form: domain.FormUnsupported, Strategy: domain.StrategyUnsupported},
			{Type: domain.TypeAutomation, Form: domain.FormConfig, ConfigKey: "mcpServers", Strategy: domain.StrategyNative},
		},
	}
}

func (a *Adapter) Render(ctx context.Context, r domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("cursor render: %w", err)
	}
	if err := adapters.CheckSupport(a.Name(), a.Capabilities(), r, cfg.Strict); err != nil {
		return nil, err
	}

	path, body := renderResource(r)
	out, err := adapters.NewOutput(path, []byte(body))
	if err != nil {
		return nil, fmt.Errorf("cursor render: %w", err)
	}
	return []domain.OutputFile{out}, nil
}

func renderResource(r domain.Resource) (string, string) {
	id := adapters.SafeID(r.Manifest.ID)
	switch r.Manifest.Type {
	case domain.TypeRule:
		return ".cursor/rules/" + id + ".mdc", document(r, false)
	case domain.TypeSkill:
		return ".cursor/skills/" + id + "/SKILL.md", document(r, true)
	default:
		return ".cursor/degraded/" + id + ".mdc", degraded(r)
	}
}

func document(r domain.Resource, degradedSkill bool) string {
	var b strings.Builder
	b.WriteString(adapters.Frontmatter(r.Manifest))
	b.WriteString("\n")
	if degradedSkill {
		b.WriteString("> degraded: Cursor has no native skill activation; this file is documentation only.\n\n")
	}
	b.WriteString(strings.TrimRight(r.Content.Body, "\n"))
	b.WriteString("\n")
	return b.String()
}

func degraded(r domain.Resource) string {
	var b strings.Builder
	b.WriteString(adapters.ManagedMarker(r.Manifest.ID))
	b.WriteString("\n\n## Degraded resource\n\n")
	fmt.Fprintf(&b, "- id: %s\n- name: %s\n- version: %s\n- description: %s\n\n",
		r.Manifest.ID, r.Manifest.Name, r.Manifest.Version, r.Manifest.Description)
	b.WriteString("degraded: Cursor has no native representation for this resource type.\n\n")
	b.WriteString(strings.TrimRight(r.Content.Body, "\n"))
	b.WriteString("\n")
	return b.String()
}
