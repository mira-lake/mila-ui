package gaugecore

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	themepkg "github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"time"
)

// GaugeTone names a semantic meter color. Zero uses the theme's accent.
type GaugeTone uint8

const (
	GaugeAccent GaugeTone = iota
	GaugeSuccess
	GaugeWarning
	GaugeDanger
)

// GaugeThreshold starts a labelled band in the gauge's original units.
// The highest finite From reached wins, independently of slice order.
type GaugeThreshold struct {
	From  float64
	Tone  GaugeTone
	Label string
}

// GaugeOptions describes one measured quantity, not task completion.
// Min and Max both zero select 0..100. Other bounds must be finite and increasing;
// invalid bounds, nonfinite values and Unknown show an unavailable reading.
// Values are clamped to the range. Empty Unit displays normalized percent;
// otherwise the reading uses original units. Decimals is clamped to 0..2.
// Size defaults to 144 DIPs (80..240); Compact uses an 18-DIP ring and inline
// readout instead. Label, Detail and threshold labels are caller-localized.
// The host owns readings; ReduceMotion also respects the system preference.
type GaugeOptions struct {
	Label, Detail                  string
	Value, Min, Max                float64
	Unit                           string
	Decimals                       int
	Tone                           GaugeTone
	Thresholds                     []GaugeThreshold
	Size                           float32
	Compact, Unknown, ReduceMotion bool
}

// Gauge draws a complete clockwise ring starting at twelve o'clock. Ring,
// readout and band share a bounded, paint-only transition with no overshoot.
// Accessible meter metadata always exposes the current supplied fact. Use a
// stable Context key per measurement/window; animation is native local state.
func Gauge(c *ui.Context, o GaugeOptions) ui.Element {
	lo, hi, value, known := gaugeReading(o)
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	text := gaugeText(value, lo, hi, o)
	_, band := GaugeBand(o, value)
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
			a, _ := c.MeasureText(0, ui.Span{Text: gaugeText(lo, lo, hi, o), Size: themepkg.FontBody, Features: "tnum"})
			b, _ := c.MeasureText(0, ui.Span{Text: gaugeText(hi, lo, hi, o), Size: themepkg.FontBody, Features: "tnum"})
			width, height = 28+max(a, b), 24
			if !known {
				width = max(width, 100)
			}
			if hasBands {
				var w float32
				for _, b := range o.Thresholds {
					n, _ := c.MeasureText(0, ui.Span{Text: b.Label, Size: themepkg.FontCaption})
					w = max(w, n)
				}
				width += themepkg.SpaceControl + w
			}
		}
		dial := ui.Box(c).Size(width, height).Shrink(0).AccessHidden(true)
		motion := ui.Local(dial, "reading", func() GaugeMotion { return GaugeMotion{} })
		target := (value - lo) / (hi - lo)
		if !known {
			target = 0
			motion.ready = false
		}
		motion.Retarget(c.Now(), target, reduced)
		theme := *c.Theme()
		dial.Draw(func(p *ui.Painter, r ui.Rect) {
			fraction, active := motion.Sample(p.Now())
			if known && !motion.ready {
				motion.Begin(p.Now(), target, reduced)
				fraction, active = motion.Sample(p.Now())
			}
			if active && known {
				p.AnimationFrameRate(60)
			}
			reading := lo + fraction*(hi-lo)
			tone, label := GaugeBand(o, reading)
			color := gaugeColor(&theme, tone)
			if !known {
				color = theme.TextMuted
				label = ""
			}
			cx, cy, radius, stroke := r.X+r.W/2, r.Y+size/2, (size-8)/2, float32(6)
			if o.Compact {
				cx, cy, radius, stroke = r.X+9, r.Y+12, 7.5, 2
			}
			gaugeArc(p, cx, cy, radius, stroke, 1, theme.Border)
			if known && fraction > 0 {
				gaugeArc(p, cx, cy, radius, stroke, fraction, color)
			}
			readout := gaugeText(reading, lo, hi, o)
			if !known {
				readout = "—"
			}
			font := min(float32(32), size*.22)
			weight := 600
			if o.Compact {
				font = themepkg.FontBody
				weight = 500
			}
			span := ui.Span{Text: readout, Size: font, Weight: weight, Color: theme.Text, Features: "tnum"}
			tw, th := p.MeasureText(0, span)
			x, y := cx-tw/2, cy-th/2
			if o.Compact {
				x = r.X + 28
				y = r.Y + (r.H-th)/2
			}
			p.RichText(x, y, 0, span)
			if label != "" {
				caption := ui.Span{Text: label, Size: themepkg.FontCaption, Weight: 500, Color: color}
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
			ui.Text(c, o.Label).FontSize(themepkg.FontBody).FontWeight(500).TextAlign(ui.Center).MaxWidth(size).AccessHidden(true)
		}
		if !o.Compact && o.Detail != "" {
			ui.Text(c, o.Detail).FontSize(themepkg.FontCaption).TextColor(c.Theme().TextMuted).TextAlign(ui.Center).MaxWidth(size).AccessHidden(true)
		}
	})
	return root
}

