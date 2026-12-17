package display

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRendererColorCode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		renderer Renderer
		role     string
		want     string
	}{
		{name: "header", renderer: Renderer{Color: true}, role: "header", want: "\033[1;37m"},
		{name: "person-name", renderer: Renderer{Color: true}, role: "person-name", want: "\033[1;36m"},
		{name: "overdue", renderer: Renderer{Color: true}, role: "overdue", want: "\033[31m"},
		{name: "approaching", renderer: Renderer{Color: true}, role: "approaching", want: "\033[33m"},
		{name: "completed", renderer: Renderer{Color: true}, role: "completed", want: "\033[32m"},
		{name: "date", renderer: Renderer{Color: true}, role: "date", want: "\033[2m"},
		{name: "label", renderer: Renderer{Color: true}, role: "label", want: "\033[35m"},
		{name: "normal", renderer: Renderer{Color: true}, role: "normal", want: ""},
		{name: "unknown", renderer: Renderer{Color: true}, role: "unknown", want: ""},
		{name: "disabled", renderer: Renderer{Color: false}, role: "header", want: ""},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, tc.renderer.ColorCode(tc.role))
		})
	}
}

func TestRendererColorize(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		renderer Renderer
		role     string
		text     string
		want     string
	}{
		{
			name:     "enabled role wraps text",
			renderer: Renderer{Color: true},
			role:     "header",
			text:     "Status",
			want:     "\033[1;37mStatus\033[0m",
		},
		{
			name:     "enabled normal returns text",
			renderer: Renderer{Color: true},
			role:     "normal",
			text:     "Status",
			want:     "Status",
		},
		{
			name:     "enabled unknown returns text",
			renderer: Renderer{Color: true},
			role:     "unknown",
			text:     "Status",
			want:     "Status",
		},
		{
			name:     "disabled returns text",
			renderer: Renderer{Color: false},
			role:     "header",
			text:     "Status",
			want:     "Status",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, tc.renderer.Colorize(tc.role, tc.text))
		})
	}
}
