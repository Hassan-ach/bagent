package installer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/hash"
	"github.com/Hassan-ach/bagent/internal/manifest"
	"github.com/Hassan-ach/bagent/internal/testcatalog"
)

func installPlan(kind domain.ActionKind, id string) domain.InstallPlan {
	return domain.InstallPlan{Actions: []domain.PlanAction{{Kind: kind, ID: id}}}
}

func mustApply(t *testing.T, i *Installer, plan domain.InstallPlan, cfg domain.ProjectConfig) domain.ApplyResult {
	t.Helper()
	result, err := i.Apply(context.Background(), plan, cfg)
	if err != nil {
		t.Fatalf("Apply(%v): %v", plan.Actions, err)
	}
	return result
}

func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestApplyKeepRepairsMissingManagedFile(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
	cfg := testConfig(root, "demo")
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)

	// Mark the entry as a transitive install so a repair must preserve it.
	manifestPath := filepath.Join(root, ".agents/manifest.json")
	entries, err := manifest.LoadInstalled(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	for idx := range entries {
		entries[idx].Direct = false
	}
	if err := manifest.SaveInstalled(manifestPath, entries); err != nil {
		t.Fatal(err)
	}

	skill := filepath.Join(root, ".agents/skills/demo/SKILL.md")
	if err := os.Remove(skill); err != nil {
		t.Fatal(err)
	}
	cfg.Resources[0].Direct = false

	result := mustApply(t, i, installPlan(domain.ActionKeep, "demo"), cfg)
	if len(result.Conflicts) != 0 {
		t.Fatalf("conflicts = %+v", result.Conflicts)
	}
	if result.Changed != 1 {
		t.Fatalf("changed = %d, want 1", result.Changed)
	}
	if body := readText(t, skill); body != "# demo" {
		t.Fatalf("repaired body = %q", body)
	}
	if body := readText(t, filepath.Join(root, ".agents/skills/demo/refs/note.txt")); body != "note" {
		t.Fatalf("sibling file = %q", body)
	}
	if body := readText(t, filepath.Join(root, "AGENTS.md")); body != "# demo\n" {
		t.Fatalf("adapter output = %q", body)
	}
	entries, err = manifest.LoadInstalled(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Direct {
		t.Fatalf("direct flag after repair = %+v", entries)
	}
	savedCfg, err := manifest.LoadProject(filepath.Join(root, ".agents/config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(savedCfg.Resources) != 1 || savedCfg.Resources[0].Direct {
		t.Fatalf("config direct flag after repair = %+v", savedCfg.Resources)
	}
	lock, err := manifest.LoadLockfile(filepath.Join(root, ".agents/bagent.lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range lock.Resources["demo"].Files {
		if f.Path == ".agents/skills/demo/SKILL.md" {
			found = true
			if f.SHA256 != hash.Bytes([]byte("# demo")) {
				t.Fatalf("locked hash = %q", f.SHA256)
			}
		}
	}
	if !found {
		t.Fatal("repaired file missing from lockfile")
	}
}

func TestApplyKeepRepairsFileMissingFromLockfile(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
	cfg := testConfig(root, "demo")
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)

	// Drop one file from the lockfile to simulate a partial or hand-edited lock.
	lockPath := filepath.Join(root, ".agents/bagent.lock.json")
	lock, err := manifest.LoadLockfile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	entry := lock.Resources["demo"]
	kept := entry.Files[:0]
	for _, f := range entry.Files {
		if f.Path != ".agents/skills/demo/SKILL.md" {
			kept = append(kept, f)
		}
	}
	entry.Files = kept
	lock.Resources["demo"] = entry
	if err := manifest.SaveLockfile(lockPath, lock); err != nil {
		t.Fatal(err)
	}
	skill := filepath.Join(root, ".agents/skills/demo/SKILL.md")
	if err := os.Remove(skill); err != nil {
		t.Fatal(err)
	}

	mustApply(t, i, installPlan(domain.ActionKeep, "demo"), cfg)
	if body := readText(t, skill); body != "# demo" {
		t.Fatalf("repaired body = %q", body)
	}
}

func TestApplyKeepSkipPreservesTrackingAndHashes(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
	cfg := testConfig(root, "demo")
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)

	skill := filepath.Join(root, ".agents/skills/demo/SKILL.md")
	if err := os.WriteFile(skill, []byte("user edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, ".agents/skills/demo/refs/note.txt")); err != nil {
		t.Fatal(err)
	}
	cfg.Conflict = domain.ConflictSkip
	result := mustApply(t, i, installPlan(domain.ActionKeep, "demo"), cfg)
	if len(result.Conflicts) == 0 {
		t.Fatal("expected a skip conflict")
	}
	if result.Changed != 1 {
		t.Fatalf("changed = %d, want 1 (missing sibling repaired)", result.Changed)
	}
	if body := readText(t, skill); body != "user edit" {
		t.Fatalf("user file was overwritten: %q", body)
	}
	if body := readText(t, filepath.Join(root, ".agents/skills/demo/refs/note.txt")); body != "note" {
		t.Fatalf("missing file not repaired: %q", body)
	}
	lock, err := manifest.LoadLockfile(filepath.Join(root, ".agents/bagent.lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	hashes := map[string]string{}
	for _, f := range lock.Resources["demo"].Files {
		hashes[f.Path] = f.SHA256
	}
	if hashes[".agents/skills/demo/SKILL.md"] != hash.Bytes([]byte("# demo")) {
		t.Fatalf("skipped file hash was re-baselined: %q", hashes[".agents/skills/demo/SKILL.md"])
	}
	if _, ok := hashes[".agents/skills/demo/refs/note.txt"]; !ok {
		t.Fatalf("repaired file missing from lockfile: %+v", hashes)
	}
	entries, err := manifest.LoadInstalled(filepath.Join(root, ".agents/manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !contains(entries[0].Files, ".agents/skills/demo/SKILL.md") {
		t.Fatalf("skipped file dropped from manifest: %+v", entries[0].Files)
	}
}

func TestApplyKeepModifiedFilePolicies(t *testing.T) {
	tests := []struct {
		name           string
		policy         domain.ConflictPolicy
		wantErr        error
		wantResolution string
		wantBody       string
		wantBackup     bool
	}{
		{name: "fail", policy: domain.ConflictFail, wantErr: domain.ErrManagedFileModified},
		{name: "skip", policy: domain.ConflictSkip, wantResolution: "skip", wantBody: "user edit"},
		{name: "backup", policy: domain.ConflictBackup, wantResolution: "backup", wantBody: "# demo", wantBackup: true},
		{name: "force", policy: domain.ConflictForce, wantResolution: "force", wantBody: "# demo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
			cfg := testConfig(root, "demo")
			mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)
			skill := filepath.Join(root, ".agents/skills/demo/SKILL.md")
			if err := os.WriteFile(skill, []byte("user edit"), 0o644); err != nil {
				t.Fatal(err)
			}
			cfg.Conflict = tt.policy
			lockPath := filepath.Join(root, ".agents/bagent.lock.json")
			before, err := os.ReadFile(lockPath)
			if err != nil {
				t.Fatal(err)
			}
			result, err := i.Apply(context.Background(), installPlan(domain.ActionKeep, "demo"), cfg)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				if body := readText(t, skill); body != "user edit" {
					t.Fatalf("user file changed on failure: %q", body)
				}
				after, readErr := os.ReadFile(lockPath)
				if readErr != nil {
					t.Fatal(readErr)
				}
				if string(before) != string(after) {
					t.Fatal("lockfile was rewritten on failure")
				}
				return
			}
			if err != nil {
				t.Fatalf("Apply: %v", err)
			}
			wantChanged := 1
			if tt.policy == domain.ConflictSkip {
				wantChanged = 0
			}
			if result.Changed != wantChanged {
				t.Fatalf("changed = %d, want %d", result.Changed, wantChanged)
			}
			if tt.wantResolution != "" {
				if len(result.Conflicts) != 1 || result.Conflicts[0].Resolution != tt.wantResolution ||
					result.Conflicts[0].Path != ".agents/skills/demo/SKILL.md" ||
					result.Conflicts[0].Kind != domain.ConflictModified {
					t.Fatalf("conflicts = %+v", result.Conflicts)
				}
			}
			if body := readText(t, skill); body != tt.wantBody {
				t.Fatalf("body = %q, want %q", body, tt.wantBody)
			}
			if tt.wantBackup {
				if body := readText(t, skill+".bak"); body != "user edit" {
					t.Fatalf("backup = %q", body)
				}
			} else if _, statErr := os.Stat(skill + ".bak"); !os.IsNotExist(statErr) {
				t.Fatalf("unexpected backup file: %v", statErr)
			}
			lock, err := manifest.LoadLockfile(filepath.Join(root, ".agents/bagent.lock.json"))
			if err != nil {
				t.Fatal(err)
			}
			hashes := map[string]string{}
			for _, f := range lock.Resources["demo"].Files {
				hashes[f.Path] = f.SHA256
			}
			got, ok := hashes[".agents/skills/demo/SKILL.md"]
			if !ok {
				t.Fatalf("lockfile lost the managed file: %+v", hashes)
			}
			want := hash.Bytes([]byte(tt.wantBody))
			if tt.policy == domain.ConflictSkip {
				want = hash.Bytes([]byte("# demo"))
			}
			if got != want {
				t.Fatalf("lock hash = %q, want %q", got, want)
			}
		})
	}
}

func TestApplyKeepModifiedAdapterOutputPolicies(t *testing.T) {
	for _, tt := range []struct {
		name    string
		policy  domain.ConflictPolicy
		wantErr error
	}{
		{name: "fail", policy: domain.ConflictFail, wantErr: domain.ErrManagedFileModified},
		{name: "backup", policy: domain.ConflictBackup},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
			cfg := testConfig(root, "demo")
			mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)
			agentsMD := filepath.Join(root, "AGENTS.md")
			if err := os.WriteFile(agentsMD, []byte("user agents file"), 0o644); err != nil {
				t.Fatal(err)
			}
			cfg.Conflict = tt.policy
			_, err := i.Apply(context.Background(), installPlan(domain.ActionKeep, "demo"), cfg)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				if body := readText(t, agentsMD); body != "user agents file" {
					t.Fatalf("user file changed on failure: %q", body)
				}
				return
			}
			if err != nil {
				t.Fatalf("Apply: %v", err)
			}
			if body := readText(t, agentsMD); body != "# demo\n" {
				t.Fatalf("adapter output = %q", body)
			}
			if body := readText(t, agentsMD+".bak"); body != "user agents file" {
				t.Fatalf("backup = %q", body)
			}
		})
	}
}

