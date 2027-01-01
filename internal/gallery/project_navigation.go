package gallery

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

const (
	projectNavigationID          = "project-session-navigation"
	projectNavigationFormIndex   = len(ordinarySidebarIDs)
	projectNavigationActionWidth = 28
)

var projectNavigationArchiveTransition = ui.Transition{
	Animation:    ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut},
	ExitDuration: theme.DurationFast, Position: true, Colors: true, Opacity: true,
}

type projectNavigationExamples struct {
	detail, module, preview *projectNavigationForm
	rev                     *ui.Signal[uint64]
	windowWatched           bool
}

type projectNavObservation struct {
	Tone         session.Tone
	Unread       bool
	ReduceMotion bool
}

type projectNavigationForm struct {
	sidebarForm
	changed            *ui.Signal[bool]
	scroll             *ui.ScrollState
	Archives           map[string]*undobutton.State
	Archived           map[string]bool
	ShowAll            map[string]bool
	Observations       map[string]projectNavObservation
	RowMenus           map[string]*menu.ActionMenuState
	ItemLabels         map[string]string
	ArchiveReflowUntil time.Time
	archiveWatchers    int
}

func newProjectNavigationSidebar() sidebarForm {
	return sidebarForm{Nodes: projectNavigationNodes(), Selected: "conversation-spacing", WithIcons: true}
}

func newProjectNavigationForm() projectNavigationForm {
	return projectNavigationForm{
		sidebarForm: newProjectNavigationSidebar(), changed: ui.NewSignal(false).OwnedWrite(), scroll: ui.NewScrollState(),
		Observations: projectNavigationObservations(),
		RowMenus:     make(map[string]*menu.ActionMenuState),
		Archives:     make(map[string]*undobutton.State),
		Archived:     make(map[string]bool),
		ShowAll:      make(map[string]bool),
	}
}

func projectNavigationExample(slot **projectNavigationForm) *projectNavigationForm {
	if *slot == nil {
		form := newProjectNavigationForm()
		*slot = &form
	}
	return *slot
}

func (e *projectNavigationExamples) form(slot **projectNavigationForm) *projectNavigationForm {
	created := *slot == nil
	d := projectNavigationExample(slot)
	if created {
		if e.windowWatched {
			d.archiveWatchers++
		}
		if e.rev != nil {
			e.rev.Set(e.rev.Peek() + 1)
		}
	}
	return d
}

func (e *projectNavigationExamples) watchArchives() {
	if e.rev == nil {
		e.rev = ui.NewSignal[uint64](0).OwnedWrite()
	}
	e.windowWatched = true
	ui.OnCleanup(func() { e.windowWatched = false })
	rev := e.rev
	c := ui.Current()
	reduced := motion.Reduced()
	forms := func() [3]*projectNavigationForm { return [3]*projectNavigationForm{e.detail, e.module, e.preview} }
	ui.Watch(func() bool {
		rev.Get()
		ready := false
		for _, d := range forms() {
			ready = d != nil && d.hasSettledArchive() || ready
		}
		return ready
	}, func(ready, _ bool) {
		if !ready {
			return
		}
		for _, d := range forms() {
			if d != nil && d.hasSettledArchive() {
				d.pruneSettledArchives(c.Now(), reduced.Peek())
			}
		}
	})
}

func (d *projectNavigationForm) hasSettledArchive() bool {
	d.changed.Get()
	for _, project := range d.Nodes {
		for _, n := range project.Children {
			if !d.Archived[n.ID] {
				continue
			}
			if st := d.Archives[n.ID]; st.Phase() != undobutton.Succeeded || st.Settled() {
				return true
			}
		}
	}
	return false
}

func (d *projectNavigationForm) pruneSettledArchives(now time.Time, reduced bool) {
	removed := false
	for i := range d.Nodes {
		children := d.Nodes[i].Children
		kept := children[:0]
		for _, n := range children {
			st := d.Archives[n.ID]
			if d.Archived[n.ID] && (st.Phase() != undobutton.Succeeded || st.Settled()) {
				removed = true
				continue
			}
			kept = append(kept, n)
		}
		clear(children[len(kept):])
		d.Nodes[i].Children = kept
	}
	if !removed {
		return
	}
	if !reduced {
		d.ArchiveReflowUntil = now.Add(projectNavigationArchiveTransition.Animation.Duration)
	}
	d.changed.Notify()
}

func (d *projectNavigationForm) watchArchives() {
	if d.archiveWatchers > 0 {
		return
	}
	d.archiveWatchers++
	ui.OnCleanup(func() { d.archiveWatchers-- })
	c := ui.Current()
	reduced := motion.Reduced()
	ui.Watch(d.hasSettledArchive, func(ready, _ bool) {
		if ready {
			d.pruneSettledArchives(c.Now(), reduced.Peek())
		}
	})
}

