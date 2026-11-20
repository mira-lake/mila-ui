package gallery

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
)

const (
	projectNavigationFormIndex   = 8
	projectNavigationRowHeight   = 34
	projectNavigationGroupGap    = 6
	projectNavigationStatusWidth = 20
	projectNavigationActionWidth = 28
	projectNavigationTailGap     = 6
)

var projectNavigationArchiveTransition = ui.ElementTransition{
	Duration: 200 * time.Millisecond, ExitDuration: 100 * time.Millisecond,
	Position: true, Colors: true,
	Enter: &ui.Motion{}, Exit: &ui.Motion{},
}

func projectNavigationNodes() []sidebar.SidebarNode {
	return []sidebar.SidebarNode{
		{ID: "project-studio", Expanded: true, Children: []sidebar.SidebarNode{
			{ID: "conversation-spacing", Icon: brands.OpenAI()},
			{ID: "conversation-review", Icon: brands.Gemini()},
			{ID: "conversation-notes", Icon: brands.Claude()},
			{ID: "conversation-tests", Icon: brands.OpenAI()},
			{ID: "conversation-release", Icon: brands.Gemini()},
			{ID: "conversation-docs", Icon: brands.Claude()},
			{ID: "conversation-performance", Icon: brands.OpenAI()},
		}},
		{ID: "project-docs", Children: []sidebar.SidebarNode{
			{ID: "conversation-guide", Icon: brands.OpenAI()},
		}},
	}
}

func projectNavigationObservations() map[string]status.SessionStatusOptions {
	return map[string]status.SessionStatusOptions{
		"conversation-spacing":     {Tone: status.SessionRunning, Unread: true},
		"conversation-review":      {Tone: status.SessionWaiting},
		"conversation-notes":       {Tone: status.SessionIdle, Unread: true},
		"conversation-guide":       {Tone: status.SessionOffline},
		"conversation-tests":       {Tone: status.SessionIdle},
		"conversation-release":     {Tone: status.SessionIdle},
		"conversation-docs":        {Tone: status.SessionWaiting, Unread: true},
		"conversation-performance": {Tone: status.SessionRunning},
	}
}

func projectNavigationText(language, id string) string {
	switch id {
	case "project-studio":
		return "studio-app"
	case "project-docs":
		return "docs-site"
	default:
		return galleryText(language, "projectNavigation"+strings.ReplaceAll(id, "-", "_"))
	}
}

func projectNavigationFeedback(language, event string) string {
	action, id, ok := strings.Cut(event, " · ")
	if !ok {
		return ""
	}
	switch action {
	case "home":
		return projectNavigationText(language, "home")
	case "view":
		action = "opened"
	case "archive":
		action = "archived"
	case "new":
		action = "newRequested"
	case "rename":
		action = "renameRequested"
	default:
		return ""
	}
	return projectNavigationText(language, action) + " · " + projectNavigationText(language, id)
}

