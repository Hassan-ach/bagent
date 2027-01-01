package bulk

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/meta"
)

type rule struct {
	category string
	re       *regexp.Regexp
}

var categoryRules = []rule{
	{"languages/go", regexp.MustCompile(`(?i)\b(golang|go)\b|gorm|gin-gonic`)},
	{"languages/rust", regexp.MustCompile(`(?i)\brust\b|tokio|cargo`)},
	{"languages/java", regexp.MustCompile(`(?i)\bjava\b|spring|jpa|hibernate|quarkus|maven|gradle|mybatis`)},
	{"languages/kotlin", regexp.MustCompile(`(?i)kotlin|android|jetpack`)},
	{"languages/swift", regexp.MustCompile(`(?i)\bswift\b|swiftui|xcode|foundationmodels`)},
	{"languages/typescript", regexp.MustCompile(`(?i)typescript|javascript|\breact\b|\bvue\b|next\.?js|nuxt|\bnode\b|angular|vite|frontend|jsx|tsx`)},
	{"languages/python", regexp.MustCompile(`(?i)python|django|fastapi|\bflask\b|pandas|pytest`)},
	{"languages/csharp", regexp.MustCompile(`(?i)c#|csharp|\.net\b|dotnet|asp\.net|\bfsharp\b|\bf#\b`)},
	{"languages/dart", regexp.MustCompile(`(?i)flutter|\bdart\b`)},
	{"languages/php", regexp.MustCompile(`(?i)\bphp\b|laravel`)},
	{"languages/ruby", regexp.MustCompile(`(?i)\bruby\b|rails`)},
	{"languages/cpp", regexp.MustCompile(`(?i)c\+\+|cpp|cmake`)},
	{"testing", regexp.MustCompile(`(?i)\btest(s|ing)?\b|\btdd\b|\be2e\b|playwright|coverage|jest|vitest|regression`)},
	{"security", regexp.MustCompile(`(?i)security|auth\b|owasp|vulnerab|threat|hipaa|compliance|encrypt|secret`)},
	{"ai-llm", regexp.MustCompile(`(?i)\bllm\b|\brag\b|prompt|\bagent(s|ic)?\b|eval|machine-learning|\bml\b|pytorch|embedding|vector|openai|anthropic|\bmcp\b`)},
	{"devops", regexp.MustCompile(`(?i)docker|kubernetes|k8s|terraform|ci-?cd|deploy|observability|grafana|prometheus|pipeline|github-actions`)},
	{"databases", regexp.MustCompile(`(?i)database|postgres|mysql|redis|mongo|clickhouse|\bsql\b|prisma|supabase`)},
	{"code-review", regexp.MustCompile(`(?i)review|audit`)},
	{"planning", regexp.MustCompile(`(?i)plan(ning)?|spec(ification)?|\bprd\b|requirement|estimat|brainstorm`)},
	{"engineering", regexp.MustCompile(`(?i)architecture|architect|clean-code|design-pattern|refactor|performance|code-quality|standards|engineering|simplif`)},
	{"general/git", regexp.MustCompile(`(?i)\bgit\b|commit|changelog|branch`)},
	{"general/documentation", regexp.MustCompile(`(?i)\bdocs?\b|documentation|readme|writing|markdown`)},
	{"general/debugging", regexp.MustCompile(`(?i)debug|troubleshoot|diagnos`)},
	{"general/research", regexp.MustCompile(`(?i)research|search|lookup`)},
}

func classify(id, description string, tags []string) string {
	tagText := strings.Join(tags, " ")
	best, bestScore := "engineering", 0
	for _, r := range categoryRules {
		score := 0
		if r.re.MatchString(id) {
			score += 3
		}
		if r.re.MatchString(tagText) {
			score += 2
		}
		if r.re.MatchString(description) {
			score++
		}
		if score > bestScore {
			best, bestScore = r.category, score
		}
	}
	if bestScore < 2 {
		return "engineering"
	}
	return best
}

func displayName(e entry) string {
	if e.name != "" {
		return e.name
	}
	return meta.Humanize(e.id)
}

func description(e entry) string {
	if e.description != "" {
		return e.description
	}
	return fmt.Sprintf("Imported %s from %s", e.typ, e.sourceName)
}

func tags(e entry) []string {
	seen := map[string]bool{}
	out := []string{}
	add := func(v string) {
		v = strings.TrimSpace(strings.ToLower(v))
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	for _, t := range e.tags {
		add(t)
	}
	add(string(e.typ))
	add(e.sourceName)
	for _, part := range strings.Split(e.category, "/") {
		add(part)
	}
	sort.Strings(out)
	return out
}

func compatibility(e entry) domain.Compatibility {
	h := domain.HarnessCapability{Name: e.sourceName, Strategy: domain.StrategyDegraded, Features: []domain.Feature{domain.FeatureFrontmatter}}
	if e.typ == domain.TypeAutomation {
		return domain.Compatibility{Harnesses: []domain.HarnessCapability{{
			Name: e.sourceName, Strategy: domain.StrategyNative, Features: []domain.Feature{domain.FeatureHooks},
		}}}
	}
	switch e.sourceName {
	case "opencode":
		h = domain.HarnessCapability{Name: "opencode", Strategy: domain.StrategyNative, Features: []domain.Feature{domain.FeatureFrontmatter, domain.FeatureTools, domain.FeaturePermissions}}
	case "agents":
		h = domain.HarnessCapability{Name: "agentsmd", Strategy: domain.StrategyDegraded, Features: []domain.Feature{domain.FeatureFrontmatter}}
	}
	return domain.Compatibility{Harnesses: []domain.HarnessCapability{h}}
}

func language(category string) (string, bool) {
	parts := strings.Split(category, "/")
	if len(parts) == 2 && parts[0] == "languages" {
		return parts[1], true
	}
	return "", false
}
