package spoiler

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Variant selects the concealed text's surface treatment.
type Variant uint8

const (
	// Grain covers text with drifting, twinkling specks cleared by a reveal wave.
	Grain Variant = iota
	// Veil covers text with Gaussian-blurred synthetic shapes and a soft sheen.
	Veil
	// Pixel covers text with a crisp pixel-cell matrix that flashes and decodes along a diamond wave.
	Pixel
)

func normalizeVariant(v Variant) Variant {
	if v > Pixel {
		return Grain
	}
	return v
}

// Options configures a concealed value. Label names the field, never its secret
// value; localized show/hide actions are supplied by the library. Width is the
// preferred total width in DIPs, constrained by the available parent width.
// A nonpositive or nonfinite Width uses 240. Both states retain the same native
// text layout, including wrapping, without truncation. Reduced motion follows
// scoped theme.WithReducedMotion, window motion policy, and system preferences.
// Disable the control by chaining Element.Disabled on the returned element or
// an ancestor. Clipboard actions and automatic reconcealment belong to the host.
type Options struct {
	// Label names the concealed field for assistive technology without exposing its secret value.
	Label prop.Text
	// Variant selects the surface concealment style (Grain, Veil, or Pixel).
	Variant Variant
	// Width sets the preferred total control width in DIPs; nonpositive values default to 240.
	Width float32
}

func revealTarget(shown bool) float32 {
	if shown {
		return 1
	}
	return 0
}

func quantizeBlur(sigma float32) float32 {
	if sigma <= 0.05 {
		return 0
	}
	return float32(math.Round(float64(sigma)*4)) / 4
}

func primaryInkColor(tok *theme.Tokens) s.Color {
	if tok != nil && tok.Native != nil && tok.Text.Primary == tok.Native.Text {
		return s.Palette.Text
	}
	if tok != nil {
		return tok.Text.Primary
	}
	return s.Palette.Text
}

func textFocusProgress(variant Variant, amount float32) float32 {
	amount = uimath.Clamp01Finite(amount)
	// Stagger text sharpening slightly behind the cover's front so
	// dark glyphs do not muddle against dissolving frost bands.
	revealProgress := max(0, (amount-.18)/.82)
	if variant == Grain {
		revealProgress = min(1, amount*1.25)
	}
	return ui.EaseOut(min(1, revealProgress))
}

// Text renders a native disclosure button for literal or reactive text. Click,
// Enter and Space reveal or conceal; Escape conceals while focused. Concealed
// text is not painted and is absent from accessibility and selection. Native
// s.Invisible text retains exactly the same measured space as the revealed
// value. Revealed text is exposed as the control's accessible description;
// copying is caller-owned. A nil State or empty value produces a disabled,
// concealed control. Text owns OnClick on the returned element to toggle
// disclosure; observe visibility changes through State.Revealed rather than
// chaining OnClick.
func Text[S ui.StringValue](state *State, value S, o Options) ui.Element {
	read, _, initial := readers.MemoString(value)
	return mountText(state, read, initial, o)
}

