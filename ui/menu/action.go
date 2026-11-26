package menu

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ActionItem is a caller-provided capability. Section order is organizing,
// context/tools, lifecycle, details (0..3); order within a section is preserved.
// Supply recovery/resource actions before archive/delete. Command and Icon must
// describe the real native capability; empty means a workbench-only action.
// ConfirmLabel requires two distinct activations at the same item, never an OS
// double-click. Invoke receives the original ObjectID, not the selected object.
type ActionItem struct {
	ID, Label, Command, Reason, ConfirmLabel string
	// HoldDuration opts a leaf action into a continuous hold instead of clicks.
	// A positive value takes precedence over ConfirmLabel; zero keeps existing behavior.
	HoldDuration     time.Duration
	Section          int
	Danger, Disabled bool
	// LeadingIcon receives the shared SVG highlight treatment and takes
	// precedence over the legacy Icon content callback when both are supplied.
	LeadingIcon  *ui.SVG
	Icon         func(*ui.Context)
	Shortcut     *MenuShortcut
	TrailingIcon *ui.SVG
	Highlight    *MenuHighlight
	Children     []ActionItem
	Invoke       func(string)
}

type actionMenuKey struct {
	id       string
	objectID string
	cancel   bool
}

type actionConfirmationInput struct {
	pointerRepeat, keyRepeat bool
}

const actionSectionCount = 4

// ActionMenuState is keyed by object ID and window, and stores no UI elements.
// Dispatched suppresses repeated confirmation in one opening; close/reopen starts
// a fresh user intent. Caller outcomes (including unknown) never retry themselves.
type ActionMenuState struct {
	Open, ContextOpen bool
	Armed, Dispatched string
	objectID          string
	hasObject         bool
	contextTargetID   uint64
}

func (s *ActionMenuState) close() {
	s.Open, s.ContextOpen = false, false
	s.Armed, s.Dispatched = "", ""
}

// ActionMenuOptions contains caller copy and authoritative actions/outcome.
// Outcome may report failure/unknown but
// the library never interprets it as execution or removes the original row.
// HeaderIcon decorates Title; positive MaxHeight caps the native scrolling panel.
// Zero retains the existing viewport-constrained height.
type ActionMenuOptions struct {
	// Appearance supplies menu colors and material only when Appearance.Theme == c.Theme().
	Appearance                                                  *theme.Appearance
	ObjectID, Title, Detail, TriggerLabel, CancelLabel, Outcome string
	Actions                                                     []ActionItem
	HeaderIcon                                                  *ui.SVG
	MaxHeight                                                   float32
	// ContextOnly omits the inline ⋯ trigger button when contextTarget is valid,
	// keeping right-click / context activation on the row without trailing chrome.
	ContextOnly bool
}

