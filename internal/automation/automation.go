// Package automation turns the preserved runtime resources (MCP server
// definitions, hook manifests and plugin modules) into harness-native files.
//
// Automations are stored once, canonically, as their original JSON/TS files.
// Parsing normalizes them into a harness-independent Bundle; rendering emits
// the native configuration for a chosen harness, or the formats understood by
// most harnesses when "generic" is selected.
package automation

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
)

// Kind classifies an automation bundle.
type Kind string

const (
	KindMCP    Kind = "mcp"
	KindHook   Kind = "hook"
	KindPlugin Kind = "plugin"
)

// Transport is how an MCP server is reached.
type Transport string

const (
	TransportStdio Transport = "stdio"
	TransportHTTP  Transport = "http"
	TransportSSE   Transport = "sse"
)

// Server is one normalized MCP server definition.
type Server struct {
	Name        string
	Command     string
	Args        []string
	Env         map[string]string
	URL         string
	Transport   Transport
	Description string
}

// Hook is one normalized hook handler.
type Hook struct {
	Event   string
	Matcher string
	Command string
	Timeout int
}

// Bundle is the canonical, harness-independent form of one automation
// resource.
type Bundle struct {
	Kind    Kind
	Servers []Server
	Hooks   []Hook
	Extra   map[string][]byte
}

// Parse normalizes a canonical automation resource.
func Parse(r domain.Resource) (Bundle, error) {
	b := Bundle{Extra: map[string][]byte{}}
	names := make([]string, 0, len(r.Content.Files))
	for name := range r.Content.Files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		content := r.Content.Files[name]
		if !strings.HasSuffix(name, ".json") {
			b.Extra[name] = content
			continue
		}
		var doc map[string]interface{}
		if err := json.Unmarshal(content, &doc); err != nil {
			return b, fmt.Errorf("parse %s: %w", name, err)
		}
		if raw, ok := doc["mcpServers"]; ok {
			b.Kind = KindMCP
			b.Servers = append(b.Servers, parseServers(raw)...)
		}
		if raw, ok := doc["servers"]; ok {
			b.Kind = KindMCP
			b.Servers = append(b.Servers, parseServers(raw)...)
		}
		if raw, ok := doc["mcp"]; ok {
			b.Kind = KindMCP
			b.Servers = append(b.Servers, parseServers(raw)...)
		}
		if raw, ok := doc["hooks"]; ok {
			b.Kind = KindHook
			b.Hooks = append(b.Hooks, parseHooks(raw)...)
		}
	}
	if b.Kind == "" {
		b.Kind = KindPlugin
	}
	sort.SliceStable(b.Servers, func(i, j int) bool { return b.Servers[i].Name < b.Servers[j].Name })
	return b, nil
}

func parseServers(raw interface{}) []Server {
	doc, ok := raw.(map[string]interface{})
	if !ok {
		return nil
	}
	names := make([]string, 0, len(doc))
	for name := range doc {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]Server, 0, len(names))
	for _, name := range names {
		entry, ok := doc[name].(map[string]interface{})
		if !ok {
			continue
		}
		s := Server{Name: name, Env: map[string]string{}, Transport: TransportStdio}
		switch cmd := entry["command"].(type) {
		case string:
			s.Command = cmd
		case []interface{}:
			parts := toStrings(cmd)
			if len(parts) > 0 {
				s.Command, s.Args = parts[0], parts[1:]
			}
		}
		s.Args = append(s.Args, toStrings(entry["args"])...)
		for _, key := range []string{"env", "environment"} {
			if env, ok := entry[key].(map[string]interface{}); ok {
				for k, v := range env {
					s.Env[k] = fmt.Sprint(v)
				}
			}
		}
		if url, ok := entry["url"].(string); ok && url != "" {
			s.URL = url
			s.Transport = TransportHTTP
		}
		if typ, ok := entry["type"].(string); ok {
			switch typ {
			case "sse":
				s.Transport = TransportSSE
			case "http", "remote":
				s.Transport = TransportHTTP
			case "stdio", "local":
				s.Transport = TransportStdio
			}
		}
		if desc, ok := entry["description"].(string); ok {
			s.Description = desc
		}
		out = append(out, s)
	}
	return out
}