func (d *sidebarForm) projectNavigationTrailing(c *ui.Context, id string, row ui.Element, moreBadge badge.BadgeOptions) {
	if remaining := d.ArchiveReflowUntil.Sub(c.Now()); remaining > 0 && !c.Preferences().ReduceMotion {
		row.Transition(projectNavigationArchiveTransition)
		c.After(remaining)
	}
	if strings.HasPrefix(id, "project-more:") {
		row.Margin(4, 0, 0, 0)
		if moreBadge.Count > 0 {
			row.Label(moreBadge.Label).Tooltip(moreBadge.Label)
		}
		ui.Box(c).Width(projectNavigationActionWidth).Height(projectNavigationActionWidth).Center().Shrink(0).Children(func() {
			if moreBadge.Count > 0 {
				moreBadge.Decorative = true
				moreBadge.Disabled = row.IsDisabled()
				badge.Badge(c, moreBadge)
			}
		})
		return
	}
	label := d.ItemLabels[id]
	observation := d.Observations[id]
	conversation := true
	for i, project := range d.Nodes {
		if project.ID == id {
			conversation = false
			if i > 0 {
				row.Margin(projectNavigationGroupGap, 0, 0, 0)
			}
			break
		}
	}
	action := "new"
	if conversation {
		row.OnClick(func() {
			// This standalone demo treats opening a row as a successful local read.
			observation, ok := d.Observations[id]
			if !ok {
				return
			}
			observation.Unread = false
			if observation.Tone == status.SessionUnread {
				observation.Tone = status.SessionIdle
			}
			d.Observations[id] = observation
		})
		action = "archive"
		rowLabel := label + " · " + status.SessionStatusText(c, observation.Tone)
		if status.SessionHasUnread(observation.Tone, observation.Unread) {
			rowLabel += " · " + projectNavigationText(c.Locale(), "unread")
		}
		row.Label(rowLabel)
	}
	primary := projectNavigationText(c.Locale(), action)
	var archiveState *button.UndoButtonState
	if conversation {
		if d.Archives[id] == nil {
			d.Archives[id] = new(button.UndoButtonState)
		}
		archiveState = d.Archives[id]
	}
	ui.Row(c).Height(projectNavigationActionWidth).Shrink(0).AlignItems(ui.Center).Justify(ui.End).Children(func() {
		var statusSlot ui.Element
		if conversation {
			statusSlot = ui.Box(c).Width(projectNavigationActionWidth).Center().Shrink(0)
			statusSlot.Children(func() {
				if observation.Tone != status.SessionOffline {
					c.Key("observation")
					status.SessionStatusDot(c, observation)
				}
			})
		}
		actionSlot := ui.Box(c).Height(projectNavigationActionWidth).Shrink(0).Center()
		var actionEl ui.Element
		active := false
		actionSlot.Children(func() {
			c.Key("primary-action")
			if conversation {
				archive := button.UndoButton(c, archiveState, primary, button.UndoButtonOptions{
					Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true}, Icon: icons.Archive(),
					UndoLabel:    projectNavigationText(c.Locale(), "undo") + " · " + label,
					SuccessLabel: projectNavigationText(c.Locale(), "archived") + " · " + label,
					OnCommit: func(ticket uint64) {
						// The gallery reports its local simulated receipt; hosts supply their actual result.
						if archiveState.Complete(ticket, nil) {
							d.Last = "archive · " + id
							if d.Selected == id {
								d.Selected = ""
								d.Last = "home · " + id
							}
						}
					},
				})
				if archiveState.Phase() == button.UndoIdle {
					archive.Label(primary + " · " + label)
				}
				active = archiveState.Phase() != button.UndoIdle
				actionEl = sidebar.StyleRowAction(row, archive, active)
			} else {
				actionEl = sidebar.RowAction(c, row, primary, icons.MessageSquarePlus()).Label(primary + " · " + label).OnClick(func() { d.Last = "new · " + id })
			}
		})
		if active || row.Hovered() || row.FocusVisible() || actionEl.FocusVisible() {
			actionSlot.Width(projectNavigationActionWidth)
			if conversation {
				statusSlot.Width(projectNavigationStatusWidth)
				actionSlot.MarginStart(projectNavigationTailGap)
			}
		} else {
			actionSlot.Width(0)
		}
	})
	if conversation && archiveState.Settled() {
		row.IgnoreInput(true)
		if !c.Preferences().ReduceMotion {
			d.ArchiveReflowUntil = c.Now().Add(projectNavigationArchiveTransition.Duration)
			row.Transition(projectNavigationArchiveTransition)
		}
		d.Archived[id] = true
		// The next projection removes this row and admits its replacement together.
		// Fade the old face while native position transitions move the surviving rows.
		c.After(time.Nanosecond)
	}
	if d.RowMenus[id] == nil {
		d.RowMenus[id] = new(menu.ActionMenuState)
	}
	actions := []menu.ActionItem{{ID: "rename", Label: projectNavigationText(c.Locale(), "rename"), LeadingIcon: icons.Pencil(), Invoke: func(original string) { d.Last = "rename · " + original }}}
	if !conversation {
		actions = append(actions, menu.ActionItem{ID: "new", Label: primary, LeadingIcon: icons.MessageSquarePlus(), Invoke: func(original string) { d.Last = "new · " + original }})
	}
	c.Key("object-menu")
	menu.ActionMenu(c, d.RowMenus[id], menu.ActionMenuOptions{
		ObjectID: id, Title: label, ContextOnly: true, TriggerLabel: projectNavigationText(c.Locale(), "actions") + " · " + label,
		Actions: actions,
	}, row)
}