func TestApplyKeepUntrackedAdapterOutputSkip(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
	cfg := testConfig(root, "demo")
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)

	// Drop the adapter output from the lockfile, then let the user edit it.
	lockPath := filepath.Join(root, ".agents/bagent.lock.json")
	lock, err := manifest.LoadLockfile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	entry := lock.Resources["demo"]
	kept := entry.Files[:0]
	for _, f := range entry.Files {
		if f.Path != "AGENTS.md" {
			kept = append(kept, f)
		}
	}
	entry.Files = kept
	lock.Resources["demo"] = entry
	if err := manifest.SaveLockfile(lockPath, lock); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("user agents"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg.Conflict = domain.ConflictSkip
	result := mustApply(t, i, installPlan(domain.ActionKeep, "demo"), cfg)
	if len(result.Conflicts) != 1 || result.Conflicts[0].Path != "AGENTS.md" || result.Conflicts[0].Kind != domain.ConflictUnmanaged {
		t.Fatalf("conflicts = %+v", result.Conflicts)
	}
	if body := readText(t, filepath.Join(root, "AGENTS.md")); body != "user agents" {
		t.Fatalf("adapter output changed: %q", body)
	}
	lock, err = manifest.LoadLockfile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range lock.Resources["demo"].Files {
		if f.Path == "AGENTS.md" {
			t.Fatal("untracked adapter output was adopted into the lockfile")
		}
	}
}

