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

type Capabilities struct {
	Types    []ResourceType
	Features []Feature
}

func (c Capabilities) Supports(t ResourceType) bool {
	for _, v := range c.Types {
		if v == t {
			return true
		}
	}
	return false
}

func (c Capabilities) SupportsFeature(f Feature) bool {
	for _, v := range c.Features {
		if v == f {
			return true
		}
	}
	return false
}

type RenderConfig struct {
	ProjectRoot string
	Strict      bool
}

type OutputFile struct {
	Path    string
	Data    []byte
	Mode    fs.FileMode
	Managed bool
}

type BatchAdapter interface {
	Adapter
	RenderAll(ctx context.Context, resources []Resource, cfg RenderConfig) ([]OutputFile, error)
}

type Form string

const (
	FormDir Form = "dir"

	FormFile Form = "file"

	FormConfig Form = "config"

	FormInstructions Form = "instructions"

	FormUnsupported Form = "unsupported"
)

type Placement struct {
	Type      ResourceType
	Form      Form
	Dir       string
	File      string
	Ext       string
	ConfigKey string
	Strategy  SupportStrategy
	Note      string
}

type Layout struct {
	Harness      string
	ConfigFile   string
	Instructions []string
	Placements   []Placement
}

func (l Layout) For(t ResourceType) (Placement, bool) {
	for _, p := range l.Placements {
		if p.Type == t {
			return p, true
		}
	}
	return Placement{}, false
}

func (l Layout) Supports(t ResourceType) bool {
	p, ok := l.For(t)
	return ok && p.Form != FormUnsupported && p.Strategy != StrategyUnsupported
}

func (l Layout) ReadsInstructions() bool { return len(l.Instructions) > 0 }

type LayoutAdapter interface {
	Adapter
	Layout() Layout
}

type AutomationAdapter interface {
	Adapter
	RenderAutomation(ctx context.Context, r Resource, cfg RenderConfig) ([]OutputFile, error)
}
