package notification

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func notificationIcon(tone Tone) *ui.SVG {
	switch tone {
	case Info:
		return icons.Info()
	case Success:
		return icons.CircleCheck()
	case Warning:
		return icons.TriangleAlert()
	case Error:
		return icons.CircleX()
	default:
		return nil
	}
}

func notificationTone(status *theme.StatusTokens, tone Tone) theme.Tone {
	switch tone {
	case Info:
		return status.Info
	case Success:
		return status.Success
	case Warning:
		return status.Warning
	case Error:
		return status.Danger
	default:
		return status.Neutral
	}
}

type cardFace struct {
	depth       int
	tucked      bool
	collapsible bool
	reduced     bool
	peekSpace   float32
	bottom      bool
}

const (
	cardContentGap  = 3
	cardActionGap   = theme.SpaceInline
	cardActionSpace = theme.ControlHeightSmall + cardContentGap + cardActionGap
)

func notificationCard(c *ui.Context, vp *viewportController, st *State, parts ui.ToastParts, clock *notificationClock, card mountedCard) ui.Element {
	cardSeq, actionSpace, holdSpace := card.seq, card.actionSpace, card.holdSpace
	root := parts.Root
	tokens := vp.tokens
	vp.trackHold(card)

	// The viewport publishes token snapshots by pointer.
	var lastPalette *theme.Tokens
	readFace := func() cardFace {
		collapsible := vp.stack == StackCollapsible
		bottom := vp.placement == BottomEnd
		reduced := vp.reduced.Get()
		depth, count := vp.cardDepthAndCount(cardSeq)
		expanded := vp.expanded.Get()
		tucked := collapsible && !expanded && depth > 0
		peekSpace := float32(0)
		if collapsible && !expanded && count > 1 {
			peekSpace = float32(count-1) * collapsiblePeekStep
		}
		return cardFace{
			depth:       depth,
			tucked:      tucked,
			collapsible: collapsible,
			reduced:     reduced,
			peekSpace:   peekSpace,
			bottom:      bottom,
		}
	}

	readNotice := func() Notice {
		if clock != nil {
			return *clock.noticeSig.Get()
		}
		return Notice{
			ID:          parts.ID,
			Title:       parts.Title,
			Description: parts.Description,
			Action:      parts.Action,
			Tone:        Plain,
			Duration:    -1,
		}
	}

	tucked := func() bool {
		if vp.stack != StackCollapsible || vp.expanded.Get() {
			return false
		}
		depth, _ := vp.cardDepthAndCount(cardSeq)
		return depth > 0
	}
	hasProgress := func() bool {
		if clock == nil {
			return false
		}
		// A same-ID update can give a persistent notification a deadline.
		notice := *clock.noticeSig.Get()
		return notice.ShowProgress && clock.active && clock.life > 0 && !tucked()
	}

	// Reserve the action row in the bottom inset until the button fits.
	// Fade it in as the last gap opens, keeping its hit area at full size.
	actionOpacity := func() float32 {
		if actionSpace == nil {
			return 1
		}
		return max(0, 1-(cardActionSpace-actionSpace.Get())/cardActionGap)
	}
	showAction := func() bool {
		return readNotice().Action != "" && actionOpacity() > 0
	}

	// Keep card hover connected to the viewport hover counter without clobbering
	// native ToastViewportBase v.OnHover.
	root.OnHover(func(in bool) {
		vp.setCardHover(cardSeq, in)
	})

	nativeDismissed := false
	dismissNative := func() bool {
		if nativeDismissed {
			return false
		}
		nativeDismissed = true
		vp.forgetSeq(parts.ID)
		vp.removeCard(cardSeq, false)
		parts.Dismiss()
		return true
	}

	if clock != nil {
		root.Label(func() string {
			return clock.noticeSig.Get().Title
		})
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEscape && k.Mods == 0 {
			if mount.RepeatEscape(k) {
				return true
			}
			if clock == nil {
				vp.markKeyboardClose()
				dismissNative()
			} else if clock.active && clock.cardSeq == cardSeq {
				parts.Dismiss()
			}
			return true
		}
		return false
	})

	root.MaterialFunc(func() ui.Material {
		tok := tokens.Get()
		face := readFace()
		return notificationSurfaceMaterial(tok, face)
	})

	root.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		face := readFace()
		vp.setCardHasExit(cardSeq, !face.reduced)
		interpolateMaterial := lastPalette == nil || lastPalette == tok
		lastPalette = tok

		surfaceAttr := notificationSurfaceStyle(tok, face)

		base := s.Of(
			s.Direction(s.Vertical),
			s.Width(s.Fill),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Padding(14, 16, 0, 16),
			s.Gap(0),
			s.Overflow(s.Clip),
			surfaceAttr,
		)

		if face.collapsible {
			originY := float32(1)
			enterY, exitY := float32(-12), float32(-8)
			if face.bottom {
				originY = 0
				enterY, exitY = 12, 8
			}
			scale := float32(1)
			if face.tucked {
				scale = max(float32(0.85), 1-collapsibleScaleStep*float32(face.depth))
			}

			var posAttr s.Attr
			if face.tucked {
				offset := float32(face.depth) * collapsiblePeekStep
				if face.bottom {
					posAttr = s.Of(
						s.Position(s.Absolute),
						s.Width(s.Auto),
						s.Left(scrollShadowPadding),
						s.Right(scrollShadowPadding),
						s.MinHeight(0),
						s.Top(scrollShadowPadding+face.peekSpace-offset),
						s.Bottom(scrollShadowPadding+offset),
					)
				} else {
					posAttr = s.Of(
						s.Position(s.Absolute),
						s.Width(s.Auto),
						s.Left(scrollShadowPadding),
						s.Right(scrollShadowPadding),
						s.MinHeight(0),
						s.Top(scrollShadowPadding+offset),
						s.Bottom(scrollShadowPadding+face.peekSpace-offset),
					)
				}
			}

			var animAttr s.Attr
			if !face.reduced {
				reflow := !vp.movingLayout()
				animAttr = s.Of(
					ui.Animate(&ui.Transition{
						Position:     reflow,
						Height:       reflow,
						Pose:         true,
						Opacity:      true,
						Colors:       interpolateMaterial,
						Shadow:       interpolateMaterial,
						Animation:    collapsibleStackSpring,
						ExitDuration: theme.DurationNormal,
						ExitEase:     ui.EaseIn,
					}),
					s.Enter(s.Y(enterY), s.Opacity(1), s.Scale(0.97)),
					s.Exit(s.Y(exitY), s.Opacity(0), s.Scale(0.95)),
				)
			}

			return s.Of(
				base,
				s.ZIndex(10-face.depth),
				s.Origin(0.5, originY),
				s.Scale(scale),
				posAttr,
				animAttr,
			)
		}

		// Expanded stack presentation.
		enterY, exitY := float32(-8), float32(-6)
		if face.bottom {
			enterY, exitY = 8, 6
		}
		var animAttr s.Attr
		if !face.reduced {
			reflow := !vp.movingLayout()
			animAttr = s.Of(
				ui.Animate(&ui.Transition{
					Position:     reflow,
					Pose:         true,
					Opacity:      true,
					Animation:    ui.Animation{Duration: theme.DurationNormal, Ease: overlay.EnterEase},
					ExitDuration: overlay.ExitDuration,
					ExitEase:     ui.EaseIn,
				}),
				s.Enter(s.Y(enterY), s.Scale(0.97), s.Opacity(0)),
				s.Exit(s.Y(exitY), s.Scale(0.97), s.Opacity(0)),
			)
		}
		return s.Of(base, animAttr)
	}), s.PaddingBottom(func() float32 {
		padding := float32(14)
		if hasProgress() {
			padding = 16
		}
		if actionSpace != nil {
			padding += actionSpace.Get()
			if showAction() {
				padding -= cardActionSpace
			}
		}
		return padding
	}), holdMarginAttr(vp, cardSeq, holdSpace))

	const closeSize, closeGap = float32(24), float32(8)

	var actionBtn, closeBtn ui.Element

	// Keep presses on card chrome, padding, and non-action copy from moving
	// focus out of an active host input while leaving ActionButton unchanged.
	ui.Box().KeepFocus().AccessHidden(true).Style(s.Position(s.Absolute), s.Insets(0))

	row := ui.Row().
		PassThrough(true).
		IgnoreInput(tucked).
		AccessHidden(tucked).
		Style(s.Dynamic(func() s.Attr {
			face := readFace()
			dir := s.Horizontal
			gap := float32(12)
			if vp.compact.Get() {
				dir = s.Vertical
				gap = 6
			}
			opacity := float32(1)
			dur := theme.DurationFast
			if face.collapsible && face.tucked {
				opacity = 0
				dur = theme.DurationPress
			}
			var animAttr s.Attr
			if face.collapsible && !face.reduced {
				animAttr = ui.Animate(&ui.Transition{
					Opacity:   true,
					Animation: ui.Animation{Duration: dur, Ease: ui.EaseOut},
				})
			}
			return s.Of(
				s.Direction(dir),
				s.Width(s.Fill),
				s.MinWidth(0),
				s.NoShrink(true),
				s.Gap(gap),
				s.Align(s.Start),
				s.Opacity(opacity),
				animAttr,
			)
		}))

	row.Children(func() {
		// Leading semantic icon plinth (hidden for Plain).
		iconWell := ui.Box().
			KeepFocus().
			AccessHidden(true).
			Hidden(func() bool {
				icon := notificationIcon(readNotice().Tone)
				return icon == nil
			}).
			Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				toneColors := notificationTone(&tok.Status, readNotice().Tone)
				return s.Of(
					s.Size(26, 26),
					s.NoShrink(true),
					s.Align(s.Center),
					s.Justify(s.Center),
					tok.ToneSurfaceStyle(toneColors, false),
					s.Radius(tok.Radius.Control),
				)
			}))
		iconWell.Children(func() {
			ui.Icon(func() *ui.SVG {
				return notificationIcon(readNotice().Tone)
			}).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				toneColors := notificationTone(&tok.Status, readNotice().Tone)
				return s.Of(
					s.Size(15, 15),
					s.TextColor(toneColors.Mark),
				)
			}))
		})

		// Compact spacer when plain tone is rendered in a narrow card so text
		// starts cleanly below the absolute close control.
		ui.Box().
			KeepFocus().
			AccessHidden(true).
			Hidden(func() bool {
				if !vp.compact.Get() {
					return true
				}
				icon := notificationIcon(readNotice().Tone)
				return icon != nil
			}).
			Style(s.Height(closeSize), s.NoShrink(true))

		content := ui.Column().PassThrough(true).Style(s.Dynamic(func() s.Attr {
			if vp.compact.Get() {
				return s.Of(s.Grow(1), s.MinWidth(0), s.Gap(cardContentGap), s.Width(s.Fill))
			}
			return s.Of(s.Grow(1), s.MinWidth(0), s.Gap(cardContentGap))
		}))
		content.Children(func() {
			// Reserve the close button's column for the title only. The close
			// button stays after the action in native keyboard order.
			heading := ui.Row().KeepFocus().Style(s.Dynamic(func() s.Attr {
				icon := notificationIcon(readNotice().Tone)
				titleMinH := closeSize
				if icon != nil {
					titleMinH = 26
				}
				if vp.compact.Get() {
					return s.Of(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center))
				}
				return s.Of(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Align(s.Center),
					s.MinHeight(titleMinH),
					s.MarginEnd(closeSize+closeGap),
				)
			}))
			heading.Children(func() {
				ui.Text(func() string { return readNotice().Title }).Style(
					s.MinWidth(0),
					paintutil.PrimaryBody(tokens),
					s.FontWeight(s.Semibold),
					s.LineHeight(1.35),
				)
			})

			ui.Text(func() string { return readNotice().Description }).
				KeepFocus().
				Hidden(func() bool { return readNotice().Description == "" }).
				Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					paintutil.SecondaryLabel(tokens),
					s.LineHeight(1.5),
				)

			if clock != nil || parts.Action != "" {
				b := parts.ActionButton()
				b.OnKey(mount.RepeatActivation)
				if clock != nil {
					bindManagedNoticeButton(c, vp, b, clock, cardSeq, func() {
						fn := clockNoticePeek(clock).OnAction
						parts.Dismiss()
						if fn != nil {
							fn()
						}
					})
					b.Hidden(func() bool { return !showAction() })
				} else {
					b.OnClick(func() {
						if dismissNative() && parts.OnAction != nil {
							parts.OnAction()
						}
					})
				}
				button.StyleButton(b, button.Style{
					Size: button.Small,
				})
				b.Style(
					s.AlignSelf(s.Start),
					s.Margin(cardActionGap, 0, 0, 0),
					s.MaxWidth(s.Percent(100)),
					s.MinWidth(0),
					s.Height(theme.ControlHeightSmall),
					s.Padding(0, 11),
					paintutil.ControlRadius(tokens),
					paintutil.LabelSize(tokens),
					s.FontWeight(s.Medium),
				)
				if actionSpace != nil {
					b.Style(ui.LiveOpacity(actionOpacity))
				}
				b.Label(func() string { return readNotice().Action })
				cut := b.Truncated()
				b.Tooltip(func() string {
					if cut.Get() {
						return readNotice().Action
					}
					return ""
				})
				b.Children(func() {
					ui.Text(func() string { return readNotice().Action }).Style(
						s.SingleLine(true),
						s.MinWidth(0),
						s.Shrink(1),
						s.Ellipsis("\u2026"),
					)
				})
				actionBtn = b
			}
		})

		cb := parts.CloseButton().KeepFocus()
		cb.OnKey(mount.RepeatActivation)
		if clock != nil {
			bindManagedNoticeButton(c, vp, cb, clock, cardSeq, parts.Dismiss)
		} else {
			cb.OnClick(func() {
				dismissNative()
			})
		}
		button.StyleButton(cb, button.Style{
			Variant:  button.Quiet,
			Size:     button.Small,
			IconOnly: true,
		})
		cb.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			icon := notificationIcon(readNotice().Tone)
			closeTop := float32(0)
			if icon != nil {
				closeTop = 1
			}
			return s.Of(
				s.Width(closeSize),
				s.Height(closeSize),
				s.Radius(tok.Radius.Control),
				s.Position(s.Absolute),
				s.Top(closeTop),
				s.InsetEnd(0),
				s.TextColor(tok.Text.Muted),
				s.Hover(s.TextColor(tok.Action.OnGhost)),
				s.Pressed(s.TextColor(tok.Action.OnGhost)),
				s.Focused(s.TextColor(tok.Action.OnGhost)),
			)
		}))
		cb.Label(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "notificationClose", nil)
		})
		button.RenderContent(cb, "", button.Options{
			Icon:  icons.X,
			Style: button.Style{IconOnly: true, Size: button.Small},
		})
		closeBtn = cb
	})

	if clock != nil {
		clock.cardSeq = cardSeq
		clock.closeEl = closeBtn
		if actionSpace == nil {
			clock.actionEl = actionBtn
		} else {
			vp.trackAction(card, clock)
			// A handoff from another notice must use Close while the new
			// action is still hidden, even though its element is mounted.
			readers.WatchBool(showAction, func(visible, _ bool) {
				if !clock.active || clock.cardSeq != cardSeq {
					return
				}
				clock.actionEl = ui.Element{}
				if visible {
					clock.actionEl = actionBtn
				}
			})
		}
		ui.OnCleanup(func() {
			if clock.cardSeq == cardSeq {
				clock.clearCardHandles()
			}
		})

		readers.WatchUint64(func() uint64 {
			var bits uint64
			if actionBtn.Valid() {
				if actionBtn.Focused() {
					bits |= 1 << 0
				}
				if actionBtn.FocusVisible() {
					bits |= 1 << 1
				}
			}
			if closeBtn.Valid() {
				if closeBtn.Focused() {
					bits |= 1 << 2
				}
				if closeBtn.FocusVisible() {
					bits |= 1 << 3
				}
			}
			return bits
		}, func(next, _ uint64) {
			if !clock.active || clock.cardSeq != cardSeq {
				return
			}
			clock.actionFocused = next&(1<<0) != 0
			clock.closeFocused = next&(1<<2) != 0
			if st != nil && next&((1<<1)|(1<<3)) != 0 {
				st.keyboardFocusedID = clock.id
			}
			if st != nil {
				st.syncTimers()
			}
		})

		bar := ui.Box().
			Hidden(func() bool { return !hasProgress() }).
			IgnoreInput(true).
			AccessHidden(true).
			Style(
				s.Position(s.Absolute),
				s.Left(0),
				s.Right(0),
				s.Bottom(0),
				s.Height(2.5),
			)
		attachNotificationCountdown(c, bar, clock, cardSeq, tokens, vp.reduced, vp.rtl, vp.availability)
	}

	return root
}