func TestApplyKeepUntrackedPresentFilePolicies(t *testing.T) {
	// fresh installs demo and then drops the canonical file from the
	// lockfile while leaving it on disk (hand-edited or partial lock).
	fresh := func(t *testing.T) (*Installer, domain.ProjectConfig, string) {
		t.Helper()
		root := t.TempDir()
		i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
		cfg := testConfig(root, "demo")
		mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)
		lockPath := filepath.Join(root, ".agents/bagent.lock.json")
		lock, err := manifest.LoadLockfile(lockPath)
		if err != nil {
			t.Fatal(err)
		}
		entry := lock.Resources["demo"]
		kept := entry.Files[:0]
		for _, f := range entry.Files {
			if f.Path != ".agents/skills/demo/SKILL.md" {
				kept = append(kept, f)
			}
		}
		entry.Files = kept
		lock.Resources["demo"] = entry
		if err := manifest.SaveLockfile(lockPath, lock); err != nil {
			t.Fatal(err)
		}
		return i, cfg, root
	}

	t.Run("fail", func(t *testing.T) {
		i, cfg, _ := fresh(t)
		if _, err := i.Apply(context.Background(), installPlan(domain.ActionKeep, "demo"), cfg); !errors.Is(err, domain.ErrUnmanagedCollision) {
			t.Fatalf("err = %v, want ErrUnmanagedCollision", err)
		}
	})

	t.Run("skip repairs missing sibling without adopting", func(t *testing.T) {
		i, cfg, root := fresh(t)
		note := filepath.Join(root, ".agents/skills/demo/refs/note.txt")
		if err := os.Remove(note); err != nil {
			t.Fatal(err)
		}
		cfg.Conflict = domain.ConflictSkip
		result := mustApply(t, i, installPlan(domain.ActionKeep, "demo"), cfg)
		if len(result.Conflicts) != 1 || result.Conflicts[0].Kind != domain.ConflictUnmanaged {
			t.Fatalf("conflicts = %+v", result.Conflicts)
		}
		if body := readText(t, note); body != "note" {
			t.Fatalf("missing sibling not repaired: %q", body)
		}
		if body := readText(t, filepath.Join(root, ".agents/skills/demo/SKILL.md")); body != "# demo" {
			t.Fatalf("file changed: %q", body)
		}
		lock, err := manifest.LoadLockfile(filepath.Join(root, ".agents/bagent.lock.json"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range lock.Resources["demo"].Files {
			if f.Path == ".agents/skills/demo/SKILL.md" {
				t.Fatal("untracked file was adopted into the lockfile")
			}
		}
		entries, err := manifest.LoadInstalled(filepath.Join(root, ".agents/manifest.json"))
		if err != nil {
			t.Fatal(err)
		}
		if contains(entries[0].Files, ".agents/skills/demo/SKILL.md") {
			t.Fatalf("untracked file kept in manifest: %+v", entries[0].Files)
		}
	})

	t.Run("backup errors", func(t *testing.T) {
		i, cfg, _ := fresh(t)
		cfg.Conflict = domain.ConflictBackup
		if _, err := i.Apply(context.Background(), installPlan(domain.ActionKeep, "demo"), cfg); !errors.Is(err, domain.ErrUnmanagedCollision) {
			t.Fatalf("err = %v, want ErrUnmanagedCollision", err)
		}
	})

	t.Run("force adopts", func(t *testing.T) {
		i, cfg, root := fresh(t)
		skill := filepath.Join(root, ".agents/skills/demo/SKILL.md")
		if err := os.WriteFile(skill, []byte("user content"), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg.Conflict = domain.ConflictForce
		mustApply(t, i, installPlan(domain.ActionKeep, "demo"), cfg)
		if body := readText(t, skill); body != "# demo" {
			t.Fatalf("force body = %q", body)
		}
		lock, err := manifest.LoadLockfile(filepath.Join(root, ".agents/bagent.lock.json"))
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, f := range lock.Resources["demo"].Files {
			if f.Path == ".agents/skills/demo/SKILL.md" {
				found = true
			}
		}
		if !found {
			t.Fatal("force did not adopt the file")
		}
	})
}

func TestApplyRejectsInvalidConflictPolicy(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
	cfg := testConfig(root, "demo")
	cfg.Conflict = "overwrite"
	_, err := i.Apply(context.Background(), installPlan(domain.ActionKeep, "demo"), cfg)
	if err == nil || !strings.Contains(err.Error(), "invalid conflict policy") {
		t.Fatalf("err = %v", err)
	}
}

func TestApplyKeepFailsOnUnreadableManagedFile(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
	cfg := testConfig(root, "demo")
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)

	skill := filepath.Join(root, ".agents/skills/demo/SKILL.md")
	if err := os.Remove(skill); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(skill, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := i.Apply(context.Background(), installPlan(domain.ActionKeep, "demo"), cfg); err == nil {
		t.Fatal("expected an error for an unreadable managed file")
	}
}

func TestApplyKeepRefreshPreservesHashOfUntouchedMissingResource(t *testing.T) {
	root := t.TempDir()
	c := testcatalog.NewMemory(testResource("demo"), testResource("other"))
	i := newInstaller(c, root, stubAdapter{})
	cfg := testConfig(root, "demo", "other")
	plan := domain.InstallPlan{Actions: []domain.PlanAction{
		{Kind: domain.ActionAdd, ID: "demo"}, {Kind: domain.ActionAdd, ID: "other"},
	}}
	mustApply(t, i, plan, cfg)

	lockPath := filepath.Join(root, ".agents/bagent.lock.json")
	before, err := manifest.LoadLockfile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	var demoHash string
	for _, f := range before.Resources["demo"].Files {
		if f.Path == ".agents/skills/demo/SKILL.md" {
			demoHash = f.SHA256
		}
	}
	if err := os.Remove(filepath.Join(root, ".agents/skills/demo/SKILL.md")); err != nil {
		t.Fatal(err)
	}

	// update <other> keeps demo untouched; the refresh must not crash on the
	// vanished file and must not adopt a bogus hash for it.
	mustApply(t, i, installPlan(domain.ActionKeep, "other"), cfg)
	after, err := manifest.LoadLockfile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range after.Resources["demo"].Files {
		if f.Path == ".agents/skills/demo/SKILL.md" {
			if f.SHA256 != demoHash {
				t.Fatalf("hash = %q, want %q", f.SHA256, demoHash)
			}
			return
		}
	}
	t.Fatal("demo file missing from lockfile")
}

func TestApplyRemoveAction(t *testing.T) {
	root := t.TempDir()
	c := testcatalog.NewMemory(testResource("demo"))
	i := newInstaller(c, root, stubAdapter{})
	cfg := testConfig(root, "demo")
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)

	skill := filepath.Join(root, ".agents/skills/demo/SKILL.md")
	if _, err := os.Stat(skill); err != nil {
		t.Fatalf("precondition: %v", err)
	}
	// A file that is already gone must not block the removal.
	if err := os.Remove(filepath.Join(root, ".agents/skills/demo/refs/note.txt")); err != nil {
		t.Fatal(err)
	}

	result := mustApply(t, i, installPlan(domain.ActionRemove, "demo"), cfg)
	if len(result.Installed) != 0 {
		t.Fatalf("installed after remove = %+v", result.Installed)
	}
	if result.Changed != 1 {
		t.Fatalf("changed = %d, want 1", result.Changed)
	}
	if _, err := os.Stat(skill); !os.IsNotExist(err) {
		t.Fatalf("SKILL.md still exists: %v", err)
	}
	lock, err := manifest.LoadLockfile(filepath.Join(root, ".agents/bagent.lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(lock.Resources) != 0 {
		t.Fatalf("lock resources after remove = %+v", lock.Resources)
	}
	entries, err := manifest.LoadInstalled(filepath.Join(root, ".agents/manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("installed entries after remove = %+v", entries)
	}
}

func TestApplyRemoveUnknownIsNoop(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(), root)
	result := mustApply(t, i, installPlan(domain.ActionRemove, "ghost"), testConfig(root))
	if len(result.Installed) != 0 {
		t.Fatalf("installed = %+v", result.Installed)
	}
}

func TestApplyRemoveModifiedManagedFileFails(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
	cfg := testConfig(root, "demo")
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)
	if err := os.WriteFile(filepath.Join(root, ".agents/skills/demo/SKILL.md"), []byte("user edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := i.Apply(context.Background(), installPlan(domain.ActionRemove, "demo"), cfg)
	if !errors.Is(err, domain.ErrManagedFileModified) {
		t.Fatalf("expected ErrManagedFileModified, got %v", err)
	}
}

func TestApplyRemoveModifiedFilePolicies(t *testing.T) {
	tests := []struct {
		name           string
		policy         domain.ConflictPolicy
		wantResolution string
		wantKept       bool
	}{
		{name: "skip keeps file", policy: domain.ConflictSkip, wantResolution: "skip", wantKept: true},
		{name: "backup still removes", policy: domain.ConflictBackup, wantResolution: "backup", wantKept: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
			cfg := testConfig(root, "demo")
			mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)
			skill := filepath.Join(root, ".agents/skills/demo/SKILL.md")
			if err := os.WriteFile(skill, []byte("user edit"), 0o644); err != nil {
				t.Fatal(err)
			}
			cfg.Conflict = tt.policy
			result, err := i.Apply(context.Background(), installPlan(domain.ActionRemove, "demo"), cfg)
			if err != nil {
				t.Fatalf("Apply: %v", err)
			}
			if len(result.Conflicts) != 1 {
				t.Fatalf("conflicts = %+v", result.Conflicts)
			}
			if got := result.Conflicts[0].Resolution; got != tt.wantResolution {
				t.Fatalf("resolution = %q, want %q", got, tt.wantResolution)
			}
			// One of the two managed files is still removed even when the
			// other one is skipped.
			if result.Changed != 1 {
				t.Fatalf("changed = %d, want 1", result.Changed)
			}
			_, statErr := os.Stat(skill)
			if tt.wantKept && statErr != nil {
				t.Fatalf("skipped file should remain: %v", statErr)
			}
			if !tt.wantKept && !os.IsNotExist(statErr) {
				t.Fatalf("file should be gone: %v", statErr)
			}
		})
	}
}

func TestApplyRemoveUntrackedFileIsUnmanagedCollision(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
	cfg := testConfig(root, "demo")
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)
	// Forget the lock entries so the installed files look unmanaged.
	if err := manifest.SaveLockfile(filepath.Join(root, ".agents/bagent.lock.json"), domain.Lockfile{
		Version: 1, Resources: map[string]domain.LockedResource{},
	}); err != nil {
		t.Fatal(err)
	}
	_, err := i.Apply(context.Background(), installPlan(domain.ActionRemove, "demo"), cfg)
	if !errors.Is(err, domain.ErrUnmanagedCollision) {
		t.Fatalf("expected ErrUnmanagedCollision, got %v", err)
	}
}

