package bulk

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/discovery"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/meta"
)

var excludedFiles = map[string]bool{
	"auth.json": true, "settings.json": true, "models-store.json": true,
	"service.json": true, "cli.json": true, "ecc-install-state.json": true,
	"package-lock.json": true, "bun.lock": true, "package.json": true,
	"tsconfig.json": true,
}

func excludedFile(name string) bool {
	if excludedFiles[name] {
		return true
	}
	if strings.HasPrefix(name, ".") {
		return name != ".env.example"
	}
	return strings.HasSuffix(name, ".lock") || strings.HasSuffix(name, ".pyc") || name == ".DS_Store"
}

func excludedDir(name string) bool { return discovery.SkipDir(name) || name == "hooks" }

func scanSource(src Source, only map[domain.ResourceType]bool, paths []string) ([]entry, error) {
	info, err := os.Stat(src.Root)
	if err != nil {
		return nil, fmt.Errorf("source %s: %w", src.Name, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("source %s: %s is not a directory", src.Name, src.Root)
	}
	want := func(t domain.ResourceType) bool { return only == nil || only[t] }
	allowed := func(dir string) bool {
		if len(paths) == 0 {
			return true
		}
		for _, p := range paths {
			if p == dir || strings.HasPrefix(dir, p+"/") || strings.HasPrefix(p, dir+"/") {
				return true
			}
		}
		return false
	}
	var out []entry
	add := func(e entry) { out = append(out, e) }

	if want(domain.TypeSkill) && allowed(discovery.SkillsDir) {
		dirs, err := os.ReadDir(filepath.Join(src.Root, discovery.SkillsDir))
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		for _, d := range dirs {
			if !d.IsDir() || excludedDir(d.Name()) || !allowed(discovery.SkillsDir+"/"+d.Name()) {
				continue
			}
			dir := filepath.Join(src.Root, discovery.SkillsDir, d.Name())
			body := primaryMarkdown(dir)
			if body == "" {
				continue
			}
			meta, _ := readMeta(filepath.Join(dir, body))
			add(newEntry(src, dir, true, domain.TypeSkill, d.Name(), body, meta))
		}
	}
	for _, kind := range []struct {
		dir string
		typ domain.ResourceType
	}{
		{discovery.AgentsDir, domain.TypeAgent},
		{discovery.CommandsDir, domain.TypeCommand},
		{discovery.InstructionsDir, domain.TypeRule},
	} {
		if !want(kind.typ) || !allowed(kind.dir) {
			continue
		}
		files, err := markdownFiles(filepath.Join(src.Root, kind.dir))
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			meta, _ := readMeta(f)
			id := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			add(newEntry(src, f, false, kind.typ, id, filepath.Base(f), meta))
		}
	}
	// prompts/ is the legacy command form; only scan it when the source has no
	// commands/ directory (otherwise both copies would collide and one renamed).
	if want(domain.TypeCommand) && allowed(discovery.PromptsDir) && !exists(filepath.Join(src.Root, discovery.CommandsDir)) {
		files, err := markdownFiles(filepath.Join(src.Root, discovery.PromptsDir))
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			meta, _ := readMeta(f)
			id := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			add(newEntry(src, f, false, domain.TypeCommand, id, filepath.Base(f), meta))
		}
	}

	if want(domain.TypeAgent) && allowed(discovery.PromptsDir) {
		files, err := filesWithExt(filepath.Join(src.Root, discovery.PromptsDir, discovery.AgentsDir), ".txt")
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			id := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			add(newEntry(src, f, false, domain.TypeAgent, id, filepath.Base(f), nil))
		}
	}
	if want(domain.TypeRule) && allowed(discovery.RulesDir) {
		groups, err := os.ReadDir(filepath.Join(src.Root, discovery.RulesDir))
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		for _, g := range groups {
			if !g.IsDir() {
				continue
			}
			files, err := markdownFiles(filepath.Join(src.Root, discovery.RulesDir, g.Name()))
			if err != nil {
				return nil, err
			}
			for _, f := range files {
				meta, _ := readMeta(f)
				id := g.Name() + "-" + strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
				e := newEntry(src, f, false, domain.TypeRule, id, filepath.Base(f), meta)
				e.categoryFix = "rules/" + g.Name()
				add(e)
			}
		}
		files, err := markdownFiles(filepath.Join(src.Root, discovery.RulesDir))
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			meta, _ := readMeta(f)
			id := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			e := newEntry(src, f, false, domain.TypeRule, id, filepath.Base(f), meta)
			e.categoryFix = "rules"
			add(e)
		}
	}
	if want(domain.TypeRule) && allowed(discovery.ContextsDir) {
		files, err := markdownFiles(filepath.Join(src.Root, discovery.ContextsDir))
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			meta, _ := readMeta(f)
			id := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			e := newEntry(src, f, false, domain.TypeRule, id, filepath.Base(f), meta)
			e.categoryFix = "contexts"
			add(e)
		}
	}
	if want(domain.TypeWorkflow) && allowed(discovery.WorkflowsDir) {
		files, err := filesWithExt(filepath.Join(src.Root, discovery.WorkflowsDir), ".js")
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			id := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			e := newEntry(src, f, false, domain.TypeWorkflow, id, filepath.Base(f), nil)
			e.categoryFix = "workflows"
			e.keepName = true
			add(e)
		}
	}
	if want(domain.TypeAutomation) && allowed(discovery.MCPConfigsDir) {
		files, err := filesWithExt(filepath.Join(src.Root, discovery.MCPConfigsDir), ".json")
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			id := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			e := newEntry(src, f, false, domain.TypeAutomation, id, filepath.Base(f), nil)
			e.categoryFix = "mcp"
			e.keepName = true
			add(e)
		}
	}
	if want(domain.TypeRule) && allowed(discovery.AgentsMDFile) && exists(filepath.Join(src.Root, discovery.AgentsMDFile)) {
		f := filepath.Join(src.Root, discovery.AgentsMDFile)
		fields, _ := readMeta(f)
		add(newEntry(src, f, false, domain.TypeRule, src.Name+"-agents-md", discovery.AgentsMDFile, fields))
	}
	if want(domain.TypeAutomation) {
		for _, dir := range []string{discovery.HooksDir, discovery.PluginsDir} {
			if !allowed(dir) {
				continue
			}
			path := filepath.Join(src.Root, dir)
			if !exists(path) {
				continue
			}
			add(entry{sourceName: src.Name, root: src.Root, path: path, isDir: true, typ: domain.TypeAutomation, rawID: dir})
		}
	}
	if want(domain.TypeWorkflow) && allowed(discovery.WorkflowGuide) && exists(filepath.Join(src.Root, discovery.WorkflowGuide)) {
		f := filepath.Join(src.Root, discovery.WorkflowGuide)
		fields, _ := readMeta(f)
		add(newEntry(src, f, false, domain.TypeWorkflow, src.Name+"-workflow", discovery.WorkflowGuide, fields))
	}
	return out, nil
}

