package status

import (
	"strings"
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
	// Unknown represents an unknown or unrecognized status.
	Unknown State = iota
	// Pending represents a queued or waiting item.
	Pending
	// Running represents an actively executing item.
	Running
	// Done represents a completed item.
	Done
	// Failed represents a failed item.
	Failed
)

// StatusIndicatorOptions supplies optional presentation settings for
// [Indicator]. Label is optional caller-localized task text; without it
// the state name shows. System and scoped reduced motion are always respected.
// The host owns the state and any real operation.
type StatusIndicatorOptions struct {
	// Label supplies optional caller-localized task text shown beside the status marker.
	Label prop.Text
}

// Indicator presents a fixed-size circular marker with wrapping text.
// Running uses the shared arc-glow spinner. A visible marker entering Done
// gently reveals the check. A nil state getter defaults to [Unknown].
// Motion never advances state, dispatches work or claims an authoritative result.
// This is a status, not a checkbox, button or numerical progress bar.
func Indicator(state func() State, o StatusIndicatorOptions) ui.Element {
	c := ui.Current()
	readState := state
	if readState == nil {
		readState = func() State { return Unknown }
	}

	nameFn := func() string {
		st := readState()
		stateText := st.textIn(c)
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
				return readState().tone(tokens.Get()).Surface
			}),
		).AccessHidden(true)

		Symbol(marker, state, SymbolOptions{})

		ui.Text(func() string {
			if lbl := prop.ReadText(o.Label); lbl != "" {
				return lbl
			}
			return readState().textIn(c)
		}).Style(s.MinWidth(0), s.Grow(1), s.LineHeight(1.6), paintutil.BodySize(tokens)).AccessHidden(true)
	})
	return row
}

var stateGlyphs = [...]func() *ui.SVG{
	Unknown: icons.Minus,
	Pending: icons.Clock,
	Running: icons.LoaderCircle,
	Done:    icons.Check,
	Failed:  icons.X,
}

func (st State) normalized() State {
	if int(st) >= len(stateGlyphs) {
		return Unknown
	}
	return st
}

func resolveTokens(tok *theme.Tokens) *theme.Tokens {
	if tok != nil {
		return tok
	}
	if mount.CurrentOrNil() != nil {
		return theme.TokensOf().Peek()
	}
	return theme.TokensPtrFor(nil)
}

// Text returns the state name in the current window's locale (or the library
// default locale outside a window).
func (st State) Text() string {
	return st.textIn(mount.CurrentOrNil())
}

func (st State) textIn(c *ui.Context) string {
	return i18n.StatusStateTextIn(c, uint8(st.normalized()))
}

// Glyph returns the shared read-only status icon.
func (st State) Glyph() *ui.SVG { return stateGlyphs[st.normalized()]() }

// Color returns the state's marker color for tok. When tok is nil, it falls
// back to the active window's scoped tokens without creating a reactive
// subscription (or default Light tokens outside a window). Inside reactive
// bindings, pass theme.TokensOf().Get().
func (st State) Color(tok *theme.Tokens) s.Color {
	return st.tone(resolveTokens(tok)).Mark
}

func (st State) tone(tok *theme.Tokens) theme.Tone {
	switch st.normalized() {
	case Running:
		tone := tok.Status.Info
		tone.Mark = tok.Action.InlineText
		return tone
	case Done:
		return tok.Status.Success
	case Failed:
		return tok.Status.Danger
	default:
		return tok.Status.Neutral
	}
}

