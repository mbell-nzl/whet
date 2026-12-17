package cli_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mbell-nzl/whet/internal/cli"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersionCmd_PrintsVersionString(t *testing.T) {
	cmd := cli.NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"version"})

	err := cmd.Execute()
	require.NoError(t, err)

	out := strings.TrimSpace(buf.String())
	assert.Contains(t, out, "v0.0.0-dev")
}

func TestVersionCmd_JsonFlag_PrintsJSON(t *testing.T) {
	cmd := cli.NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"version", "--json"})

	err := cmd.Execute()
	require.NoError(t, err)

	out := strings.TrimSpace(buf.String())
	var result map[string]string
	err = json.Unmarshal([]byte(out), &result)
	require.NoError(t, err, "expected valid JSON, got: %s", out)

	v, ok := result["version"]
	require.True(t, ok, "expected 'version' key in JSON output")
	assert.Equal(t, "v0.0.0-dev", v)
}

func TestVersionCmd_GlobalJsonFlag_PrintsJSON(t *testing.T) {
	dir := t.TempDir()
	cmd := cli.NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"--json", "--data-dir", dir, "version"})

	err := cmd.Execute()
	require.NoError(t, err)

	out := strings.TrimSpace(buf.String())
	var result map[string]string
	err = json.Unmarshal([]byte(out), &result)
	require.NoError(t, err, "expected valid JSON, got: %s", out)

	v, ok := result["version"]
	require.True(t, ok)
	assert.Equal(t, "v0.0.0-dev", v)
}
