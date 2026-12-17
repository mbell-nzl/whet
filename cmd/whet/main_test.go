package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun_ErrorOutputSingleOwner(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		setup      func(*testing.T, string)
		wantStderr string
	}{
		{
			name:       "missing self record",
			args:       []string{"person", "list"},
			wantStderr: "\u2717 Error: Database not initialized. Run 'whet init' to set up.",
		},
		{
			name: "already initialized",
			args: []string{"init", "--name", "Existing User"},
			setup: func(t *testing.T, dir string) {
				t.Helper()

				stdout := new(bytes.Buffer)
				stderr := new(bytes.Buffer)

				exitCode := run([]string{"--data-dir", dir, "init", "--name", "Existing User"}, stdout, stderr)
				require.Equal(t, 0, exitCode)
				assert.Empty(t, stderr.String())
			},
			wantStderr: "\u2717 Error: Database already initialized.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.setup != nil {
				tt.setup(t, dir)
			}

			stdout := new(bytes.Buffer)
			stderr := new(bytes.Buffer)

			exitCode := run(append([]string{"--data-dir", dir}, tt.args...), stdout, stderr)

			assert.Equal(t, 1, exitCode)
			assert.Empty(t, stdout.String())
			assert.Equal(t, tt.wantStderr+"\n", stderr.String())
			assert.Equal(t, 1, strings.Count(stderr.String(), tt.wantStderr))
		})
	}
}
