package display

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mbell-nzl/whet/internal/config"
)

func TestNewRenderer(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		Color:      false,
		Unicode:    false,
		DateFormat: "02 Jan 2006",
	}

	renderer := NewRenderer(cfg)

	assert.Equal(t, Renderer{
		Color:      false,
		Unicode:    false,
		DateFormat: "02 Jan 2006",
	}, renderer)
}