func TestApplyUpgradeAndDowngrade(t *testing.T) {
	root := t.TempDir()
	c := testcatalog.NewMemory(testResource("demo"))
	i := newInstaller(c, root, stubAdapter{})
	cfg := testConfig(root, "demo")
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)
	skill := filepath.Join(root, ".agents/skills/demo/SKILL.md")

	upgraded := testResource("demo")
	upgraded.Manifest.Version = "0.2.0"
	upgraded.Origin.Checksum = "sum-demo-v2"
	upgraded.Content.Body = "# demo v2"
	upgraded.Content.Files["SKILL.md"] = []byte("# demo v2")
	c.Add(upgraded)

	plan := domain.InstallPlan{Actions: []domain.PlanAction{{Kind: domain.ActionUpgrade, ID: "demo", From: "0.1.0", To: "0.2.0"}}}
	result := mustApply(t, i, plan, cfg)
	if len(result.Installed) != 1 || result.Installed[0].Version != "0.2.0" {
		t.Fatalf("installed after upgrade = %+v", result.Installed)
	}
	if got := readText(t, skill); got != "# demo v2" {
		t.Fatalf("content after upgrade = %q", got)
	}
	lock, err := manifest.LoadLockfile(filepath.Join(root, ".agents/bagent.lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got := lock.Resources["demo"].Checksum; got != "sum-demo-v2" {
		t.Fatalf("lock checksum = %q", got)
	}

	c.Add(testResource("demo"))
	plan = domain.InstallPlan{Actions: []domain.PlanAction{{Kind: domain.ActionDowngrade, ID: "demo", From: "0.2.0", To: "0.1.0"}}}
	result = mustApply(t, i, plan, cfg)
	if len(result.Installed) != 1 || result.Installed[0].Version != "0.1.0" {
		t.Fatalf("installed after downgrade = %+v", result.Installed)
	}
	if got := readText(t, skill); got != "# demo" {
		t.Fatalf("content after downgrade = %q", got)
	}
}

