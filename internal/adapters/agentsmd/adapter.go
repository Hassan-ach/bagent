// Package agentsmd renders the root AGENTS.md entrypoint: a routing document
// that tells an agent where to find each capability instead of inlining every
// resource body.
package agentsmd

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/adapters"
	"github.com/Hassan-ach/bagent/internal/domain"
)

// Adapter renders all resource types into one AGENTS.md routing document.
type Adapter struct{}

var (
	_ domain.Adapter      = (*Adapter)(nil)
	_ domain.BatchAdapter = (*Adapter)(nil)
)

func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string { return "agentsmd" }

func (a *Adapter) Capabilities() domain.Capabilities {
	return domain.Capabilities{Types: []domain.ResourceType{
		domain.TypeSkill, domain.TypeAgent, domain.TypeCommand, domain.TypeRule, domain.TypeWorkflow,
	}}
}

// Layout declares AGENTS.md as the instructions entrypoint that routes to the
// canonical .agents/ tree.
func (a *Adapter) Layout() domain.Layout {
	types := []domain.ResourceType{
		domain.TypeSkill, domain.TypeAgent, domain.TypeCommand, domain.TypeRule, domain.TypeWorkflow,
	}
	l := domain.Layout{Harness: a.Name(), Instructions: []string{"AGENTS.md"}}
	for _, t := range types {
		l.Placements = append(l.Placements, domain.Placement{Type: t, Form: domain.FormInstructions, Strategy: domain.StrategyNative})
	}
	l.Placements = append(l.Placements, domain.Placement{Type: domain.TypeAutomation, Form: domain.FormUnsupported, Strategy: domain.StrategyUnsupported})
	return l
}

// Render produces the routing fragment for a single resource.
func (a *Adapter) Render(ctx context.Context, r domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	return a.RenderAll(ctx, []domain.Resource{r}, cfg)
}

// RenderAll writes one AGENTS.md that routes an agent to the installed files.
func (a *Adapter) RenderAll(ctx context.Context, resources []domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("agentsmd render: %w", err)
	}
	supported := make([]domain.Resource, 0, len(resources))
	for _, r := range resources {
		if !a.Capabilities().Supports(r.Manifest.Type) {
			if cfg.Strict {
				return nil, fmt.Errorf("%w: agentsmd cannot render %s (%s)", domain.ErrUnsupportedFeature, r.Manifest.ID, r.Manifest.Type)
			}
			continue
		}
		supported = append(supported, r)
	}
	sort.Slice(supported, func(i, j int) bool { return supported[i].Manifest.ID < supported[j].Manifest.ID })

	doc := render(supported)
	out, err := adapters.NewOutput("AGENTS.md", []byte(doc))
	if err != nil {
		return nil, fmt.Errorf("agentsmd render: %w", err)
	}
	return []domain.OutputFile{out}, nil
}

func render(resources []domain.Resource) string {
	var b strings.Builder
	b.WriteString("<!-- managed by bagent -->\n\n")
	b.WriteString("# AGENTS.md\n\n")
	b.WriteString("Entrypoint for coding agents. Read this file first, then load only the\n")
	b.WriteString("files relevant to the current task from `.agents/`.\n\n")

	byCategory := map[string][]domain.Resource{}
	categories := []string{}
	for _, r := range resources {
		category := r.Manifest.Category
		if category == "" {
			category = "general"
		}
		if _, ok := byCategory[category]; !ok {
			categories = append(categories, category)
		}
		byCategory[category] = append(byCategory[category], r)
	}
	sort.Strings(categories)
	hasLanguages := false
	for _, c := range categories {
		if strings.HasPrefix(c, "languages/") {
			hasLanguages = true
		}
	}

	b.WriteString("## Routing\n\n")
	b.WriteString("| When the task is about | Read |\n|---|---|\n")
	for _, c := range categories {
		var paths []string
		for _, r := range byCategory[c] {
			paths = append(paths, "`"+pathOf(r)+"`")
		}
		fmt.Fprintf(&b, "| %s | %s |\n", c, strings.Join(paths, ", "))
	}
	b.WriteString("\n")

	b.WriteString("## Rules (always apply)\n\n")
	rules := filterType(resources, domain.TypeRule)
	if len(rules) == 0 {
		b.WriteString("- Follow the project conventions in `.agents/`.\n")
	}
	for _, r := range rules {
		fmt.Fprintf(&b, "- **%s**: %s (`%s`)\n", adapters.SafeID(r.Manifest.ID), r.Manifest.Description, pathOf(r))
	}
	b.WriteString("\n")

	b.WriteString("## Installed capabilities\n\n")
	for _, typ := range []domain.ResourceType{domain.TypeSkill, domain.TypeAgent, domain.TypeCommand, domain.TypeWorkflow} {
		list := filterType(resources, typ)
		if len(list) == 0 {
			continue
		}
		fmt.Fprintf(&b, "### %s\n\n", title(typ))
		for _, r := range list {
			fmt.Fprintf(&b, "- **%s** `%s` → `%s`\n", adapters.SafeID(r.Manifest.ID), r.Manifest.Category, pathOf(r))
		}
		b.WriteString("\n")
	}

	b.WriteString("## Loading policy\n\n")
	b.WriteString("- Load a file only when the task touches its topic; do not preload the whole catalog.\n")
	b.WriteString("- Prefer the most specific file: a language resource before a general one.\n")
	if hasLanguages {
		b.WriteString("- Language resources live under `.agents/skills/<id>/` and apply to files in that language.\n")
	}
	b.WriteString("- `.agents/config.yaml` records the selection; `.agents/bagent.lock.json` pins exact versions.\n")
	return b.String()
}

func filterType(resources []domain.Resource, typ domain.ResourceType) []domain.Resource {
	out := []domain.Resource{}
	for _, r := range resources {
		if r.Manifest.Type == typ {
			out = append(out, r)
		}
	}
	return out
}

func pathOf(r domain.Resource) string {
	primary := ""
	if len(r.Manifest.Files) > 0 {
		primary = r.Manifest.Files[0]
	}
	id := adapters.SafeID(r.Manifest.ID)
	if primary == "" {
		return fmt.Sprintf(".agents/%s/%s/", r.Manifest.Type.Plural(), id)
	}
	return fmt.Sprintf(".agents/%s/%s/%s", r.Manifest.Type.Plural(), id, primary)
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
