package sidebarexamples

import (
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

// ProjectNavModel holds caller-owned tree data, session status observations,
// context menu states, undo-archive states, and display flags for Sidebar-10.
type ProjectNavModel struct {
	Nodes        []sidebar.SidebarNode
	Observations map[string]sidebar.SessionStatus
	RowMenus     map[string]*menu.ActionMenuState
	Archives     map[string]*undobutton.State
	Archived     map[string]bool
	ShowAll      map[string]bool
	Labels       map[string]string
	Scroll       *ui.ScrollState
	Pending      map[string]uint64
	Changed      *ui.Signal[bool]
	SourceEpoch  uint64

	rowVisible      map[string]ui.Reader[bool]
	archiveWatchers int
}

// Invalidate refreshes the mounted rows after same-source host edits such as a
// read receipt or adding and removing sessions within the current source.
func (m *ProjectNavModel) Invalidate() {
	if m.Changed != nil {
		m.Changed.Notify()
	}
}

// ReplaceSource switches the model to a new project tree and cancels active
// undo windows, in-flight archive receipts, pending removal markers, and row
// menus in one place. Same-source additions and removals update Nodes directly
// and call Invalidate instead.
func (m *ProjectNavModel) ReplaceSource(nodes []sidebar.SidebarNode) {
	m.Nodes = nodes
	clear(m.Labels)
	m.resetTransient()
	m.Invalidate()
}

// WatchArchives binds archive settlement and row removal to the current owner
// if not already bound. Call once at the owning window root so settled archives
// still remove rows while the sidebar view is unmounted.
func (m *ProjectNavModel) WatchArchives() {
	if m.archiveWatchers > 0 {
		return
	}
	if m.Changed == nil {
		m.Changed = ui.NewSignal(false)
	}
	m.archiveWatchers++
	ui.OnCleanup(func() { m.archiveWatchers-- })
	ui.Watch(func() bool {
		m.Changed.Get()
		for id := range m.Archived {
			if st := m.Archives[id]; st == nil || st.Phase() != undobutton.Succeeded || st.Settled() {
				return true
			}
		}
		return false
	}, func(ready, _ bool) {
		if ready {
			m.pruneSettled()
		}
	})
}

func (m *ProjectNavModel) pruneSettled() {
	removed := false
	for i := range m.Nodes {
		project := &m.Nodes[i]
		project.Children = slices.DeleteFunc(project.Children, func(n sidebar.SidebarNode) bool {
			if !m.Archived[n.ID] {
				return false
			}
			st := m.Archives[n.ID]
			if st != nil && st.Phase() == undobutton.Succeeded && !st.Settled() {
				return false
			}
			delete(m.Archived, n.ID)
			if st != nil {
				st.Reset()
				delete(m.Archives, n.ID)
			}
			removed = true
			return true
		})
	}
	for id := range m.Archived {
		if !m.ContainsSession(id) {
			delete(m.Archived, id)
		}
	}
	if removed {
		m.Invalidate()
	}
}

// ContainsSession reports whether id is currently present as a child session in Nodes.
func (m *ProjectNavModel) ContainsSession(id string) bool {
	for i := range m.Nodes {
		if slices.ContainsFunc(m.Nodes[i].Children, func(n sidebar.SidebarNode) bool { return n.ID == id }) {
			return true
		}
	}
	return false
}

// NodeLabel returns the display name for a project or session id from Labels or Nodes.
func (m *ProjectNavModel) NodeLabel(id string) string {
	if label := m.Labels[id]; label != "" {
		return label
	}
	for i := range m.Nodes {
		if m.Nodes[i].ID == id && m.Nodes[i].Label != "" {
			return m.Nodes[i].Label
		}
		for _, child := range m.Nodes[i].Children {
			if child.ID == id && child.Label != "" {
				return child.Label
			}
		}
	}
	return id
}

// BindRowVisible tracks whether a mounted row is in view so hidden failures
// announce once on the window without duplicating visible-row announcements.
func (m *ProjectNavModel) BindRowVisible(id string, inView ui.Reader[bool]) func() {
	if m.rowVisible == nil {
		m.rowVisible = make(map[string]ui.Reader[bool])
	}
	m.rowVisible[id] = inView
	return func() {
		if m.rowVisible[id] == inView {
			delete(m.rowVisible, id)
		}
	}
}

// RowVisible reports whether the row for id is currently mounted and in view.
func (m *ProjectNavModel) RowVisible(id string) bool {
	inView := m.rowVisible[id]
	return inView != nil && inView.Peek()
}

func (m *ProjectNavModel) resetTransient() {
	m.SourceEpoch++
	clear(m.Pending)
	clear(m.Archived)
	for _, st := range m.Archives {
		st.Reset()
	}
	for _, st := range m.RowMenus {
		st.Dismiss()
	}
}

// Close releases retained undo and context menu states held by the model.
func (m *ProjectNavModel) Close() {
	m.resetTransient()
}

// ProjectNavigation01 demonstrates composing sidebar.Sidebar for project and session
// navigation with folded "Show more" projections, unread indicators, undo-to-archive
// row actions, and per-row context menus.
//
//mila:example Sidebar-10
func ProjectNavigation01(
	model *ProjectNavModel,
	selectedID *ui.Signal[string],
	navigateOriginalDestination func(string),
	confirmOriginalRead func(string),
	requestOriginalObject func(id, action string),
	requestArchive func(id string, ticket uint64, complete func(error)),
	requestHome func(),
) {
	// Keep model (*sidebarexamples.ProjectNavModel from examples/sidebar)
	// and selectedID (*ui.Signal[string]) on the owning window, and call
	// model.WatchArchives() once at the window root so settled archives still
	// prune rows while this view is unmounted.
	// Call model.Invalidate() after same-source edits (read receipts, adding or
	// removing sessions). Call model.ReplaceSource(nextNodes) when switching to
	// a new source, and model.Close() on permanent window close.
	sample := model.Nodes == nil
	if sample {
		model.Nodes = []sidebar.SidebarNode{
			{ID: "project-studio", Label: "studio-app", Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "conversation-spacing", Label: "Sidebar spacing and hierarchy", Icon: brands.Must("openai")},
				{ID: "conversation-review", Label: "Review component interactions", Icon: brands.Must("gemini")},
				{ID: "conversation-notes", Label: "Design notes and decisions", Icon: brands.Must("claude")},
				{ID: "conversation-tests", Label: "Review long conversation titles, narrow sidebar truncation, and archive action alignment", Icon: brands.Must("openai")},
				{ID: "conversation-release", Label: "Release planning and acceptance", Icon: brands.Must("gemini")},
				{ID: "conversation-docs", Label: "Organize component documentation", Icon: brands.Must("claude")},
				{ID: "conversation-performance", Label: "Scrolling and performance review", Icon: brands.Must("openai")},
			}},
			{ID: "project-docs", Label: "docs-site", Children: []sidebar.SidebarNode{
				{ID: "conversation-guide", Label: "Usage guide", Icon: brands.Must("openai")},
			}},
		}
		model.Observations = map[string]sidebar.SessionStatus{
			"conversation-spacing":     {Tone: session.Running, Unread: true},
			"conversation-review":      {Tone: session.Waiting, Unread: false},
			"conversation-notes":       {Tone: session.Idle, Unread: true},
			"conversation-guide":       {Tone: session.Offline, Unread: false},
			"conversation-tests":       {Tone: session.Idle, Unread: false},
			"conversation-release":     {Tone: session.Idle, Unread: false},
			"conversation-docs":        {Tone: session.Waiting, Unread: true},
			"conversation-performance": {Tone: session.Running, Unread: false},
		}
	}
	if sample {
		model.Labels = make(map[string]string)
		for _, project := range model.Nodes {
			model.Labels[project.ID] = project.Label
			for _, child := range project.Children {
				model.Labels[child.ID] = child.Label
			}
		}
	}

	if model.RowMenus == nil {
		model.RowMenus = make(map[string]*menu.ActionMenuState)
	}
	if model.Archives == nil {
		model.Archives = make(map[string]*undobutton.State)
	}
	if model.Archived == nil {
		model.Archived = make(map[string]bool)
	}
	if model.ShowAll == nil {
		model.ShowAll = make(map[string]bool)
	}
	if model.Changed == nil {
		model.Changed = ui.NewSignal(false)
	}
	if model.Pending == nil {
		model.Pending = make(map[string]uint64)
	}
	if model.Scroll == nil {
		model.Scroll = ui.NewScrollState()
	}
	changed := model.Changed
	model.WatchArchives()
	c := ui.Current()
	pending := model.Pending
	// Deliver the receipt on the UI thread. Only the latest request for the
	// current source may apply; switching sources via ReplaceSource invalidates
	// pending countdowns, in-flight receipts, and removal markers together.
	submitArchive := func(id string, ticket uint64, state *undobutton.State) {
		epoch := model.SourceEpoch
		if model.Archives[id] != state || !model.ContainsSession(id) {
			state.Reset()
			return
		}
		label := model.NodeLabel(id)
		pending[id] = ticket
		requestArchive(id, ticket, func(err error) {
			if pending[id] != ticket || model.SourceEpoch != epoch {
				return
			}
			delete(pending, id)
			if model.Archives[id] == state && !state.Complete(ticket, err) {
				return
			}
			if err != nil {
				if !model.RowVisible(id) {
					c.Announce("Archive failed · " + label)
				}
				return
			}
			model.Archived[id] = true
			if selectedID.Peek() == id {
				selectedID.Set("")
				requestHome()
			}
			changed.Notify()
		})
	}
	tokens := theme.TokensOf()
	type projection struct {
		nodes  []sidebar.SidebarNode
		badges map[string]badge.Item
	}
	window := ui.NewMemo(func() *projection {
		changed.Get()
		tok := tokens.Get()
		// Project disclosure stays with the original model; the visible list is a projection.
		displayNodes := slices.Clone(model.Nodes)
		moreBadges := make(map[string]badge.Item)
		for i := range displayNodes {
			project := &displayNodes[i]
			projectID := project.ID
			if project.Open == nil {
				project.Open = &model.Nodes[i].Expanded
			}
			project.Icon = icons.Folder()
			if *project.Open {
				project.Icon = icons.FolderOpen()
			}
			children := project.Children
			all := model.ShowAll[projectID]
			count := len(children)
			if !all && count > 5 {
				count = 5
			}
			project.Children = slices.Clone(children[:count])
			applyUnreadColors := func() {
				for j := range project.Children {
					n := &project.Children[j]
					n.IconColor = style.Transparent
					observation := model.Observations[n.ID]
					if session.HasUnread(observation.Tone, observation.Unread) {
						n.IconColor = session.UnreadColor(tok)
					}
				}
			}
			if len(children) <= 5 {
				applyUnreadColors()
				continue
			}
			label, icon := "Show less", icons.ChevronUp()
			if !all {
				activeID := selectedID.Get()
				for _, n := range children[5:] {
					if n.ID == activeID {
						project.Children[4] = n
						break
					}
				}
				label, icon = "Show more · "+strconv.Itoa(len(children)-5), icons.ChevronDown()
			}
			applyUnreadColors()
			unread := 0
			if !all {
				for _, n := range children {
					if slices.ContainsFunc(project.Children, func(shown sidebar.SidebarNode) bool { return shown.ID == n.ID }) {
						continue
					}
					observation := model.Observations[n.ID]
					if session.HasUnread(observation.Tone, observation.Unread) {
						unread++
					}
				}
			}
			more := sidebar.SidebarNode{
				ID:    "project-more:" + projectID,
				Label: label,
				Icon:  icon,
				OnActivate: func() {
					model.ShowAll[projectID] = !model.ShowAll[projectID]
					changed.Notify()
				},
			}
			moreBadges[more.ID] = badge.Item{Label: label}
			if unread > 0 {
				moreBadges[more.ID] = badge.Item{
					Size:  badge.Small,
					Count: unread,
					Color: session.UnreadColor(tok),
					Label: label + " · Hidden unread conversations · " + strconv.Itoa(unread),
				}
			}
			project.Children = append(project.Children, more)
		}
		return &projection{displayNodes, moreBadges}
	})

	disabled := false
	options := sidebar.Options{
		Label:            prop.Str("Project & Session Navigation"),
		SelectedID:       selectedID.Get,
		TreeGuides:       true,
		AnimateChanges:   true,
		NeutralSelection: true,
		HideDisclosure:   true,
		ContentPadding:   [4]float32{18, 16, 18, 16},
		GuideRowHeight:   34,
		GuideGroupGap:    6,
		Scroll:           model.Scroll,

		OnSelect: navigateOriginalDestination,
		OnToggle: func(string, bool) { changed.Notify() },
	}
	slot := style.Of(
		style.Width(28),
		style.Height(28),
		style.NoShrink(true),
		style.Justify(style.Center),
		style.Align(style.Center),
	)
	onPrimaryClick := func(el ui.Element, fn func()) {
		var pressed, reject bool
		el.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				pressed = ev.Button == 0
				reject = false
			case ui.PointerRelease:
				if ev.Button == 0 {
					if !pressed {
						reject = true
						c.Post(func() { reject = false })
					}
					pressed = false
				}
			case ui.PointerCancel:
				pressed, reject = false, false
			}
		}).OnKey(func(ui.KeyEvent) bool {
			reject = false
			return false
		}).OnClick(func() {
			if reject {
				reject = false
				return
			}
			fn()
		})
	}
	buildTrailing := func(id string, row ui.Element) {
		if strings.HasPrefix(id, "project-more:") {
			label := func() string { return window.Get().badges[id].Label }
			row.Style(style.Margin(4, 0, 6, 0)).Label(label).Tooltip(label)
			ui.Box().Style(slot).Children(func() {
				ui.Show(func() bool { return window.Get().badges[id].Count > 0 }, func() {
					badge.Count(func() int { return window.Get().badges[id].Count }, badge.Options{
						Size:       badge.Small,
						Color:      func() style.Color { return window.Get().badges[id].Color },
						Decorative: true,
					}).Disabled(disabled)
				})
			})
			return
		}
		label := func() string { changed.Get(); return model.NodeLabel(id) }
		archived := func() bool { changed.Get(); return model.Archived[id] }
		conversation := !slices.ContainsFunc(model.Nodes, func(n sidebar.SidebarNode) bool { return n.ID == id })
		primary := "New conversation"
		observation := func() sidebar.SessionStatus { changed.Get(); return model.Observations[id] }
		if conversation {
			primary = "Archive"
			// Reopening the current destination still requests a read receipt.
			onPrimaryClick(row, func() {
				if disabled || archived() {
					return
				}
				if selectedID.Peek() != id {
					options.OnSelect(id)
				}
				confirmOriginalRead(id)
				changed.Notify()
			})
			rowLabel := ui.NewSignal("").OwnedWrite()
			ui.Watch(func() string {
				o := observation()
				name := label() + " · " + session.StatusText(o.Tone)
				if session.HasUnread(o.Tone, o.Unread) {
					name += " · Unread replies"
				}
				return name
			}, func(next, _ string) {
				rowLabel.Set(next)
			})
			row.Group().Label(rowLabel.Get).IgnoreInput(archived).AccessDisabled(archived)
		}
		tail := ui.Box().Style(slot)
		tail.Children(func() {
			if !conversation {
				action := sidebar.RowAction(row, primary, icons.MessageSquarePlus()).Label(func() string { return primary + " · " + label() })
				onPrimaryClick(action, func() {
					if !disabled {
						requestOriginalObject(id, "new")
					}
				})
				return
			}
			if model.Archives[id] == nil {
				model.Archives[id] = new(undobutton.State)
			}
			state := model.Archives[id]
			ui.OnCleanup(model.BindRowVisible(id, row.InView(ui.InViewOptions{})))
			hover := ui.NewSignal(false)
			tail.OnHover(hover.Set)
			active := func() bool { return state.Phase() != undobutton.Idle || hover.Get() }
			var action ui.Element
			ui.Show(func() bool { return observation().Tone != session.Offline }, func() {
				session.StatusDot(
					func() session.Tone { return observation().Tone },
					session.StatusOptions{
						Unread: func() bool { return observation().Unread },
					},
				).IgnoreInput(true).Style(style.Opacity(func() float32 {
					if active() || row.FocusVisible() || action.Valid() && action.Focused() {
						return 0
					}
					return 1
				}), style.GroupHover(style.Opacity(0)))
			})
			archive := undobutton.Button(state, func() string { return primary + " · " + label() }, undobutton.Options{
				Style:        button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
				Icon:         icons.Archive,
				UndoLabel:    func() string { return "Undo archive · " + label() },
				SuccessLabel: func() string { return "Archived · " + label() },
				OnCommit:     func(ticket uint64) { submitArchive(id, ticket, state) },
			})
			action = sidebar.StyleRowAction(row, archive, active).Style(style.Position(style.Absolute), style.Insets(0))
		})
		if model.RowMenus[id] == nil {
			model.RowMenus[id] = menu.NewActionMenuState()
		}
		actions := []menu.ActionItem{{
			ID:       "rename",
			Label:    "Rename",
			Icon:     icons.Pencil(),
			OnInvoke: func(original string) { requestOriginalObject(original, "rename") },
		}}
		if !conversation {
			actions = append(actions, menu.ActionItem{
				ID:       "new",
				Label:    primary,
				Icon:     icons.MessageSquarePlus(),
				OnInvoke: func(original string) { requestOriginalObject(original, "new") },
			})
		}
		menu.ActionMenu(model.RowMenus[id], menu.ActionMenuOptions{
			ObjectID:     prop.Str(id),
			Title:        label,
			ContextOnly:  true,
			TriggerLabel: func() string { return "Object actions · " + label() },
			Disabled:     func() bool { return disabled || archived() },
			Actions:      func() []menu.ActionItem { return actions },
		}, row)
	}

	options.Trailing = buildTrailing
	sidebar.Sidebar(nil, func() []sidebar.SidebarNode { return window.Get().nodes }, options).
		Disabled(disabled).Style(style.Width(340), style.MaxWidth(style.Percent(100)), style.Height(360))
}
