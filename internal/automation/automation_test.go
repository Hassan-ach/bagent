package automation

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func mcpResource() domain.Resource {
	doc := `{"mcpServers":{"local":{"command":"npx","args":["-y","pkg"],"env":{"KEY":"v"},"description":"d"},"remote":{"url":"https://example.test/mcp"}}}`
	return domain.Resource{
		Manifest: domain.Manifest{ID: "mcp-servers", Type: domain.TypeAutomation, Category: "mcp", Files: []string{"mcp-servers.json"}},
		Content:  domain.Content{Files: map[string][]byte{"mcp-servers.json": []byte(doc)}},
	}
}

func hookResource() domain.Resource {
	doc := `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"guard.sh","timeout":5}]}],"Stop":[{"hooks":[{"type":"command","command":"done.sh"}]}]}}`
	return domain.Resource{
		Manifest: domain.Manifest{ID: "hooks", Type: domain.TypeAutomation, Category: "automation/hooks", Files: []string{"hooks.json"}},
		Content:  domain.Content{Files: map[string][]byte{"hooks.json": []byte(doc)}},
	}
}

func find(t *testing.T, files []domain.OutputFile, path string) map[string]interface{} {
	t.Helper()
	for _, f := range files {
		if f.Path != path {
			continue
		}
		var doc map[string]interface{}
		if err := json.Unmarshal(f.Data, &doc); err != nil {
			t.Fatalf("%s is not valid JSON: %v\n%s", path, err, f.Data)
		}
		return doc
	}
	t.Fatalf("missing output %s in %v", path, paths(files))
	return nil
}

func containsPath(files []domain.OutputFile, want string) bool {
	for _, f := range files {
		if f.Path == want {
			return true
		}
	}
	return false
}

func paths(files []domain.OutputFile) []string {
	out := make([]string, len(files))
	for i, f := range files {
		out[i] = f.Path
	}
	return out
}

func TestParseMCP(t *testing.T) {
	b, err := Parse(mcpResource())
	if err != nil {
		t.Fatal(err)
	}
	if b.Kind != KindMCP || len(b.Servers) != 2 {
		t.Fatalf("bundle = %+v", b)
	}
	local := b.Servers[0]
	if local.Name != "local" || local.Command != "npx" || len(local.Args) != 2 || local.Env["KEY"] != "v" {
		t.Fatalf("local = %+v", local)
	}
	if b.Servers[1].URL == "" || b.Servers[1].Transport != TransportHTTP {
		t.Fatalf("remote = %+v", b.Servers[1])
	}
}

func TestParseHooks(t *testing.T) {
	b, err := Parse(hookResource())
	if err != nil {
		t.Fatal(err)
	}
	if b.Kind != KindHook || len(b.Hooks) != 2 {
		t.Fatalf("bundle = %+v", b)
	}
	if b.Hooks[0].Event != "PreToolUse" || b.Hooks[0].Matcher != "Bash" || b.Hooks[0].Timeout != 5 {
		t.Fatalf("hook = %+v", b.Hooks[0])
	}
}

func TestRenderMCP(t *testing.T) {
	r := mcpResource()
	tests := []struct {
		harness string
		path    string
		check   func(map[string]interface{}) bool
	}{
		{"claude", ".mcp.json", func(d map[string]interface{}) bool {
			s := d["mcpServers"].(map[string]interface{})
			return s["remote"].(map[string]interface{})["type"] == "http"
		}},
		{"cursor", ".cursor/mcp.json", func(d map[string]interface{}) bool { return d["mcpServers"] != nil }},
		{"gemini", ".gemini/settings.json", func(d map[string]interface{}) bool { return d["mcpServers"] != nil }},
		{"opencode", "opencode.json", func(d map[string]interface{}) bool {
			m := d["mcp"].(map[string]interface{})
			local := m["local"].(map[string]interface{})
			if local["type"] != "local" || local["environment"] == nil {
				return false
			}
			cmd := local["command"].([]interface{})
			return len(cmd) == 3
		}},
	}
	for _, tt := range tests {
		t.Run(tt.harness, func(t *testing.T) {
			files, err := Render(r, tt.harness)
			if err != nil {
				t.Fatal(err)
			}
			if !tt.check(find(t, files, tt.path)) {
				t.Fatalf("unexpected content for %s: %v", tt.path, files)
			}
		})
	}
}

