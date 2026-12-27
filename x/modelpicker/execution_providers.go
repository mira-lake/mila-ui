package modelpicker

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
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

func providerBadgeStyle(tok *theme.Tokens) style.Attr {
	return style.Of(style.Radius(tok.Radius.Small), style.Background(tok.Surface.Canvas), style.BorderColor(tok.Border.Subtle))
}

func providerActiveMarkStyle(tok *theme.Tokens) style.Attr {
	return style.Of(style.Radius(tok.Radius.Micro), style.Background(tok.Selection.Mark))
}

func execTooltipSurfaceStyle(tok *theme.Tokens) style.Attr {
	return tok.FloatingStyle()
}

func providerNudgeStyle(tok *theme.Tokens) style.Attr {
	return style.Of(style.Background(tok.Surface.Raised), style.BorderColor(tok.Border.Control), tok.Shadow.Subtle.Attr(), style.Hover(style.Background(tok.RestingSurface(tok.Surface.Hover))))
}

func renderExecutionProviderRail(
	eb *execBinding,
	providers []Provider,
	scope executionScope,
	narrow bool,
	selectProvider func(string),
	attachTypeToSearch func(ui.Element),
) {
	state := eb.state
	tokens := eb.gate.Tokens
	railBg := func() style.Color { tok := tokens.Get(); return tok.RestingSurface(tok.Surface.Inset) }

	focusProvider := state.focusNextProvider
	state.focusNextProvider = ""
	var focusedProvider string
	buttons := make(map[string]ui.Element)
	stepProvider := func(delta int) {
		if !eb.guard() {
			return
		}
		from := focusedProvider
		if from == "" {
			from = scope.ProviderID
		}
		next := stepExecutionProvider(scope, providers, from, delta)
		if next == "" {
			return
		}
		btn := buttons[next]
		if btn.Valid() {
			btn.Focus(ui.FocusOptions{FocusVisible: true})
		}
		state.focusNextProvider = next
		selectProvider(next)
		if btn.Valid() && !btn.Focused() {
			state.focusNextProvider = ""
			return
		}
		// A host may keep the current rail, leaving no rebuild to consume the request.
		eb.ctx.Post(func() {
			if btn.Valid() && state.changes == eb.mounted && state.focusNextProvider == next {
				state.focusNextProvider = ""
			}
		})
	}

	hostDisabled := eb.disabled()
	reduced := eb.reduced()
	rtl := eb.gate.RTL.Get()

	renderBtn := func(id, label, badge string, icon *ui.SVG, isFav, disabled bool) {
		active := scope.ProviderID == id
		effDisabled := hostDisabled || disabled

		// The rail card groups the provider glyph and its badge.
		btn := button.Button(label, button.Options{
			Style: button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			},
			Content: func() {
				ic := icon
				if ic == nil {
					ic = icons.Layers()
				}
				icSize := float32(17)
				icEl := ui.Icon(ic).AccessHidden(true)
				if badge != "" {
					icSize = 15
					icEl.Style(style.Margin(0, 3, 3, 0))
				}
				icEl.Style(style.Width(icSize), style.Height(icSize))

				// Optional 2-char corner badge (e.g. "GP", "GU") for multi-account providers.
				if badge != "" {
					ui.Box().
						Style(style.Position(style.Absolute), style.Bottom(1), style.InsetEnd(1), style.Padding(0, 3),
							style.Height(12), style.BorderWidth(1), style.Dynamic(func() style.Attr { return providerBadgeStyle(tokens.Get()) }),
							style.Align(style.Center), style.Justify(style.Center)).
						AccessHidden(true).
						Children(func() {
							ui.Text(badge).Style(style.FontSize(7.5), style.FontWeight(700), paintutil.PrimaryText(tokens), style.SingleLine(true)).AccessHidden(true)
						})
				}

				// Crisp blue active indicator bar (right edge in vertical rail, bottom edge in narrow bar).
				if active {
					mark := ui.Box().Style(style.Position(style.Absolute), style.Dynamic(func() style.Attr { return providerActiveMarkStyle(tokens.Get()) })).AccessHidden(true)
					if narrow {
						mark.Style(style.Bottom(0), style.InsetStart(7), style.Width(20), style.Height(2.5))
					} else {
						mark.Style(style.InsetEnd(0), style.Top(8), style.Width(2.5), style.Height(18))
					}
				}
			},
		}).Disabled(effDisabled).Style(style.Width(execProviderButtonSize), style.Height(execProviderButtonSize)).
			Style(style.Padding(0)).
			AccessSelected(active).
			Description(label)

		buttons[id] = btn
		btn.OnFocus(func(on bool) {
			if on {
				focusedProvider = id
			}
		})
		if focusProvider == id && scope.ProviderID == id && id != "" && !effDisabled {
			btn.AutoFocus(ui.FocusOptions{FocusVisible: true})
		}

		if label != "" {
			if !narrow {
				// A tip above a vertical rail button would cover its neighbor.
				side := ui.SideRight
				if rtl {
					side = ui.SideLeft
				}
				btn.TooltipPlacement(ui.Placement{Side: side, Align: style.Center, Offset: 6})
			}
			ui.TooltipBase(btn, label, func(tip ui.Element) {
				tip.Style(style.Dynamic(func() style.Attr { return execTooltipSurfaceStyle(tokens.Get()) }),
					style.MaxWidth(220), style.Padding(4, 9)).Children(func() {
					ui.Text(label).Style(paintutil.CaptionSize(tokens),
						style.FontWeight(500), paintutil.PrimaryText(tokens), style.SingleLine(true))
				})
			})
		}

		btn.Style(style.BorderWidth(0), style.BorderColor(style.Transparent), composerface.TokensStyle(tokens, func(tok *theme.Tokens) style.Attr {
			bg, ink := style.Transparent, tok.Text.Muted
			var hover style.Attr
			if active {
				bg, ink = tok.Selection.Surface, tok.Text.Primary
				if isFav {
					ink = tok.Accent.Amber.Mark
				}
			} else {
				if isFav {
					ink = tok.Accent.Amber.Text
				}
				if !effDisabled {
					hover = style.Of(style.Hover(style.Background(tok.RestingSurface(tok.Surface.Hover)), style.TextColor(tok.Text.Primary)), style.Pressed(style.Background(tok.RestingSurface(tok.Surface.Pressed))))
				}
			}
			return style.Of(style.Radius(tok.Radius.Control), style.Background(bg), style.TextColor(ink), hover)
		}))
		theme.BindCompactControl(btn, tokens, false, active)
		if effDisabled {
			btn.Style(ui.LiveOpacity(0.4))
		} else {
			btn.Style(style.Cursor(style.CursorPointer))
			pid := id
			provBlocked := mount.GuardTargetRelease(btn, func() func() bool {
				return func() bool {
					if !eb.guard() {
						return false
					}
					if pid == ProviderFavorites {
						return true
					}
					provs := readers.UntrackValue(func() []Provider { return eb.providers() })
					p, ok := findExecutionProvider(provs, pid)
					return ok && !p.Disabled
				}
			})
			btn.OnClick(func() {
				if !provBlocked() {
					selectProvider(pid)
				}
			})
		}
	}

	if narrow {
		angle := float32(90)
		if rtl {
			angle = 270
		}
		bar := ui.Row().Style(style.Width(style.Fill), style.Height(44), style.Padding(0, 6), style.Gap(execProviderGap), style.Align(style.Center), style.Background(railBg))
		attachTypeToSearch(bar)
		if !hostDisabled {
			bar.OnShortcut(0, ui.KeyRight, func() {
				if eb.gate.RTL.Peek() {
					stepProvider(-1)
				} else {
					stepProvider(1)
				}
			}).OnShortcut(0, ui.KeyLeft, func() {
				if eb.gate.RTL.Peek() {
					stepProvider(1)
				} else {
					stepProvider(-1)
				}
			})
		}
		bar.Children(func() {
			if scope.ShowFavorites {
				renderBtn(ProviderFavorites, i18n.Text("composerExecFavorites", nil), "", icons.Star(), true, false)
				divider.Divider(divider.Options{Orientation: ui.Vertical, Decorative: true, Length: 20})
			}
			sc := ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Grow(1), style.MinWidth(0)).Scrollbars(false)
			state.trackProviderScroll(sc, providers, scope.ProviderID, narrow, reduced)
			ui.Effect(func() {
				pos, lim := state.providerScroll.X(), state.providerScroll.MaxX()
				paintutil.ScrollEdgeMask(sc, tokens.Get().Text.Primary, pos, lim, .14, .84, angle)
			})
			sc.Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(execProviderGap)).Children(func() {
					for _, p := range providers {
						renderBtn(p.ID, p.Label, p.Badge, p.Icon, false, p.Disabled)
					}
				})
			})
		})
		return
	}

	railCol := ui.Column().Style(style.Width(execProviderRailWidth), style.NoShrink(true), style.Background(railBg), style.Align(style.Center))
	attachTypeToSearch(railCol)
	if !hostDisabled {
		railCol.OnShortcut(0, ui.KeyDown, func() { stepProvider(1) }).
			OnShortcut(0, ui.KeyUp, func() { stepProvider(-1) })
	}
	railHovered := ui.NewSignal(false)
	railCol.OnHover(railHovered.Set)
	railCol.Children(func() {
		if scope.ShowFavorites {
			ui.Row().Style(style.Width(style.Fill), style.Height(execModelHeaderHeight), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				renderBtn(ProviderFavorites, i18n.Text("composerExecFavorites", nil), "", icons.Star(), true, false)
			})
			divider.Divider(divider.Options{Decorative: true})
		}

		// An overflowing rail reserves a lane at each end for its scroll nudges,
		// so a hover chevron never lands on a provider icon. Measure overflow
		// against the wrapper's outer height so reserving the lane cannot
		// oscillate, and wait one layout pass after any lane change before
		// scrolling the active provider into view.
		contentH := execProviderTopPadding + 8
		if n := len(providers); n > 0 {
			contentH += float32(n)*execProviderButtonSize + float32(n-1)*execProviderGap
		}
		minHeight := float32(184)
		if !eb.hasModels {
			minHeight = min(minHeight, contentH)
		}
		wrap := ui.Box().Key("exec-provider-scroll-wrap").Style(style.Width(style.Fill), style.Basis(0), style.Grow(1), style.MinHeight(minHeight))
		wrap.Style(style.Dynamic(func() style.Attr {
			h := wrap.Size().Get().Height
			if h <= 0 {
				h = execModelListMaxHeight
			}
			if contentH > h+2 {
				return style.Padding(execProviderNudgeLane, 0)
			}
			return style.Padding(0)
		})).Children(func() {
			sc := ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Scroll)).Scrollbars(false)
			state.trackProviderScroll(sc, providers, scope.ProviderID, narrow, reduced)
			ui.Effect(func() {
				pos, lim := state.providerScroll.Y(), state.providerScroll.MaxY()
				paintutil.ScrollEdgeMask(sc, tokens.Get().Text.Primary, pos, lim, .14, .84, 180)
			})
			sc.Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Padding(execProviderTopPadding, 0, 8, 0), style.Align(style.Center), style.Gap(execProviderGap)).Children(func() {
					for _, p := range providers {
						renderBtn(p.ID, p.Label, p.Badge, p.Icon, false, p.Disabled)
					}
				})
			})

			nudge := func(delta float32) {
				y := min(state.providerScroll.MaxY(), max(0, state.providerScroll.Y()+delta))
				state.scrollProvidersTo(0, y, reduced)
			}
			showArrows := ui.NewMemo(func() bool { return !eb.disabled() && (railHovered.Get() || railCol.FocusWithin()) })
			ui.Show(func() bool { return showArrows.Get() && state.providerScroll.Y() > 2 }, func() {
				upBtn := executionProviderNudgeButton(tokens, i18n.Text("composerExecProviderScrollUp", nil), icons.ChevronUp()).
					Style(style.Top(3))
				mount.BindGuardedClick(upBtn, func() bool { return eb.guard() }, func() { nudge(-execProviderNudge) })
			})
			ui.Show(func() bool { return showArrows.Get() && state.providerScroll.Y() < state.providerScroll.MaxY()-2 }, func() {
				downBtn := executionProviderNudgeButton(tokens, i18n.Text("composerExecProviderScrollDown", nil), icons.ChevronDown()).
					Style(style.Bottom(3))
				mount.BindGuardedClick(downBtn, func() bool { return eb.guard() }, func() { nudge(execProviderNudge) })
			})
		})
	})
}

