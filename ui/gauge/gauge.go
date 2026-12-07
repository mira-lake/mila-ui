package gauge

import (
	"fmt"
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/gaugecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	themepkg "github.com/mira-lake/mila-ui/ui/theme"
)

// Tone names a semantic meter color. Zero uses the theme's accent.
type Tone uint8

const (
	GaugeAccent Tone = iota
	GaugeSuccess
	GaugeWarning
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
	Value, Min, Max                float64
	Unit                           string
	Decimals                       int
	Tone                           Tone
	Thresholds                     []GaugeThreshold
	Size                           float32
	Compact, Unknown, ReduceMotion bool
}

// Gauge draws a complete clockwise ring starting at twelve o'clock. Ring,
// readout and band share a bounded, paint-only transition with no overshoot.
// Accessible meter metadata always exposes the current supplied fact. Use a
// stable Context key per measurement/window; animation is native local state.
func Gauge(c *ui.Context, o Options) ui.Element {
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	tok := themepkg.TokensOf(c)
	lo, hi, value, known := gaugeReading(o)
	rangeSpan := hi - lo
	target := (value - lo) / rangeSpan
	reduced := motion.Reduced(c, o.ReduceMotion)
	text := gaugeText(value, target, o)
	tone, band := gaugeBand(o, func(start float64) bool { return start <= value })
	if !known {
		text = i18n.Text(c, "gaugeUnavailable", nil)
		band = ""
	}
	root := ui.Column(c).MinWidth(0).Gap(themepkg.SpaceMicro).AlignItems(ui.Center).Label(o.Label).Value(text).Description(o.Detail)
	if known {
		root.Role(ui.RoleMeter).Range(lo, hi, value)
		if band != "" {
			root.Value(text + " · " + band)
		}
	} else {
		root.Role(ui.RoleGroup)
	}
	root.Children(func() {
		c.Key("dial")
		size := o.Size
		if size == 0 || math.IsNaN(float64(size)) || math.IsInf(float64(size), 0) {
			size = 144
		}
		size = min(max(size, 80), 240)
		width, height := size, size
		hasBands := len(o.Thresholds) > 0
		if hasBands {
			height += 26
		}
		if o.Compact {
			// Reserve the full range's digit width so changing readings never shifts
			// neighboring controls. Include all band labels in that same fixed slot.
			a, _ := c.MeasureText(0, ui.Span{Text: gaugeText(lo, 0, o), Size: tok.Typography.Body, Features: "tnum"})
			b, _ := c.MeasureText(0, ui.Span{Text: gaugeText(hi, 1, o), Size: tok.Typography.Body, Features: "tnum"})
			width, height = 28+max(a, b), 24
			if !known {
				width = max(width, 100)
			}
			if hasBands {
				var w float32
				for _, b := range o.Thresholds {
					n, _ := c.MeasureText(0, ui.Span{Text: b.Label, Size: tok.Typography.Caption})
					w = max(w, n)
				}
				width += themepkg.SpaceControl + w
			}
		}
		dial := ui.Box(c).Size(width, height).Shrink(0).AccessHidden(true)
		disabledWatch := paintutil.BindDisabledWatch(c, dial)
		lastDisabled := ui.Local(dial, "disabled-watch", func() bool { return false })
		animation := ui.Local(dial, "reading", func() gaugecore.Motion { return gaugecore.Motion{} })
		if !known {
			animation.Ready = false
		}
		buildDisabled := dial.IsDisabled()
		animation.Retarget(c.Now(), target, reduced || buildDisabled)
		colors := [...]ui.Color{gaugeColor(tok, GaugeAccent), gaugeColor(tok, GaugeSuccess), gaugeColor(tok, GaugeWarning), gaugeColor(tok, GaugeDanger)}
		muted, ink, track, canvas := tok.Text.Muted, tok.Text.Primary, tok.Border.Base, tok.Surface.Canvas
		bodySize, captionSize := tok.Typography.Body, tok.Typography.Caption
		thresholdTicks := gaugeThresholdTicks(lo, hi, o.Thresholds)
		dial.Draw(func(p *ui.Painter, r ui.Rect) {
			if !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			paintDisabled, _ := disabledWatch.Sample(c, lastDisabled)
			freeze := reduced || buildDisabled || paintDisabled
			fraction, active := animation.Sample(p.Now())
			if known && !animation.Ready {
				animation.Begin(p.Now(), target, freeze)
				fraction, active = animation.Sample(p.Now())
			}
			if active && known && !freeze && paintutil.PaintActive(c, r, p.Visible()) {
				motion.RequestFrame(p, interactivePace)
			}
			// At the target, reuse the exact supplied reading and band. A
			// fraction-to-units round trip can lose an endpoint or fall just
			// below an equal-start threshold, besides repeating formatting.
			readout, label, displayedTone := text, band, tone
			if known && fraction != target {
				// Compare in the ring's coordinate space. Rounding the
				// interpolated value first can cross a band before the ring.
				displayedTone, label = gaugeBand(o, func(start float64) bool {
					return start <= lo || (fraction > 0 && start <= hi && (start-lo)/rangeSpan <= fraction)
				})
				var reading float64
				if o.Unit != "" {
					reading = gaugeValueAtFraction(lo, hi, fraction)
				}
				readout = gaugeText(reading, fraction, o)
			}
			color := colors[0]
			if int(displayedTone) < len(colors) {
				color = colors[displayedTone]
			}
			if !known {
				color = muted
				readout = "—"
			}
			cx, cy, radius, stroke := r.X+r.W/2, r.Y+size/2, (size-8)/2, float32(6)
			if o.Compact {
				cx, cy, radius, stroke = r.X+9, r.Y+12, 7.5, 2
			}
			const startAngle = -math.Pi / 2
			paintutil.StrokeArc(p, cx, cy, radius, stroke, startAngle, startAngle+2*math.Pi, track)
			if known && fraction > 0 {
				paintutil.StrokeArc(p, cx, cy, radius, stroke, startAngle, startAngle+2*math.Pi*fraction, color)
			}
			if !o.Compact && len(thresholdTicks) > 0 {
				notchIn := radius - stroke/2 - 0.5
				notchOut := radius + stroke/2 + 0.5
				tickIn := radius - stroke/2 - 2.0
				tickOut := radius + stroke/2 + 1.0
				for _, tick := range thresholdTicks {
					angle := startAngle + 2*math.Pi*tick.fraction
					cosA, sinA := float32(math.Cos(angle)), float32(math.Sin(angle))
					notchPts := [2][2]float32{
						{cx + cosA*notchIn, cy + sinA*notchIn},
						{cx + cosA*notchOut, cy + sinA*notchOut},
					}
					p.StrokePolyline(notchPts[:], 3, canvas)
					tickColor := colors[0]
					if int(tick.tone) < len(colors) {
						tickColor = colors[tick.tone]
					}
					tickPts := [2][2]float32{
						{cx + cosA*tickIn, cy + sinA*tickIn},
						{cx + cosA*tickOut, cy + sinA*tickOut},
					}
					p.StrokePolyline(tickPts[:], 1.75, tickColor)
				}
			}
			font := min(float32(32), size*.22)
			weight := 600
			if o.Compact {
				font = bodySize
				weight = 500
			}
			span := ui.Span{Text: readout, Size: font, Weight: weight, Color: ink, Features: "tnum"}
			tw, th := p.MeasureText(0, span)
			x, y := cx-tw/2, cy-th/2
			if o.Compact {
				x = r.X + 28
				y = r.Y + (r.H-th)/2
			}
			p.RichText(x, y, 0, span)
			if label != "" {
				caption := ui.Span{Text: label, Size: captionSize, Weight: 500, Color: color}
				w, h := p.MeasureText(0, caption)
				x, y = r.X+(r.W-w)/2, r.Y+size+4
				if o.Compact {
					x = r.X + r.W - w
					y = r.Y + (r.H-h)/2
				}
				p.RichText(x, y, 0, caption)
			}
		})
		if !o.Compact && o.Label != "" {
			ui.Text(c, o.Label).FontSize(tok.Typography.Body).FontWeight(500).TextAlign(ui.Center).MaxWidth(size).AccessHidden(true)
		}
		if !o.Compact && o.Detail != "" {
			ui.Text(c, o.Detail).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).TextAlign(ui.Center).MaxWidth(size).AccessHidden(true)
		}
	})
	return root
}

