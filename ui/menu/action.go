package menu

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ActionItem is a caller-provided capability. Section order is organizing,
// context/tools, lifecycle, details (0..3); order within a section is preserved.
// Items outside sections 0 through 3 are omitted.
// Supply recovery/resource actions before archive/delete. Command and Icon must
// describe the real native capability; empty means a workbench-only action.
// ConfirmLabel requires two distinct activations at the same item, never an OS
// double-click. OnInvoke receives the original ObjectID, not the selected object.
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
	Icon         func()
	Shortcut     *MenuShortcut
	TrailingIcon *ui.SVG
	Highlight    *MenuHighlight
	Children     []ActionItem
	OnInvoke     func(string)
}

func actionMenuItemKey(objectID, id string) string {
	return "am-" + strconv.Itoa(len(objectID)) + ":" + objectID + ":" + id
}

type actionConfirmationInput struct {
	pointerRepeat, keyRepeat bool
}

const actionSectionCount = 4

// ActionMenuState is keyed by object ID and window, and stores no UI elements.
// Dispatch suppresses repeated confirmation in one opening; close/reopen starts
// a fresh user intent. Caller outcomes (including unknown) never retry themselves.
type ActionMenuState struct {
	Open, ContextOpen bool
	armed, dispatched string
	objectID          string
	hasObject         bool
	contextTargetID   uint64
}

// ArmedID returns the action awaiting confirmation, or an empty string.
func (s *ActionMenuState) ArmedID() string {
	if s == nil {
		return ""
	}
	return s.armed
}

// DispatchedID returns the action currently guarded against repeated dispatch, or an empty string.
func (s *ActionMenuState) DispatchedID() string {
	if s == nil {
		return ""
	}
	return s.dispatched
}

func (s *ActionMenuState) close() {
	s.Open, s.ContextOpen = false, false
	s.armed, s.dispatched = "", ""
}

// ActionMenuOptions contains caller copy and authoritative actions/outcome.
// CancelLabel labels the keep-open action that clears an armed confirmation.
// A nonempty Outcome appears as status text. It may report failure/unknown but
// the library never interprets it as execution or removes the original row.
// HeaderIcon decorates Title; positive MaxHeight caps the native scrolling panel.
// Zero retains the existing viewport-constrained height.
type ActionMenuOptions struct {
	ObjectID, Title, Detail, TriggerLabel, CancelLabel, Outcome string
	Actions                                                     []ActionItem
	HeaderIcon                                                  *ui.SVG
	MaxHeight                                                   float32
	// TrailingIconMode configures how ActionItem.TrailingIcon renders at rest and on highlight.
	TrailingIconMode TrailingIconMode
	// ContextOnly omits the inline ⋯ trigger button when contextTarget is valid,
	// keeping right-click / context activation on the row without trailing chrome.
	ContextOnly  bool
	Disabled     bool
	ReduceMotion bool
}

