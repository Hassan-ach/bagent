// Package bootstrap provides the default adapter set shared by the bagent and
// bgt binaries.
package bootstrap

import (
	"github.com/Hassan-ach/bagent/internal/adapters/agentsmd"
	"github.com/Hassan-ach/bagent/internal/adapters/claude"
	"github.com/Hassan-ach/bagent/internal/adapters/codex"
	"github.com/Hassan-ach/bagent/internal/adapters/cursor"
	"github.com/Hassan-ach/bagent/internal/adapters/gemini"
	"github.com/Hassan-ach/bagent/internal/adapters/generic"
	"github.com/Hassan-ach/bagent/internal/adapters/opencode"
	"github.com/Hassan-ach/bagent/internal/domain"
)

// Adapters returns all built-in harness adapters in deterministic order.
func Adapters() []domain.Adapter {
	return []domain.Adapter{
		agentsmd.New(),
		generic.New(),
		opencode.New(),
		claude.New(),
		codex.New(),
		cursor.New(),
		gemini.New(),
	}
}