func bindManagedNoticeButton(c *ui.Context, vp *viewportController, btn ui.Element, clock *notificationClock, cardSeq uint64, onActivate func()) {
	var (
		pointerGen       uint64
		pointerSeq       uint64
		pointerReleasing bool
		spaceGen         uint64
		spaceSeq         uint64
		spaceReleasing   bool
	)
	btn.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 && ev.Kind != ui.PointerCancel {
			return
		}
		if (ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel) && vp.pressed == btn {
			vp.pressed = ui.Element{}
		}
		switch ev.Kind {
		case ui.PointerPress:
			vp.pressed = btn
			pointerGen = clock.gen
			pointerReleasing = false
			pointerSeq++
		case ui.PointerCancel:
			pointerGen = 0
			pointerReleasing = false
			pointerSeq++
		case ui.PointerRelease:
			if pointerGen == 0 {
				return
			}
			pointerReleasing = true
			pointerSeq++
			seq := pointerSeq
			c.Post(func() {
				if pointerSeq == seq {
					pointerGen = 0
					pointerReleasing = false
				}
			})
		}
	})
	mount.ObserveInput(btn, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputKeyDown:
			if !ev.Repeat && ev.Key == ui.KeySpace {
				spaceGen = clock.gen
				spaceReleasing = false
				spaceSeq++
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace && spaceGen != 0 {
				spaceReleasing = true
				spaceSeq++
				seq := spaceSeq
				c.Post(func() {
					if spaceSeq == seq {
						spaceGen = 0
						spaceReleasing = false
					}
				})
			}
		}
	})
	readers.WatchBool(btn.Focused, func(focused, _ bool) {
		if !focused {
			spaceGen = 0
			spaceReleasing = false
			spaceSeq++
		}
	})
	btn.OnClick(func() {
		var gen uint64
		switch {
		case spaceReleasing:
			gen = spaceGen
			spaceGen = 0
			spaceReleasing = false
			spaceSeq++
		case pointerReleasing:
			gen = pointerGen
			pointerGen = 0
			pointerReleasing = false
			pointerSeq++
		}
		if vp.unmounted || !clock.active || clock.cardSeq != cardSeq || (gen != 0 && gen != clock.gen) {
			return
		}
		onActivate()
	})
}