func TestApplyKeepActionWritesNothing(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
	result := mustApply(t, i, installPlan(domain.ActionKeep, "demo"), testConfig(root, "demo"))
	if len(result.Installed) != 0 {
		t.Fatalf("installed = %+v", result.Installed)
	}
	if result.Changed != 0 {
		t.Fatalf("changed = %d, want 0", result.Changed)
	}
	if _, err := os.Stat(filepath.Join(root, ".agents/skills/demo")); !os.IsNotExist(err) {
		t.Fatalf("keep must not write resource files: %v", err)
	}
}

func TestApplyConflictPoliciesOnModifiedManagedFile(t *testing.T) {
	tests := []struct {
		name           string
		policy         domain.ConflictPolicy
		wantErr        error
		wantResolution string
		wantBody       string
		wantBackup     bool
	}{
		{name: "fail", policy: domain.ConflictFail, wantErr: domain.ErrManagedFileModified, wantBody: "user edit"},
		{name: "skip", policy: domain.ConflictSkip, wantResolution: "skip", wantBody: "user edit"},
		{name: "backup", policy: domain.ConflictBackup, wantResolution: "backup", wantBody: "# demo", wantBackup: true},
		{name: "force", policy: domain.ConflictForce, wantResolution: "force", wantBody: "# demo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
			cfg := testConfig(root, "demo")
			mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)
			skill := filepath.Join(root, ".agents/skills/demo/SKILL.md")
			if err := os.WriteFile(skill, []byte("user edit"), 0o644); err != nil {
				t.Fatal(err)
			}
			cfg.Conflict = tt.policy
			// Upgrade forces the full install path even though the checksum is unchanged.
			result, err := i.Apply(context.Background(), domain.InstallPlan{
				Actions: []domain.PlanAction{{Kind: domain.ActionUpgrade, ID: "demo"}},
			}, cfg)
			wantChanged := 1
			if tt.policy == domain.ConflictSkip {
				wantChanged = 0 // nothing was written
			}
			if tt.wantErr == nil && result.Changed != wantChanged {
				t.Fatalf("changed = %d, want %d", result.Changed, wantChanged)
			}
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				if got := readText(t, skill); got != tt.wantBody {
					t.Fatalf("body = %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("Apply: %v", err)
			}
			if len(result.Conflicts) != 1 || result.Conflicts[0].Resolution != tt.wantResolution {
				t.Fatalf("conflicts = %+v", result.Conflicts)
			}
			if got := readText(t, skill); got != tt.wantBody {
				t.Fatalf("body = %q, want %q", got, tt.wantBody)
			}
			if tt.wantBackup {
				if got := readText(t, skill+".bak"); got != "user edit" {
					t.Fatalf("backup body = %q", got)
				}
			}
		})
	}
}

func TestApplyUnmanagedCollision(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
	cfg := testConfig(root, "demo")
	dest := filepath.Join(root, ".agents/skills/demo/SKILL.md")
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte("stranger"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, policy := range []domain.ConflictPolicy{domain.ConflictFail, domain.ConflictSkip} {
		cfg.Conflict = policy
		if _, err := i.Apply(context.Background(), installPlan(domain.ActionAdd, "demo"), cfg); !errors.Is(err, domain.ErrUnmanagedCollision) {
			t.Fatalf("policy %s: err = %v", policy, err)
		}
	}

	cfg.Conflict = domain.ConflictForce
	result := mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)
	if len(result.Conflicts) == 0 || result.Conflicts[0].Kind != domain.ConflictUnmanaged {
		t.Fatalf("conflicts = %+v", result.Conflicts)
	}
	if got := readText(t, dest); got != "# demo" {
		t.Fatalf("forced content = %q", got)
	}
}

func TestSetHarnessesUnknownAdapterIsUnmanaged(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root)
	i.SetHarnesses([]string{"mystery", "mystery"})
	result := mustApply(t, i, domain.InstallPlan{}, testConfig(root))
	if len(result.Unmanaged) != 1 || !strings.Contains(result.Unmanaged[0], "mystery") {
		t.Fatalf("unmanaged = %v", result.Unmanaged)
	}
}

