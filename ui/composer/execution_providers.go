package composer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	execProviderRailWidth  float32 = 44
	execProviderButtonSize float32 = 34
	execProviderGap        float32 = 4
	execProviderStride             = execProviderButtonSize + execProviderGap
	execProviderTopPadding float32 = 6
	execProviderNudge              = execProviderStride * 2.5
)

func renderExecutionProviderRail(
	c *ui.Context,
	state *ExecutionState,
	o ExecutionOptions,
	scope executionScope,
	narrow bool,
	selectProvider func(string),
	attachTypeToSearch func(ui.Element),
) {
	tok := composerTokens(c, o.Appearance)
	railBg := tok.Surface.Inset

	focusProvider := state.focusNextProvider
	state.focusNextProvider = ""
	var focusedProvider string
	stepProvider := func(delta int) {
		from := focusedProvider
		if from == "" {
			from = scope.providerID
		}
		next := scope.stepProvider(o.Providers, from, delta)
		if o.Disabled || next == "" {
			return
		}
		state.focusNextProvider = next
		selectProvider(next)
	}

	reduced := motion.Reduced(c, o.ReduceMotion)

	renderBtn := func(id, label, badge string, icon *ui.SVG, isFav, disabled bool) {
		active := scope.providerID == id
		effDisabled := o.Disabled || disabled
		c.Key("provider-" + id)

		btn := ui.ButtonBase(c).
			Size(execProviderButtonSize, execProviderButtonSize).
			Shrink(0).
			Radius(tok.Radius.Control).
			AlignItems(ui.Center).
			Justify(ui.Center).
			Disabled(effDisabled).
			AccessSelected(active).
			Label(label).
			Description(label)

		if btn.Focused() {
			focusedProvider = id
		}
		if focusProvider == id && id != "" && !effDisabled {
			btn.Focus()
		}

		// Anchor tooltips to the right of the vertical rail so they never overlap
		// adjacent provider icons or clip against the left panel edge.
		if label != "" {
			tipText := label
			ui.TooltipBase(c, btn, func(tip ui.Element) {
				tok.ApplyFloating(tip).MaxWidth(220).Padding(4, 9).Children(func() {
					ui.Text(c, tipText).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Primary).SingleLine()
				})
				if narrow {
					tip.AttachTo(btn, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, 6, 0)
				} else {
					tip.AttachTo(btn, ui.AnchorEnd, ui.AnchorStart).MarginStart(8)
				}
			})
		}

		switch {
		case active:
			btn.Background(tok.Selection.Surface)
		case !effDisabled && btn.Pressed():
			btn.Background(tok.Surface.Pressed)
		case !effDisabled && (btn.Hovered() || btn.Focused()):
			btn.Background(tok.Surface.Hover)
		}
		oledControl(tok, btn, false, active)
		if effDisabled {
			btn.Opacity(0.4)
		} else {
			btn.Cursor(ui.CursorPointer)
			pid := id
			btn.OnClick(func() { selectProvider(pid) })
		}

		btn.Children(func() {
			iconColor := tok.Text.Muted
			if active {
				iconColor = tok.Text.Primary
				if isFav {
					iconColor = tok.Accent.Amber.Mark
				}
			} else if isFav {
				iconColor = tok.Accent.Amber.Text
			} else if !effDisabled && btn.Hovered() {
				iconColor = tok.Text.Primary
			}
			ic := icon
			if ic == nil {
				ic = icons.Layers()
			}
			icSize := float32(17)
			icEl := ui.Icon(c, ic).TextColor(iconColor).AccessHidden(true)
			if badge != "" {
				icSize = 15
				icEl.Margin(0, 3, 3, 0)
			}
			icEl.Size(icSize, icSize)

			// Optional 2-char corner badge (e.g. "GP", "GU") for multi-account providers.
			if badge != "" {
				badgeBg := tok.Surface.Canvas
				ui.Box(c).Absolute().Bottom(1).End(1).Padding(0, 3).Height(12).Radius(tok.Radius.Small).
					Background(badgeBg).Border(1, tok.Border.Subtle).
					AlignItems(ui.Center).Justify(ui.Center).AccessHidden(true).
					Children(func() {
						ui.Text(c, badge).FontSize(7.5).FontWeight(700).TextColor(tok.Text.Primary).SingleLine().AccessHidden(true)
					})
			}

			// Crisp blue active indicator bar (right edge in vertical rail, bottom edge in narrow bar).
			if active {
				if narrow {
					ui.Box(c).Absolute().Bottom(0).Start(7).Width(20).Height(2.5).Radius(tok.Radius.Micro).
						Background(tok.Selection.Mark).AccessHidden(true)
				} else {
					ui.Box(c).Absolute().End(0).Top(8).Width(2.5).Height(18).Radius(tok.Radius.Micro).
						Background(tok.Selection.Mark).AccessHidden(true)
				}
			}
		})
	}

	c.Key("exec-provider-rail")
	if narrow {
		angle := float32(90)
		if c.Direction() == ui.RightToLeft {
			angle = 270
		}
		bar := ui.Row(c).FillWidth().Height(44).Padding(0, 6).Gap(execProviderGap).AlignItems(ui.Center).Background(neutralFace(tok, railBg))
		attachTypeToSearch(bar)
		if !o.Disabled && bar.FocusWithin() {
			bar.OnShortcut(0, ui.KeyRight, func() { stepProvider(1) }).
				OnShortcut(0, ui.KeyLeft, func() { stepProvider(-1) })
		}
		bar.Children(func() {
			if scope.showFavorites {
				renderBtn(ExecutionProviderFavorites, i18n.Text(c, "composerExecFavorites", nil), "", icons.Star(), true, false)
				ui.Box(c).Width(1).Height(20).Shrink(0).Background(tok.Border.Subtle).AccessHidden(true)
			}
			sc := ui.ScrollHorizontal(c).Grow(1).MinWidth(0).Scrollbars(false)
			state.trackProviderScroll(c, sc, o.Providers, scope.providerID, narrow, reduced)
			hasPrev := state.providerScroll.X > 2
			hasNext := state.providerScroll.MaxX > 2 && state.providerScroll.X < state.providerScroll.MaxX-2
			if grad, ok := executionProviderMask(tok.Text.Primary, hasPrev, hasNext, angle); ok {
				sc.MaskLinearGradient(grad)
			}
			sc.Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(execProviderGap).Children(func() {
					for _, p := range o.Providers {
						renderBtn(p.ID, p.Label, p.Badge, p.Icon, false, p.Disabled)
					}
				})
			})
		})
		return
	}

	railCol := ui.Column(c).Width(execProviderRailWidth).Shrink(0).Background(neutralFace(tok, railBg)).AlignItems(ui.Center)
	attachTypeToSearch(railCol)
	if !o.Disabled && railCol.FocusWithin() {
		railCol.OnShortcut(0, ui.KeyDown, func() { stepProvider(1) }).
			OnShortcut(0, ui.KeyUp, func() { stepProvider(-1) })
	}
	railHovered := !o.Disabled && (railCol.Hovered() || railCol.FocusWithin())
	railCol.Children(func() {
		if scope.showFavorites {
			ui.Row(c).FillWidth().Height(execModelHeaderHeight).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				renderBtn(ExecutionProviderFavorites, i18n.Text(c, "composerExecFavorites", nil), "", icons.Star(), true, false)
			})
			ui.Box(c).FillWidth().Height(1).Background(tok.Border.Subtle).AccessHidden(true)
		}

		c.Key("exec-provider-scroll-wrap")
		ui.Box(c).FillWidth().Basis(0).Grow(1).MinHeight(184).Children(func() {
			sc := ui.Scroll(c).Fill().Scrollbars(false)
			state.trackProviderScroll(c, sc, o.Providers, scope.providerID, narrow, reduced)
			hasAbove := state.providerScroll.Y > 2
			hasBelow := state.providerScroll.MaxY > 2 && state.providerScroll.Y < state.providerScroll.MaxY-2
			if grad, ok := executionProviderMask(tok.Text.Primary, hasAbove, hasBelow, 180); ok {
				sc.MaskLinearGradient(grad)
			}
			sc.Children(func() {
				ui.Column(c).FillWidth().Padding(execProviderTopPadding, 0, 8, 0).AlignItems(ui.Center).Gap(execProviderGap).Children(func() {
					for _, p := range o.Providers {
						renderBtn(p.ID, p.Label, p.Badge, p.Icon, false, p.Disabled)
					}
				})
			})

			nudge := func(delta float32) {
				y := min(state.providerScroll.MaxY, max(0, state.providerScroll.Y+delta))
				state.scrollProvidersTo(0, y, reduced)
				c.Invalidate()
			}
			if railHovered && hasAbove {
				c.Key("exec-provider-nudge-up")
				executionProviderNudgeButton(c, tok, i18n.Text(c, "composerExecProviderScrollUp", nil), icons.ChevronUp()).
					Top(3).OnClick(func() { nudge(-execProviderNudge) })
			}
			if railHovered && hasBelow {
				c.Key("exec-provider-nudge-down")
				executionProviderNudgeButton(c, tok, i18n.Text(c, "composerExecProviderScrollDown", nil), icons.ChevronDown()).
					Bottom(3).OnClick(func() { nudge(execProviderNudge) })
			}
		})
	})
}

