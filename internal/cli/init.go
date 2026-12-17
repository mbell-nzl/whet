package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/spf13/cobra"
)

// newInitCmd creates the "whet init" subcommand.
func newInitCmd(app *App) *cobra.Command {
	var nameFlag string

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialise whet for the current user",
		Long:  "Create the whet data directory and set up the self Person record.",
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := resolveName(cmd, nameFlag)
			if err != nil {
				return renderError(cmd, err)
			}

			if err := openDB(app); err != nil {
				return err
			}
			defer func() { _ = app.DB.Close(); app.DB = nil }()

			repo := db.NewPersonRepository(app.DB)
			svc := core.NewPersonService(repo)

			person, err := svc.CreateSelf(cmd.Context(), name)
			if err != nil {
				if strings.Contains(err.Error(), "already initialized") {
					return renderMessageError(cmd, "Database already initialized.")
				}
				return renderError(cmd, err)
			}

			renderer := rendererForCommand(cmd)
			return renderSuccess(cmd, "Initialized whet for %s.", formatPersonName(renderer, person.Name))
		},
	}

	cmd.Flags().StringVar(&nameFlag, "name", "", "Your name (required for non-interactive use)")

	return cmd
}

// resolveName returns the name to use for the self record.
// It prefers --name flag, falls back to an interactive prompt when stdin is a
// terminal, and errors when neither is available.
func resolveName(cmd *cobra.Command, nameFlag string) (string, error) {
	if nameFlag != "" {
		trimmed := strings.TrimSpace(nameFlag)
		if trimmed == "" {
			return "", fmt.Errorf("name is required")
		}
		return trimmed, nil
	}

	// nameFlag was not provided — check for explicit empty string flag.
	if cmd.Flags().Lookup("name").Changed {
		return "", fmt.Errorf("name is required")
	}

	// No --name provided: try interactive prompt if stdin is a terminal.
	if isTerminal(os.Stdin) {
		fmt.Fprint(os.Stderr, "Enter your name: ")
		reader := bufio.NewReader(os.Stdin)
		line, err := reader.ReadString('\n')
		if err != nil {
			return "", fmt.Errorf("read name: %w", err)
		}
		name := strings.TrimSpace(line)
		if name == "" {
			return "", fmt.Errorf("name is required")
		}
		return name, nil
	}

	return "", fmt.Errorf("name is required: use --name \"Your Name\" or run interactively")
}

// isTerminal reports whether f is connected to a terminal.
func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}
