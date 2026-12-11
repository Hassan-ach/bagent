package cli

import (
	"fmt"

	"github.com/Hassan-ach/bagent/internal/lifecycle"
	"github.com/Hassan-ach/bagent/internal/logging"
	"github.com/spf13/cobra"
)

func newDoctorCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Diagnose installed configuration",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			a.Log.Info("doctor started", logging.Op("doctor"), logging.Path(a.Root))
			if err := requireWorkspace(a.Root); err != nil {
				return err
			}
			cfg, err := loadConfig(a)
			if err != nil {
				return err
			}
			issues, err := a.Lifecycle.Doctor(cmd.Context(), cfg.Harnesses)
			if err != nil {
				return err
			}
			if boolFlag(cmd, "json") {
				if issues == nil {
					issues = []lifecycle.Issue{}
				}
				if err := printJSON(cmd, issues); err != nil {
					return err
				}
				if len(issues) > 0 {
					return fmt.Errorf("doctor found %d problem(s)", len(issues))
				}
				return nil
			}
			if len(issues) == 0 {
				out(cmd, "OK: no problems detected\n")
				return nil
			}
			for _, issue := range issues {
				out(cmd, "%-18s %s %s: %s\n", issue.Kind, issue.ID, issue.Path, issue.Message)
			}
			return fmt.Errorf("doctor found %d problem(s)", len(issues))
		},
	}
	return cmd
}
