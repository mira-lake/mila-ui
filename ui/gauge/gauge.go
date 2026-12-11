package gauge

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/gaugecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	themepkg "github.com/mira-lake/mila-ui/ui/theme"
)

// Tone names a semantic meter color. Zero uses the theme's accent.
type Tone uint8

const (
	// GaugeAccent uses the theme's accent or focus ring color.
	GaugeAccent Tone = iota
	// GaugeSuccess uses the theme's success status color.
	GaugeSuccess
	// GaugeWarning uses the theme's warning status color.
	GaugeWarning
	// GaugeDanger uses the theme's danger status color.
	GaugeDanger
)

// GaugeThreshold starts a labelled band in the gauge's original units.
// The highest finite From reached wins, independently of slice order.
type GaugeThreshold struct {
	From  float64
	Tone  Tone
	Label string
}

// Options describes one measured quantity, not task completion.
// Min and Max both zero select 0..100. Other bounds must be finite and increasing
// with a finite span. Invalid bounds, nonfinite values and Unknown show an
// unavailable reading.
// Values are clamped to the range. Empty Unit displays normalized percent;
// otherwise the reading uses original units. Decimals is clamped to 0..2.
// Size defaults to 144 DIPs (80..240); Compact uses an 18-DIP ring and inline
// readout instead. Label, Detail and threshold labels are caller-localized.
// The host owns readings; ReduceMotion also respects the system preference.
type Options struct {
	Label, Detail                  string
	LabelFunc, DetailFunc          func() string
	Value, Min, Max                float64
	ValueFunc, MinFunc, MaxFunc    func() float64
	Unit                           string
	Decimals                       int
	Tone                           Tone
	Thresholds                     []GaugeThreshold
	ThresholdsFunc                 func() []GaugeThreshold
	Size                           float32
	Compact, Unknown, ReduceMotion bool
	UnknownFunc, ReduceMotionFunc  func() bool
}

type gaugeState struct {
	lo, hi, value, target float64
	known                 bool
	text, band            string
	tone                  Tone
	thresholds            []GaugeThreshold
	anim                  gaugecore.Motion
	disabled              bool
	hasPending            bool
	pendingTarget         float64
	pendingAt             time.Time

	cachedTok   *themepkg.Tokens
	readoutAttr s.Attr
	captionAttr s.Attr
}

func (st *gaugeState) textAttrs(tok *themepkg.Tokens, size float32, compact bool) (readout, caption s.Attr) {
	if tok != st.cachedTok {
		st.cachedTok = tok
		fontSize := min(float32(32), size*.22)
		weight := s.Semibold
		if compact {
			fontSize = tok.Typography.Body
			weight = s.Medium
		}
		st.readoutAttr = gaugeTextAttr(tok, fontSize, weight, true)
		st.captionAttr = gaugeTextAttr(tok, tok.Typography.Caption, s.Medium, false)
	}
	return st.readoutAttr, st.captionAttr
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if local {
		return motion.Reduced(true)
	}
	if fn != nil {
		return motion.Reduced(fn)
	}
	return motion.Reduced(false)
}

func resolvePaintTokens(tok *themepkg.Tokens, native *ui.Theme) *themepkg.Tokens {
	if native != nil && (tok == nil || tok.Native == nil || *native != *tok.Native) {
		return themepkg.TokensPtrFor(native)
	}
	return tok
}

func resolveGaugeSize(raw float32) float32 {
	if raw == 0 || math.IsNaN(float64(raw)) || math.IsInf(float64(raw), 0) {
		return 144
	}
	return min(max(raw, 80), 240)
}

