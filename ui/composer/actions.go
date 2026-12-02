package composer

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	ID          string
	Label       string
	ShortLabel  string
	Description string
	Shortcut    string
	Icon        *ui.SVG
	Toggle      bool
	Active      bool
	Pinnable    bool
	IsPlanMode  bool
	Disabled    bool
	Group       string
	// Completion opens the matching completion list. CompletionCategory can
	// preselect a category, such as folder. Opening the list preserves Text.
	Completion         TriggerKind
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

func actionIsActive(state *State, a ToolbarAction) bool {
	if a.IsPlanMode {
		return state != nil && state.PlanMode
	}
	return a.Toggle && a.Active
}

func invokeToolbarAction(c *ui.Context, state *State, o Options, a ToolbarAction) {
	if a.Completion != "" {
		state.resetCompletionPopup()
		state.chooserKind, state.chooserDraft = a.Completion, state.Text
		state.activeCategory = a.CompletionCategory
		return
	}
	if a.IsPlanMode {
		state.PlanMode = !state.PlanMode
		if o.OnPlanModeChange != nil {
			o.OnPlanModeChange(state.PlanMode)
		}
	}
	if o.Toolbar.OnAction != nil && a.ID != "" {
		o.Toolbar.OnAction(a.ID)
	}
}

func renderPlusMenu(c *ui.Context, state *State, o Options, tok theme.Tokens, palette composerPalette, reduced bool) {
	if len(o.Toolbar.Actions) == 0 {
		state.plusMenuOpen = false
		return
	}
	disabled := o.Disabled || o.ReadOnly
	if disabled {
		state.plusMenuOpen = false
	}
	label := i18n.Text(c, "composerPlusMenuLabel", nil)
	c.Key(composerControlKey{state, "plus-menu"})
	plusBtn := button.IconButton(c, label, icons.Plus(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Small,
		IconOnly:     true,
		Disabled:     disabled,
		ReduceMotion: reduced,
	}).HasPopup(ui.PopupMenu).Expanded(state.plusMenuOpen)
	if !state.plusMenuOpen {
		plusBtn.Tooltip(label)
	}
	if state.plusMenuOpen && !plusBtn.IsDisabled() {
		plusBtn.Background(tok.Surface.Pressed)
	}
	oledControl(tok, plusBtn, false, state.plusMenuOpen)
	if !disabled {
		plusBtn.OnClick(func() {
			state.plusMenuOpen = !state.plusMenuOpen
		})
	}

	available := overlay.WatchAnchor(c, plusBtn, &state.plusMenuOpen, nil)
	if available == nil {
		plusBtn.Expanded(false)
		return
	}

	winW, _ := c.Size()
	panelW := plusMenuWidth
	if winW > 0 {
		panelW = min(panelW, max(float32(180), winW-24))
	}
	surface.PopoverWith(c.Key(&state.plusMenuOpen), plusBtn, &state.plusMenuOpen, surface.PopoverOptions{
		Placement: surface.PopoverAboveStart,
		Width:     panelW,
		MaxHeight: 380,
		NoPadding: true,
	}, func() {
		hasPinnable := slices.ContainsFunc(o.Toolbar.Actions, func(a ToolbarAction) bool {
			return a.Pinnable && a.ID != ""
		})
		ui.Column(c).FillWidth().MinWidth(0).Padding(6).Gap(2).Children(func() {
			group := ""
			seen := make(composercore.ItemOccurrences, len(o.Toolbar.Actions))
			for i, a := range o.Toolbar.Actions {
				if a.Group != group {
					group = a.Group
					if group != "" {
						topPad := float32(6)
						if i == 0 {
							topPad = 2
						}
						c.Key(fmt.Sprintf("plus-group-%d", i))
						ui.Text(c, group).
							FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Muted).
							Padding(topPad, 10, 2, 10).SingleLine()
					}
				}
				c.Key(seen.Next(a.ID))
				renderPlusMenuRow(c, state, o, a, hasPinnable, tok, palette, available)
			}
		})
	})
}

