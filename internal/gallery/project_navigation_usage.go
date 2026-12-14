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
	writeSidebarNodeCode(&b, nodes)
	b.WriteString(projectNavigationStateCode(labels))
	b.WriteString("}\n\n")
	b.WriteString(`// Signal direct edits to the model, including external read receipts.
changed := ui.NewSignal(struct{}{}).OwnedWrite()
// Requests belong to this model, even while individual rows are folded.
// Each ID belongs to its project and original list. Deleting a sibling
// shifts rows within one backing array. Replacing the list changes that array.
type sessionSource struct {
    project *sidebar.SidebarNode
    rows *sidebar.SidebarNode
}
sourceFor := func(id string) sessionSource {
    for i := range model.Nodes {
        p := &model.Nodes[i]
        if slices.ContainsFunc(p.Children, func(n sidebar.SidebarNode) bool { return n.ID == id }) {
            return sessionSource{p, &p.Children[0]}
        }
    }
    return sessionSource{}
}
pending := make(map[string]uint64)
ui.OnCleanup(func() { clear(pending) })
// Deliver the receipt on the UI thread. Only the latest request may apply.
submitArchive := func(id string, ticket uint64, state *button.UndoButtonState) {
    source := sourceFor(id)
    if source.project == nil { state.Reset(); return }
    pending[id] = ticket
    requestArchive(id, ticket, func(err error) {
        if pending[id] != ticket { return }
        delete(pending, id)
        if sourceFor(id) != source { return }
        // The button can have detached since the request was sent.
        if model.Archives[id] == state { state.Complete(ticket, err) }
        if err != nil { return }
        model.Archived[id] = true
        if selectedID == id { selectedID = ""; requestHome() }
        changed.Notify()
    })
}
scroll := ui.NewScrollState()
c := ui.Current()
type projection struct {
    nodes []sidebar.SidebarNode
    badges map[string]badge.Item
}
window := ui.NewMemo(func() *projection {
    changed.Get()
    for i := range model.Nodes {
        project := &model.Nodes[i]
        project.Children = slices.DeleteFunc(project.Children, func(n sidebar.SidebarNode) bool {
            if !model.Archived[n.ID] { return false }
            state := model.Archives[n.ID]
            return state.Phase() != button.UndoSucceeded || state.Settled()
        })
        for j := range project.Children {
            n := &project.Children[j]
            n.IconColor = style.Transparent
            observation := model.Observations[n.ID]
            if status.SessionHasUnread(observation.Tone, observation.Unread) {
                n.IconColor = status.SessionUnreadColor(c.Theme())
            }
        }
    }
`)
	b.WriteString(projectNavigationWindowCode(language))
	b.WriteString("    return &projection{displayNodes, moreBadges}\n})\n\n")
	fmt.Fprintf(&b, "options := func() sidebar.Options {\n    return sidebar.Options{\n        Label: %q, SelectedID: selectedID, Disabled: %t", sidebarFormLabel(projectNavigationFormIndex, language), disabled)
	o := compactSidebarOptions(false)
	p := o.ContentPadding
	fmt.Fprintf(&b, ",\n        TreeGuides: true, AnimateChanges: true, NeutralSelection: true, HideDisclosure: true,\n        ContentPadding: [4]float32{%g, %g, %g, %g}, GuideRowHeight: %g, GuideGroupGap: %d", p[0], p[1], p[2], p[3], o.GuideRowHeight, compactSidebarGroupGap)
	b.WriteString(",\n        Scroll: scroll, OnSelect: navigateOriginalDestination,\n        OnToggle: func(string, bool) { changed.Notify() },\n    }\n}\n")
	b.WriteString(projectNavigationTrailingCode(language))
	b.WriteString("sidebar.SidebarFunc(func() ([]sidebar.SidebarNode, sidebar.Options) {\n    o := options()\n    o.Trailing = buildTrailing\n    return window.Get().nodes, o\n")
	fmt.Fprintf(&b, "}).Style(style.Width(%d), style.MaxWidth(style.Percent(100)), style.Height(%d))\n", sidebarFormWidth(projectNavigationFormIndex), int(sidebarFormHeight(projectNavigationFormIndex, false)))
	return b.String()
}