func localizeProjectNavigation(nodes []sidebar.SidebarNode, language string) map[string]string {
	labels := make(map[string]string)
	for i := range nodes {
		project := &nodes[i]
		project.Label = projectNavigationText(language, project.ID)
		labels[project.ID] = project.Label
		for j := range project.Children {
			session := &project.Children[j]
			session.Label = projectNavigationText(language, session.ID)
			labels[session.ID] = session.Label
		}
	}
	return labels
}

func (d *projectNavigationForm) localize(language string) {
	language = exampleLocale([]string{language})
	if d.language != language {
		d.ItemLabels = localizeProjectNavigation(d.Nodes, language)
		d.language = language
	}
}

func (d *projectNavigationForm) reset(locale string) {
	for _, state := range d.Archives {
		state.Reset()
	}
	for _, state := range d.RowMenus {
		state.Dismiss()
	}
	changed := d.changed
	archiveWatchers := d.archiveWatchers
	*d = newProjectNavigationForm()
	d.changed = changed
	d.archiveWatchers = archiveWatchers
	d.localize(locale)
	changed.Notify()
}

func (d *projectNavigationForm) render(compact bool) {
	c := ui.Current()
	reduced := motion.Reduced()
	// Keep accepted receipts independent of the row. A folded or retired row
	// loses its success face, but it must never restore an archived object.
	d.watchArchives()
	type projection struct {
		nodes    []sidebar.SidebarNode
		badges   map[string]projectMoreBadge
		statuses map[string]session.Tone
	}
	tokens := theme.TokensOf()
	window := ui.NewMemo(func() *projection {
		d.changed.Get()
		locale := c.Locale()
		d.localize(locale)
		statuses := make(map[string]session.Tone)
		for i := range d.Nodes {
			project := &d.Nodes[i]
			open := project.Expanded
			if project.Open != nil {
				open = *project.Open
			}
			var status sidebarcore.ProjectStatus
			for j := range project.Children {
				n := &project.Children[j]
				n.IconColor = style.Transparent
				o := d.Observations[n.ID]
				if !open {
					status.Add(sidebarcore.SessionMeta{Tone: sidebarcore.SessionTone(o.Tone), Unread: o.Unread, Exiting: d.Archived[n.ID]})
				}
				if session.HasUnread(o.Tone, o.Unread) {
					n.IconColor = session.UnreadColor(tokens.Get())
				}
			}
			statuses[project.ID] = session.Tone(status.Tone)
		}
		nodes, badges := d.projectNavigationWindow(locale, session.UnreadColor(tokens.Get()))
		return &projection{nodes: nodes, badges: badges, statuses: statuses}
	})
	o := compactSidebarOptions(compact)
	o.GuideGroupGap = compactSidebarGroupGap
	o.Label = func() string { return sidebarFormLabel(projectNavigationFormIndex, c.Locale()) }
	o.SelectedID = func() string { d.changed.Get(); return d.Selected }
	o.Scroll = d.scroll
	o.OnSelect = d.openSession
	o.OnToggle = func(string, bool) { d.changed.Notify() }
	rows := make(map[string]ui.Element)
	focusNeighbor := func(id string) {
		for _, project := range window.Peek().nodes {
			for i, n := range project.Children {
				if n.ID != id {
					continue
				}
				for _, step := range []int{1, -1} {
					for j := i + step; j >= 0 && j < len(project.Children); j += step {
						other := project.Children[j].ID
						if strings.HasPrefix(other, "project-more:") {
							continue
						}
						if target := rows[other]; target.Valid() && !d.Archived[other] {
							target.Focus(ui.FocusOptions{FocusVisible: true})
							return
						}
					}
				}
				rows[project.ID].Focus(ui.FocusOptions{FocusVisible: true})
				return
			}
		}
	}
	o.Trailing = func(id string, row ui.Element) {
		rows[id] = row
		ui.OnCleanup(func() {
			if rows[id] == row {
				delete(rows, id)
			}
		})
		if strings.HasPrefix(id, "project-more:") {
			label := func() string { return window.Get().badges[id].label }
			row.Style(style.Margin(4, 0, 6, 0)).Label(label).Tooltip(label)
			ui.Box().Style(projectTailStyle()).Children(func() {
				ui.Show(func() bool { return window.Get().badges[id].count > 0 }, func() {
					badge.Count(func() int { return window.Get().badges[id].count }, badge.Options{
						Size:       badge.Small,
						Color:      func() style.Color { return window.Get().badges[id].color },
						Decorative: true,
					}).Disabled(func() bool { d.changed.Get(); return d.Disabled })
				})
			})
			return
		}
		d.projectNavigationTrailing(id, row, reduced, focusNeighbor, func() session.Tone { return window.Get().statuses[id] })
	}
	pane := sidebar.Sidebar(nil, func() []sidebar.SidebarNode { return window.Get().nodes }, o).
		Disabled(func() bool { d.changed.Get(); return d.Disabled }).
		Key("sidebar").Style(style.Width(float32(sidebarFormWidth(projectNavigationFormIndex))), style.MaxWidth(style.Percent(100)), style.Height(sidebarFormHeight(projectNavigationFormIndex, compact)))
	if !compact {
		pane.Style(style.Background(style.Palette.Background), theme.Style(func(t *theme.Tokens) style.Attr {
			return style.Radius(theme.OuterRadius(t.Radius.Panel, theme.SpaceTight))
		}), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(style.Palette.Border.Alpha(.45)))
	}
}

