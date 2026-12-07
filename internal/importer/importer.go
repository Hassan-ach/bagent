// Package importer converts third-party resource files into the canonical
// bagent format and exports project configuration.
package importer

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/meta"
)

func str(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func strList(m map[string]interface{}, key string) []string {
	v, ok := m[key]
	if !ok {
		return nil
	}
	list, ok := v.([]interface{})
	if !ok {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func base(r domain.Resource, id, category, description, body, file string, typ domain.ResourceType) domain.Resource {
	return domain.Resource{
		Manifest: domain.Manifest{
			ID: id, Name: meta.Humanize(id), Version: "0.1.0", Type: typ,
			Category: category, Description: description, Tags: []string{string(typ)},
			Files: []string{file},
			Compatibility: domain.Compatibility{Harnesses: []domain.HarnessCapability{
				{Name: "opencode", Strategy: domain.StrategyDegraded, Features: []domain.Feature{domain.FeatureFrontmatter}},
			}},
		},
		Content: domain.Content{Body: body, Files: map[string][]byte{file: []byte(body)}},
		Origin:  domain.Origin{Catalog: "import", Path: category},
	}
}

// FromSKILLMD imports a generic SKILL.md file as a canonical skill.
func FromSKILLMD(path, category string) (domain.Resource, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return domain.Resource{}, fmt.Errorf("read skill %s: %w", path, err)
	}
	fields, body, err := meta.Split(data)
	if err != nil {
		return domain.Resource{}, err
	}
	id := str(fields, "name")
	if id == "" {
		id = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	description := str(fields, "description")
	if description == "" {
		description = "Imported skill " + id
	}
	r := base(domain.Resource{}, id, category, description, body, "SKILL.md", domain.TypeSkill)
	r.Manifest.Tags = append(r.Manifest.Tags, strList(fields, "tags")...)
	return r, nil
}

// FromAgentMD imports a harness-specific agent file as a canonical agent.
func FromAgentMD(path, category string) (domain.Resource, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return domain.Resource{}, fmt.Errorf("read agent %s: %w", path, err)
	}
	fields, body, err := meta.Split(data)
	if err != nil {
		return domain.Resource{}, err
	}
	id := str(fields, "name")
	if id == "" {
		id = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	description := str(fields, "description")
	if description == "" {
		description = "Imported agent " + id
	}
	file := id + ".md"
	r := base(domain.Resource{}, id, category, description, body, file, domain.TypeAgent)
	r.Manifest.Requirements.Tools = strList(fields, "tools")
	return r, nil
}

// FromCommandMD imports a harness-specific command file.
func FromCommandMD(path, category string) (domain.Resource, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return domain.Resource{}, fmt.Errorf("read command %s: %w", path, err)
	}
	fields, body, err := meta.Split(data)
	if err != nil {
		return domain.Resource{}, err
	}
	id := str(fields, "name")
	if id == "" {
		id = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	description := str(fields, "description")
	if description == "" {
		description = "Imported command " + id
	}
	file := id + ".md"
	return base(domain.Resource{}, id, category, description, body, file, domain.TypeCommand), nil
}

// ExportProject copies the project state files into dest.
func ExportProject(root, dest string) ([]string, error) {
	names := []string{"config.yaml", "manifest.json", "bagent.lock.json"}
	files := []string{}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return nil, err
	}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(root, ".agents", name))
		if err != nil {
			continue
		}
		out := filepath.Join(dest, name)
		if err := os.WriteFile(out, data, 0o644); err != nil {
			return nil, fmt.Errorf("export %s: %w", name, err)
		}
		files = append(files, name)
	}
	sort.Strings(files)
	return files, nil
}
