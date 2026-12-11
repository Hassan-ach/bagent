package cli

import (
	"github.com/Hassan-ach/bagent/internal/logging"
	"github.com/spf13/cobra"
)

func newUpdateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update [id]...",
		Short: "Show and apply catalog version changes",
		RunE: func(cmd *cobra.Command, ids []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			a.Log.Info("update started", logging.Op("update"), logging.Path(a.Root),
				logging.Attr("resources", ids))
			plan, err := a.Lifecycle.UpdatePlan(cmd.Context(), ids)
			if err != nil {
				return err
			}
			return runLifecycleApply(cmd, a, plan, boolFlag(cmd, "yes"), "Updated %d resource(s)\n")
		},
	}
	cmd.Flags().Bool("yes", false, "apply the previewed plan")
	return cmd
}

func newSyncCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Reconcile project state with the catalog and lockfile",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			a.Log.Info("sync started", logging.Op("sync"), logging.Path(a.Root))
			plan, err := a.Lifecycle.SyncPlan(cmd.Context())
			if err != nil {
				return err
			}
			return runLifecycleApply(cmd, a, plan, boolFlag(cmd, "yes"), "Synchronized %d resource(s)\n")
		},
	}
	cmd.Flags().Bool("yes", false, "apply the previewed plan")
	return cmd
}