// ActionMenu builds the same row-owned native menu for button and context input.
// Call inside the row's Children to place the trigger. Menu opening does not
// select the row. contextTarget is the current-build row or a zero Element.
// With ContextOnly and a valid context target, ActionMenu returns a zero Element.
// Otherwise it returns the trigger. Native parts own outside/Escape/repress/submenu focus behavior.
// Passing a nil state returns an empty element.
func ActionMenu(c *ui.Context, s *ActionMenuState, o ActionMenuOptions, contextTarget ui.Element) ui.Element {
	if s == nil {
		return ui.Element{}
	}

	windowHidden := c.WindowHidden()
	if windowHidden || o.Disabled || s.hasObject && s.objectID != o.ObjectID {
		s.close()
	}
	s.objectID, s.hasObject = o.ObjectID, true
	targetID := contextTarget.ID()
	contextEnabled := !o.Disabled && !windowHidden && !menuAnchorUnavailable(contextTarget)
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
		trigger = button.StyleButton(c, m.Trigger, button.Style{Size: button.Small, Variant: button.Quiet, Disabled: o.Disabled, ReduceMotion: o.ReduceMotion}).Label(o.TriggerLabel)
		mount.Bind(c, trigger, menuMountKey{}, s, (*ActionMenuState).close)
		if windowHidden || o.Disabled || menuAnchorUnavailable(trigger) {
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
		s.armed, s.dispatched = "", ""
	} else if s.ContextOpen {
		s.Open = false
		if !contextWasOpen {
			if buttonWasOpen && trigger.Valid() {
				trigger.Focus()
			}
			s.armed, s.dispatched = "", ""
		}
	}
	if !s.Open && !s.ContextOpen {
		s.armed, s.dispatched = "", ""
	} else if s.armed != "" && !hasConfirmation(o.Actions, s.armed) {
		s.armed = ""
	}

	build := func(m ui.MenuParts, isButton bool) {
		m.Popup(func(panel ui.Element) {
			w, h := c.Size()
			maxPanel := max(float32(0), h-24)
			height := o.MaxHeight
			if !(height > 0) {
				height = maxPanel
			}
			nested := false
			for _, a := range o.Actions {
				if a.Section < 0 || a.Section >= actionSectionCount {
					continue
				}
				nested = nested || len(a.Children) > 0
			}
			rootLeadingSlot := actionMenuHasLeadingSlot(o.Actions)
			prefixWidth, commandPanelWidth := objectMenuCommandLayout(c, o.Actions, rootLeadingSlot, o.TrailingIconMode)
			width := menuPanelWidthWithFloor(c, max(float32(280), commandPanelWidth), menuCommandMinPanelWidth(prefixWidth, rootLeadingSlot), nested)
			tok := theme.TokensOf(c)
			attachAfter := false
			if isButton {
				r := m.Trigger.Bounds()
				track := ui.Local(panel, "action-menu-track", func() menuPopupTrack { return menuPopupTrack{} })
				if track.size != [2]float32{w, h} || track.bounds != r {
					track.size = [2]float32{w, h}
					track.bounds = r
					c.Invalidate()
				}
				if r.W > 0 || r.H > 0 {
					up, down := overlay.VerticalRoom(h, r, 12, 4)
					capH := min(height, maxPanel)
					estH := actionMenuEstimatedHeight(o, s.armed != "")
					if min(estH, capH) > max(up, down) {
						attachAfter = true
					}
				}
			}
			stylePopup(c, &tok, panel, width, height).Label(o.TriggerLabel)
			if attachAfter {
				attachMenu(panel, m.Trigger, width, MenuAfter)
			}
			menuHeader(c, panel, &tok, o.Title, o.Detail, o.HeaderIcon)
			var actions func([]ActionItem, ui.Element, float32, theme.Tokens)
			actions = func(list []ActionItem, panel ui.Element, prefixWidth float32, tok theme.Tokens) {
				leadingSlot := actionMenuHasLeadingSlot(list)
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
						c.Key(actionMenuItemKey(o.ObjectID, a.ID))
						var item ui.Element
						if len(a.Children) > 0 {
							item = m.SubmenuItem()
						} else {
							item = m.Item()
						}
						label := a.Label
						if a.HoldDuration <= 0 && s.armed == a.ID {
							label = a.ConfirmLabel
						}
						if a.ConfirmLabel != "" || a.HoldDuration > 0 {
							item.KeepOpen()
						}
						item.Disabled(a.Disabled || (a.OnInvoke == nil && len(a.Children) == 0) || s.dispatched == a.ID)
						menuEntryContent(c, item, Entry{Label: label, Icon: a.LeadingIcon, Prefix: a.Command, Description: a.Reason, Danger: a.Danger, Shortcut: a.Shortcut, TrailingIcon: a.TrailingIcon, Highlight: a.Highlight}, a.Icon, len(a.Children) > 0, leadingSlot, prefixWidth, "", o.TrailingIconMode, &tok, o.ReduceMotion)
						if len(a.Children) > 0 {
							m.Submenu(item, func(p ui.Element) {
								subLeadingSlot := actionMenuHasLeadingSlot(a.Children)
								prefixWidth, commandPanelWidth := objectMenuCommandLayout(c, a.Children, subLeadingSlot, o.TrailingIconMode)
								width := menuPanelWidthWithFloor(c, max(float32(280), commandPanelWidth), menuCommandMinPanelWidth(prefixWidth, subLeadingSlot), true)
								subTokens := theme.TokensOf(c)
								stylePopup(c, &subTokens, p, width, height)
								attachSubmenu(p, item, width, 4)
								actions(a.Children, p, prefixWidth, subTokens)
							})
						} else if a.HoldDuration > 0 {
							if holdMenuItem(c, item, panel, a, &tok, o.ReduceMotion) {
								s.armed, s.dispatched = "", a.ID
								s.Open, s.ContextOpen = false, false
								c.After(0)
								if a.OnInvoke != nil {
									a.OnInvoke(o.ObjectID)
								}
							}
						} else {
							var keyRepeat *bool
							var pointerRepeat bool
							if a.ConfirmLabel != "" && !item.IsDisabled() {
								pointerRepeat, keyRepeat = confirmationRepeat(item, panel, s.armed == a.ID)
							}
							item.OnClick(func() {
								if keyRepeat != nil && (pointerRepeat || *keyRepeat) {
									*keyRepeat = false
									return
								}
								if a.ConfirmLabel != "" && s.armed != a.ID {
									s.armed = a.ID
									return
								}
								s.armed = ""
								if a.ConfirmLabel != "" {
									s.dispatched = a.ID
								}
								if a.OnInvoke != nil {
									a.OnInvoke(o.ObjectID)
								}
							})
						}
					}
				}
			}
			actions(o.Actions, panel, prefixWidth, tok)
			if s.armed != "" {
				c.Key("am-cancel")
				item := m.Item().KeepOpen()
				menuEntryContent(c, item, Entry{Label: o.CancelLabel}, nil, false, rootLeadingSlot, 0, "", o.TrailingIconMode, &tok, o.ReduceMotion)
				item.OnClick(func() { s.armed = "" })
			}
			if o.Outcome != "" {
				ui.Text(c, o.Outcome).Role(ui.RoleStatus).Padding(8, 10)
			}
		})
	}
	if showTrigger {
		build(m, true)
	}
	if contextEnabled {
		build(context, false)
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
		if action.ID == id && action.ConfirmLabel != "" && action.HoldDuration <= 0 && action.OnInvoke != nil {
			return true
		}
	}
	return false
}

