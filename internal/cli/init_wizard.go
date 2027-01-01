package cli

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/Hassan-ach/bagent/internal/app"
	"github.com/Hassan-ach/bagent/internal/detect"
	"github.com/Hassan-ach/bagent/internal/setup"
	"github.com/Hassan-ach/bagent/internal/tui"
	"github.com/spf13/cobra"
)

// initWizard keeps every step, so moving back and forth loses nothing.
type initWizard struct {
	steps []*tui.Selector
	at    int
}

func (w *initWizard) add(title string, items []tui.Item) {
	s := tui.New(title, items)
	s.Back, s.Next = len(w.steps) > 0, true
	w.steps = append(w.steps, s)
}

// run walks the steps from the current one and stops on the last.
func (w *initWizard) run(pick func(*tui.Selector) error) error {
	for i, s := range w.steps {
		s.Hint = fmt.Sprintf("Step %d of %d", i+1, len(w.steps)+1)
	}
	for {
		err := pick(w.steps[w.at])
		switch {
		case errors.Is(err, tui.ErrBack):
			w.at--
		case err != nil:
			return err
		case w.at == len(w.steps)-1:
			return nil
		default:
			w.at++
		}
	}
}

// promptInit asks for whatever the flags left open.
func promptInit(cmd *cobra.Command, a *app.App, w *initWizard, req initRequest, tuiMode bool) (initRequest, error) {
	if !tuiMode && !boolFlag(cmd, "interactive") {
		return req, fmt.Errorf("nothing selected: pass --resource/--profile/--language/--strategy or run in a terminal")
	}
	facets, err := initFacets(cmd, a)
	if err != nil {
		return req, err
	}
	baseline, err := initBaseline(cmd, a)
	if err != nil {
		return req, err
	}
	req.prompted = true
	if tuiMode {
		return w.ask(cmd, a, req, facets, baseline)
	}
	sel, err := setup.Prompt(cmd.InOrStdin(), cmd.OutOrStdout(), facets, baseline, setup.Selection{IncludeBaseline: req.includeBaseline})
	if err != nil {
		return req, err
	}
	req.languages, req.strategies = sel.Languages, sel.Strategies
	req.includeBaseline, req.baseline = sel.IncludeBaseline, sel.BaselineResources
	return req, nil
}

func (w *initWizard) ask(cmd *cobra.Command, a *app.App, req initRequest, facets setup.Facets, baseline setup.Baseline) (initRequest, error) {
	if w.steps == nil {
		w.add("Harnesses to render", harnessItems(a, req.harnesses))
		w.add("Languages you are working with", namedItems(facets.LanguageNames(), nil))
		w.add("Strategies you follow", namedItems(facets.StrategyNames(), nil))
		if req.includeBaseline {
			w.add("Baseline: uncheck anything you do not want", namedItems(baseline.Resources, baseline.Resources))
		}
	}
	in := cmd.InOrStdin().(*os.File)
	err := w.run(func(s *tui.Selector) error {
		_, err := tui.Run(in, cmd.OutOrStdout(), s)
		return err
	})
	if err != nil {
		return req, err
	}
	req.harnesses, req.languages, req.strategies = w.steps[0].Selected(), w.steps[1].Selected(), w.steps[2].Selected()
	req.baseline = []string{}
	if req.includeBaseline {
		req.baseline = w.steps[3].Selected()
	}
	if len(req.harnesses) == 0 {
		req.harnesses = []string{suggestedHarness(a)}
	}
	return req, nil
}

// harnessItems lists the harnesses on this computer first and says which ones
// are not installed.
func harnessItems(a *app.App, selected []string) []tui.Item {
	if len(selected) == 0 {
		selected = []string{suggestedHarness(a)}
	}
	var present, missing []tui.Item
	for _, name := range appendUnique(orderedHarnesses(a), a.Registry.Names()...) {
		item := tui.Item{ID: name, Label: name, Selected: slices.Contains(selected, name)}
		if detect.FindTool(name).Installed {
			present = append(present, item)
			continue
		}
		item.Label += " (not installed)"
		missing = append(missing, item)
	}
	return append(present, missing...)
}