func parseHooks(raw interface{}) []Hook {
	doc, ok := raw.(map[string]interface{})
	if !ok {
		return nil
	}
	events := make([]string, 0, len(doc))
	for event := range doc {
		events = append(events, event)
	}
	sort.Strings(events)
	var out []Hook
	for _, event := range events {
		groups, ok := doc[event].([]interface{})
		if !ok {
			continue
		}
		for _, g := range groups {
			group, ok := g.(map[string]interface{})
			if !ok {
				continue
			}
			matcher, _ := group["matcher"].(string)
			// Claude/Codex/Gemini style: {matcher, hooks: [...]}
			if handlers, ok := group["hooks"].([]interface{}); ok {
				for _, h := range handlers {
					handler, ok := h.(map[string]interface{})
					if !ok {
						continue
					}
					hook := Hook{Event: event, Matcher: matcher}
					hook.Command, _ = handler["command"].(string)
					if timeout, ok := handler["timeout"].(float64); ok {
						hook.Timeout = int(timeout)
					}
					if hook.Command != "" {
						out = append(out, hook)
					}
				}
				continue
			}
			// Cursor style: {command, matcher}
			if command, ok := group["command"].(string); ok && command != "" {
				out = append(out, Hook{Event: event, Matcher: matcher, Command: command})
			}
		}
	}
	return out
}

func toStrings(raw interface{}) []string {
	list, ok := raw.([]interface{})
	if !ok {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		out = append(out, fmt.Sprint(item))
	}
	return out
}

// Render produces native files for harness. Unknown harnesses fall back to
// the generic layout.
func Render(r domain.Resource, harness string) ([]domain.OutputFile, error) {
	b, err := Parse(r)
	if err != nil {
		return nil, err
	}
	switch b.Kind {
	case KindMCP:
		return renderMCP(b, harness)
	case KindHook:
		return renderHooks(b, harness)
	default:
		return renderPlugin(b, r.Manifest.ID, harness)
	}
}

func output(path string, data []byte) domain.OutputFile {
	return domain.OutputFile{Path: path, Data: append([]byte(nil), data...), Mode: 0o644, Managed: true}
}

func renderMCP(b Bundle, harness string) ([]domain.OutputFile, error) {
	switch harness {
	case "claude":
		return jsonOutput(".mcp.json", map[string]interface{}{"mcpServers": claudeServers(b.Servers)})
	case "cursor":
		return jsonOutput(".cursor/mcp.json", map[string]interface{}{"mcpServers": plainServers(b.Servers)})
	case "gemini":
		return jsonOutput(".gemini/settings.json", map[string]interface{}{"mcpServers": plainServers(b.Servers)})
	case "codex":
		return []domain.OutputFile{output(".codex/config.toml", []byte(codexMCP(b.Servers)))}, nil
	case "opencode":
		return jsonOutput("opencode.json", map[string]interface{}{"mcp": opencodeServers(b.Servers)})
	default:
		// generic: the mcpServers shape read by Claude Code, Cursor, VS Code,
		// Copilot, Kiro and others, written to every common location.
		servers := plainServers(b.Servers)
		files := []domain.OutputFile{}
		for _, path := range []string{".mcp.json", ".cursor/mcp.json", ".gemini/settings.json"} {
			f, err := jsonOutput(path, map[string]interface{}{"mcpServers": servers})
			if err != nil {
				return nil, err
			}
			files = append(files, f...)
		}
		return files, nil
	}
}

func jsonOutput(path string, doc interface{}) ([]domain.OutputFile, error) {
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return []domain.OutputFile{output(path, append(data, '\n'))}, nil
}

func serverDoc(s Server) map[string]interface{} {
	doc := map[string]interface{}{}
	if s.Description != "" {
		doc["description"] = s.Description
	}
	if s.URL != "" {
		doc["url"] = s.URL
		return doc
	}
	doc["command"] = s.Command
	if len(s.Args) > 0 {
		doc["args"] = s.Args
	}
	if len(s.Env) > 0 {
		doc["env"] = s.Env
	}
	return doc
}

