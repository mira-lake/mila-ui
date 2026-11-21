package gallery

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	projectNavigationID          = "project-session-navigation"
	projectNavigationFormIndex   = len(ordinarySidebarIDs)
	projectNavigationRowHeight   = 34
	projectNavigationGroupGap    = 6
	projectNavigationActionWidth = 28
)

var projectNavigationArchiveTransition = ui.ElementTransition{
	Duration: 200 * time.Millisecond, ExitDuration: 100 * time.Millisecond,
	Position: true, Colors: true,
	Enter: &ui.Motion{}, Exit: &ui.Motion{},
}

type projectNavigationExamples struct {
	detail, module, preview *projectNavigationForm
}

type projectNavigationForm struct {
	sidebarForm
	Archives           map[string]*button.UndoButtonState
	Archived           map[string]bool
	ShowAll            map[string]bool
	Observations       map[string]status.SessionStatusOptions
	RowMenus           map[string]*menu.ActionMenuState
	ItemLabels         map[string]string
	ArchiveReflowUntil time.Time
}

func newProjectNavigationSidebar() sidebarForm {
	return sidebarForm{Nodes: projectNavigationNodes(), Selected: "conversation-spacing", WithIcons: true}
}

func newProjectNavigationForm() projectNavigationForm {
	return projectNavigationForm{
		sidebarForm:  newProjectNavigationSidebar(),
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

func (d *projectNavigationForm) render(c *ui.Context, compact bool) {
	d.localize(c.Locale())
	for i := range d.Nodes {
		d.Nodes[i].Children = slices.DeleteFunc(d.Nodes[i].Children, func(n sidebar.SidebarNode) bool {
			if !d.Archived[n.ID] {
				return false
			}
			// Keep a mounted success face until its feedback settles. A
			// disclosure or route change can unmount and reset the button.
			state := d.Archives[n.ID]
			return state.Phase() != button.UndoSucceeded || state.Settled()
		})
		for j := range d.Nodes[i].Children {
			n := &d.Nodes[i].Children[j]
			n.IconColor = ui.Transparent
			o := d.Observations[n.ID]
			if status.SessionHasUnread(o.Tone, o.Unread) {
				n.IconColor = status.SessionUnreadColor(c.Theme())
			}
		}
	}

	nodes, moreBadges := d.projectNavigationWindow(c)
	o := sidebar.SidebarOptions{
		Label:      sidebarFormLabel(projectNavigationFormIndex, c.Locale()),
		TreeGuides: true, HideDisclosure: true, AnimateChanges: true, NeutralSelection: true,
		SelectedID: d.Selected, Disabled: d.Disabled, OnSelect: d.selectNode,
		GuideRowHeight: projectNavigationRowHeight, Scroll: &d.Scroll,
		Trailing: func(c *ui.Context, id string, row ui.Element) {
			d.projectNavigationTrailing(c, id, row, moreBadges[id])
		},
	}
	if !compact {
		o.ContentPadding = [4]float32{18, 16, 18, 16}
	}
	renderSidebarPane(c, nodes, o, projectNavigationFormIndex, compact)
}

func (s *State) projectNavigationSections() []documentSection {
	slot := &s.projectNavigation.detail
	if s.Browser.ModuleStageOnly {
		slot = &s.projectNavigation.module
	}
	return []documentSection{
		{ID: "usage", Title: navCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			d := projectNavigationExample(slot)
			var feedback func()
			if d.Last != "" {
				feedback = func() {
					ui.Text(c, projectNavigationFeedback(c.Locale(), d.Last)).FontSize(theme.FontCaption).Role(ui.RoleStatus)
				}
			}
			s.documentExample(c, documentExampleOptions{
				ID: "usage", Label: navCopy(c.Locale(), "Usage"),
				Code:    sidebarFormCode(projectNavigationFormIndex, &d.sidebarForm, c.Locale()),
				Preview: func() { d.render(c, false) },
				Settings: func() {
					ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
						c.Key("disabled")
						checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: navCopy(c.Locale(), "Disabled")})
						c.Key("reset-project-navigation")
						button.Button(c, holdCopy(c.Locale(), "Reset"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small}, Icon: icons.RotateCcw()}).OnClick(func() { *d = newProjectNavigationForm() })
					})
				},
				Feedback: feedback,
			})
		}},
		s.sidebarAPISection(),
	}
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

func (d *projectNavigationForm) projectNavigationTrailing(c *ui.Context, id string, row ui.Element, moreBadge badge.BadgeOptions) {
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
	ui.Box(c).Size(projectNavigationActionWidth, projectNavigationActionWidth).Shrink(0).Center().Children(func() {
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
				UndoLabel:    projectNavigationText(c.Locale(), "undo") + " · " + label,
				SuccessLabel: projectNavigationText(c.Locale(), "archived") + " · " + label,
				OnCommit: func(ticket uint64) {
					// The gallery reports its local simulated receipt; hosts supply their actual result.
					if archiveState.Complete(ticket, nil) {
						d.Archived[id] = true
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
		actionEl.Absolute().Top(0).Left(0).Right(0).Bottom(0)
		if dotEl.Valid() && (active || row.Hovered() || row.FocusVisible() || actionEl.FocusVisible()) {
			dotEl.Opacity(0).IgnoreInput(true)
		}
	})
	if d.Archived[id] {
		row.IgnoreInput(true).AccessDisabled(true)
	}
	if conversation && archiveState.Settled() {
		if !c.Preferences().ReduceMotion {
			d.ArchiveReflowUntil = c.Now().Add(projectNavigationArchiveTransition.Duration)
			row.Transition(projectNavigationArchiveTransition)
		}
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