func (s *State) projectNavigationDetail() documentDetail {
	slot := &s.projectNavigation.detail
	if s.Browser.ModuleStageOnly {
		slot = &s.projectNavigation.module
	}
	d := s.projectNavigation.form(slot)
	var code string
	if !s.Browser.ModuleStageOnly {
		code = compiledExample("Sidebar-10")
	}
	return documentDetail{
		Stages: []documentStage{{
			ID: "usage", Title: navCopy(s.locale, "Usage"),
			Preview: func(_ float32) { d.render(false) },
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					disabled := ui.NewSignal(d.Disabled)
					ui.Watch(func() bool { d.changed.Get(); return d.Disabled }, func(v, _ bool) { disabled.Set(v) })
					checkbox.Checkbox(disabled, checkbox.Options{Label: liveText(navCopy, "Disabled")}).OnChange(func() { d.Disabled = disabled.Peek(); d.changed.Notify() })
					button.Button(liveText(navSettingsCopy, "Reset"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}, Icon: icons.RotateCcw}).OnClick(func() { d.reset(c.Locale()) })
				})
			},
			Feedback: func() {
				c := ui.Current()
				ui.Show(func() bool { d.changed.Get(); return d.Last != "" }, func() {
					ui.Text(func() string { d.changed.Get(); return projectNavigationFeedback(c.Locale(), d.Last) }).Style(navCaption()).Role(ui.RoleStatus)
				})
			},
		}}, Code: code,
	}
}

