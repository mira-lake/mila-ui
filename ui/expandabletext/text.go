package expandabletext

import (
	"math"
	"reflect"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures a plain-text preview. Lines defaults to three. FontSize
// defaults to the current theme; LineHeight is a multiplier, defaulting to 1.6.
// Font defaults to the theme family. Empty MoreLabel and LessLabel use the
// current locale. ReduceMotion also honors the system. Optional *Func fields
// override their static counterparts reactively when non-nil.
// Lines is a maximum line-box budget; trailing empty preview lines are omitted.
// The component has no content slot: links are literal, never hidden controls.
type Options struct {
	Lines            int
	LinesFunc        func() int
	FontSize         float32
	FontSizeFunc     func() float32
	LineHeight       float32
	LineHeightFunc   func() float32
	Font             string
	FontFunc         func() string
	MoreLabel        string
	MoreLabelFunc    func() string
	LessLabel        string
	LessLabelFunc    func() string
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// FadeBackground uses a painted edge over this opaque host surface instead
	// of masking the entire text viewport. Translucent or unset values keep the
	// alpha mask.
	FadeBackground     s.Color
	FadeBackgroundFunc func() s.Color
	// Duration sets the height transition time; nonpositive values use 240 ms.
	Duration time.Duration
	// Ease uses native easing; nil uses ui.EaseOut. Use a monotone 0..1 curve.
	Ease ui.Easing
}

type measurement struct {
	primed     bool
	overflow   bool
	width      float32
	preview    float32
	fadeHeight float32
	full       float32
}

type fadePaintState struct {
	bg         s.Color
	fade       float32
	fadeHeight float32
}

type fadeWatchSnap struct {
	maskOn    bool
	maskFade  float32
	maskStart float32
	maskColor s.Color
	paint     fadePaintState
}

var probeOverlayStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.MinWidth(1),
	s.MinHeight(1),
)

