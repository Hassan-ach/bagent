package bootstrap

import (
	"github.com/Hassan-ach/bagent/internal/adapters/agentsmd"
	"github.com/Hassan-ach/bagent/internal/adapters/claude"
	"github.com/Hassan-ach/bagent/internal/adapters/codex"
	"github.com/Hassan-ach/bagent/internal/adapters/cursor"
	"github.com/Hassan-ach/bagent/internal/adapters/gemini"
	"github.com/Hassan-ach/bagent/internal/adapters/opencode"
	"github.com/Hassan-ach/bagent/internal/domain"
)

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
