package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPersistentPreRunE_InitializesDisplay(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")
	configBody := "[display]\ncolor = true\nunicode = false\ndate_format = \"02 Jan 2006\"\n"
	require.NoError(t, os.WriteFile(configPath, []byte(configBody), 0o600))

	app := &App{}
	dataDir := dir
	cmd := &cobra.Command{Use: "version"}
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))

	err := persistentPreRunE(app, &dataDir)(cmd, nil)
	require.NoError(t, err)

	require.NotNil(t, app.Display)
	assert.False(t, app.Display.Color)
	assert.False(t, app.Display.Unicode)
	assert.Equal(t, "02 Jan 2006", app.Display.DateFormat)
}

func TestRenderError_UsesDisplayRenderer(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		renderer *display.Renderer
		want     string
	}{
		{
			name:     "unicode",
			renderer: &display.Renderer{Color: false, Unicode: true},
			want:     "\u2717 Error: boom\n",
		},
		{
			name:     "ascii",
			renderer: &display.Renderer{Color: false, Unicode: false},
			want:     "[!!] Error: boom\n",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			app := &App{Display: tc.renderer}
			errBuf := new(bytes.Buffer)
			cmd := &cobra.Command{Use: "test"}
			cmd.SetErr(errBuf)

			err := app.renderError(cmd, errors.New("boom"))
			require.Error(t, err)

			assert.True(t, IsRenderedError(err))
			assert.Equal(t, tc.want, errBuf.String())
		})
	}
}

func TestStreamRenderersForStreams_PerStreamColor(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		baseColor      bool
		stdoutTerminal bool
		stderrTerminal bool
		wantStdoutANSI bool
		wantStderrANSI bool
	}{
		{
			name:           "stdout pipe stderr tty",
			baseColor:      true,
			stdoutTerminal: false,
			stderrTerminal: true,
			wantStdoutANSI: false,
			wantStderrANSI: true,
		},
		{
			name:           "stdout tty stderr pipe",
			baseColor:      true,
			stdoutTerminal: true,
			stderrTerminal: false,
			wantStdoutANSI: true,
			wantStderrANSI: false,
		},
		{
			name:           "both piped",
			baseColor:      true,
			stdoutTerminal: false,
			stderrTerminal: false,
			wantStdoutANSI: false,
			wantStderrANSI: false,
		},
		{
			name:           "both tty",
			baseColor:      true,
			stdoutTerminal: true,
			stderrTerminal: true,
			wantStdoutANSI: true,
			wantStderrANSI: true,
		},
		{
			name:           "base color disabled",
			baseColor:      false,
			stdoutTerminal: true,
			stderrTerminal: true,
			wantStdoutANSI: false,
			wantStderrANSI: false,
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			renderers := buildStreamRenderers(
				display.Renderer{Color: tc.baseColor, Unicode: true},
				tc.stdoutTerminal,
				tc.stderrTerminal,
			)

			cmd := &cobra.Command{Use: "test"}
			stdout := new(bytes.Buffer)
			stderr := new(bytes.Buffer)
			cmd.SetOut(stdout)
			cmd.SetErr(stderr)
			cmd.SetContext(context.WithValue(context.Background(), displayContextKey{}, &renderers))

			require.NoError(t, renderSuccess(cmd, "ok"))
			require.NoError(t, renderWarning(cmd, "careful"))

			assert.Equal(t, tc.wantStdoutANSI, strings.Contains(stdout.String(), "\x1b["))
			assert.Equal(t, tc.wantStderrANSI, strings.Contains(stderr.String(), "\x1b["))
		})
	}
}

func TestPersistentPreRunE_ConsoleSetupFailureWarnsAndContinues(t *testing.T) {
	previous := enableUTF8Console
	enableUTF8Console = func() error {
		return errors.New("console boom")
	}
	t.Cleanup(func() {
		enableUTF8Console = previous
	})

	app := &App{}
	dataDir := t.TempDir()
	cmd := &cobra.Command{Use: "version"}
	cmd.SetOut(new(bytes.Buffer))
	errBuf := new(bytes.Buffer)
	cmd.SetErr(errBuf)

	err := persistentPreRunE(app, &dataDir)(cmd, nil)
	require.NoError(t, err)

	require.NotNil(t, app.Display)
	assert.Contains(t, errBuf.String(), "Warning: console boom")
}
