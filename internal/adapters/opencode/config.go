package opencode

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/Hassan-ach/bagent/internal/adapters"
	"github.com/Hassan-ach/bagent/internal/automation"
	"github.com/Hassan-ach/bagent/internal/domain"
)

// configPath is the nested project config OpenCode discovers. It overrides a
// direct opencode.json, so bagent keeps everything in one place.
const configPath = ".opencode/opencode.json"

// Config is the subset of opencode.json that bagent manages. File-based
// agents, commands and skills are discovered from their directories, so they
// are deliberately absent here.
type Config struct {
	Instructions []string `json:"instructions,omitempty"`
	MCP          *MCP     `json:"mcp,omitempty"`
	Plugins      []string `json:"plugins,omitempty"`
}

// MCP follows the documented mcp.servers shape.
type MCP struct {
	Servers map[string]map[string]any `json:"servers,omitempty"`
}

// ConfigOutput renders cfg as .opencode/opencode.json.
func ConfigOutput(cfg Config) ([]domain.OutputFile, error) {
	normalize(&cfg)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("render opencode config: %w", err)
	}
	data = append(data, '\n')
	out, err := adapters.NewOutput(configPath, data)
	if err != nil {
		return nil, fmt.Errorf("render opencode config: %w", err)
	}
	return []domain.OutputFile{out}, nil
}

func normalize(cfg *Config) {
	sort.Strings(cfg.Instructions)
	cfg.Instructions = compact(cfg.Instructions)
	sort.Strings(cfg.Plugins)
	cfg.Plugins = compact(cfg.Plugins)
}

// InstructionsFor returns the canonical paths OpenCode should load for a rule.
// OpenCode V2 has no .rules/ discovery, so rules are wired through the
// instructions array instead.
func InstructionsFor(r domain.Resource) []string {
	id := adapters.SafeID(r.Manifest.ID)
	files := append([]string(nil), r.Manifest.Files...)
	if len(files) == 0 {
		files = []string{"SKILL.md"}
	}
	sort.Strings(files)
	out := make([]string, 0, len(files))
	for _, f := range files {
		out = append(out, fmt.Sprintf(".agents/%s/%s/%s", r.Manifest.Type.Plural(), id, f))
	}
	return out
}

// MCPServers converts a parsed automation bundle into mcp.servers entries.
func MCPServers(b automation.Bundle) map[string]map[string]any {
	out := map[string]map[string]any{}
	for _, s := range b.Servers {
		if s.Name == "" {
			continue
		}
		if s.URL != "" {
			doc := map[string]any{"type": "remote", "url": s.URL, "enabled": true}
			if s.Description != "" {
				doc["description"] = s.Description
			}
			out[s.Name] = doc
			continue
		}
		doc := map[string]any{
			"type":    "local",
			"command": append([]string{s.Command}, s.Args...),
			"enabled": true,
		}
		if len(s.Env) > 0 {
			doc["environment"] = s.Env
		}
		if s.Description != "" {
			doc["description"] = s.Description
		}
		out[s.Name] = doc
	}
	return out
}

func compact(values []string) []string {
	out := values[:0]
	for i, v := range values {
		if i > 0 && v == values[i-1] {
			continue
		}
		out = append(out, v)
	}
	return out
}
