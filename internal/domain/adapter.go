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
