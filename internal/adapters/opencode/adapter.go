// Package opencode renders canonical resources into OpenCode's native files.
package opencode

import (
	"context"
	"fmt"
	"strings"

	"github.com/Hassan-ach/bagent/internal/adapters"
	"github.com/Hassan-ach/bagent/internal/domain"
)

// Adapter renders agents, commands, skills, and rules as OpenCode files.
type Adapter struct{}

var _ domain.Adapter = (*Adapter)(nil)

func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string { return "opencode" }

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

func (a *Adapter) Render(ctx context.Context, r domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("opencode render: %w", err)
	}
	if err := adapters.CheckSupport(a.Name(), a.Capabilities(), r, cfg.Strict); err != nil {
		return nil, err
	}

	path, body := renderResource(r)
	out, err := adapters.NewOutput(path, []byte(body))
	if err != nil {
		return nil, fmt.Errorf("opencode render: %w", err)
	}
	return []domain.OutputFile{out}, nil
}

func renderResource(r domain.Resource) (string, string) {
	id := adapters.SafeID(r.Manifest.ID)
	switch r.Manifest.Type {
	case domain.TypeAgent:
		extra := append([]adapters.Field{{Key: "mode", Value: "subagent"}}, permissionFields(r)...)
		return ".opencode/agents/" + id + ".md", document(r, extra...)
	case domain.TypeCommand:
		return ".opencode/commands/" + id + ".md", document(r) + "\n## Arguments\n\n$ARGUMENTS\n"
	case domain.TypeSkill:
		return ".opencode/skills/" + id + "/SKILL.md", document(r)
	case domain.TypeRule:
		return ".opencode/rules/" + id + ".md", document(r)
	default:
		return ".opencode/degraded/" + id + ".md", degraded(r)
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

func permissionFields(r domain.Resource) []adapters.Field {
	tools := r.Manifest.Requirements.Tools
	if len(tools) == 0 {
		return nil
	}
	lines := make([]string, 0, len(tools))
	for _, tool := range tools {
		lines = append(lines, adapters.Scalar(tool)+": allow")
	}
	return []adapters.Field{{Key: "permissions", Lines: lines}}
}

func degraded(r domain.Resource) string {
	var b strings.Builder
	b.WriteString(adapters.ManagedMarker(r.Manifest.ID))
	b.WriteString("\n\n## Degraded resource\n\n")
	fmt.Fprintf(&b, "- id: %s\n- name: %s\n- version: %s\n- description: %s\n\n",
		r.Manifest.ID, r.Manifest.Name, r.Manifest.Version, r.Manifest.Description)
	b.WriteString("degraded: OpenCode has no native representation for this resource type.\n\n")
	b.WriteString(strings.TrimRight(r.Content.Body, "\n"))
	b.WriteString("\n")
	return b.String()
}