// The copied form keeps observations, menu states and labels with its caller.
// Pointer actions and context menus dispatch the original row ID independently.
func projectNavigationStateCode(d *sidebarForm) string {
	var b strings.Builder
	b.WriteString("    model.Observations = map[string]status.SessionStatusOptions{\n")
	for _, item := range []struct {
		id, tone string
		unread   bool
	}{
		{"conversation-spacing", "SessionRunning", true}, {"conversation-review", "SessionWaiting", false},
		{"conversation-notes", "SessionIdle", true}, {"conversation-guide", "SessionOffline", false},
		{"conversation-tests", "SessionIdle", false}, {"conversation-release", "SessionIdle", false},
		{"conversation-docs", "SessionWaiting", true}, {"conversation-performance", "SessionRunning", false},
	} {
		fmt.Fprintf(&b, "        %q: {Tone: status.%s, Unread: %t},\n", item.id, item.tone, item.unread)
	}
	b.WriteString("    }\n    model.RowMenus = map[string]*menu.ActionMenuState{}\n    model.Archives = map[string]*button.UndoButtonState{}\n    model.Archived = map[string]bool{}\n    model.ShowAll = map[string]bool{}\n    model.Labels = map[string]string{\n")
	keys := make([]string, 0, len(d.ItemLabels))
	for key := range d.ItemLabels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(&b, "        %q: %q,\n", key, d.ItemLabels[key])
	}
	b.WriteString("    }\n")
	return b.String()
}

