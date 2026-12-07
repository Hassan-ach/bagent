// Package app is the composition root that wires catalog, resolver,
// installer, adapters and lifecycle manager together.
package app

import (
	"fmt"
	"sort"

	"github.com/Hassan-ach/bagent/internal/catalog"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/installer"
	"github.com/Hassan-ach/bagent/internal/lifecycle"
	"github.com/Hassan-ach/bagent/internal/resolver"
)

// Registry is a small in-process adapter registry.
type Registry struct {
	adapters map[string]domain.Adapter
}

// NewRegistry builds a registry from adapters.
func NewRegistry(adapters ...domain.Adapter) (*Registry, error) {
	r := &Registry{adapters: map[string]domain.Adapter{}}
	for _, a := range adapters {
		if a == nil {
			return nil, fmt.Errorf("nil adapter")
		}
		if _, exists := r.adapters[a.Name()]; exists {
			return nil, fmt.Errorf("duplicate adapter %s", a.Name())
		}
		r.adapters[a.Name()] = a
	}
	return r, nil
}

// Names returns registered adapter names sorted alphabetically.
func (r *Registry) Names() []string {
	out := make([]string, 0, len(r.adapters))
	for name := range r.adapters {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// Get returns an adapter by name.
func (r *Registry) Get(name string) (domain.Adapter, error) {
	a, ok := r.adapters[name]
	if !ok {
		return nil, fmt.Errorf("%w: adapter %s", domain.ErrNotFound, name)
	}
	return a, nil
}

// App holds the wired components for one project.
type App struct {
	Root       string
	Catalog    domain.Catalog
	CatalogDir string
	Registry   *Registry
	Resolver   domain.Resolver
	Installer  *installer.Installer
	Lifecycle  *lifecycle.Manager
	Harnesses  []string
	// AgentsOnly limits install rendering to .agents/ + AGENTS.md.
	AgentsOnly bool
}

// New wires an App for root using the catalog at catalogDir.
func New(root, catalogDir string, adapters ...domain.Adapter) (*App, error) {
	c, err := catalog.NewFS(catalogDir)
	if err != nil {
		return nil, err
	}
	a, err := NewWithCatalog(root, c, adapters...)
	if err != nil {
		return nil, err
	}
	a.CatalogDir = catalogDir
	return a, nil
}

// NewWithCatalog wires an App around an explicit catalog source. Commands
// that only install resources do not need a catalog directory on disk.
func NewWithCatalog(root string, c domain.Catalog, adapters ...domain.Adapter) (*App, error) {
	reg, err := NewRegistry(adapters...)
	if err != nil {
		return nil, err
	}
	inst := installer.New(c, root, adapters...)
	life := lifecycle.New(c, inst, root)
	life.SetAdapters(reg.Names())
	return &App{
		Root: root, Catalog: c, Registry: reg,
		Resolver: resolver.New(), Installer: inst, Lifecycle: life,
		Harnesses: reg.Names(),
	}, nil
}

// SetHarnesses limits which adapters render during installation.
func (a *App) SetHarnesses(names []string) {
	a.Harnesses = append([]string(nil), names...)
	a.Installer.SetHarnesses(a.Harnesses)
}
