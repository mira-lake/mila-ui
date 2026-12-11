package filter

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderClickMenu(c *ui.Context, env *filterFrame, root, add ui.Element, narrow, canChange, reduceMotion bool, available func() bool) {
	s := env.s
	t := c.Theme()
	tok := theme.TokensOf(c)
	if available != nil {
		s.core.KeepLayer = true
	}
	if !s.core.KeepLayer || !add.InView() {
		return
	}
	layer := overlay.Owner(c, "facet-layer-"+s.keyID())
	if !s.core.Open {
		if layer.FocusWithin() {
			add.Focus()
		}
		return
	}
	unavailableText := localizedIssue(c, filtercore.IssueUnavailableValue)
	buildPanel := func(panel ui.Element) {
		w, h := c.Size()
		width := filtercore.ClickMenuWidth(w)
		surface.StylePopover(c, panel).Width(width).Padding(filterPopoverPad).Gap(2).Radius(tok.Radius.Panel).Clip().AttachedOrigin().Role(ui.RoleDialog).Label(env.labels.Add).Disabled(env.effectiveDisabled)
		if narrow {
			panel.AttachTo(root, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		} else {
			anchor, bar := add.Bounds(), root.Bounds()
			if filtercore.ClickMenuFitsEnd(anchor.X, anchor.W, bar.X, bar.W, width, c.Direction() == ui.RightToLeft) {
				panel.AttachTo(add, ui.AnchorBottomEnd, ui.AnchorTopEnd)
			}
		}
		if !motion.Reduced(c, reduceMotion) {
			panel.Transition(ui.ElementTransition{Duration: theme.DurationNormal, ExitDuration: overlay.ExitDuration, ExitEase: ui.EaseIn, Position: true, Size: true, Enter: &ui.Motion{Opacity: 0, Scale: .97}, Exit: &ui.Motion{Opacity: 0, Scale: .98}})
		} else {
			panel.Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
		}
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			s.core.DismissToAdd()
			return
		}
		var rows []filtercore.Row
		title := env.labels.Field
		active := s.core.ActiveIndexPtr()
		activeFieldIdx := -1
		if s.core.Field == "" {
			facetMenuHeader(c, tok, env.labels.Add)
			rows = filtercore.ProjectFieldRows(&env.fields, &env.conditions, env.effectiveDisabled, unavailableText, &s.core.Scratch)
		} else {
			activeFieldIdx = filtercore.FindFieldIndex(&env.fields, s.core.Field)
			if activeFieldIdx < 0 {
				s.core.Back()
				c.After(0)
				return
			}
			f := &env.fields[activeFieldIdx]
			title = f.Label
			ui.Row(c).FillWidth().Padding(0, 0, 4, 0).Margin(0, 0, 2, 0).BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
				button.Button(c, i18n.Text(c, "filterBackFields", nil), button.Options{
					Style: button.Style{
						Size:         button.Small,
						Variant:      button.Quiet,
						Disabled:     env.effectiveDisabled,
						ReduceMotion: reduceMotion,
					},
					Content: func() {
						backIcon := icons.ChevronLeft()
						if c.Direction() == ui.RightToLeft {
							backIcon = icons.ChevronRight()
						}
						ui.Icon(c, backIcon).Size(13, 13).TextColor(tok.Text.Muted).AccessHidden(true)
						if f.Icon != nil {
							ui.Icon(c, f.Icon).Size(13, 13).TextColor(tok.Text.Muted).AccessHidden(true)
						}
						ui.Text(c, f.Label).FontSize(tok.Typography.Label).FontWeight(500)
					},
				}).FillWidth().Height(28).Justify(ui.Start).Padding(0, 6).Gap(5).Radius(tok.Radius.Control).OnClick(func() {
					if available() {
						s.core.Back()
					}
				})
			})
			hintInfo := filtercore.ComputeFieldHint(&env.fields, activeFieldIdx, &env.conditions, unavailableText, &s.core.Scratch)
			rows = filtercore.ProjectValueRows(&env.fields, activeFieldIdx, &env.conditions, hintInfo.Disabled || env.effectiveDisabled || !canChange, &s.core.Scratch)
		}
		choose := func(index int) {
			if index < 0 || index >= len(rows) || rows[index].Disabled || !available() {
				return
			}
			rowID := rows[index].ID
			if s.core.Field == "" {
				s.core.Enter(rowID)
				return
			}
			env.chooseValueByID(c, s.core.Field, rowID)
		}
		s.core.ApplyPendingLastItem(rows)
		if len(rows) == 0 {
			ui.Text(c, i18n.Text(c, "filterNoValues", nil)).FontSize(tok.Typography.Label).TextColor(tok.Text.Muted).Padding(8)
			// Keep the list in place as the keyboard target even when empty.
		}
		x, y, inside := c.Root().PointerPosition()
		moved := s.core.TrackPointer(x, y, inside)
		// Native List paints its own unrounded selection and hover faces. Keep
		// them transparent here so each rounded row owns one clean highlight.
		menuTheme := *t
		menuTheme.Accent, menuTheme.AccentText = ui.Transparent, menuTheme.Text
		menuTheme.SurfaceHover, menuTheme.SurfacePressed = ui.Transparent, ui.Transparent
		c.Key("facet-menu-" + s.keyID() + "-" + strconv.FormatUint(s.core.Stage, 10))
		stage := ui.Themed(c, &menuTheme).FillWidth().MinHeight(0).Background(ui.Transparent)
		// Keep the field cursor for Back. A value page owns its list only
		// until the user leaves that field.
		owner := panel
		if s.core.Field != "" {
			owner = stage
		}
		listState := nativeFacetList(c, owner)
		listState.Selected = active
		listState.Label = func(i int) string {
			if rows[i].Disabled {
				return ""
			}
			return rows[i].Label
		}
		stage.Children(func() {
			list := ui.List(c, listState, len(rows)).Role(ui.RoleMenu).Label(title).Height(filtercore.MenuListHeight(len(rows), filterRowHeight, h)).MinHeight(0).FillWidth().FocusRing(false).ItemKey(func(i int) any { return rows[i].ID }).OnChange(func() { s.core.Keyboard = true; filtercore.ReconcileActive(rows, active) })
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
			action := filtercore.NavNone
			switch {
			case down:
				action = filtercore.NavDown
			case up:
				action = filtercore.NavUp
			case home:
				action = filtercore.NavHome
			case end:
				action = filtercore.NavEnd
			case forward:
				action = filtercore.NavForward
			case backward:
				action = filtercore.NavBackward
			case tab || shiftTab:
				action = filtercore.NavDismiss
			}
			switch s.core.HandleMenuNav(rows, action) {
			case filtercore.NavChooseField:
				choose(*active)
				return
			case filtercore.NavReturnEarly:
				return
			}
			if scrollIdx, ok := s.core.ConsumeScrollTarget(); ok {
				listState.ScrollIntoView(scrollIdx)
			}
			list.Rows(func(r ui.ListRow) {
				c := r.Context
				ui.Themed(c, t).Background(ui.Transparent).FillWidth().MinWidth(0).Children(func() {
					data := rows[r.Index]
					rowID := data.ID
					c.Key(rowID)
					role := ui.RoleMenuItem
					var icon *ui.SVG
					hint := rowHintText(c, data)
					if s.core.Field != "" {
						role = ui.RoleMenuItemRadio
						icon = env.fields[activeFieldIdx].Options[data.SourceIndex].Icon
					} else {
						icon = env.fields[data.SourceIndex].Icon
					}
					row := ui.ButtonBase(c).Role(role).Label(data.Label).Description(rowID).FillWidth().MinWidth(0).Height(filterRowHeight).Padding(0, 8).Gap(8).Radius(tok.Radius.Control).AlignItems(ui.Center).Disabled(data.Disabled).KeepFocus().TabStop(false).FocusRing(false)
					if s.core.Field != "" {
						row.Checked(data.Selected)
					}
					if !s.core.Keyboard && moved && row.Hovered() && !data.Disabled && *active != r.Index {
						*active = r.Index
						c.Invalidate()
					}
					highlighted := *active == r.Index && !data.Disabled
					styleFilterRow(tok, row, data.Selected, highlighted, data.Disabled)
					if highlighted {
						list.ActiveDescendant(row)
					}
					row.Children(func() {
						facetRowChildren(c, tok, data.Label, hint, icon, s.core.Field == "", data.Selected, data.Disabled)
					}).OnClick(func() {
						idx := filtercore.IndexByEnabledID(rows, rowID)
						if idx < 0 {
							return
						}
						*active = idx
						choose(idx)
					})
				})
			})
			if s.core.FocusList {
				list.Focus()
				s.core.FocusList = false
			}
		})
	}
	layer.Children(func() {
		panel := ui.Box(c.Key("panel")).Role(ui.RolePopup).
			AttachTo(add, ui.AnchorBottomStart, ui.AnchorTopStart)
		_ = panel.Clicked()
		panel.Children(func() { buildPanel(panel) })
		if panel.PressedOutside() {
			s.core.Open = false
			s.core.ReleaseMenuRows()
		}
	})
}

func facetMenuHeader(c *ui.Context, tok theme.Tokens, text string) {
	ui.Row(c).FillWidth().Padding(4, 8, 6, 8).Margin(0, 0, 2, 0).BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
		ui.Text(c, text).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Secondary).SingleLine()
	})
}
