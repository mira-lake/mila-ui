package composer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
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
	tok := theme.TokensOf(c)
	railBg := tok.Surface.Inset

	focusProvider := state.focusNextProvider
	state.focusNextProvider = ""
	var focusedProvider string
	stepProvider := func(delta int) {
		from := focusedProvider
		if from == "" {
			from = scope.ProviderID
		}
		next := stepExecutionProvider(scope, o.Providers, from, delta)
		if o.Disabled || next == "" {
			return
		}
		state.focusNextProvider = next
		selectProvider(next)
	}

	reduced := motion.Reduced(c, o.ReduceMotion)

	renderBtn := func(id, label, badge string, icon *ui.SVG, isFav, disabled bool) {
		active := scope.ProviderID == id
		effDisabled := o.Disabled || disabled
		c.Key("provider-" + keyPart(id))

		// The rail card groups the provider glyph and its badge.
		btn := button.Button(c, label, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				Disabled:     effDisabled,
				ReduceMotion: o.ReduceMotion,
			},
			Content: func() {
				ic := icon
				if ic == nil {
					ic = icons.Layers()
				}
				icSize := float32(17)
				icEl := ui.Icon(c, ic).AccessHidden(true)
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
			},
		}).Size(execProviderButtonSize, execProviderButtonSize).
			Padding(0).
			Radius(tok.Radius.Control).
			AccessSelected(active).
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

		bg := ui.Transparent
		switch {
		case active:
			bg = tok.Selection.Surface
		case !effDisabled && btn.Pressed():
			bg = tok.Surface.Pressed
		case !effDisabled && (btn.Hovered() || btn.Focused()):
			bg = tok.Surface.Hover
		}
		btn.Background(bg).Border(0, ui.Transparent)
		oledControl(tok, btn, false, active)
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
		btn.TextColor(iconColor)
		if effDisabled {
			btn.Opacity(0.4)
		} else {
			btn.Cursor(ui.CursorPointer)
			pid := id
			btn.OnClick(func() { selectProvider(pid) })
		}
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
			if scope.ShowFavorites {
				renderBtn(ExecutionProviderFavorites, i18n.Text(c, "composerExecFavorites", nil), "", icons.Star(), true, false)
				divider.Divider(c, divider.Options{Orientation: ui.Vertical, Decorative: true, Length: 20})
			}
			sc := ui.ScrollHorizontal(c).Grow(1).MinWidth(0).Scrollbars(false)
			state.trackProviderScroll(c, sc, o.Providers, scope.ProviderID, narrow, reduced, false)
			hasPrev := state.providerScroll.X > 2
			hasNext := state.providerScroll.MaxX > 2 && state.providerScroll.X < state.providerScroll.MaxX-2
			if hasPrev || hasNext {
				sc.MaskLinearGradient(scrollEdgeGradient(tok.Text.Primary, hasPrev, hasNext, 0.14, 0.84, angle))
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
		if scope.ShowFavorites {
			ui.Row(c).FillWidth().Height(execModelHeaderHeight).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				renderBtn(ExecutionProviderFavorites, i18n.Text(c, "composerExecFavorites", nil), "", icons.Star(), true, false)
			})
			divider.Divider(c, divider.Options{Decorative: true})
		}

		// An overflowing rail reserves a lane at each end for its scroll nudges,
		// so a hover chevron never lands on a provider icon. Measure overflow
		// against the wrapper's outer height so reserving the lane cannot
		// oscillate, and wait one layout pass after any lane change before
		// scrolling the active provider into view.
		contentH := execProviderTopPadding + 8
		if n := len(o.Providers); n > 0 {
			contentH += float32(n)*execProviderButtonSize + float32(n-1)*execProviderGap
		}
		c.Key("exec-provider-scroll-wrap")
		wrap := ui.Box(c).FillWidth().Basis(0).Grow(1).MinHeight(184)
		wrapH := wrap.LayoutBounds().H
		overflow := state.providerScroll.MaxY > 2
		if wrapH > 0 {
			overflow = contentH > wrapH+2
		}
		lane := float32(0)
		if overflow {
			lane = execProviderNudgeLane
		}
		prevLane := ui.Local(wrap, "nudge-lane", func() float32 { return 0 })
		laneChanged := lane != *prevLane
		if laneChanged {
			*prevLane = lane
			state.lastScrolledProvider = ""
			c.Invalidate()
		}
		wrap.Padding(lane, 0, lane, 0).Children(func() {
			sc := ui.Scroll(c).Fill().Scrollbars(false)
			state.trackProviderScroll(c, sc, o.Providers, scope.ProviderID, narrow, reduced, laneChanged)
			hasAbove := state.providerScroll.Y > 2
			hasBelow := state.providerScroll.MaxY > 2 && state.providerScroll.Y < state.providerScroll.MaxY-2
			if hasAbove || hasBelow {
				sc.MaskLinearGradient(scrollEdgeGradient(tok.Text.Primary, hasAbove, hasBelow, 0.14, 0.84, 180))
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

const execProviderNudgeLane float32 = 18

func executionProviderNudgeButton(c *ui.Context, tok theme.Tokens, label string, icon *ui.SVG) ui.Element {
	// The scroll nudge floats over the rail without moving keyboard focus.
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

func (s *ExecutionState) trackProviderScroll(c *ui.Context, sc ui.Element, providers []ExecutionProvider, id string, narrow, reduced, deferReveal bool) {
	if sc.ID() != s.providerRailID {
		// A new scroll container needs a layout before it can reveal its selection.
		s.resetProviderScroll()
		s.providerRailID = sc.ID()
		c.Invalidate()
	}
	if !deferReveal {
		s.revealProvider(providers, id, sc.LayoutBounds(), narrow, reduced)
	}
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
