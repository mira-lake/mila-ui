package composer

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const plusMenuWidth float32 = 264

// ToolbarAction describes an entry inside the leading "+" composer menu.
// Toggle items reflect host-owned Active state (except IsPlanMode, which
// synchronizes directly with State.PlanMode and OnPlanModeChange). Entries
// marked Pinnable expose a right-aligned pin toggle in the "+" menu so users
// can pin them onto the inner bottom toolbar without closing the menu.
type ToolbarAction struct {
	// ID uniquely identifies the action for OnAction callbacks and State.PinnedActions persistence.
	ID string
	// Label is the primary menu label and accessible name for the action.
	Label string
	// ShortLabel optionally provides a compact label when pinned onto the inner bottom toolbar.
	ShortLabel string
	// Description provides optional secondary helper text rendered below Label in the "+" menu.
	Description string
	// Shortcut supplies an optional display keyboard shortcut hint shown in the menu and tooltip.
	Shortcut string
	// Icon optionally renders a leading SVG glyph in the menu row and pinned toolbar button.
	Icon *ui.SVG
	// Toggle renders the action as a selectable toggle reflecting Active state.
	Toggle bool
	// Active reports the host-owned active state for toggle actions (overridden by State.PlanMode when IsPlanMode is true).
	Active bool
	// Pinnable exposes a pin toggle in the "+" menu allowing users to pin this action to the bottom toolbar.
	Pinnable bool
	// IsPlanMode binds this action directly to State.PlanMode and Options.OnPlanModeChange.
	IsPlanMode bool
	// WrapVerbatim wraps the active selection in "[[...]]" or inserts an empty
	// "[[]]" verbatim protection block with the caret placed inside.
	WrapVerbatim bool
	// Disabled prevents activating this action and applies disabled styling.
	Disabled bool
	// Group optionally groups related actions under a shared section separator in the "+" menu.
	Group string
	// Completion opens the matching completion list. CompletionCategory can
	// preselect a category, such as folder. Opening the list preserves Text.
	Completion TriggerKind
	// CompletionCategory optionally preselects a CompletionCategory ID when Completion opens the popup.
	CompletionCategory string
}

func hasPinnedPlanAction(state *State, actions []ToolbarAction) bool {
	if state == nil || len(state.PinnedActions) == 0 || len(actions) == 0 {
		return false
	}
	for _, a := range actions {
		if a.IsPlanMode && a.Pinnable && a.ID != "" && state.IsActionPinned(a.ID) {
			return true
		}
	}
	return false
}

func actionIsActive(state *State, o resolvedOptions, a ToolbarAction) bool {
	if a.IsPlanMode {
		return !o.DisablePlanMode && state != nil && state.PlanMode
	}
	return a.Toggle && a.Active
}

// Menu rows use source occurrence order. The pinned strip uses the first
// pinnable occurrence of each ID.
func invokeToolbarAction(state *State, o resolvedOptions, key composercore.ItemKey) {
	if !state.acceptsInsertion() {
		return
	}
	pinned := key.Occurrence == 0
	for _, a := range readers.UntrackValue(func() []ToolbarAction { return readToolbarActions(o.Toolbar) }) {
		if a.ID != key.ID {
			continue
		}
		if pinned {
			if !a.Pinnable {
				continue
			}
			if !state.IsActionPinned(key.ID) {
				return
			}
		} else {
			key.Occurrence--
			if key.Occurrence != 0 {
				continue
			}
		}
		if !a.Disabled {
			applyToolbarAction(state, o, a)
		}
		return
	}
}

func applyToolbarAction(state *State, o resolvedOptions, a ToolbarAction) {
	if a.Completion != "" {
		state.resetCompletionPopup()
		state.comp.chooserKind, state.comp.chooserDraft = a.Completion, state.Text
		state.comp.activeCategory = a.CompletionCategory
		return
	}
	if a.IsPlanMode {
		if o.DisablePlanMode {
			return
		}
		state.PlanMode = !state.PlanMode
		if o.OnPlanModeChange != nil {
			o.OnPlanModeChange(state.PlanMode)
		}
	}
	if a.WrapVerbatim {
		prev := state.Text
		state.WrapSelectionVerbatim()
		if o.OnTextChange != nil && state.Text != prev {
			o.OnTextChange(state.Text)
		}
	}
	if !a.IsPlanMode && o.Toolbar.OnAction != nil && a.ID != "" {
		state.orch.orchUserEnqueue = true
		o.Toolbar.OnAction(a.ID)
		state.orch.orchUserEnqueue = false
	}
}