// ActionMenu builds the same row-owned native menu for button and context input.
// Call inside the row's Children to place the trigger. Menu opening does not
// select the row. contextTarget is the current-build row or a zero Element.
// Native parts own outside/Escape/repress/submenu focus behavior.
func ActionMenu(c *ui.Context, s *ActionMenuState, o ActionMenuOptions, contextTarget ui.Element) ui.Element {
	windowHidden := c.WindowHidden()
	if windowHidden || s.hasObject && s.objectID != o.ObjectID {
		s.close()
	}
	s.objectID, s.hasObject = o.ObjectID, true
	targetID := contextTarget.ID()
	contextEnabled := !windowHidden && !menuAnchorUnavailable(contextTarget)
	if !contextEnabled || (s.contextTargetID != 0 && s.contextTargetID != targetID) {
		// Context confirmation belongs to the native opener that received
		// the original press. A different target needs its own opening.
		s.ContextOpen = false
	}
	s.contextTargetID = targetID
	hasContext := targetID != 0
	showTrigger := !o.ContextOnly || !hasContext
	buttonWasOpen, contextWasOpen := s.Open, s.ContextOpen
	var m ui.MenuParts
	var trigger ui.Element
	if showTrigger {
		m = ui.MenuBase(c, &s.Open)
		trigger = button.StyleButton(c, m.Trigger, button.Style{Size: button.Small, Variant: button.Quiet}).Label(o.TriggerLabel)
		mount.Bind(c, trigger, menuMountKey{}, s, (*ActionMenuState).close)
		if windowHidden || menuAnchorUnavailable(trigger) {
			s.Open = false
		}
		styleBlackMenuTrigger(c, trigger, button.Quiet, m.Open())
		trigger.Children(func() { ui.Text(c, "⋯") })
	} else {
		mount.Bind(c, ui.Box(c).Hidden(true), menuMountKey{}, s, (*ActionMenuState).close)
		s.Open = false
	}
	var context ui.MenuParts
	if contextEnabled {
		context = ui.ContextMenuBase(c, contextTarget, &s.ContextOpen)
	}
	// Both entry points describe one menu for this original object. A new
	// opening replaces the other entry and starts a fresh confirmation intent.
	// Give the new overlay a surviving opener, rather than the removed panel.
	if showTrigger && s.Open && !buttonWasOpen {
		if contextWasOpen && trigger.Valid() {
			trigger.Focus()
		}
		s.ContextOpen = false
		s.Armed, s.Dispatched = "", ""
	} else if s.ContextOpen {
		s.Open = false
		if !contextWasOpen {
			if buttonWasOpen && trigger.Valid() {
				trigger.Focus()
			}
			s.Armed, s.Dispatched = "", ""
		}
	}
	if !s.Open && !s.ContextOpen {
		s.Armed, s.Dispatched = "", ""
	} else if s.Armed != "" && !hasConfirmation(o.Actions, s.Armed) {
		s.Armed = ""
	}

	build := func(m ui.MenuParts) {
		m.Popup(func(panel ui.Element) {
			height := o.MaxHeight
			if !(height > 0) {
				_, h := c.Size()
				height = max(float32(0), h-24)
			}
			nested := false
			for _, a := range o.Actions {
				nested = nested || len(a.Children) > 0
			}
			prefixWidth, commandPanelWidth := objectMenuCommandLayout(c, o.Actions)
			appearance := resolveMenuAppearance(c, o.Appearance)
			appearance.stylePopup(c, panel, menuPanelWidth(c, max(float32(280), commandPanelWidth), nested), height).Label(o.TriggerLabel)
			menuHeader(c, o.Title, o.Detail, o.HeaderIcon)
			var actions func([]ActionItem, ui.Element, float32)
			actions = func(list []ActionItem, panel ui.Element, prefixWidth float32) {
				shown := false
				for section := range actionSectionCount {
					has := false
					for _, a := range list {
						if a.Section == section {
							has = true
						}
					}
					if !has {
						continue
					}
					if shown {
						menuSeparator(c)
					}
					shown = true
					for _, a := range list {
						if a.Section != section {
							continue
						}
						c.Key(actionMenuKey{id: a.ID, objectID: o.ObjectID})
						var item ui.Element
						if len(a.Children) > 0 {
							item = m.SubmenuItem()
						} else {
							item = m.Item()
						}
						label := a.Label
						if a.HoldDuration <= 0 && s.Armed == a.ID {
							label = a.ConfirmLabel
						}
						if a.ConfirmLabel != "" || a.HoldDuration > 0 {
							item.KeepOpen()
						}
						item.Disabled(a.Disabled || (a.Invoke == nil && len(a.Children) == 0) || s.Dispatched == a.ID)
						menuEntryContent(c, item, Entry{Label: label, Icon: a.LeadingIcon, Prefix: a.Command, Description: a.Reason, Danger: a.Danger, Shortcut: a.Shortcut, TrailingIcon: a.TrailingIcon, Highlight: a.Highlight}, a.Icon, len(a.Children) > 0, true, prefixWidth, &appearance.tokens)
						if len(a.Children) > 0 {
							m.Submenu(item, func(p ui.Element) {
								prefixWidth, commandPanelWidth := objectMenuCommandLayout(c, a.Children)
								width := menuPanelWidth(c, max(float32(280), commandPanelWidth), true)
								appearance.stylePopup(c, p, width, height)
								attachSubmenu(p, item, width, 4)
								actions(a.Children, p, prefixWidth)
							})
						} else if a.HoldDuration > 0 {
							if holdMenuItem(c, item, panel, a, &appearance.tokens) {
								s.Armed, s.Dispatched = "", a.ID
								s.Open, s.ContextOpen = false, false
								c.After(0)
								if a.Invoke != nil {
									a.Invoke(o.ObjectID)
								}
							}
						} else {
							var keyRepeat *bool
							var pointerRepeat bool
							if a.ConfirmLabel != "" && !item.IsDisabled() {
								pointerRepeat, keyRepeat = confirmationRepeat(item, panel, s.Armed == a.ID)
							}
							item.OnClick(func() {
								if keyRepeat != nil && (pointerRepeat || *keyRepeat) {
									*keyRepeat = false
									return
								}
								if a.ConfirmLabel != "" && s.Armed != a.ID {
									s.Armed = a.ID
									return
								}
								s.Armed = ""
								if a.ConfirmLabel != "" {
									s.Dispatched = a.ID
								}
								if a.Invoke != nil {
									a.Invoke(o.ObjectID)
								}
							})
						}
					}
				}
			}
			actions(o.Actions, panel, prefixWidth)
			if s.Armed != "" {
				c.Key(actionMenuKey{cancel: true})
				item := m.Item().KeepOpen()
				menuEntryContent(c, item, Entry{Label: o.CancelLabel}, nil, false, true, 0, &appearance.tokens)
				item.OnClick(func() { s.Armed = "" })
			}
			if o.Outcome != "" {
				ui.Text(c, o.Outcome).Role(ui.RoleStatus).Padding(8, 10)
			}
		})
	}
	if showTrigger {
		build(m)
	}
	if contextEnabled {
		build(context)
	}
	return trigger
}