func navCaption() style.Attr {
	return paintutil.CaptionSize(theme.TokensOf())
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

func projectNavigationObservations() map[string]projectNavObservation {
	return map[string]projectNavObservation{
		"conversation-spacing":     {Tone: session.Running, Unread: true},
		"conversation-review":      {Tone: session.Waiting},
		"conversation-notes":       {Tone: session.Idle, Unread: true},
		"conversation-guide":       {Tone: session.Offline},
		"conversation-tests":       {Tone: session.Idle},
		"conversation-release":     {Tone: session.Idle},
		"conversation-docs":        {Tone: session.Waiting, Unread: true},
		"conversation-performance": {Tone: session.Running},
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

func projectTailStyle() style.Attr {
	return style.Of(style.Width(projectNavigationActionWidth), style.Height(projectNavigationActionWidth), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
}

// The sidebar deduplicates navigation. The demo also acknowledges a second
// opening of the same destination, independently of selection changes.
func (d *projectNavigationForm) openSession(id string) {
	if d.Disabled || d.Archived[id] {
		return
	}
	if d.Selected != id {
		d.selectNode(id)
	}
	if o, ok := d.Observations[id]; ok {
		o.Unread = false
		if o.Tone == session.Unread {
			o.Tone = session.Idle
		}
		d.Observations[id] = o
	}
	d.changed.Notify()
}

func (d *projectNavigationForm) projectNavigationTrailing(id string, row ui.Element, reduced ui.Reader[bool], focusNeighbor func(string), projectTone func() session.Tone) {
	c := ui.Current()
	label := func() string { return projectNavigationText(c.Locale(), id) }
	conversation := !sidebarNodesContainID(d.Nodes, id)
	primary := liveText(projectNavigationText, "new")
	report := func(event string) { d.Last = event + " · " + id; d.changed.Notify() }
	archived := func() bool { d.changed.Get(); return d.Archived[id] }
	if conversation {
		primary = liveText(projectNavigationText, "archive")
		row.Group().Label(func() string {
			d.changed.Get()
			o := d.Observations[id]
			name := label() + " · " + i18n.SessionStatusTextIn(c, string(o.Tone))
			if session.HasUnread(o.Tone, o.Unread) {
				name += " · " + projectNavigationText(c.Locale(), "unread")
			}
			return name
		}).IgnoreInput(archived).AccessDisabled(archived)
		row.Style(style.Dynamic(func() style.Attr {
			d.changed.Get()
			if reduced.Get() || !c.Now().Before(d.ArchiveReflowUntil) {
				return style.Attr{}
			}
			return ui.Animate(&projectNavigationArchiveTransition)
		}))
		projectRowClick(row, func() { d.openSession(id) })
	}
	slot := ui.Box().Style(projectTailStyle())
	slot.Children(func() {
		if !conversation {
			tone := ui.NewMemo(projectTone)
			hover := overlay.RowHover(row)
			row.Label(func() string {
				loc := c.Locale()
				switch tone.Get() {
				case session.Waiting:
					return label() + " · " + i18n.TextFor(loc, "filterNeedsAttention", nil)
				case session.Running:
					return label() + " · " + i18n.TextFor(loc, "workspaceNavStatusRunning", nil)
				case session.Unread:
					return i18n.TextFor(loc, "sessionWithUnread", map[string]any{"status": label()})
				}
				return label()
			})
			ui.Show(func() bool { return tone.Get() != "" }, func() {
				session.StatusDot(tone.Get, session.StatusOptions{}).IgnoreInput(true).AccessHidden(true).Hidden(func() bool {
					return hover.Get() || row.FocusVisible() || row.FocusWithin() && !row.Focused()
				})
			})
			action := sidebar.RowAction(row, primary, icons.MessageSquarePlus()).Style(style.Position(style.Absolute), style.Insets(0)).Label(func() string { return primary() + " · " + label() })
			mount.BindGuardedClick(action, func() bool { return !d.Disabled }, func() {
				report("new")
			})
			return
		}
		if d.Archives[id] == nil {
			d.Archives[id] = new(undobutton.State)
		}
		st := d.Archives[id]
		// Let the slot observe the pointer across both faces of the action.
		// A moving row can otherwise alternate hits between its dot and button.
		hover := ui.NewSignal(false)
		slot.OnHover(hover.Set)
		active := func() bool { return st.Phase() != undobutton.Idle || hover.Get() }
		var action ui.Element
		observation := func() projectNavObservation { d.changed.Get(); return d.Observations[id] }
		ui.Show(func() bool { return observation().Tone != session.Offline }, func() {
			galleryWithReduced(func() bool { return observation().ReduceMotion }, func() {
				session.StatusDot(
					func() session.Tone { return observation().Tone },
					session.StatusOptions{
						Unread: func() bool { return observation().Unread },
					},
				)
			}).IgnoreInput(true).Style(style.Opacity(func() float32 {
				if active() || row.FocusVisible() || action.Valid() && action.Focused() {
					return 0
				}
				return 1
			}), style.GroupHover(style.Opacity(0)))
		})
		archive := undobutton.Button(st, func() string { return primary() + " · " + label() }, undobutton.Options{
			Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}, Icon: icons.Archive,
			UndoLabel:    func() string { return projectNavigationText(c.Locale(), "undo") + " · " + label() },
			SuccessLabel: func() string { return projectNavigationText(c.Locale(), "archived") + " · " + label() },
			OnCommit: func(ticket uint64) {
				if d.Archives[id] != st || !st.Complete(ticket, nil) {
					return
				}
				if action.FocusVisible() || row.FocusVisible() {
					focusNeighbor(id)
				}
				d.Archived[id] = true
				if d.Selected == id {
					d.Selected = ""
					report("home")
				} else {
					report("archive")
				}
			},
		})
		action = sidebar.StyleRowAction(row, archive, active).Style(style.Position(style.Absolute), style.Insets(0))
		ui.Watch(st.Phase, func(now, prev undobutton.Phase) {
			if prev == undobutton.Pending && now == undobutton.Idle && action.Focused() && !action.FocusVisible() {
				row.Focus(ui.FocusOptions{NoRing: true, PreventScroll: true})
			}
		})
	})
	if d.RowMenus[id] == nil {
		d.RowMenus[id] = new(menu.ActionMenuState)
	}
	menu.ActionMenu(d.RowMenus[id], menu.ActionMenuOptions{
		ObjectID: prop.Str(id), Title: label, ContextOnly: true, TriggerLabel: func() string { return projectNavigationText(c.Locale(), "actions") + " · " + label() },
		Disabled: func() bool { return archived() || d.Disabled },
		Actions: func() []menu.ActionItem {
			locale := c.Locale()
			actions := []menu.ActionItem{{ID: "rename", Label: projectNavigationText(locale, "rename"), Icon: icons.Pencil(), OnInvoke: func(string) { report("rename") }}}
			if !conversation {
				actions = append(actions, menu.ActionItem{ID: "new", Label: projectNavigationText(locale, "new"), Icon: icons.MessageSquarePlus(), OnInvoke: func(string) { report("new") }})
			}
			return actions
		},
	}, row)
}

// OnClick replaces the default leaf handler on a container row.
func projectRowClick(row ui.Element, open func()) {
	mount.BindGuardedClick(row, nil, open)
}