func TestPreviewZeroActions(t *testing.T) {
	i := newInstaller(testcatalog.NewMemory(), t.TempDir())
	out, err := i.Preview(context.Background(), domain.InstallPlan{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "(no changes)") {
		t.Fatalf("preview = %q", out)
	}
}

func TestPreviewRendersActionDetails(t *testing.T) {
	i := newInstaller(testcatalog.NewMemory(), t.TempDir())
	out, err := i.Preview(context.Background(), domain.InstallPlan{Actions: []domain.PlanAction{
		{Kind: domain.ActionUpgrade, ID: "demo", From: "0.1.0", To: "0.2.0", Because: "newer"},
		{Kind: domain.ActionRemove, ID: "old"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"upgrade", "demo", "(0.1.0 -> 0.2.0)", "newer", "remove", "old"} {
		if !strings.Contains(out, want) {
			t.Errorf("preview missing %q: %q", want, out)
		}
	}
}

func TestRenderAdaptersCombinesTwoResources(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("alpha"), testResource("beta")), root, stubAdapter{})
	plan := domain.InstallPlan{Actions: []domain.PlanAction{
		{Kind: domain.ActionAdd, ID: "beta"},
		{Kind: domain.ActionAdd, ID: "alpha"},
	}}
	result := mustApply(t, i, plan, testConfig(root, "alpha", "beta"))
	if got := readText(t, filepath.Join(root, "AGENTS.md")); got != "# alpha\n# beta\n" {
		t.Fatalf("AGENTS.md = %q", got)
	}
	for _, e := range result.Installed {
		if !contains(e.Files, "AGENTS.md") {
			t.Errorf("%s missing AGENTS.md: %v", e.ID, e.Files)
		}
	}
}

func TestApplyLockfileRecordsFileHashes(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), testConfig(root, "demo"))

	lock, err := manifest.LoadLockfile(filepath.Join(root, ".agents/bagent.lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	res, ok := lock.Resources["demo"]
	if !ok {
		t.Fatal("demo missing from lockfile")
	}
	if res.Version != "0.1.0" || res.Checksum != "sum-demo" || res.Source.Catalog != "test" {
		t.Fatalf("locked resource = %+v", res)
	}
	if len(res.Files) != 3 {
		t.Fatalf("locked files = %+v", res.Files)
	}
	for _, f := range res.Files {
		sum, err := hash.File(filepath.Join(root, filepath.FromSlash(f.Path)))
		if err != nil {
			t.Fatalf("hash %s: %v", f.Path, err)
		}
		if sum != f.SHA256 {
			t.Errorf("%s hash = %s, want %s", f.Path, sum, f.SHA256)
		}
	}
}

func TestApplySyncsConfigFromInstalledState(t *testing.T) {
	root := t.TempDir()
	r := testResource("demo")
	r.Manifest.Dependencies = []domain.Dependency{{ID: "base"}}
	i := newInstaller(testcatalog.NewMemory(r), root, stubAdapter{})
	cfg := testConfig(root, "demo")
	cfg.Resources[0].Direct = false
	cfg.Resources = append(cfg.Resources, domain.SelectedResource{ID: "ghost", Direct: true})
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)

	got, err := manifest.LoadProject(filepath.Join(root, ".agents/config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]domain.SelectedResource{}
	for _, sel := range got.Resources {
		byID[sel.ID] = sel
	}
	if !byID["demo"].Direct {
		t.Error("demo should be marked direct from the installed entry")
	}
	if deps := byID["demo"].Dependencies; len(deps) != 1 || deps[0] != "base" {
		t.Errorf("demo dependencies = %v", deps)
	}
	if _, ok := byID["ghost"]; !ok {
		t.Error("unknown config resource should be preserved")
	}
}

func TestApplyResourceMissingContentFile(t *testing.T) {
	root := t.TempDir()
	r := testResource("broken")
	r.Manifest.Files = append(r.Manifest.Files, "missing.txt")
	i := newInstaller(testcatalog.NewMemory(r), root, stubAdapter{})
	_, err := i.Apply(context.Background(), installPlan(domain.ActionAdd, "broken"), testConfig(root, "broken"))
	if err == nil || !strings.Contains(err.Error(), "missing file") {
		t.Fatalf("err = %v", err)
	}
}

func TestApplyUnknownCatalogResource(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(), root)
	_, err := i.Apply(context.Background(), installPlan(domain.ActionAdd, "ghost"), testConfig(root))
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestApplyAddWithMissingManagedFileErrors(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
	cfg := testConfig(root, "demo")
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)
	if err := os.Remove(filepath.Join(root, ".agents/skills/demo/SKILL.md")); err != nil {
		t.Fatal(err)
	}
	_, err := i.Apply(context.Background(), installPlan(domain.ActionAdd, "demo"), cfg)
	if !errors.Is(err, domain.ErrManagedFileModified) {
		t.Fatalf("expected ErrManagedFileModified, got %v", err)
	}
}

func TestInstallRejectsTraversalFileName(t *testing.T) {
	root := t.TempDir()
	r := testResource("escape")
	r.Manifest.Files = []string{"../../../../escape.txt"}
	r.Content.Files = map[string][]byte{"../../../../escape.txt": []byte("x")}
	i := newInstaller(testcatalog.NewMemory(r), root, stubAdapter{})
	_, err := i.Apply(context.Background(), installPlan(domain.ActionAdd, "escape"), testConfig(root))
	if !errors.Is(err, domain.ErrPathTraversal) {
		t.Fatalf("expected ErrPathTraversal, got %v", err)
	}
}

type failingAdapter struct {
	err error
}

func (f failingAdapter) Name() string { return "failing" }

func (f failingAdapter) Capabilities() domain.Capabilities {
	return domain.Capabilities{Types: []domain.ResourceType{domain.TypeSkill}}
}

func (f failingAdapter) Render(context.Context, domain.Resource, domain.RenderConfig) ([]domain.OutputFile, error) {
	return nil, f.err
}

func TestRenderAdapterErrorPropagates(t *testing.T) {
	root := t.TempDir()
	boom := errors.New("boom")
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, failingAdapter{err: boom})
	_, err := i.Apply(context.Background(), installPlan(domain.ActionAdd, "demo"), testConfig(root, "demo"))
	if !errors.Is(err, boom) || !strings.Contains(err.Error(), "failing") {
		t.Fatalf("err = %v", err)
	}
}

type unmanagedAdapter struct{}

func (unmanagedAdapter) Name() string { return "unmanaged" }

func (unmanagedAdapter) Capabilities() domain.Capabilities { return domain.Capabilities{} }

func (unmanagedAdapter) Render(context.Context, domain.Resource, domain.RenderConfig) ([]domain.OutputFile, error) {
	return []domain.OutputFile{{Path: "IGNORED.md", Data: []byte("x"), Managed: false}}, nil
}

func TestRenderAdaptersIgnoresUnmanagedOutput(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, unmanagedAdapter{})
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), testConfig(root, "demo"))
	if _, err := os.Stat(filepath.Join(root, "IGNORED.md")); !os.IsNotExist(err) {
		t.Fatalf("unmanaged adapter output must not be written: %v", err)
	}
}

