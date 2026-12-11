// Package app is the composition root that wires catalog, resolver,
// installer, adapters and lifecycle manager together.
package app

import (
	"github.com/Hassan-ach/bagent/internal/adapters"
	"github.com/Hassan-ach/bagent/internal/catalog"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/installer"
	"github.com/Hassan-ach/bagent/internal/lifecycle"
	"github.com/Hassan-ach/bagent/internal/logging"
	"github.com/Hassan-ach/bagent/internal/resolver"
)

// App holds the wired components for one project.
type App struct {
	Root       string
	Catalog    domain.Catalog
	CatalogDir string
	Registry   *adapters.Registry
	Resolver   domain.Resolver
	Installer  *installer.Installer
	Lifecycle  *lifecycle.Manager
	Harnesses  []string
	// AgentsOnly limits install rendering to .agents/ + AGENTS.md.
	AgentsOnly bool
	// Log is the structured logger for this app. It is never nil.
	Log logging.Logger
}

// New wires an App for root using the catalog at catalogDir.
func New(root, catalogDir string, adapterList ...domain.Adapter) (*App, error) {
	c, err := catalog.NewFS(catalogDir)
	if err != nil {
		return nil, err
	}
	a, err := NewWithCatalog(root, c, adapterList...)
	if err != nil {
		return nil, err
	}
	a.CatalogDir = catalogDir
	return a, nil
}

// NewWithCatalog wires an App around an explicit catalog source. Commands
// that only install resources do not need a catalog directory on disk.
func NewWithCatalog(root string, c domain.Catalog, adapterList ...domain.Adapter) (*App, error) {
	reg, err := adapters.NewRegistry(adapterList...)
	if err != nil {
		return nil, err
	}
	inst := installer.New(c, root, reg)
	life := lifecycle.New(c, inst, root)
	life.SetAdapters(reg.Names())
	return &App{
		Root: root, Catalog: c, Registry: reg,
		Resolver: resolver.New(), Installer: inst, Lifecycle: life,
		Harnesses: reg.Names(), Log: logging.Noop,
	}, nil
}

// SetLogger sets the structured logger on the app and its sub-components.
func (a *App) SetLogger(l logging.Logger) {
	a.Log = l
	a.Installer.SetLogger(l)
	a.Lifecycle.SetLogger(l)
}

// SetHarnesses limits which adapters render during installation.
func (a *App) SetHarnesses(names []string) {
	a.Harnesses = append([]string(nil), names...)
	a.Installer.SetHarnesses(a.Harnesses)
}