func renderPlusMenuRow(c *ui.Context, state *State, o Options, a ToolbarAction, hasPinnable bool, tok theme.Tokens, palette composerPalette, available func() bool) {
	black := tok.Mode == theme.AppearanceBlack
	rowDisabled := o.Disabled || o.ReadOnly || a.Disabled
	active := actionIsActive(state, a)
	pinned := a.Pinnable && a.ID != "" && state.IsActionPinned(a.ID)

	row := ui.Row(c).FillWidth().MinWidth(0).MinHeight(34).Radius(tok.Radius.Control).Padding(2, 5, 2, 4).
		AlignItems(ui.Center).Gap(4)
	rowHovered := !rowDisabled && (row.Hovered() || row.FocusWithin())
	secondary, accent := popupRowInk(tok, rowHovered)
	switch {
	case black:
		row.Background(tok.Surface.Canvas)
	case rowHovered:
		row.Background(tok.Surface.Hover)
	case active && !rowDisabled:
		if a.IsPlanMode {
			row.Background(palette.plan.Surface)
		} else {
			row.Background(tok.Selection.Surface)
		}
	}

	var mainFocus, pinTarget bool
	row.Children(func() {
		c.Key("action")
		mainBtn := ui.ButtonBase(c).Grow(1).MinWidth(0).MinHeight(28).Padding(4, 6).Radius(tok.Radius.Small).
			Background(ui.Transparent).
			AlignItems(ui.Center).Gap(8).Label(a.Label).Disabled(rowDisabled)
		tok.ConfigureFocusRing(mainBtn, false)
		if black {
			mainBtn.FocusRing(false)
			mainFocus = mainBtn.FocusVisible()
		}
		if a.Toggle || a.IsPlanMode {
			mainBtn.AccessSelected(active)
		}
		if rowDisabled {
			mainBtn.Opacity(.5)
		} else {
			mainBtn.Cursor(ui.CursorPointer)
		}
		iconColor := tok.Text.Muted
		if a.IsPlanMode && active {
			iconColor = palette.plan.Text
		} else if active {
			iconColor = accent
		} else if !rowDisabled && (mainBtn.Hovered() || mainBtn.Focused()) {
			iconColor = tok.Text.Primary
		}

		mainBtn.Children(func() {
			if a.Icon != nil {
				ui.Icon(c, a.Icon).Size(15, 15).TextColor(iconColor).Shrink(0).AccessHidden(true)
			}
			ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
					labelWeight := 400
					if active {
						labelWeight = 500
					}
					ui.Text(c, a.Label).Grow(1).MinWidth(0).FontSize(tok.Typography.Label).FontWeight(labelWeight).
						TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").AccessHidden(true)
					if a.Shortcut != "" {
						ui.Text(c, a.Shortcut).FontSize(tok.Typography.Micro).TextColor(secondary).
							SingleLine().Shrink(0).AccessHidden(true)
					}
				})
				if a.Description != "" {
					ui.Text(c, a.Description).FontSize(tok.Typography.Caption).TextColor(secondary).
						SingleLine().Ellipsis("…").AccessHidden(true)
				}
			})
			if active {
				checkColor := accent
				if a.IsPlanMode {
					checkColor = palette.plan.Text
				}
				ui.Icon(c, icons.Check()).Size(13, 13).TextColor(checkColor).Shrink(0).AccessHidden(true)
			}
		})
		if !rowDisabled {
			mainBtn.OnClick(func() {
				if !available() {
					return
				}
				invokeToolbarAction(c, state, o, a)
				state.plusMenuOpen = false
			})
		}

		if a.Pinnable && a.ID != "" {
			c.Key("pin")
			pinLabel := i18n.Text(c, "composerPinAction", map[string]any{"label": a.Label})
			if pinned {
				pinLabel = i18n.Text(c, "composerUnpinAction", map[string]any{"label": a.Label})
			}
			pinDisabled := o.Disabled || o.ReadOnly
			pinBtn := ui.ButtonBase(c).Size(24, 24).Shrink(0).Radius(tok.Radius.Small).
				Background(ui.Transparent).
				AlignItems(ui.Center).Justify(ui.Center).
				Label(pinLabel).Tooltip(pinLabel).AccessSelected(pinned).Disabled(pinDisabled)
			if !pinDisabled {
				pinBtn.Cursor(ui.CursorPointer)
			}
			pinHovered := !pinDisabled && (pinBtn.Hovered() || pinBtn.Focused())
			pinTarget = pinHovered
			pinIcon := icons.Pin()
			pinColor := tok.Text.Muted
			switch {
			case pinned && pinHovered:
				pinIcon = icons.PinOff()
				pinColor = accent
				if a.IsPlanMode {
					pinColor = palette.plan.Text
				}
				pinBtn.Background(tok.Action.GhostHover)
			case pinned:
				pinColor = accent
				if a.IsPlanMode {
					pinColor = palette.plan.Text
				}
				pinBtn.Background(tok.Selection.Surface)
				if a.IsPlanMode {
					pinBtn.Background(palette.plan.Surface)
				}
			case pinHovered:
				pinColor = tok.Text.Primary
				pinBtn.Background(tok.Action.GhostHover)
			case rowHovered:
				pinColor = secondary
			default:
				pinColor = tok.Text.Muted
			}
			oledControl(tok, pinBtn, false, false)
			pinBtn.Children(func() {
				ui.Icon(c, pinIcon).Size(13, 13).TextColor(pinColor).AccessHidden(true)
			})
			if !pinDisabled {
				actionID := a.ID
				pinBtn.OnClick(func() {
					if !available() {
						return
					}
					state.TogglePinAction(actionID)
					if o.Toolbar.OnPinnedChange != nil {
						o.Toolbar.OnPinnedChange(slices.Clone(state.PinnedActions))
					}
				})
			}
		} else if hasPinnable {
			ui.Box(c).Size(24, 24).Shrink(0).AccessHidden(true)
		}
	})
	// The action uses the row perimeter. The independent pin draws its own cue.
	if black && rowHovered && !pinTarget {
		edge, width := tok.Border.Strong, theme.BorderWidthBase
		if mainFocus {
			edge, width = tok.Focus.Ring, compactFocusWidth(tok)
		}
		insideStroke(row, width, edge)
	}
}

