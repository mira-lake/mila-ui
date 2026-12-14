package gallery

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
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
}

type projectNavObservation struct {
	Tone         status.SessionTone
	Unread       bool
	ReduceMotion bool
}

type projectNavigationForm struct {
	sidebarForm
	changed            *ui.Signal[struct{}]
	scroll             *ui.ScrollState
	Archives           map[string]*button.UndoButtonState
	Archived           map[string]bool
	ShowAll            map[string]bool
	Observations       map[string]projectNavObservation
	RowMenus           map[string]*menu.ActionMenuState
	ItemLabels         map[string]string
	ArchiveReflowUntil time.Time
}

func newProjectNavigationSidebar() sidebarForm {
	return sidebarForm{Nodes: projectNavigationNodes(), Selected: "conversation-spacing", WithIcons: true}
}

func newProjectNavigationForm() projectNavigationForm {
	return projectNavigationForm{
		sidebarForm: newProjectNavigationSidebar(), changed: ui.NewSignal(struct{}{}).OwnedWrite(), scroll: ui.NewScrollState(),
		Observations: projectNavigationObservations(),
		RowMenus:     make(map[string]*menu.ActionMenuState),
		Archives:     make(map[string]*button.UndoButtonState),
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

func (d *projectNavigationForm) reset() {
	for _, state := range d.Archives {
		state.Close()
	}
	for _, state := range d.RowMenus {
		state.Close()
	}
	changed := d.changed
	*d = newProjectNavigationForm()
	d.changed = changed
	d.localize(ui.Current().Locale())
	changed.Notify()
}

func (d *projectNavigationForm) render(compact bool) {
	c := ui.Current()
	d.localize(c.Locale())
	reduced := motion.Reduced(false)
	// Keep accepted receipts independent of the row. A folded or retired row
	// loses its success face, but it must never restore an archived object.
	ui.Watch(func() bool {
		d.changed.Get()
		for _, project := range d.Nodes {
			for _, n := range project.Children {
				if !d.Archived[n.ID] {
					continue
				}
				if st := d.Archives[n.ID]; st.Phase() != button.UndoSucceeded || st.Settled() {
					return true
				}
			}
		}
		return false
	}, func(ready, _ bool) {
		if !ready {
			return
		}
		for i := range d.Nodes {
			d.Nodes[i].Children = slices.DeleteFunc(d.Nodes[i].Children, func(n sidebar.SidebarNode) bool {
				st := d.Archives[n.ID]
				return d.Archived[n.ID] && (st.Phase() != button.UndoSucceeded || st.Settled())
			})
		}
		if !reduced.Peek() {
			d.ArchiveReflowUntil = c.Now().Add(projectNavigationArchiveTransition.Animation.Duration)
		}
		d.changed.Notify()
	})
	type projection struct {
		nodes  []sidebar.SidebarNode
		badges map[string]projectMoreBadge
	}
	tokens := theme.TokensOf()
	window := ui.NewMemo(func() *projection {
		d.changed.Get()
		for i := range d.Nodes {
			for j := range d.Nodes[i].Children {
				n := &d.Nodes[i].Children[j]
				n.IconColor = style.Transparent
				o := d.Observations[n.ID]
				if status.SessionHasUnread(o.Tone, o.Unread) {
					n.IconColor = status.SessionUnreadColorForTokens(*tokens.Get())
				}
			}
		}
		nodes, badges := d.projectNavigationWindow(c.Locale(), status.SessionUnreadColorForTokens(*tokens.Get()))
		return &projection{nodes: nodes, badges: badges}
	})
	o := compactSidebarOptions(compact)
	o.GuideGroupGap = compactSidebarGroupGap
	o.Label = prop.Str(sidebarFormLabel(projectNavigationFormIndex, c.Locale()))
	o.SelectedID = func() string { d.changed.Get(); return d.Selected }
	o.Scroll = d.scroll
	o.OnSelect = d.openSession
	o.OnToggle = func(string, bool) { d.changed.Notify() }
	o.Trailing = func(id string, row ui.Element) {
		if strings.HasPrefix(id, "project-more:") {
			label := func() string { return window.Get().badges[id].label }
			row.Style(style.Margin(4, 0, 6, 0)).Label(label).Tooltip(label)
			ui.Box().Style(projectTailStyle()).Children(func() {
				ui.Show(func() bool { return window.Get().badges[id].count > 0 }, func() {
					badge.Count(func() int { return window.Get().badges[id].count }, badge.Options{
						Size:       badge.BadgeSmall,
						Color:      func() style.Color { return window.Get().badges[id].color },
						Decorative: true,
					}).Disabled(func() bool { d.changed.Get(); return d.Disabled })
				})
			})
			return
		}
		d.projectNavigationTrailing(id, row, reduced)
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
	d := projectNavigationExample(slot)
	var code func() string
	if !s.Browser.ModuleStageOnly {
		code = func() string {
			d.changed.Get()
			return sidebarFormCode(projectNavigationFormIndex, &d.sidebarForm, s.locale)
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID: "usage", Title: navCopy(s.locale, "Usage"),
			Preview: func(_ float32) { d.render(false) },
			Settings: func() {
				locale := ui.Current().Locale()
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					disabled := ui.NewSignal(d.Disabled)
					ui.Watch(func() bool { d.changed.Get(); return d.Disabled }, func(v, _ bool) { disabled.Set(v) })
					checkbox.Checkbox(disabled, checkbox.Options{Label: prop.Str(navCopy(locale, "Disabled"))}).OnChange(func() { d.Disabled = disabled.Peek(); d.changed.Notify() })
					button.Button(holdCopy(locale, "Reset"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}, Icon: icons.RotateCcw}).OnClick(d.reset)
				})
			},
			Feedback: func() {
				locale := ui.Current().Locale()
				ui.Show(func() bool { d.changed.Get(); return d.Last != "" }, func() {
					ui.Text(func() string { d.changed.Get(); return projectNavigationFeedback(locale, d.Last) }).Style(navCaption()).Role(ui.RoleStatus)
				})
			},
		}}, BuildCode: code,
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
		if o.Tone == status.SessionUnread {
			o.Tone = status.SessionIdle
		}
		d.Observations[id] = o
	}
	d.changed.Notify()
}

