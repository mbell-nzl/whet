// Package cli implements the Cobra-based command-line interface for whet.
package cli

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/mbell-nzl/whet/internal/config"
	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
)

// App holds runtime dependencies shared by all subcommands.
type App struct {
	// JSONOutput is true when the --json global flag is set.
	JSONOutput bool

	// Cfg is the loaded configuration. Available after PersistentPreRunE.
	Cfg config.Config

	// Display is the configured human-output renderer. Available after
	// PersistentPreRunE.
	Display *display.Renderer

	// DB is the open database handle. Available after PersistentPreRunE
	// (only for commands that require it).
	DB *sql.DB
}

type displayContextKey struct{}

type commandRenderers struct {
	stdout display.Renderer
	stderr display.Renderer
}

type renderedError struct {
	err error
}

var enableUTF8Console = EnableUTF8Console

func (e *renderedError) Error() string {
	return e.err.Error()
}

func (e *renderedError) Unwrap() error {
	return e.err
}

// exemptCommands is the set of top-level subcommand names that:
//   - do not need a database connection, AND
//   - do not require a self record to exist.
var exemptCommands = map[string]bool{
	"version":    true,
	"completion": true,
	"init":       true,
	"help":       true,
}

// isExempt returns true if the command should skip DB open and self-record
// checks. The root command (invoked with no subcommand) is exempt because it
// only prints help. Named subcommands are exempt when they appear in the
// exemptCommands map or have an exempt ancestor (e.g. "completion bash").
func isExempt(cmd *cobra.Command) bool {
	// Root command has no parent — exempt (just prints help).
	if cmd.Parent() == nil {
		return true
	}
	// Walk the command chain looking for an exempt name.
	for c := cmd; c != nil && c.Parent() != nil; c = c.Parent() {
		if exemptCommands[c.Name()] {
			return true
		}
	}
	return false
}

