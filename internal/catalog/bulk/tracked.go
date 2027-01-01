package bulk

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Hassan-ach/bagent/internal/fsx"
)

func Forget(outputDir, relDir string) error {
	tracked, err := loadTracked(outputDir)
	if err != nil {
		return err
	}
	relDir = filepath.ToSlash(relDir)
	if _, ok := tracked.Resources[relDir]; !ok {
		return nil
	}
	delete(tracked.Resources, relDir)
	return saveTracked(outputDir, tracked)
}

func loadTracked(outputDir string) (trackedFile, error) {
	t := trackedFile{Version: 2, Resources: map[string]trackedResource{}}
	data, err := os.ReadFile(filepath.Join(outputDir, trackedFileName))
	if os.IsNotExist(err) {
		return t, nil
	}
	if err != nil {
		return t, err
	}
	var raw struct {
		Version   int                        `json:"version"`
		Resources map[string]json.RawMessage `json:"resources"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return t, fmt.Errorf("parse %s: %w", trackedFileName, err)
	}
	for dir, msg := range raw.Resources {
		var rec trackedResource
		if err := json.Unmarshal(msg, &rec); err == nil && rec.Files != nil {
			t.Resources[dir] = rec
			continue
		}
		var files []string
		if err := json.Unmarshal(msg, &files); err == nil {
			t.Resources[dir] = trackedResource{Files: files}
		}
	}
	return t, nil
}

func saveTracked(outputDir string, t trackedFile) error {
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	return fsx.WriteFile(outputDir, trackedFileName, append(data, '\n'), 0o644)
}

type trackedFile struct {
	Version   int                        `json:"version"`
	Resources map[string]trackedResource `json:"resources"`
}

type trackedResource struct {
	Files  []string `json:"files"`
	Source string   `json:"source"`
	Type   string   `json:"type"`
}
