package cli

import (
	"fmt"
	"path/filepath"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/importer"
	"github.com/Hassan-ach/bagent/internal/manifest"
	"github.com/spf13/cobra"
)

func newExportCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "export <dest>",
		Short: "Export project configuration and lockfile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			files, err := importer.ExportProject(a.Root, args[0])
			if err != nil {
				return err
			}
			for _, name := range files {
				out(cmd, "exported %s\n", name)
			}
			return nil
		},
	}
	return cmd
}

func newImportCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "import <path>...",
		Short: "Import third-party resources into the catalog",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, paths []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			category := stringFlag(cmd, "category")
			if category == "" {
				category = "general"
			}
			typ := stringFlag(cmd, "type")
			for _, path := range paths {
				var r domain.Resource
				switch typ {
				case "skill", "":
					r, err = importer.FromSKILLMD(path, category)
				case "agent":
					r, err = importer.FromAgentMD(path, category)
				case "command":
					r, err = importer.FromCommandMD(path, category)
				default:
					return fmt.Errorf("unsupported import type %q", typ)
				}
				if err != nil {
					return err
				}
				dir := filepath.Join(a.CatalogDir, filepath.FromSlash(category), r.Manifest.Type.Plural(), r.Manifest.ID)
				if err := manifest.SaveResource(dir, r); err != nil {
					return err
				}
				out(cmd, "imported %s into %s\n", r.Manifest.ID, dir)
			}
			return nil
		},
	}
	cmd.Flags().String("type", "", "resource type: skill, agent or command")
	cmd.Flags().String("category", "general", "target category path")
	return cmd
}