// openDB is a shared helper that opens the whet database for the given app.
// It sets app.DB and returns the connection. Callers are responsible for
// closing the connection (PersistentPostRunE handles this for normal commands).
func openDB(app *App) error {
	dbPath := filepath.Join(app.Cfg.DataDir, "whet.db")
	conn, err := db.Open(dbPath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	app.DB = conn
	return nil
}

func markErrorRendered(err error) error {
	if err == nil {
		return nil
	}
	if IsRenderedError(err) {
		return err
	}
	return &renderedError{err: err}
}

func renderError(cmd *cobra.Command, err error) error {
	_ = stderrRendererForCommand(cmd).RenderError(cmd.ErrOrStderr(), "%v", err)
	return markErrorRendered(err)
}

func renderMessageError(cmd *cobra.Command, msg string) error {
	_ = stderrRendererForCommand(cmd).RenderError(cmd.ErrOrStderr(), "%s", msg)
	return markErrorRendered(fmt.Errorf("%s", msg))
}

func renderSuccess(cmd *cobra.Command, format string, args ...any) error {
	return rendererForCommand(cmd).RenderSuccess(cmd.OutOrStdout(), format, args...)
}

func renderWarning(cmd *cobra.Command, format string, args ...any) error {
	return stderrRendererForCommand(cmd).RenderWarning(cmd.ErrOrStderr(), format, args...)
}

// NewRootCmd builds and returns the root Cobra command with all subcommands
// registered. It is safe to call multiple times (e.g. in tests).
func NewRootCmd() *cobra.Command {
	app := &App{}
	var dataDir string

	root := &cobra.Command{
		Use:   "whet",
		Short: "A local-first manager 1:1 tracking tool",
		Long: `whet is a privacy-respecting CLI for managers to track the growth
and development of the people they work with.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		// No Run/RunE — invoking with no subcommand prints help.
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
		PersistentPreRunE:  persistentPreRunE(app, &dataDir),
		PersistentPostRunE: persistentPostRunE(app),
	}

	// Global persistent flags.
	root.PersistentFlags().StringVar(&dataDir, "data-dir", "", "Path to whet data directory (overrides WHET_DATA_DIR)")
	root.PersistentFlags().BoolVar(&app.JSONOutput, "json", false, "Output results as JSON")

	registerRootSubcommands(root, app)
	return root
}

func registerRootSubcommands(root *cobra.Command, app *App) {
	root.AddCommand(newVersionCmd(app))
	root.AddCommand(newInitCmd(app))
	root.AddCommand(newPersonCmd(app))
	root.AddCommand(newExportCmd(app))
	root.AddCommand(newImportCmd(app))
	root.AddCommand(newContextCmd(app))
	root.AddCommand(newNoteCmd(app))
	root.AddCommand(newGoalCmd(app))
	root.AddCommand(newActionsCmd(app))
	root.AddCommand(newTopicCmd(app))
	root.AddCommand(newTemplateCmd(app))
	root.AddCommand(newOnboardingCmd(app))
	root.AddCommand(newMeetCmd(app))
	root.AddCommand(newPrepCmd(app))
	root.AddCommand(newStatusCmd(app))
	root.AddCommand(newWebCmd(app))
	root.AddCommand(newInitiativeCmd(app))
	root.AddCommand(newGrowthCmd(app))
	root.AddCommand(newGrowCmd(app))
}

func persistentPreRunE(app *App, dataDir *string) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(*dataDir)
		if err != nil {
			return fmt.Errorf("load config: %w", err)
		}
		app.Cfg = cfg
		renderers := buildRenderer(cmd, cfg)
		app.Display = &renderers.stdout
		cmd.SetContext(context.WithValue(commandContext(cmd), displayContextKey{}, renderers))
		if err := enableUTF8Console(); err != nil {
			_ = renderWarning(cmd, "%v", err)
		}

		if err := config.InitDataDir(cfg.DataDir); err != nil {
			return fmt.Errorf("init data dir: %w", err)
		}
		if isExempt(cmd) {
			return nil
		}
		if err := openDB(app); err != nil {
			return err
		}
		if err := requireSelf(cmd, app.DB); err != nil {
			_ = app.DB.Close()
			app.DB = nil
			return err
		}
		return nil
	}
}

func persistentPostRunE(app *App) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		if app.DB == nil {
			return nil
		}
		if err := app.DB.Close(); err != nil {
			return fmt.Errorf("close database: %w", err)
		}
		app.DB = nil
		return nil
	}
}

// wrapRunE wraps a RunE function to guarantee that app.DB is closed (and
// set to nil) when the inner function returns an error. On success (nil
// return) the DB is left open for PersistentPostRunE to close normally.
// If app.DB is nil the wrapper is a safe no-op.
func wrapRunE(app *App, fn func(*cobra.Command, []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		err := fn(cmd, args)
		if err != nil && app.DB != nil {
			_ = app.DB.Close()
			app.DB = nil
		}
		return err
	}
}

// requireSelf checks that a self Person record exists. If not, it prints a
// message to stderr and returns an error so the command exits with code 1.
func requireSelf(cmd *cobra.Command, conn *sql.DB) error {
	repo := db.NewPersonRepository(conn)
	svc := core.NewPersonService(repo)

	self, err := svc.GetSelf(cmd.Context())
	if err != nil {
		return fmt.Errorf("check self record: %w", err)
	}
	if self == nil {
		return renderMessageError(cmd, "Database not initialized. Run 'whet init' to set up.")
	}
	return nil
}

func buildRenderer(cmd *cobra.Command, cfg config.Config) *commandRenderers {
	renderers := buildStreamRenderers(
		display.NewRenderer(cfg),
		isTerminalWriter(cmd.OutOrStdout()),
		isTerminalWriter(cmd.ErrOrStderr()),
	)
	return &renderers
}

func buildStreamRenderers(
	base display.Renderer,
	stdoutTerminal bool,
	stderrTerminal bool,
) commandRenderers {
	stdout := base
	stderr := base
	if !stdoutTerminal {
		stdout.Color = false
	}
	if !stderrTerminal {
		stderr.Color = false
	}
	return commandRenderers{stdout: stdout, stderr: stderr}
}

func isTerminalWriter(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func rendererForCommand(cmd *cobra.Command) display.Renderer {
	return commandRenderersForCommand(cmd).stdout
}

func stderrRendererForCommand(cmd *cobra.Command) display.Renderer {
	return commandRenderersForCommand(cmd).stderr
}

func commandRenderersForCommand(cmd *cobra.Command) commandRenderers {
	fallback := display.Renderer{Color: false, Unicode: true}
	if cmd == nil {
		return commandRenderers{stdout: fallback, stderr: fallback}
	}

	value := commandContext(cmd).Value(displayContextKey{})
	if renderers, ok := value.(*commandRenderers); ok && renderers != nil {
		return *renderers
	}
	if renderer, ok := value.(*display.Renderer); ok && renderer != nil {
		return commandRenderers{stdout: *renderer, stderr: *renderer}
	}
	return commandRenderers{stdout: fallback, stderr: fallback}
}

func commandContext(cmd *cobra.Command) context.Context {
	if cmd != nil && cmd.Context() != nil {
		return cmd.Context()
	}
	return context.Background()
}

func (app *App) renderError(cmd *cobra.Command, err error) error {
	if cmd != nil {
		if renderers, ok := commandContext(cmd).Value(displayContextKey{}).(*commandRenderers); ok && renderers != nil {
			_ = renderers.stderr.RenderError(cmd.ErrOrStderr(), "%v", err)
			return markErrorRendered(err)
		}
		if renderer, ok := commandContext(cmd).Value(displayContextKey{}).(*display.Renderer); ok && renderer != nil {
			_ = renderer.RenderError(cmd.ErrOrStderr(), "%v", err)
			return markErrorRendered(err)
		}
	}
	if app != nil && app.Display != nil {
		_ = app.Display.RenderError(cmd.ErrOrStderr(), "%v", err)
		return markErrorRendered(err)
	}
	return renderError(cmd, err)
}

// IsRenderedError reports whether err was already written to stderr in the CLI
// layer and must not be echoed again by the entrypoint.
func IsRenderedError(err error) bool {
	var rendered *renderedError
	return errors.As(err, &rendered)
}

// ExecuteArgs creates a root command, binds its IO, and runs it.
func ExecuteArgs(args []string, stdout, stderr io.Writer) error {
	cmd := NewRootCmd()
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs(args)
	return cmd.Execute()
}

// Execute creates a root command and runs it. Used by cmd/whet/main.go.
func Execute() error {
	return ExecuteArgs(os.Args[1:], os.Stdout, os.Stderr)
}
