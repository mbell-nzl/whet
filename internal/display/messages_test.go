package display

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRendererRenderSuccess(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		renderer Renderer
		want     string
	}{
		{
			name:     "unicode without color",
			renderer: Renderer{Color: false, Unicode: true},
			want:     "\u2713 Person added: Alex Chen (report)\n",
		},
		{
			name:     "ascii without color",
			renderer: Renderer{Color: false, Unicode: false},
			want:     "[OK] Person added: Alex Chen (report)\n",
		},
		{
			name:     "unicode with color",
			renderer: Renderer{Color: true, Unicode: true},
			want:     "\033[32m\u2713\033[0m Person added: Alex Chen (report)\n",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer
			err := tc.renderer.RenderSuccess(&buf, "Person added: %s (%s)", "Alex Chen", "report")
			require.NoError(t, err)

			assert.Equal(t, tc.want, buf.String())
		})
	}
}

func TestRendererRenderError(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		renderer Renderer
		want     string
	}{
		{
			name:     "unicode without color",
			renderer: Renderer{Color: false, Unicode: true},
			want:     "\u2717 Error: boom\n",
		},
		{
			name:     "ascii without color",
			renderer: Renderer{Color: false, Unicode: false},
			want:     "[!!] Error: boom\n",
		},
		{
			name:     "unicode with color",
			renderer: Renderer{Color: true, Unicode: true},
			want:     "\033[31m\u2717\033[0m Error: boom\n",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer
			err := tc.renderer.RenderError(&buf, "boom")
			require.NoError(t, err)

			assert.Equal(t, tc.want, buf.String())
		})
	}
}

func TestRendererRenderWarning(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		renderer Renderer
		want     string
	}{
		{
			name:     "unicode without color",
			renderer: Renderer{Color: false, Unicode: true},
			want:     "\u26a0 Warning: check this\n",
		},
		{
			name:     "ascii without color",
			renderer: Renderer{Color: false, Unicode: false},
			want:     "[!] Warning: check this\n",
		},
		{
			name:     "unicode with color",
			renderer: Renderer{Color: true, Unicode: true},
			want:     "\033[33m\u26a0\033[0m Warning: check this\n",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer
			err := tc.renderer.RenderWarning(&buf, "check %s", "this")
			require.NoError(t, err)

			assert.Equal(t, tc.want, buf.String())
		})
	}
}