func gaugeReading(o Options) (lo, hi, value float64, known bool) {
	lo, hi = o.Min, o.Max
	if lo == 0 && hi == 0 {
		hi = 100
	}
	known = !o.Unknown && gaugeFinite(lo) && gaugeFinite(hi) && hi > lo && gaugeFinite(hi-lo) && gaugeFinite(o.Value)
	if !known {
		return 0, 100, 0, false
	}
	return lo, hi, min(max(o.Value, lo), hi), true
}
func gaugeFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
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

type gaugeThresholdTick struct {
	from     float64
	fraction float64
	tone     Tone
}

func gaugeThresholdTicks(lo, hi float64, thresholds []GaugeThreshold) []gaugeThresholdTick {
	span := hi - lo
	if len(thresholds) == 0 || !gaugeFinite(span) || span <= 0 {
		return nil
	}
	var ticks []gaugeThresholdTick
	for _, b := range thresholds {
		if !gaugeFinite(b.From) || b.From <= lo || b.From >= hi {
			continue
		}
		frac := (b.From - lo) / span
		replaced := false
		for i := range ticks {
			if math.Abs(ticks[i].from-b.From) <= 1e-9*max(1, math.Abs(span)) {
				ticks[i].tone = b.Tone
				replaced = true
				break
			}
		}
		if !replaced {
			ticks = append(ticks, gaugeThresholdTick{from: b.From, fraction: frac, tone: b.Tone})
		}
	}
	return ticks
}

func gaugeBand(o Options, reached func(float64) bool) (Tone, string) {
	tone, label, from := o.Tone, "", math.Inf(-1)
	for _, b := range o.Thresholds {
		if gaugeFinite(b.From) && b.From >= from && reached(b.From) {
			tone, label, from = b.Tone, b.Label, b.From
		}
	}
	return tone, label
}
func gaugeColor(tok themepkg.Tokens, tone Tone) ui.Color {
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
