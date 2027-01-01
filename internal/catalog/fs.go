package catalog

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/manifest"
)

type FSCatalog struct {
	name      string
	root      string
	resources map[string]domain.Resource
}

var _ domain.Catalog = (*FSCatalog)(nil)

func NewFS(root string) (*FSCatalog, error) {
	return NewFSWithSkip(root, nil)
}

// NewFSWithSkip loads resources below root, pruning directories for which
// skip returns true. It lets a caller treat a tree as a catalog while ignoring
// a nested subtree (for example a legacy .agents/fetched catalog).
func NewFSWithSkip(root string, skip func(path string) bool) (*FSCatalog, error) {
	c := &FSCatalog{name: "official", root: root, resources: map[string]domain.Resource{}}
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return c, nil
	}
	var dirs []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skip != nil && skip(path) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() != manifest.ManifestFile {
			return nil
		}
		dirs = append(dirs, filepath.Dir(path))
		return nil
	})
	if err != nil {
		return nil, err
	}
	resources, errs := loadResources(dirs)
	// Walk order decides which error is reported, as if loading were serial.
	for i, r := range resources {
		if errs[i] != nil {
			return nil, domain.NewCatalogLoadFailed(dirs[i], errs[i])
		}
		if r.Manifest.ID == "" {
			return nil, domain.NewInvalidManifest(fmt.Sprintf("resource at %s has no id", dirs[i]))
		}
		if _, exists := c.resources[r.Manifest.ID]; exists {
			return nil, domain.ErrCatalogDuplicateID(r.Manifest.ID)
		}
		c.resources[r.Manifest.ID] = r
	}
	return c, nil
}

// maxLoaders bounds the open files of a catalog load.
const maxLoaders = 8

// loadResources reads every directory; results keep the order of dirs.
func loadResources(dirs []string) ([]domain.Resource, []error) {
	resources, errs := make([]domain.Resource, len(dirs)), make([]error, len(dirs))
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(maxLoaders, runtime.GOMAXPROCS(0), len(dirs)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := int(next.Add(1)) - 1; i < len(dirs); i = int(next.Add(1)) - 1 {
				resources[i], errs[i] = manifest.LoadResource(dirs[i])
			}
		}()
	}
	wg.Wait()
	return resources, errs
}

func (c *FSCatalog) Name() string { return c.name }

func (c *FSCatalog) Root() string { return c.root }

func (c *FSCatalog) Get(_ context.Context, id string) (domain.Resource, error) {
	r, ok := c.resources[id]
	if !ok {
		return domain.Resource{}, domain.ErrResourceNotFound(id)
	}
	return r.Clone(), nil
}

func (c *FSCatalog) GetVersion(ctx context.Context, id, constraint string) (domain.Resource, error) {
	r, err := c.Get(ctx, id)
	if err != nil {
		return domain.Resource{}, err
	}
	return matchVersion(r, constraint)
}

func (c *FSCatalog) List(_ context.Context, f domain.ListFilter) ([]domain.Resource, error) {
	var out []domain.Resource
	for _, r := range c.resources {
		if matchesFilter(r, f) {
			out = append(out, r.Clone())
		}
	}
	sortByID(out)
	return out, nil
}

func (c *FSCatalog) Search(ctx context.Context, q domain.Query) ([]domain.SearchResult, error) {
	var out []domain.SearchResult
	for _, r := range c.resources {
		if len(q.Types) > 0 {
			found := false
			for _, t := range q.Types {
				if r.Manifest.Type == t {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		if q.Category != "" && r.Manifest.Category != q.Category {
			continue
		}
		if q.Tag != "" {
			found := false
			for _, tag := range r.Manifest.Tags {
				if tag == q.Tag {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		s := score(r, q.Text)
		if s > 0 {
			out = append(out, domain.SearchResult{Resource: r.Clone(), Score: s})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].Resource.Manifest.ID < out[j].Resource.Manifest.ID
		}
		return out[i].Score > out[j].Score
	})
	if q.Limit > 0 && len(out) > q.Limit {
		out = out[:q.Limit]
	}
	return out, nil
}

func (c *FSCatalog) Categories(_ context.Context) ([]domain.Category, error) {
	byPath := map[string]*domain.Category{}
	for _, r := range c.resources {
		cat, ok := byPath[r.Manifest.Category]
		if !ok {
			cat = &domain.Category{Path: r.Manifest.Category, Counts: map[domain.ResourceType]int{}}
			byPath[cat.Path] = cat
		}
		cat.Counts[r.Manifest.Type]++
	}
	out := make([]domain.Category, 0, len(byPath))
	for _, cat := range byPath {
		out = append(out, *cat)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

func (c *FSCatalog) Checksum(ctx context.Context, id string) (string, error) {
	r, err := c.Get(ctx, id)
	if err != nil {
		return "", err
	}
	return r.Origin.Checksum, nil
}