func renderPinnedActions(c *ui.Context, state *State, o Options, tok theme.Tokens, palette composerPalette, narrow bool) {
	if len(state.PinnedActions) == 0 || len(o.Toolbar.Actions) == 0 {
		return
	}
	byID := make(map[string]ToolbarAction, len(o.Toolbar.Actions))
	for _, a := range o.Toolbar.Actions {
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
		c.Key(composerControlKey{state, "pinned-" + id})
		renderPinnedActionButton(c, state, o, a, tok, palette, narrow)
	}
}

func renderPinnedActionButton(c *ui.Context, state *State, o Options, a ToolbarAction, tok theme.Tokens, palette composerPalette, narrow bool) {
	disabled := o.Disabled || o.ReadOnly || a.Disabled
	active := actionIsActive(state, a)

	short := a.ShortLabel
	if short == "" {
		short = a.Label
	}
	tip := a.Label
	if a.Shortcut != "" {
		tip += " (" + a.Shortcut + ")"
	}
	iconOnly := narrow && a.Icon != nil

	radius := tok.Radius.Control
	if active {
		radius = theme.RadiusPill
	}
	b := ui.ButtonBase(c).Height(toolbarControlHeight).Shrink(0).Radius(radius).
		AlignItems(ui.Center).Justify(ui.Center).Gap(4).
		Label(a.Label).Tooltip(tip).Disabled(disabled)
	if a.Toggle || a.IsPlanMode {
		if tok.Mode == theme.AppearanceBlack {
			b.AccessSelected(active)
		} else {
			b.Selected(active)
		}
	}
	if iconOnly {
		b.Width(toolbarControlHeight).Padding(0)
	} else {
		b.Padding(0, 8)
	}

	var bg, border, fg ui.Color
	switch {
	case a.IsPlanMode && active:
		bg = palette.plan.Surface
		if !disabled {
			if b.Pressed() {
				bg = palette.plan.SurfacePressed
			} else if b.Hovered() {
				bg = palette.plan.SurfaceHover
			}
		}
		border = palette.plan.Border
		fg = palette.plan.Text
	case active:
		bg = tok.Selection.Surface
		if !disabled {
			if b.Pressed() {
				bg = tok.Selection.SurfacePressed
			} else if b.Hovered() {
				bg = tok.Selection.Surface
			}
		}
		border = tok.Selection.Border
		fg = tok.Selection.Text
	default:
		fg = tok.Text.Muted
		if !disabled {
			if b.Pressed() {
				bg = tok.Surface.Pressed
				fg = tok.Text.Primary
			} else if b.Hovered() || b.Focused() {
				bg = tok.Surface.Hover
				fg = tok.Text.Primary
			}
		}
	}
	b.Background(bg).TextColor(fg)
	if border.A > 0 {
		b.Border(1, border)
	}
	if a.IsPlanMode && active {
		oledToneControl(tok, b, palette.plan)
	} else {
		oledControl(tok, b, active, false)
	}
	if disabled {
		b.Opacity(.5)
	}

	b.Children(func() {
		if a.Icon != nil {
			ui.Icon(c, a.Icon).Size(theme.IconSmall, theme.IconSmall).TextColor(fg).Shrink(0).AccessHidden(true)
		}
		if !iconOnly {
			weight := 400
			if active {
				weight = 500
			}
			ui.Text(c, short).FontSize(tok.Typography.Caption).FontWeight(weight).
				TextColor(fg).SingleLine().Shrink(0).AccessHidden(true)
		}
	})
	if !disabled {
		b.OnClick(func() {
			invokeToolbarAction(c, state, o, a)
		})
	}
}
