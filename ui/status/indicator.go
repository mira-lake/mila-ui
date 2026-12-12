package status

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// IndicatorSize is the circular status marker diameter in device-independent pixels.
const IndicatorSize float32 = 24

const symbolRevealDuration = 160 * time.Millisecond

// State is a caller-supplied fact, not a selection or an execution command.
// Zero and unrecognized values display an unknown state, never completion.
type State uint8

const (
	StatusUnknown State = iota
	StatusPending
	StatusRunning
	StatusDone
	StatusFailed
)

// StateSource is any static or reactive source of a [State].
type StateSource interface {
	State | func() State | *ui.Signal[State] | *ui.Memo[State] | *ui.Async[State]
}

func stateSource[V StateSource](v V) (read func() State, dynamic bool, initial State) {
	switch x := any(v).(type) {
	case State:
		return func() State { return x }, false, x
	case func() State:
		if x == nil {
			return func() State { return StatusUnknown }, false, StatusUnknown
		}
		m := ui.NewMemo(x)
		return m.Get, true, m.Peek()
	case *ui.Signal[State]:
		if x == nil {
			return func() State { return StatusUnknown }, false, StatusUnknown
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[State]:
		if x == nil {
			return func() State { return StatusUnknown }, false, StatusUnknown
		}
		return x.Get, true, x.Peek()
	case *ui.Async[State]:
		if x == nil {
			return func() State { return StatusUnknown }, false, StatusUnknown
		}
		return x.Get, true, x.Peek()
	default:
		return func() State { return StatusUnknown }, false, StatusUnknown
	}
}

func optState(static State, fn func() State) (read func() State, dynamic bool, initial State) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() State { return static }, false, static
}

// StatusIndicatorOptions supplies one noninteractive task or operation status.
// Label is optional caller-localized task text; without it the state name shows.
// ReduceMotion additionally disables motion for this instance. System reduced
// motion is always respected. The host owns the state and any real operation.
// Reactive *Func overrides take precedence over their static counterparts.
type StatusIndicatorOptions struct {
	State            State
	StateFunc        func() State
	Label            string
	LabelFunc        func() string
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

// StatusIndicator presents a fixed-size circular marker with wrapping text.
// Running uses the shared arc-glow spinner. A visible marker entering Done
// gently reveals the check.
// Motion never advances state, dispatches work or claims an authoritative result.
// This is a status, not a checkbox, button or numerical progress bar.
func StatusIndicator(o StatusIndicatorOptions) ui.Element {
	c := ui.Current()
	readState, stateDyn, initState := optState(o.State, o.StateFunc)
	readLabel, labelDyn, initLabel := optString(o.Label, o.LabelFunc)

	curState := func() State {
		if stateDyn {
			return readState()
		}
		return initState
	}
	curLabel := func() string {
		if labelDyn {
			return readLabel()
		}
		return initLabel
	}

	nameFn := func() string {
		st := curState()
		stateText := st.TextIn(c)
		if lbl := curLabel(); lbl != "" {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "indicatorAccessible", map[string]any{"label": lbl, "state": stateText})
		}
		return stateText
	}

	row := ui.Row().Style(
		s.MinWidth(0),
		s.Align(s.Start),
		s.Gap(theme.SpaceControl),
	).Role(ui.RoleStatus).Label(nameFn)

	probe := attachHostProbe(row, false, nil, nil)
	tokens := probe.Tokens()

	row.Children(func() {
		// The 24-DIP marker keeps every phase aligned with ordinary body text.
		marker := ui.Box().Key("marker").Style(
			s.Width(IndicatorSize),
			s.Height(IndicatorSize),
			s.NoShrink(true),
			s.Radius(theme.RadiusPill),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Background(curState().tone(*tok).Surface)
			}),
		).AccessHidden(true)

		SymbolWith(marker, SymbolOptions{
			State:            o.State,
			StateFunc:        o.StateFunc,
			GlyphFunc:        func() *ui.SVG { return curState().Glyph() },
			ColorFunc:        func() s.Color { return curState().tone(*tokens.Get()).Mark },
			Size:             theme.IconDefault,
			ReduceMotion:     o.ReduceMotion,
			ReduceMotionFunc: o.ReduceMotionFunc,
		})

		if labelDyn {
			ui.Text(func() string {
				if lbl := curLabel(); lbl != "" {
					return lbl
				}
				return curState().TextIn(c)
			}).Style(
				s.MinWidth(0),
				s.Grow(1),
				s.LineHeight(1.6),
				s.Dynamic(func() s.Attr {
					return s.FontSize(tokens.Get().Typography.Body)
				}),
			).AccessHidden(true)
		} else if initLabel != "" {
			ui.Text(initLabel).Style(
				s.MinWidth(0),
				s.Grow(1),
				s.LineHeight(1.6),
				s.Dynamic(func() s.Attr {
					return s.FontSize(tokens.Get().Typography.Body)
				}),
			).AccessHidden(true)
		} else {
			ui.Text(func() string {
				return curState().TextIn(c)
			}).Style(
				s.MinWidth(0),
				s.Grow(1),
				s.LineHeight(1.6),
				s.Dynamic(func() s.Attr {
					return s.FontSize(tokens.Get().Typography.Body)
				}),
			).AccessHidden(true)
		}
	})
	return row
}

