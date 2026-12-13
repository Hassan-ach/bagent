// Package opencode renders canonical resources into the files OpenCode V2
// discovers. The layout encoded here follows opencode-discovery.md: file-based
// agents, commands and skills under .opencode/, AGENTS.md as the instructions
// entrypoint, and opencode.json for instructions, MCP servers and plugins.
package opencode

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/adapters"
	"github.com/Hassan-ach/bagent/internal/automation"
	"github.com/Hassan-ach/bagent/internal/domain"
)

// Adapter renders skills, agents, commands, rules and automations into
// OpenCode's discovered locations.
type Adapter struct{}

var (
	_ domain.Adapter           = (*Adapter)(nil)
	_ domain.LayoutAdapter     = (*Adapter)(nil)
	_ domain.BatchAdapter      = (*Adapter)(nil)
	_ domain.AutomationAdapter = (*Adapter)(nil)
)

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

// Layout follows OpenCode V2 discovery (see opencode-discovery.md):
// .opencode/{agents,commands,skills} are native, .opencode/opencode.json holds
// config-driven entries, AGENTS.md is the instructions entrypoint, and the
// .agents/skills compatibility location is still read.
func (a *Adapter) Layout() domain.Layout {
	return domain.Layout{
		Harness:      a.Name(),
		ConfigFile:   configPath,
		Instructions: []string{"AGENTS.md"},
		Placements: []domain.Placement{
			{Type: domain.TypeSkill, Form: domain.FormDir, Dir: ".opencode/skills", File: "SKILL.md", Strategy: domain.StrategyNative,
				Note: "OpenCode also reads .agents/skills and .claude/skills for compatibility"},
			{Type: domain.TypeAgent, Form: domain.FormFile, Dir: ".opencode/agents", Ext: ".md", Strategy: domain.StrategyNative},
			{Type: domain.TypeCommand, Form: domain.FormFile, Dir: ".opencode/commands", Ext: ".md", Strategy: domain.StrategyNative},
			{Type: domain.TypeRule, Form: domain.FormConfig, ConfigKey: "instructions", Strategy: domain.StrategyNative,
				Note: "OpenCode V2 has no .rules/ discovery; rules load through instructions/permissions/policies"},
			{Type: domain.TypeWorkflow, Form: domain.FormFile, Dir: ".opencode/degraded", Ext: ".md", Strategy: domain.StrategyDegraded},
			{Type: domain.TypeAutomation, Form: domain.FormConfig, ConfigKey: "mcp.servers", Strategy: domain.StrategyNative},
		},
	}
}

// Render renders one resource. Rules have no native file, so they produce an
// instructions entry in opencode.json.
func (a *Adapter) Render(ctx context.Context, r domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("opencode render: %w", err)
	}
	if r.Manifest.Type == domain.TypeRule {
		return ConfigOutput(Config{Instructions: InstructionsFor(r)})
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

// RenderAll emits every discovered file plus one config document for the
// instructions contributed by rules.
func (a *Adapter) RenderAll(ctx context.Context, resources []domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("opencode render: %w", err)
	}
	sort.Slice(resources, func(i, j int) bool { return resources[i].Manifest.ID < resources[j].Manifest.ID })
	var out []domain.OutputFile
	var instructions []string
	for _, r := range resources {
		if r.Manifest.Type == domain.TypeRule {
			instructions = append(instructions, InstructionsFor(r)...)
			continue
		}
		if err := adapters.CheckSupport(a.Name(), a.Capabilities(), r, cfg.Strict); err != nil {
			return nil, err
		}
		path, body := renderResource(r)
		f, err := adapters.NewOutput(path, []byte(body))
		if err != nil {
			return nil, fmt.Errorf("opencode render: %w", err)
		}
		out = append(out, f)
	}
	if len(instructions) > 0 {
		cfgOut, err := ConfigOutput(Config{Instructions: instructions})
		if err != nil {
			return nil, err
		}
		out = append(out, cfgOut...)
	}
	return out, nil
}