const execProviderNudgeLane float32 = 18

func executionProviderNudgeButton(tokens ui.Reader[*theme.Tokens], label string, icon *ui.SVG) ui.Element {
	// The scroll nudge floats over the rail without moving keyboard focus.
	btn := ui.ButtonBase().
		Style(style.Position(style.Absolute), style.InsetStart(9), style.Width(26), style.Height(14),
			style.Radius(theme.RadiusPill), style.BorderWidth(1),
			style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).
		TabStop(false).
		KeepFocus().
		Label(label)
	btn.Style(style.Dynamic(func() style.Attr { return providerNudgeStyle(tokens.Get()) }))
	theme.BindCompactControl(btn, tokens, true, false)
	return btn.Children(func() {
		ui.Icon(icon).Style(style.Width(10), style.Height(10), paintutil.MutedText(tokens)).AccessHidden(true)
	})
}

func (s *State) scrollProvidersTo(x, y float32, instant bool) {
	scroll := s.providerScroll
	if instant {
		scroll.ScrollTo(x, y)
		return
	}
	s.providerScrollTarget = ui.Point{X: x, Y: y}
	scroll.ScrollTo(x, y, ui.Smooth)
}

func (s *State) resetProviderScroll() {
	s.lastScrolledProvider = ""
	s.lastScrolledNarrow = false
	if s.providerScroll != nil {
		s.providerScroll.ScrollTo(0, 0)
	}
	s.providerScrollTarget = ui.Point{}
}

