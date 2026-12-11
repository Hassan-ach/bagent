package cli

import (
	"fmt"
	"sort"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/profile"
	"github.com/Hassan-ach/bagent/internal/search"
	"github.com/spf13/cobra"
)

func newProfileCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profile",
		Short: "Inspect and compose predefined resource profiles",
	}
	list := &cobra.Command{
		Use:   "list [query]",
		Short: "List available profiles",
		Args:  maxOneQuery,
		RunE: func(cmd *cobra.Command, args []string) error {
			pmap, err := loadProfiles(cmd)
			if err != nil {
				return err
			}
			ids := make([]string, 0, len(pmap))
			for id := range pmap {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			q, err := profileListQuery(cmd, args)
			if err != nil {
				return err
			}
			if pickerEnabled(cmd) {
				if len(ids) == 0 {
					out(cmd, "No profiles found.\n")
					return nil
				}
				id, ok, err := runPicker(cmd, "Profiles", pickerPrompt, pickerControls,
					q, profileItems(pmap, ids))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
				return pickProfileAction(cmd, pmap, id)
			}
			if q != "" {
				kept := ids[:0]
				for _, id := range ids {
					if search.Match(q, id, pmap[id].Description) {
						kept = append(kept, id)
					}
				}
				ids = kept
			}
			if len(ids) == 0 {
				if len(pmap) == 0 {
					out(cmd, "No profiles found.\n")
				} else {
					out(cmd, "No profiles match.\n")
				}
				return nil
			}
			for _, id := range ids {
				out(cmd, "%-24s %s\n", id, pmap[id].Description)
			}
			return nil
		},
	}
	show := &cobra.Command{
		Use:   "show <id>",
		Short: "Show the resources in a profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pmap, err := loadProfiles(cmd)
			if err != nil {
				return err
			}
			p, ok := pmap[args[0]]
			if !ok {
				return fmt.Errorf("%w: profile %s", domain.ErrNotFound, args[0])
			}
			printProfile(cmd, p, boolFlag(cmd, "full"))
			return nil
		},
	}
	compose := &cobra.Command{
		Use:   "compose <id>...",
		Short: "Compose profiles into a deduplicated resource list",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pmap, err := loadProfiles(cmd)
			if err != nil {
				return err
			}
			ids, err := profile.Compose(pmap, args, boolFlag(cmd, "full"))
			if err != nil {
				return err
			}
			for _, id := range ids {
				out(cmd, "%s\n", id)
			}
			return nil
		},
	}
	list.Flags().String("search", "", "filter profiles by id or description, or seed the interactive picker")
	list.Flags().Lookup("search").NoOptDefVal = searchNoValue
	list.Flags().Bool("no-tui", false, "print the table instead of opening the interactive picker")
	show.Flags().Bool("full", false, "list the full_resources extras")
	compose.Flags().Bool("full", false, "include full_resources extras")
	cmd.AddCommand(list, show, compose)
	return cmd
}

// printProfile prints one profile. With full set it lists the extras that
// --full adds; otherwise it only hints at how many there are.
func printProfile(cmd *cobra.Command, p profile.Profile, full bool) {
	out(cmd, "%s: %s\n", p.Name, p.Description)
	for _, id := range p.Resources {
		out(cmd, "  %s\n", id)
	}
	if len(p.FullResources) == 0 {
		return
	}
	if !full {
		out(cmd, "  (%d more with --full)\n", len(p.FullResources))
		return
	}
	out(cmd, "  With --full:\n")
	for _, id := range p.FullResources {
		out(cmd, "    + %s\n", id)
	}
}
