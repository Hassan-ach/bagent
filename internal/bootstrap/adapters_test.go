package bootstrap

import (
	"testing"

	"github.com/Hassan-ach/bagent/internal/adapters"
)

func TestAdaptersHaveLayouts(t *testing.T) {
	list := Adapters()
	if len(list) == 0 {
		t.Fatal("no adapters registered")
	}
	seen := map[string]bool{}
	for _, a := range list {
		if seen[a.Name()] {
			t.Fatalf("duplicate adapter %q", a.Name())
		}
		seen[a.Name()] = true
		l := adapters.LayoutOf(a)
		if l.Harness != a.Name() {
			t.Errorf("%s layout harness = %q", a.Name(), l.Harness)
		}
		if len(l.Placements) == 0 {
			t.Errorf("%s layout has no placements", a.Name())
		}
	}
	for _, want := range []string{"agentsmd", "opencode", "claude", "codex", "cursor", "gemini"} {
		if !seen[want] {
			t.Errorf("missing adapter %q", want)
		}
	}
}