// Deleting the lockfile must not brick the project: manifest.json still records
// which paths bagent owns, so identical files are adopted and the lockfile is
// rebuilt instead of being reported as an unmanaged collision.
func TestApplyRecoversMissingLockfile(t *testing.T) {
	root := t.TempDir()
	c := testcatalog.NewMemory(testResource("demo"))
	i := newInstaller(c, root, stubAdapter{})
	cfg := testConfig(root, "demo")
	plan := domain.InstallPlan{Actions: []domain.PlanAction{{Kind: domain.ActionAdd, ID: "demo"}}}
	if _, err := i.Apply(context.Background(), plan, cfg); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, ".agents", "bagent.lock.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := i.Apply(context.Background(), plan, cfg); err != nil {
		t.Fatalf("apply with missing lockfile: %v", err)
	}
	lock, err := manifest.LoadLockfile(filepath.Join(root, ".agents", "bagent.lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := lock.Resources["demo"]; !ok {
		t.Fatalf("lockfile was not rebuilt: %+v", lock.Resources)
	}
}

// recoverSetup installs demo, then loses the lockfile (deleted or emptied)
// while leaving every file on disk.
func recoverSetup(t *testing.T, empty bool) (string, *Installer, domain.ProjectConfig, domain.InstallPlan) {
	t.Helper()
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
	cfg := testConfig(root, "demo")
	plan := domain.InstallPlan{Actions: []domain.PlanAction{{Kind: domain.ActionAdd, ID: "demo"}}}
	mustApply(t, i, plan, cfg)
	lockPath := filepath.Join(root, ".agents", "bagent.lock.json")
	if empty {
		if err := os.WriteFile(lockPath, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	} else if err := os.Remove(lockPath); err != nil {
		t.Fatal(err)
	}
	return root, i, cfg, plan
}

func TestApplyMissingLockfileRespectsUserEdits(t *testing.T) {
	for _, empty := range []bool{false, true} {
		name := "deleted lockfile"
		if empty {
			name = "empty lockfile"
		}
		t.Run(name+"/happy path adopts silently", func(t *testing.T) {
			root, i, cfg, plan := recoverSetup(t, empty)
			result := mustApply(t, i, plan, cfg)
			if len(result.Conflicts) != 0 {
				t.Fatalf("conflicts = %+v", result.Conflicts)
			}
			if body := readText(t, filepath.Join(root, ".agents/skills/demo/SKILL.md")); body != "# demo" {
				t.Fatalf("content = %q", body)
			}
			// A second apply after recovery is a no-op.
			again := mustApply(t, i, plan, cfg)
			if again.Changed != 0 || again.Rendered != 0 || len(again.Conflicts) != 0 {
				t.Fatalf("second apply = %+v", again)
			}
		})

		t.Run(name+"/fail refuses user edits", func(t *testing.T) {
			root, i, cfg, plan := recoverSetup(t, empty)
			path := filepath.Join(root, ".agents/skills/demo/SKILL.md")
			if err := os.WriteFile(path, []byte("user edit"), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := i.Apply(context.Background(), plan, cfg); !errors.Is(err, domain.ErrManagedFileModified) {
				t.Fatalf("err = %v, want ErrManagedFileModified", err)
			}
			if body := readText(t, path); body != "user edit" {
				t.Fatalf("user edit was lost: %q", body)
			}
		})

		t.Run(name+"/skip preserves and does not re-baseline", func(t *testing.T) {
			root, i, cfg, plan := recoverSetup(t, empty)
			path := filepath.Join(root, ".agents/skills/demo/SKILL.md")
			if err := os.WriteFile(path, []byte("user edit"), 0o644); err != nil {
				t.Fatal(err)
			}
			cfg.Conflict = domain.ConflictSkip
			result := mustApply(t, i, plan, cfg)
			found := false
			for _, c := range result.Conflicts {
				if c.Path == ".agents/skills/demo/SKILL.md" && c.Resolution == "skip" {
					found = true
				}
			}
			if !found {
				t.Fatalf("conflicts = %+v", result.Conflicts)
			}
			if body := readText(t, path); body != "user edit" {
				t.Fatalf("content = %q", body)
			}
			lock, err := manifest.LoadLockfile(filepath.Join(root, ".agents", "bagent.lock.json"))
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range lock.Resources["demo"].Files {
				if f.Path == ".agents/skills/demo/SKILL.md" && f.SHA256 == hash.Bytes([]byte("user edit")) {
					t.Fatal("user edit was re-baselined into the lockfile")
				}
			}
		})

		t.Run(name+"/backup restores managed content", func(t *testing.T) {
			root, i, cfg, plan := recoverSetup(t, empty)
			path := filepath.Join(root, ".agents/skills/demo/SKILL.md")
			if err := os.WriteFile(path, []byte("user edit"), 0o644); err != nil {
				t.Fatal(err)
			}
			cfg.Conflict = domain.ConflictBackup
			mustApply(t, i, plan, cfg)
			if body := readText(t, path); body != "# demo" {
				t.Fatalf("content = %q", body)
			}
			if body := readText(t, path+".bak"); body != "user edit" {
				t.Fatalf("backup = %q", body)
			}
		})
	}
}

// Removal after a lost lockfile is policy-governed: the default fail policy
// refuses because the file cannot be verified, force removes it.
func TestRemoveAfterMissingLockfile(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("demo")), root, stubAdapter{})
	cfg := testConfig(root, "demo")
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)
	if err := os.Remove(filepath.Join(root, ".agents", "bagent.lock.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := i.Apply(context.Background(), installPlan(domain.ActionRemove, "demo"), cfg); !errors.Is(err, domain.ErrManagedFileModified) {
		t.Fatalf("fail policy err = %v, want ErrManagedFileModified", err)
	}
	cfg.Conflict = domain.ConflictForce
	mustApply(t, i, installPlan(domain.ActionRemove, "demo"), cfg)
	if _, err := os.Stat(filepath.Join(root, ".agents/skills/demo/SKILL.md")); !os.IsNotExist(err) {
		t.Fatalf("file was not removed: %v", err)
	}
}

