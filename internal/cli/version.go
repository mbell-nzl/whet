package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

// Version is the application version. GoReleaser overrides this at build time
// via ldflags.
var Version = "v0.0.0-dev"

// newVersionCmd creates the "whet version" subcommand.
func newVersionCmd(app *App) *cobra.Command {
	var jsonFlag bool

	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print the whet version",
		Long:  "Print the whet version string and exit.",
		RunE: func(cmd *cobra.Command, args []string) error {
			useJSON := jsonFlag || app.JSONOutput
			if useJSON {
				out := map[string]string{"version": Version}
				enc := json.NewEncoder(cmd.OutOrStdout())
				return enc.Encode(out)
			}
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "whet %s\n", Version); err != nil {
				return fmt.Errorf("write version: %w", err)
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")

	return cmd
}
