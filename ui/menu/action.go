package menu

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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

func actionItemMeta(a *ActionItem) menucore.ActionItemMeta {
	return menucore.ActionItemMeta{
		ID:          a.ID,
		Section:     a.Section,
		Disabled:    a.Disabled,
		HasChildren: len(a.Children) > 0,
		HasConfirm:  a.ConfirmLabel != "",
		HasHold:     a.HoldDuration > 0,
		HasOnInvoke: a.OnInvoke != nil,
	}
}

// ActionMenuState is keyed by object ID and window, and stores no UI elements.
// Dispatch suppresses repeated confirmation in one opening; close/reopen starts
// a fresh user intent. Caller outcomes (including unknown) never retry themselves.
type ActionMenuState struct {
	Open, ContextOpen bool

	core menucore.ActionState
}

// ArmedID returns the action awaiting confirmation, or an empty string.
func (s *ActionMenuState) ArmedID() string {
	if s == nil {
		return ""
	}
	return s.core.ArmedID()
}

// DispatchedID returns the action currently guarded against repeated dispatch, or an empty string.
func (s *ActionMenuState) DispatchedID() string {
	if s == nil {
		return ""
	}
	return s.core.DispatchedID()
}

func (s *ActionMenuState) close() {
	s.core.Close(&s.Open, &s.ContextOpen)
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

type actionFrameEnv struct {
	rootActions []ActionItem
	state       *ActionMenuState
	objectID    string
}

func resolveLiveAction(actions []ActionItem, path menucore.ActionPath) *ActionItem {
	return menucore.ResolveActionPath(actions, path, func(a *ActionItem) (int, string, bool, []ActionItem) {
		return a.Section, a.ID, a.Disabled, a.Children
	})
}

func (e *actionFrameEnv) dispatchClick(path menucore.ActionPath, repeat *menucore.ConfirmRepeat, pointerRepeat bool) {
	if repeat != nil && repeat.ConsumeRepeat(pointerRepeat) {
		return
	}
	live := resolveLiveAction(e.rootActions, path)
	if live == nil {
		return
	}
	meta := actionItemMeta(live)
	if !menucore.ActionItemCanClick(meta, e.state.core.DispatchedID()) {
		return
	}
	if e.state.core.Activate(live.ID, path, meta.HasConfirm) == menucore.ActionInvoke {
		live.OnInvoke(e.objectID)
	}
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
	targetID := contextTarget.ID()
	plan := s.core.BeginFrame(
		&s.Open, &s.ContextOpen,
		o.ObjectID, targetID,
		windowHidden, o.Disabled,
		menuAnchorUnavailable(contextTarget),
		o.ContextOnly,
	)

	var m ui.MenuParts
	var trigger ui.Element
	if plan.ShowTrigger {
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
	if plan.ContextEnabled {
		context = ui.ContextMenuBase(c, contextTarget, &s.ContextOpen)
	}
	hasArmed := false
	if armedID := s.core.ArmedID(); armedID != "" {
		if live := resolveLiveAction(o.Actions, s.core.ArmedPath()); live != nil && live.ID == armedID && menucore.ActionItemIsConfirmable(actionItemMeta(live)) {
			hasArmed = true
		} else {
			hasArmed = menucore.HasConfirmableAction(o.Actions, armedID, func(a *ActionItem) (menucore.ActionItemMeta, []ActionItem) {
				return actionItemMeta(a), a.Children
			})
		}
	}
	if s.core.ReconcileOpen(&s.Open, &s.ContextOpen, plan, hasArmed) && trigger.Valid() {
		trigger.Focus()
	}

	build := func(m ui.MenuParts, isButton bool) {
		m.Popup(func(panel ui.Element) {
			env := &actionFrameEnv{rootActions: o.Actions, state: s, objectID: o.ObjectID}
			w, h := c.Size()
			height := menucore.ActionMenuMaxHeight(h, o.MaxHeight)
			summary := summarizeActionList(o.Actions)
			prefixWidth, commandPanelWidth := objectMenuCommandLayout(c, o.Actions, summary.LeadingSlot, o.TrailingIconMode)
			width := menuPanelWidthWithFloor(c, max(float32(280), commandPanelWidth), menucore.CommandMinPanelWidth(prefixWidth, summary.LeadingSlot), summary.HasNested)
			tok := theme.TokensOf(c)
			pal := entryVisualPalette(&tok)
			attachAfter := false
			if isButton {
				r := m.Trigger.Bounds()
				track := ui.Local(panel, "action-menu-track", func() menucore.PopupTrack { return menucore.PopupTrack{} })
				if track.Update(w, h, toCoreRect(r)) {
					c.Invalidate()
				}
				estH := menucore.ActionMenuEstimatedHeight(o.Title != "", o.Detail != "", s.core.ArmedID() != "", o.Outcome != "", summary.SectionMask, summary.ItemCount, summary.ReasonCount)
				attachAfter = menucore.ShouldAttachActionMenuAfter(h, toCoreRect(r), o.MaxHeight, estH)
			}
			stylePopup(c, &tok, panel, width, height).Label(o.TriggerLabel)
			if attachAfter {
				attachMenu(panel, m.Trigger, width, MenuAfter)
			}
			menuHeader(c, panel, &tok, o.Title, o.Detail, o.HeaderIcon)
			var renderActions func([]ActionItem, ui.Element, float32, *theme.Tokens, *menucore.EntryVisualPalette[ui.Color], []menucore.ActionStep)
			renderActions = func(list []ActionItem, panel ui.Element, prefixWidth float32, tok *theme.Tokens, pal *menucore.EntryVisualPalette[ui.Color], prefixSteps []menucore.ActionStep) {
				leadingSlot := summarizeActionList(list).LeadingSlot
				shown := false
				tracker := ui.Local(panel, "action-panel-tracker", func() menucore.OccurrenceTracker { return menucore.OccurrenceTracker{} })
				defer tracker.Reset()
				for section := range menucore.ActionSectionCount {
					has := false
					for i := range list {
						if list[i].Section == section {
							has = true
							break
						}
					}
					if !has {
						continue
					}
					if shown {
						menuSeparator(c)
					}
					shown = true
					tracker.Reset()
					for i := range list {
						a := list[i]
						if a.Section != section {
							continue
						}
						key := tracker.Next(a.ID)
						step := menucore.ActionStep{Section: section, Key: key}
						c.Key(menucore.ActionItemKey(o.ObjectID, key))
						var item ui.Element
						if len(a.Children) > 0 {
							item = m.SubmenuItem()
						} else {
							item = m.Item()
						}
						meta := actionItemMeta(&a)
						label := a.Label
						if a.HoldDuration <= 0 && s.core.ArmedID() == a.ID {
							label = a.ConfirmLabel
						}
						if menucore.ActionItemKeepOpen(meta) {
							item.KeepOpen()
						}
						item.Disabled(menucore.ActionItemDisabled(meta, s.core.DispatchedID()))
						menuEntryContent(c, item, Entry{Label: label, Icon: a.LeadingIcon, Prefix: a.Command, Description: a.Reason, Danger: a.Danger, Shortcut: a.Shortcut, TrailingIcon: a.TrailingIcon, Highlight: a.Highlight}, a.Icon, len(a.Children) > 0, leadingSlot, prefixWidth, "", o.TrailingIconMode, tok, pal, o.ReduceMotion)
						if len(a.Children) > 0 {
							nextSteps := append(prefixSteps[:len(prefixSteps):len(prefixSteps)], step)
							children := a.Children
							m.Submenu(item, func(p ui.Element) {
								subLeadingSlot := summarizeActionList(children).LeadingSlot
								subPrefixW, subCommandW := objectMenuCommandLayout(c, children, subLeadingSlot, o.TrailingIconMode)
								subW := menuPanelWidthWithFloor(c, max(float32(280), subCommandW), menucore.CommandMinPanelWidth(subPrefixW, subLeadingSlot), true)
								subTokens := theme.TokensOf(c)
								subPal := entryVisualPalette(&subTokens)
								stylePopup(c, &subTokens, p, subW, height)
								attachSubmenu(p, item, subW, 4)
								renderActions(children, p, subPrefixW, &subTokens, &subPal, nextSteps)
							})
						} else if a.HoldDuration > 0 {
							path := menucore.AppendActionPath(prefixSteps, step)
							if holdMenuItem(c, item, panel, a, tok, o.ReduceMotion) {
								if live := resolveLiveAction(env.rootActions, path); live != nil &&
									menucore.ActionItemCanHold(actionItemMeta(live), s.core.DispatchedID()) {
									s.core.CompleteHold(&s.Open, &s.ContextOpen, live.ID)
									c.After(0)
									live.OnInvoke(o.ObjectID)
								}
							}
						} else {
							var repeat *menucore.ConfirmRepeat
							var pointerRepeat bool
							if a.ConfirmLabel != "" && !item.IsDisabled() {
								pointerRepeat, repeat = confirmationRepeat(item, panel, s.core.ArmedID() == a.ID)
							}
							path := menucore.AppendActionPath(prefixSteps, step)
							item.OnClick(func() {
								env.dispatchClick(path, repeat, pointerRepeat)
							})
						}
					}
				}
			}
			renderActions(o.Actions, panel, prefixWidth, &tok, &pal, nil)
			if s.core.ArmedID() != "" {
				c.Key("am-cancel")
				item := m.Item().KeepOpen()
				menuEntryContent(c, item, Entry{Label: o.CancelLabel}, nil, false, summary.LeadingSlot, 0, "", o.TrailingIconMode, &tok, &pal, o.ReduceMotion)
				item.OnClick(func() { s.core.CancelArmed() })
			}
			if o.Outcome != "" {
				ui.Text(c, o.Outcome).Role(ui.RoleStatus).Padding(8, 10)
			}
		})
	}
	if plan.ShowTrigger {
		build(m, true)
	}
	if plan.ContextEnabled {
		build(context, false)
	}
	return trigger
}

func confirmationRepeat(item, panel ui.Element, armed bool) (bool, *menucore.ConfirmRepeat) {
	input := ui.Local(item, "confirmation-input", func() menucore.ConfirmRepeat { return menucore.ConfirmRepeat{} })
	released := input.BeginBuild()
	item.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerUp {
			input.OnPointerUp(ev.Button == 0, ev.Canceled, armed, ev.Clicks)
		}
		return false // Keep native menu click, focus and pointer capture.
	})
	if item.Highlighted() {
		panel.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputKeyDown {
				input.OnPanelKeyDown(ev.Mods == 0, ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace, ev.Repeat)
			}
		})
	}
	return released, input
}

