package adapters

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func TestFrontmatter(t *testing.T) {
	m := domain.Manifest{
		ID:          "skill-1",
		Name:        "Skill One",
		Version:     "1.0.0",
		Description: "line: one",
	}

	tests := []struct {
		name    string
		extra   []Field
		want    string
		notWant []string
	}{
		{
			name: "required metadata only",
			want: "---\nid: skill-1\nname: Skill One\nversion: 1.0.0\ndescription: \"line: one\"\n---\n",
		},
		{
			name:  "scalar and nested extras",
			extra: []Field{{Key: "mode", Value: "subagent"}, {Key: "permissions", Lines: []string{"bash: allow", "edit: deny"}}},
			want:  "---\nid: skill-1\nname: Skill One\nversion: 1.0.0\ndescription: \"line: one\"\nmode: subagent\npermissions:\n  bash: allow\n  edit: deny\n---\n",
		},
		{
			name:    "duplicate required key is ignored",
			extra:   []Field{{Key: "id", Value: "spoofed"}},
			want:    "---\nid: skill-1\nname: Skill One\nversion: 1.0.0\ndescription: \"line: one\"\n---\n",
			notWant: []string{"spoofed"},
		},
		{
			name:  "empty key is ignored",
			extra: []Field{{Key: "", Value: "ignored"}},
			want:  "---\nid: skill-1\nname: Skill One\nversion: 1.0.0\ndescription: \"line: one\"\n---\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Frontmatter(m, tc.extra...)
			if got != tc.want {
				t.Fatalf("Frontmatter() = %q, want %q", got, tc.want)
			}
			for _, s := range tc.notWant {
				if strings.Contains(got, s) {
					t.Errorf("Frontmatter() contains %q, want absence", s)
				}
			}
		})
	}
}