func plainServers(servers []Server) map[string]interface{} {
	out := map[string]interface{}{}
	for _, s := range servers {
		out[s.Name] = serverDoc(s)
	}
	return out
}

func claudeServers(servers []Server) map[string]interface{} {
	out := map[string]interface{}{}
	for _, s := range servers {
		doc := serverDoc(s)
		if s.URL != "" {
			if s.Transport == TransportSSE {
				doc["type"] = "sse"
			} else {
				doc["type"] = "http"
			}
		}
		out[s.Name] = doc
	}
	return out
}

func opencodeServers(servers []Server) map[string]interface{} {
	out := map[string]interface{}{}
	for _, s := range servers {
		if s.URL != "" {
			typ := "remote"
			doc := map[string]interface{}{"type": typ, "url": s.URL, "enabled": true}
			if s.Description != "" {
				doc["description"] = s.Description
			}
			out[s.Name] = doc
			continue
		}
		command := append([]string{s.Command}, s.Args...)
		doc := map[string]interface{}{"type": "local", "command": command, "enabled": true}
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

func codexMCP(servers []Server) string {
	var b strings.Builder
	for _, s := range servers {
		fmt.Fprintf(&b, "[mcp_servers.%s]\n", tomlKey(s.Name))
		if s.URL != "" {
			fmt.Fprintf(&b, "url = %s\n", strconv.Quote(s.URL))
		} else {
			fmt.Fprintf(&b, "command = %s\n", strconv.Quote(s.Command))
			if len(s.Args) > 0 {
				quoted := make([]string, len(s.Args))
				for i, arg := range s.Args {
					quoted[i] = strconv.Quote(arg)
				}
				fmt.Fprintf(&b, "args = [%s]\n", strings.Join(quoted, ", "))
			}
		}
		keys := make([]string, 0, len(s.Env))
		for k := range s.Env {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(&b, "\n[mcp_servers.%s.env]\n%s = %s\n", tomlKey(s.Name), tomlKey(k), strconv.Quote(s.Env[k]))
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

func tomlKey(s string) string {
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return strconv.Quote(s)
		}
	}
	return s
}

// Cursor and Gemini name lifecycle events differently from Claude. Only
// documented equivalents are mapped; unknown events keep their name.
var cursorEvents = map[string]string{
	"PreToolUse":         "preToolUse",
	"PostToolUse":        "postToolUse",
	"PostToolUseFailure": "postToolUseFailure",
	"UserPromptSubmit":   "beforeSubmitPrompt",
	"Stop":               "stop",
	"SubagentStop":       "subagentStop",
	"SessionStart":       "sessionStart",
	"SessionEnd":         "sessionEnd",
	"PreCompact":         "preCompact",
}

var geminiEvents = map[string]string{
	"PreToolUse":         "BeforeTool",
	"PostToolUse":        "AfterTool",
	"PostToolUseFailure": "AfterTool",
	"UserPromptSubmit":   "BeforeAgent",
	"Stop":               "AfterAgent",
	"SubagentStop":       "AfterAgent",
	"SessionStart":       "SessionStart",
	"SessionEnd":         "SessionEnd",
	"Notification":       "Notification",
	"PreCompact":         "PreCompress",
}

func mapEvent(event string, table map[string]string) string {
	if mapped, ok := table[event]; ok {
		return mapped
	}
	return event
}

func renderHooks(b Bundle, harness string) ([]domain.OutputFile, error) {
	switch harness {
	case "cursor":
		groups := map[string][]interface{}{}
		for _, h := range b.Hooks {
			groups[mapEvent(h.Event, cursorEvents)] = append(groups[mapEvent(h.Event, cursorEvents)], map[string]interface{}{
				"command": h.Command, "matcher": h.Matcher,
			})
		}
		return jsonOutput(".cursor/hooks.json", map[string]interface{}{"version": 1, "hooks": groups})
	case "gemini":
		return jsonOutput(".gemini/settings.json", map[string]interface{}{"hooks": geminiHooks(b.Hooks)})
	case "codex":
		return jsonOutput(".codex/hooks.json", map[string]interface{}{"hooks": claudeHooks(b.Hooks)})
	case "opencode":
		note := "# Hooks in OpenCode\n\nOpenCode does not read hook manifests; hooks run through a plugin.\n" +
			"The canonical hook files are preserved in `.agents/automations/` and a plugin\n" +
			"can be added with `bagent add <plugin-id> --harness opencode`.\n"
		return []domain.OutputFile{output(".opencode/hooks/README.md", []byte(note))}, nil
	case "claude":
		return jsonOutput(".claude/settings.json", map[string]interface{}{"hooks": claudeHooks(b.Hooks)})
	default:
		// generic: the three JSON hook dialects cover the majority of harnesses.
		files := []domain.OutputFile{}
		cursor, err := renderHooks(b, "cursor")
		if err != nil {
			return nil, err
		}
		gemini, err := renderHooks(b, "gemini")
		if err != nil {
			return nil, err
		}
		claude, err := renderHooks(b, "claude")
		if err != nil {
			return nil, err
		}
		files = append(files, claude...)
		files = append(files, cursor...)
		files = append(files, gemini...)
		return files, nil
	}
}

func claudeHooks(hooks []Hook) map[string]interface{} {
	groups := map[string]map[string][]interface{}{}
	for _, h := range hooks {
		if groups[h.Event] == nil {
			groups[h.Event] = map[string][]interface{}{}
		}
		handler := map[string]interface{}{"type": "command", "command": h.Command}
		if h.Timeout > 0 {
			handler["timeout"] = h.Timeout
		}
		groups[h.Event][h.Matcher] = append(groups[h.Event][h.Matcher], handler)
	}
	out := map[string]interface{}{}
	for event, matchers := range groups {
		keys := make([]string, 0, len(matchers))
		for k := range matchers {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		list := []interface{}{}
		for _, k := range keys {
			group := map[string]interface{}{"hooks": matchers[k]}
			if k != "" {
				group["matcher"] = k
			}
			list = append(list, group)
		}
		out[event] = list
	}
	return out
}

func geminiHooks(hooks []Hook) map[string]interface{} {
	groups := map[string]map[string][]interface{}{}
	for _, h := range hooks {
		event := mapEvent(h.Event, geminiEvents)
		if groups[event] == nil {
			groups[event] = map[string][]interface{}{}
		}
		handler := map[string]interface{}{
			"name": h.Event, "type": "command", "command": h.Command,
		}
		if h.Timeout > 0 {
			handler["timeout"] = h.Timeout * 1000
		}
		groups[event][h.Matcher] = append(groups[event][h.Matcher], handler)
	}
	out := map[string]interface{}{}
	for event, matchers := range groups {
		list := []interface{}{}
		for matcher, handlers := range matchers {
			group := map[string]interface{}{"hooks": handlers}
			if matcher != "" {
				group["matcher"] = matcher
			}
			list = append(list, group)
		}
		out[event] = list
	}
	return out
}

func renderPlugin(b Bundle, id, harness string) ([]domain.OutputFile, error) {
	names := make([]string, 0, len(b.Extra))
	for name := range b.Extra {
		names = append(names, name)
	}
	sort.Strings(names)
	var files []domain.OutputFile
	for _, name := range names {
		ext := strings.ToLower(name[strings.LastIndex(name, ".")+1:])
		switch {
		case harness == "opencode" && (ext == "ts" || ext == "js"):
			files = append(files, output(".opencode/plugins/"+name, b.Extra[name]))
		case ext == "md":
			files = append(files, output(".agents/automations/"+id+"/"+name, b.Extra[name]))
		}
	}
	if len(files) == 0 {
		note := fmt.Sprintf("# %s\n\nThis automation is harness-specific and was preserved in the catalog.\n"+
			"No native representation exists for %s.\n", id, harness)
		files = append(files, output(".agents/automations/"+id+"/README.md", []byte(note)))
	}
	return files, nil
}