func executionProviderNudgeButton(c *ui.Context, tok theme.Tokens, label string, icon *ui.SVG) ui.Element {
	btn := ui.ButtonBase(c).Absolute().Start(9).Size(26, 14).Radius(theme.RadiusPill).
		Background(tok.Surface.Raised).Border(1, tok.Border.Control).
		AlignItems(ui.Center).Justify(ui.Center).
		Cursor(ui.CursorPointer).TabStop(false).KeepFocus().Label(label)
	tok.Shadow.Subtle.Apply(btn)
	if btn.Hovered() {
		btn.Background(tok.Surface.Hover)
	}
	oledControl(tok, btn, true, false)
	return btn.Children(func() {
		ui.Icon(c, icon).Size(10, 10).TextColor(tok.Text.Muted).AccessHidden(true)
	})
}

func (s *ExecutionState) scrollProvidersTo(x, y float32, instant bool) {
	scroll := &s.providerScroll
	if instant {
		if scroll.Scrolling() {
			// A pending glide overrides direct assignments. Preserve the rail
			// binding and measured extent when ending it.
			*scroll = ui.ScrollState{Handle: scroll.Handle, MaxX: scroll.MaxX, MaxY: scroll.MaxY}
		}
		scroll.X, scroll.Y = x, y
		return
	}
	s.providerScrollTarget = ui.Point{X: x, Y: y}
	scroll.ScrollTo(x, y, ui.Smooth)
}