func actionMenuEstimatedHeight(o ActionMenuOptions, armed bool) float32 {
	h := float32(14) // panel top/bottom padding + border
	if o.Title != "" || o.Detail != "" {
		if o.Title != "" && o.Detail != "" {
			h += 76
		} else {
			h += 56
		}
	}
	var sectionSeen [actionSectionCount]bool
	sections := 0
	for _, a := range o.Actions {
		if a.Section < 0 || a.Section >= actionSectionCount {
			continue
		}
		if !sectionSeen[a.Section] {
			sectionSeen[a.Section] = true
			sections++
		}
		h += 36
		if a.Reason != "" {
			h += 24
		}
	}
	if sections > 1 {
		h += float32(sections-1) * 13
	}
	if armed {
		h += 36
	}
	if o.Outcome != "" {
		h += 36
	}
	return h
}

func actionMenuHasLeadingSlot(actions []ActionItem) bool {
	for _, action := range actions {
		if action.Section < 0 || action.Section >= actionSectionCount {
			continue
		}
		if action.LeadingIcon != nil || action.Icon != nil {
			return true
		}
	}
	return false
}

func objectMenuCommandLayout(c *ui.Context, actions []ActionItem, leadingSlot bool, trailingMode TrailingIconMode) (prefixWidth, panelWidth float32) {
	for _, action := range actions {
		if action.Section < 0 || action.Section >= actionSectionCount {
			continue
		}
		if action.Command != "" {
			prefixWidth = max(prefixWidth, menuCommandWidth(c, action.Command))
		}
	}
	if prefixWidth == 0 {
		return
	}
	var childMarker [1]MenuGroup
	for _, action := range actions {
		if action.Section < 0 || action.Section >= actionSectionCount {
			continue
		}
		e := Entry{Label: action.Label, Prefix: action.Command, Shortcut: action.Shortcut, TrailingIcon: action.TrailingIcon}
		if len(action.Children) > 0 {
			e.Children = childMarker[:]
		}
		panelWidth = max(panelWidth, menuCommandRowWidth(c, e, prefixWidth, leadingSlot, trailingMode))
		if action.ConfirmLabel != "" {
			e.Label = action.ConfirmLabel
			panelWidth = max(panelWidth, menuCommandRowWidth(c, e, prefixWidth, leadingSlot, trailingMode))
		}
	}
	return
}
