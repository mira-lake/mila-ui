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
}

// Invalidate refreshes the mounted rows after host edits such as a read receipt.
// Call it on the owning UI thread after updating Observations.
func (m *ProjectNavModel) Invalidate() {
	if m.Changed != nil {
		m.Changed.Notify()
	}
}

// Close releases retained undo and context menu states held by the model.
func (m *ProjectNavModel) Close() {
	clear(m.Pending)
	for _, st := range m.Archives {
		st.Reset()
	}
	for _, st := range m.RowMenus {
		st.Dismiss()
	}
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
	// and selectedID (*ui.Signal[string]) on the owning window.
	// Supply Nodes once. Observations and Labels are optional status and name overrides.
	// After applying a read receipt on the UI thread, call model.Invalidate()
	// to run model.Changed.Notify().
	// On permanent window close, model.Close() must clear(model.Pending), reset each
	// Archives state and dismiss each RowMenus state.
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
	labels := make(map[string]string)
	for _, project := range model.Nodes {
		labels[project.ID] = project.Label
		for _, child := range project.Children {
			labels[child.ID] = child.Label
		}
	}
	if sample {
		model.Labels = labels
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
	// Requests belong to this model, even while individual rows are folded.
	// Each ID belongs to its project and original list. Deleting a sibling
	// shifts rows within one backing array. Replacing the list changes that array.
	type sessionSource struct {
		project *sidebar.SidebarNode
		rows    *sidebar.SidebarNode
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
	pending := model.Pending
	archiveSources := make(map[string]sessionSource)
	// Replacing a project's session list invalidates active undo windows and
	// in-flight archive states even while the project is folded.
	ui.WatchFunc(changed.Get, func(_, _ bool) {
		for id, prev := range archiveSources {
			st := model.Archives[id]
			if st == nil || st.Phase() == undobutton.Idle {
				delete(archiveSources, id)
				continue
			}
			if sourceFor(id) != prev {
				delete(archiveSources, id)
				st.Reset()
			}
		}
	}, nil)
	// Deliver the receipt on the UI thread. Only the latest request may apply.
	submitArchive := func(id string, ticket uint64, state *undobutton.State) {
		source := sourceFor(id)
		if model.Archives[id] != state || source.project == nil {
			state.Reset()
			return
		}
		if prev, ok := archiveSources[id]; ok && prev != source {
			delete(archiveSources, id)
			state.Reset()
			return
		}
		pending[id] = ticket
		requestArchive(id, ticket, func(err error) {
			if pending[id] != ticket {
				return
			}
			delete(pending, id)
			if sourceFor(id) != source {
				return
			}
			if model.Archives[id] == state {
				state.Complete(ticket, err)
			}
			if err != nil {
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
	c := ui.Current()
	tokens := theme.TokensOf()
	type projection struct {
		nodes  []sidebar.SidebarNode
		badges map[string]badge.Item
	}
	window := ui.NewMemo(func() *projection {
		changed.Get()
		tok := tokens.Get()
		for i := range model.Nodes {
			project := &model.Nodes[i]
			project.Children = slices.DeleteFunc(project.Children, func(n sidebar.SidebarNode) bool {
				if !model.Archived[n.ID] {
					return false
				}
				state := model.Archives[n.ID]
				return state.Phase() != undobutton.Succeeded || state.Settled()
			})
			for j := range project.Children {
				n := &project.Children[j]
				n.IconColor = style.Transparent
				observation := model.Observations[n.ID]
				if session.HasUnread(observation.Tone, observation.Unread) {
					n.IconColor = session.UnreadColor(tok)
				}
			}
		}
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
			if len(children) <= 5 {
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
		label := model.Labels[id]
		if label == "" {
			label = labels[id]
		}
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
				name := label + " · " + session.StatusText(o.Tone)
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
				action := sidebar.RowAction(row, primary, icons.MessageSquarePlus()).Label(primary + " · " + label)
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
			// Record the original list slice when an undo window opens so list
			// replacement resets the state even if the row is folded.
			ui.Watch(state.Phase, func(phase, _ undobutton.Phase) {
				if phase == undobutton.Idle {
					delete(archiveSources, id)
				} else if _, ok := archiveSources[id]; !ok {
					if src := sourceFor(id); src.project != nil {
						archiveSources[id] = src
					}
				}
			})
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
			archive := undobutton.Button(state, primary+" · "+label, undobutton.Options{
				Style:        button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
				Icon:         icons.Archive,
				UndoLabel:    prop.Str("Undo archive · " + label),
				SuccessLabel: prop.Str("Archived · " + label),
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
			Title:        prop.Str(label),
			ContextOnly:  true,
			TriggerLabel: prop.Str("Object actions · " + label),
			Disabled:     func() bool { return disabled || archived() },
			Actions:      func() []menu.ActionItem { return actions },
		}, row)
	}

	options.Trailing = buildTrailing
	sidebar.Sidebar(nil, func() []sidebar.SidebarNode { return window.Get().nodes }, options).
		Disabled(disabled).Style(style.Width(340), style.MaxWidth(style.Percent(100)), style.Height(360))
}
