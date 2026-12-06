package domain

import "context"

// Catalog is a source of canonical resources. Implementations include the
// filesystem catalog, a composite of catalogs, and an in-memory test double.
type Catalog interface {
	Name() string
	Get(ctx context.Context, id string) (Resource, error)
	GetVersion(ctx context.Context, id, constraint string) (Resource, error)
	List(ctx context.Context, f ListFilter) ([]Resource, error)
	Search(ctx context.Context, q Query) ([]SearchResult, error)
	Categories(ctx context.Context) ([]Category, error)
	Checksum(ctx context.Context, id string) (string, error)
}

// ListFilter narrows a catalog listing.
type ListFilter struct {
	Type     ResourceType
	Category string
	Tag      string
}

// Query is a fuzzy search request.
type Query struct {
	Text     string
	Types    []ResourceType
	Category string
	Tag      string
	Limit    int
}

// SearchResult pairs a resource with its relevance score.
type SearchResult struct {
	Resource Resource
	Score    float64
}

// Category describes one catalog category and its resource counts.
type Category struct {
	Path        string
	Description string
	Counts      map[ResourceType]int
}
