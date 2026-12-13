package domain

import "context"

type Catalog interface {
	Name() string
	Get(ctx context.Context, id string) (Resource, error)
	GetVersion(ctx context.Context, id, constraint string) (Resource, error)
	List(ctx context.Context, f ListFilter) ([]Resource, error)
	Search(ctx context.Context, q Query) ([]SearchResult, error)
	Categories(ctx context.Context) ([]Category, error)
	Checksum(ctx context.Context, id string) (string, error)
}

type ListFilter struct {
	Type     ResourceType
	Category string
	Tag      string
}

type Query struct {
	Text     string
	Types    []ResourceType
	Category string
	Tag      string
	Limit    int
}

type SearchResult struct {
	Resource Resource
	Score    float64
}

type Category struct {
	Path        string
	Description string
	Counts      map[ResourceType]int
}
