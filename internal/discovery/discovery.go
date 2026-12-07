// Package discovery holds the shared rules for walking agent configuration
// trees: which directories to skip, how harness config roots map onto the
// conventional layout, and where manifest-defined resources live.
package discovery

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/Hassan-ach/bagent/internal/manifest"
)

// Conventional top-level trees found in agent configuration repositories.
const (
	SkillsDir       = "skills"
	AgentsDir       = "agents"
	CommandsDir     = "commands"
	PromptsDir      = "prompts"
	InstructionsDir = "instructions"
	RulesDir        = "rules"
	ContextsDir     = "contexts"
	WorkflowsDir    = "workflows"
	ScriptsDir      = "scripts"
	MCPConfigsDir   = "mcp-configs"
	HooksDir        = "hooks"
	PluginsDir      = "plugins"
	AgentsMDFile    = "AGENTS.md"
	WorkflowGuide   = "WORKFLOW-GUIDE.md"
)

// SkippedDirs never contain importable resources.
var SkippedDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "dist": true,
	"build": true, "target": true, ".venv": true, "venv": true,
	"__pycache__": true, ".next": true, "coverage": true, "sessions": true,
}

// SkipDir reports whether a directory name should not be walked.
func SkipDir(name string) bool { return SkippedDirs[name] }

// HarnessDirs are agent-config roots whose children follow the conventional
// layout (skills/, agents/, commands/, ...).
var HarnessDirs = map[string]bool{
	".claude": true, ".cursor": true, ".opencode": true, ".codex": true,
	".gemini": true, ".agents": true,
}

// ConfigRest strips a leading harness config directory from a slash-separated
// relative path.
func ConfigRest(rel string) []string {
	segs := strings.Split(rel, "/")
	if len(segs) > 1 && HarnessDirs[segs[0]] {
		segs = segs[1:]
	}
	return segs
}

// IsManifestDir reports whether dir contains a manifest.yaml file.
func IsManifestDir(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, manifest.ManifestFile))
	return err == nil && !info.IsDir()
}

// BundleKind reports whether config-rest segments name a top-level hooks or
// plugins bundle. The returned kind is singular ("hook", "plugin").
func BundleKind(segs []string) (string, bool) {
	if len(segs) != 1 {
		return "", false
	}
	switch segs[0] {
	case HooksDir, PluginsDir:
		return strings.TrimSuffix(segs[0], "s"), true
	}
	return "", false
}