// SymbolOptions configures a decorative status symbol mounted inside a caller's
// marker element via [Symbol]. When both Glyph and Text evaluate empty, the
// state's default glyph is rendered.
type SymbolOptions struct {
	// Glyph returns an optional caller-owned SVG glyph displayed inside the marker when Text evaluates empty.
	Glyph func() *ui.SVG
	// Text returns optional short text displayed inside the marker, taking precedence over Glyph when non-empty.
	Text prop.Text
	// Color returns the ink color for the rendered glyph, text, or spinner. A nil reader uses the state color.
	Color func() s.Color
	// Size sets the glyph or spinner diameter in DIPs. Non-positive or non-finite values use theme.IconDefault.
	Size float32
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
	gate := overlay.TrackAvailability(marker, nil, nil)
	// Only transitions between two visible, motion-enabled states can reveal
	// completion. Reduced motion needs no paint-time availability updates.
	const unavailable = -1
	initialized := false
	readers.WatchInt(func() int {
		if reduced.Get() {
			return unavailable
		}
		a := gate.Get()
		if !a.InView || a.Hidden || a.Inactive || a.Disabled {
			return unavailable
		}
		return int(readState())
	}, func(next, prev int) {
		reveal.start = time.Time{}
		if initialized && prev != unavailable && next == int(Done) {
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
// state's default glyph is used. A nil state getter defaults to [Unknown].
// No animation changes the supplied status.
func Symbol(marker ui.Element, state func() State, o SymbolOptions) {
	if !marker.Valid() {
		return
	}
	stateDyn := state != nil
	readState := state
	if readState == nil {
		readState = func() State { return Unknown }
	}
	readGlyph := o.Glyph
	if readGlyph == nil {
		readGlyph = func() *ui.SVG { return nil }
	}
	o.Size = uimath.FinitePositiveOr(o.Size, theme.IconDefault)
	// Own all probes and paint nodes even when the caller keeps the marker mounted.
	var content ui.Element
	// Text and Link can be passed as markers but cannot contain a glyph.
	defer func() {
		if r := recover(); r != nil {
			if msg, ok := r.(string); !ok || !strings.HasPrefix(msg, "ui: elements go inside a RichText, not a Text:") {
				panic(r)
			}
		}
	}()

	marker.Children(func() {
		content = ui.Box().Style(s.Size(o.Size), s.NoShrink(true), s.Overflow(s.Clip)).AccessHidden(true).PassThrough(true)
	})
	ui.OnCleanup(content.Remove)

	var reduced ui.Reader[bool]
	if stateDyn {
		reduced = motion.Reduced()
	}

	c := ui.Current()
	tokens := paintutil.ObserveTheme(content)
	readColor := func() s.Color {
		if o.Color != nil {
			return o.Color()
		}
		return readState().tone(tokens.Get()).Mark
	}
	completion := watchCompletion(content, readState, stateDyn, reduced)

	const (
		branchStatic = iota
		branchRunningSpinner
		branchRunningTransparent
	)

	readBranch := func() int {
		st := readState()
		if st != Running || reduced == nil || reduced.Get() {
			return branchStatic
		}
		col := paintutil.Color(tokens.Get().Native, readColor())
		if !col.IsSet() || col.A == 0 {
			return branchRunningTransparent
		}
		return branchRunningSpinner
	}

	content.Children(func() {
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

				type symbolTextShapeKey struct {
					text    string
					font    string
					size    float32
					weight  s.Weight
					scale   float32
					rtl     bool
					hasSys  bool
					textGen uint64
				}
				var (
					cachedTextKey symbolTextShapeKey
					cachedText    *ui.TextLayout
				)
				rtlReader := mount.WatchRTL(c, canvas)
				ui.OnCleanup(func() {
					cachedText = nil
					cachedTextKey = symbolTextShapeKey{}
				})

				// Repaint canvas when non-branch presentation inputs change.
				initEff := false
				ui.Effect(func() {
					_ = readState()
					if prop.ReadText(o.Text) == "" {
						_ = readGlyph()
					}
					if o.Color != nil {
						_ = o.Color()
					}
					_ = tokens.Get()
					_ = rtlReader.Get()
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
					tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
					col := st.tone(tok).Mark
					if o.Color != nil {
						col = readers.UntrackValue(o.Color)
					}
					col = paintutil.Color(p.Theme(), col)
					if !col.IsSet() || col.A == 0 {
						if completion != nil {
							completion.start = time.Time{}
							timer.Cancel()
						}
						return
					}

					reveal := float32(1)
					if completion != nil {
						if st != Done || p.Disabled() || (reduced != nil && reduced.Peek()) || p.ReduceMotion() || !paintutil.PaintActive(c, r, p.Visible()) {
							completion.start = time.Time{}
						}
						reveal = completion.progress(p, timer, symbolRevealDuration)
					}

					scale := float32(1)
					paintCol := col
					if st == Done && reveal < 1 {
						scale = 0.85 + 0.15*reveal
						baseAlpha := float32(col.A) / 255
						paintCol = col.Alpha(baseAlpha * (0.5 + 0.5*reveal))
					}

					if txt != "" {
						var font string
						if tok.Native != nil {
							font = tok.Native.Font
						}
						var (
							hasSys  bool
							textGen uint64
						)
						if sys := c.TextSystem(); sys != nil {
							hasSys = true
							textGen = sys.Generation()
						}
						key := symbolTextShapeKey{
							text:    txt,
							font:    font,
							size:    tok.Typography.Body,
							weight:  s.Semibold,
							scale:   p.Scale(),
							rtl:     rtlReader.Peek(),
							hasSys:  hasSys,
							textGen: textGen,
						}
						if cachedText == nil || cachedTextKey != key {
							attr := s.Of(s.FontSize(key.size), s.FontWeight(key.weight))
							if key.font != "" {
								attr = s.Of(s.Font(key.font), s.FontSize(key.size), s.FontWeight(key.weight))
							}
							cachedText = p.ShapeText(key.text, attr, 0)
							cachedTextKey = key
						}
						layout := cachedText
						if layout.Width > r.W {
							scale *= r.W / layout.Width
						}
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
					gl := readers.UntrackValue(readGlyph)
					if gl == nil {
						gl = st.Glyph()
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