func summarizeActionList(actions []ActionItem) menucore.ActionSummary {
	return menucore.SummarizeActions(actions, func(a *ActionItem) (int, bool, bool, bool) {
		return a.Section, len(a.Children) > 0, a.LeadingIcon != nil || a.Icon != nil, a.Reason != ""
	})
}

func objectMenuCommandLayout(c *ui.Context, actions []ActionItem, leadingSlot bool, trailingMode TrailingIconMode) (prefixWidth, panelWidth float32) {
	for i := range actions {
		a := &actions[i]
		if !menucore.ValidActionSection(a.Section) {
			continue
		}
		if a.Command != "" {
			prefixWidth = max(prefixWidth, menuCommandWidth(c, a.Command))
		}
	}
	if prefixWidth == 0 {
		return
	}
	var childMarker [1]MenuGroup
	for i := range actions {
		a := &actions[i]
		if !menucore.ValidActionSection(a.Section) {
			continue
		}
		e := Entry{Label: a.Label, Prefix: a.Command, Shortcut: a.Shortcut, TrailingIcon: a.TrailingIcon}
		if len(a.Children) > 0 {
			e.Children = childMarker[:]
		}
		panelWidth = max(panelWidth, menuCommandRowWidth(c, e, prefixWidth, leadingSlot, trailingMode))
		if a.ConfirmLabel != "" {
			e.Label = a.ConfirmLabel
			panelWidth = max(panelWidth, menuCommandRowWidth(c, e, prefixWidth, leadingSlot, trailingMode))
		}
	}
	return
}
