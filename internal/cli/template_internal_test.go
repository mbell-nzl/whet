package cli

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteTemplateListHuman_Empty_ShowsHint(t *testing.T) {
	cmd := &cobra.Command{}
	stdout := new(bytes.Buffer)
	cmd.SetOut(stdout)

	err := writeTemplateListHuman(cmd, nil)
	require.NoError(t, err)
	// The hint now includes an actionable command (§3.1 empty state rule).
	assert.Contains(t, stdout.String(), "No templates found.")
	assert.Contains(t, stdout.String(), "whet template add")
}
