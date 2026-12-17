package display

import "github.com/mbell-nzl/whet/internal/config"

// Renderer holds immutable display settings copied from configuration.
type Renderer struct {
	Color      bool
	Unicode    bool
	DateFormat string
}

// NewRenderer copies display settings from the provided config.
func NewRenderer(cfg config.Config) Renderer {
	return Renderer{
		Color:      cfg.Color,
		Unicode:    cfg.Unicode,
		DateFormat: cfg.DateFormat,
	}
}