func renderPlusMenu(state *State, o resolvedOptions, tokens ui.Reader[*theme.Tokens], actions []ToolbarAction, reduced bool) {
	c := ui.Current()
	if len(actions) == 0 {
		state.tray.plusMenuOpen = false
		return
	}
	disabled := o.disabled || o.readOnly
	if disabled {
		state.tray.plusMenuOpen = false
	}
	label := func() string { return i18n.Text("composerPlusMenuLabel", nil) }
	open := composerface.PopupFlag(&state.tray.plusMenuOpen)
	ui.Watch(open.Get, func(isOpen, prev bool) {
		if prev && !isOpen {
			state.tray.focusPin = ""
		}
	})

	plusBtn := button.IconButton(ui.Untrack(label), icons.Plus(), button.Style{
		Variant:  button.Quiet,
		Size:     button.Small,
		IconOnly: true,
	}).Disabled(disabled).Label(label).HasPopup(ui.PopupMenu).Expanded(open)
	plusBtn.Tooltip(func() string {
		if open.Get() {
			return ""
		}
		return label()
	})
	plusBtn.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		if open.Get() {
			return s.Of(s.Background(tok.Surface.Pressed), tok.CompactControlStyle(false, true))
		}
		return tok.CompactControlStyle(false, false)
	}))
	composerface.BindOLEDFocus(tokens, plusBtn)
	if !disabled {
		mount.BindGuardedClick(plusBtn, func() bool {
			return state.canInteract != nil && state.canInteract()
		}, func() {
			open.Set(!open.Peek())
		})
	}

	available := overlay.WatchAnchor(plusBtn, open, nil)
	if available == nil {
		plusBtn.Expanded(false)
		return
	}

	winW := c.Size().Peek().Width
	panelW := plusMenuWidth
	if winW > 0 {
		panelW = min(panelW, max(float32(180), winW-24))
	}
	surface.PopoverWith(plusBtn, open, surface.PopoverOptions{
		Placement: surface.PlacementAboveStart,
		Width:     panelW,
		MaxHeight: 380,
		NoPadding: true,
	}, func() {
		hasPinnable := false
		for _, a := range actions {
			if a.Pinnable && a.ID != "" {
				hasPinnable = true
				break
			}
		}
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(6), s.Gap(2)).Children(func() {
			group := ""
			seen := make(composercore.ItemOccurrences, len(actions))
			for i, a := range actions {
				if a.Group != group {
					group = a.Group
					if group != "" {
						topPad := float32(6)
						if i == 0 {
							topPad = 2
						}
						ui.Text(group).Key(fmt.Sprintf("plus-group-%d", i)).
							Style(captionStyle(tokens), s.FontWeight(600), s.Padding(topPad, 10, 2, 10), s.SingleLine(true))
					}
				}

				renderPlusMenuRow(state, o, a, hasPinnable, tokens, available, open, seen.Next(a.ID))
			}
		})
	})
}

func hoverPrimaryTextStyle(tok *theme.Tokens) s.Attr {
	return s.Hover(s.TextColor(tok.Text.Primary))
}

func smallRadiusStyle(tok *theme.Tokens) s.Attr { return s.Radius(tok.Radius.Small) }

