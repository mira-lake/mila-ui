package gallery

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func projectNavigationUsage(language string, disabled bool) string {
	nodes := projectNavigationNodes()
	labels := localizeProjectNavigation(nodes, language)
	var b strings.Builder
	writeSidebarNodeCode(&b, nodes, func(id string) string {
		switch id {
		case "conversation-spacing", "conversation-guide", "conversation-tests", "conversation-performance":
			return "brands.OpenAI"
		case "conversation-review", "conversation-release":
			return "brands.Gemini"
		case "conversation-notes", "conversation-docs":
			return "brands.Claude"
		}
		return ""
	})
	b.WriteString(projectNavigationStateCode(labels))
	b.WriteString("}\n\n")
	b.WriteString(`for i := range model.Nodes {
    model.Nodes[i].Children = slices.DeleteFunc(model.Nodes[i].Children, func(n sidebar.SidebarNode) bool {
        if !model.Archived[n.ID] { return false }
        state := model.Archives[n.ID]
        return state.Phase() != button.UndoSucceeded || state.Settled()
    })
    for j := range model.Nodes[i].Children {
        n := &model.Nodes[i].Children[j]
        n.IconColor = ui.Transparent
        observation := model.Observations[n.ID]
        if status.SessionHasUnread(observation.Tone, observation.Unread) { n.IconColor = status.SessionUnreadColor(c.Theme()) }
    }
}

`)
	b.WriteString(projectNavigationWindowCode(language))
	b.WriteString(projectNavigationTrailingCode(language))
	fmt.Fprintf(&b, "sidebar.Sidebar(c, displayNodes, sidebar.SidebarOptions{\n    Label: %q, SelectedID: selectedID, Disabled: %t", sidebarFormLabel(projectNavigationFormIndex, language), disabled)
	b.WriteString(", TreeGuides: true, AnimateChanges: true, NeutralSelection: true, ContentPadding: [4]float32{18, 16, 18, 16}, HideDisclosure: true")
	fmt.Fprintf(&b, ", GuideRowHeight: %d, Trailing: buildTrailing, Scroll: &model.Scroll", projectNavigationRowHeight)
	b.WriteString(",\n    OnSelect: navigateOriginalDestination,\n")
	fmt.Fprintf(&b, "}).Width(%d).MaxWidthPercent(100).Height(%d)\n", sidebarFormWidth(projectNavigationFormIndex), int(sidebarFormHeight(projectNavigationFormIndex, false)))
	return b.String()
}

// The copied form keeps observations, menu states and labels with its caller.
// Pointer actions and context menus dispatch the original row ID independently.
func projectNavigationStateCode(labels map[string]string) string {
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
	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(&b, "        %q: %q,\n", key, labels[key])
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
    ui.Box(c).Size(28, 28).Shrink(0).Center().Children(func() {
        var dotEl ui.Element
        if conversation && observation.Tone != status.SessionOffline {
            c.Key("observation")
            dotEl = status.SessionStatusDot(c, observation)
        }
        var actionEl ui.Element
        active := false
        c.Key("primary-action")
        if conversation {
            archive := button.UndoButton(c, archiveState, primary, button.UndoButtonOptions{
                Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true}, Icon: icons.Archive(),
                UndoLabel: UNDO_LABEL + " · " + label, SuccessLabel: ARCHIVED_LABEL + " · " + label,
                // The host delivers this receipt on the UI thread.
                OnCommit: func(ticket uint64) {
                    requestArchive(id, ticket, func(err error) {
                        if !archiveState.Complete(ticket, err) || err != nil { return }
                        model.Archived[id] = true
                        if selectedID == id { selectedID = ""; requestHome() }
                    })
                },
            })
            if archiveState.Phase() == button.UndoIdle { archive.Label(primary + " · " + label) }
            active = archiveState.Phase() != button.UndoIdle
            actionEl = sidebar.StyleRowAction(row, archive, active)
        } else {
            actionEl = sidebar.RowAction(c, row, primary, icons.MessageSquarePlus()).Label(primary + " · " + label).OnClick(func() { requestOriginalObject(id, "new") })
        }
        actionEl.Absolute().Top(0).Left(0).Right(0).Bottom(0)
        if dotEl.Valid() && (active || row.Hovered() || row.FocusVisible() || actionEl.FocusVisible()) {
            dotEl.Opacity(0).IgnoreInput(true)
        }
    })
    if model.Archived[id] { row.IgnoreInput(true).AccessDisabled(true) }
    if conversation && archiveState.Settled() {
        if !c.Preferences().ReduceMotion {
            model.ArchiveReflowUntil = c.Now().Add(archiveTransition.Duration)
            row.Transition(archiveTransition)
        }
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

func projectNavigationWindowCode(language string) string {
	source := `// Project disclosure stays with the original model; the visible list is a projection.
displayNodes := slices.Clone(model.Nodes)
moreBadges := make(map[string]badge.BadgeOptions)
for i := range displayNodes {
    project := &displayNodes[i]
    projectID := project.ID
    if project.Open == nil { project.Open = &model.Nodes[i].Expanded }
    project.Icon = icons.Folder()
    if *project.Open { project.Icon = icons.FolderOpen() }
    children := project.Children
    all := model.ShowAll[projectID]
    count := len(children)
    if !all && count > 5 { count = 5 }
    project.Children = slices.Clone(children[:count])
    if len(children) <= 5 { continue }
    label, icon := LESS_LABEL, icons.ChevronUp()
    if !all {
        for _, n := range children[5:] { if n.ID == selectedID { project.Children[4] = n; break } }
        label, icon = MORE_LABEL + " · " + strconv.Itoa(len(children)-5), icons.ChevronDown()
    }
    unread := 0
    if !all {
    for _, n := range children {
        if slices.ContainsFunc(project.Children, func(shown sidebar.SidebarNode) bool { return shown.ID == n.ID }) { continue }
        observation := model.Observations[n.ID]
        if status.SessionHasUnread(observation.Tone, observation.Unread) { unread++ }
    }
    }
    more := sidebar.SidebarNode{ID: "project-more:" + projectID, Label: label, Icon: icon,
        OnActivate: func() { model.ShowAll[projectID] = !model.ShowAll[projectID] },
    }
    if unread > 0 {
        moreBadges[more.ID] = badge.BadgeOptions{Size: badge.BadgeSmall, Count: unread, Color: status.SessionUnreadColor(c.Theme()),
            Label: label + " · " + HIDDEN_UNREAD_LABEL + " · " + strconv.Itoa(unread)}
    }
    project.Children = append(project.Children, more)
}

`
	return strings.NewReplacer("LESS_LABEL", strconv.Quote(projectNavigationText(language, "less")), "MORE_LABEL", strconv.Quote(projectNavigationText(language, "moreLabel")), "HIDDEN_UNREAD_LABEL", strconv.Quote(projectNavigationText(language, "hiddenUnreadLabel"))).Replace(source)
}
