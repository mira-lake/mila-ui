package status

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	// StatusUnknown represents an unknown or unrecognized status.
	StatusUnknown State = iota
	// StatusPending represents a queued or waiting item.
	StatusPending
	// StatusRunning represents an actively executing item.
	StatusRunning
	// StatusDone represents a completed item.
	StatusDone
	// StatusFailed represents a failed item.
	StatusFailed
)

// StatusIndicatorOptions supplies optional presentation settings for
// [StatusIndicator]. Label is optional caller-localized task text; without it
// the state name shows. System and scoped reduced motion are always respected.
// The host owns the state and any real operation.
type StatusIndicatorOptions struct {
	Label prop.Text
}

// StatusIndicator presents a fixed-size circular marker with wrapping text.
// Running uses the shared arc-glow spinner. A visible marker entering Done
// gently reveals the check. A nil state getter defaults to [StatusUnknown].
// Motion never advances state, dispatches work or claims an authoritative result.
// This is a status, not a checkbox, button or numerical progress bar.
func StatusIndicator(state func() State, o StatusIndicatorOptions) ui.Element {
	c := ui.Current()
	readState := state
	if readState == nil {
		readState = func() State { return StatusUnknown }
	}

	nameFn := func() string {
		st := readState()
		stateText := st.TextIn(c)
		if lbl := prop.ReadText(o.Label); lbl != "" {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "indicatorAccessible", map[string]any{"label": lbl, "state": stateText})
		}
		return stateText
	}

	row := ui.Row().Style(
		s.MinWidth(0),
		s.Align(s.Start),
		s.Gap(theme.SpaceControl),
	).Role(ui.RoleStatus).Label(nameFn)

	tokens := paintutil.ObserveTheme(row)

	row.Children(func() {
		// The 24-DIP marker keeps every phase aligned with ordinary body text.
		marker := ui.Box().Key("marker").Style(
			s.Width(IndicatorSize),
			s.Height(IndicatorSize),
			s.NoShrink(true),
			s.Radius(theme.RadiusPill),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(func() s.Color {
				return readState().tone(*tokens.Get()).Surface
			}),
		).AccessHidden(true)

		Symbol(marker, state, SymbolOptions{
			Glyph: func() *ui.SVG { return readState().Glyph() },
			Color: func() s.Color { return readState().tone(*tokens.Get()).Mark },
			Size:  theme.IconDefault,
		})

		ui.Text(func() string {
			if lbl := prop.ReadText(o.Label); lbl != "" {
				return lbl
			}
			return readState().TextIn(c)
		}).Style(s.MinWidth(0), s.Grow(1), s.LineHeight(1.6), paintutil.BodySize(tokens)).AccessHidden(true)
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
	return st.TextIn(mount.CurrentOrNil())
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
	if mount.CurrentOrNil() == nil {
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
// marker element via [Symbol]. When both Glyph and Text evaluate empty, the
// state's default glyph is rendered.
type SymbolOptions struct {
	Glyph func() *ui.SVG
	Text  prop.Text
	Color func() s.Color
	Size  float32
}

// The marker observes the transition even when its check canvas is absent.
// Each canvas owns its repaint timer so changing branches cancels pending work.
type completionReveal struct {
	start time.Time
	pace  ui.Reader[motion.FramePace]
}

func watchCompletion(marker ui.Element, readState func() State, dynamic bool, reduced ui.Reader[bool]) *completionReveal {
	if !dynamic {
		return nil
	}
	reveal := &completionReveal{pace: motion.PaceOf(motion.CadenceInteractive)}

	c := ui.Current()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	inView := marker.InView(ui.InViewOptions{})
	markerDis := paintutil.DisabledProbe(marker)
	ui.OnCleanup(func() { markerDis = ui.Element{} })
	ui.Watch(func() bool {
		red := reduced.Get()
		hidden := winHidden.Get()
		active := winActive.Get()
		visible := inView.Get()
		return visible && active && !hidden && !red
	}, func(available, _ bool) {
		if !available {
			reveal.start = time.Time{}
		}
	})

	initialized := false
	readers.WatchInt(func() int {
		_ = winHidden.Get()
		return int(readState())
	}, func(next, _ int) {
		reveal.start = time.Time{}
		if initialized && State(next) == StatusDone && inView.Peek() && winActive.Peek() &&
			!winHidden.Peek() && !reduced.Peek() && !paintutil.DisabledNow(marker, markerDis) {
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

// Symbol builds a decorative status glyph or text inside marker. The caller
// owns marker geometry. Running spins and Done reveals its check unless reduced
// motion is active. When Glyph is nil (or returns nil) and Text is empty, the
// state's default glyph is used. A nil state getter defaults to [StatusUnknown].
// No animation changes the supplied status.
func Symbol(marker ui.Element, state func() State, o SymbolOptions) {
	if !marker.Valid() {
		return
	}
	stateDyn := state != nil
	readState := state
	if readState == nil {
		readState = func() State { return StatusUnknown }
	}
	readGlyph := o.Glyph
	if readGlyph == nil {
		readGlyph = func() *ui.SVG { return nil }
	}
	readColor := o.Color
	if readColor == nil {
		readColor = func() s.Color { return s.Color{} }
	}

	var reduced ui.Reader[bool]
	if stateDyn {
		reduced = motion.Reduced(false)
	}

	c := ui.Current()
	tokens := paintutil.ObserveTheme(marker)
	completion := watchCompletion(marker, readState, stateDyn, reduced)

	const (
		branchStatic = iota
		branchRunningSpinner
		branchRunningTransparent
	)

	readBranch := func() int {
		st := readState()
		red := reduced == nil || reduced.Get()
		tok := tokens.Get()
		col := paintutil.Color(tok.Native, readColor())
		if st == StatusRunning && !red {
			if !col.IsSet() || col.A == 0 {
				return branchRunningTransparent
			}
			return branchRunningSpinner
		}
		return branchStatic
	}

	// Text and Link can be passed as markers but cannot contain a glyph.
	defer func() {
		if r := recover(); r != nil {
			if msg, ok := r.(string); !ok || !strings.HasPrefix(msg, "ui: elements go inside a RichText, not a Text:") {
				panic(r)
			}
		}
	}()
	marker.Children(func() {
		mount.KeyedInt(readBranch, func(kind int) {
			switch kind {
			case branchRunningSpinner:
				spinner.Spinner(spinner.Options{
					Color: func() s.Color {
						tok := tokens.Get()
						col := paintutil.Color(tok.Native, readColor())
						return theme.WithAlpha8(col, 255)
					},
				}).Style(
					s.Width(o.Size),
					s.Height(o.Size),
					s.NoShrink(true),
					s.Opacity(func() float32 {
						tok := tokens.Get()
						col := paintutil.Color(tok.Native, readColor())
						if col.A < 255 {
							return float32(col.A) / 255
						}
						return 1
					}),
				).PassThrough(true).IgnoreInput(true).AccessHidden(true)
			default:
				canvas := ui.Box().Style(
					s.Width(o.Size),
					s.Height(o.Size),
					s.NoShrink(true),
				).PassThrough(true).IgnoreInput(true).AccessHidden(true)
				if kind == branchRunningTransparent {
					return
				}
				var timer *paintutil.RepaintTimer
				if completion != nil {
					timer = paintutil.NewRepaintTimer(canvas)
				}

				// Repaint canvas when non-branch presentation inputs change.
				initEff := false
				ui.Effect(func() {
					_ = readState()
					_ = readGlyph()
					_ = prop.ReadText(o.Text)
					_ = readColor()
					_ = tokens.Get()
					if reduced != nil {
						_ = reduced.Get()
					}
					if completion != nil {
						_ = completion.pace.Get()
					}
					if initEff && canvas.Valid() {
						canvas.Repaint()
					}
					initEff = true
				})

				canvas.Draw(func(p *ui.Painter, r ui.Rect) {
					st := readers.UntrackValue(readState)
					txt := readers.PeekText(o.Text)
					gl := readers.UntrackValue(readGlyph)
					if gl == nil && txt == "" {
						gl = st.Glyph()
					}
					tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
					col := paintutil.Color(p.Theme(), readers.UntrackValue(readColor))
					if !col.IsSet() || col.A == 0 {
						if completion != nil {
							completion.start = time.Time{}
							timer.Cancel()
						}
						return
					}

					reveal := float32(1)
					if completion != nil {
						if st != StatusDone || p.Disabled() || (reduced != nil && reduced.Peek()) || p.ReduceMotion() || !paintutil.PaintActive(c, r, p.Visible()) {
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
