// Package cli — test exports. Only compiled during tests.
package cli

import "github.com/spf13/cobra"

// WrapRunE exports the unexported wrapRunE for white-box testing.
var WrapRunE = wrapRunE

// NewTestApp returns a new zero-value App for testing.
func NewTestApp() *App { return &App{} }

// AppDB returns the DB field of app (to inspect after wrapRunE runs).
func AppDB(app *App) interface{ Close() error } {
	return app.DB
}

// AppDBIsNil returns true when app.DB is nil.
func AppDBIsNil(app *App) bool { return app.DB == nil }

// WrapRunECmd builds a minimal cobra.Command whose RunE is wrapped by wrapRunE.
func WrapRunECmd(app *App, fn func(*cobra.Command, []string) error) *cobra.Command {
	return &cobra.Command{
		Use:  "test",
		RunE: WrapRunE(app, fn),
	}
}
