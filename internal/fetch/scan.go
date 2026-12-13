package fetch

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/discovery"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/manifest"
	"github.com/Hassan-ach/bagent/internal/meta"
)

// Finding is one importable item discovered in a cloned repository.
type Finding struct {
	Path     string              `json:"path"`
	Kind     string              `json:"kind"` // manifest, skill, agent, command, rule, workflow, script, hook, plugin, mcp
	Type     domain.ResourceType `json:"type"`
	ID       string              `json:"id"`
	Name     string              `json:"name,omitempty"`
	Category string              `json:"category,omitempty"`
	Desc     string              `json:"description,omitempty"`
	IsDir    bool                `json:"is_dir,omitempty"`
	// Ambiguous marks a heuristic type guess (for example a loose script)
	// that interactive fetch should confirm with the user.
	Ambiguous bool `json:"ambiguous,omitempty"`
}

// Scan walks a cloned repository and returns importable findings.
func Scan(root string) ([]Finding, error) {
	var out []Finding
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if discovery.SkipDir(d.Name()) {
				return filepath.SkipDir
			}
			if discovery.IsManifestDir(p) {
				if f, ok := manifestFinding(p, rel); ok {
					out = append(out, f)
				}
				return filepath.SkipDir
			}
			if kind, ok := discovery.BundleKind(discovery.ConfigRest(rel)); ok {
				out = append(out, bundleFinding(rel, kind))
				return filepath.SkipDir
			}
			return nil
		}
		if f, ok := classifyFile(root, rel); ok {
			out = append(out, f)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kind == out[j].Kind {
			return out[i].Path < out[j].Path
		}
		return out[i].Kind < out[j].Kind
	})
	return out, nil
}

func manifestFinding(dir, rel string) (Finding, bool) {
	r, err := manifest.LoadResource(dir)
	if err != nil || r.Manifest.ID == "" {
		return Finding{}, false
	}
	return Finding{
		Path: rel, Kind: "manifest", Type: r.Manifest.Type, ID: r.Manifest.ID,
		Name: r.Manifest.Name, Category: r.Manifest.Category, Desc: r.Manifest.Description,
		IsDir: true,
	}, true
}

func classifyFile(root, rel string) (Finding, bool) {
	base := path.Base(rel)
	ext := strings.ToLower(path.Ext(base))
	if strings.EqualFold(base, "SKILL.md") {
		return skillFinding(root, rel), true
	}
	if rel == "CLAUDE.md" {
		f := fileFinding(rel, "rule", domain.TypeRule, "general")
		f.ID = "repo-" + f.ID
		return f, true
	}
	if base == ".mcp.json" {
		return fileFinding(rel, "mcp", domain.TypeAutomation, "mcp"), true
	}
	segs := discovery.ConfigRest(rel)
	if len(segs) < 2 {
		return Finding{}, false
	}
	switch segs[0] {
	case discovery.AgentsDir, "subagents":
		if ext == ".md" {
			return fileFinding(rel, "agent", domain.TypeAgent, "general"), true
		}
	case discovery.CommandsDir, discovery.PromptsDir:
		if ext == ".md" {
			return fileFinding(rel, "command", domain.TypeCommand, "general"), true
		}
	case discovery.RulesDir, discovery.InstructionsDir, discovery.ContextsDir:
		if ext == ".md" {
			return fileFinding(rel, "rule", domain.TypeRule, "general"), true
		}
	case discovery.WorkflowsDir:
		return fileFinding(rel, "workflow", domain.TypeWorkflow, "general"), true
	case discovery.ScriptsDir:
		f := fileFinding(rel, "script", domain.TypeWorkflow, "general")
		f.Ambiguous = true
		return f, true
	case discovery.MCPConfigsDir:
		if ext == ".json" {
			return fileFinding(rel, "mcp", domain.TypeAutomation, "mcp"), true
		}
	}
	return Finding{}, false
}

func skillFinding(root, rel string) Finding {
	dir := path.Dir(rel)
	id := path.Base(dir)
	if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))); err == nil {
		if name := meta.Name(data); name != "" {
			id = name
		}
	}
	id = meta.NormalizeID(id)
	return Finding{
		Path: rel, Kind: "skill", Type: domain.TypeSkill, ID: id, Name: id,
		Category: "skills", Desc: "Skill at " + rel,
	}
}

func fileFinding(rel, kind string, typ domain.ResourceType, category string) Finding {
	base := path.Base(rel)
	id := strings.TrimPrefix(strings.TrimSuffix(base, path.Ext(base)), ".")
	id = meta.NormalizeID(id)
	return Finding{
		Path: rel, Kind: kind, Type: typ, ID: id, Name: id,
		Category: category, Desc: kind + " at " + rel,
	}
}

func bundleFinding(rel, kind string) Finding {
	id := meta.NormalizeID(path.Base(rel))
	return Finding{
		Path: rel, Kind: strings.TrimSuffix(kind, "s"), Type: domain.TypeAutomation, ID: id, Name: id,
		Category: "automation", Desc: kind + " bundle at " + rel, IsDir: true,
	}
}
