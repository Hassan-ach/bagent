// Package hash provides deterministic SHA-256 hashing for files and
// directories. SHA-256 comes from the standard library, avoiding an external
// dependency while satisfying the spec's content-hash requirement.
package hash

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// Bytes returns the hex SHA-256 of b.
func Bytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// File returns the hex SHA-256 of the file at path.
func File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Dir returns a deterministic hash over every regular file below dir.
// File names are part of the hash, so renames change it.
func Dir(dir string) (string, error) {
	type entry struct {
		path string
		hash string
	}
	var entries []entry
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		h, err := File(path)
		if err != nil {
			return err
		}
		entries = append(entries, entry{filepath.ToSlash(rel), h})
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].path < entries[j].path })
	h := sha256.New()
	for _, e := range entries {
		_, _ = io.WriteString(h, e.path+"\x00"+e.hash+"\n")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
