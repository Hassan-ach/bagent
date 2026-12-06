package manifest

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bagi/bagent/internal/domain"
)

func TestSaveResourceLoadResourceRoundTrip(t *testing.T) {
	dir := t.TempDir()
	r := domain.Resource{
		Manifest: domain.Manifest{
			ID: "multi", Name: "Multi", Version: "1.2.3", Type: domain.TypeSkill,
			Category: "general", Description: "multi file resource",
			Files: []string{"SKILL.md", "refs/a.txt", "refs/b.txt"},
		},
		Content: domain.Content{Body: "# multi", Files: map[string][]byte{
			"SKILL.md":   []byte("# multi"),
			"refs/a.txt": []byte("alpha"),
			"refs/b.txt": []byte("beta"),
		}},
		Origin: domain.Origin{Catalog: "official", Path: "/catalog/multi"},
	}
	if err := SaveResource(dir, r); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, SourceFile)); err != nil {
		t.Fatalf("source.yaml not written: %v", err)
	}

	got, err := LoadResource(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.Manifest.ID != "multi" || got.Manifest.Version != "1.2.3" {
		t.Fatalf("manifest = %+v", got.Manifest)
	}
	if got.Content.Body != "# multi" {
		t.Fatalf("body = %q", got.Content.Body)
	}
	if string(got.Content.Files["refs/a.txt"]) != "alpha" || string(got.Content.Files["refs/b.txt"]) != "beta" {
		t.Fatalf("files = %v", got.Content.Files)
	}
	if got.Origin.Catalog != "official" || got.Origin.Path != "/catalog/multi" {
		t.Fatalf("origin = %+v", got.Origin)
	}
	if got.Origin.Checksum == "" {
		t.Fatal("checksum should be computed")
	}
}

func TestSaveResourceWithoutCatalogOmitsSource(t *testing.T) {
	dir := t.TempDir()
	r := domain.Resource{
		Manifest: domain.Manifest{ID: "plain", Files: []string{"SKILL.md"}},
		Content:  domain.Content{Files: map[string][]byte{"SKILL.md": []byte("# plain")}},
	}
	if err := SaveResource(dir, r); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, SourceFile)); !os.IsNotExist(err) {
		t.Fatalf("source.yaml should be omitted: %v", err)
	}
	got, err := LoadResource(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.Origin.Catalog != "official" {
		t.Fatalf("default catalog = %q", got.Origin.Catalog)
	}
	if got.Content.Body != "# plain" {
		t.Fatalf("body = %q", got.Content.Body)
	}
}

func TestLoadResourceMalformedManifest(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ManifestFile), []byte("id: [unterminated"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadResource(dir); err == nil || !strings.Contains(err.Error(), "parse manifest.yaml") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoadResourceMissingDeclaredFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ManifestFile), []byte("id: x\nfiles: [gone.md]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadResource(dir); err == nil || !strings.Contains(err.Error(), "gone.md") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoadProjectErrors(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadProject(filepath.Join(dir, "missing.yaml")); err == nil {
		t.Fatal("expected error for missing config")
	}
	bad := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(bad, []byte("project: [unterminated"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadProject(bad); err == nil || !strings.Contains(err.Error(), "parse project config") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoadLockfileErrorsAndDefaults(t *testing.T) {
	dir := t.TempDir()
	missing, err := LoadLockfile(filepath.Join(dir, "missing.lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	if missing.Resources == nil || len(missing.Resources) != 0 || missing.Version != 1 {
		t.Fatalf("missing lockfile = %+v", missing)
	}

	bad := filepath.Join(dir, "bad.lock.json")
	if err := os.WriteFile(bad, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadLockfile(bad); err == nil || !strings.Contains(err.Error(), "parse lockfile") {
		t.Fatalf("err = %v", err)
	}

	nullResources := filepath.Join(dir, "null.lock.json")
	if err := os.WriteFile(nullResources, []byte(`{"version":1,"resources":null}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := LoadLockfile(nullResources)
	if err != nil {
		t.Fatal(err)
	}
	if got.Resources == nil {
		t.Fatal("nil resources should be normalized to an empty map")
	}
}

func TestSaveLockfileLoadLockfileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, LockFile)
	want := domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{
		"demo": {
			ID: "demo", Version: "0.1.0", Checksum: "sum",
			Source:  domain.SourceRef{Catalog: "official", Path: "/catalog/demo"},
			Depends: []string{"base"},
			Files:   []domain.LockedFile{{Path: "SKILL.md", SHA256: "abc"}},
		},
	}}
	if err := SaveLockfile(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadLockfile(path)
	if err != nil {
		t.Fatal(err)
	}
	res := got.Resources["demo"]
	if res.Checksum != "sum" || res.Source.Path != "/catalog/demo" || len(res.Files) != 1 || res.Files[0].SHA256 != "abc" {
		t.Fatalf("round trip = %+v", got)
	}
}

func TestSaveInstalledNilAndLoadInstalledEdgeCases(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, InstalledFile)
	if err := SaveInstalled(path, nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "[]\n" {
		t.Fatalf("nil entries encoded as %q", data)
	}
	entries, err := LoadInstalled(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("entries = %+v", entries)
	}

	missing, err := LoadInstalled(filepath.Join(dir, "missing.json"))
	if err != nil || missing != nil {
		t.Fatalf("missing file = %+v, %v", missing, err)
	}

	blank := filepath.Join(dir, "blank.json")
	if err := os.WriteFile(blank, []byte("  \n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadInstalled(blank); err != nil || got != nil {
		t.Fatalf("blank file = %+v, %v", got, err)
	}

	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadInstalled(bad); err == nil || !strings.Contains(err.Error(), "parse installed manifest") {
		t.Fatalf("err = %v", err)
	}
}

func TestSortedKeysDeterministic(t *testing.T) {
	m := map[string][]byte{"b": []byte("1"), "a": []byte("2"), "c/d": []byte("3"), "": []byte("4")}
	want := []string{"", "a", "b", "c/d"}
	first := sortedKeys(m)
	if !reflect.DeepEqual(first, want) {
		t.Fatalf("sortedKeys = %v, want %v", first, want)
	}
	for i := 0; i < 10; i++ {
		if got := sortedKeys(m); !reflect.DeepEqual(got, first) {
			t.Fatalf("sortedKeys not deterministic: %v != %v", got, first)
		}
	}
	if got := sortedKeys(nil); len(got) != 0 {
		t.Fatalf("sortedKeys(nil) = %v", got)
	}
}

func TestSaveProjectRoundTripWithAllFields(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ConfigFile)
	want := domain.ProjectConfig{
		Version:   1,
		Project:   "demo",
		Conflict:  domain.ConflictBackup,
		Harnesses: []string{"opencode", "claude"},
		Profiles:  []string{"default"},
		Catalogs:  []domain.CatalogRef{{Name: "extra", Path: "/tmp/extra"}},
		Resources: []domain.SelectedResource{{
			ID: "demo", Constraint: ">=0.1.0", Catalog: "official", Direct: true, Dependencies: []string{"base"},
		}},
	}
	if err := SaveProject(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Conflict != domain.ConflictBackup || len(got.Harnesses) != 2 || len(got.Catalogs) != 1 {
		t.Fatalf("round trip = %+v", got)
	}
	if len(got.Resources) != 1 || got.Resources[0].Constraint != ">=0.1.0" || !got.Resources[0].Direct {
		t.Fatalf("resources = %+v", got.Resources)
	}
}
