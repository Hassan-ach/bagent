package discovery

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/Hassan-ach/bagent/internal/manifest"
)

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

func SkipDir(name string) bool { return SkippedDirs[name] }

var HarnessDirs = map[string]bool{
	".claude": true, ".cursor": true, ".opencode": true, ".codex": true,
	".gemini": true, ".agents": true,
}

func ConfigRest(rel string) []string {
	segs := strings.Split(rel, "/")
	if len(segs) > 1 && HarnessDirs[segs[0]] {
		segs = segs[1:]
	}
	return segs
}

func IsManifestDir(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, manifest.ManifestFile))
	return err == nil && !info.IsDir()
}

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
