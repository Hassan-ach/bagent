package adapters

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
)

var ErrInvalidAdapter = errors.New("invalid adapter")

type Field struct {
	Key   string
	Value string
	Lines []string
}

func Frontmatter(m domain.Manifest, extra ...Field) string {
	var b strings.Builder
	b.WriteString("---\n")
	writeField(&b, Field{Key: "id", Value: m.ID})
	writeField(&b, Field{Key: "name", Value: m.Name})
	writeField(&b, Field{Key: "version", Value: m.Version})
	writeField(&b, Field{Key: "description", Value: m.Description})
	for _, f := range extra {
		switch f.Key {
		case "", "id", "name", "version", "description":
			continue
		}
		writeField(&b, f)
	}
	b.WriteString("---\n")
	return b.String()
}

func writeField(b *strings.Builder, f Field) {
	if f.Key == "" {
		return
	}
	if len(f.Lines) > 0 {
		b.WriteString(f.Key + ":\n")
		for _, line := range f.Lines {
			b.WriteString("  " + line + "\n")
		}
		return
	}
	b.WriteString(f.Key + ": " + Scalar(f.Value) + "\n")
}

func Scalar(s string) string {
	if s == "" || strings.TrimSpace(s) != s {
		return strconv.Quote(s)
	}
	switch strings.ToLower(s) {
	case "true", "false", "null", "yes", "no", "on", "off", "~":
		return strconv.Quote(s)
	}
	if _, err := strconv.ParseFloat(s, 64); err == nil {
		return strconv.Quote(s)
	}
	if strings.ContainsAny(s[:1], "-?!&*#{}[],|>'\"%@`") {
		return strconv.Quote(s)
	}
	for i := 0; i < len(s); i++ {
		if strings.ContainsRune(":#{}[],&*!|>'\"%@`\\\n\r\t", rune(s[i])) {
			return strconv.Quote(s)
		}
	}
	return s
}

func ManagedMarker(id string) string {
	return "<!-- managed by bagent: " + id + " -->"
}

func SafeID(id string) string {
	var b strings.Builder
	prevDot := false
	for _, r := range strings.TrimSpace(id) {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
			prevDot = false
		case r == '.':
			if b.Len() > 0 && !prevDot {
				b.WriteRune('.')
				prevDot = true
			}
		default:
			if b.Len() > 0 {
				b.WriteRune('-')
				prevDot = false
			}
		}
	}
	out := strings.Trim(b.String(), ".-")
	if out == "" {
		return "resource"
	}
	return out
}

func NewOutput(p string, data []byte) (domain.OutputFile, error) {
	if err := validatePath(p); err != nil {
		return domain.OutputFile{}, err
	}
	return domain.OutputFile{
		Path:    p,
		Data:    append([]byte(nil), data...),
		Mode:    fs.FileMode(0644),
		Managed: true,
	}, nil
}