func TestScalar(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{`simple`, `simple`},
		{`foo.bar-1`, `foo.bar-1`},
		{``, `""`},
		{`line: one`, `"line: one"`},
		{`true`, `"true"`},
		{`123`, `"123"`},
		{` leading`, `" leading"`},
		{`- item`, `"- item"`},
		{`a#b`, `"a#b"`},
		{"line\nnext", `"line\nnext"`},
	}
	for _, tc := range tests {
		if got := Scalar(tc.in); got != tc.want {
			t.Errorf("Scalar(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSafeID(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{`simple-id`, `simple-id`},
		{`foo.bar`, `foo.bar`},
		{`../evil`, `evil`},
		{`a/b`, `a-b`},
		{`..`, `resource`},
		{`  spaced id  `, `spaced-id`},
	}
	for _, tc := range tests {
		if got := SafeID(tc.in); got != tc.want {
			t.Errorf("SafeID(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNewOutput(t *testing.T) {
	data := []byte("hello world")
	out, err := NewOutput("a/b/file.md", data)
	if err != nil {
		t.Fatalf("NewOutput() error = %v", err)
	}
	data[0] = 'X'
	if got := string(out.Data); got != "hello world" {
		t.Errorf("output aliases source buffer: got %q", got)
	}
	if out.Path != "a/b/file.md" || out.Mode != 0644 || !out.Managed {
		t.Errorf("unexpected output metadata: %+v", out)
	}
}

func TestNewOutputPathSafety(t *testing.T) {
	tests := []struct {
		name string
		path string
		ok   bool
	}{
		{"valid nested", "a/b/file.md", true},
		{"dot segment", "a/./file.md", true},
		{"empty", "", false},
		{"absolute", "/abs/file.md", false},
		{"parent", "../evil.md", false},
		{"embedded parent", "a/../b.md", false},
		{"backslash", `a\..\evil.md`, false},
		{"root", ".", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := NewOutput(tc.path, []byte("x"))
			if tc.ok && err != nil {
				t.Fatalf("NewOutput(%q) error = %v", tc.path, err)
			}
			if !tc.ok {
				if err == nil {
					t.Fatalf("NewOutput(%q) unexpectedly succeeded: %+v", tc.path, out)
				}
				if !errors.Is(err, domain.ErrPathTraversal) {
					t.Errorf("error = %v, want ErrPathTraversal", err)
				}
			}
		})
	}
}

func TestManagedMarker(t *testing.T) {
	if got, want := ManagedMarker("my-id"), "<!-- managed by bagent: my-id -->"; got != want {
		t.Errorf("ManagedMarker() = %q, want %q", got, want)
	}
}

func TestCheckSupport(t *testing.T) {
	caps := domain.Capabilities{
		Types:    []domain.ResourceType{domain.TypeRule, domain.TypeAgent},
		Features: []domain.Feature{domain.FeatureFrontmatter},
	}
	tests := []struct {
		name   string
		r      domain.Resource
		strict bool
		want   bool
	}{
		{name: "supported type", r: res(domain.TypeRule), strict: true},
		{name: "unsupported type strict", r: res(domain.TypeSkill), strict: true, want: true},
		{name: "unsupported type lenient", r: res(domain.TypeSkill), strict: false},
		{
			name:   "declared unsupported strategy strict",
			r:      withHarness(res(domain.TypeRule), domain.HarnessCapability{Name: "test", Strategy: domain.StrategyUnsupported}),
			strict: true,
			want:   true,
		},
		{
			name:   "declared unsupported strategy lenient",
			r:      withHarness(res(domain.TypeRule), domain.HarnessCapability{Name: "test", Strategy: domain.StrategyUnsupported}),
			strict: false,
		},
		{
			name:   "missing declared feature strict",
			r:      withHarness(res(domain.TypeRule), domain.HarnessCapability{Name: "test", Features: []domain.Feature{domain.FeatureTools}}),
			strict: true,
			want:   true,
		},
		{
			name:   "missing declared feature lenient",
			r:      withHarness(res(domain.TypeRule), domain.HarnessCapability{Name: "test", Features: []domain.Feature{domain.FeatureTools}}),
			strict: false,
		},
		{
			name:   "declared feature present",
			r:      withHarness(res(domain.TypeRule), domain.HarnessCapability{Name: "test", Features: []domain.Feature{domain.FeatureFrontmatter}}),
			strict: true,
		},
		{
			name:   "agent tool requirement without tool support strict",
			r:      withTools(res(domain.TypeAgent)),
			strict: true,
			want:   true,
		},
		{
			name:   "non-agent tool requirement is documentation only",
			r:      withTools(res(domain.TypeRule)),
			strict: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckSupport("test", caps, tc.r, tc.strict)
			if tc.want && !errors.Is(err, domain.ErrUnsupportedFeature) {
				t.Fatalf("CheckSupport() = %v, want ErrUnsupportedFeature", err)
			}
			if !tc.want && err != nil {
				t.Fatalf("CheckSupport() = %v, want nil", err)
			}
		})
	}
}

type fakeAdapter struct {
	name    string
	produce func(domain.Resource) []domain.OutputFile
	err     error
}

func (f *fakeAdapter) Name() string { return f.name }
func (f *fakeAdapter) Capabilities() domain.Capabilities {
	return domain.Capabilities{Types: []domain.ResourceType{domain.TypeSkill}}
}
func (f *fakeAdapter) Render(ctx context.Context, r domain.Resource, cfg domain.RenderConfig) ([]domain.OutputFile, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.produce == nil {
		return nil, nil
	}
	return f.produce(r), nil
}

func mustRegistry(t *testing.T, list ...domain.Adapter) *Registry {
	t.Helper()
	r, err := NewRegistry(list...)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestNewRegistry(t *testing.T) {
	r := mustRegistry(t, &fakeAdapter{name: "a"}, &fakeAdapter{name: "b"})
	if names := r.Names(); !reflect.DeepEqual(names, []string{"a", "b"}) {
		t.Fatalf("Names() = %v", names)
	}
	if _, err := NewRegistry(&fakeAdapter{name: "a"}, &fakeAdapter{name: "a"}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate error = %v, want ErrConflict", err)
	}
	if _, err := NewRegistry(nil); !errors.Is(err, ErrInvalidAdapter) {
		t.Fatalf("nil error = %v, want ErrInvalidAdapter", err)
	}
}

func TestRegistry(t *testing.T) {
	r := mustRegistry(t)
	if err := r.Register(&fakeAdapter{name: "a"}); err != nil {
		t.Fatalf("Register(a) error = %v", err)
	}
	for _, tc := range []struct {
		name string
		a    domain.Adapter
	}{
		{"duplicate", &fakeAdapter{name: "a"}},
		{"empty name", &fakeAdapter{name: ""}},
		{"nil", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := r.Register(tc.a); err == nil {
				t.Fatalf("Register(%v) unexpectedly succeeded", tc.a)
			}
		})
	}

	if err := r.Register(&fakeAdapter{name: "b"}); err != nil {
		t.Fatalf("Register(b) error = %v", err)
	}
	got, err := r.Get("a")
	if err != nil || got.Name() != "a" {
		t.Fatalf("Get(a) = %v, %v", got, err)
	}
	if _, err := r.Get("missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Get(missing) error = %v, want ErrNotFound", err)
	}
	if names := r.Names(); !reflect.DeepEqual(names, []string{"a", "b"}) {
		t.Fatalf("Names() = %v", names)
	}
	names := r.Names()
	names[0] = "mutated"
	if r.Names()[0] != "a" {
		t.Fatal("Names() returned an alias of internal state")
	}
}

func TestRenderAll(t *testing.T) {
	rs := []domain.Resource{res(domain.TypeSkill), res(domain.TypeSkill)}
	rs[1].Manifest.ID = "second"

	t.Run("distinct paths", func(t *testing.T) {
		r := mustRegistry(t)
		r.Register(&fakeAdapter{name: "one", produce: func(x domain.Resource) []domain.OutputFile {
			return []domain.OutputFile{{Path: "one/" + x.Manifest.ID + ".md", Data: []byte("one"), Mode: 0644, Managed: true}}
		}})
		r.Register(&fakeAdapter{name: "two", produce: func(x domain.Resource) []domain.OutputFile {
			return []domain.OutputFile{{Path: "two/" + x.Manifest.ID + ".md", Data: []byte("two"), Mode: 0644, Managed: true}}
		}})
		out, err := r.RenderAll(context.Background(), []string{"one", "two"}, rs, domain.RenderConfig{})
		if err != nil {
			t.Fatalf("RenderAll() error = %v", err)
		}
		if len(out) != 4 {
			t.Fatalf("got %d outputs, want 4", len(out))
		}
	})

	t.Run("duplicate paths", func(t *testing.T) {
		r := mustRegistry(t)
		produce := func(x domain.Resource) []domain.OutputFile {
			return []domain.OutputFile{{Path: "same.md", Data: []byte("x"), Mode: 0644, Managed: true}}
		}
		r.Register(&fakeAdapter{name: "one", produce: produce})
		r.Register(&fakeAdapter{name: "two", produce: produce})
		_, err := r.RenderAll(context.Background(), []string{"one", "two"}, rs, domain.RenderConfig{})
		if !errors.Is(err, domain.ErrConflict) {
			t.Fatalf("RenderAll() error = %v, want ErrConflict", err)
		}
	})

	t.Run("adapter error", func(t *testing.T) {
		r := mustRegistry(t)
		want := errors.New("boom")
		r.Register(&fakeAdapter{name: "one", err: want})
		_, err := r.RenderAll(context.Background(), []string{"one"}, rs, domain.RenderConfig{})
		if !errors.Is(err, want) {
			t.Fatalf("RenderAll() error = %v, want wrapped boom", err)
		}
	})

	t.Run("unknown adapter", func(t *testing.T) {
		r := mustRegistry(t)
		_, err := r.RenderAll(context.Background(), []string{"missing"}, rs, domain.RenderConfig{})
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("RenderAll() error = %v, want ErrNotFound", err)
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		r := mustRegistry(t)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := r.RenderAll(ctx, nil, rs, domain.RenderConfig{})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("RenderAll() error = %v, want context.Canceled", err)
		}
	})

	t.Run("empty names", func(t *testing.T) {
		r := mustRegistry(t)
		out, err := r.RenderAll(context.Background(), nil, rs, domain.RenderConfig{})
		if err != nil || len(out) != 0 {
			t.Fatalf("RenderAll() = %v, %v; want no outputs", out, err)
		}
	})
}

func res(t domain.ResourceType) domain.Resource {
	return domain.Resource{
		Manifest: domain.Manifest{
			ID:          "test-id",
			Name:        "Test name",
			Version:     "1.2.3",
			Type:        t,
			Description: "colon: in description",
		},
		Content: domain.Content{Body: "body text from canonical resource\n"},
	}
}

func withHarness(r domain.Resource, h domain.HarnessCapability) domain.Resource {
	r.Manifest.Compatibility.Harnesses = []domain.HarnessCapability{h}
	return r
}

func withTools(r domain.Resource) domain.Resource {
	r.Manifest.Requirements.Tools = []string{"bash"}
	return r
}
