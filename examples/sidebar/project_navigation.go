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

// ProjectNavModel belongs to the window. Keep session IDs stable for an
// object's lifetime and use a new ID when replacing it within a source.
type ProjectNavModel struct {
	Nodes        []sidebar.SidebarNode
	Observations map[string]sidebar.SessionStatus
	RowMenus     map[string]*menu.ActionMenuState
	Archives     map[string]*Archive
	ShowAll      map[string]bool
	Labels       map[string]string
	Scroll       *ui.ScrollState
	Changed      ui.Signal[bool]
}

// Archive tracks a single attempt and its current presentation, if any.
type Archive struct {
	*undobutton.State
	InView ui.Reader[bool]
}

// Invalidate publishes edits to the current tree and retires removed objects.
func (m *ProjectNavModel) Invalidate() {
	m.publish(false)
}

// ReplaceSource retires the previous tree even when the next one reuses IDs.
func (m *ProjectNavModel) ReplaceSource(nodes []sidebar.SidebarNode) {
	m.Nodes = nodes
	m.publish(true)
}

func (m *ProjectNavModel) publish(replace bool) {
	if m.Archives == nil {
		m.Archives = make(map[string]*Archive)
	}
	m.Labels = make(map[string]string)
	for _, project := range m.Nodes {
		m.Labels[project.ID] = project.Label
		for _, child := range project.Children {
			m.Labels[child.ID] = child.Label
		}
	}
	m.retire(m.Labels, replace)
	m.Changed.OwnedWrite().Notify()
}

func (m *ProjectNavModel) retire(live map[string]string, replace bool) {
	for id, op := range m.Archives {
		_, keep := live[id]
		if !keep || replace {
			if keep && op.InView != nil {
				// A keyed row can keep its button across source changes.
				m.Archives[id] = &Archive{op.State, op.InView}
			} else {
				delete(m.Archives, id)
			}
			op.Reset()
		}
	}
	for id, menu := range m.RowMenus {
		_, keep := live[id]
		if !keep || replace {
			menu.Dismiss()
		}
		if !keep {
			delete(m.RowMenus, id)
		}
	}
}

// Close releases the window's actions and menus.
func (m *ProjectNavModel) Close() {
	m.retire(nil, true)
}

// ArchiveState returns the current action, if any.
func (m *ProjectNavModel) ArchiveState(id string) *undobutton.State {
	if op := m.Archives[id]; op != nil {
		return op.State
	}
	return nil
}

// WatchArchives runs once at the window root, outside any switchable page.
func (m *ProjectNavModel) WatchArchives() {
	ui.Watch(func() bool {
		m.Changed.Get()
		for _, op := range m.Archives {
			if op.Settled() {
				return true
			}
		}
		return false
	}, func(ready, _ bool) {
		if !ready {
			return
		}
		for i := range m.Nodes {
			p := &m.Nodes[i]
			p.Children = slices.DeleteFunc(p.Children, func(n sidebar.SidebarNode) bool {
				return m.ArchiveState(n.ID).Settled()
			})
		}
		m.Invalidate()
	})
}

// BindArchive reconnects a remounted button and records each fresh activation.
func (m *ProjectNavModel) BindArchive(id string, state *undobutton.State, button ui.Element) {
	visible := button.InView(ui.InViewOptions{})
	if op := m.Archives[id]; op != nil {
		op.InView = visible
	} else {
		m.Archives[id] = &Archive{state, visible}
	}
	ui.Watch(func() bool {
		p := state.Phase()
		return p == undobutton.Idle || p == undobutton.Failed
	}, func(ready, wasReady bool) {
		if wasReady && !ready {
			m.Archives[id] = &Archive{state, visible}
		}
	})
	ui.OnCleanup(func() {
		if op := m.Archives[id]; op != nil && op.InView == visible {
			op.InView = nil
			if state.Phase() == undobutton.Idle {
				delete(m.Archives, id)
			}
		}
	})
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
	// Use a fresh ID for a replacement session. Publish edits with
	// model.Invalidate(), change sources with model.ReplaceSource(nextNodes),
	// and call model.Close() on permanent window close.
	if model.Nodes == nil {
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
	if model.Archives == nil {
		model.Invalidate()
	}
	if model.RowMenus == nil {
		model.RowMenus = make(map[string]*menu.ActionMenuState)
	}
	if model.ShowAll == nil {
		model.ShowAll = make(map[string]bool)
	}
	if model.Scroll == nil {
		model.Scroll = ui.NewScrollState()
	}
	changed := &model.Changed
	c := ui.Current()
	// Deliver receipts on the UI thread. Completion and selection can both
	// notify host code that switches the source or retires the window.
	submitArchive := func(id string, ticket uint64) {
		op := model.Archives[id]
		requestArchive(id, ticket, func(err error) {
			if model.Archives[id] != op || !op.Complete(ticket, err) {
				return
			}
			if err != nil {
				if model.Archives[id] == op && (c.WindowHidden().Peek() || op.InView == nil || !op.InView.Peek()) {
					c.Announce("Archive failed · " + model.Labels[id])
				}
				return
			}
			changed.Notify()
			if model.Archives[id] == op && selectedID.Peek() == id {
				selectedID.Set("")
				if model.Archives[id] == op {
					requestHome()
				}
			}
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
			label, icon := "Show less", icons.ChevronUp()
			if !all && len(children) > 5 {
				activeID := selectedID.Get()
				for _, n := range children[5:] {
					if n.ID == activeID {
						project.Children[4] = n
						break
					}
				}
				label, icon = "Show more · "+strconv.Itoa(len(children)-5), icons.ChevronDown()
			}
			for j := range project.Children {
				n := &project.Children[j]
				n.IconColor = style.Transparent
				observation := model.Observations[n.ID]
				if session.HasUnread(observation.Tone, observation.Unread) {
					n.IconColor = session.UnreadColor(tok)
				}
			}
			if len(children) <= 5 {
				continue
			}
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
		label := func() string { changed.Get(); return model.Labels[id] }
		archived := func() bool {
			changed.Get()
			return model.ArchiveState(id).Phase() == undobutton.Succeeded
		}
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
			row.Group().Label(func() string {
				o := observation()
				name := label() + " · " + session.StatusText(o.Tone)
				if session.HasUnread(o.Tone, o.Unread) {
					name += " · Unread replies"
				}
				return name
			}).IgnoreInput(archived).AccessDisabled(archived)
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
			state := model.ArchiveState(id)
			if state == nil {
				state = new(undobutton.State)
			}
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
				OnCommit:     func(ticket uint64) { submitArchive(id, ticket) },
			})
			model.BindArchive(id, state, archive)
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
