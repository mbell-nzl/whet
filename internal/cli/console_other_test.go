package cli

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEnableUTF8Console_NoOpReturnsNil(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("unix no-op regression")
	}

	require.NoError(t, EnableUTF8Console())
}
