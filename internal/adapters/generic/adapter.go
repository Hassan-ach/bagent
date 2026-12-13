// Package generic renders the universal AGENTS.md entrypoint plus automation
// formats understood by most harnesses. It subsumes the agentsmd adapter.
package generic

import (
	"context"

	"github.com/Hassan-ach/bagent/internal/adapters/agentsmd"
	"github.com/Hassan-ach/bagent/internal/domain"
)

// Adapter delegates markdown rendering to agentsmd and declares a portable
// automation layout.
type Adapter struct{ inner *agentsmd.Adapter }

var (
	_ domain.Adapter       = (*Adapter)(nil)
	_ domain.BatchAdapter  = (*Adapter)(nil)
	_ domain.LayoutAdapter = (*Adapter)(nil)
)

func New() *Adapter { return &Adapter{inner: agentsmd.New()} }

func (a *Adapter) Name() string { return "generic" }

func (a *Adapter) Capabilities() domain.Capabilities { return a.inner.Capabilities() }

func (a *Adapter) Render(ctx context.Context, r domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	return a.inner.Render(ctx, r, cfg)
}

func (a *Adapter) RenderAll(ctx context.Context, resources []domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	return a.inner.RenderAll(ctx, resources, cfg)
}

// Layout mirrors agentsmd but targets the portable automation shapes and
// declares that it replaces agentsmd.
func (a *Adapter) Layout() domain.Layout {
	l := a.inner.Layout()
	l.Harness = a.Name()
	l.Subsumes = []string{"agentsmd"}
	l.ConfigFile = ""
	for i := range l.Placements {
		if l.Placements[i].Type == domain.TypeAutomation {
			l.Placements[i] = domain.Placement{
				Type: domain.TypeAutomation, Form: domain.FormConfig,
				ConfigKey: "mcpServers", Strategy: domain.StrategyNative,
			}
		}
	}
	return l
}
