package opencode

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/Hassan-ach/bagent/internal/adapters"
	"github.com/Hassan-ach/bagent/internal/automation"
	"github.com/Hassan-ach/bagent/internal/domain"
)

const configPath = ".opencode/opencode.json"

type Config struct {
	Instructions []string `json:"instructions,omitempty"`
	MCP          *MCP     `json:"mcp,omitempty"`
	Plugins      []string `json:"plugins,omitempty"`
}

type MCP struct {
	Servers map[string]map[string]any `json:"servers,omitempty"`
}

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
