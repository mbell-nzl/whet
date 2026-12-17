package cli_test

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mbell-nzl/whet/internal/cli"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRootCmd_NoArgs_PrintsHelp(t *testing.T) {
	cmd := cli.NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{})

	err := cmd.Execute()
	require.NoError(t, err)

	out := buf.String()
	assert.Contains(t, out, "whet")
	assert.Contains(t, out, "Usage:")
}

func TestRootCmd_HelpFlag_PrintsHelp(t *testing.T) {
	cmd := cli.NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"--help"})

	err := cmd.Execute()
	require.NoError(t, err)

	out := buf.String()
	assert.Contains(t, out, "Usage:")
}

func TestRootCmd_UnknownSubcommand_ExitsNonZero(t *testing.T) {
	cmd := cli.NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"nosuchwcommand"})

	err := cmd.Execute()
	assert.Error(t, err)
}

func TestRootCmd_DataDirFlag_Accepted(t *testing.T) {
	dir := t.TempDir()
	cmd := cli.NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	// Use "version" which skips DB open, so we just confirm no flag-parse error.
	cmd.SetArgs([]string{"--data-dir", dir, "version"})

	err := cmd.Execute()
	require.NoError(t, err)
}

func TestRootCmd_JsonFlag_Accepted(t *testing.T) {
	dir := t.TempDir()
	cmd := cli.NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"--json", "--data-dir", dir, "version"})

	err := cmd.Execute()
	require.NoError(t, err)

	out := buf.String()
	assert.True(t, strings.HasPrefix(strings.TrimSpace(out), "{"), "expected JSON output, got: %s", out)
}

func TestRootCmd_DataDirFromEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("WHET_DATA_DIR", dir)

	cmd := cli.NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"version"})

	err := cmd.Execute()
	require.NoError(t, err)
}

// TestRootCmd_SelfCheck_MissingRecord tests that a non-exempt command fails
// with a helpful message when no self record exists.
func TestRootCmd_SelfCheck_MissingRecord(t *testing.T) {
	dir := t.TempDir()
	cmd := cli.NewRootCmd()
	errBuf := new(bytes.Buffer)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(errBuf)

	// Register a non-exempt "ping" subcommand for testing.
	ping := &cobra.Command{
		Use:  "ping",
		RunE: func(_ *cobra.Command, _ []string) error { return nil },
	}
	cmd.AddCommand(ping)
	cmd.SetArgs([]string{"--data-dir", dir, "ping"})

	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, errBuf.String(), "whet init")
}

// TestRootCmd_SelfCheck_RecordExists tests that a non-exempt command succeeds
// when a self record exists.
func TestRootCmd_SelfCheck_RecordExists(t *testing.T) {
	dir := t.TempDir()

	// First, initialize.
	initCmd := cli.NewRootCmd()
	initCmd.SetOut(new(bytes.Buffer))
	initCmd.SetErr(new(bytes.Buffer))
	initCmd.SetArgs([]string{"--data-dir", dir, "init", "--name", "Test User"})
	require.NoError(t, initCmd.Execute())

	// Now run a non-exempt command — it should succeed.
	cmd := cli.NewRootCmd()
	errBuf := new(bytes.Buffer)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(errBuf)
	ping := &cobra.Command{
		Use:  "ping",
		RunE: func(_ *cobra.Command, _ []string) error { return nil },
	}
	cmd.AddCommand(ping)
	cmd.SetArgs([]string{"--data-dir", dir, "ping"})

	err := cmd.Execute()
	require.NoError(t, err)
}

// TestRootCmd_SelfCheck_MissingRecord_SingleOutput verifies the missing-self
// message appears exactly once in stderr (not duplicated by Cobra error printing).
func TestRootCmd_SelfCheck_MissingRecord_SingleOutput(t *testing.T) {
	dir := t.TempDir()
	cmd := cli.NewRootCmd()
	errBuf := new(bytes.Buffer)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(errBuf)

	ping := &cobra.Command{
		Use:  "ping",
		RunE: func(_ *cobra.Command, _ []string) error { return nil },
	}
	cmd.AddCommand(ping)
	cmd.SetArgs([]string{"--data-dir", dir, "ping"})

	err := cmd.Execute()
	require.Error(t, err)

	errOut := errBuf.String()
	count := strings.Count(strings.ToLower(errOut), "whet init")
	assert.Equal(t, 1, count, "expected 'whet init' exactly once, got %d occurrences in: %q", count, errOut)
}

// TestRootCmd_SelfCheck_ExemptCommands tests that exempt commands bypass the
// self-record check.
func TestRootCmd_SelfCheck_ExemptCommands(t *testing.T) {
	exemptCmds := [][]string{
		{"version"},
		{"init", "--help"},
		{"completion", "bash"},
	}

	for _, args := range exemptCmds {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			dir := t.TempDir()
			cmd := cli.NewRootCmd()
			cmd.SetOut(new(bytes.Buffer))
			cmd.SetErr(new(bytes.Buffer))
			cmd.SetArgs(append([]string{"--data-dir", dir}, args...))

			// These commands must not fail due to missing self record.
			err := cmd.Execute()
			// Some may error for other reasons (e.g., completion needs a shell),
			// but NOT due to missing self record.
			if err != nil {
				assert.NotContains(t, err.Error(), "whet init")
			}
		})
	}
}

// ---- wrapRunE tests ----

// TestWrapRunE_ClosesDBOnError verifies that wrapRunE closes and nils app.DB
// when the inner RunE function returns an error.
func TestWrapRunE_ClosesDBOnError(t *testing.T) {
	dir := t.TempDir()
	conn, err := db.Open(filepath.Join(dir, "whet.db"))
	require.NoError(t, err)

	app := cli.NewTestApp()
	app.DB = conn

	innerErr := errors.New("inner failure")
	cmd := cli.WrapRunECmd(app, func(_ *cobra.Command, _ []string) error {
		return innerErr
	})

	err = cmd.Execute()
	require.Error(t, err)
	assert.True(t, cli.AppDBIsNil(app), "app.DB should be nil after error")
}

// TestWrapRunE_DoesNotCloseDBOnSuccess verifies that wrapRunE leaves app.DB
// open when the inner RunE function returns nil (normal path).
func TestWrapRunE_DoesNotCloseDBOnSuccess(t *testing.T) {
	dir := t.TempDir()
	conn, err := db.Open(filepath.Join(dir, "whet.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	app := cli.NewTestApp()
	app.DB = conn

	cmd := cli.WrapRunECmd(app, func(_ *cobra.Command, _ []string) error {
		return nil
	})

	err = cmd.Execute()
	require.NoError(t, err)
	assert.False(t, cli.AppDBIsNil(app), "app.DB should remain open on success")
}

// TestWrapRunE_NilDBOnError verifies that wrapRunE handles app.DB == nil
// safely (no panic) when the inner RunE returns an error.
func TestWrapRunE_NilDBOnError(t *testing.T) {
	app := cli.NewTestApp() // app.DB is nil

	innerErr := errors.New("some error")
	cmd := cli.WrapRunECmd(app, func(_ *cobra.Command, _ []string) error {
		return innerErr
	})

	assert.NotPanics(t, func() {
		_ = cmd.Execute()
	}, "wrapRunE must not panic when app.DB is nil")
}