func confirmationRepeat(item, panel ui.Element, armed bool) (bool, *bool) {
	input := ui.Local(item, "confirmation-input", func() actionConfirmationInput { return actionConfirmationInput{} })
	// A release can miss the item. Only the build following it may apply
	// its click count to a native click.
	released := input.pointerRepeat
	input.pointerRepeat = false
	item.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerUp && ev.Button == 0 {
			input.pointerRepeat = armed && !ev.Canceled && ev.Clicks > 1
			input.keyRepeat = false
		}
		return false // Keep native menu click, focus and pointer capture.
	})
	if item.Highlighted() {
		panel.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputKeyDown && ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
				input.keyRepeat = ev.Repeat
			}
		})
	}
	return released, &input.keyRepeat
}

func hasConfirmation(actions []ActionItem, id string) bool {
	for _, action := range actions {
		if action.Disabled || action.Section < 0 || action.Section >= actionSectionCount {
			continue
		}
		if len(action.Children) > 0 {
			if hasConfirmation(action.Children, id) {
				return true
			}
			continue
		}
		if action.ID == id && action.ConfirmLabel != "" && action.HoldDuration <= 0 && action.Invoke != nil {
			return true
		}
	}
	return false
}

// NavigationSearchState keeps the same native search editor while collapsed,
// retaining its query, editing history and focus handle. No shortcut is assumed.
type NavigationSearchState struct {
	Open  bool
	Query string
	input ui.Handle
}

// NavigationSearch renders a bottom search toggle and explicit clear action.
// The caller filters results from Query and owns scope/selection. Copy is supplied
// as open/close/query/clear labels; reopening requests native editor focus.
func NavigationSearch(c *ui.Context, s *NavigationSearchState, openLabel, closeLabel, queryLabel, clearLabel string) {
	ui.Column(c).Gap(theme.SpaceMicro).Children(func() {
		label := openLabel
		if s.Open {
			label = closeLabel
		}
		c.Key("search-toggle")
		button.StyleButton(c, ui.Button(c, label), button.Style{Size: button.Small, Variant: button.Quiet}).OnClick(func() {
			s.Open = !s.Open
			if s.Open {
				s.input.Focus(c)
			}
		})
		ui.Column(c).Hidden(!s.Open).Children(func() {
			c.Key("navigation-query")
			input.StyleInput(c, ui.SearchField(c, &s.Query)).Bind(&s.input).Label(queryLabel)
		})
		if s.Query != "" {
			ui.Text(c, s.Query).FontSize(theme.FontCaption)
			c.Key("search-clear")
			button.StyleButton(c, ui.Button(c, clearLabel), button.Style{Size: button.Small, Variant: button.Quiet}).OnClick(func() { s.Query = "" })
		}
	})
}

func objectMenuCommandLayout(c *ui.Context, actions []ActionItem) (prefixWidth, panelWidth float32) {
	for _, action := range actions {
		if action.Command != "" {
			prefixWidth = max(prefixWidth, menuCommandWidth(c, action.Command))
		}
	}
	if prefixWidth == 0 {
		return
	}
	for _, action := range actions {
		e := Entry{Label: action.Label, Prefix: action.Command, Shortcut: action.Shortcut, TrailingIcon: action.TrailingIcon}
		panelWidth = max(panelWidth, menuCommandRowWidth(c, e, prefixWidth, true))
		if action.ConfirmLabel != "" {
			e.Label = action.ConfirmLabel
			panelWidth = max(panelWidth, menuCommandRowWidth(c, e, prefixWidth, true))
		}
	}
	return
}