func renderPlusMenuRow(state *State, o resolvedOptions, a ToolbarAction, hasPinnable bool, tokens ui.Reader[*theme.Tokens], available func() bool, open *ui.Signal[bool], target composercore.ItemKey) {
	key := itemKey("action", target)
	rowDisabled := o.disabled || o.readOnly || a.Disabled || (a.IsPlanMode && o.DisablePlanMode)
	active := func() bool { return a.Toggle && a.Active }
	if a.IsPlanMode {
		if o.DisablePlanMode {
			active = readers.False
		} else {
			plan := ui.NewMemo(func() bool { state.changes.Get(); return state.PlanMode })
			active = plan.Get
		}
	}
	pinned := func() bool { state.changes.Get(); return state.IsActionPinned(a.ID) }

	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(34), s.Padding(2, 5, 2, 4), s.Align(s.Center), s.Gap(4))
	row.Key(key)
	hot := ui.NewSignal(false)
	row.OnHover(hot.Set)
	row.Style(composerface.TokensStyle(tokens, func(tok *theme.Tokens) s.Attr {
		radius := s.Radius(tok.Radius.Control)
		if rowDisabled {
			return s.Of(radius, s.Background(tok.RestingSurface(s.Transparent)))
		}
		bg := s.Transparent
		if active() {
			bg = tok.Selection.Surface
			if a.IsPlanMode {
				bg = tok.Accent.Green.Surface
			}
		}
		return s.Of(radius, s.Background(tok.RestingSurface(bg)), s.Hover(s.Background(tok.RestingSurface(tok.Surface.Hover))))
	}))
	ink := func() s.Color {
		v, _ := popupRowInk(*tokens.Get(), !rowDisabled && (hot.Get() || row.FocusWithin()))
		return v
	}
	accent := func() s.Color {
		tok := tokens.Get()
		if a.IsPlanMode {
			return tok.Accent.Green.Text
		}
		return tok.Action.InlineText
	}
	pinHot := ui.NewSignal(false)
	var main ui.Element
	row.Children(func() {
		// The menu row lays out the action summary and shortcut separately.
		mainBtn := ui.ButtonBase().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(28), s.Padding(4, 6), s.Dynamic(func() s.Attr { return smallRadiusStyle(tokens.Get()) }), s.Background(s.Transparent), s.Align(s.Center), s.Gap(8)).Label(a.Label).Disabled(rowDisabled)
		main = mainBtn
		readers.WatchSnapshot(tokens.Get, func(tok, _ *theme.Tokens) {
			tok.ConfigureFocusRing(mainBtn, false).FocusRing(!tok.Traits.FlatRestingSurfaces)
		})
		if a.Toggle || a.IsPlanMode {
			if a.IsPlanMode {
				mainBtn.AccessSelected(active)
			} else {
				mainBtn.AccessSelected(active())
			}
		}
		if rowDisabled {
			mainBtn.Style(ui.LiveOpacity(.5))
		} else {
			mainBtn.Style(s.Cursor(s.CursorPointer))
		}
		iconColor := func() s.Color {
			if active() {
				return accent()
			}
			return tokens.Get().Text.Muted
		}
		if !rowDisabled {
			mainBtn.Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				if active() {
					return s.Attr{}
				}
				return hoverPrimaryTextStyle(tok)
			}))
		}

		mainBtn.Children(func() {
			if a.Icon != nil {
				ui.Icon(a.Icon).Style(s.Width(15), s.Height(15), s.TextColor(iconColor), s.NoShrink(true)).AccessHidden(true)
			}
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
					labelWeight := s.FontWeight(400)
					if a.IsPlanMode {
						labelWeight = s.Dynamic(func() s.Attr {
							if active() {
								return s.FontWeight(500)
							}
							return s.FontWeight(400)
						})
					} else if active() {
						labelWeight = s.FontWeight(500)
					}
					ui.Text(a.Label).Style(s.Grow(1), s.MinWidth(0), paintutil.PrimaryLabel(tokens), labelWeight, s.SingleLine(true), s.Ellipsis("…")).AccessHidden(true)
					if a.Shortcut != "" {
						ui.Text(a.Shortcut).Style(paintutil.MicroSize(tokens), s.TextColor(ink), s.SingleLine(true), s.NoShrink(true)).AccessHidden(true)
					}
				})
				if a.Description != "" {
					ui.Text(a.Description).Style(paintutil.CaptionSize(tokens), s.TextColor(ink), s.SingleLine(true), s.Ellipsis("…")).AccessHidden(true)
				}
			})
			check := func() {
				ui.Icon(icons.Check()).Style(s.Width(13), s.Height(13), s.TextColor(accent), s.NoShrink(true)).AccessHidden(true)
			}
			if a.IsPlanMode {
				ui.Show(active, check)
			} else if active() {
				check()
			}
		})
		if !rowDisabled {
			mount.BindGuardedClick(mainBtn, func() bool {
				return state.canInteract != nil && state.canInteract() && available()
			}, func() {
				open.Set(false)
				invokeToolbarAction(state, o, target)
				state.Refresh()
			})
		}

		if a.Pinnable && a.ID != "" {
			pinLabel := func() string {
				if pinned() {
					return i18n.Text("composerUnpinAction", map[string]any{"label": a.Label})
				}
				return i18n.Text("composerPinAction", map[string]any{"label": a.Label})
			}
			pinDisabled := o.disabled || o.readOnly
			pinBtn := button.Button(ui.Untrack(pinLabel), button.Options{Icon: func() *ui.SVG {
				if pinned() && pinHot.Get() {
					return icons.PinOff()
				}
				return icons.Pin()
			}, Style: button.Style{IconOnly: true, Size: button.Compact, Variant: button.Quiet, Selected: prop.Flag(ui.Untrack(pinned))}}).Disabled(pinDisabled).Label(pinLabel).AccessSelected(pinned)
			pinBtn.OnHover(pinHot.Set)
			ui.OnCleanup(func() {
				if state.tray.plusMenuOpen && pinBtn.Focused() {
					state.tray.focusPin = a.ID
				}
			})
			ui.Current().Post(func() {
				if pinBtn.Valid() && state.tray.focusPin == a.ID {
					state.tray.focusPin = ""
					pinBtn.Focus()
				}
			})
			pinBtn.Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				fg, bg := tok.Text.Muted, s.Transparent
				if pinned() {
					fg, bg = accent(), tok.Selection.Surface
					if a.IsPlanMode {
						bg = tok.Accent.Green.Surface
					}
				}
				if !pinDisabled && (pinHot.Get() || pinBtn.Focused()) {
					bg = tok.Action.GhostHover
					if !pinned() {
						fg = tok.Text.Primary
					}
				} else if hot.Get() && !pinned() {
					fg = ink()
				}
				return s.Of(s.Background(bg), s.TextColor(fg), s.BorderWidth(0), s.BorderColor(s.Transparent))
			}))
			theme.BindCompactControl(pinBtn, tokens, false, false)
			if !pinDisabled {
				actionID := a.ID
				mount.BindGuardedClick(pinBtn, func() bool {
					return state.acceptsInsertion() && available()
				}, func() {
					state.TogglePinAction(actionID)
					if o.Toolbar.OnPinnedChange != nil {
						o.Toolbar.OnPinnedChange(slices.Clone(state.PinnedActions))
					}
				})
			}
		} else if hasPinnable {
			ui.Box().Style(s.Width(24), s.Height(24), s.NoShrink(true)).AccessHidden(true)
		}
	})
	// The action uses the row perimeter. The independent pin draws its own cue.
	if !rowDisabled {
		row.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			if !tok.Traits.FlatRestingSurfaces {
				return s.Attr{}
			}
			if main.FocusVisible() {
				return stroke(compactFocusWidth(*tok), tok.Focus.Ring)
			}
			if hot.Get() && !pinHot.Get() {
				return stroke(theme.BorderWidthBase, tok.Border.Strong)
			}
			return s.Attr{}
		}))
	}
}