// The copied form keeps observations, menu states and labels with its caller.
// Pointer actions and context menus dispatch the original row ID independently.
func projectNavigationStateCode(labels map[string]string) string {
	var b strings.Builder
	b.WriteString("    model.Observations = map[string]sidebar.SessionStatus{\n")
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
	code := `slot := style.Of(style.Width(28), style.Height(28), style.NoShrink(true),
    style.Justify(style.Center), style.Align(style.Center))
bindAction := func(row ui.Element, run func()) {
    var probe ui.Element
    row.Children(func() {
        // Inherited disabled state makes the transform non-invertible.
        probe = ui.Box().Style(style.Position(style.Absolute), style.Width(1), style.Height(1),
            style.Disabled(style.Skew(45, 45))).IgnoreInput(true).AccessHidden(true)
    })
    enabled := func() bool {
        if options().Disabled || !probe.Valid() { return false }
        _, _, ok := probe.WindowToLocal(0, 0)
        return ok
    }
    armed, reject := false, false
    row.OnPointer(func(e ui.PointerEvent) {
        switch e.Kind {
        case ui.PointerPress:
            armed, reject = e.Button == 0 && enabled(), false
        case ui.PointerCancel:
            armed, reject = false, false
        case ui.PointerRelease:
            reject, armed = e.Button == 0 && !armed, false
            if reject { c.Post(func() { reject = false }) }
        }
    }).OnKey(func(ui.KeyEvent) bool { reject = false; return false }).OnClick(func() {
        if reject { reject = false; return }
        if enabled() { run() }
    })
}
buildTrailing := func(id string, row ui.Element) {
    if strings.HasPrefix(id, "project-more:") {
        label := func() string { return window.Get().badges[id].Label }
        row.Style(style.Margin(4, 0, 6, 0)).Label(label).Tooltip(label)
        ui.Box().Style(slot).Children(func() {
            ui.Show(func() bool { return window.Get().badges[id].Count > 0 }, func() {
                badge.Count(func() int { return window.Get().badges[id].Count }, badge.Options{
                    Size:       badge.BadgeSmall,
                    Color:      func() style.Color { return window.Get().badges[id].Color },
                    Decorative: true,
                }).Disabled(options().Disabled)
            })
        })
        return
    }
    label := model.Labels[id]
    archived := func() bool { changed.Get(); return model.Archived[id] }
    conversation := !slices.ContainsFunc(model.Nodes, func(n sidebar.SidebarNode) bool { return n.ID == id })
    primary := NEW_LABEL
    observation := func() sidebar.SessionStatus { changed.Get(); return model.Observations[id] }
    if conversation {
        primary = ARCHIVE_LABEL
        // Reopening the current destination still requests a read receipt.
        bindAction(row, func() {
            if archived() { return }
            if o := options(); o.SelectedID != id { o.OnSelect(id) }
            confirmOriginalRead(id)
            changed.Notify()
        })
        row.Group().Label(func() string {
            o := observation()
            name := label + " · " + status.SessionStatusTextIn(c, o.Tone)
            if status.SessionHasUnread(o.Tone, o.Unread) { name += " · " + UNREAD_LABEL }
            return name
        }).IgnoreInput(archived).AccessDisabled(archived)
    }
    tail := ui.Box().Style(slot)
    tail.Children(func() {
        if !conversation {
            action := sidebar.RowAction(row, primary, icons.MessageSquarePlus()).Label(primary + " · " + label)
            bindAction(action, func() { requestOriginalObject(id, "new") })
            return
        }
        if model.Archives[id] == nil { model.Archives[id] = new(button.UndoButtonState) }
        state := model.Archives[id]
        // A retained row can receive another object with the same ID.
        ui.Watch(func() sessionSource {
            if state.Phase() == button.UndoIdle { return sessionSource{} }
            changed.Get()
            return sourceFor(id)
        }, func(next, prev sessionSource) {
            if prev.project != nil && next.project != nil && prev != next {
                state.Reset()
            }
        })
        hover := ui.NewSignal(false)
        tail.OnHover(hover.Set)
        active := func() bool { return state.Phase() != button.UndoIdle || hover.Get() }
        var action ui.Element
        ui.Show(func() bool { return observation().Tone != status.SessionOffline }, func() {
            status.SessionStatusDot(
                func() status.SessionTone { return observation().Tone },
                status.SessionStatusOptions{
                    Unread: func() bool { return observation().Unread },
                },
            ).IgnoreInput(true).Style(style.Opacity(func() float32 {
                if active() || row.FocusVisible() || action.Valid() && action.Focused() { return 0 }
                return 1
            }), style.GroupHover(style.Opacity(0)))
        })
        archive := button.UndoButton(state, primary + " · " + label, button.UndoButtonOptions{
            Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}, Icon: icons.Archive,
            UndoLabel: prop.Str(UNDO_LABEL + " · " + label), SuccessLabel: prop.Str(ARCHIVED_LABEL + " · " + label),
            OnCommit: func(ticket uint64) { submitArchive(id, ticket, state) },
        })
        action = sidebar.StyleRowAction(row, archive, active).Style(style.Position(style.Absolute), style.Insets(0))
    })
    if model.RowMenus[id] == nil { model.RowMenus[id] = menu.NewActionMenuState() }
    actions := []menu.ActionItem{{ID: "rename", Label: RENAME_LABEL, Icon: icons.Pencil(), OnInvoke: func(original string) { requestOriginalObject(original, "rename") }}}
    if !conversation {
        actions = append(actions, menu.ActionItem{ID: "new", Label: primary, Icon: icons.MessageSquarePlus(), OnInvoke: func(original string) { requestOriginalObject(original, "new") }})
    }
    menu.ActionMenu(model.RowMenus[id], menu.ActionMenuOptions{
        ObjectID: prop.Str(id), Title: prop.Str(label), ContextOnly: true, TriggerLabel: prop.Str(ACTIONS_LABEL + " · " + label),
        Disabled: func() bool { return options().Disabled || archived() }, Actions: func() []menu.ActionItem { return actions },
    }, row)
}

`
	return strings.NewReplacer(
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
moreBadges := make(map[string]badge.Item)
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
        OnActivate: func() { model.ShowAll[projectID] = !model.ShowAll[projectID]; changed.Notify() },
    }
    moreBadges[more.ID] = badge.Item{Label: label}
    if unread > 0 {
        moreBadges[more.ID] = badge.Item{Size: badge.BadgeSmall, Count: unread, Color: status.SessionUnreadColor(c.Theme()),
            Label: label + " · " + HIDDEN_UNREAD_LABEL + " · " + strconv.Itoa(unread)}
    }
    project.Children = append(project.Children, more)
}

`
	source = "    " + strings.ReplaceAll(strings.TrimSpace(source), "\n", "\n    ") + "\n"
	return strings.NewReplacer("LESS_LABEL", strconv.Quote(projectNavigationText(language, "less")), "MORE_LABEL", strconv.Quote(projectNavigationText(language, "moreLabel")), "HIDDEN_UNREAD_LABEL", strconv.Quote(projectNavigationText(language, "hiddenUnreadLabel"))).Replace(source)
}