func (d *projectNavigationForm) projectNavigationTrailing(id string, row ui.Element, reduced ui.Reader[bool]) {
	c := ui.Current()
	locale := c.Locale()
	label := d.ItemLabels[id]
	conversation := !slices.ContainsFunc(d.Nodes, func(n sidebar.SidebarNode) bool { return n.ID == id })
	primary := projectNavigationText(locale, "new")
	report := func(event string) { d.Last = event + " · " + id; d.changed.Notify() }
	archived := func() bool { d.changed.Get(); return d.Archived[id] }
	if conversation {
		primary = projectNavigationText(locale, "archive")
		row.Group().Label(func() string {
			d.changed.Get()
			o := d.Observations[id]
			name := label + " · " + status.SessionStatusTextIn(c, o.Tone)
			if status.SessionHasUnread(o.Tone, o.Unread) {
				name += " · " + projectNavigationText(locale, "unread")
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
			action := sidebar.RowAction(row, primary, icons.MessageSquarePlus()).Label(primary + " · " + label)
			projectRowClick(action, func() {
				if !d.Disabled {
					report("new")
				}
			})
			return
		}
		if d.Archives[id] == nil {
			d.Archives[id] = new(button.UndoButtonState)
		}
		st := d.Archives[id]
		// Let the slot observe the pointer across both faces of the action.
		// A moving row can otherwise alternate hits between its dot and button.
		hover := ui.NewSignal(false)
		slot.OnHover(hover.Set)
		active := func() bool { return st.Phase() != button.UndoIdle || hover.Get() }
		var action ui.Element
		observation := func() projectNavObservation { d.changed.Get(); return d.Observations[id] }
		ui.Show(func() bool { return observation().Tone != status.SessionOffline }, func() {
			galleryWithReduced(func() bool { return observation().ReduceMotion }, func() {
				status.SessionStatusDot(
					func() status.SessionTone { return observation().Tone },
					status.SessionStatusOptions{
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
		archive := button.UndoButton(st, primary+" · "+label, button.UndoButtonOptions{
			Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}, Icon: icons.Archive,
			UndoLabel:    func() string { return projectNavigationText(locale, "undo") + " · " + label },
			SuccessLabel: func() string { return projectNavigationText(locale, "archived") + " · " + label },
			OnCommit: func(ticket uint64) {
				if d.Archives[id] != st || !st.Complete(ticket, nil) {
					return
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
	})
	if d.RowMenus[id] == nil {
		d.RowMenus[id] = new(menu.ActionMenuState)
	}
	actions := []menu.ActionItem{{ID: "rename", Label: projectNavigationText(locale, "rename"), Icon: icons.Pencil(), OnInvoke: func(string) { report("rename") }}}
	if !conversation {
		actions = append(actions, menu.ActionItem{ID: "new", Label: primary, Icon: icons.MessageSquarePlus(), OnInvoke: func(string) { report("new") }})
	}
	menu.ActionMenu(d.RowMenus[id], menu.ActionMenuOptions{
		ObjectID: prop.Str(id), Title: prop.Str(label), ContextOnly: true, TriggerLabel: prop.Str(projectNavigationText(locale, "actions") + " · " + label),
		Disabled: func() bool { return archived() || d.Disabled }, Actions: func() []menu.ActionItem { return actions },
	}, row)
}

// OnClick replaces the default leaf handler. Only accept a pointer release
// paired with this row's primary press. Keyboard and accessibility clicks
// arrive without a pointer release.
func projectRowClick(row ui.Element, open func()) {
	var probe ui.Element
	row.Children(func() {
		probe = ui.Box().Style(style.Position(style.Absolute), style.Width(1), style.Height(1), style.Disabled(style.Skew(45, 45))).IgnoreInput(true).AccessHidden(true)
	})
	// Inherited disabled state makes this probe non-invertible immediately,
	// including between the primary press and the next paint.
	available := func() bool {
		if !probe.Valid() {
			return false
		}
		_, _, ok := probe.WindowToLocal(0, 0)
		return ok
	}
	c := ui.Current()
	armed, reject := false, false
	row.OnPointer(func(e ui.PointerEvent) {
		switch e.Kind {
		case ui.PointerPress:
			armed, reject = e.Button == 0 && available(), false
		case ui.PointerCancel:
			armed, reject = false, false
		case ui.PointerRelease:
			reject, armed = e.Button == 0 && !armed, false
			if reject {
				// A release outside the row has no click to consume this flag.
				c.Post(func() { reject = false })
			}
		}
	}).OnKey(func(ui.KeyEvent) bool { reject = false; return false }).OnClick(func() {
		if reject {
			reject = false
			return
		}
		if available() {
			open()
		}
	})
}
