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

// TaskChecklist composes shared task markers, buttons and native list semantics.
// The host owns items, order, state and any work. Rendering, clicks and animation
// never mutate those facts. Give the whole checklist a stable task-group/window
// key. Every supplied item is constructed; large histories need a separately
// designed virtualized view.
func TaskChecklist(c *ui.Context, o TaskChecklistOptions) ui.Element {
	title := o.Title
	if title == "" {
		title = i18n.Text(c, "checklistLabel", nil)
	}
	actionKey := "action"
	if o.Action == nil {
		// Retiring the enabled button's identity cancels its pending press.
		actionKey = "disabled-action"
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
						stateKey, _, _ := statuspkg.Presentation(c, item.State)
						status = ui.Row(c).Grow(1).MinWidth(0).MinHeight(button.Small.Height()).AlignItems(ui.Start).Gap(12).
							Padding(3, 0).Role(ui.RoleStatus).
							Label(i18n.Text(c, "indicatorAccessible", map[string]any{"label": item.Title, "state": i18n.Text(c, stateKey, nil)})).Children(func() {
							c.Key("marker")
							statuspkg.TaskMarker(c, statuspkg.TaskMarkerOptions{State: item.State, ReduceMotion: o.ReduceMotion}).Margin(3, 0, 0, 0)
							label := ui.Text(c, item.Title).FontSize(theme.FontBody).LineHeight(1.55).MinWidth(0).Grow(1).AccessHidden(true)
							switch item.State {
							case statuspkg.StatusDone:
								label.TextColor(c.Theme().TextMuted).Strikethrough()
							case statuspkg.StatusRunning:
								label.FontWeight(500)
							case statuspkg.StatusFailed:
								label.TextColor(c.Theme().Danger)
							default:
								label.TextColor(c.Theme().TextMuted)
							}
						})
						if item.ActionLabel != "" {
							c.Key(actionKey)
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
							TextColor(c.Theme().TextMuted).PaddingStart(statuspkg.TaskMarkerSize + theme.SpaceControl))
					}
				})
			}
		})
	})
}
