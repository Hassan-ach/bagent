package cli

import (
	"fmt"
	"sort"

	"github.com/Hassan-ach/bagent/internal/app"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/logging"
	"github.com/Hassan-ach/bagent/internal/manifest"
	"github.com/Hassan-ach/bagent/internal/profile"
	"github.com/Hassan-ach/bagent/internal/validation"
	"github.com/spf13/cobra"
)

func newValidateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate [resource-dir]",
		Short: "Validate manifests and catalog invariants",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			a.Log.Info("validate started", logging.Op("validate"), logging.Path(a.Root))
			if len(args) == 1 {
				r, err := manifest.LoadResource(args[0])
				if err != nil {
					return err
				}
				if err := validation.Manifest(r.Manifest); err != nil {
					return err
				}
				out(cmd, "OK: %s\n", r.Manifest.ID)
				return nil
			}
			resources, err := a.Catalog.List(cmd.Context(), domain.ListFilter{})
			if err != nil {
				return err
			}
			if err := validation.Catalog(resources); err != nil {
				return err
			}
			if err := validateProfiles(cmd, a, resources); err != nil {
				return err
			}
			out(cmd, "OK: %d resource(s) validated\n", len(resources))
			return nil
		},
	}
	return cmd
}

// validateProfiles checks every profile in the resolved profiles directory and
// verifies that the resources it references exist in the catalog.
func validateProfiles(cmd *cobra.Command, a *app.App, resources []domain.Resource) error {
	dir, explicit := resolveProfilesDir(cmd, a.CatalogDir)
	var pmap map[string]profile.Profile
	var err error
	if explicit {
		pmap, err = profile.LoadRequired(dir)
	} else {
		pmap, err = profile.Load(dir)
	}
	if err != nil {
		return err
	}
	if err := profile.ValidateAll(pmap); err != nil {
		return err
	}
	known := make(map[string]struct{}, len(resources))
	for _, r := range resources {
		known[r.Manifest.ID] = struct{}{}
	}
	ids := make([]string, 0, len(pmap))
	for id := range pmap {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		p := pmap[id]
		referenced := append(append([]string{}, p.Resources...), p.FullResources...)
		for _, ref := range referenced {
			if _, ok := known[ref]; !ok {
				return fmt.Errorf("profile %q references unknown resource %q", id, ref)
			}
		}
	}
	return nil
}