// Text displays value without modifying it. Pass a caller-owned *ui.Signal[bool]
// for expanded; a nil expanded keeps the complete text open with no disclosure.
// Replacing or appending value never resets host state. Native selection is
// available only when fully open (and for short text); while folding it is
// disabled to prevent invisible selection/focus. Full-text copy belongs to the
// host and always uses value. The full plain text remains accessible while
// visually clamped.
func Text[S ui.StringValue](expanded *ui.Signal[bool], value S, o Options) ui.Element {
	c := ui.Current()
	readValue, dynamicValue, staticValue := stringSource(value)
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)

	readLines := func() int {
		lines := o.Lines
		if o.LinesFunc != nil {
			lines = o.LinesFunc()
		}
		if lines <= 0 {
			return 3
		}
		return lines
	}
	readFontSize := func(tok *theme.Tokens) float32 {
		v := o.FontSize
		if o.FontSizeFunc != nil {
			v = o.FontSizeFunc()
		}
		return positive(v, tok.Typography.Body)
	}
	readLineHeight := func() float32 {
		v := o.LineHeight
		if o.LineHeightFunc != nil {
			v = o.LineHeightFunc()
		}
		return positive(v, 1.6)
	}
	readFont := func(tok *theme.Tokens) string {
		f := o.Font
		if o.FontFunc != nil {
			f = o.FontFunc()
		}
		if f == "" {
			f = tok.Typography.UIFont
		}
		return f
	}
	readFadeBG := func(tok *theme.Tokens) s.Color {
		bg := o.FadeBackground
		if o.FadeBackgroundFunc != nil {
			bg = o.FadeBackgroundFunc()
		}
		return resolveColor(tok.Native, bg)
	}
	readMore := func() string {
		more := o.MoreLabel
		if o.MoreLabelFunc != nil {
			more = o.MoreLabelFunc()
		}
		if more == "" {
			more = i18n.TextFor(i18n.ResolveLocaleIn(c), "expandableTextMore", nil)
		}
		return more
	}
	readLess := func() string {
		less := o.LessLabel
		if o.LessLabelFunc != nil {
			less = o.LessLabelFunc()
		}
		if less == "" {
			less = i18n.TextFor(i18n.ResolveLocaleIn(c), "expandableTextLess", nil)
		}
		return less
	}
	readOpen := func() bool {
		if expanded == nil {
			return true
		}
		return expanded.Get()
	}

	duration := o.Duration
	if duration <= 0 {
		duration = 240 * time.Millisecond
	}
	ease := o.Ease

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4))
	inView := root.InView(ui.InViewOptions{})
	probe := attachScopeProbe(c, root)
	tokens := probe.tokens()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	root.Children(func() {
		clip := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Overflow(s.ClipY),
		)
		clipSize := clip.Size()

		// Suppress sub-0.5 DIP width jitter so small layout noise never triggers
		// redundant text re-shaping or layout churn.
		widthMemo := ui.NewMemoFunc(func() float32 {
			return clipSize.Get().Width
		}, func(a, b float32) bool {
			return a > 0 && b > 0 && math.Abs(float64(a-b)) <= 0.5
		})

		measureMemo := ui.NewMemo(func() measurement {
			w := widthMemo.Get()
			tok := tokens.Get()
			_ = c.Locale()
			_ = c.Zoom()
			val := readValue()
			lines := readLines()
			size := readFontSize(tok)
			leading := readLineHeight()
			family := readFont(tok)
			if w <= 0 {
				return measurement{}
			}
			attr := textShapeAttr(family, size, leading)
			layout := c.ShapeText(val, attr, w)
			ml := make([]measuredLine, len(layout.Lines))
			for i := range layout.Lines {
				ln := &layout.Lines[i]
				ml[i] = measuredLine{y: ln.Y, height: ln.Height, start: ln.Start, end: ln.End}
			}
			preview, fadeH, overflow := previewMeasure(layout.Runes, ml, lines)
			return measurement{
				primed:     true,
				overflow:   overflow,
				width:      w,
				preview:    preview,
				fadeHeight: fadeH,
				full:       layout.Height,
			}
		})

		heightAnim := ui.NewAnimated(0, ui.Animation{Duration: duration, Ease: ease})
		settledSig := ui.NewSignal(true).OwnedWrite()

		ui.Watch(heightAnim.Settled, func(settled, _ bool) {
			settledSig.Set(settled)
		})

		type animSnap struct {
			m      measurement
			open   bool
			snap   bool
			target float32
		}
		var prevSnap animSnap
		var animInit bool
		ui.Watch(func() animSnap {
			m := measureMemo.Get()
			open := readOpen()
			snap := reduced.Get() || probe.getDisabled() || winHidden.Get() || !winActive.Get() || !inView.Get()
			overflow := m.overflow && expanded != nil
			target := m.full
			if overflow && !open {
				target = m.preview
			}
			return animSnap{m: m, open: open, snap: snap, target: target}
		}, func(next, _ animSnap) {
			if !next.m.primed {
				heightAnim.Jump(0)
				prevSnap = next
				animInit = true
				return
			}
			if !animInit || !prevSnap.m.primed || prevSnap.m != next.m {
				heightAnim.Jump(next.target)
				prevSnap = next
				animInit = true
				return
			}
			if next.snap {
				if !heightAnim.Settled() || heightAnim.Peek() != next.target {
					heightAnim.Jump(next.target)
				}
				prevSnap = next
				return
			}
			if next.target != prevSnap.target {
				heightAnim.Animate(next.target, ui.Animation{Duration: duration, Ease: ease})
			}
			prevSnap = next
		})

		overflowMemo := ui.NewMemo(func() bool {
			return measureMemo.Get().overflow && expanded != nil
		})

		selectableMemo := ui.NewMemo(func() bool {
			m := measureMemo.Get()
			if !m.primed {
				return expanded == nil
			}
			overflow := m.overflow && expanded != nil
			if !overflow {
				return true
			}
			return readOpen() && settledSig.Get()
		})

		// Clamp clip height: bound the first folded paint via MaxHeight before
		// measurement, animate/clamp via Height while folded or transitioning,
		// and leave Height auto when resting open so native text geometry (e.g.
		// inherited letter spacing) determines the final height.
		clip.Style(s.Dynamic(func() s.Attr {
			m := measureMemo.Get()
			open := readOpen()
			if !m.primed {
				if !open {
					tok := tokens.Get()
					limit := float32(readLines()) * readFontSize(tok) * readLineHeight()
					return s.MaxHeight(limit)
				}
				return s.Attr{}
			}
			overflow := m.overflow && expanded != nil
			if !overflow {
				return s.Attr{}
			}
			if open && settledSig.Get() {
				return s.Attr{}
			}
			h := heightAnim.Get()
			if h < m.full {
				return s.Height(h)
			}
			return s.Attr{}
		}))

		bodyTextStyle := s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.NoShrink(true),
				s.Font(readFont(tok)),
				s.FontSize(readFontSize(tok)),
				s.FontWeight(s.Regular),
				s.LineHeight(readLineHeight()),
			)
		})

		clip.Children(func() {
			ui.DynamicOn(selectableMemo.Get, func(sel bool) {
				var body ui.Element
				if dynamicValue {
					body = ui.Text(readValue)
				} else {
					body = ui.Text(staticValue)
				}
				body.PreserveSpaces().Style(bodyTextStyle)
				if sel {
					body.Selectable()
				} else {
					body.Unselectable()
				}
			})
		})

		var paintState fadePaintState
		var maskApplied bool
		ui.Watch(func() fadeWatchSnap {
			m := measureMemo.Get()
			tok := tokens.Get()
			bg := readFadeBG(tok)
			overflow := m.overflow && expanded != nil
			if !m.primed || !overflow {
				return fadeWatchSnap{}
			}
			open := readOpen()
			if open && settledSig.Get() {
				return fadeWatchSnap{}
			}
			h := heightAnim.Get()
			if h >= m.full {
				return fadeWatchSnap{}
			}
			fade := min(float32(1), (m.full-h)/max(1, m.fadeHeight))
			resolvedBG := resolveColor(tok.Native, bg)
			if resolvedBG.IsSet() && resolvedBG.A == 255 {
				return fadeWatchSnap{
					paint: fadePaintState{bg: bg, fade: fade, fadeHeight: m.fadeHeight},
				}
			}
			// Alpha-only mask using opaque control border coverage even when the
			// host overrides its canvas with a translucent color.
			start := max(float32(0), 1-m.fadeHeight/max(1, h))
			return fadeWatchSnap{
				maskOn:    true,
				maskFade:  fade,
				maskStart: start,
				maskColor: resolveColor(tok.Native, tok.Border.Control),
			}
		}, func(next, _ fadeWatchSnap) {
			if !clip.Valid() {
				return
			}
			if next.maskOn {
				maskApplied = true
				clip.Mask(ui.Mask{
					Image: ui.LinearGradient{
						Angle: 180,
						Stops: []ui.GradientStop{
							{Color: next.maskColor, At: 0},
							{Color: next.maskColor, At: next.maskStart},
							{Color: next.maskColor.Alpha(1 - next.maskFade), At: 1},
						},
					},
				})
			} else if maskApplied {
				maskApplied = false
				clip.Mask()
			}
			if paintState != next.paint {
				paintState = next.paint
				clip.Repaint()
			}
		})

		clip.DrawOver(func(p *ui.Painter, r ui.Rect) {
			st := paintState
			if st.fade <= 0 || !st.bg.IsSet() {
				return
			}
			bg := resolveColor(p.Theme(), st.bg)
			if bg.A != 255 {
				return
			}
			h := min(st.fadeHeight, r.H)
			if h <= 0 {
				return
			}
			r.Y, r.H = r.Y+r.H-h, h
			p.FillGradient(r, ui.LinearGradient{From: s.Transparent, To: bg.Alpha(st.fade), Angle: 180}, 0)
		})

		ui.Show(overflowMemo.Get, func() {
			moreMemo := ui.NewMemo(readMore)
			lessMemo := ui.NewMemo(readLess)
			labelMemo := ui.NewMemo(func() string {
				if readOpen() {
					return lessMemo.Get()
				}
				return moreMemo.Get()
			})

			// One geometric progress keeps the label crossfade and chevron rotation
			// synchronized with the clip height, including mid-flight reversals and
			// reduced motion.
			progressFn := func() float32 {
				m := measureMemo.Get()
				if !m.primed {
					if readOpen() {
						return 1
					}
					return 0
				}
				if readOpen() && settledSig.Get() {
					return 1
				}
				denom := m.full - m.preview
				if denom <= 0 {
					if readOpen() {
						return 1
					}
					return 0
				}
				return max(float32(0), min(1, (heightAnim.Get()-m.preview)/denom))
			}

			labelWidthMemo := ui.NewMemo(func() float32 {
				tok := tokens.Get()
				_ = c.Locale()
				_ = c.Zoom()
				more, less := moreMemo.Get(), lessMemo.Get()
				attr := s.Of(s.Font(tok.Typography.UIFont), s.FontSize(tok.Typography.Label))
				mw := c.ShapeText(more, attr, 0).Width
				lw := c.ShapeText(less, attr, 0).Width
				return max(mw, lw)
			})

			b := button.Button(labelMemo.Get, button.Options{
				Style: button.Style{
					Variant:          button.Quiet,
					Size:             button.Small,
					ReduceMotion:     o.ReduceMotion,
					ReduceMotionFunc: o.ReduceMotionFunc,
				},
				Content: func() {
					ui.Box().Style(s.Dynamic(func() s.Attr {
						return s.Width(labelWidthMemo.Get())
					})).Children(func() {
						labelStyle := s.Dynamic(func() s.Attr {
							return s.FontSize(tokens.Get().Typography.Label)
						})
						// Reserve the wider label; only the button exposes a name.
						ui.Text(moreMemo.Get).Style(
							labelStyle,
							ui.LiveOpacity(func() float32 { return 1 - progressFn() }),
						).AccessHidden(true)
						ui.Text(lessMemo.Get).Style(
							s.Position(s.Absolute),
							s.InsetStart(0),
							s.Top(0),
							labelStyle,
							ui.LiveOpacity(progressFn),
						).AccessHidden(true)
					})
					ui.Icon(icons.ChevronDown()).Style(
						s.Size(12, 12),
						ui.LivePose(func() s.Transform {
							return s.Transform{Rotate: 180 * progressFn()}
						}),
					)
				},
			})
			b.Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				borderW := float32(0)
				if tok.Traits.StrongBorders {
					borderW = theme.BorderWidthBase
				}
				return s.Of(
					s.AlignSelf(s.Start),
					s.Padding(2, 4),
					s.MarginStart(-4),
					s.Gap(5),
					s.BorderWidth(borderW),
					s.TextColor(tok.Text.Muted),
					s.Hover(s.TextColor(tok.Action.OnGhost)),
					s.Pressed(s.TextColor(tok.Action.OnGhost)),
					s.Disabled(s.TextColor(tok.Disabled.Text)),
				)
			})).Expanded(readOpen)

			var pressed, hadFocus, reject bool
			// A release outside the button produces no click. A keyboard
			// activation can arrive before the pending release cleanup.
			b.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputKeyDown || ev.Kind == ui.InputKeyUp && ev.Key == ui.KeySpace {
					reject = false
				}
			})
			b.OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					pressed = ev.Button == 0
					hadFocus = pressed && ui.Untrack(b.Focused)
					reject = false
				case ui.PointerRelease:
					if ev.Button == 0 && (!pressed || (hadFocus && !ui.Untrack(b.Focused))) {
						reject = true
						c.Post(func() { reject = false })
					}
					pressed = false
				case ui.PointerCancel:
					pressed, reject = false, false
				}
			})
			b.OnClick(func() {
				if reject {
					reject = false
					return
				}
				if probe.peekDisabled() || expanded == nil {
					return
				}
				expanded.Set(!expanded.Peek())
			})
		})
	})

	return root
}

