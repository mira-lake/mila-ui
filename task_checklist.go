package mila

import "github.com/egoist/mygo/ui"

// TaskChecklistItem is one caller-owned task fact. IDs are stable and unique
// within a checklist. Text is caller-localized; Detail and ActionLabel are optional.
type TaskChecklistItem struct {
	ID, Title, Detail, ActionLabel string
	State                          StatusState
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
// key. For long worker histories use the existing virtualized TaskList instead.
func TaskChecklist(c *ui.Context, o TaskChecklistOptions) ui.Element {
	title := o.Title
	if title == "" {
		title = componentText(c, "checklistLabel", nil)
	}
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceSection).Role(ui.RoleGroup).Label(title).Children(func() {
		c.Key("header")
		ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceMicro).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(SpaceControl).Children(func() {
				ui.Text(c, title).FontSize(FontSection).FontWeight(600).MinWidth(0).Grow(1)
				if o.ShowSummary && len(o.Items) > 0 {
					done := 0
					for _, item := range o.Items {
						if item.State == StatusDone {
							done++
						}
					}
					ui.Text(c, componentText(c, "checklistSummary", map[string]any{"done": done, "total": len(o.Items)})).
						FontSize(FontCaption).LineHeight(1.6).TextColor(c.Theme().TextMuted).MinWidth(0)
				}
			})
			if o.Description != "" {
				ui.Text(c, o.Description).FontSize(FontBody).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
		})
		c.Key("items")
		ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Role(ui.RoleList).Label(title).Children(func() {
			if len(o.Items) == 0 {
				ui.Text(c, componentText(c, "checklistEmpty", nil)).TextColor(c.Theme().TextMuted)
			}
			for _, item := range o.Items {
				c.Key(item.ID)
				ui.Column(c).FillWidth().MinWidth(0).Padding(SpaceMicro, 0).Gap(SpaceMicro).Role(ui.RoleListItem).Children(func() {
					var status ui.Element
					c.Key("main")
					ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(SpaceControl).Children(func() {
						c.Key("status")
						status = StatusIndicator(c, StatusIndicatorOptions{State: item.State, Label: item.Title, ReduceMotion: o.ReduceMotion}).
							Grow(1).Padding((Small.Height()-statusIndicatorSize)/2, 0)
						if item.ActionLabel != "" {
							c.Key("action")
							Button(c, item.ActionLabel, ButtonOptions{Style: ButtonStyle{Variant: Quiet, Size: Small, Disabled: o.Action == nil, ReduceMotion: o.ReduceMotion}}).
								Label(componentText(c, "checklistAction", map[string]any{"action": item.ActionLabel, "task": item.Title})).
								OnClick(func() {
									if o.Action != nil {
										o.Action(item.ID)
									}
								})
						}
					})
					if item.Detail != "" {
						c.Key("detail")
						status.DescribedBy(ui.Text(c, item.Detail).FontSize(FontCaption).LineHeight(1.6).
							TextColor(c.Theme().TextMuted).PaddingStart(statusIndicatorSize + SpaceControl))
					}
				})
			}
		})
	})
}
