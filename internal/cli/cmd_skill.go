package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"github.com/Hassan-ach/bagent/internal/config"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/fsx"
	"github.com/spf13/cobra"
)

// defaultGlobalSkillID is installed when `skill install` gets no ID: the
// agent-facing bagent guide is what makes the CLI usable in later sessions.
const defaultGlobalSkillID = "bagent-cli"

func newSkillCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skill",
		Short: "Manage skills in the global agent skills directory",
	}
	cmd.AddCommand(newSkillInstallCommand())
	return cmd
}

func newSkillInstallCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "install [id...]",
		Short: "Install catalog skills into ~/.agents/skills so every project can load them",
		Long: "Copy skills from the catalog into the global agent skills directory\n" +
			"(default ~/.agents/skills, the OpenCode-compatible location). The files are\n" +
			"plain SKILL.md trees, so any agent harness that reads .agents/skills can use\n" +
			"them without a project install. With no ID, installs the bagent-cli skill.\n" +
			"Existing files with different content are kept unless --force is passed.",
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, ids []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			if len(ids) == 0 {
				ids = []string{defaultGlobalSkillID}
			}
			ids = appendUnique(nil, ids...)

			dest := stringFlag(cmd, "dest")
			if dest == "" {
				dest, err = globalSkillsDir()
				if err != nil {
					return err
				}
			} else {
				dest = config.ExpandHome(dest)
			}
			force := boolFlag(cmd, "force")

			type report struct {
				ID      string   `json:"id"`
				Dest    string   `json:"dest"`
				Files   []string `json:"files"`
				Changed bool     `json:"changed"`
			}
			reports := make([]report, 0, len(ids))
			for _, id := range ids {
				r, err := a.Catalog.Get(cmd.Context(), id)
				if err != nil {
					return err
				}
				if r.Manifest.Type != domain.TypeSkill {
					return fmt.Errorf("resource %q is a %s, not a skill", id, r.Manifest.Type)
				}
				files, changed, err := installSkillFiles(dest, r, force)
				if err != nil {
					return err
				}
				reports = append(reports, report{
					ID: r.Manifest.ID, Dest: filepath.Join(dest, r.Manifest.ID),
					Files: files, Changed: changed,
				})
			}
			if boolFlag(cmd, "json") {
				return printJSON(cmd, reports)
			}
			for _, rep := range reports {
				if rep.Changed {
					out(cmd, "Installed %s -> %s (%d file(s))\n", rep.ID, rep.Dest, len(rep.Files))
				} else {
					out(cmd, "Already up to date: %s (%s)\n", rep.ID, rep.Dest)
				}
			}
			return nil
		},
	}
	cmd.Flags().String("dest", "", "destination skills directory (default: ~/.agents/skills)")
	cmd.Flags().Bool("force", false, "overwrite existing files whose content differs")
	return cmd
}

func globalSkillsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory for the global skills dir: %w", err)
	}
	return filepath.Join(home, ".agents", "skills"), nil
}

// installSkillFiles writes a skill's declared files under dest/<id>/. The
// conflict check runs for every file before anything is written, so a refused
// install never leaves a half-copied skill behind.
func installSkillFiles(dest string, r domain.Resource, force bool) ([]string, bool, error) {
	names := append([]string(nil), r.Manifest.Files...)
	if len(names) == 0 {
		return nil, false, fmt.Errorf("skill %q declares no files", r.Manifest.ID)
	}
	sort.Strings(names)
	type pendingWrite struct {
		rel  string
		data []byte
	}
	writes := make([]pendingWrite, 0, len(names))
	installed := make([]string, 0, len(names))
	for _, name := range names {
		data, ok := r.Content.Files[name]
		if !ok {
			return nil, false, fmt.Errorf("skill %q is missing file %s", r.Manifest.ID, name)
		}
		rel := filepath.ToSlash(filepath.Join(r.Manifest.ID, filepath.FromSlash(name)))
		path, err := fsx.SafePath(dest, rel)
		if err != nil {
			return nil, false, err
		}
		installed = append(installed, path)
		current, err := os.ReadFile(path)
		switch {
		case err == nil:
			if bytes.Equal(current, data) {
				continue
			}
			if !force {
				return nil, false, fmt.Errorf("%s already exists with different content (use --force to overwrite)", path)
			}
		case errors.Is(err, fs.ErrNotExist):
		default:
			return nil, false, err
		}
		writes = append(writes, pendingWrite{rel: rel, data: data})
	}
	for _, w := range writes {
		if err := fsx.WriteFile(dest, w.rel, w.data, 0o644); err != nil {
			return nil, false, err
		}
	}
	return installed, len(writes) > 0, nil
}
