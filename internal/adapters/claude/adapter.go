// Package claude renders canonical resources into Claude Code's native files.
package claude

import (
	"context"
	"fmt"
	"strings"

	"github.com/Hassan-ach/bagent/internal/adapters"
	"github.com/Hassan-ach/bagent/internal/domain"
)

// Adapter renders agents, commands, and skills as native files; rules and
// degraded types are collected in CLAUDE.md.
type Adapter struct{}

var _ domain.Adapter = (*Adapter)(nil)

func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string { return "claude" }

func (a *Adapter) Capabilities() domain.Capabilities {
	return domain.Capabilities{
		Types: []domain.ResourceType{
			domain.TypeSkill, domain.TypeAgent, domain.TypeCommand, domain.TypeRule,
		},
		Features: []domain.Feature{
			domain.FeatureFrontmatter, domain.FeatureTools,
			domain.FeatureModel, domain.FeaturePermissions,
		},
	}
}

// Layout declares Claude Code's native directories plus CLAUDE.md for rules
// and degraded types.
func (a *Adapter) Layout() domain.Layout {
	return domain.Layout{
		Harness:      a.Name(),
		Instructions: []string{"CLAUDE.md"},
		ConfigFile:   ".claude/settings.json",
		Placements: []domain.Placement{
			{Type: domain.TypeSkill, Form: domain.FormDir, Dir: ".claude/skills", File: "SKILL.md", Strategy: domain.StrategyNative},
			{Type: domain.TypeAgent, Form: domain.FormFile, Dir: ".claude/agents", Ext: ".md", Strategy: domain.StrategyNative},
			{Type: domain.TypeCommand, Form: domain.FormFile, Dir: ".claude/commands", Ext: ".md", Strategy: domain.StrategyNative},
			{Type: domain.TypeRule, Form: domain.FormInstructions, Strategy: domain.StrategyNative},
			{Type: domain.TypeWorkflow, Form: domain.FormInstructions, Strategy: domain.StrategyDegraded},
			{Type: domain.TypeAutomation, Form: domain.FormConfig, ConfigKey: "mcpServers", Strategy: domain.StrategyNative},
		},
	}
}

func (a *Adapter) Render(ctx context.Context, r domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("claude render: %w", err)
	}
	if err := adapters.CheckSupport(a.Name(), a.Capabilities(), r, cfg.Strict); err != nil {
		return nil, err
	}

	path, body := renderResource(r)
	out, err := adapters.NewOutput(path, []byte(body))
	if err != nil {
		return nil, fmt.Errorf("claude render: %w", err)
	}
	return []domain.OutputFile{out}, nil
}

func renderResource(r domain.Resource) (string, string) {
	id := adapters.SafeID(r.Manifest.ID)
	switch r.Manifest.Type {
	case domain.TypeAgent:
		extra := []adapters.Field{{Key: "mode", Value: "subagent"}}
		if tools := r.Manifest.Requirements.Tools; len(tools) > 0 {
			lines := make([]string, 0, len(tools))
			for _, tool := range tools {
				lines = append(lines, "- "+adapters.Scalar(tool))
			}
			extra = append(extra,
				adapters.Field{Key: "tools", Lines: lines},
				adapters.Field{Key: "permission-mode", Value: "default"},
			)
		}
		return ".claude/agents/" + id + ".md", document(r, extra...)
	case domain.TypeCommand:
		return ".claude/commands/" + id + ".md", document(r) + "\n## Arguments\n\n$ARGUMENTS\n"
	case domain.TypeSkill:
		return ".claude/skills/" + id + "/SKILL.md", document(r)
	default:
		degraded := r.Manifest.Type != domain.TypeRule
		return "CLAUDE.md", section(r, degraded)
	}
}

func document(r domain.Resource, extra ...adapters.Field) string {
	var b strings.Builder
	b.WriteString(adapters.Frontmatter(r.Manifest, extra...))
	b.WriteString("\n")
	b.WriteString(strings.TrimRight(r.Content.Body, "\n"))
	b.WriteString("\n")
	return b.String()
}

func section(r domain.Resource, degraded bool) string {
	var b strings.Builder
	b.WriteString(adapters.ManagedMarker(r.Manifest.ID))
	b.WriteString("\n\n## ")
	b.WriteString(title(r.Manifest.Type))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "### %s (%s)\n\n", r.Manifest.Name, adapters.SafeID(r.Manifest.ID))
	fmt.Fprintf(&b, "- id: %s\n- name: %s\n- version: %s\n- description: %s\n\n",
		r.Manifest.ID, r.Manifest.Name, r.Manifest.Version, r.Manifest.Description)
	if degraded {
		b.WriteString("degraded: Claude Code has no native representation for this resource type.\n\n")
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
