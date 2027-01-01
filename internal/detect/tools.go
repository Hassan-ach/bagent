package detect

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Tool describes the program behind a harness on this computer.
type Tool struct {
	Installed bool
	// Setup tells how to get the program.
	Setup string
}

type toolSpec struct {
	commands []string
	// paths cover installs that are not on PATH; "~" is the home directory.
	paths []string
	setup string
}

var tools = map[string]toolSpec{
	"opencode": {
		commands: []string{"opencode"},
		paths:    []string{"~/.opencode/bin/opencode"},
		setup:    "npm install -g opencode-ai",
	},
	"claude": {
		commands: []string{"claude"},
		paths:    []string{"~/.local/bin/claude", "~/.claude/local/claude"},
		setup:    "npm install -g @anthropic-ai/claude-code",
	},
	"codex": {
		commands: []string{"codex"},
		setup:    "npm install -g @openai/codex",
	},
	"cursor": {
		commands: []string{"cursor", "cursor-agent"},
		paths:    []string{"/Applications/Cursor.app", "~/Applications/Cursor.app"},
		setup:    "https://cursor.com/downloads",
	},
	"gemini": {
		commands: []string{"gemini"},
		setup:    "npm install -g @google/gemini-cli",
	},
}

// FindTool looks for the program behind a harness without running it. An
// unknown harness counts as installed: there is nothing to look for.
func FindTool(harness string) Tool {
	spec, ok := tools[harness]
	if !ok {
		return Tool{Installed: true}
	}
	return Tool{Installed: spec.present(), Setup: spec.setup}
}

func (s toolSpec) present() bool {
	for _, name := range s.commands {
		if _, err := exec.LookPath(name); err == nil {
			return true
		}
	}
	home, err := os.UserHomeDir()
	for _, path := range s.paths {
		if path[0] == '~' {
			if err != nil {
				continue
			}
			path = filepath.Join(home, path[1:])
		}
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}