func validatePath(p string) error {
	if p == "" || p == "." || strings.ContainsRune(p, 0) || strings.Contains(p, `\`) {
		return fmt.Errorf("invalid output path %q: %w", p, domain.ErrPathTraversal)
	}
	if path.IsAbs(p) {
		return fmt.Errorf("absolute output path %q: %w", p, domain.ErrPathTraversal)
	}
	for _, segment := range strings.Split(p, "/") {
		if segment == ".." {
			return fmt.Errorf("output path %q escapes project root: %w", p, domain.ErrPathTraversal)
		}
	}
	if cleaned := path.Clean(p); cleaned == "." || strings.HasPrefix(cleaned, "../") {
		return fmt.Errorf("output path %q escapes project root: %w", p, domain.ErrPathTraversal)
	}
	return nil
}

// CheckSupport enforces explicit capability declarations. In strict mode an
// unsupported type, an unsupported strategy, or a required feature the adapter
// does not declare yields domain.ErrUnsupportedFeature. In lenient mode the
// caller should degrade gracefully while preserving required metadata.
func CheckSupport(adapter string, caps domain.Capabilities, r domain.Resource, strict bool) error {
	typ := r.Manifest.Type
	if !caps.Supports(typ) {
		if strict {
			return fmt.Errorf("%s: resource type %q: %w", adapter, typ, domain.ErrUnsupportedFeature)
		}
		return nil
	}
	if !strict {
		return nil
	}
	for _, h := range r.Manifest.Compatibility.Harnesses {
		if !matchesHarness(adapter, h.Name) {
			continue
		}
		if h.Strategy == domain.StrategyUnsupported {
			return fmt.Errorf("%s: harness capability for %q declares unsupported strategy: %w", adapter, typ, domain.ErrUnsupportedFeature)
		}
		for _, f := range h.Features {
			if !caps.SupportsFeature(f) {
				return fmt.Errorf("%s: feature %q required by %q: %w", adapter, f, typ, domain.ErrUnsupportedFeature)
			}
		}
	}

	if typ == domain.TypeAgent && len(r.Manifest.Requirements.Tools) > 0 && !caps.SupportsFeature(domain.FeatureTools) {
		return fmt.Errorf("%s: feature %q required by %q: %w", adapter, domain.FeatureTools, typ, domain.ErrUnsupportedFeature)
	}
	return nil
}

func matchesHarness(adapter, declared string) bool {
	if strings.EqualFold(adapter, declared) {
		return true
	}
	switch adapter {
	case "agentsmd":
		return strings.EqualFold(declared, "agents.md")
	case "claude":
		return strings.EqualFold(declared, "claude-code")
	case "gemini":
		return strings.EqualFold(declared, "gemini-cli")
	default:
		return false
	}
}

type Registry struct {
	adapters map[string]domain.Adapter
}

// NewRegistry builds a registry from adapters. Names must be non-empty and
// unique.
func NewRegistry(adapters ...domain.Adapter) (*Registry, error) {
	r := &Registry{adapters: make(map[string]domain.Adapter, len(adapters))}
	for _, a := range adapters {
		if err := r.Register(a); err != nil {
			return nil, err
		}
	}
	return r, nil
}

func (r *Registry) Register(a domain.Adapter) error {
	if a == nil {
		return fmt.Errorf("register adapter: nil adapter: %w", ErrInvalidAdapter)
	}
	name := strings.TrimSpace(a.Name())
	if name == "" {
		return fmt.Errorf("register adapter: empty name: %w", ErrInvalidAdapter)
	}
	if r.adapters == nil {
		r.adapters = make(map[string]domain.Adapter)
	}
	if _, exists := r.adapters[name]; exists {
		return fmt.Errorf("register adapter %q: duplicate name: %w", name, domain.ErrConflict)
	}
	r.adapters[name] = a
	return nil
}

func (r *Registry) Get(name string) (domain.Adapter, error) {
	if r == nil {
		return nil, fmt.Errorf("get adapter %q: %w", name, domain.ErrNotFound)
	}
	a, ok := r.adapters[name]
	if !ok {
		return nil, fmt.Errorf("get adapter %q: %w", name, domain.ErrNotFound)
	}
	return a, nil
}

func (r *Registry) Names() []string {
	if r == nil {
		return []string{}
	}
	names := make([]string, 0, len(r.adapters))
	for name := range r.adapters {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (r *Registry) RenderAll(ctx context.Context, names []string, resources []domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("render all: %w", err)
	}
	out := make([]domain.OutputFile, 0)
	seen := make(map[string]struct{})
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("render all with %q: %w", name, err)
		}
		a, err := r.Get(name)
		if err != nil {
			return nil, fmt.Errorf("render all: %w", err)
		}
		for _, res := range resources {
			files, err := a.Render(ctx, res, cfg)
			if err != nil {
				return nil, fmt.Errorf("render all: adapter %q resource %q: %w", name, res.Manifest.ID, err)
			}
			for _, f := range files {
				if _, exists := seen[f.Path]; exists {
					return nil, fmt.Errorf("render all: duplicate output path %q: %w", f.Path, domain.ErrConflict)
				}
				seen[f.Path] = struct{}{}
				copied := f
				copied.Data = append([]byte(nil), f.Data...)
				out = append(out, copied)
			}
		}
	}
	return out, nil
}