func textShapeAttr(family string, size, leading float32) s.Attr {
	if family != "" {
		return s.Of(s.Font(family), s.FontSize(size), s.FontWeight(s.Regular), s.LineHeight(leading))
	}
	return s.Of(s.FontSize(size), s.FontWeight(s.Regular), s.LineHeight(leading))
}

func positive(v, fallback float32) float32 {
	if v <= 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return fallback
	}
	return v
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

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if fn != nil {
		return motion.Reduced(fn)
	}
	return motion.Reduced(local)
}

func resolveColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
}

type scopeProbe struct {
	sentinel      ui.Element
	disabledSize  ui.Reader[ui.Size]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool
}

type scopedTokensReader struct {
	base     ui.Reader[*theme.Tokens]
	override *ui.Signal[*ui.Theme]
}

// Get reads the nearest theme tokens and tracks dependencies.
func (r scopedTokensReader) Get() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Get()
}

// Peek reads the nearest theme tokens without subscribing.
func (r scopedTokensReader) Peek() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Peek(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Peek()
}

func attachScopeProbe(c *ui.Context, host ui.Element) *scopeProbe {
	p := &scopeProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() { p.alive = false })
	var probeBox ui.Element
	host.Children(func() {
		probeBox = ui.Box().
			Style(probeOverlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	// Size publishes inherited availability after layout. The singular
	// pose also answers input that arrives before the next layout.
	probeBox.Children(func() {
		p.sentinel = ui.Box().Style(s.Position(s.Absolute), s.Size(0),
			s.Disabled(s.Width(1), s.Pose(s.Transform{SkewX: 45, SkewY: 45}))).
			PassThrough(true).IgnoreInput(true).AccessHidden(true)
	})
	p.disabledSize = p.sentinel.Size()

	// Recheck the live scope at delivery so a theme change and reversal
	// between paints cannot publish an obsolete override.
	readOverride := func() *ui.Theme {
		var nt *ui.Theme
		if probeBox.Valid() {
			probeBox.Children(func() { nt = ui.Untrack(c.Theme) })
		}
		base := p.baseTokens.Peek()
		if nt == nil || (base != nil && base.Native != nil && *nt == *base.Native) {
			return nil
		}
		if prev := p.overrideTheme.Peek(); prev != nil && *prev == *nt {
			return prev
		}
		return nt
	}
	var queued bool
	probeBox.Draw(func(*ui.Painter, ui.Rect) {
		if !p.alive || queued || readOverride() == p.overrideTheme.Peek() {
			return
		}
		queued = true
		c.Post(func() {
			queued = false
			if p.alive && probeBox.Valid() {
				if nt := readOverride(); nt != p.overrideTheme.Peek() {
					if nt != nil {
						cp := *nt
						nt = &cp
					}
					p.overrideTheme.Set(nt)
				}
			}
		})
	})
	return p
}

func (p *scopeProbe) tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

func (p *scopeProbe) getDisabled() bool {
	if p == nil {
		return false
	}
	return p.disabledSize.Get().Width > 0
}

func (p *scopeProbe) peekDisabled() bool {
	if p == nil {
		return false
	}
	if !p.alive || !p.sentinel.Valid() {
		return true
	}
	_, _, ok := p.sentinel.WindowToLocal(0, 0)
	return !ok
}
