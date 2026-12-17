package display

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRendererSymbol(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		renderer Renderer
		symbol   string
		want     string
	}{
		{name: "unicode success", renderer: Renderer{Unicode: true}, symbol: "success", want: "✓"},
		{name: "unicode error", renderer: Renderer{Unicode: true}, symbol: "error", want: "✗"},
		{name: "unicode warning", renderer: Renderer{Unicode: true}, symbol: "warning", want: "⚠"},
		{name: "unicode scheduled", renderer: Renderer{Unicode: true}, symbol: "scheduled", want: "◆"},
		{name: "unicode info", renderer: Renderer{Unicode: true}, symbol: "info", want: "●"},
		{name: "unicode birthday", renderer: Renderer{Unicode: true}, symbol: "birthday", want: "🎂"},
		{name: "unicode nodata", renderer: Renderer{Unicode: true}, symbol: "nodata", want: "○"},
		{name: "ascii success", renderer: Renderer{Unicode: false}, symbol: "success", want: "[OK]"},
		{name: "ascii error", renderer: Renderer{Unicode: false}, symbol: "error", want: "[!!]"},
		{name: "ascii warning", renderer: Renderer{Unicode: false}, symbol: "warning", want: "[!]"},
		{name: "ascii scheduled", renderer: Renderer{Unicode: false}, symbol: "scheduled", want: "[>]"},
		{name: "ascii info", renderer: Renderer{Unicode: false}, symbol: "info", want: "[-]"},
		{name: "ascii birthday", renderer: Renderer{Unicode: false}, symbol: "birthday", want: "[BD]"},
		{name: "ascii nodata", renderer: Renderer{Unicode: false}, symbol: "nodata", want: "[ ]"},
		{name: "unknown symbol", renderer: Renderer{Unicode: true}, symbol: "unknown", want: ""},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, tc.renderer.Symbol(tc.symbol))
		})
	}
}