// Re-`init` plans Keep for already-installed resources, so recovery must also
// work through verifyKeep, not only through Add actions.
func TestApplyKeepRecoversMissingLockfile(t *testing.T) {
	t.Run("identical file is adopted without rewrite", func(t *testing.T) {
		root, i, cfg, _ := recoverSetup(t, false)
		result := mustApply(t, i, installPlan(domain.ActionKeep, "demo"), cfg)
		if len(result.Conflicts) != 0 || result.Changed != 0 {
			t.Fatalf("result = %+v", result)
		}
		lock, err := manifest.LoadLockfile(filepath.Join(root, ".agents", "bagent.lock.json"))
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := lock.Resources["demo"]; !ok {
			t.Fatal("lockfile was not rebuilt")
		}
	})
	t.Run("edited file is refused under fail", func(t *testing.T) {
		root, i, cfg, _ := recoverSetup(t, false)
		path := filepath.Join(root, ".agents/skills/demo/SKILL.md")
		if err := os.WriteFile(path, []byte("user edit"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := i.Apply(context.Background(), installPlan(domain.ActionKeep, "demo"), cfg); !errors.Is(err, domain.ErrManagedFileModified) {
			t.Fatalf("err = %v, want ErrManagedFileModified", err)
		}
	})
}

// Only resources that really live in the project-local catalog are marked
// local; dependencies resolved from the shared catalog are not.
func TestMarkLocalOnlyForProjectCatalog(t *testing.T) {
	root := t.TempDir()
	localRes, sharedRes := testResource("local-one"), testResource("shared-one")
	if err := manifest.SaveResource(filepath.Join(root, ".agents/fetched/general/skills/local-one"), localRes); err != nil {
		t.Fatal(err)
	}
	i := newInstaller(testcatalog.NewMemory(localRes, sharedRes), root, stubAdapter{})
	cfg := testConfig(root, "local-one", "shared-one")
	plan := domain.InstallPlan{Actions: []domain.PlanAction{
		{Kind: domain.ActionAdd, ID: "local-one"}, {Kind: domain.ActionAdd, ID: "shared-one"},
	}}
	mustApply(t, i, plan, cfg)
	entries, err := manifest.LoadInstalled(filepath.Join(root, ".agents", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]domain.InstalledEntry{}
	for _, e := range entries {
		byID[e.ID] = e
	}
	if !byID["local-one"].Local {
		t.Fatalf("project resource not marked local: %+v", entries)
	}
	if byID["shared-one"].Local {
		t.Fatalf("shared dependency marked local: %+v", entries)
	}
}

func TestLocalRemovalCleansManifests(t *testing.T) {
	root := t.TempDir()
	localRes := testResource("local-one")
	localDir := filepath.Join(root, ".agents/fetched/general/skills/local-one")
	if err := manifest.SaveResource(localDir, localRes); err != nil {
		t.Fatal(err)
	}
	i := newInstaller(testcatalog.NewMemory(localRes), root, stubAdapter{})
	cfg := testConfig(root, "local-one")
	mustApply(t, i, installPlan(domain.ActionAdd, "local-one"), cfg)
	mustApply(t, i, installPlan(domain.ActionRemove, "local-one"), cfg)
	if _, err := os.Stat(localDir); !os.IsNotExist(err) {
		t.Fatalf("local manifest was not cleaned up: %v", err)
	}
}

func TestSkippedLocalRemovalKeepsEntryAndManifest(t *testing.T) {
	root := t.TempDir()
	localRes := testResource("local-one")
	localDir := filepath.Join(root, ".agents/fetched/general/skills/local-one")
	if err := manifest.SaveResource(localDir, localRes); err != nil {
		t.Fatal(err)
	}
	i := newInstaller(testcatalog.NewMemory(localRes), root, stubAdapter{})
	cfg := testConfig(root, "local-one")
	mustApply(t, i, installPlan(domain.ActionAdd, "local-one"), cfg)
	path := filepath.Join(root, ".agents/skills/local-one/SKILL.md")
	if err := os.WriteFile(path, []byte("user edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg.Conflict = domain.ConflictSkip
	mustApply(t, i, installPlan(domain.ActionRemove, "local-one"), cfg)
	entries, err := manifest.LoadInstalled(filepath.Join(root, ".agents", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].ID != "local-one" {
		t.Fatalf("skipped removal should keep the entry: %+v", entries)
	}
	if _, err := os.Stat(filepath.Join(localDir, "manifest.yaml")); err != nil {
		t.Fatalf("local manifest should be kept: %v", err)
	}
}

// The local marker is derived from the project-local catalog and reconciled on
// every apply: a keep or a repair must neither clear nor miss it.
func TestLocalMarkerReconciled(t *testing.T) {
	root := t.TempDir()
	res := testResource("demo")
	i := newInstaller(testcatalog.NewMemory(res), root, stubAdapter{})
	cfg := testConfig(root, "demo")
	mustApply(t, i, installPlan(domain.ActionAdd, "demo"), cfg)
	localDir := filepath.Join(root, ".agents/fetched/general/skills/demo")
	if err := manifest.SaveResource(localDir, res); err != nil {
		t.Fatal(err)
	}
	readLocal := func() bool {
		t.Helper()
		entries, err := manifest.LoadInstalled(filepath.Join(root, ".agents", "manifest.json"))
		if err != nil || len(entries) != 1 {
			t.Fatalf("entries = %+v, %v", entries, err)
		}
		return entries[0].Local
	}
	mustApply(t, i, installPlan(domain.ActionKeep, "demo"), cfg)
	if !readLocal() {
		t.Fatal("keep did not reconcile the local marker")
	}
	if err := os.Remove(filepath.Join(root, ".agents/skills/demo/SKILL.md")); err != nil {
		t.Fatal(err)
	}
	mustApply(t, i, installPlan(domain.ActionUpgrade, "demo"), cfg)
	if !readLocal() {
		t.Fatal("repair cleared the local marker")
	}
	if err := os.RemoveAll(localDir); err != nil {
		t.Fatal(err)
	}
	mustApply(t, i, installPlan(domain.ActionKeep, "demo"), cfg)
	if readLocal() {
		t.Fatal("marker was not cleared after the local manifest disappeared")
	}
}
