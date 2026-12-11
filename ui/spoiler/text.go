package spoiler

import (
	"math"
	"reflect"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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
// text layout, including wrapping, without truncation. ReduceMotion converges
// with the window motion policy and system preference. Clipboard actions and
// automatic reconcealment belong to the host.
type Options struct {
	Label            string
	LabelFunc        func() string
	Variant          Variant
	VariantFunc      func() Variant
	Width            float32
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

func constEmptyString() string { return "" }

func stringSource[S ui.StringValue](v S) (read func() string, dynamic bool, initial string) {
	switch x := any(v).(type) {
	case string:
		if x == "" {
			return constEmptyString, false, ""
		}
		return func() string { return x }, false, x
	case func() string:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x, true, ui.Untrack(x)
	case *ui.Signal[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	case *ui.Async[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	default:
		val := reflect.ValueOf(v).String()
		if val == "" {
			return constEmptyString, false, ""
		}
		return func() string { return val }, false, val
	}
}

func combineReduceSource(local bool, localFn func() bool) ui.Reader[bool] {
	if local {
		return motion.Reduced(true)
	}
	if localFn != nil {
		return motion.Reduced(localFn)
	}
	return motion.Reduced(false)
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
// concealed control.
func Text[S ui.StringValue](state *State, value S, o Options) ui.Element {
	c := ui.Current()
	readValue, valueDyn, initValue := stringSource(value)

	readLabel := func() string {
		if o.LabelFunc != nil {
			return o.LabelFunc()
		}
		return o.Label
	}
	readVariant := func() Variant {
		if o.VariantFunc != nil {
			return normalizeVariant(o.VariantFunc())
		}
		return normalizeVariant(o.Variant)
	}
	readExplicitDisabled := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}

	width := o.Width
	if width <= 0 || math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		width = 240
	}

	tokens := theme.TokensOf()
	nativeOverrideSig := ui.NewSignal[*ui.Theme](nil)
	effectiveTokens := ui.NewMemo(func() *theme.Tokens {
		base := tokens.Get()
		prefs := c.Preferences()
		if ov := nativeOverrideSig.Get(); ov != nil {
			if base == nil || !sameNativeTheme(base.Native, ov, true) {
				return nativeTokensFor(ov, prefs)
			}
		}
		if base != nil {
			return base
		}
		return nativeTokensFor(nil, prefs)
	})
	reduced := combineReduceSource(o.ReduceMotion, o.ReduceMotionFunc)
	idlePace := motion.PaceOf(motion.CadenceAmbient)
	winActive := c.WindowActive()
	winHidden := c.WindowHidden()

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
		newVal := !state.seen || initValue != state.value
		if !(state.seen && newVal) {
			initShown = state.PeekRevealed()
		}
	}

	reveal := ui.NewAnimated(revealTarget(initShown), ui.Animation{Duration: concealDuration, Ease: ui.Linear})
	pres := &presentation{
		epoch: c.Now(),
		shown: initShown,
		rtl:   ui.Untrack(c.Direction) == ui.RightToLeft,
	}
	animating := false
	ui.Watch(reveal.Settled, func(settled, _ bool) {
		animating = !settled
	})

	valueMemo := ui.NewMemo(func() string {
		if valueDyn {
			return readValue()
		}
		return initValue
	})
	variantMemo := ui.NewMemo(readVariant)
	shownMemo := ui.NewMemo(func() bool {
		if state == nil || valueMemo.Get() == "" {
			return false
		}
		return state.Revealed()
	})
	explicitDisabledMemo := ui.NewMemo(func() bool {
		return state == nil || valueMemo.Get() == "" || readExplicitDisabled()
	})
	actionLabelMemo := ui.NewMemo(func() string {
		locale := i18n.ResolveLocaleIn(c)
		lbl := readLabel()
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
		s.Radius(func() float32 { return effectiveTokens.Get().Radius.Control }),
		s.Cursor(s.CursorPointer),
		s.Disabled(s.Cursor(s.CursorDefault)),
	).
		Label(actionLabelMemo).
		Expanded(shownMemo).
		Disabled(explicitDisabledMemo).
		Description(func() string {
			if shownMemo.Get() {
				return valueMemo.Get()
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

	inView := b.InView(ui.InViewOptions{})
	alive := true
	ui.OnCleanup(func() { alive = false })

	var body, frost ui.Element

	themeSyncPending := false
	syncScopedTheme := func() {
		themeSyncPending = false
		if !alive || !b.Valid() {
			return
		}
		var scoped *ui.Theme
		b.Children(func() {
			scoped = ui.Untrack(c.Theme)
		})
		base := tokens.Peek()
		if scoped == nil || (base != nil && sameNativeTheme(base.Native, scoped, true)) {
			if nativeOverrideSig.Peek() != nil {
				nativeOverrideSig.Set(nil)
			}
			return
		}
		if cur := nativeOverrideSig.Peek(); cur != nil && sameNativeTheme(cur, scoped, true) {
			return
		}
		cp := *scoped
		nativeOverrideSig.Set(&cp)
	}
	observePaintTheme := func(p *ui.Painter) *theme.Tokens {
		tok, diverged := resolveLiveTokens(p, effectiveTokens.Peek(), nativeOverrideSig.Peek(), winActive.Peek())
		if diverged && !themeSyncPending && alive {
			themeSyncPending = true
			c.Post(syncScopedTheme)
		}
		return tok
	}

	frostVisible := ui.NewMemo(func() bool {
		return variantMemo.Get() == Veil && reveal.Get() < 1
	})

	buildCoverFrame := func(p *ui.Painter, r ui.Rect) (coverFrame, bool) {
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			return coverFrame{}, false
		}
		disabledNow := p.Disabled()
		pres.paintDisabled = disabledNow
		tok := observePaintTheme(p)
		t := p.Theme()
		ink := resolveCoverColor(t, tok.Text.Primary)
		if disabledNow {
			ink = resolveCoverColor(t, tok.Disabled.Icon)
		}
		secondary := resolveCoverColor(t, tok.Text.Secondary)
		surface := resolveCoverColor(t, tok.Action.GhostHover)

		reducedNow := reduced.Peek() || p.ReduceMotion() || c.Instant()
		animate := !reducedNow && !disabledNow && paintutil.PaintActive(c, r, clip)

		if animating && (disabledNow || reducedNow || !paintutil.PaintActive(c, r, clip)) {
			target := revealTarget(pres.shown)
			c.Post(func() {
				if alive && animating {
					reveal.Jump(target)
				}
			})
		}

		return coverFrame{
			variant:     variantMemo.Peek(),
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
		body = ui.Box().Key("value").Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Shrink(1),
			s.Padding(4, 8),
			s.Radius(func() float32 { return effectiveTokens.Get().Radius.Control }),
			s.Overflow(s.Clip),
		).Unselectable()

		body.OnPointerMove(func(x, y float32) {
			pres.pointer = ui.Point{X: x, Y: y}
			pres.pointerOver = true
			if body.Valid() {
				body.Repaint()
			}
		})
		body.OnHover(func(in bool) {
			pres.pointerOver = in
			if body.Valid() {
				body.Repaint()
			}
		})

		paintutil.RepaintOnWindowState(body)

		body.Children(func() {
			ui.Text(valueMemo).Key("text").Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.FontSize(func() float32 { return effectiveTokens.Get().Typography.Body }),
				s.LineHeight(spoilerBodyLineH),
				s.TextColor(func() s.Color { return primaryInkColor(effectiveTokens.Get()) }),
				// Invisible preserves native shaping and wrapping while excluding
				// glyph painting, input, accessible content and parent selection.
				s.Invisible(func() bool { return !shownMemo.Get() }),
				ui.LiveOpacity(func() float32 {
					if !shownMemo.Get() {
						return 0
					}
					return textFocusProgress(variantMemo.Get(), reveal.Get())
				}),
				s.Blur(func() float32 {
					if !shownMemo.Get() {
						return 0
					}
					focus := textFocusProgress(variantMemo.Get(), reveal.Get())
					return quantizeBlur(4 * (1 - focus))
				}),
			).AccessHidden(true).Unselectable()

			// Clip the blurred frost layer vertically to the pill band envelope so
			// Gaussian blur stays inside the pill bounds without bleeding above or below.
			ui.Box().Key("frost-clip").Style(
				s.Position(s.Absolute),
				s.Top(coverBandTop), s.Left(8), s.Right(8), s.Bottom(coverBandTop),
				s.Radius(theme.RadiusPill),
				s.Overflow(s.Clip),
				s.Invisible(func() bool { return !frostVisible.Get() }),
			).PassThrough(true).IgnoreInput(true).AccessHidden(true).Unselectable().Children(func() {
				frost = ui.Box().Key("frost").Style(
					s.Position(s.Absolute),
					s.Top(-coverBandTop), s.Left(-8), s.Right(-8), s.Bottom(-coverBandTop),
					s.Blur(func() float32 {
						if !frostVisible.Get() {
							return 0
						}
						return 6
					}),
				).PassThrough(true).IgnoreInput(true).AccessHidden(true).Unselectable()
				paintutil.RepaintOnWindowState(frost)
				frost.Draw(func(p *ui.Painter, r ui.Rect) {
					if !frostVisible.Peek() {
						return
					}
					frame, ok := buildCoverFrame(p, r)
					if !ok {
						return
					}
					amount := reveal.Peek()
					isAnim := animating
					if isAnim && !frame.animate && (pres.paintDisabled || reduced.Peek() || p.ReduceMotion() || c.Instant() || !paintutil.PaintActive(c, r, p.Visible())) {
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
				// Still observe p.Disabled() and live subtree theme when
				// revealed at rest so late disabled or dynamic ui.Themed
				// changes stay tracked.
				pres.paintDisabled = p.Disabled()
				observePaintTheme(p)
				return
			}
			frame, ok := buildCoverFrame(p, r)
			if !ok {
				return
			}
			if isAnim && !frame.animate && (pres.paintDisabled || reduced.Peek() || p.ReduceMotion() || c.Instant() || !paintutil.PaintActive(c, r, p.Visible())) {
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
				return s.Of(
					s.Radius(t.Radius.Control),
					s.Background(s.Transparent),
					s.GroupHover(s.Background(t.Action.GhostHover)),
					s.GroupPressed(s.Background(t.Action.GhostPressed)),
					s.Disabled(s.Background(s.Transparent)),
				)
			}),
		).AccessHidden(true)
		eyeBox.OnHover(func(in bool) {
			pres.eyeHovered = in
			if body.Valid() {
				body.Repaint()
			}
		})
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
					return s.Of(
						s.TextColor(primaryInkColor(t)),
						s.Disabled(s.TextColor(t.Disabled.Icon)),
					)
				}),
			).AccessHidden(true)
		})
	})

	// Track effective subtree direction while keeping explicit ancestor
	// Direction overrides honored across window SetDirection changes.
	ui.Watch(func() ui.Direction {
		dir := c.Direction()
		if b.Valid() {
			b.Children(func() {
				dir = ui.Untrack(c.Direction)
			})
		}
		return dir
	}, func(next, _ ui.Direction) {
		nextRTL := next == ui.RightToLeft
		if nextRTL != pres.rtl {
			pres.rtl = nextRTL
			if body.Valid() {
				body.Repaint()
			}
			if frost.Valid() && variantMemo.Peek() == Veil {
				frost.Repaint()
			}
		}
	})

	// Repaint cover and frost layers as the reveal transition advances.
	ui.Effect(func() {
		_ = reveal.Get()
		if body.Valid() {
			body.Repaint()
		}
		if frost.Valid() && variantMemo.Peek() == Veil {
			frost.Repaint()
		}
	})

	type spoilerSnap struct {
		value            string
		variant          Variant
		revealed         bool
		explicitDisabled bool
		reduced          bool
		winActive        bool
		winHidden        bool
		inView           bool
		tok              *theme.Tokens
		idlePace         motion.FramePace
	}

	initialized := false
	dirtyWhileOffscreen := false
	ui.Watch(func() spoilerSnap {
		rev := false
		if state != nil {
			rev = state.Revealed()
		}
		return spoilerSnap{
			value:            valueMemo.Get(),
			variant:          variantMemo.Get(),
			revealed:         rev,
			explicitDisabled: explicitDisabledMemo.Get(),
			reduced:          reduced.Get(),
			winActive:        winActive.Get(),
			winHidden:        winHidden.Get(),
			inView:           inView.Get(),
			tok:              effectiveTokens.Get(),
			idlePace:         idlePace.Get(),
		}
	}, func(next, prev spoilerSnap) {
		if !alive {
			return
		}
		if !initialized {
			initialized = true
			if next.tok != nil {
				next.tok.ConfigureFocusRing(b, false)
			}
			if state != nil {
				pres.lastResetGen = state.resetGen
				valReplaced := state.seen && next.value != state.value
				if valReplaced || next.value == "" {
					if state.PeekRevealed() {
						state.SetRevealed(false)
					}
					next.revealed = false
				}
				state.value, state.seen = next.value, true
			}
			pres.shown = state != nil && next.value != "" && next.revealed
			reveal.Jump(revealTarget(pres.shown))
			return
		}

		if next.tok != prev.tok && next.tok != nil {
			next.tok.ConfigureFocusRing(b, false)
		}

		if state != nil {
			wasReset := state.resetGen != pres.lastResetGen
			pres.lastResetGen = state.resetGen
			valReplaced := state.seen && next.value != state.value
			state.value, state.seen = next.value, true
			if valReplaced || (next.value == "" && (next.revealed || pres.shown)) {
				if valReplaced && pres.pressHeld {
					pres.stalePress = true
				}
				if state.PeekRevealed() {
					state.SetRevealed(false)
				}
				pres.shown = false
				pres.origin = activation{}
				pres.clickTriggered = false
				reveal.Jump(0)
				if next.inView && !next.winHidden {
					dirtyWhileOffscreen = false
					if body.Valid() {
						body.Repaint()
					}
					if frost.Valid() && (next.variant == Veil || prev.variant == Veil) {
						frost.Repaint()
					}
				} else {
					dirtyWhileOffscreen = true
				}
				return
			}
			if wasReset && !next.revealed && pres.shown {
				pres.shown = false
				pres.origin = activation{}
				pres.clickTriggered = false
				reveal.Jump(0)
				if next.inView && !next.winHidden {
					dirtyWhileOffscreen = false
					if body.Valid() {
						body.Repaint()
					}
					if frost.Valid() && (next.variant == Veil || prev.variant == Veil) {
						frost.Repaint()
					}
				} else {
					dirtyWhileOffscreen = true
				}
				return
			}
		}

		shownNow := state != nil && next.value != "" && next.revealed
		suppress := next.reduced || next.explicitDisabled || c.Instant() || next.winHidden || !next.winActive || !next.inView

		if shownNow != pres.shown {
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
					switch next.variant {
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

		changedVisual := next.tok != prev.tok ||
			next.variant != prev.variant ||
			next.explicitDisabled != prev.explicitDisabled ||
			next.reduced != prev.reduced ||
			next.winActive != prev.winActive ||
			next.idlePace != prev.idlePace ||
			(!next.winHidden && prev.winHidden)
		visible := next.inView && !next.winHidden
		if !visible {
			if changedVisual {
				dirtyWhileOffscreen = true
			}
			return
		}
		wakeActive := next.inView && !prev.inView && (!shownNow || animating)
		if changedVisual || dirtyWhileOffscreen || wakeActive {
			dirtyWhileOffscreen = false
			if body.Valid() {
				body.Repaint()
			}
			if frost.Valid() && (next.variant == Veil || prev.variant == Veil) {
				frost.Repaint()
			}
		}
	})

	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pres.pressHeld = true
				pres.stalePress = false
				if state != nil {
					pres.pressResetGen = state.resetGen
				}
				pres.release = activation{}
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				pres.pressHeld = false
				stale := pres.stalePress || (state != nil && state.resetGen != pres.pressResetGen)
				pres.stalePress = false
				if body.Valid() {
					if lx, ly, ok := body.WindowToLocal(ev.Window.X, ev.Window.Y); ok && finite32(lx) && finite32(ly) {
						pres.release = activation{point: ui.Point{X: lx, Y: ly}, pointer: true, stale: stale}
					} else {
						pres.release = activation{pointer: false, stale: stale}
					}
				} else {
					pres.release = activation{pointer: false, stale: stale}
				}
			}
		case ui.PointerCancel:
			pres.pressHeld = false
			pres.stalePress = false
			pres.release = activation{}
		}
	})

	b.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyEnter, ui.KeySpace:
			pres.release = activation{}
			return false
		case ui.KeyEscape:
			if state == nil || explicitDisabledMemo.Peek() || pres.paintDisabled || !pres.shown {
				return false
			}
			pres.release = activation{}
			pres.clickTriggered = false
			state.SetRevealed(false)
			return true
		}
		return false
	})

	b.OnClick(func() {
		release := pres.release
		pres.release = activation{}
		if state == nil || explicitDisabledMemo.Peek() || pres.paintDisabled || release.stale || valueMemo.Peek() == "" {
			return
		}
		nextShown := !state.PeekRevealed()
		pres.origin = release
		pres.clickTriggered = true
		state.SetRevealed(nextShown)
	})

	return b
}
