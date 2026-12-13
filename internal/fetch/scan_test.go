package fetch

import (
	"os"
	"path/filepath"
	"testing"
)

func writeRepoFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScan(t *testing.T) {
	root := t.TempDir()
	writeRepoFile(t, root, "skills/foo/SKILL.md", "---\nname: foo-skill\ndescription: Foo\n---\n# foo\n")
	writeRepoFile(t, root, "skills/foo/asset.txt", "asset")
	writeRepoFile(t, root, "skills/bar/SKILL.md", "# bar\n")
	writeRepoFile(t, root, "agents/reviewer.md", "# reviewer\n")
	writeRepoFile(t, root, ".claude/agents/extra.md", "# extra\n")
	writeRepoFile(t, root, "commands/deploy.md", "# deploy\n")
	writeRepoFile(t, root, "rules/common/style.md", "# style\n")
	writeRepoFile(t, root, "hooks/pre.sh", "#!/bin/sh\n")
	writeRepoFile(t, root, ".claude/hooks/check.sh", "#!/bin/sh\n")
	writeRepoFile(t, root, "scripts/build.sh", "#!/bin/sh\n")
	writeRepoFile(t, root, "workflows/flow.js", "export default 1\n")
	writeRepoFile(t, root, "mcp-configs/server.json", `{"mcpServers":{}}`)
	writeRepoFile(t, root, ".mcp.json", `{"mcpServers":{}}`)
	writeRepoFile(t, root, "AGENTS.md", "# agents\n")
	writeRepoFile(t, root, "src/hooks/useThing.ts", "export const x = 1\n")
	writeRepoFile(t, root, "packages/app/src/hooks/x.ts", "export const x = 1\n")
	writeRepoFile(t, root, "node_modules/skills/noise/SKILL.md", "# noise\n")
	writeRepoFile(t, root, "myres/manifest.yaml", "id: myres\nname: My Res\nversion: 0.1.0\ntype: skill\ncategory: engineering\ndescription: test\nfiles:\n  - SKILL.md\n")
	writeRepoFile(t, root, "myres/SKILL.md", "# myres\n")

	findings, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	byPath := map[string]Finding{}
	for _, f := range findings {
		byPath[f.Path] = f
	}
	want := map[string]struct {
		kind string
		id   string
	}{
		"skills/foo/SKILL.md":     {"skill", "foo-skill"},
		"skills/bar/SKILL.md":     {"skill", "bar"},
		"agents/reviewer.md":      {"agent", "reviewer"},
		".claude/agents/extra.md": {"agent", "extra"},
		"commands/deploy.md":      {"command", "deploy"},
		"rules/common/style.md":   {"rule", "style"},
		"hooks":                   {"hook", "hooks"},
		".claude/hooks":           {"hook", "hooks"},
		"scripts/build.sh":        {"script", "build"},
		"workflows/flow.js":       {"workflow", "flow"},
		"mcp-configs/server.json": {"mcp", "server"},
		".mcp.json":               {"mcp", "mcp"},
		"myres":                   {"manifest", "myres"},
	}
	for p, w := range want {
		f, ok := byPath[p]
		if !ok {
			t.Errorf("missing finding for %s", p)
			continue
		}
		if f.Kind != w.kind || f.ID != w.id {
			t.Errorf("%s = kind %q id %q, want %q %q", p, f.Kind, f.ID, w.kind, w.id)
		}
	}
	// Skills are auto-detected; loose scripts are only a heuristic guess.
	if f := byPath["scripts/build.sh"]; !f.Ambiguous {
		t.Error("scripts/build.sh should be marked ambiguous")
	}
	if f := byPath["skills/foo/SKILL.md"]; f.Ambiguous {
		t.Error("skills should not be marked ambiguous")
	}
	for _, noise := range []string{"src/hooks/useThing.ts", "packages/app/src/hooks/x.ts", "node_modules/skills/noise/SKILL.md", "skills/foo/asset.txt", "AGENTS.md"} {
		if _, ok := byPath[noise]; ok {
			t.Errorf("unexpected finding %s", noise)
		}
	}
	if len(findings) != len(want) {
		t.Errorf("got %d findings, want %d: %+v", len(findings), len(want), findings)
	}
}

func TestScanErrors(t *testing.T) {
	if _, err := Scan(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected an error for a missing root")
	}
}