func (s *State) trackProviderScroll(sc ui.Element, providers []Provider, id string, narrow, reduced bool) {
	if s.providerScroll == nil {
		s.providerScroll = ui.NewScrollState()
	}
	scroll := s.providerScroll
	sc.TrackScroll(scroll)
	if reduced && ui.Untrack(scroll.Scrolling) {
		target := s.providerScrollTarget
		s.scrollProvidersTo(target.X, target.Y, true)
	}
	type providerScrollSnap struct {
		wBits, hBits, maxXBits, maxYBits uint32
	}
	var (
		hasPrev bool
		prev    providerScrollSnap
	)
	readers.WatchAny(func() any {
		size := sc.Size().Get()
		return providerScrollSnap{
			wBits:    composerface.NormFloat32(size.Width),
			hBits:    composerface.NormFloat32(size.Height),
			maxXBits: composerface.NormFloat32(scroll.MaxX()),
			maxYBits: composerface.NormFloat32(scroll.MaxY()),
		}
	}, func(nextRaw, _ any) {
		v := nextRaw.(providerScrollSnap)
		hadPrev := hasPrev
		prevSnap := prev
		prev = v
		hasPrev = true
		if v.wBits == 0 || v.hBits == 0 || (v.wBits&(1<<31)) != 0 || (v.hBits&(1<<31)) != 0 {
			return
		}
		if s.lastScrolledProvider == id && (s.lastScrolledNarrow != narrow || (hadPrev && prevSnap.wBits != 0 && (prevSnap.wBits&(1<<31)) == 0 && prevSnap != v)) {
			s.lastScrolledProvider = ""
		}
		s.revealProvider(providers, id, sc.LayoutBounds(), narrow, reduced)
	})
}

func (s *State) revealProvider(providers []Provider, id string, bounds ui.Rect, narrow, reduced bool) {
	scroll := s.providerScroll
	if reduced && scroll.Scrolling() {
		target := s.providerScrollTarget
		s.scrollProvidersTo(target.X, target.Y, true)
	}
	if id == s.lastScrolledProvider && s.lastScrolledNarrow == narrow && s.lastScrolledIndex < len(providers) && providers[s.lastScrolledIndex].ID == id {
		return
	}
	for i := range providers {
		if providers[i].ID != id {
			continue
		}
		s.lastScrolledIndex = i
		pos, limit, viewport := scroll.Y(), scroll.MaxY(), bounds.H
		start := float32(i)*execProviderStride + execProviderTopPadding
		if narrow {
			pos, limit, viewport = scroll.X(), scroll.MaxX(), bounds.W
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
	s.lastScrolledNarrow = narrow
}
