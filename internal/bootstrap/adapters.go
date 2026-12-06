// Package bootstrap provides the default adapter set shared by the bagent and
// bgt binaries.
package bootstrap

import (
	"github.com/bagi/bagent/internal/adapters/agentsmd"
	"github.com/bagi/bagent/internal/adapters/claude"
	"github.com/bagi/bagent/internal/adapters/codex"
	"github.com/bagi/bagent/internal/adapters/cursor"
	"github.com/bagi/bagent/internal/adapters/gemini"
	"github.com/bagi/bagent/internal/adapters/opencode"
	"github.com/bagi/bagent/internal/domain"
)

// Adapters returns all built-in harness adapters in deterministic order.
func Adapters() []domain.Adapter {
	return []domain.Adapter{
		agentsmd.New(),
		opencode.New(),
		claude.New(),
		codex.New(),
		cursor.New(),
		gemini.New(),
	}
}
