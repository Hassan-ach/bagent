package adapters

import "github.com/Hassan-ach/bagent/internal/domain"

// LayoutOf returns an adapter's declared harness layout. Adapters that have
// not adopted the layout model fall back to their capability list, treated as
// config-form placements, so callers never need a nil check.
func LayoutOf(a domain.Adapter) domain.Layout {
	if la, ok := a.(domain.LayoutAdapter); ok {
		return la.Layout()
	}
	l := domain.Layout{Harness: a.Name()}
	for _, t := range a.Capabilities().Types {
		l.Placements = append(l.Placements, domain.Placement{
			Type: t, Form: domain.FormConfig, Strategy: domain.StrategyNative,
		})
	}
	return l
}

// IsEntrypoint reports whether name is an adapter that owns an instructions
// entrypoint such as AGENTS.md.
func (r *Registry) IsEntrypoint(name string) bool {
	a, err := r.Get(name)
	if err != nil {
		return false
	}
	l := LayoutOf(a)
	for _, p := range l.Placements {
		if p.Form == domain.FormInstructions {
			return true
		}
	}
	return false
}

// HasEntrypoint reports whether any of names is an instructions entrypoint.
func (r *Registry) HasEntrypoint(names []string) bool {
	for _, n := range names {
		if r.IsEntrypoint(n) {
			return true
		}
	}
	return false
}

// EntrypointNames returns the sorted names of adapters that render an
// instructions entrypoint.
func (r *Registry) EntrypointNames() []string {
	var out []string
	for _, name := range r.Names() {
		if r.IsEntrypoint(name) {
			out = append(out, name)
		}
	}
	return out
}

// DefaultEntrypoint returns the entrypoint adapter to add by default. It
// prefers "agentsmd", the canonical routing document, and otherwise takes the
// first registered entrypoint.
func (r *Registry) DefaultEntrypoint() string {
	if _, err := r.Get("agentsmd"); err == nil {
		return "agentsmd"
	}
	if names := r.EntrypointNames(); len(names) > 0 {
		return names[0]
	}
	return ""
}

// SubsumedBy drops entrypoint adapters that another selected entrypoint
// declares it replaces (for example generic subsumes agentsmd). The surviving
// adapter is the one with the longest Subsumes chain.
func (r *Registry) SubsumedBy(harnesses []string) []string {
	selected := map[string]bool{}
	for _, h := range harnesses {
		selected[h] = true
	}
	drop := map[string]bool{}
	for _, h := range harnesses {
		a, err := r.Get(h)
		if err != nil {
			continue
		}
		l := LayoutOf(a)
		for _, s := range l.Subsumes {
			if selected[s] {
				drop[s] = true
			}
		}
	}
	out := make([]string, 0, len(harnesses))
	for _, h := range harnesses {
		if !drop[h] {
			out = append(out, h)
		}
	}
	return out
}

// WithoutEntrypoints removes every instructions-entrypoint adapter.
func (r *Registry) WithoutEntrypoints(harnesses []string) []string {
	out := make([]string, 0, len(harnesses))
	for _, h := range harnesses {
		if !r.IsEntrypoint(h) {
			out = append(out, h)
		}
	}
	return out
}

// Unique returns values with duplicates removed, preserving order.
func Unique(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
