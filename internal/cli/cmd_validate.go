package cli

import (
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/manifest"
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
			out(cmd, "OK: %d resource(s) validated\n", len(resources))
			return nil
		},
	}
	return cmd
}