func renderPinnedActions(state *State, o resolvedOptions, actions []ToolbarAction, tok theme.Tokens, palette composerPalette, narrow bool) {
	if len(state.PinnedActions) == 0 || len(actions) == 0 {
		return
	}
	byID := make(map[string]ToolbarAction, len(actions))
	for _, a := range actions {
		if a.ID != "" && a.Pinnable {
			if _, exists := byID[a.ID]; !exists {
				byID[a.ID] = a
			}
		}
	}
	seen := make(map[string]bool, len(state.PinnedActions))
	for _, id := range state.PinnedActions {
		if id == "" || seen[id] {
			continue
		}
		a, ok := byID[id]
		if !ok {
			continue
		}
		seen[id] = true

		renderPinnedActionButton(state, o, a, tok, palette, narrow)
	}
}

func renderPinnedActionButton(state *State, o resolvedOptions, a ToolbarAction, tok theme.Tokens, palette composerPalette, narrow bool) {
	disabled := o.disabled || o.readOnly || a.Disabled || (a.IsPlanMode && o.DisablePlanMode)
	active := actionIsActive(state, o, a)

	short := a.ShortLabel
	if short == "" {
		short = a.Label
	}
	tip := a.Label
	if a.Shortcut != "" {
		tip += " (" + a.Shortcut + ")"
	}
	iconOnly := narrow && a.Icon != nil

	b := button.Button(short, button.Options{
		Style: button.Style{
			Size:     button.Small,
			Variant:  button.Quiet,
			Pill:     active,
			IconOnly: iconOnly,
		},
		Icon: func() *ui.SVG { return a.Icon },
	}).Disabled(disabled).Label(a.Label).Tooltip(tip).Style(s.FontSize(tok.Typography.Caption))
	if a.Toggle || a.IsPlanMode {
		if tok.Traits.StrokeElevation {
			b.AccessSelected(active)
		} else {
			b.Selected(active)
		}
	}
	if iconOnly {
		b.Style(s.Width(toolbarControlHeight), s.Padding(0))
	} else {
		b.Style(s.Padding(0, 8))
	}

	bg, edge, fg, hover, pressed := s.Transparent, s.Transparent, tok.Text.Muted, tok.Surface.Hover, tok.Surface.Pressed
	if active {
		tone := tok.Selection
		bg, edge, fg, hover, pressed = tone.Surface, tone.Border, tone.Text, tone.Surface, tone.SurfacePressed
		if a.IsPlanMode {
			t := palette.plan
			bg, edge, fg, hover, pressed = t.Surface, t.Border, t.Text, t.SurfaceHover, t.SurfacePressed
		}
	}
	if !disabled {
		hotInk := fg
		if !active {
			hotInk = tok.Text.Primary
		}
		b.Style(s.Hover(s.Background(hover), s.TextColor(hotInk)), s.Pressed(s.Background(pressed), s.TextColor(hotInk)))
	}
	border := edge
	b.Style(s.Background(bg), s.TextColor(fg))
	if border.A > 0 {
		b.Style(s.BorderWidth(1), s.BorderColor(border))
	}
	if a.IsPlanMode && active {
		oledToneControl(tok, b, palette.plan)
	} else {
		oledControl(tok, b, active, false)
	}
	if disabled {
		b.Style(ui.LiveOpacity(.5))
	}

	if !disabled {
		actionID := a.ID
		blocked := mount.GuardTargetRelease(b, func() func() bool {
			return func() bool {
				return state.canInteract != nil && state.canInteract() && state.IsActionPinned(actionID)
			}
		})
		b.OnClick(func() {
			if blocked() || state.canInteract == nil || !state.canInteract() {
				return
			}
			invokeToolbarAction(state, o, composercore.ItemKey{ID: actionID})
			state.Refresh()
		})
	}
}