func mountText(state *State, readValue func() string, initValue string, o Options) ui.Element {
	c := ui.Current()

	variant := normalizeVariant(o.Variant)
	width := uimath.FinitePositiveOr(o.Width, 240)
	reduced := motion.Reduced()
	idlePace := motion.PaceOf(motion.CadenceAmbient)

	const (
		eyeSize             = 28
		eyeInset            = 4
		spoilerBodyLineH    = 20.0 / 14.0
		concealDuration     = 240 * time.Millisecond
		revealGrainDuration = 480 * time.Millisecond
		revealVeilDuration  = 380 * time.Millisecond
		revealPixelDuration = 460 * time.Millisecond
	)

	// Reconcile initial revealed value without writing signals inside mount body;
	// Watch's apply runs synchronously on mount outside owned-write checks.
	initShown := false
	if state != nil && initValue != "" {
		if !(state.seen && initValue != state.value) {
			initShown = state.PeekRevealed()
		}
	}

	reveal := ui.NewAnimated(revealTarget(initShown), ui.Animation{Duration: concealDuration, Ease: ui.Linear})
	pres := &presentation{
		epoch: c.Now(),
		shown: initShown,
		rtl:   readers.UntrackValue(c.Direction) == ui.RightToLeft,
	}
	animating := false
	ui.Watch(reveal.Settled, func(settled, _ bool) {
		animating = !settled
	})

	shownMemo := ui.NewMemo(func() bool {
		if state == nil || readValue() == "" {
			return false
		}
		return state.Revealed()
	})
	unavailableMemo := ui.NewMemo(func() bool {
		return state == nil || readValue() == ""
	})
	actionLabelMemo := ui.NewMemo(func() string {
		locale := i18n.ResolveLocaleIn(c)
		lbl := prop.ReadText(o.Label)
		if lbl == "" {
			lbl = i18n.TextFor(locale, "spoilerLabel", nil)
		}
		action := "spoilerShow"
		if shownMemo.Get() {
			action = "spoilerHide"
		}
		return i18n.TextFor(locale, action, map[string]any{"label": lbl})
	})

	// Put the eye's clearance at the trailing edge without changing the text box.
	b := ui.ButtonBase().Group().Style(
		s.Width(width),
		s.MaxWidth(s.Percent(100)),
		s.MinWidth(0),
		s.NoShrink(false),
		s.Shrink(1),
		s.AlignSelf(s.Start),
		s.Align(s.Start),
		s.Justify(s.Start),
		s.Padding(0),
		s.PaddingEnd(eyeInset),
		s.MinHeight(eyeSize),
		s.Overflow(s.ClipX),
		s.Dynamic(func() s.Attr {
			if unavailableMemo.Get() {
				return s.Cursor(s.CursorDefault)
			}
			return s.Cursor(s.CursorPointer)
		}),
		s.Disabled(s.Cursor(s.CursorDefault)),
	).
		Label(actionLabelMemo).
		Expanded(shownMemo).
		Description(func() string {
			if shownMemo.Get() {
				return readValue()
			}
			return ""
		}).
		Tooltip(func() string {
			// A revealed control keeps Escape for reconcealment rather than letting
			// a native tooltip consume it as its own dismissal shortcut.
			if shownMemo.Get() {
				return ""
			}
			return actionLabelMemo.Get()
		})

	observedTokens := paintutil.ObserveTheme(b)
	scoped, _ := observedTokens.(paintutil.ScopedTokens)
	effectiveTokens := observedTokens
	if scoped.Base != nil {
		effectiveTokens = scoped.WithPreferences(c)
	}
	b.Style(paintutil.ControlRadius(effectiveTokens))

	disSentinel := paintutil.DisabledProbe(b)
	mount.BindLockout(b, unavailableMemo.Get, nil, prop.True)

	gate := overlay.TrackAvailability(b, nil, nil)
	alive := true
	lastValue := initValue
	ui.OnCleanup(func() {
		alive = false
		// A parent observing Revealed can unmount us before our watch runs.
		if state.PeekRevealed() && !state.seen {
			state.value, state.seen = lastValue, true
		}
	})

	var body, frost ui.Element
	var actionGen uint64

	buildCoverFrame := func(p *ui.Painter, r ui.Rect, amount float32) (coverFrame, bool) {
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			return coverFrame{}, false
		}
		disabledNow := p.Disabled() || unavailableMemo.Peek()

		var override *ui.Theme
		if scoped.Override != nil {
			override = scoped.Override.Peek()
		}
		tok, _ := paintutil.LiveTokens(p, effectiveTokens.Peek(), override, !gate.Peek().Inactive)
		t := p.Theme()
		ink := paintutil.Color(t, tok.Text.Primary)
		if disabledNow {
			ink = paintutil.Color(t, tok.Disabled.Icon)
		}
		secondary := paintutil.Color(t, tok.Text.Secondary)
		surface := paintutil.Color(t, tok.Action.GhostHover)

		reducedNow := reduced.Peek() || p.ReduceMotion() || c.Instant()
		animate := !reducedNow && !disabledNow && paintutil.PaintActive(c, r, clip)

		if animating && !animate {
			target := revealTarget(pres.shown)
			c.Post(func() {
				if alive && animating {
					reveal.Jump(target)
				}
			})
		}

		// Concealing hides text before the reveal value starts moving back.
		// Keep the synthetic silhouette under the wave from the first frame.
		var coverFloor float32
		if !pres.shown && amount > 0 {
			coverFloor = 1 - .4*amount
		}
		return coverFrame{
			variant:     variant,
			coverFloor:  coverFloor,
			origin:      pres.origin.point,
			pointer:     pres.pointer,
			ink:         ink,
			secondary:   secondary,
			surface:     surface,
			clipRadius:  tok.Radius.Control,
			rtl:         pres.rtl,
			fromPointer: pres.origin.pointer,
			hovered:     !disabledNow && pres.hovered(),
			epoch:       pres.epoch,
			animate:     animate,
			idlePace:    idlePace.Peek().Cap(24),
		}, true
	}

	b.Children(func() {
		// Receive hover and pointer movement on an inner container spanning body
		// and eye so caller-chained OnHover/OnPointerMove on the returned element
		// cannot clobber the cover's hover highlight or Pixel pointer tracking.
		content := ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Start),
			s.Justify(s.Start),
			s.MinHeight(eyeSize),
		)
		content.OnPointerMove(func(x, y float32) {
			wasOver := pres.pointerOver
			pres.pointerOver = true
			if body.Valid() && content.Valid() {
				cRect := content.LayoutBounds()
				bodyRect := body.LayoutBounds()
				pres.pointer = ui.Point{
					X: x - (bodyRect.X - cRect.X),
					Y: y - (bodyRect.Y - cRect.Y),
				}
			}
			if body.Valid() && (!shownMemo.Peek() || reveal.Peek() < 1) && (!wasOver || variant == Pixel) {
				body.Repaint()
			}
		})
		content.OnHover(func(in bool) {
			pres.pointerOver = in
			if body.Valid() {
				body.Repaint()
			}
		})

		content.Children(func() {
			body = ui.Box().Key("value").Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Shrink(1),
				s.Padding(4, 8),
				paintutil.ControlRadius(effectiveTokens),
				s.Overflow(s.Clip),
			).Unselectable()

			paintutil.RepaintOnWindowState(body)

			body.Children(func() {
				ui.Text(readValue).Key("text").Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					paintutil.BodySize(effectiveTokens),
					s.LineHeight(spoilerBodyLineH),
					s.TextColor(func() s.Color { return primaryInkColor(effectiveTokens.Get()) }),
					// Invisible preserves native shaping and wrapping while excluding
					// glyph painting, input, accessible content and parent selection.
					s.Invisible(func() bool { return !shownMemo.Get() }),
					ui.LiveOpacity(func() float32 {
						if !shownMemo.Get() {
							return 0
						}
						return textFocusProgress(variant, reveal.Get())
					}),
					s.Blur(func() float32 {
						if !shownMemo.Get() {
							return 0
						}
						focus := textFocusProgress(variant, reveal.Get())
						return quantizeBlur(4 * (1 - focus))
					}),
				).AccessHidden(true).Unselectable()

				if variant != Veil {
					return
				}
				frostVisible := ui.NewMemo(func() bool {
					return !shownMemo.Get() || reveal.Get() < 1
				})
				// Clip the blurred frost layer vertically to the pill band envelope so
				// Gaussian blur stays inside the pill bounds without bleeding above or below.
				ui.Box().Key("frost-clip").Style(
					s.Position(s.Absolute),
					s.Top(coverBandTop), s.Left(8), s.Right(8), s.Bottom(coverBandTop),
					s.Radius(theme.RadiusPill),
					s.Overflow(s.Clip),
					s.Invisible(func() bool { return !frostVisible.Get() }),
				).PassThrough(true).IgnoreInput(true).AccessHidden(true).Unselectable().Children(func() {
					blur := ui.Box().Key("frost").Style(
						s.Position(s.Absolute),
						s.Top(-coverBandTop), s.Left(-8), s.Right(-8), s.Bottom(-coverBandTop),
						s.Blur(func() float32 {
							if !frostVisible.Get() {
								return 0
							}
							return 6
						}),
					).PassThrough(true).IgnoreInput(true).AccessHidden(true).Unselectable()
					// Repaint the content inside the blur. Repainting the effect
					// itself would reuse its cached texture between ambient ticks.
					blur.Children(func() {
						frost = ui.Box().Style(
							s.Position(s.Absolute), s.Top(0), s.Left(0), s.Bottom(0), s.Right(0),
						).PassThrough(true).IgnoreInput(true).AccessHidden(true).Unselectable()
					})
					paintutil.RepaintOnWindowState(frost)
					frost.Draw(func(p *ui.Painter, r ui.Rect) {
						if !frostVisible.Peek() {
							return
						}
						amount := reveal.Peek()
						frame, ok := buildCoverFrame(p, r, amount)
						if !ok {
							return
						}
						isAnim := animating
						if isAnim && !frame.animate && (p.Disabled() || unavailableMemo.Peek() || reduced.Peek() || p.ReduceMotion() || c.Instant() || !paintutil.PaintActive(c, r, p.Visible())) {
							amount = revealTarget(pres.shown)
							isAnim = false
						}
						frame.paintFrost(p, r, amount, isAnim)
					})
				})
			})

			body.DrawOver(func(p *ui.Painter, r ui.Rect) {
				amount := reveal.Peek()
				isAnim := animating
				if amount >= 1 && !isAnim {
					return
				}
				frame, ok := buildCoverFrame(p, r, amount)
				if !ok {
					return
				}
				if isAnim && !frame.animate && (p.Disabled() || unavailableMemo.Peek() || reduced.Peek() || p.ReduceMotion() || c.Instant() || !paintutil.PaintActive(c, r, p.Visible())) {
					amount = revealTarget(pres.shown)
					isAnim = false
				}
				frame.paint(p, r, amount, isAnim)
			})

			eyeBox := ui.Box().Key("visibility").Style(
				s.Width(eyeSize), s.Height(eyeSize),
				s.NoShrink(true),
				s.Align(s.Center), s.Justify(s.Center),
				s.Dynamic(func() s.Attr {
					t := effectiveTokens.Get()
					if unavailableMemo.Get() {
						return s.Of(s.Radius(t.Radius.Control), s.Background(s.Transparent))
					}
					return s.Of(
						s.Radius(t.Radius.Control),
						s.Background(s.Transparent),
						s.GroupHover(s.Background(t.Action.GhostHover)),
						s.GroupPressed(s.Background(t.Action.GhostPressed)),
						s.Disabled(s.Background(s.Transparent)),
					)
				}),
			).AccessHidden(true)
			eyeBox.Children(func() {
				ui.Icon(func() *ui.SVG {
					if shownMemo.Get() {
						return icons.EyeOff()
					}
					return icons.Eye()
				}).Style(
					s.Width(theme.IconSmall), s.Height(theme.IconSmall),
					s.Dynamic(func() s.Attr {
						t := effectiveTokens.Get()
						if unavailableMemo.Get() {
							return s.TextColor(t.Disabled.Icon)
						}
						return s.Of(
							s.TextColor(primaryInkColor(t)),
							s.Disabled(s.TextColor(t.Disabled.Icon)),
						)
					}),
				).AccessHidden(true)
			})
		})
	})

	repaintCover := func() {
		if body.Valid() {
			body.Repaint()
		}
		if frost.Valid() {
			frost.Repaint()
		}
	}

	// Track effective subtree direction while keeping explicit ancestor
	// Direction overrides honored across window SetDirection changes.
	mount.WatchRTL(c, b, func(nextRTL bool) {
		if nextRTL != pres.rtl {
			pres.rtl = nextRTL
			repaintCover()
		}
	})

	resetCover := func() {
		pres.shown = false
		pres.origin = activation{}
		pres.clickTriggered = false
		reveal.Jump(0)
	}
	ui.Watch(reveal.Get, func(amount, _ float32) {
		// Reset during concealment leaves the visibility signal false.
		// Stop the previous record's wave on its next animation tick.
		if state != nil && !pres.shown && amount > 0 && state.resetGen != pres.lastResetGen {
			pres.lastResetGen = state.resetGen
			resetCover()
			return
		}
		if a := gate.Peek(); a.InView && !a.Hidden {
			repaintCover()
		}
	})

	type spoilerSnap struct {
		val       string
		rev       bool
		stateGen  uint64
		unavail   bool
		hostDis   bool
		reduced   bool
		winActive bool
		winHidden bool
		inView    bool
		tokStamp  uint64
		pace      motion.FramePace
	}
	var dirtyWhileOffscreen bool

	readers.WatchAny(func() any {
		val := readValue()
		rev := false
		var stateGen uint64
		if state != nil {
			rev = state.Revealed()
			stateGen = state.stateGen
		}
		a := gate.Get()
		return spoilerSnap{
			val:       val,
			rev:       rev,
			stateGen:  stateGen,
			unavail:   unavailableMemo.Get(),
			hostDis:   a.Disabled,
			reduced:   reduced.Get(),
			winActive: !a.Inactive,
			winHidden: a.Hidden,
			inView:    a.InView,
			tokStamp:  paintutil.TokenStamp(effectiveTokens.Get()),
			pace:      idlePace.Get(),
		}
	}, func(nextRaw, prevRaw any) {
		if !alive {
			return
		}
		next := nextRaw.(spoilerSnap)
		prev, initialized := prevRaw.(spoilerSnap)
		val, rev := next.val, next.rev
		lastValue = val

		if !initialized {
			if tok := effectiveTokens.Peek(); tok != nil {
				tok.ConfigureFocusRing(b, false)
			}
			if state != nil {
				pres.lastResetGen = state.resetGen
				valReplaced := state.seen && val != state.value
				if valReplaced || val == "" {
					if state.PeekRevealed() {
						state.SetRevealed(false)
					}
					rev = false
				}
			}
			pres.shown = state != nil && val != "" && rev
			if state != nil {
				if pres.shown {
					state.value, state.seen = val, true
				} else {
					state.value, state.seen = "", false
				}
			}
			reveal.Jump(revealTarget(pres.shown))
			return
		}

		if next.tokStamp != prev.tokStamp {
			if tok := effectiveTokens.Peek(); tok != nil {
				tok.ConfigureFocusRing(b, false)
			}
		}

		valReplaced := val != prev.val
		if valReplaced {
			actionGen++
		}

		if state != nil {
			wasReset := state.resetGen != pres.lastResetGen
			pres.lastResetGen = state.resetGen
			if valReplaced || (val == "" && (rev || pres.shown)) || (wasReset && !rev) {
				if state.PeekRevealed() {
					state.SetRevealed(false)
				} else {
					state.value, state.seen = "", false
				}
				resetCover()
				if next.inView && !next.winHidden {
					dirtyWhileOffscreen = false
					repaintCover()
				} else {
					dirtyWhileOffscreen = true
				}
				return
			}
			if wasReset && !pres.shown && animating {
				// A fresh activation can arrive before the next closing tick.
				reveal.Jump(0)
			}
		}

		shownNow := state != nil && val != "" && rev
		if state != nil {
			if shownNow {
				state.value, state.seen = val, true
			} else {
				state.value, state.seen = "", false
			}
		}
		disNow := next.unavail || paintutil.DisabledNow(b, disSentinel)
		suppress := next.reduced || disNow || c.Instant() || next.winHidden || !next.winActive || !next.inView

		shownChanged := shownNow != pres.shown
		if shownChanged {
			pres.shown = shownNow
			if !pres.clickTriggered {
				pres.origin = activation{}
			}
			pres.clickTriggered = false
			target := revealTarget(shownNow)
			if suppress {
				reveal.Jump(target)
			} else {
				duration := concealDuration
				if shownNow {
					duration = revealGrainDuration
					switch variant {
					case Veil:
						duration = revealVeilDuration
					case Pixel:
						duration = revealPixelDuration
					}
				}
				reveal.Animate(target, ui.Animation{Duration: duration, Ease: ui.Linear})
			}
		} else if suppress && animating {
			reveal.Jump(revealTarget(shownNow))
		}

		changedVisual := next.tokStamp != prev.tokStamp ||
			next.unavail != prev.unavail ||
			next.hostDis != prev.hostDis ||
			next.reduced != prev.reduced ||
			next.winActive != prev.winActive ||
			next.pace != prev.pace ||
			(!next.winHidden && prev.winHidden)
		visible := next.inView && !next.winHidden
		if !visible {
			if changedVisual {
				dirtyWhileOffscreen = true
			}
			return
		}
		wakeActive := next.inView && !prev.inView && (!shownNow || animating)
		// A visible reversal changes the cover before the first animation tick.
		if shownChanged || changedVisual || dirtyWhileOffscreen || wakeActive {
			dirtyWhileOffscreen = false
			repaintCover()
		}
	})

	readers.WatchBool(b.Focused, func(focused, prev bool) {
		if prev && !focused {
			actionGen++
			pres.release = activation{}
		}
	})

	blocked := mount.GuardTargetRelease(b, func() func() bool {
		if !alive || state == nil || unavailableMemo.Peek() {
			return readers.False
		}
		startReset := state.resetGen
		startState := state.stateGen
		startAction := actionGen
		startVal := ui.Untrack(readValue)
		startShown := state.PeekRevealed()
		if startVal == "" {
			return readers.False
		}
		return func() bool {
			if !alive || state == nil || unavailableMemo.Peek() {
				return false
			}
			if state.resetGen != startReset || state.stateGen != startState || actionGen != startAction {
				return false
			}
			return ui.Untrack(readValue) == startVal && state.PeekRevealed() == startShown
		}
	})

	mount.ObserveRelease(b, func(ev ui.InputEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			pres.release = activation{}
		case ui.InputPointerUp:
			pres.release = activation{}
			if !ev.Canceled && body.Valid() && b.Valid() {
				bRect := b.LayoutBounds()
				bodyRect := body.LayoutBounds()
				x := ev.X - (bodyRect.X - bRect.X)
				y := ev.Y - (bodyRect.Y - bRect.Y)
				if uimath.IsFinite(x) && uimath.IsFinite(y) {
					pres.release.point, pres.release.pointer = ui.Point{X: x, Y: y}, true
				}
			}
		}
	})

	var escape mount.EscapePress
	b.OnKey(func(ev ui.KeyEvent) bool {
		if escape.Handle(ev) {
			return true
		}
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyEnter:
			pres.release = activation{}
			if ev.Repeat {
				return true
			}
			return false
		case ui.KeySpace:
			pres.release = activation{}
			return false
		case ui.KeyEscape:
			actionGen++
			pres.release = activation{}
			pres.clickTriggered = false
			if state == nil || unavailableMemo.Peek() || !pres.shown {
				return false
			}
			escape.Take()
			state.SetRevealed(false)
			return true
		}
		return false
	})

	b.OnClick(func() {
		release := pres.release
		pres.release = activation{}
		if blocked() || !alive || state == nil || unavailableMemo.Peek() {
			return
		}
		nextShown := !state.PeekRevealed()
		pres.origin = release
		pres.clickTriggered = true
		state.SetRevealed(nextShown)
	})

	return b
}
