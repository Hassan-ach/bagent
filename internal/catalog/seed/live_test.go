package seed

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bagi/bagent/internal/catalog"
	"github.com/bagi/bagent/internal/domain"
	"gopkg.in/yaml.v3"
)

// TestRegenerateLiveCatalog is the maintenance entry point for refreshing the
// committed catalog from the local source trees. It is opt-in so `go test`
// never writes to the repository by accident:
//
//	BAGENT_SEED_LIVE=1 go test ./internal/catalog/seed -run TestRegenerateLiveCatalog -v
func TestRegenerateLiveCatalog(t *testing.T) {
	if os.Getenv("BAGENT_SEED_LIVE") != "1" {
		t.Skip("set BAGENT_SEED_LIVE=1 to refresh the committed catalog")
	}
	written, err := Run(SeedOptions{OutputDir: filepath.Join(filepath.Clean("../../.."), "catalog")})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	t.Logf("seeded %d resources", len(written))
}

// TestLiveSourcesReadable reports curated sources that cannot be read from the
// configured local trees. It is opt-in for the same reason as regeneration.
func TestLiveSourcesReadable(t *testing.T) {
	if os.Getenv("BAGENT_SEED_LIVE") != "1" {
		t.Skip("set BAGENT_SEED_LIVE=1 to check local sources")
	}
	roots, err := sourceRoots(SeedOptions{})
	if err != nil {
		t.Fatalf("sourceRoots: %v", err)
	}
	var missing []string
	for _, spec := range Curated() {
		path := filepath.Join(roots[spec.Source.Root], filepath.FromSlash(spec.Source.Path))
		if data, err := os.ReadFile(path); err != nil {
			missing = append(missing, path+": "+err.Error())
		} else if len(data) == 0 {
			missing = append(missing, path+": empty file")
		}
	}
	if len(missing) != 0 {
		t.Errorf("unreadable sources (%d):\n%s", len(missing), strings.Join(missing, "\n"))
	} else {
		t.Logf("all %d curated sources readable", len(Curated()))
	}
}

// TestLiveCatalogManifests validates every committed manifest against the
// canonical domain schema.
func TestLiveCatalogManifests(t *testing.T) {
	if os.Getenv("BAGENT_SEED_LIVE") != "1" {
		t.Skip("set BAGENT_SEED_LIVE=1 to validate the committed catalog")
	}
	catalogDir := filepath.Join(filepath.Clean("../../.."), "catalog")
	count := 0
	err := filepath.Walk(catalogDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || info.Name() != "manifest.yaml" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var m domain.Manifest
		if err := yaml.Unmarshal(data, &m); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if m.ID == "" || m.Name == "" || m.Version == "" || m.Description == "" ||
			m.Category == "" || !m.Type.Valid() {
			return fmt.Errorf("%s: incomplete manifest: %+v", path, m)
		}
		found := false
		for _, f := range m.Files {
			if _, err := os.Stat(filepath.Join(filepath.Dir(path), f)); err == nil {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("%s: no listed body file exists", path)
		}
		count++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count != len(Curated()) {
		t.Errorf("validated %d manifests, want %d", count, len(Curated()))
	}
}

// TestLiveCatalogLoads checks that the real filesystem loader accepts the
// generated tree, including its provenance companions.
func TestLiveCatalogLoads(t *testing.T) {
	if os.Getenv("BAGENT_SEED_LIVE") != "1" {
		t.Skip("set BAGENT_SEED_LIVE=1 to load the committed catalog")
	}
	catalogDir := filepath.Join(filepath.Clean("../../.."), "catalog")
	c, err := catalog.NewFS(catalogDir)
	if err != nil {
		t.Fatalf("NewFS: %v", err)
	}
	resources, err := c.List(context.Background(), domain.ListFilter{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(resources) != len(Curated()) {
		t.Errorf("loaded %d resources, want %d", len(resources), len(Curated()))
	}
	for _, r := range resources {
		if r.Content.Body == "" || r.Origin.Catalog == "" || r.Origin.Path == "" {
			t.Errorf("%s: incomplete loaded resource: %+v", r.Manifest.ID, r)
		}
	}
	categories, err := c.Categories(context.Background())
	if err != nil {
		t.Fatalf("Categories: %v", err)
	}
	t.Logf("loaded %d resources in %d categories", len(resources), len(categories))
}
