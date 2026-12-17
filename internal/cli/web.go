package cli

import (
	"context"

	"github.com/mbell-nzl/whet/internal/web"
	"github.com/spf13/cobra"
)

const webDefaultPort = 4269

type webServer interface {
	Start(context.Context) error
}

// newWebServer is the factory used to construct the web server. It is a
// package-level var so tests can swap it out via withWebServerFactory.
var newWebServer = func(port int, autoOpen bool, opts ...web.Option) webServer {
	allOpts := append([]web.Option{web.WithAutoOpen(autoOpen)}, opts...)
	return web.NewServer(port, allOpts...)
}

func newWebCmd(app *App) *cobra.Command {
	var port int
	var noOpen bool

	cmd := &cobra.Command{
		Use:   "web",
		Short: "Start the local web UI server",
		Long:  "Start the local web UI server on 127.0.0.1 and serve the embedded placeholder UI.",
		Args:  cobra.NoArgs,
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			selectedPort := app.Cfg.WebPort
			if selectedPort == 0 {
				selectedPort = webDefaultPort
			}
			if cmd.Flags().Changed("port") {
				selectedPort = port
			}

			opts := buildWebServicerOptions(app)
			server := newWebServer(selectedPort, !noOpen, opts...)
			if err := server.Start(cmd.Context()); err != nil {
				return renderError(cmd, err)
			}
			return nil
		}),
	}

	cmd.Flags().IntVar(&port, "port", webDefaultPort, "Port for the local web UI server")
	cmd.Flags().BoolVar(&noOpen, "no-open", false, "Do not open the default browser")

	return cmd
}

// buildWebServicerOptions constructs all WithXxxServicer options from the
// App's open database. The CLI's job is to wire repositories into services
// and services into the web layer; no business logic lives here.
func buildWebServicerOptions(app *App) []web.Option {
	return []web.Option{
		web.WithPersonServicer(newPersonAdapter(app)),
		web.WithStatusServicer(newStatusService(app)),
		web.WithNoteServicer(newNoteAdapter(app)),
		web.WithMeetingServicer(newMeetingAdapter(app)),
		web.WithGrowthServicer(newGrowthAdapter(app)),
		web.WithOnboardingServicer(newOnboardingAdapter(app)),
		web.WithPrepServicer(newPrepAdapter(app)),
		web.WithNoteWriteServicer(newNoteWriteAdapter(app)),
		web.WithGoalWriteServicer(newGoalWriteAdapter(app)),
		web.WithActionWriteServicer(newActionWriteAdapter(app)),
		web.WithGrowthWriteServicer(newGrowthWriteAdapter(app)),
	}
}