var states = [...]struct {
	key   string
	glyph func() *ui.SVG
}{
	StatusUnknown: {"indicatorUnknown", icons.Minus},
	StatusPending: {"indicatorPending", icons.Clock},
	StatusRunning: {"indicatorRunning", icons.LoaderCircle},
	StatusDone:    {"indicatorDone", icons.Check},
	StatusFailed:  {"indicatorFailed", icons.X},
}

func (st State) normalized() State {
	if int(st) >= len(states) {
		return StatusUnknown
	}
	return st
}

// Text returns the state name in the current window's locale (or the library
// default locale outside a window).
func (st State) Text() string {
	return st.TextIn(currentContextOrNil())
}

// TextIn returns the state name in c's locale (or the library default locale
// when c is nil).
func (st State) TextIn(c *ui.Context) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(c), states[st.normalized()].key, nil)
}

// Glyph returns the shared read-only status icon.
func (st State) Glyph() *ui.SVG { return states[st.normalized()].glyph() }

// Color returns the state's marker color in the current theme without creating
// a reactive subscription. Inside reactive bindings, prefer [State.ColorForTokens].
func (st State) Color() s.Color {
	if currentContextOrNil() == nil {
		return st.ColorForTokens(theme.TokensFor(nil))
	}
	return st.ColorForTokens(*theme.TokensOf().Peek())
}

// ColorForTokens returns the state's marker color for tok.
func (st State) ColorForTokens(tok theme.Tokens) s.Color {
	return st.tone(tok).Mark
}

func (st State) tone(tok theme.Tokens) theme.Tone {
	switch st.normalized() {
	case StatusRunning:
		tone := tok.Status.Info
		tone.Mark = tok.Action.InlineText
		return tone
	case StatusDone:
		return tok.Status.Success
	case StatusFailed:
		return tok.Status.Danger
	default:
		return tok.Status.Neutral
	}
}