func projectNavigationTrailingCode(language string) string {
	code := `archiveTransition := ui.ElementTransition{
    Duration: 200*time.Millisecond, ExitDuration: 100*time.Millisecond,
    Position: true, Colors: true,
    Enter: &ui.Motion{}, Exit: &ui.Motion{},
}
buildTrailing := func(c *ui.Context, id string, row ui.Element) {
    if remaining := model.ArchiveReflowUntil.Sub(c.Now()); remaining > 0 && !c.Preferences().ReduceMotion {
        row.Transition(archiveTransition)
        c.After(remaining)
    }
    if strings.HasPrefix(id, "project-more:") {
        row.Margin(4, 0, 0, 0)
        moreBadge := moreBadges[id]
        if moreBadge.Count > 0 { row.Label(moreBadge.Label).Tooltip(moreBadge.Label) }
        ui.Box(c).Width(28).Height(28).Center().Shrink(0).Children(func() {
            if moreBadge.Count > 0 {
                moreBadge.Decorative = true
                moreBadge.Disabled = row.IsDisabled()
                badge.Badge(c, moreBadge)
            }
        })
        return
    }
    label := model.Labels[id]
    observation := model.Observations[id]
    conversation := true
    for i, project := range model.Nodes {
        if project.ID == id {
            conversation = false
            if i > 0 { row.Margin(PROJECT_GROUP_GAP, 0, 0, 0) }
            break
        }
    }
    primary := NEW_LABEL
    if conversation {
        // Opening the current row must still request a read; OnSelect deduplicates navigation.
        // The host confirms readiness and updates the original observation only after acceptance.
        row.OnClick(func() { confirmOriginalRead(id) })
        primary = ARCHIVE_LABEL
        rowLabel := label + " · " + status.SessionStatusText(c, observation.Tone)
        if status.SessionHasUnread(observation.Tone, observation.Unread) { rowLabel += " · " + UNREAD_LABEL }
        row.Label(rowLabel)
    }
    var archiveState *button.UndoButtonState
    if conversation {
        if model.Archives[id] == nil { model.Archives[id] = new(button.UndoButtonState) }
        archiveState = model.Archives[id]
    }
    ui.Row(c).Height(28).Shrink(0).AlignItems(ui.Center).Justify(ui.End).Children(func() {
        var statusSlot ui.Element
        if conversation {
            statusSlot = ui.Box(c).Width(28).Center().Shrink(0)
            statusSlot.Children(func() {
                if observation.Tone != status.SessionOffline {
                    c.Key("observation")
                    status.SessionStatusDot(c, observation)
                }
            })
        }
        actionSlot := ui.Box(c).Height(28).Shrink(0).Center()
        var actionEl ui.Element
        active := false
        actionSlot.Children(func() {
            c.Key("primary-action")
            if conversation {
                archive := button.UndoButton(c, archiveState, primary, button.UndoButtonOptions{
                    Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true}, Icon: icons.Archive(),
                    UndoLabel: UNDO_LABEL + " · " + label, SuccessLabel: ARCHIVED_LABEL + " · " + label,
                    // The host delivers this receipt on the UI thread.
                    OnCommit: func(ticket uint64) {
                        requestArchive(id, ticket, func(err error) {
                            if !archiveState.Complete(ticket, err) { return }
                            if err == nil && selectedID == id { selectedID = ""; requestHome() }
                        })
                    },
                })
                if archiveState.Phase() == button.UndoIdle { archive.Label(primary + " · " + label) }
                active = archiveState.Phase() != button.UndoIdle
                actionEl = sidebar.StyleRowAction(row, archive, active)
            } else {
                actionEl = sidebar.RowAction(c, row, primary, icons.MessageSquarePlus()).Label(primary + " · " + label).OnClick(func() { requestOriginalObject(id, "new") })
            }
        })
        if active || row.Hovered() || row.FocusVisible() || actionEl.FocusVisible() {
            actionSlot.Width(28)
            if conversation { statusSlot.Width(20); actionSlot.MarginStart(6) }
        } else {
            actionSlot.Width(0)
        }
    })
    if conversation && archiveState.Settled() {
        row.IgnoreInput(true)
        if !c.Preferences().ReduceMotion {
            model.ArchiveReflowUntil = c.Now().Add(archiveTransition.Duration)
            row.Transition(archiveTransition)
        }
        model.Archived[id] = true
        // Remove and refill together, using one native fade and reflow.
        c.After(time.Nanosecond)
    }
    if model.RowMenus[id] == nil { model.RowMenus[id] = new(menu.ActionMenuState) }
    actions := []menu.ActionItem{{ID: "rename", Label: RENAME_LABEL, LeadingIcon: icons.Pencil(), Invoke: func(original string) { requestOriginalObject(original, "rename") }}}
    if !conversation { actions = append(actions, menu.ActionItem{ID: "new", Label: primary, LeadingIcon: icons.MessageSquarePlus(), Invoke: func(original string) { requestOriginalObject(original, "new") }}) }
    c.Key("object-menu")
    menu.ActionMenu(c, model.RowMenus[id], menu.ActionMenuOptions{
        ObjectID: id, Title: label, ContextOnly: true, TriggerLabel: ACTIONS_LABEL + " · " + label,
        Actions: actions,
    }, row)
}

`
	return strings.NewReplacer("PROJECT_GROUP_GAP", strconv.Itoa(projectNavigationGroupGap),
		"NEW_LABEL", strconv.Quote(projectNavigationText(language, "new")),
		"ARCHIVE_LABEL", strconv.Quote(projectNavigationText(language, "archive")),
		"UNDO_LABEL", strconv.Quote(projectNavigationText(language, "undo")),
		"ARCHIVED_LABEL", strconv.Quote(projectNavigationText(language, "archived")),
		"RENAME_LABEL", strconv.Quote(projectNavigationText(language, "rename")),
		"UNREAD_LABEL", strconv.Quote(projectNavigationText(language, "unread")),
		"ACTIONS_LABEL", strconv.Quote(projectNavigationText(language, "actions"))).Replace(code)
}