func gaugeTextAttr(tok *themepkg.Tokens, size float32, weight s.Weight, tabular bool) s.Attr {
	var attrs [4]s.Attr
	n := 0
	attrs[n] = s.FontSize(size)
	n++
	attrs[n] = s.FontWeight(weight)
	n++
	if tok != nil && tok.Native != nil && tok.Native.Font != "" {
		attrs[n] = s.Font(tok.Native.Font)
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
func Gauge(o Options) ui.Element {
	c := ui.Current()
	tokens := themepkg.TokensOf()
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)
	interactivePace := motion.PaceOf(motion.CadenceInteractive)
	size := resolveGaugeSize(o.Size)

	readValue := func() float64 {
		if o.ValueFunc != nil {
			return o.ValueFunc()
		}
		return o.Value
	}
	readMin := func() float64 {
		if o.MinFunc != nil {
			return o.MinFunc()
		}
		return o.Min
	}
	readMax := func() float64 {
		if o.MaxFunc != nil {
			return o.MaxFunc()
		}
		return o.Max
	}
	readUnknown := func() bool {
		if o.UnknownFunc != nil {
			return o.UnknownFunc()
		}
		return o.Unknown
	}
	readThresholds := func() []GaugeThreshold {
		if o.ThresholdsFunc != nil {
			return o.ThresholdsFunc()
		}
		return o.Thresholds
	}

	root := ui.Column().Style(
		s.MinWidth(0),
		s.Gap(themepkg.SpaceMicro),
		s.Align(s.Center),
	)

	applyAccessMeta := func(el ui.Element) {
		if o.LabelFunc != nil {
			el.Label(o.LabelFunc)
		} else if o.Label != "" {
			el.Label(o.Label)
		}
		if o.DetailFunc != nil {
			el.Description(o.DetailFunc)
		} else if o.Detail != "" {
			el.Description(o.Detail)
		}
	}

	st := &gaugeState{}
	alive := true
	ui.OnCleanup(func() { alive = false })

	overrideTheme := ui.NewSignal[*ui.Theme](nil).OwnedWrite()
	effectiveTokens := func() *themepkg.Tokens {
		if nt := overrideTheme.Get(); nt != nil {
			return themepkg.TokensPtrFor(nt)
		}
		return tokens.Get()
	}
	hasTextChildren := !o.Compact && (o.Label != "" || o.LabelFunc != nil || o.Detail != "" || o.DetailFunc != nil)

	// Finiteness-only memo keeps compact width stable across ordinary finite
	// value updates (Measured == 0) while reserving the 100-DIP unavailable slot
	// when Value becomes non-finite under finite bounds.
	var valFinite *ui.Memo[bool]
	if o.ValueFunc != nil {
		valFinite = ui.NewMemo(func() bool { return uimath.IsFinite(readValue()) })
	}

	dynamicKnown := o.ValueFunc != nil || o.MinFunc != nil || o.MaxFunc != nil || o.UnknownFunc != nil

	var dial ui.Element
	root.Children(func() {
		// Dedicated semantic overlay swaps cleanly between RoleMeter (with
		// Range) and RoleGroup (without any Range property) when availability
		// toggles.
		mountMeter := func() {
			meter := ui.Box().Style(
				s.Position(s.Absolute),
				s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
			).PassThrough(true).IgnoreInput(true).Role(ui.RoleMeter)
			applyAccessMeta(meter)
			ui.Effect(func() {
				lo, hi, value, known := gaugeReading(readValue(), readMin(), readMax(), readUnknown())
				thresholds := readThresholds()
				_ = i18n.ResolveLocaleIn(c)
				if !alive || !meter.Valid() || !known {
					return
				}
				target := (value - lo) / (hi - lo)
				text := gaugeText(value, target, o)
				_, band := gaugeBand(o.Tone, thresholds, func(start float64) bool { return start <= value })
				valText := text
				if band != "" {
					valText = text + " · " + band
				}
				meter.Range(lo, hi, value).Value(valText)
			})
		}
		mountGroup := func() {
			grp := ui.Box().Style(
				s.Position(s.Absolute),
				s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
			).PassThrough(true).IgnoreInput(true).Role(ui.RoleGroup)
			applyAccessMeta(grp)
			grp.Value(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "gaugeUnavailable", nil)
			})
		}
		if dynamicKnown {
			knownMemo := ui.NewMemo(func() bool {
				_, _, _, known := gaugeReading(readValue(), readMin(), readMax(), readUnknown())
				return known
			})
			ui.Show(knownMemo, mountMeter, mountGroup)
		} else {
			_, _, _, initKnown := gaugeReading(o.Value, o.Min, o.Max, o.Unknown)
			if initKnown {
				mountMeter()
			} else {
				mountGroup()
			}
		}

		dialAttrs := []s.Attr{s.NoShrink(true)}
		if o.Compact {
			dialAttrs = append(dialAttrs,
				s.Height(24),
				s.Width(func() s.Length {
					tok := effectiveTokens()
					lo, hi, boundsKnown := resolveBounds(readMin(), readMax(), readUnknown())
					finiteVal := uimath.IsFinite(o.Value)
					if valFinite != nil {
						finiteVal = valFinite.Get()
					}
					known := boundsKnown && finiteVal
					thresholds := readThresholds()
					bodyAttr := gaugeTextAttr(tok, tok.Typography.Body, s.Regular, true)
					a := c.ShapeText(gaugeText(lo, 0, o), bodyAttr, 0).Width
					b := c.ShapeText(gaugeText(hi, 1, o), bodyAttr, 0).Width
					w := 28 + max(a, b)
					if !known {
						w = max(w, 100)
					}
					if len(thresholds) > 0 {
						captionAttr := gaugeTextAttr(tok, tok.Typography.Caption, s.Regular, false)
						var bw float32
						for _, th := range thresholds {
							bw = max(bw, c.ShapeText(th.Label, captionAttr, 0).Width)
						}
						w += themepkg.SpaceControl + bw
					}
					return s.Px(w)
				}),
			)
		} else {
			dialAttrs = append(dialAttrs, s.Width(size))
			if o.ThresholdsFunc != nil {
				dialAttrs = append(dialAttrs, s.Height(func() s.Length {
					h := size
					if len(o.ThresholdsFunc()) > 0 {
						h += 26
					}
					return s.Px(h)
				}))
			} else {
				h := size
				if len(o.Thresholds) > 0 {
					h += 26
				}
				dialAttrs = append(dialAttrs, s.Height(h))
			}
		}

		dial = ui.Box().Style(dialAttrs...).AccessHidden(true)
		paintutil.RepaintOnWindowState(dial)

		dial.Draw(func(p *ui.Painter, r ui.Rect) {
			disabled := p.Disabled()
			st.disabled = disabled

			clip := p.Visible()
			if !paintutil.VisibleOverlap(r, clip) {
				return
			}

			freeze := reduced.Peek() || p.ReduceMotion() || disabled || c.Instant()
			now := p.Now()
			if st.known {
				if !st.anim.Ready {
					st.anim.Begin(now, st.target, freeze)
					st.hasPending = false
				} else if st.hasPending {
					at := now
					if !st.pendingAt.IsZero() && now.Sub(st.pendingAt) > 32*time.Millisecond {
						at = st.pendingAt
					}
					st.anim.Retarget(at, st.pendingTarget, freeze)
					st.hasPending = false
				} else if freeze {
					st.anim.Retarget(now, st.target, true)
				}
			}

			fraction, active := st.anim.Sample(now)
			if active && st.known && !freeze && paintutil.PaintActive(c, r, clip) {
				motion.RequestFrame(p, interactivePace.Peek())
			}

			baseTok := tokens.Peek()
			nt := p.Theme()
			tok := resolvePaintTokens(baseTok, nt)
			if hasTextChildren || o.Compact {
				if tok != baseTok && nt != nil {
					if prev := overrideTheme.Peek(); prev == nil || *prev != *nt {
						cp := *nt
						c.Post(func() {
							if alive {
								overrideTheme.Set(&cp)
							}
						})
					}
				} else if overrideTheme.Peek() != nil {
					c.Post(func() {
						if alive {
							overrideTheme.Set(nil)
						}
					})
				}
			}

			colors := [...]s.Color{
				gaugeColor(tok, GaugeAccent),
				gaugeColor(tok, GaugeSuccess),
				gaugeColor(tok, GaugeWarning),
				gaugeColor(tok, GaugeDanger),
			}
			muted, ink, track := tok.Text.Muted, tok.Text.Primary, tok.Border.Base

			// At the target, reuse the exact supplied reading and band. A
			// fraction-to-units round trip can lose an endpoint or fall just
			// below an equal-start threshold, besides repeating formatting.
			readout, label, displayedTone := st.text, st.band, st.tone
			if st.known && fraction != st.target {
				rangeSpan := st.hi - st.lo
				displayedTone, label = gaugeBand(o.Tone, st.thresholds, func(start float64) bool {
					return start <= st.lo || (fraction > 0 && start <= st.hi && (start-st.lo)/rangeSpan <= fraction)
				})
				var reading float64
				if o.Unit != "" {
					reading = gaugeValueAtFraction(st.lo, st.hi, fraction)
				}
				readout = gaugeText(reading, fraction, o)
			}

			col := colors[0]
			if int(displayedTone) < len(colors) {
				col = colors[displayedTone]
			}
			if !st.known {
				col = muted
				readout = "—"
			}

			cx, cy, radius, stroke := r.X+r.W/2, r.Y+size/2, (size-8)/2, float32(6)
			if o.Compact {
				cx, cy, radius, stroke = r.X+9, r.Y+12, 7.5, 2
			}
			const startAngle = -math.Pi / 2
			paintutil.StrokeArc(p, cx, cy, radius, stroke, startAngle, startAngle+2*math.Pi, track)
			if st.known && fraction > 0 {
				paintutil.StrokeArc(p, cx, cy, radius, stroke, startAngle, startAngle+2*math.Pi*fraction, col)
			}

			readoutAttr, captionAttr := st.textAttrs(tok, size, o.Compact)
			readoutLayout := c.ShapeText(readout, readoutAttr, 0)
			x, y := cx-readoutLayout.Width/2, cy-readoutLayout.Height/2
			if o.Compact {
				x = r.X + 28
				y = r.Y + (r.H-readoutLayout.Height)/2
			}
			p.Text(readoutLayout, x, y, ink)

			if label != "" {
				captionLayout := c.ShapeText(label, captionAttr, 0)
				lx, ly := r.X+(r.W-captionLayout.Width)/2, r.Y+size+4
				if o.Compact {
					lx = r.X + r.W - captionLayout.Width
					ly = r.Y + (r.H-captionLayout.Height)/2
				}
				p.Text(captionLayout, lx, ly, col)
			}
		})

		if !o.Compact {
			if o.LabelFunc != nil {
				labelFn := o.LabelFunc
				ui.Show(func() bool { return labelFn() != "" }, func() {
					ui.Text(labelFn).Style(
						s.FontWeight(s.Medium),
						s.TextAlign(s.Center),
						s.MaxWidth(size),
						s.Dynamic(func() s.Attr {
							tok := effectiveTokens()
							return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Primary))
						}),
					).AccessHidden(true)
				})
			} else if o.Label != "" {
				ui.Text(o.Label).Style(
					s.FontWeight(s.Medium),
					s.TextAlign(s.Center),
					s.MaxWidth(size),
					s.Dynamic(func() s.Attr {
						tok := effectiveTokens()
						return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Primary))
					}),
				).AccessHidden(true)
			}

			if o.DetailFunc != nil {
				detailFn := o.DetailFunc
				ui.Show(func() bool { return detailFn() != "" }, func() {
					ui.Text(detailFn).Style(
						s.TextAlign(s.Center),
						s.MaxWidth(size),
						s.Dynamic(func() s.Attr {
							tok := effectiveTokens()
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
						}),
					).AccessHidden(true)
				})
			} else if o.Detail != "" {
				ui.Text(o.Detail).Style(
					s.TextAlign(s.Center),
					s.MaxWidth(size),
					s.Dynamic(func() s.Attr {
						tok := effectiveTokens()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
				).AccessHidden(true)
			}
		}
	})

	initialized := false
	ui.Effect(func() {
		rawVal := readValue()
		rawMin := readMin()
		rawMax := readMax()
		rawUnknown := readUnknown()
		thresholds := readThresholds()
		isReduced := reduced.Get()
		locale := i18n.ResolveLocaleIn(c)
		_ = tokens.Get()
		_ = c.Theme()
		_ = interactivePace.Get()

		if !alive {
			return
		}

		lo, hi, value, known := gaugeReading(rawVal, rawMin, rawMax, rawUnknown)
		rangeSpan := hi - lo
		target := (value - lo) / rangeSpan
		text := gaugeText(value, target, o)
		tone, band := gaugeBand(o.Tone, thresholds, func(start float64) bool { return start <= value })
		if !known {
			text = i18n.TextFor(locale, "gaugeUnavailable", nil)
			band = ""
		}

		prevTarget := st.target
		prevKnown := st.known
		st.lo = lo
		st.hi = hi
		st.value = value
		st.target = target
		st.known = known
		st.text = text
		st.band = band
		st.tone = tone
		st.thresholds = thresholds

		freeze := isReduced || st.disabled || c.Instant() || c.WindowHidden().Peek()
		if !known {
			st.anim.Ready = false
			st.hasPending = false
		} else if st.anim.Ready {
			if freeze {
				st.anim.Retarget(c.Now(), target, true)
				st.hasPending = false
			} else if !prevKnown || target != prevTarget {
				st.pendingTarget = target
				st.pendingAt = c.Now()
				st.hasPending = true
			}
		}

		if !initialized {
			initialized = true
			return
		}
		if dial.Valid() {
			dial.Repaint()
		}
	})

	return root
}

