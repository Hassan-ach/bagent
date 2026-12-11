package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Hassan-ach/bagent/internal/catalog"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/fsx"
	"github.com/Hassan-ach/bagent/internal/importer"
	"github.com/Hassan-ach/bagent/internal/manifest"
	"github.com/Hassan-ach/bagent/internal/validation"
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
			if err := requireWorkspace(a.Root); err != nil {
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
			if info, statErr := os.Stat(a.CatalogDir); statErr == nil && !info.IsDir() {
				return fmt.Errorf("catalog path %s is not a directory", a.CatalogDir)
			} else if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
				return statErr
			}
			category := stringFlag(cmd, "category")
			if category == "" {
				category = "general"
			}
			typ := stringFlag(cmd, "type")
			type importItem struct {
				r       domain.Resource
				dir     string
				replace bool
			}
			targetCatalog, err := catalog.NewFS(a.CatalogDir)
			if err != nil {
				return err
			}
			items := make([]importItem, 0, len(paths))
			seen := map[string]string{} // id -> source path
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
				if err := validation.Manifest(r.Manifest); err != nil {
					return fmt.Errorf("%s: %w", path, err)
				}
				if prev, ok := seen[r.Manifest.ID]; ok {
					return fmt.Errorf("duplicate resource id %q in this import: %s and %s", r.Manifest.ID, prev, path)
				}
				seen[r.Manifest.ID] = path
				categoryDir, err := fsx.SafePath(a.CatalogDir, filepath.FromSlash(category))
				if err != nil {
					return fmt.Errorf("invalid import category %q: %w", category, err)
				}
				typeDir := filepath.Join(categoryDir, r.Manifest.Type.Plural())
				dir, err := fsx.SafePath(typeDir, r.Manifest.ID)
				if err != nil {
					return fmt.Errorf("invalid import id %q: %w", r.Manifest.ID, err)
				}
				if dir == typeDir || filepath.Base(dir) != r.Manifest.ID {
					return fmt.Errorf("invalid import id %q: must be a single path element", r.Manifest.ID)
				}
				target := filepath.Join(dir, manifest.ManifestFile)
				_, statErr := os.Stat(target)
				targetExists := statErr == nil
				if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
					return statErr
				}
				if targetExists {
					// Never replace a different resource that happens to live
					// at the target path.
					at, loadErr := manifest.LoadResource(dir)
					if loadErr != nil {
						return loadErr
					}
					if at.Manifest.ID != r.Manifest.ID {
						return fmt.Errorf("target %s already holds resource %q; refusing to overwrite", dir, at.Manifest.ID)
					}
				}
				existing, lookupErr := targetCatalog.Get(cmd.Context(), r.Manifest.ID)
				switch {
				case lookupErr == nil:
					if !targetExists {
						return fmt.Errorf("resource id %q already exists in the catalog as %s/%s; remove it first or choose a different type/category",
							existing.Manifest.ID, existing.Manifest.Category, existing.Manifest.Type)
					}
				case errors.Is(lookupErr, domain.ErrNotFound):
					// New id.
				default:
					return lookupErr
				}
				items = append(items, importItem{r: r, dir: dir, replace: targetExists})
			}
			// Write only after the whole batch validated, so a duplicate or
			// invalid entry cannot leave half an import behind.
			for _, it := range items {
				if it.replace {
					// Drop files from the previous version before writing.
					if err := os.RemoveAll(it.dir); err != nil {
						return err
					}
				}
				if err := manifest.SaveResource(it.dir, it.r); err != nil {
					return err
				}
				if it.replace {
					out(cmd, "replaced %s in %s\n", it.r.Manifest.ID, it.dir)
				} else {
					out(cmd, "imported %s into %s\n", it.r.Manifest.ID, it.dir)
				}
			}
			return nil
		},
	}
	cmd.Flags().String("type", "", "resource type: skill, agent or command")
	cmd.Flags().String("category", "general", "target category path")
	return cmd
}
