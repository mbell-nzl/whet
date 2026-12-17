package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mbell-nzl/whet/internal/cli"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitCmd_Exists_AsSubcommand(t *testing.T) {
	cmd := cli.NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"init", "--help"})

	err := cmd.Execute()
	require.NoError(t, err)

	out := buf.String()
	assert.Contains(t, out, "init")
}

func TestInitCmd_NameFlag_CreatesRecord(t *testing.T) {
	dir := t.TempDir()
	cmd := cli.NewRootCmd()
	outBuf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	cmd.SetOut(outBuf)
	cmd.SetErr(errBuf)
	cmd.SetArgs([]string{"--data-dir", dir, "init", "--name", "Sam Rivera"})

	err := cmd.Execute()
	require.NoError(t, err)

	assert.Equal(t, "\u2713 Initialized whet for Sam Rivera.\n", outBuf.String())
	assert.Empty(t, errBuf.String())
}

func TestInitCmd_AlreadyInitialized_ExitsNonZero(t *testing.T) {
	dir := t.TempDir()

	// First init succeeds.
	cmd1 := cli.NewRootCmd()
	cmd1.SetOut(new(bytes.Buffer))
	cmd1.SetErr(new(bytes.Buffer))
	cmd1.SetArgs([]string{"--data-dir", dir, "init", "--name", "Sam Rivera"})
	require.NoError(t, cmd1.Execute())

	// Second init should fail.
	cmd2 := cli.NewRootCmd()
	errBuf := new(bytes.Buffer)
	cmd2.SetOut(new(bytes.Buffer))
	cmd2.SetErr(errBuf)
	cmd2.SetArgs([]string{"--data-dir", dir, "init", "--name", "Sam Rivera"})

	err := cmd2.Execute()
	require.Error(t, err)
	assert.Equal(t, "\u2717 Error: Database already initialized.\n", errBuf.String())
}

func TestInitCmd_EmptyName_ExitsNonZero(t *testing.T) {
	dir := t.TempDir()
	cmd := cli.NewRootCmd()
	errBuf := new(bytes.Buffer)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(errBuf)
	cmd.SetArgs([]string{"--data-dir", dir, "init", "--name", ""})

	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, strings.ToLower(errBuf.String()), "name")
}

func TestInitCmd_NoNameNoTTY_ExitsNonZero(t *testing.T) {
	// When stdin is piped (not a TTY) and --name is not provided,
	// the command should fail with a helpful message.
	dir := t.TempDir()
	cmd := cli.NewRootCmd()
	errBuf := new(bytes.Buffer)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(errBuf)
	cmd.SetArgs([]string{"--data-dir", dir, "init"})

	// In test environment stdin is not a TTY, so this should error.
	err := cmd.Execute()
	require.Error(t, err)
	combined := strings.ToLower(errBuf.String())
	assert.True(t,
		strings.Contains(combined, "--name") || strings.Contains(combined, "name"),
		"expected error message to mention --name, got: %s", errBuf.String(),
	)
}

// TestInitCmd_EmptyName_SingleErrorOutput verifies that passing --name ""
// emits the "name is required" message exactly once (not duplicated by Cobra).
func TestInitCmd_EmptyName_SingleErrorOutput(t *testing.T) {
	dir := t.TempDir()
	cmd := cli.NewRootCmd()
	errBuf := new(bytes.Buffer)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(errBuf)
	cmd.SetArgs([]string{"--data-dir", dir, "init", "--name", ""})

	err := cmd.Execute()
	require.Error(t, err)

	errOut := errBuf.String()
	count := strings.Count(strings.ToLower(errOut), "name is required")
	assert.Equal(t, 1, count, "expected 'name is required' exactly once, got %d occurrences in: %q", count, errOut)
}

// TestInitCmd_AlreadyInitialized_SingleErrorOutput verifies that re-running init
// against an initialized database emits "Database already initialized." exactly once.
func TestInitCmd_AlreadyInitialized_SingleErrorOutput(t *testing.T) {
	dir := t.TempDir()

	// First init succeeds.
	cmd1 := cli.NewRootCmd()
	cmd1.SetOut(new(bytes.Buffer))
	cmd1.SetErr(new(bytes.Buffer))
	cmd1.SetArgs([]string{"--data-dir", dir, "init", "--name", "Sam Rivera"})
	require.NoError(t, cmd1.Execute())

	// Second init should fail with the message exactly once.
	cmd2 := cli.NewRootCmd()
	errBuf := new(bytes.Buffer)
	cmd2.SetOut(new(bytes.Buffer))
	cmd2.SetErr(errBuf)
	cmd2.SetArgs([]string{"--data-dir", dir, "init", "--name", "Sam Rivera"})

	err := cmd2.Execute()
	require.Error(t, err)

	errOut := errBuf.String()
	count := strings.Count(strings.ToLower(errOut), "already initialized")
	assert.Equal(t, 1, count, "expected 'already initialized' exactly once, got %d occurrences in: %q", count, errOut)
}

// TestInitCmd_UsesSharedBootstrap verifies that whet init uses the same
// database path as non-exempt commands (shared bootstrap, no separate DB-open).
func TestInitCmd_UsesSharedBootstrap(t *testing.T) {
	dir := t.TempDir()

	// Init via root cmd which uses shared bootstrap.
	initCmd := cli.NewRootCmd()
	initCmd.SetOut(new(bytes.Buffer))
	initCmd.SetErr(new(bytes.Buffer))
	initCmd.SetArgs([]string{"--data-dir", dir, "init", "--name", "Bootstrap User"})
	require.NoError(t, initCmd.Execute())

	// A non-exempt command should find the self record in the same DB file.
	cmd2 := cli.NewRootCmd()
	errBuf2 := new(bytes.Buffer)
	cmd2.SetOut(new(bytes.Buffer))
	cmd2.SetErr(errBuf2)
	ping := &cobra.Command{
		Use:  "ping",
		RunE: func(_ *cobra.Command, _ []string) error { return nil },
	}
	cmd2.AddCommand(ping)
	cmd2.SetArgs([]string{"--data-dir", dir, "ping"})

	err := cmd2.Execute()
	require.NoError(t, err, "non-exempt command should find self record created by init: %s", errBuf2.String())
}
