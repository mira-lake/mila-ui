package gauge

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/gaugecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	themepkg "github.com/mira-lake/mila-ui/ui/theme"
)

// Tone names a semantic meter color. Zero uses the theme's accent.
type Tone uint8

const (
	// Accent uses the theme's accent or focus ring color.
	Accent Tone = iota
	// Success uses the theme's success status color.
	Success
	// Warning uses the theme's warning status color.
	Warning
	// Danger uses the theme's danger status color.
	Danger
)

// GaugeThreshold starts a labelled band in the gauge's original units.
// The highest finite From reached wins, independently of slice order.
type GaugeThreshold struct {
	// From sets the inclusive lower bound in the gauge's original units where this band begins.
	From float64
	// Tone selects the semantic color used when this threshold band is active.
	Tone Tone
	// Label supplies the optional caller-localized caption displayed when this band is active.
	Label string
}

// Options describes one measured quantity, not task completion.
// Min and Max both nil or zero select 0..100. Other bounds must be finite and
// increasing with a finite span. Invalid bounds, nonfinite values and Unknown
// show an unavailable reading.
// Values are clamped to the range. Nil or empty Unit displays normalized
// percent; otherwise the reading uses original units. Decimals is clamped to
// 0..2. Size defaults to 144 DIPs (80..240); Compact uses an 18-DIP ring and
// inline readout instead. Label, Detail, Unit, and threshold labels are
// caller-localized. Configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
type Options struct {
	// Label supplies the primary caption and accessible name for the gauge.
	Label prop.Text
	// Detail supplies an optional secondary caption and accessible description.
	Detail prop.Text
	// Unit appends an original-unit suffix to the readout; empty displays a normalized percentage.
	Unit prop.Text
	// Min returns the lower bound of the gauge domain; when both Min and Max are zero or nil, bounds default to 0..100.
	Min prop.Float64
	// Max returns the upper bound of the gauge domain; must be finite and greater than Min.
	Max prop.Float64
	// Decimals sets fractional digits shown in the numeric readout, clamped to 0..2.
	Decimals int
	// Tone returns the base semantic meter color when no threshold band overrides it.
	Tone func() Tone
	// Thresholds returns optional value-ordered bands in original units that override Tone and display a band caption.
	Thresholds func() []GaugeThreshold
	// Size sets the full ring diameter in DIPs; zero, NaN, and Inf default to 144 DIPs, while other finite values (including negative values) clamp to 80..240 DIPs.
	Size float32
	// Compact renders an 18-DIP inline ring beside tabular figures instead of a full dial when true.
	Compact bool
	// Unknown marks the reading unavailable, showing a dash and neutral track instead of a numerical meter.
	Unknown prop.Bool
}

type gaugeTextKey struct {
	text    string
	font    string
	size    float32
	width   float32
	minimum float32
	weight  s.Weight
	tabular bool
	scale   float32
	rtl     bool
	hasSys  bool
	textGen uint64
}

type gaugeAttrKey struct {
	font    string
	body    float32
	caption float32
	valid   bool
}

type gaugeState struct {
	reading
	// Keep the exact last painted endpoint until the ring actually moves.
	endpoint, endpointValue float64
	atEndpoint              bool
	thresholds              []GaugeThreshold
	anim                    gaugecore.Motion
	hasPending              bool
	pendingAt               time.Time

	attrKey       gaugeAttrKey
	readoutAttr   s.Attr
	captionAttr   s.Attr
	readoutKey    gaugeTextKey
	readoutLayout *ui.TextLayout
	captionKey    gaugeTextKey
	captionLayout *ui.TextLayout
}

func gaugeTokenFont(tok *themepkg.Tokens) string {
	if tok != nil && tok.Native != nil {
		return tok.Native.Font
	}
	return ""
}

func gaugeShapeFont(tok *themepkg.Tokens, native *ui.Theme) string {
	if font := gaugeTokenFont(tok); font != "" {
		return font
	}
	if native != nil {
		return native.Font
	}
	return ""
}

// A constrained RTL line starts at the right of its layout box.
// Center the glyphs using their advance and the actual line origin.
func centerTextX(center float32, layout *ui.TextLayout) float32 {
	x := center - layout.Width/2
	if len(layout.Lines) > 0 {
		x -= layout.Lines[0].X
	}
	return x
}

