package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestResolveEditorCommand(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		configured string
		env        map[string]string
		want       string
	}{
		{
			name:       "config wins",
			configured: "code --wait",
			env: map[string]string{
				"EDITOR": "vim",
				"VISUAL": "nano",
			},
			want: "code --wait",
		},
		{
			name: "editor env fallback",
			env: map[string]string{
				"EDITOR": "nvim",
				"VISUAL": "nano",
			},
			want: "nvim",
		},
		{
			name: "visual env fallback",
			env: map[string]string{
				"VISUAL": "nano",
			},
			want: "nano",
		},
		{
			name: "default vi",
			env:  map[string]string{},
			want: "vi",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := ResolveEditorCommand(tc.configured, func(key string) string {
				return tc.env[key]
			})

			assert.Equal(t, tc.want, got)
		})
	}
}

func TestSplitCommandLine(t *testing.T) {
	t.Parallel()

	got, err := splitCommandLine(`code --wait "C:\Program Files\Editor\editor.exe"`)

	assert.NoError(t, err)
	assert.Equal(t, []string{"code", "--wait", `C:\Program Files\Editor\editor.exe`}, got)
}

func TestSplitCommandLine_UnclosedQuote(t *testing.T) {
	t.Parallel()

	_, err := splitCommandLine(`code --wait "broken`)

	assert.ErrorContains(t, err, "unterminated quote")
}
