package opencode

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func TestRenderConfig(t *testing.T) {
	resources := []domain.Resource{
		resource(domain.TypeAgent),
		resource(domain.TypeCommand),
		resource(domain.TypeSkill),
		resource(domain.TypeRule),
	}
	resources[1].Manifest.ID = "aaa-command"
	resources[2].Manifest.ID = "zzz-skill"

	out, err := RenderConfig(resources)
	if err != nil {
		t.Fatalf("RenderConfig() error = %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("got %d outputs, want 1", len(out))
	}
	f := out[0]
	if f.Path != ".opencode/opencode.json" || f.Mode != 0644 || !f.Managed {
		t.Fatalf("unexpected output metadata: %+v", f)
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, f.Data); err != nil {
		t.Fatalf("cannot compact config: %v", err)
	}
	for _, want := range []string{`"id":"test-id"`, `"name":"Test name"`, `"version":"1.2.3"`, `"description":"colon: in description"`} {
		if !strings.Contains(compact.String(), want) {
			t.Errorf("config missing %q:\n%s", want, f.Data)
		}
	}
	// Entries are sorted by id within each group for deterministic output.
	a := strings.Index(string(f.Data), `"agents"`)
	c := strings.Index(string(f.Data), `"commands"`)
	s := strings.Index(string(f.Data), `"skills"`)
	r := strings.Index(string(f.Data), `"rules"`)
	if a < 0 || c < 0 || s < 0 || r < 0 || !(a < c && c < s && s < r) {
		t.Fatalf("unexpected group order:\n%s", f.Data)
	}

	var parsed map[string][]struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Version     string `json:"version"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(f.Data, &parsed); err != nil {
		t.Fatalf("config is not valid JSON: %v", err)
	}
	if len(parsed["agents"]) != 1 || len(parsed["commands"]) != 1 || len(parsed["skills"]) != 1 || len(parsed["rules"]) != 1 {
		t.Fatalf("unexpected groups: %+v", parsed)
	}

	resources[0].Manifest.ID = "mutated"
	if strings.Contains(string(f.Data), "mutated") {
		t.Fatal("RenderConfig output aliased input resource")
	}
}

func TestRenderConfigEmpty(t *testing.T) {
	out, err := RenderConfig(nil)
	if err != nil || len(out) != 1 || string(out[0].Data) != "{}\n" {
		t.Fatalf("RenderConfig(nil) = %+v, %v", out, err)
	}
}
