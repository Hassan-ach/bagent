package fetch

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/manifest"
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
			if skipDir(d.Name()) {
				return filepath.SkipDir
			}
			if isManifestDir(p) {
				if f, ok := manifestFinding(p, rel); ok {
					out = append(out, f)
				}
				return filepath.SkipDir
			}
			segs := configRest(rel)
			if len(segs) == 1 && (segs[0] == "hooks" || segs[0] == "plugins") {
				out = append(out, bundleFinding(rel, segs[0]))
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

var skippedDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "dist": true, "build": true,
	"target": true, ".venv": true, "venv": true, "__pycache__": true, ".next": true,
	"coverage": true,
}

func skipDir(name string) bool { return skippedDirs[name] }

// harnessDirs are agent-config directories whose children follow the
// conventional layout (skills/, agents/, commands/, ...).
var harnessDirs = map[string]bool{
	".claude": true, ".cursor": true, ".opencode": true, ".codex": true,
	".gemini": true, ".agents": true,
}

// configRest strips a leading harness config directory from a path.
func configRest(rel string) []string {
	segs := strings.Split(rel, "/")
	if len(segs) > 1 && harnessDirs[segs[0]] {
		segs = segs[1:]
	}
	return segs
}

func isManifestDir(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, manifest.ManifestFile))
	return err == nil && !info.IsDir()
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
	if rel == "AGENTS.md" || rel == "CLAUDE.md" {
		f := fileFinding(rel, "rule", domain.TypeRule, "rules")
		f.ID = "repo-" + f.ID
		return f, true
	}
	if base == ".mcp.json" {
		return fileFinding(rel, "mcp", domain.TypeAutomation, "mcp"), true
	}
	segs := configRest(rel)
	if len(segs) < 2 {
		return Finding{}, false
	}
	switch segs[0] {
	case "agents", "subagents":
		if ext == ".md" {
			return fileFinding(rel, "agent", domain.TypeAgent, "general"), true
		}
	case "commands", "prompts":
		if ext == ".md" {
			return fileFinding(rel, "command", domain.TypeCommand, "general"), true
		}
	case "rules", "instructions", "contexts":
		if ext == ".md" {
			return fileFinding(rel, "rule", domain.TypeRule, "general"), true
		}
	case "workflows":
		return fileFinding(rel, "workflow", domain.TypeWorkflow, "general"), true
	case "scripts":
		return fileFinding(rel, "script", domain.TypeWorkflow, "general"), true
	case "mcp-configs":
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
		if name := frontmatterName(data); name != "" {
			id = name
		}
	}
	id = sanitizeID(id)
	return Finding{
		Path: rel, Kind: "skill", Type: domain.TypeSkill, ID: id, Name: id,
		Category: "skills", Desc: "Skill at " + rel,
	}
}

func fileFinding(rel, kind string, typ domain.ResourceType, category string) Finding {
	base := path.Base(rel)
	id := strings.TrimPrefix(strings.TrimSuffix(base, path.Ext(base)), ".")
	id = sanitizeID(id)
	return Finding{
		Path: rel, Kind: kind, Type: typ, ID: id, Name: id,
		Category: category, Desc: kind + " at " + rel,
	}
}

func bundleFinding(rel, kind string) Finding {
	id := sanitizeID(path.Base(rel))
	return Finding{
		Path: rel, Kind: strings.TrimSuffix(kind, "s"), Type: domain.TypeAutomation, ID: id, Name: id,
		Category: "automation", Desc: kind + " bundle at " + rel, IsDir: true,
	}
}

// frontmatterName reads the name field from a Markdown frontmatter block.
func frontmatterName(data []byte) string {
	text := string(data)
	if !strings.HasPrefix(text, "---\n") {
		return ""
	}
	rest := text[len("---\n"):]
	idx := strings.Index(rest, "\n---")
	if idx < 0 {
		return ""
	}
	for _, line := range strings.Split(rest[:idx], "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(key) == "name" {
			return strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	return ""
}

// sanitizeID lowercases and keeps only [a-z0-9-] runs.
func sanitizeID(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}