// SymbolOptions configures a decorative status symbol mounted inside a caller's
// marker element via [SymbolWith]. Reactive *Func overrides take precedence over
// their static counterparts. When both Glyph/GlyphFunc and Text/TextFunc are
// empty, the state's default glyph is rendered.
type SymbolOptions struct {
	State            State
	StateFunc        func() State
	Glyph            *ui.SVG
	GlyphFunc        func() *ui.SVG
	Text             string
	TextFunc         func() string
	Color            s.Color
	ColorFunc        func() s.Color
	Size             float32
	SizeFunc         func() float32
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

// Symbol builds a decorative status glyph or text inside marker. The caller
// owns marker geometry. Running spins and Done reveals its check unless reduced
// is true or the system requests reduced motion. When glyph is nil and text is
// empty, state's default glyph is used. No animation changes the supplied status.
func Symbol[V StateSource, S ui.StringValue, C s.ColorValue, B ui.BoolValue](
	marker ui.Element, state V, glyph *ui.SVG, text S, color C, size float32, reduced B,
) {
	readState, stateDyn, initState := stateSource(state)
	readText, textDyn, initText := stringSource(text)
	readColor, colorDyn, initColor := colorSource(color)
	readRed, redDyn, initRed := boolSource(reduced)

	o := SymbolOptions{
		State:        initState,
		Glyph:        glyph,
		Text:         initText,
		Color:        initColor,
		Size:         size,
		ReduceMotion: initRed,
	}
	if stateDyn {
		o.StateFunc = readState
	}
	if textDyn {
		o.TextFunc = readText
	}
	if colorDyn {
		o.ColorFunc = readColor
	}
	if redDyn {
		o.ReduceMotionFunc = readRed
	}
	SymbolWith(marker, o)
}

// The marker observes the transition even when its check canvas is absent.
// Each canvas owns its repaint timer so changing branches cancels pending work.
type completionReveal struct {
	start time.Time
	pace  ui.Reader[motion.FramePace]
}

func markerMotion(state State, dynamic, local bool, fn func() bool) ui.Reader[bool] {
	// Only a running marker or a change to Done can start motion.
	if !dynamic && state != StatusRunning {
		return motion.Reduced(true)
	}
	return combineReduce(local, fn)
}

func watchCompletion(marker ui.Element, probe *hostProbe, readState func() State, dynamic bool, reduced ui.Reader[bool]) *completionReveal {
	if !dynamic {
		return nil
	}
	reveal := &completionReveal{pace: motion.PaceOf(motion.CadenceInteractive)}

	c := ui.Current()
	inView := marker.InView(ui.InViewOptions{})
	ui.Watch(func() bool {
		red := reduced.Get()
		hidden := c.WindowHidden().Get()
		active := c.WindowActive().Get()
		visible := inView.Get()
		return visible && active && !hidden && !red
	}, func(available, _ bool) {
		if !available {
			reveal.start = time.Time{}
		}
	})

	initialized := false
	ui.Watch(readState, func(next, _ State) {
		reveal.start = time.Time{}
		if initialized && next == StatusDone && inView.Peek() && c.WindowActive().Peek() &&
			!c.WindowHidden().Peek() && !reduced.Peek() && !probe.Peek() {
			reveal.start = c.Now()
		}
		initialized = true
	})
	return reveal
}

func (reveal *completionReveal) progress(p *ui.Painter, timer *paintutil.RepaintTimer, duration time.Duration) float32 {
	if !reveal.start.IsZero() {
		elapsed := p.Now().Sub(reveal.start)
		if elapsed < duration {
			timer.Request(p, motion.BoundedFrameDelay(reveal.pace.Peek().EffectiveFPS(p.Accelerated()), 0))
			return ui.EaseOut(float32(max(0, elapsed)) / float32(duration))
		}
		reveal.start = time.Time{}
	}
	timer.Cancel()
	return 1
}

// SymbolWith builds a decorative status glyph or text inside marker with full
// reactive *Func option overrides.
func SymbolWith(marker ui.Element, o SymbolOptions) {
	if !marker.Valid() {
		return
	}
	c := ui.Current()
	readState, stateDyn, initState := optState(o.State, o.StateFunc)
	readGlyph, glyphDyn, initGlyph := optSVG(o.Glyph, o.GlyphFunc)
	readText, textDyn, initText := optString(o.Text, o.TextFunc)
	readColor, colorDyn, initColor := optColor(o.Color, o.ColorFunc)
	readSize, sizeDyn, initSize := optFloat32(o.Size, o.SizeFunc)
	reduced := markerMotion(initState, stateDyn, o.ReduceMotion, o.ReduceMotionFunc)

	curState := func() State {
		if stateDyn {
			return readState()
		}
		return initState
	}
	curGlyph := func() *ui.SVG {
		if glyphDyn {
			return readGlyph()
		}
		return initGlyph
	}
	curText := func() string {
		if textDyn {
			return readText()
		}
		return initText
	}
	curColor := func() s.Color {
		if colorDyn {
			return readColor()
		}
		return initColor
	}
	curSize := func() float32 {
		if sizeDyn {
			return readSize()
		}
		return initSize
	}

	probe := attachHostProbe(marker, false, nil, nil)
	if !probe.Mounted() {
		return
	}
	tokens := probe.Tokens()
	completion := watchCompletion(marker, probe, readState, stateDyn, reduced)

	type branchKind uint8
	const (
		branchStatic branchKind = iota
		branchRunningSpinner
		branchRunningTransparent
	)

	branchMemo := ui.NewMemo(func() branchKind {
		st := curState()
		red := reduced.Get()
		tok := tokens.Get()
		col := resolveColor(tok.Native, curColor())
		if st == StatusRunning && !red {
			if !col.IsSet() || col.A == 0 {
				return branchRunningTransparent
			}
			return branchRunningSpinner
		}
		return branchStatic
	})

	marker.Children(func() {
		ui.DynamicOn(branchMemo.Get, func(kind branchKind) {
			switch kind {
			case branchRunningTransparent:
				ui.Box().Style(s.Dynamic(func() s.Attr {
					sz := curSize()
					return s.Of(s.Width(sz), s.Height(sz), s.NoShrink(true))
				})).PassThrough(true).IgnoreInput(true).AccessHidden(true)
			case branchRunningSpinner:
				orbit := spinner.Spinner(spinner.Options{
					ColorFunc: func() s.Color {
						tok := tokens.Get()
						col := resolveColor(tok.Native, curColor())
						return theme.WithAlpha8(col, 255)
					},
				}).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					sz := curSize()
					col := resolveColor(tok.Native, curColor())
					alpha := float32(1)
					if col.A < 255 {
						alpha = float32(col.A) / 255
					}
					return s.Of(s.Width(sz), s.Height(sz), s.NoShrink(true), s.Opacity(alpha))
				})).PassThrough(true).IgnoreInput(true).AccessHidden(true)
				_ = orbit
			default:
				canvas := ui.Box().Style(s.Dynamic(func() s.Attr {
					sz := curSize()
					return s.Of(s.Width(sz), s.Height(sz), s.NoShrink(true))
				})).PassThrough(true).IgnoreInput(true).AccessHidden(true)
				var timer *paintutil.RepaintTimer
				if completion != nil {
					timer = paintutil.NewRepaintTimer(canvas)
				}

				// Repaint canvas when non-branch presentation inputs change.
				initEff := false
				ui.Effect(func() {
					_ = curState()
					_ = curGlyph()
					_ = curText()
					_ = curColor()
					_ = curSize()
					_ = tokens.Get()
					_ = reduced.Get()
					if completion != nil {
						_ = completion.pace.Get()
					}
					if initEff && canvas.Valid() {
						canvas.Repaint()
					}
					initEff = true
				})

				canvas.Draw(func(p *ui.Painter, r ui.Rect) {
					st := ui.Untrack(curState)
					txt := ui.Untrack(curText)
					gl := ui.Untrack(curGlyph)
					if gl == nil && txt == "" {
						gl = st.Glyph()
					}
					tok := resolvePaintTokens(tokens.Peek(), p.Theme())
					col := resolveColor(p.Theme(), ui.Untrack(curColor))
					if !col.IsSet() || col.A == 0 {
						if completion != nil {
							completion.start = time.Time{}
							timer.Cancel()
						}
						return
					}

					reveal := float32(1)
					if completion != nil {
						if st != StatusDone || p.Disabled() || reduced.Peek() || p.ReduceMotion() || !paintutil.PaintActive(c, r, p.Visible()) {
							completion.start = time.Time{}
						}
						reveal = completion.progress(p, timer, symbolRevealDuration)
					}

					scale := float32(1)
					paintCol := col
					if st == StatusDone && reveal < 1 {
						scale = 0.85 + 0.15*reveal
						baseAlpha := float32(col.A) / 255
						paintCol = col.Alpha(baseAlpha * (0.5 + 0.5*reveal))
					}

					if txt != "" {
						var font string
						if tok.Native != nil {
							font = tok.Native.Font
						}
						attr := s.Of(s.FontSize(tok.Typography.Body), s.FontWeight(s.Semibold))
						if font != "" {
							attr = s.Of(s.Font(font), s.FontSize(tok.Typography.Body), s.FontWeight(s.Semibold))
						}
						layout := p.ShapeText(txt, attr, 0)
						tx := r.X + (r.W-layout.Width)/2
						ty := r.Y + (r.H-layout.Height)/2
						if scale < 1 {
							cx, cy := r.X+r.W/2, r.Y+r.H/2
							p.Transform(ui.Scaling(scale, scale).Around(cx, cy), func() {
								p.Text(layout, tx, ty, paintCol)
							})
						} else {
							p.Text(layout, tx, ty, paintCol)
						}
						return
					}
					if gl != nil {
						w := r.W * scale
						h := r.H * scale
						iconRect := ui.Rect{
							X: r.X + (r.W-w)/2,
							Y: r.Y + (r.H-h)/2,
							W: w,
							H: h,
						}
						p.Icon(gl, iconRect, paintCol)
					}
				})
			}
		})
	})
}