// RenderAutomation writes MCP servers into opencode.json, preserves hooks as a
// note (OpenCode runs hooks through plugins), and installs plugin files.
func (a *Adapter) RenderAutomation(ctx context.Context, r domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("opencode automation: %w", err)
	}
	bundle, err := automation.Parse(r)
	if err != nil {
		return nil, fmt.Errorf("opencode automation: %w", err)
	}
	if !bundle.Has(automation.KindMCP) && !bundle.Has(automation.KindHook) {
		return a.renderPlugins(bundle, r.Manifest.ID)
	}
	var out []domain.OutputFile
	if bundle.Has(automation.KindMCP) {
		cfgOut, err := ConfigOutput(Config{MCP: &MCP{Servers: MCPServers(bundle)}})
		if err != nil {
			return nil, err
		}
		out = append(out, cfgOut...)
	}
	if bundle.Has(automation.KindHook) {
		note := "# Hooks in OpenCode\n\nOpenCode does not read hook manifests; hooks run through a plugin.\n" +
			"The canonical hook files are preserved in `.agents/automations/` and a plugin\n" +
			"can be added with `bagent add <plugin-id> --harness opencode`.\n"
		f, err := adapters.NewOutput(".opencode/hooks/README.md", []byte(note))
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

func (a *Adapter) renderPlugins(bundle automation.Bundle, id string) ([]domain.OutputFile, error) {
	names := make([]string, 0, len(bundle.Extra))
	for name := range bundle.Extra {
		names = append(names, name)
	}
	sort.Strings(names)
	var out []domain.OutputFile
	var plugins []string
	for _, name := range names {
		ext := strings.ToLower(name[strings.LastIndex(name, ".")+1:])
		if ext != "ts" && ext != "js" {
			continue
		}
		rel := ".opencode/plugins/" + name
		f, err := adapters.NewOutput(rel, bundle.Extra[name])
		if err != nil {
			return nil, err
		}
		out = append(out, f)
		plugins = append(plugins, "./"+rel)
	}
	if len(plugins) > 0 {
		cfgOut, err := ConfigOutput(Config{Plugins: plugins})
		if err != nil {
			return nil, err
		}
		out = append(out, cfgOut...)
	}
	if len(out) == 0 {
		note := fmt.Sprintf("# %s\n\nThis automation is harness-specific and was preserved in the catalog.\n"+
			"No native representation exists for opencode.\n", id)
		f, err := adapters.NewOutput(".agents/automations/"+id+"/README.md", []byte(note))
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

func renderResource(r domain.Resource) (string, string) {
	id := adapters.SafeID(r.Manifest.ID)
	switch r.Manifest.Type {
	case domain.TypeAgent:
		// OpenCode lets a frontmatter name override the path-derived agent ID.
		// Keep the stable bagent ID so list/remove/lockfile/config references
		// all name the same agent.
		r.Manifest.Name = r.Manifest.ID
		extra := append([]adapters.Field{{Key: "mode", Value: "subagent"}}, permissionFields(r)...)
		return ".opencode/agents/" + id + ".md", document(r, extra...)
	case domain.TypeCommand:
		return ".opencode/commands/" + id + ".md", document(r) + "\n## Arguments\n\n$ARGUMENTS\n"
	case domain.TypeSkill:
		return ".opencode/skills/" + id + "/SKILL.md", document(r)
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

// permissionFields renders the documented permissions list shape:
//
//	permissions:
//	  - action: bash
//	    resource: "*"
//	    effect: allow
func permissionFields(r domain.Resource) []adapters.Field {
	tools := r.Manifest.Requirements.Tools
	if len(tools) == 0 {
		return nil
	}
	lines := make([]string, 0, len(tools)*3)
	for _, tool := range tools {
		lines = append(lines,
			"- action: "+adapters.Scalar(tool),
			`  resource: "*"`,
			"  effect: allow",
		)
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
