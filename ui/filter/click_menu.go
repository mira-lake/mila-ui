package filter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type facetMenuKey struct {
	Owner *State
	Stage uint64
}
type facetMotionKey struct{ Owner *State }

func renderClickMenu(c *ui.Context, s *State, root, add ui.Element, conditions []Condition, fields []Field, l Labels, narrow, effectiveDisabled, canChange bool, available func() bool, chooseValue func(Field, facetRow)) {
	t := c.Theme()
	tok := theme.TokensOf(c)
	if available != nil {
		s.keepLayer = true
	}
	if !s.keepLayer || !add.InView() {
		return
	}
	layer := overlay.Owner(c, facetMotionKey{s})
	if !s.open {
		if layer.FocusWithin() {
			add.Focus()
		}
		return
	}
	buildPanel := func(panel ui.Element) {
		w, h := c.Size()
		width := min(float32(248), max(0, w-24))
		surface.StylePopover(c, panel).Width(width).Padding(filterPopoverPad).Gap(2).Radius(tok.Radius.Panel).Clip().AttachedOrigin().Role(ui.RoleDialog).Label(l.Add).Disabled(effectiveDisabled)
		if narrow {
			panel.AttachTo(root, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		} else {
			anchor, bar := add.Bounds(), root.Bounds()
			room := anchor.X + anchor.W - bar.X
			if c.Direction() == ui.RightToLeft {
				room = bar.X + bar.W - anchor.X
			}
			if room >= width {
				panel.AttachTo(add, ui.AnchorBottomEnd, ui.AnchorTopEnd)
			}
		}
		if !motion.Reduced(c, false) {
			panel.Transition(ui.ElementTransition{Duration: theme.DurationNormal, ExitDuration: overlay.ExitDuration, ExitEase: ui.EaseIn, Position: true, Size: true, Enter: &ui.Motion{Opacity: 0, Scale: .97}, Exit: &ui.Motion{Opacity: 0, Scale: .98}})
		} else {
			panel.Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
		}
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			s.open = false
			s.focusAdd = true
			s.focusAddEpoch = s.sourceEpoch
			return
		}
		var rows []facetRow
		title := l.Field
		active := &s.fieldIndex
		if s.field == "" {
			facetMenuHeader(c, tok, l.Add)
			rows = make([]facetRow, 0, len(fields))
			for _, f := range fields {
				hint, disabled := fieldHint(c, f, conditions)
				rows = append(rows, facetRow{id: f.ID, label: f.Label, hint: hint, icon: f.Icon, disabled: disabled || effectiveDisabled})
			}
		} else {
			f, ok := findField(fields, s.field)
			if !ok {
				s.back()
				c.After(0)
				return
			}
			title = f.Label
			active = &s.valueIndex
			ui.Row(c).FillWidth().Padding(0, 0, 4, 0).Margin(0, 0, 2, 0).BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
				button.StyleButton(c, ui.ButtonBase(c), button.Style{Size: button.Small, Variant: button.Quiet, Disabled: effectiveDisabled}).FillWidth().Height(28).Justify(ui.Start).Padding(0, 6).Gap(5).Radius(tok.Radius.Control).Label(i18n.Text(c, "filterBackFields", nil)).Children(func() {
					backIcon := icons.ChevronLeft()
					if c.Direction() == ui.RightToLeft {
						backIcon = icons.ChevronRight()
					}
					ui.Icon(c, backIcon).Size(13, 13).TextColor(tok.Text.Muted).AccessHidden(true)
					if f.Icon != nil {
						ui.Icon(c, f.Icon).Size(13, 13).TextColor(tok.Text.Muted).AccessHidden(true)
					}
					ui.Text(c, f.Label).FontSize(tok.Typography.Label).FontWeight(500)
				}).OnClick(func() {
					if available() {
						s.back()
					}
				})
			})
			_, disabled := fieldHint(c, f, conditions)
			current, _ := fieldCondition(conditions, f.ID)
			rows = make([]facetRow, 0, len(f.Options))
			for _, v := range f.Options {
				rows = append(rows, valueRow(v, current, disabled || effectiveDisabled || !canChange))
			}
		}
		choose := func(index int) {
			if index < 0 || index >= len(rows) || rows[index].disabled || !available() {
				return
			}
			r := rows[index]
			if s.field == "" {
				s.enter(r.id)
				return
			}
			f, ok := findField(fields, s.field)
			if !ok {
				return
			}
			chooseValue(f, r)
		}
		if s.lastItem {
			*active = lastEnabled(rows)
			s.lastItem = false
		}
		if len(rows) == 0 {
			ui.Text(c, i18n.Text(c, "filterNoValues", nil)).FontSize(tok.Typography.Label).TextColor(tok.Text.Muted).Padding(8)
			// Keep the list in place as the keyboard target even when empty.
		}
		x, y, inside := c.Root().PointerPosition()
		moved := inside && (!s.pointerKnown || overlay.PointerMoved(x, y, s.pointerX, s.pointerY, 0))
		s.pointerX, s.pointerY, s.pointerKnown = x, y, inside
		if moved {
			s.keyboard = false
		}
		// Native List paints its own unrounded selection and hover faces. Keep
		// them transparent here so each rounded row owns one clean highlight.
		menuTheme := *t
		menuTheme.Accent, menuTheme.AccentText = ui.Transparent, menuTheme.Text
		menuTheme.SurfaceHover, menuTheme.SurfacePressed = ui.Transparent, ui.Transparent
		c.Key(facetMenuKey{s, s.stage})
		stage := ui.Themed(c, &menuTheme).FillWidth().MinHeight(0).Background(ui.Transparent)
		// Keep the field cursor for Back. A value page owns its list only
		// until the user leaves that field.
		owner := panel
		if s.field != "" {
			owner = stage
		}
		listState := nativeFacetList(c, owner)
		listState.Selected = active
		listState.Label = func(i int) string {
			if rows[i].disabled {
				return ""
			}
			return rows[i].label
		}
		stage.Children(func() {
			list := ui.List(c, listState, len(rows)).Role(ui.RoleMenu).Label(title).Height(min(float32(len(rows))*filterRowHeight, min(float32(320), h*.55))).MinHeight(0).FillWidth().FocusRing(false).ItemKey(func(i int) any { return rows[i].id }).OnChange(func() { s.keyboard = true; reconcileActive(rows, active) })
			activate := func() { choose(*active) }
			list.OnSubmit(activate).OnShortcut(0, ui.KeySpace, activate)
			if len(rows) == 0 {
				// Native list submission takes Enter only when there are rows.
				list.Shortcut(0, ui.KeyEnter)
			}
			// Handle facet navigation before Rows runs native list input.
			// The list delivers Enter through OnSubmit after construction.
			down, up := list.Shortcut(0, ui.KeyDown), list.Shortcut(0, ui.KeyUp)
			home, end := list.Shortcut(0, ui.KeyHome), list.Shortcut(0, ui.KeyEnd)
			into, back := ui.KeyRight, ui.KeyLeft
			if c.Direction() == ui.RightToLeft {
				into, back = back, into
			}
			forward, backward := list.Shortcut(0, into), list.Shortcut(0, back)
			tab, shiftTab := list.Shortcut(0, ui.KeyTab), list.Shortcut(ui.Shift, ui.KeyTab)
			if !down && !up || *active >= 0 && *active < len(rows) {
				reconcileActive(rows, active)
			}
			switch {
			case down:
				moveActive(rows, active, 1)
				s.keyboard = true
			case up:
				moveActive(rows, active, -1)
				s.keyboard = true
			case home:
				*active = firstEnabled(rows)
				s.keyboard = true
			case end:
				*active = lastEnabled(rows)
				s.keyboard = true
			case forward:
				if s.field == "" {
					choose(*active)
				}
				return
			case backward:
				if s.field != "" {
					s.back()
				}
				return
			case tab || shiftTab:
				s.open = false
				s.focusAdd = true
				s.focusAddEpoch = s.sourceEpoch
				return
			}
			if s.scrollStage != s.stage || s.scrollIndex != *active {
				if *active >= 0 {
					listState.ScrollIntoView(*active)
				}
				s.scrollStage, s.scrollIndex = s.stage, *active
			}
			mode, contrast, radius, focus := tok.Mode, tok.HighContrast, tok.Radius, tok.Focus
			selection, typography, text := tok.Selection, tok.Typography, tok.Text
			canvas, raised, hover, pressed := tok.Surface.Canvas, tok.Surface.Raised, tok.Surface.Hover, tok.Surface.Pressed
			border := tok.Border.Subtle
			list.Rows(func(r ui.ListRow) {
				c := r.Context
				ui.Themed(c, t).Background(ui.Transparent).FillWidth().MinWidth(0).Children(func() {
					tok := theme.Tokens{
						Mode: mode, HighContrast: contrast, Radius: radius, Focus: focus,
						Selection: selection, Typography: typography, Text: text,
						Surface: theme.SurfaceTokens{Canvas: canvas, Raised: raised, Hover: hover, Pressed: pressed},
						Border:  theme.BorderTokens{Subtle: border},
					}
					data := rows[r.Index]
					c.Key(data.id)
					role := ui.RoleMenuItem
					if s.field != "" {
						role = ui.RoleMenuItemRadio
					}
					row := ui.ButtonBase(c).Role(role).Label(data.label).Description(data.id).FillWidth().MinWidth(0).Height(filterRowHeight).Padding(0, 8).Gap(8).Radius(tok.Radius.Control).AlignItems(ui.Center).Disabled(data.disabled).KeepFocus().TabStop(false).FocusRing(false)
					if s.field != "" {
						row.Checked(data.selected)
					}
					if !s.keyboard && moved && row.Hovered() && !data.disabled && *active != r.Index {
						*active = r.Index
						c.Invalidate()
					}
					highlighted := *active == r.Index && !data.disabled
					styleFilterRow(tok, row, data.selected, highlighted, data.disabled)
					if highlighted {
						list.ActiveDescendant(row)
					}
					row.Children(func() {
						facetRowChildren(c, tok, data.label, data.hint, data.icon, s.field == "", data.selected, data.disabled)
					}).OnClick(func() { *active = r.Index; choose(r.Index) })
				})
			})
			if s.focusList {
				list.Focus()
				s.focusList = false
			}
		})
	}
	layer.Children(func() {
		panel := ui.Box(c.Key("panel")).Role(ui.RolePopup).
			AttachTo(add, ui.AnchorBottomStart, ui.AnchorTopStart)
		_ = panel.Clicked()
		panel.Children(func() { buildPanel(panel) })
		if panel.PressedOutside() {
			s.open = false
		}
	})
}

func facetMenuHeader(c *ui.Context, tok theme.Tokens, text string) {
	ui.Row(c).FillWidth().Padding(4, 8, 6, 8).Margin(0, 0, 2, 0).BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
		ui.Text(c, text).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Secondary).SingleLine()
	})
}

func firstEnabled(rows []facetRow) int {
	for i, r := range rows {
		if !r.disabled {
			return i
		}
	}
	return -1
}
func lastEnabled(rows []facetRow) int {
	for i := len(rows) - 1; i >= 0; i-- {
		if !rows[i].disabled {
			return i
		}
	}
	return -1
}
func reconcileActive(rows []facetRow, active *int) {
	if *active < 0 || *active >= len(rows) || rows[*active].disabled {
		*active = firstEnabled(rows)
	}
}
func moveActive(rows []facetRow, active *int, direction int) {
	if len(rows) == 0 {
		*active = -1
		return
	}
	if *active < 0 || *active >= len(rows) {
		if direction < 0 {
			*active = lastEnabled(rows)
		} else {
			*active = firstEnabled(rows)
		}
		return
	}
	for n := 0; n < len(rows); n++ {
		*active = (*active + direction + len(rows)) % len(rows)
		if !rows[*active].disabled {
			return
		}
	}
	*active = -1
}