func newEntry(src Source, path string, isDir bool, typ domain.ResourceType, rawID, body string, meta map[string]interface{}) entry {
	e := entry{
		sourceName: src.Name, root: src.Root, path: path, isDir: isDir,
		typ: typ, rawID: rawID, bodyName: body,
		url:         src.URL,
		revision:    src.Revision,
		description: metaString(meta, "description"),
		name:        metaString(meta, "name"),
		tags:        metaStrings(meta, "tags"),
	}
	if e.rawID == "" {
		e.rawID = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	return e
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func markdownFiles(dir string) ([]string, error) { return filesWithExt(dir, ".md") }

func filesWithExt(dir, ext string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, d := range entries {
		if d.IsDir() || excludedFile(d.Name()) || filepath.Ext(d.Name()) != ext {
			continue
		}
		out = append(out, filepath.Join(dir, d.Name()))
	}
	sort.Strings(out)
	return out, nil
}

func primaryMarkdown(dir string) string {
	if exists(filepath.Join(dir, "SKILL.md")) {
		return "SKILL.md"
	}
	files, err := markdownFiles(dir)
	if err != nil || len(files) == 0 {
		return ""
	}
	return filepath.Base(files[0])
}

func readMeta(path string) (map[string]interface{}, string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, ""
	}
	return meta.SplitLenient(data)
}

func metaString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		return strings.TrimSpace(fmt.Sprint(v))
	}
	return ""
}

func metaStrings(m map[string]interface{}, key string) []string {
	v, ok := m[key]
	if !ok {
		return nil
	}
	var out []string
	switch t := v.(type) {
	case []interface{}:
		for _, item := range t {
			out = append(out, strings.TrimSpace(fmt.Sprint(item)))
		}
	case []string:
		out = append(out, t...)
	case string:
		for _, part := range strings.Split(t, ",") {
			out = append(out, strings.TrimSpace(part))
		}
	}
	return out
}