func fitReadout(p *ui.Painter, key gaugeTextKey, natural *ui.TextLayout) *ui.TextLayout {
	if key.width == 0 || (natural.Width <= key.width && len(natural.Lines) <= 1) {
		return natural
	}
	size := key.size
	if natural.Width > key.width {
		size = max(key.minimum, size*(key.width-1)/natural.Width)
	}
	// Rounded glyph advances can exceed the estimate. Retry one size step
	// down, then try the minimum before accepting an ellipsis.
	layout := natural
	for _, candidate := range [...]float32{size, max(key.minimum, size-1), key.minimum} {
		attr := s.Of(gaugeTextAttr(key.font, candidate, key.weight, true), s.SingleLine(true), s.Ellipsis("…"))
		layout = p.ShapeText(key.text, attr, key.width)
		if !layout.Truncated || candidate == key.minimum || len(natural.Lines) > 1 {
			break
		}
	}
	return layout
}

func (st *gaugeState) shapeReadout(c *ui.Context, p *ui.Painter, tok *themepkg.Tokens, text string, size float32, compact, rtl bool) *ui.TextLayout {
	native := p.Theme()
	readoutAttr, _ := st.textAttrs(tok, native, size, compact)
	fontSize := min(float32(32), size*.22)
	weight := s.Semibold
	if compact {
		fontSize = tok.Typography.Body
		weight = s.Medium
	}
	key := gaugeTextKey{
		text:    text,
		font:    gaugeShapeFont(tok, native),
		size:    fontSize,
		weight:  weight,
		tabular: true,
		scale:   p.Scale(),
		rtl:     rtl,
	}
	if sys := c.TextSystem(); sys != nil {
		key.hasSys = true
		key.textGen = sys.Generation()
	}
	if !compact {
		// Leave a gap on either side of the text inside the six-DIP stroke.
		key.width = size - 14 - 2*themepkg.SpaceMicro
		key.minimum = min(fontSize, tok.Typography.Micro)
	}
	if st.readoutLayout == nil || st.readoutKey != key {
		natural := p.ShapeText(text, readoutAttr, 0)
		st.readoutLayout = fitReadout(p, key, natural)
		st.readoutKey = key
	}
	return st.readoutLayout
}

func (st *gaugeState) shapeCaption(c *ui.Context, p *ui.Painter, tok *themepkg.Tokens, text string, size float32, compact, rtl bool) *ui.TextLayout {
	native := p.Theme()
	_, captionAttr := st.textAttrs(tok, native, size, compact)
	key := gaugeTextKey{
		text:    text,
		font:    gaugeShapeFont(tok, native),
		size:    tok.Typography.Caption,
		weight:  s.Medium,
		tabular: false,
		scale:   p.Scale(),
		rtl:     rtl,
	}
	if sys := c.TextSystem(); sys != nil {
		key.hasSys = true
		key.textGen = sys.Generation()
	}
	if !compact {
		key.width = size - 2*themepkg.SpaceMicro
	}
	if st.captionLayout == nil || st.captionKey != key {
		st.captionLayout = p.ShapeText(text, captionAttr, key.width)
		st.captionKey = key
	}
	return st.captionLayout
}

func (st *gaugeState) textAttrs(tok *themepkg.Tokens, native *ui.Theme, size float32, compact bool) (readout, caption s.Attr) {
	key := gaugeAttrKey{
		font:    gaugeShapeFont(tok, native),
		body:    tok.Typography.Body,
		caption: tok.Typography.Caption,
		valid:   true,
	}
	if st.attrKey != key {
		st.attrKey = key
		fontSize := min(float32(32), size*.22)
		weight := s.Semibold
		if compact {
			fontSize = key.body
			weight = s.Medium
		}
		st.readoutAttr = gaugeTextAttr(key.font, fontSize, weight, true)
		st.captionAttr = s.Of(gaugeTextAttr(key.font, key.caption, s.Medium, false), s.SingleLine(true), s.Ellipsis("…"))
	}
	return st.readoutAttr, st.captionAttr
}

