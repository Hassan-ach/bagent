package installer

import (
	"errors"
	"io/fs"
	"os"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/fsx"
	"github.com/Hassan-ach/bagent/internal/hash"
)

func checkWrite(root, rel string, data []byte, locked map[string]string, adopted map[string]bool, policy domain.ConflictPolicy) (*domain.Conflict, error) {
	path, err := fsx.SafePath(root, rel)
	if err != nil {
		return nil, err
	}
	if !fsx.Exists(path) {
		return nil, nil
	}
	expected, tracked := locked[rel]
	if !tracked {
		if adopted[rel] {

			current, readErr := os.ReadFile(path)
			if readErr == nil && string(current) == string(data) {
				return nil, nil
			}
			if readErr != nil && !errors.Is(readErr, fs.ErrNotExist) {
				return nil, readErr
			}
		} else {
			c := &domain.Conflict{Path: rel, Kind: domain.ConflictUnmanaged, Resolution: string(policy)}
			if policy == domain.ConflictForce {
				return c, nil
			}
			return c, domain.NewUnmanagedCollision(rel)
		}
		c := &domain.Conflict{Path: rel, Kind: domain.ConflictModified, Resolution: string(policy)}
		switch policy {
		case domain.ConflictFail:
			return c, domain.NewManagedFileModified(rel)
		case domain.ConflictSkip:

			locked[rel] = hash.Bytes(data)
			return c, nil
		case domain.ConflictBackup:
			if err := os.Rename(path, path+".bak"); err != nil {
				return nil, err
			}
			return c, nil
		default:
			return c, nil
		}
	}
	actual, err := hash.File(path)
	if err != nil {
		return nil, err
	}
	if actual == expected {
		return nil, nil
	}
	c := &domain.Conflict{Path: rel, Kind: domain.ConflictModified, Resolution: string(policy)}
	switch policy {
	case domain.ConflictFail:
		return c, domain.NewManagedFileModified(rel)
	case domain.ConflictSkip:
		return c, nil
	case domain.ConflictBackup:
		if err := os.Rename(path, path+".bak"); err != nil {
			return nil, err
		}
		return c, nil
	default:
		return c, nil
	}
}

func checkRemove(root, rel string, locked map[string]string, adopted map[string]bool, policy domain.ConflictPolicy) (*domain.Conflict, error) {
	path, err := fsx.SafePath(root, rel)
	if err != nil {
		return nil, err
	}
	if !fsx.Exists(path) {
		return nil, nil
	}
	expected, tracked := locked[rel]
	if !tracked {
		if adopted[rel] {

			c := &domain.Conflict{Path: rel, Kind: domain.ConflictModified, Resolution: string(policy)}
			if policy == domain.ConflictFail {
				return c, domain.NewManagedFileModified(rel)
			}
			return c, nil
		}
		return &domain.Conflict{Path: rel, Kind: domain.ConflictUnmanaged, Resolution: string(policy)}, domain.NewUnmanagedCollision(rel)
	}
	actual, err := hash.File(path)
	if err != nil {
		return nil, err
	}
	if actual == expected {
		return nil, nil
	}
	c := &domain.Conflict{Path: rel, Kind: domain.ConflictModified, Resolution: string(policy)}
	if policy == domain.ConflictFail {
		return c, domain.NewManagedFileModified(rel)
	}
	return c, nil
}

func adoptedFiles(entries []domain.InstalledEntry) map[string]bool {
	out := map[string]bool{}
	for _, e := range entries {
		for _, rel := range e.Files {
			out[rel] = true
		}
	}
	return out
}

func lockedFiles(l domain.Lockfile) map[string]string {
	out := map[string]string{}
	for _, r := range l.Resources {
		for _, f := range r.Files {
			out[f.Path] = f.SHA256
		}
	}
	return out
}
