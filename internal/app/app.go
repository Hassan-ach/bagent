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

type App struct {
	Root       string
	Catalog    domain.Catalog
	CatalogDir string
	Registry   *adapters.Registry
	Resolver   domain.Resolver
	Installer  *installer.Installer
	Lifecycle  *lifecycle.Manager
	Harnesses  []string

	AgentsOnly bool
	// Log is the structured logger for this app. It is never nil.
	Log logging.Logger
}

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

func (a *App) SetLogger(l logging.Logger) {
	a.Log = l
	a.Installer.SetLogger(l)
	a.Lifecycle.SetLogger(l)
}

func (a *App) SetHarnesses(names []string) {
	a.Harnesses = append([]string(nil), names...)
	a.Installer.SetHarnesses(a.Harnesses)
}
