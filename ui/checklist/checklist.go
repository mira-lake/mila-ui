package checklist

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	statuspkg "github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TaskChecklistItem is one caller-owned task fact. IDs are stable and unique
// within a checklist. Text is caller-localized; Detail and ActionLabel are optional.
type TaskChecklistItem struct {
	ID, Title, Detail, ActionLabel string
	State                          statuspkg.StatusState
}

// TaskChecklistOptions composes a small finite checklist, not a task executor.
// ShowSummary counts only explicit Done items in the supplied Items, never a
// server total or inferred percentage. Action receives the original item ID;
// an ActionLabel without Action renders a disabled native button.
type TaskChecklistOptions struct {
	Title, Description        string
	Items                     []TaskChecklistItem
	ShowSummary, ReduceMotion bool
	Action                    func(id string)
}

// TaskChecklist composes StatusIndicator, shared buttons and native list semantics.
// The host owns items, order, state and any work. Rendering, clicks and animation
// never mutate those facts. Give the whole checklist a stable task-group/window
// key. Every supplied item is constructed; large histories need a separately
// designed virtualized view.
func TaskChecklist(c *ui.Context, o TaskChecklistOptions) ui.Element {
	title := o.Title
	if title == "" {
		title = i18n.Text(c, "checklistLabel", nil)
	}
	return ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceSection).Role(ui.RoleGroup).Label(title).Children(func() {
		c.Key("header")
		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(theme.SpaceControl).Children(func() {
				ui.Text(c, title).FontSize(theme.FontSection).FontWeight(600).MinWidth(0).Grow(1)
				if o.ShowSummary && len(o.Items) > 0 {
					done := 0
					for _, item := range o.Items {
						if item.State == statuspkg.StatusDone {
							done++
						}
					}
					ui.Text(c, i18n.Text(c, "checklistSummary", map[string]any{"done": done, "total": len(o.Items)})).
						FontSize(theme.FontCaption).LineHeight(1.6).TextColor(c.Theme().TextMuted).MinWidth(0)
				}
			})
			if o.Description != "" {
				ui.Text(c, o.Description).FontSize(theme.FontBody).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
		})
		c.Key("items")
		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Role(ui.RoleList).Label(title).Children(func() {
			if len(o.Items) == 0 {
				ui.Text(c, i18n.Text(c, "checklistEmpty", nil)).TextColor(c.Theme().TextMuted)
			}
			for _, item := range o.Items {
				c.Key(item.ID)
				ui.Column(c).FillWidth().MinWidth(0).Padding(theme.SpaceMicro, 0).Gap(theme.SpaceMicro).Role(ui.RoleListItem).Children(func() {
					var status ui.Element
					c.Key("main")
					ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
						c.Key("status")
						status = statuspkg.StatusIndicator(c, statuspkg.StatusIndicatorOptions{State: item.State, Label: item.Title, ReduceMotion: o.ReduceMotion}).
							Grow(1).Padding((button.Small.Height()-statuspkg.IndicatorSize)/2, 0)
						if item.ActionLabel != "" {
							c.Key("action")
							button.Button(c, item.ActionLabel, button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: o.Action == nil, ReduceMotion: o.ReduceMotion}}).
								Label(i18n.Text(c, "checklistAction", map[string]any{"action": item.ActionLabel, "task": item.Title})).
								OnClick(func() {
									if o.Action != nil {
										o.Action(item.ID)
									}
								})
						}
					})
					if item.Detail != "" {
						c.Key("detail")
						status.DescribedBy(ui.Text(c, item.Detail).FontSize(theme.FontCaption).LineHeight(1.6).
							TextColor(c.Theme().TextMuted).PaddingStart(statuspkg.IndicatorSize + theme.SpaceControl))
					}
				})
			}
		})
	})
}
