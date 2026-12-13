package domain

import (
	"context"
	"io/fs"
)

// Adapter renders canonical resources into a harness-native representation.
// Adapters are one-way: they never modify the canonical resource.
type Adapter interface {
	Name() string
	Capabilities() Capabilities
	Render(ctx context.Context, r Resource, cfg RenderConfig) ([]OutputFile, error)
}

// Capabilities declares what an adapter can render.
type Capabilities struct {
	Types    []ResourceType
	Features []Feature
}

// Supports reports whether the adapter can render t.
func (c Capabilities) Supports(t ResourceType) bool {
	for _, v := range c.Types {
		if v == t {
			return true
		}
	}
	return false
}

// SupportsFeature reports whether the adapter can render f.
func (c Capabilities) SupportsFeature(f Feature) bool {
	for _, v := range c.Features {
		if v == f {
			return true
		}
	}
	return false
}

// RenderConfig carries the project root and strictness flag.
type RenderConfig struct {
	ProjectRoot string
	Strict      bool
}

// OutputFile is a generated file to be written relative to the project root.
type OutputFile struct {
	Path    string
	Data    []byte
	Mode    fs.FileMode
	Managed bool
}

// BatchAdapter can render many resources into one file set at once. The
// installer prefers RenderAll over repeated Render calls when an adapter
// implements it, which lets AGENTS.md be a single routing document instead of
// concatenated fragments.
type BatchAdapter interface {
	Adapter
	RenderAll(ctx context.Context, resources []Resource, cfg RenderConfig) ([]OutputFile, error)
}

// Form is how a harness discovers one resource type on disk.
type Form string

const (
	// FormDir is <Dir>/<id>/<File>, e.g. .opencode/skills/review/SKILL.md.
	FormDir Form = "dir"
	// FormFile is <Dir>/<id>.<ext>, e.g. .opencode/agents/review.md.
	FormFile Form = "file"
	// FormConfig is an entry inside the harness config document, e.g.
	// opencode.json "agents".
	FormConfig Form = "config"
	// FormInstructions is guidance injected into an instructions entrypoint
	// such as AGENTS.md.
	FormInstructions Form = "instructions"
	// FormUnsupported means the harness has no representation for the type.
	FormUnsupported Form = "unsupported"
)

// Placement declares where one harness discovers one resource type. Adapters
// own this knowledge so a harness changing its discovery rules is a change in
// that adapter alone.
type Placement struct {
	Type      ResourceType
	Form      Form
	Dir       string // project-relative directory for dir/file forms
	File      string // primary file name for dir form (e.g. SKILL.md)
	Ext       string // suffix for file form, e.g. ".md" or ".mdc"
	ConfigKey string // config document key for config form
	Strategy  SupportStrategy
	Note      string
}

// Layout is a harness's discovery map: which entrypoints it reads and where it
// finds each resource type.
type Layout struct {
	Harness      string
	ConfigFile   string   // primary config document, e.g. opencode.json
	Instructions []string // instruction entrypoints the harness reads, e.g. AGENTS.md
	// Subsumes lists harness names this adapter fully replaces, so selecting
	// both is redundant (generic subsumes agentsmd).
	Subsumes   []string
	Placements []Placement
}

// For returns the placement declared for t.
func (l Layout) For(t ResourceType) (Placement, bool) {
	for _, p := range l.Placements {
		if p.Type == t {
			return p, true
		}
	}
	return Placement{}, false
}

// Supports reports whether the harness has a usable representation for t.
func (l Layout) Supports(t ResourceType) bool {
	p, ok := l.For(t)
	return ok && p.Form != FormUnsupported && p.Strategy != StrategyUnsupported
}

// ReadsInstructions reports whether the harness reads an instructions
// entrypoint such as AGENTS.md.
func (l Layout) ReadsInstructions() bool { return len(l.Instructions) > 0 }

// LayoutAdapter is an adapter that publishes its harness discovery layout.
// Adapters should implement it; the installer falls back to capabilities when
// they do not.
type LayoutAdapter interface {
	Adapter
	Layout() Layout
}

// AutomationAdapter renders automation resources (MCP servers, hooks, plugins)
// itself instead of the shared automation renderer. Adapters that own their
// harness config document implement it so every write for that harness stays
// in the adapter.
type AutomationAdapter interface {
	Adapter
	RenderAutomation(ctx context.Context, r Resource, cfg RenderConfig) ([]OutputFile, error)
}