func holdMarginAttr(vp *viewportController, cardSeq uint64, holdSpace *ui.Animated) s.Attr {
	if holdSpace == nil {
		return s.Attr{}
	}
	readMargin := func() float32 {
		if vp.stack == StackCollapsible && !vp.expanded.Get() {
			depth, _ := vp.cardDepthAndCount(cardSeq)
			if depth > 0 {
				return 0
			}
		}
		return max(0, holdSpace.Get())
	}
	if vp.placement == BottomEnd {
		return s.MarginBottom(readMargin)
	}
	return s.MarginTop(readMargin)
}

func notificationSurfaceStyle(tok *theme.Tokens, face cardFace) s.Attr {
	return themerecipe.StackPanelSurface(tok, face.tucked, face.depth)
}

func notificationSurfaceMaterial(tok *theme.Tokens, face cardFace) ui.Material {
	if face.tucked {
		surface := tok.Surface.Base
		if face.depth > 1 {
			surface = tok.Surface.Inset
		}
		surface = theme.WithAlpha8(surface, tok.Surface.Overlay.A)
		return tok.FloatingMaterialFor(surface)
	}
	return tok.FloatingMaterial()
}

func attachNotificationCountdown(c *ui.Context, bar ui.Element, clock *notificationClock, cardSeq uint64, tokens ui.Reader[*theme.Tokens], reduced, rtl ui.Reader[bool], availability *overlay.AvailabilityGate) {
	pace := motion.PaceOf(motion.CadenceAmbient)
	var cancelRepaint func()
	var dueAt time.Time
	alive := true

	stop := func() {
		if cancelRepaint != nil {
			cancelRepaint()
			cancelRepaint = nil
			dueAt = time.Time{}
		}
	}
	repaint := func() {
		if alive && bar.Valid() {
			bar.Repaint()
		}
	}
	clock.barSeq = cardSeq
	clock.barStop = stop
	clock.barRepaint = repaint

	ui.OnCleanup(func() {
		alive = false
		stop()
		if clock.barSeq == cardSeq {
			clock.clearBarHandles()
		}
	})

	// Stop repainting immediately while window is hidden or inactive, and
	// wake cleanly when window state, direction, or reduced motion changes.

	initialized := false
	readers.WatchUint64(func() uint64 {
		var bits uint64
		available := availability.Get()
		if !available.Inactive {
			bits |= 1 << 0
		}
		if available.Hidden {
			bits |= 1 << 1
		}
		if rtl.Get() {
			bits |= 1 << 2
		}
		if reduced.Get() {
			bits |= 1 << 3
		}
		return bits
	}, func(next, _ uint64) {
		if !initialized {
			initialized = true
			return
		}
		if next&(1<<0) == 0 || next&(1<<1) != 0 {
			stop()
			return
		}
		repaint()
	})

	onRepaint := func() {
		cancelRepaint = nil
		dueAt = time.Time{}
		repaint()
	}
	bar.DrawOver(func(p *ui.Painter, r ui.Rect) {
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			stop()
			return
		}
		if !clock.active || clock.life <= 0 {
			stop()
			return
		}

		now := p.Now()
		remaining := clock.left
		if !clock.paused {
			remaining = max(0, remaining-max(time.Duration(0), now.Sub(clock.at)))
		}

		tok := tokens.Peek()
		notice := clockNoticePeek(clock)
		toneColors := notificationTone(&tok.Status, notice.Tone)
		trackColor := p.Theme().Resolve(tok.Border.Hairline)
		fillColor := p.Theme().Resolve(toneColors.Mark)

		track := ui.Rect{X: r.X, Y: r.Y, W: max(0, r.W), H: r.H}
		p.Fill(track, trackColor, 0)
		fill := track
		fill.W *= max(0, min(1, float32(remaining)/float32(clock.life)))
		if rtl.Peek() {
			fill.X += track.W - fill.W
		}
		p.Fill(fill, fillColor, 0)

		available := availability.Peek()
		if !alive || clock.paused || remaining <= 0 || available.Hidden || available.Inactive {
			stop()
			return
		}

		interval := time.Second / 30
		if reduced.Peek() {
			interval = time.Second
		}
		delay := min(interval, remaining)
		if fps := pace.Peek().EffectiveFPS(p.Accelerated()); fps > 0 && float64(fps) < 1/interval.Seconds() {
			if raw := float64(time.Second) / float64(fps); raw < float64(1<<62) {
				delay = min(time.Duration(raw), remaining)
			}
		}
		if delay <= 0 {
			stop()
			return
		}
		targetAt := now.Add(delay)
		if cancelRepaint == nil || targetAt.Before(dueAt) {
			stop()
			dueAt = targetAt
			cancelRepaint = c.After(delay, onRepaint)
		}
	})
}
