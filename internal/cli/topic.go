package cli

import (
	"fmt"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
)

func newTopicCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "topic",
		Short: "Capture agenda items for upcoming meetings",
	}
	cmd.AddCommand(newTopicAddCmd(app))
	cmd.AddCommand(newTopicListCmd(app))
	cmd.AddCommand(newTopicRaiseCmd(app))
	cmd.AddCommand(newTopicDeferCmd(app))
	return cmd
}

func newTopicAddCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "add <person> <content>",
		Short: "Add a topic to raise with a person",
		Args:  cobra.ExactArgs(2),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			result, err := newAgendaService(app).AddAgendaItem(cmd.Context(), core.AddAgendaItemInput{
				PersonRef: args[0],
				Content:   args[1],
			})
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeTopicJSON(cmd, result.Item)
			}
			renderer := rendererForCommand(cmd)
			return renderSuccess(
				cmd,
				"Topic created for %s: %s",
				formatPersonName(renderer, result.Person.Name),
				result.Item.Content,
			)
		}),
	}
}

func newTopicListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list <person>",
		Short: "List open and deferred topics for a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			view, err := newAgendaService(app).ListAgendaItems(cmd.Context(), args[0])
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeTopicListJSON(cmd, view.Items)
			}
			return writeTopicListHuman(cmd, view)
		}),
	}
}

func newTopicRaiseCmd(app *App) *cobra.Command {
	return newTopicStatusCmd(app, "raise", "raised")
}

func newTopicDeferCmd(app *App) *cobra.Command {
	return newTopicStatusCmd(app, "defer", "deferred")
}

func newTopicStatusCmd(app *App, use string, status string) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <topic-id>",
		Short: fmt.Sprintf("%s a topic", use),
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			item, err := newAgendaService(app).UpdateAgendaStatus(cmd.Context(), args[0], status)
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeTopicJSON(cmd, item)
			}
			return renderSuccess(cmd, "Topic marked %s: %s", status, item.Content)
		}),
	}
}

func newAgendaService(app *App) *core.AgendaService {
	return core.NewAgendaService(
		db.NewPersonRepository(app.DB),
		db.NewAgendaRepository(app.DB),
	)
}

func writeTopicListHuman(cmd *cobra.Command, view *core.AgendaListView) error {
	renderer := rendererForCommand(cmd)
	header := formatPersonScopedText(renderer, "Topics for ", view.Person.Name, ":")
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), header); err != nil {
		return err
	}
	if len(view.Items) == 0 {
		return renderActionableHint(
			cmd,
			formatPersonScopedText(renderer, "No topics for ", view.Person.Name, ". Add one: "),
			fmt.Sprintf("whet topic add %s \"...\"", quoteHintArg(view.Person.Name)),
		)
	}
	return writeAgendaItemsHuman(cmd, view.Items, renderer)
}

func writeAgendaItemsHuman(cmd *cobra.Command, items any, renderer display.Renderer) error {
	views, ok := agendaItemLikesFromAny(items)
	if !ok {
		return fmt.Errorf("unsupported topic list type %T", items)
	}
	for _, item := range views {
		line := fmt.Sprintf(
			"- %s  %s  %s",
			formatLabelToken(renderer, shortID(item.ID)),
			renderer.FormatDate(item.CreatedAt.UTC()),
			item.Content,
		)
		if item.Status == "deferred" {
			line += " " + formatLabelToken(renderer, "deferred")
		}
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), line); err != nil {
			return err
		}
	}
	return nil
}

func writeTopicJSON(cmd *cobra.Command, item *db.AgendaItem) error {
	return writeJSON(cmd, topicToMap(item))
}

func writeTopicListJSON(cmd *cobra.Command, items []*db.AgendaItem) error {
	payload := make([]map[string]any, 0, len(items))
	for _, item := range items {
		payload = append(payload, topicToMap(item))
	}
	return writeJSON(cmd, payload)
}

func topicToMap(item any) map[string]any {
	view, ok := agendaItemLikeFromAny(item)
	if !ok {
		return map[string]any{}
	}
	out := map[string]any{
		"id":         view.ID,
		"person_id":  view.PersonID,
		"content":    view.Content,
		"status":     view.Status,
		"created_at": view.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at": view.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if view.PersonName != "" {
		out["person_name"] = view.PersonName
	}
	return out
}

type agendaItemLike struct {
	ID         string
	PersonID   string
	PersonName string
	Content    string
	Status     string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func agendaItemLikesFromAny(items any) ([]agendaItemLike, bool) {
	switch list := items.(type) {
	case []*db.AgendaItem:
		views := make([]agendaItemLike, 0, len(list))
		for _, item := range list {
			view, ok := agendaItemLikeFromAny(item)
			if ok {
				views = append(views, view)
			}
		}
		return views, true
	case []*core.AgendaItemView:
		views := make([]agendaItemLike, 0, len(list))
		for _, item := range list {
			view, ok := agendaItemLikeFromAny(item)
			if ok {
				views = append(views, view)
			}
		}
		return views, true
	default:
		return nil, false
	}
}

func agendaItemLikeFromAny(item any) (agendaItemLike, bool) {
	switch v := item.(type) {
	case *db.AgendaItem:
		if v == nil {
			return agendaItemLike{}, false
		}
		return agendaItemLike{
			ID:         v.ID,
			PersonID:   v.PersonID,
			PersonName: v.PersonName,
			Content:    v.Content,
			Status:     v.Status,
			CreatedAt:  v.CreatedAt,
			UpdatedAt:  v.UpdatedAt,
		}, true
	case *core.AgendaItemView:
		if v == nil {
			return agendaItemLike{}, false
		}
		return agendaItemLike{
			ID:         v.ID,
			PersonID:   v.PersonID,
			PersonName: v.PersonName,
			Content:    v.Content,
			Status:     v.Status,
			CreatedAt:  v.CreatedAt,
			UpdatedAt:  v.UpdatedAt,
		}, true
	default:
		return agendaItemLike{}, false
	}
}