func resolveBounds(rawMin, rawMax float64, unknown bool) (lo, hi float64, known bool) {
	lo, hi = rawMin, rawMax
	if lo == 0 && hi == 0 {
		hi = 100
	}
	known = !unknown && uimath.IsFinite(lo) && uimath.IsFinite(hi) && hi > lo && uimath.IsFinite(hi-lo)
	if !known {
		return 0, 100, false
	}
	return lo, hi, true
}

func gaugeReading(rawVal, rawMin, rawMax float64, unknown bool) (lo, hi, value float64, known bool) {
	lo, hi = rawMin, rawMax
	if lo == 0 && hi == 0 {
		hi = 100
	}
	known = !unknown && uimath.IsFinite(lo) && uimath.IsFinite(hi) && hi > lo && uimath.IsFinite(hi-lo) && uimath.IsFinite(rawVal)
	if !known {
		return 0, 100, 0, false
	}
	return lo, hi, min(max(rawVal, lo), hi), true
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

func gaugeText(value, fraction float64, o Options) string {
	unit := o.Unit
	if unit == "" {
		value = fraction * 100
		unit = "%"
	}
	return fmt.Sprintf("%.*f%s", min(max(o.Decimals, 0), 2), value, unit)
}

func gaugeBand(defaultTone Tone, thresholds []GaugeThreshold, reached func(float64) bool) (Tone, string) {
	tone, label, from := defaultTone, "", math.Inf(-1)
	for _, b := range thresholds {
		if uimath.IsFinite(b.From) && b.From >= from && reached(b.From) {
			tone, label, from = b.Tone, b.Label, b.From
		}
	}
	return tone, label
}

func gaugeColor(tok *themepkg.Tokens, tone Tone) s.Color {
	switch tone {
	case GaugeSuccess:
		return tok.Status.Success.Mark
	case GaugeWarning:
		return tok.Status.Warning.Mark
	case GaugeDanger:
		return tok.Status.Danger.Mark
	}
	if tok.Mode != themepkg.AppearanceLight {
		return tok.Focus.Ring
	}
	return tok.Action.Primary
}