// EscapeStopMode controls whether Escape invokes Options.OnStop during
// streaming. Text, included attachments, files being prepared and collapsed
// pasted snippets all prevent Escape from stopping the stream.
type EscapeStopMode uint8

const (
	// EscapeStopOff leaves Escape unbound from stopping active generation.
	EscapeStopOff EscapeStopMode = iota
	// EscapeStopDouble requires pressing Escape twice within 700 ms while
	// the draft remains empty.
	EscapeStopDouble
	// EscapeStopSingle stops active generation on a single Escape press
	// when the draft is empty.
	EscapeStopSingle
)

// ShortcutRow describes one resolved keyboard binding for host settings UIs,
// tooltips, or shortcut-guide popovers.
type ShortcutRow struct {
	// Keys is the formatted platform-aware key chord display string.
	Keys string
	// Action is the localized description of what the key chord triggers.
	Action string
}

func primaryModifier() string {
	if ui.Cmd == ui.Super {
		return "⌘"
	}
	return "Ctrl"
}

// ShortcutGuide returns the active localized keyboard bindings for the given
// SubmitShortcut, default SendMode, orchestration flag, and EscapeStopMode.
// Hosts can render these rows directly inside a "Keyboard shortcuts" info
// popover so the displayed keys always stay in sync with Composer's live
// behavior.
func ShortcutGuide(

	shortcut SubmitShortcut,
	defaultMode SendMode,
	orchestration bool,
	escapeStop EscapeStopMode,
) []ShortcutRow {
	locale := i18n.ResolveLocaleIn(mount.CurrentOrNil())
	modKey := primaryModifier()
	mode := normalizeSendMode(defaultMode)
	rows := make([]ShortcutRow, 0, 6)

	sendAction := i18n.TextFor(locale, "composerShortcutSend", nil)
	if orchestration {
		if mode == SendModeSteer || mode == SendModeInterrupt {
			sendAction = i18n.TextFor(locale, "composerShortcutSendOrSteer", nil)
		} else {
			sendAction = i18n.TextFor(locale, "composerShortcutSendOrQueue", nil)
		}
	}

	if shortcut == SubmitEnter {
		rows = append(rows,
			ShortcutRow{Keys: "Enter", Action: sendAction},
			ShortcutRow{Keys: "Shift+Enter", Action: i18n.TextFor(locale, "composerShortcutNewline", nil)},
		)
		if orchestration {
			overrideAction := i18n.TextFor(locale, "composerShortcutOverrideSteer", nil)
			if mode == SendModeSteer || mode == SendModeInterrupt {
				overrideAction = i18n.TextFor(locale, "composerShortcutOverrideQueue", nil)
			}
			rows = append(rows, ShortcutRow{Keys: modKey + "+Enter", Action: overrideAction})
		}
	} else {
		rows = append(rows,
			ShortcutRow{Keys: modKey + "+Enter", Action: sendAction},
			ShortcutRow{Keys: "Enter", Action: i18n.TextFor(locale, "composerShortcutNewline", nil)},
		)
		if orchestration {
			overrideAction := i18n.TextFor(locale, "composerShortcutOverrideSteer", nil)
			if mode == SendModeSteer || mode == SendModeInterrupt {
				overrideAction = i18n.TextFor(locale, "composerShortcutOverrideQueue", nil)
			}
			rows = append(rows, ShortcutRow{Keys: "Alt+Enter", Action: overrideAction})
		}
	}

	rows = append(rows,
		ShortcutRow{Keys: "Shift+Tab", Action: i18n.TextFor(locale, "composerShortcutPlanMode", nil)},
		ShortcutRow{Keys: "Esc", Action: i18n.TextFor(locale, "composerShortcutCollapse", nil)},
	)
	switch escapeStop {
	case EscapeStopDouble:
		rows = append(rows, ShortcutRow{Keys: "Esc × 2", Action: i18n.TextFor(locale, "composerShortcutStopDouble", nil)})
	case EscapeStopSingle:
		rows = append(rows, ShortcutRow{Keys: "Esc", Action: i18n.TextFor(locale, "composerShortcutStopSingle", nil)})
	}
	return rows
}

func oppositeSendMode(current SendMode) SendMode {
	switch normalizeSendMode(current) {
	case SendModeSteer, SendModeInterrupt:
		return SendModeQueue
	default:
		return SendModeSteer
	}
}

func oppositeSendModeShortcut(k ui.TextKey, state *State, o Options) (SendMode, bool) {
	if !o.Orchestration.Enabled || k.Key != ui.KeyEnter {
		return SendModeQueue, false
	}
	switch o.SubmitShortcut {
	case SubmitEnter:
		hasMod := k.Mods&(ui.Ctrl|ui.Super) != 0
		noOther := k.Mods&(ui.Shift|ui.Alt) == 0
		if hasMod && noOther {
			return oppositeSendMode(state.SendMode), true
		}
	default:
		// In SubmitModEnter mode, Ctrl/Cmd+Enter is the primary submit key and
		// Alt+Enter symmetrically toggles between Queue and Steer follow-ups.
		if k.Mods == ui.Alt {
			return oppositeSendMode(state.SendMode), true
		}
	}
	return SendModeQueue, false
}