func resolveGaugeSize(raw float32) float32 {
	if raw == 0 || math.IsNaN(float64(raw)) || math.IsInf(float64(raw), 0) {
		return 144
	}
	return min(max(raw, 80), 240)
}

func gaugeTextAttr(font string, size float32, weight s.Weight, tabular bool) s.Attr {
	var attrs [4]s.Attr
	n := 0
	attrs[n] = s.FontSize(size)
	n++
	attrs[n] = s.FontWeight(weight)
	n++
	if font != "" {
		attrs[n] = s.Font(font)
		n++
	}
	if tabular {
		attrs[n] = s.FontFeatures("tnum")
		n++
	}
	return s.Of(attrs[:n]...)
}

// Gauge draws a complete clockwise ring starting at twelve o'clock. Ring,
// readout and band share a bounded, paint-only transition with no overshoot.
// Accessible meter metadata always exposes the current supplied fact.
func Gauge[V ui.FloatValue](value V, o Options) ui.Element {
	readVal, valDyn := readers.MemoFloat64(value)
	return mountGauge(readVal, valDyn, o)
}

func mountGauge(readValue func() float64, valDyn bool, o Options) ui.Element {
	c := ui.Current()
	tokens := themepkg.TokensOf()
	reduced := motion.Reduced()
	interactivePace := motion.PaceOf(motion.CadenceInteractive)
	size := resolveGaugeSize(o.Size)

	root := ui.Column().Style(
		s.MinWidth(0),
		s.Gap(themepkg.SpaceMicro),
		s.Align(s.Center),
	)
	rtlSig := mount.WatchRTL(c, root)

	applyAccessMeta := func(el ui.Element) {
		mount.BindLabel(el, o.Label)
		mount.BindDescription(el, o.Detail)
	}

	st := &gaugeState{}
	alive := true
	ui.OnCleanup(func() {
		alive = false
		st.readoutLayout = nil
		st.readoutKey = gaugeTextKey{}
		st.captionLayout = nil
		st.captionKey = gaugeTextKey{}
	})

	var effectiveTokens ui.Reader[*themepkg.Tokens] = tokens
	if o.Compact || o.Label != nil || o.Detail != nil {
		effectiveTokens = paintutil.ObserveTheme(root)
	}

	source := observeReading(readValue, o)
	// A pending tone, caption or unit must not determine the accessible role.
	known := ui.NewMemo(func() bool { return source.bounds().valid && uimath.IsFinite(readValue()) })
	dynamicKnown := valDyn || o.Min != nil || o.Max != nil || o.Unknown != nil

	var (
		dial  ui.Element
		timer *paintutil.RepaintTimer
	)
	root.Children(func() {
		// Dedicated semantic overlay swaps cleanly between RoleMeter (with
		// Range) and RoleGroup (without any Range property) when availability
		// toggles.
		mountMeter := func() {
			meter := ui.Box().Style(paintutil.CanvasStyle).PassThrough(true).IgnoreInput(true).Role(ui.RoleMeter)
			applyAccessMeta(meter)
			ui.Effect(func() {
				r := source.fact()
				if !alive || !meter.Valid() || !r.known {
					return
				}
				valText := r.text
				if r.band != "" {
					valText += " · " + r.band
				}
				meter.Range(r.lo, r.hi, r.value).Value(valText)
			})
		}
		mountGroup := func() {
			grp := ui.Box().Style(paintutil.CanvasStyle).PassThrough(true).IgnoreInput(true).Role(ui.RoleGroup)
			applyAccessMeta(grp)
			grp.Value(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "gaugeUnavailable", nil)
			})
		}
		if dynamicKnown {
			ui.Show(known, mountMeter, mountGroup)
		} else if known.Peek() {
			mountMeter()
		} else {
			mountGroup()
		}

		dialAttrs := []s.Attr{s.NoShrink(true)}
		if o.Compact {
			dialAttrs = append(dialAttrs,
				s.Height(24),
				s.Width(func() s.Length {
					tok := effectiveTokens.Get()
					_ = c.Locale()
					limits := source.bounds()
					thresholds := source.bands()
					unit := source.unit()
					font := gaugeTokenFont(tok)
					bodyAttr := gaugeTextAttr(font, tok.Typography.Body, s.Medium, true)
					a := c.ShapeText(gaugeText(limits.lo, 0, unit, o.Decimals), bodyAttr, 0).Width
					b := c.ShapeText(gaugeText(limits.hi, 1, unit, o.Decimals), bodyAttr, 0).Width
					w := 28 + max(a, b)
					if !known.Get() {
						w = max(w, 100)
					}
					if hasCaption(thresholds) {
						captionAttr := gaugeTextAttr(font, tok.Typography.Caption, s.Medium, false)
						var bw float32
						for _, th := range thresholds {
							if th.Label == "" {
								continue
							}
							bw = max(bw, c.ShapeText(th.Label, captionAttr, 0).Width)
						}
						w += themepkg.SpaceControl + bw
					}
					return s.Px(w)
				}),
			)
		} else {
			dialAttrs = append(dialAttrs, s.Width(size))
			if o.Thresholds != nil {
				dialAttrs = append(dialAttrs, s.Height(func() s.Length {
					h := size
					if hasCaption(source.bands()) {
						h += 26
					}
					return s.Px(h)
				}))
			} else {
				dialAttrs = append(dialAttrs, s.Height(size))
			}
		}

		dial = ui.Box().Style(dialAttrs...).AccessHidden(true)
		timer = paintutil.NewRepaintTimer(dial)

		dial.Draw(func(p *ui.Painter, r ui.Rect) {
			moving := false
			defer func() {
				if !moving {
					timer.Cancel()
				}
			}()
			disabled := p.Disabled()

			clip := p.Visible()
			if !paintutil.VisibleOverlap(r, clip) {
				return
			}

			paintActive := paintutil.PaintActive(c, r, clip)
			freeze := reduced.Peek() || p.ReduceMotion() || disabled || c.Instant() || !paintActive
			now := p.Now()
			if st.known {
				if !st.anim.Ready {
					st.anim.Begin(now, st.target, freeze)
					st.hasPending = false
				} else if st.hasPending {
					at := motion.RetargetOrigin(st.pendingAt, now)
					st.anim.Retarget(at, st.target, freeze)
					st.hasPending = false
				} else if freeze {
					st.anim.Retarget(now, st.target, true)
				}
			}

			fraction, active := st.anim.Sample(now)
			if active && st.known && !freeze {
				moving = true
				timer.Request(p, motion.BoundedFrameDelay(interactivePace.Peek().EffectiveFPS(p.Accelerated()), 0))
			}

			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			colors := [...]s.Color{
				gaugeColor(tok, Accent),
				gaugeColor(tok, Success),
				gaugeColor(tok, Warning),
				gaugeColor(tok, Danger),
			}
			muted, ink, track := tok.Text.Muted, tok.Text.Primary, tok.Border.Base

			readout, label, displayedTone := st.text, st.band, st.tone
			if st.known && fraction == st.target {
				st.endpoint, st.endpointValue, st.atEndpoint = fraction, st.value, true
			} else if st.known {
				var value float64
				if st.atEndpoint && fraction == st.endpoint {
					value = st.endpointValue
					displayedTone, label = gaugeBand(st.baseTone, st.thresholds, func(start float64) bool { return start <= value })
				} else {
					st.atEndpoint = false
					rangeSpan := st.hi - st.lo
					displayedTone, label = gaugeBand(st.baseTone, st.thresholds, func(start float64) bool {
						return start <= st.lo || (fraction > 0 && (start-st.lo)/rangeSpan <= fraction)
					})
					if st.unit != "" {
						value = gaugeValueAtFraction(st.lo, st.hi, fraction)
					}
				}
				readout = gaugecore.FormatReading(value, fraction, st.unit, o.Decimals, st.readoutKey.text)
			}

			col := colors[0]
			if int(displayedTone) < len(colors) {
				col = colors[displayedTone]
			}
			if !st.known {
				col = muted
			}

			rtl := rtlSig.Peek()
			cx, cy, radius, stroke := r.X+r.W/2, r.Y+size/2, (size-8)/2, float32(6)
			if o.Compact {
				if rtl {
					cx = r.X + r.W - 9
				} else {
					cx = r.X + 9
				}
				cy, radius, stroke = r.Y+12, 7.5, 2
			}
			const startAngle = -math.Pi / 2
			paintutil.StrokeArc(p, cx, cy, radius, stroke, startAngle, startAngle+2*math.Pi, track)
			if st.known && fraction > 0 {
				paintutil.StrokeArc(p, cx, cy, radius, stroke, startAngle, startAngle+2*math.Pi*fraction, col)
			}

			readoutLayout := st.shapeReadout(c, p, tok, readout, size, o.Compact, rtl)
			x, y := centerTextX(cx, readoutLayout), cy-readoutLayout.Height/2
			if o.Compact {
				if rtl {
					x = r.X + r.W - 28 - readoutLayout.Width
				} else {
					x = r.X + 28
				}
				y = r.Y + (r.H-readoutLayout.Height)/2
			}
			p.Text(readoutLayout, x, y, ink)

			if label != "" {
				captionLayout := st.shapeCaption(c, p, tok, label, size, o.Compact, rtl)
				lx, ly := centerTextX(cx, captionLayout), r.Y+size+4
				if o.Compact {
					if rtl {
						lx = r.X
					} else {
						lx = r.X + r.W - captionLayout.Width
					}
					ly = r.Y + (r.H-captionLayout.Height)/2
				}
				p.Text(captionLayout, lx, ly, col)
			}
		})

		if !o.Compact {
			mountCaption(o.Label, size, effectiveTokens, false)
			mountCaption(o.Detail, size, effectiveTokens, true)
		}
	})

	mounted := false
	ui.Effect(func() {
		next := source.fact()
		thresholds := source.bands()
		isReduced := reduced.Get()
		_ = c.Locale()
		_ = tokens.Get()
		_ = c.Theme()
		_ = rtlSig.Get()
		_ = interactivePace.Get()

		if !alive {
			return
		}

		prev := st.reading
		st.reading = next
		st.thresholds = thresholds
		freeze := isReduced || c.Instant() || c.WindowHidden().Peek() || !c.WindowActive().Peek()
		if !next.known {
			if timer != nil {
				timer.Cancel()
			}
			st.anim = gaugecore.Motion{}
			st.atEndpoint = false
			st.hasPending = false
		} else if st.anim.Ready {
			// A fraction from a different domain no longer represents this reading.
			if freeze || prev.lo != next.lo || prev.hi != next.hi {
				if freeze && timer != nil {
					timer.Cancel()
				}
				st.anim.Retarget(c.Now(), next.target, true)
				st.endpoint, st.endpointValue, st.atEndpoint = next.target, next.value, true
				st.hasPending = false
			} else if next.target != prev.target {
				st.pendingAt = c.Now()
				st.hasPending = true
			}
		}

		if mounted && dial.Valid() {
			dial.Repaint()
		}
	})
	mounted = true

	return root
}

func mountCaption(read prop.Text, size float32, tokens ui.Reader[*themepkg.Tokens], detail bool) {
	if read == nil {
		return
	}
	attrs := []s.Attr{s.TextAlign(s.Center), s.MaxWidth(size)}
	if detail {
		attrs = append(attrs, paintutil.MutedCaption(tokens))
	} else {
		attrs = append(attrs, s.FontWeight(s.Medium), paintutil.PrimaryBody(tokens))
	}
	ui.Show(func() bool { return read() != "" }, func() {
		ui.Text(read).Style(attrs...).AccessHidden(true)
	})
}

func gaugeValueAtFraction(lo, hi, fraction float64) float64 {
	// Work from the nearer bound so cancellation in a wide range cannot
	// destroy the value at the other endpoint during a retarget.
	span := hi - lo
	if fraction <= .5 {
		return math.FMA(fraction, span, lo)
	}
	return math.FMA(fraction-1, span, hi)
}

func gaugeColor(tok *themepkg.Tokens, tone Tone) s.Color {
	switch tone {
	case Success:
		return tok.Status.Success.Mark
	case Warning:
		return tok.Status.Warning.Mark
	case Danger:
		return tok.Status.Danger.Mark
	}
	return tok.Selection.Mark
}