func gaugeReading(o GaugeOptions) (lo, hi, value float64, known bool) {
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
func gaugeText(value, lo, hi float64, o GaugeOptions) string {
	unit := o.Unit
	if unit == "" {
		value = (value - lo) / (hi - lo) * 100
		unit = "%"
	}
	return fmt.Sprintf("%.*f%s", min(max(o.Decimals, 0), 2), value, unit)
}
func GaugeBand(o GaugeOptions, value float64) (GaugeTone, string) {
	tone, label, from := o.Tone, "", math.Inf(-1)
	for _, b := range o.Thresholds {
		if gaugeFinite(b.From) && b.From <= value && b.From >= from {
			tone, label, from = b.Tone, b.Label, b.From
		}
	}
	return tone, label
}
func gaugeColor(t *ui.Theme, tone GaugeTone) ui.Color {
	switch tone {
	case GaugeSuccess:
		return t.Success
	case GaugeWarning:
		return t.Warning
	case GaugeDanger:
		return t.Danger
	}
	if t.Dark {
		return t.Focus
	}
	return t.Accent
}
func gaugeArc(p *ui.Painter, cx, cy, radius, stroke float32, fraction float64, color ui.Color) {
	// At most 129 points, independent of host data size. Exact endpoints retain
	// a smooth round cap; 100% closes at twelve without a permanent gap.
	var points [129][2]float32
	count := max(2, int(math.Ceil(fraction*128)))
	for i := 0; i <= count; i++ {
		angle := -math.Pi/2 + 2*math.Pi*fraction*float64(i)/float64(count)
		points[i] = [2]float32{cx + radius*float32(math.Cos(angle)), cy + radius*float32(math.Sin(angle))}
	}
	p.StrokePolyline(points[:count+1], stroke, color)
}

// gaugeMotion is owned by the native element, never by a timer or worker.
// A critically damped curve settles in 700ms and stays inside its endpoints.
type GaugeMotion struct {
	from, to, velocity float64
	at                 time.Time
	ready              bool
}

func (m *GaugeMotion) Begin(now time.Time, target float64, reduced bool) {
	m.ready = true
	m.from = 0
	m.to = target
	m.at = now
	m.velocity = 0
	if reduced {
		m.from = target
	}
}
func (m *GaugeMotion) Retarget(now time.Time, target float64, reduced bool) {
	if !m.ready {
		m.to = target
		return
	}
	if reduced {
		m.from, m.to, m.at, m.velocity = target, target, now, 0
		return
	}
	if m.to != target {
		v, velocity, _ := m.position(now)
		// Preserve momentum toward the new target so streamed readings do not
		// restart a zero-velocity ease on every update. Bound it to prevent
		// overshoot, and cancel outward momentum when direction reverses.
		distance := target - v
		if distance >= 0 {
			velocity = min(max(velocity, 0), 14*distance)
		} else {
			velocity = max(min(velocity, 0), 14*distance)
		}
		m.from, m.to, m.at, m.velocity = v, target, now, velocity
	}
}
func (m *GaugeMotion) Sample(now time.Time) (float64, bool) {
	value, _, active := m.position(now)
	return value, active
}
func (m *GaugeMotion) position(now time.Time) (float64, float64, bool) {
	elapsed := max(0, now.Sub(m.at).Seconds())
	if m.from == m.to || elapsed >= .7 {
		return m.to, 0, false
	}
	offset := m.from - m.to
	coefficient := m.velocity + 14*offset
	decay := math.Exp(-14 * elapsed)
	displacement := offset + coefficient*elapsed
	return m.to + displacement*decay, (coefficient - 14*displacement) * decay, true
}