func TestRenderMCPCodexTOML(t *testing.T) {
	files, err := Render(mcpResource(), "codex")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Path != ".codex/config.toml" {
		t.Fatalf("files = %v", paths(files))
	}
	text := string(files[0].Data)
	for _, want := range []string{"[mcp_servers.local]", `command = "npx"`, `args = ["-y", "pkg"]`, "[mcp_servers.local.env]", `KEY = "v"`, `url = "https://example.test/mcp"`} {
		if !strings.Contains(text, want) {
			t.Errorf("codex TOML missing %q:\n%s", want, text)
		}
	}
}

func TestRenderMCPGenericWritesMajorityLocations(t *testing.T) {
	files, err := Render(mcpResource(), "generic")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{".mcp.json": true, ".cursor/mcp.json": true, ".gemini/settings.json": true}
	if len(files) != len(want) {
		t.Fatalf("files = %v", paths(files))
	}
	for _, f := range files {
		if !want[f.Path] {
			t.Errorf("unexpected path %s", f.Path)
		}
		delete(want, f.Path)
	}
	if len(want) != 0 {
		t.Errorf("missing paths %v", want)
	}
}

func TestRenderHooks(t *testing.T) {
	r := hookResource()
	files, err := Render(r, "claude")
	if err != nil {
		t.Fatal(err)
	}
	doc := find(t, files, ".claude/settings.json")
	groups := doc["hooks"].(map[string]interface{})["PreToolUse"].([]interface{})
	group := groups[0].(map[string]interface{})
	if group["matcher"] != "Bash" {
		t.Fatalf("group = %v", group)
	}
	handler := group["hooks"].([]interface{})[0].(map[string]interface{})
	if handler["command"] != "guard.sh" || handler["timeout"] != float64(5) {
		t.Fatalf("handler = %v", handler)
	}

	files, err = Render(r, "cursor")
	if err != nil {
		t.Fatal(err)
	}
	doc = find(t, files, ".cursor/hooks.json")
	if doc["version"] != float64(1) {
		t.Fatalf("doc = %v", doc)
	}
	if _, ok := doc["hooks"].(map[string]interface{})["preToolUse"]; !ok {
		t.Fatalf("cursor hooks = %v", doc["hooks"])
	}

	files, err = Render(r, "gemini")
	if err != nil {
		t.Fatal(err)
	}
	doc = find(t, files, ".gemini/settings.json")
	if _, ok := doc["hooks"].(map[string]interface{})["BeforeTool"]; !ok {
		t.Fatalf("gemini hooks = %v", doc["hooks"])
	}

	files, err = Render(r, "generic")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, f := range files {
		seen[f.Path] = true
	}
	for _, path := range []string{".claude/settings.json", ".cursor/hooks.json", ".gemini/settings.json"} {
		if !seen[path] {
			t.Errorf("generic hooks missing %s", path)
		}
	}

	files, err = Render(r, "opencode")
	if err != nil {
		t.Fatal(err)
	}
	if files[0].Path != ".opencode/hooks/README.md" {
		t.Fatalf("opencode hooks = %v", paths(files))
	}
}

func TestRenderPlugin(t *testing.T) {
	r := domain.Resource{
		Manifest: domain.Manifest{ID: "plugins", Type: domain.TypeAutomation, Category: "automation/plugins", Files: []string{"index.ts", "README.md"}},
		Content: domain.Content{Files: map[string][]byte{
			"index.ts":  []byte("export const plugin = {};"),
			"README.md": []byte("# Plugin"),
		}},
	}
	files, err := Render(r, "opencode")
	if err != nil {
		t.Fatal(err)
	}
	if !containsPath(files, ".opencode/plugins/index.ts") {
		t.Fatalf("files = %v", paths(files))
	}
	files, err = Render(r, "claude")
	if err != nil {
		t.Fatal(err)
	}
	if !containsPath(files, ".agents/automations/plugins/README.md") {
		t.Fatalf("files = %v", paths(files))
	}
}

func TestParseErrors(t *testing.T) {
	r := domain.Resource{Content: domain.Content{Files: map[string][]byte{"bad.json": []byte("{oops")}}}
	if _, err := Parse(r); err == nil {
		t.Fatal("expected parse error")
	}
}