func (s *ExecutionState) resetProviderScroll() {
	s.providerRailID = 0
	s.lastScrolledProvider = ""
	s.providerScroll = ui.ScrollState{Handle: s.providerScroll.Handle}
	s.providerScrollTarget = ui.Point{}
}

func (s *ExecutionState) trackProviderScroll(c *ui.Context, sc ui.Element, providers []ExecutionProvider, id string, narrow, reduced bool) {
	if sc.ID() != s.providerRailID {
		// A new scroll container needs a layout before it can reveal its selection.
		s.resetProviderScroll()
		s.providerRailID = sc.ID()
		c.Invalidate()
	}
	s.revealProvider(providers, id, sc.LayoutBounds(), narrow, reduced)
	sc.TrackScroll(&s.providerScroll)
}

func (s *ExecutionState) revealProvider(providers []ExecutionProvider, id string, bounds ui.Rect, narrow, reduced bool) {
	scroll := &s.providerScroll
	if reduced && scroll.Scrolling() {
		target := s.providerScrollTarget
		s.scrollProvidersTo(target.X, target.Y, true)
	}
	if id == s.lastScrolledProvider {
		return
	}
	for i := range providers {
		if providers[i].ID != id {
			continue
		}
		pos, limit, viewport := scroll.Y, scroll.MaxY, bounds.H
		start := float32(i)*execProviderStride + execProviderTopPadding
		if narrow {
			pos, limit, viewport = scroll.X, scroll.MaxX, bounds.W
			start = float32(i) * execProviderStride
		}
		end := start + execProviderButtonSize
		if viewport <= 0 || (limit <= 0 && end > viewport) {
			return
		}
		if limit <= 0 {
			break
		}
		if start >= pos && end <= pos+viewport {
			break
		}
		target := min(limit, end-viewport+14)
		if start < pos {
			target = max(0, start-14)
		}
		instant := reduced || s.lastScrolledProvider == ""
		if narrow {
			s.scrollProvidersTo(target, 0, instant)
		} else {
			s.scrollProvidersTo(0, target, instant)
		}
		break
	}
	s.lastScrolledProvider = id
}

func executionProviderMask(opaque ui.Color, hasStart, hasEnd bool, angle float32) (ui.LinearGradient, bool) {
	if !hasStart && !hasEnd {
		return ui.LinearGradient{}, false
	}
	stops := make([]ui.GradientStop, 0, 4)
	if hasStart {
		stops = append(stops,
			ui.GradientStop{Color: ui.Transparent, At: 0},
			ui.GradientStop{Color: opaque, At: 0.14},
		)
	} else {
		stops = append(stops, ui.GradientStop{Color: opaque, At: 0})
	}
	if hasEnd {
		stops = append(stops,
			ui.GradientStop{Color: opaque, At: 0.84},
			ui.GradientStop{Color: ui.Transparent, At: 1},
		)
	} else {
		stops = append(stops, ui.GradientStop{Color: opaque, At: 1})
	}
	return ui.LinearGradient{Angle: angle, Stops: stops}, true
}
