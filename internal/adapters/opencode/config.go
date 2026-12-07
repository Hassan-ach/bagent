package opencode

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/Hassan-ach/bagent/internal/adapters"
	"github.com/Hassan-ach/bagent/internal/domain"
)

type config struct {
	Agents   []configEntry `json:"agents,omitempty"`
	Commands []configEntry `json:"commands,omitempty"`
	Skills   []configEntry `json:"skills,omitempty"`
	Rules    []configEntry `json:"rules,omitempty"`
}

type configEntry struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
}

// RenderConfig renders .opencode/opencode.json from resources. It is kept
// separate from Render so an installation never emits this shared file twice.
func RenderConfig(resources []domain.Resource) ([]domain.OutputFile, error) {
	cfg := config{}
	for _, r := range resources {
		entry := configEntry{
			ID:          r.Manifest.ID,
			Name:        r.Manifest.Name,
			Version:     r.Manifest.Version,
			Description: r.Manifest.Description,
		}
		switch r.Manifest.Type {
		case domain.TypeAgent:
			cfg.Agents = append(cfg.Agents, entry)
		case domain.TypeCommand:
			cfg.Commands = append(cfg.Commands, entry)
		case domain.TypeSkill:
			cfg.Skills = append(cfg.Skills, entry)
		case domain.TypeRule:
			cfg.Rules = append(cfg.Rules, entry)
		}
	}
	sortByID(cfg.Agents)
	sortByID(cfg.Commands)
	sortByID(cfg.Skills)
	sortByID(cfg.Rules)

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("render opencode config: %w", err)
	}
	data = append(data, '\n')

	out, err := adapters.NewOutput(".opencode/opencode.json", data)
	if err != nil {
		return nil, fmt.Errorf("render opencode config: %w", err)
	}
	return []domain.OutputFile{out}, nil
}

func sortByID(entries []configEntry) {
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
}
