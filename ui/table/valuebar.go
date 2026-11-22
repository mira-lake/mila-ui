package table

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ValueBarTone selects the low-contrast semantic surface tone of a ValueBarCell bar.
type ValueBarTone uint8

const (
	// ValueBarNeutral uses a quiet neutral tonal fill behind the numeric readout.
	ValueBarNeutral ValueBarTone = iota
	// ValueBarAccent uses the subtle theme accent tint behind the readout.
	ValueBarAccent
	// ValueBarBrand uses the restrained Mila clay tint behind the readout.
	ValueBarBrand
	// ValueBarSuccess uses the subtle semantic success tint behind the readout.
	ValueBarSuccess
	// ValueBarWarning uses the subtle semantic warning tint behind the readout.
	ValueBarWarning
	// ValueBarDanger uses the subtle semantic danger tint behind the readout.
	ValueBarDanger
)

// ValueBarAnchor selects which horizontal edge a value bar grows from.
// Both values follow the active layout direction (LTR or RTL).
type ValueBarAnchor uint8

const (
	// ValueBarEnd anchors the bar to the trailing edge behind right-aligned
	// readouts and grows toward the leading edge.
	ValueBarEnd ValueBarAnchor = iota
	// ValueBarStart anchors the bar to the leading edge and grows toward the
	// trailing readout.
	ValueBarStart
)

// ValueBarOptions configures one numeric bar cell inside a Table.
// Callers supply the numeric Value, the column's shared Scale (maximum positive
// value across the column), and the formatted readout Text.
//
// Known zero values render Text with a subtle baseline hairline at the bar
// anchor without inventing positive bar length. Unknown values (Unknown == true,
// nonfinite, or negative Value) render UnknownText (default "—") in muted ink
// with neither a bar nor a baseline hairline.
type ValueBarOptions struct {
	// Value is the row's measured nonnegative numeric value for this column.
	// Nonfinite or negative values are treated as unknown.
	Value float64
	// Scale is the shared positive maximum for all rows in this metric column.
	// When Scale is nonfinite or <= 0, positive values draw no bar width while
	// still rendering their formatted text.
	Scale float64
	// Text is the caller-formatted exact readout, rendered with tabular
	// numerals aligned to the column's trailing edge.
	Text string
	// Unit is an optional muted unit suffix placed beside Text (for example
	// "h" or "M"). Omit Unit when the unit is already included in Text.
	Unit string
	// Unknown marks an unavailable observation explicitly so it stays distinct
	// from a measured zero value.
	Unknown bool
	// UnknownText replaces the default em-dash ("—") shown for unknown values.
	UnknownText string
	// Tone chooses the low-contrast bar fill family. Zero is ValueBarNeutral.
	Tone ValueBarTone
	// Anchor chooses whether the bar grows from the trailing edge (ValueBarEnd,
	// default) or leading edge (ValueBarStart).
	Anchor ValueBarAnchor
	// RowIndex optionally staggers the one-shot entrance delay (capped at 8
	// rows) so opening a table reveals column bars smoothly from top to bottom.
	// Negative values disable stagger delay.
	RowIndex int
	// EntranceKey optionally identifies an entrance generation; changing it
	// (for example on an explicit dataset swap or replay) replays the bar sweep
	// and numeric count-up entrance without moving rows or alignment.
	EntranceKey string
	// EntranceDuration optionally overrides the one-shot entrance duration.
	// Nonpositive values use the default (2100ms).
	EntranceDuration time.Duration
	// EntranceStagger optionally overrides the per-row entrance stagger delay
	// (capped at 8 rows). Zero uses the default (200ms); negative values disable
	// stagger so all rows animate together.
	EntranceStagger time.Duration
	// MinHeight sets the minimum cell content height in DIPs. Nonpositive or
	// nonfinite values default to 26 DIPs.
	MinHeight float32
	// ReduceMotion skips bar entrance and value transitions, snapping directly
	// to the target length and exact readout. System Preferences.ReduceMotion
	// is also respected.
	ReduceMotion bool
}

const (
	valueBarDefaultMinHeight float32 = 26
	valueBarRadius           float32 = 4
	valueBarInsetY           float32 = 1
	valueBarMinPositiveW     float32 = 3
	valueBarZeroHairlineW    float32 = 1.5
	valueBarEntranceDuration         = 2100 * time.Millisecond
	valueBarUpdateDuration           = 260 * time.Millisecond
	valueBarStaggerStep              = 200 * time.Millisecond
	valueBarStaggerMaxRows           = 8
)

var (
	valueBarEase       = ui.CubicBezier(0.22, 1, 0.36, 1)
	valueBarUpdateAnim = ui.Animation{Duration: valueBarUpdateDuration, Ease: valueBarEase}
)

type valueBarLocal struct {
	entered     bool
	entranceKey string
}

// ValueBarScale returns the largest finite nonnegative value across n rows for
// a shared metric column scale, skipping unknown, nonfinite, or negative
// observations. It returns 0 when no positive observation exists.
func ValueBarScale(n int, at func(i int) (value float64, known bool)) float64 {
	if at == nil || n <= 0 {
		return 0
	}
	var scale float64
	for i := range n {
		v, ok := at(i)
		if !ok || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
			continue
		}
		if v > scale {
			scale = v
		}
	}
	return scale
}

// ValueBarCell renders a right-aligned tabular numeric readout integrated with
// a low-contrast horizontal value bar inside a Table cell.
//
// On initial appearance (or when EntranceKey changes), rows keep fixed geometry
// while the horizontal bar glides smoothly from its anchor edge and formatted
// numeric readouts count up in lockstep; once settled it requests no further
// frames. Reordering keyed table rows preserves each cell's settled bar and
// readout without replaying entrance motion. ReduceMotion and hidden windows
// snap directly to the target length and exact readout.
func ValueBarCell(c *ui.Context, o ValueBarOptions) ui.Element {
	tok := theme.TokensFor(c.Theme())
	isUnknown := o.Unknown || math.IsNaN(o.Value) || math.IsInf(o.Value, 0) || o.Value < 0
	isZero := !isUnknown && o.Value == 0

	var target float32
	if !isUnknown && o.Value > 0 && !math.IsNaN(o.Scale) && !math.IsInf(o.Scale, 0) && o.Scale > 0 {
		ratio := o.Value / o.Scale
		if ratio > 1 {
			ratio = 1
		}
		if ratio > 0 {
			target = float32(ratio)
		}
	}

	minH := o.MinHeight
	if !finiteWidth(minH) || minH <= 0 {
		minH = valueBarDefaultMinHeight
	}

	reduceMotion := o.ReduceMotion || c.Preferences().ReduceMotion || c.WindowHidden()
	rtl := c.Direction() == ui.RightToLeft
	anchorRight := (o.Anchor == ValueBarEnd) != rtl
	fill, edge, hairline := valueBarColors(tok, o.Tone)

	root := ui.Row(c).FillWidth().MinWidth(0).MinHeight(minH).
		Padding(0, 6).AlignItems(ui.Center).Justify(ui.End).Gap(4)

	st := ui.Local(root, "mila-value-bar", func() valueBarLocal { return valueBarLocal{} })
	var drawn, reveal float32
	switch {
	case reduceMotion:
		st.entered = true
		st.entranceKey = o.EntranceKey
		drawn = root.Jump("mila-value-bar-ratio", target)
		reveal = root.Jump("mila-value-bar-reveal", 1)
	case !st.entered || st.entranceKey != o.EntranceKey:
		st.entered = true
		st.entranceKey = o.EntranceKey
		anim := valueBarEntranceAnim(o.RowIndex, o.EntranceDuration, o.EntranceStagger)
		root.Jump("mila-value-bar-ratio", 0)
		root.Jump("mila-value-bar-reveal", 0)
		if target > 0 {
			drawn = root.AnimateTo("mila-value-bar-ratio", target, anim)
		}
		reveal = root.AnimateTo("mila-value-bar-reveal", 1, anim)
	default:
		drawn = root.AnimateTo("mila-value-bar-ratio", target, valueBarUpdateAnim)
		reveal = root.AnimateTo("mila-value-bar-reveal", 1, valueBarUpdateAnim)
	}
	if reveal < 0 {
		reveal = 0
	} else if reveal > 1 {
		reveal = 1
	}

	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if isUnknown || r.W <= 0 || r.H <= 0 {
			return
		}
		barH := max(0, r.H-valueBarInsetY*2)
		if barH <= 0 {
			return
		}
		if isZero && drawn <= 0 {
			lineH := max(2, barH-6)
			lineW := min(r.W, valueBarZeroHairlineW)
			x := r.X
			if anchorRight {
				x = r.X + r.W - lineW
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-lineH)/2, W: lineW, H: lineH}, hairline, lineW/2)
			return
		}
		if drawn <= 0 {
			return
		}
		barW := r.W * drawn
		if target > 0 {
			sliver := min(r.W, valueBarMinPositiveW)
			progress := min(float32(1), drawn/max(target, 1e-6))
			if floor := sliver * progress; barW < floor {
				barW = floor
			}
		}
		barW = min(barW, r.W)
		if barW <= 0 {
			return
		}
		x := r.X
		if anchorRight {
			x = r.X + r.W - barW
		}
		barRect := ui.Rect{X: x, Y: r.Y + valueBarInsetY, W: barW, H: barH}
		radius := min(valueBarRadius, min(barW, barH)/2)
		p.Fill(barRect, fill, radius)
		if edge != ui.Transparent && edge != (ui.Color{}) {
			p.Stroke(barRect, edge, radius, 1)
		}
	})

	textOpacity := float32(1)
	if reveal < 1 {
		textOpacity = 0.45 + 0.55*min(float32(1), reveal*1.6)
	}

	root.Children(func() {
		if isUnknown {
			unknownText := o.UnknownText
			if unknownText == "" {
				unknownText = "—"
			}
			el := ui.Text(c, unknownText).FontSize(theme.FontBody).FontWeight(400).
				FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
			if textOpacity < 1 {
				el.Opacity(textOpacity)
			}
			return
		}
		valueColor := tok.Text.Primary
		valueWeight := 500
		unitColor := tok.Text.Tertiary
		if isZero {
			valueColor = tok.Text.Secondary
			valueWeight = 400
			unitColor = tok.Text.Muted
		}
		displayText := o.Text
		if !isZero && reveal < 0.999 && o.Value > 0 {
			if animated, ok := formatAnimatedNumber(o.Text, o.Value*float64(reveal)); ok {
				displayText = animated
			}
		}
		valEl := ui.Text(c, displayText).FontSize(theme.FontBody).FontWeight(valueWeight).
			FontFeatures("tnum").TextColor(valueColor).SingleLine().Ellipsis("…")
		if textOpacity < 1 {
			valEl.Opacity(textOpacity)
		}
		if o.Unit != "" {
			unitEl := ui.Text(c, o.Unit).FontSize(theme.FontBody).FontWeight(400).
				FontFeatures("tnum").TextColor(unitColor).SingleLine().Shrink(0)
			if textOpacity < 1 {
				unitEl.Opacity(textOpacity)
			}
		}
	})

	return root
}

// formatAnimatedNumber formats value using the prefix, decimal precision,
// thousands separator, and suffix inferred from template (for example "142.6",
// "$64.20", or "1,240"). It returns false when template does not contain a
// single clean numeric span so callers fall back to template verbatim.
func formatAnimatedNumber(template string, value float64) (string, bool) {
	if template == "" || math.IsNaN(value) || math.IsInf(value, 0) {
		return "", false
	}
	start := -1
	end := -1
	dot := -1
	hasComma := false
	for i := 0; i < len(template); i++ {
		ch := template[i]
		if ch >= '0' && ch <= '9' {
			if start < 0 {
				start = i
			}
			end = i + 1
			continue
		}
		if start >= 0 {
			if ch == '.' && dot < 0 && i+1 < len(template) && template[i+1] >= '0' && template[i+1] <= '9' {
				dot = i
				end = i + 1
				continue
			}
			if ch == ',' && dot < 0 && i+1 < len(template) && template[i+1] >= '0' && template[i+1] <= '9' {
				hasComma = true
				end = i + 1
				continue
			}
			break
		}
	}
	if start < 0 {
		return "", false
	}
	// Reject templates with additional disjoint numeric spans (e.g. "12:30").
	for i := end; i < len(template); i++ {
		if template[i] >= '0' && template[i] <= '9' {
			return "", false
		}
	}
	decimals := 0
	if dot >= 0 {
		decimals = end - dot - 1
	}
	if value < 0 {
		value = 0
	}
	raw := strconv.FormatFloat(value, 'f', decimals, 64)
	if hasComma {
		raw = insertThousandsCommas(raw)
	}
	return template[:start] + raw + template[end:], true
}

func insertThousandsCommas(s string) string {
	intPart, fracPart, hasDot := strings.Cut(s, ".")
	if len(intPart) <= 3 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + len(intPart)/3)
	rem := len(intPart) % 3
	if rem > 0 {
		b.WriteString(intPart[:rem])
		if rem < len(intPart) {
			b.WriteByte(',')
		}
	}
	for i := rem; i < len(intPart); i += 3 {
		if i > rem {
			b.WriteByte(',')
		}
		b.WriteString(intPart[i : i+3])
	}
	if hasDot {
		b.WriteByte('.')
		b.WriteString(fracPart)
	}
	return b.String()
}

func valueBarEntranceAnim(rowIndex int, duration, stagger time.Duration) ui.Animation {
	if duration <= 0 {
		duration = valueBarEntranceDuration
	}
	step := valueBarStaggerStep
	if stagger < 0 {
		step = 0
	} else if stagger > 0 {
		step = stagger
	}
	var delay time.Duration
	if rowIndex > 0 && step > 0 {
		delay = time.Duration(min(rowIndex, valueBarStaggerMaxRows)) * step
	}
	return ui.Animation{
		Duration: duration,
		Delay:    delay,
		Ease:     valueBarEase,
	}
}

func valueBarColors(tok theme.Tokens, tone ValueBarTone) (fill, edge, hairline ui.Color) {
	hairline = tok.Border.Control
	if tone == ValueBarNeutral {
		if tok.Mode == theme.AppearanceBlack {
			return tok.Status.Neutral.SurfaceHover, tok.Border.Hairline, hairline
		}
		edge = ui.Transparent
		if tok.HighContrast {
			edge = tok.Border.Subtle
		}
		return tok.Surface.Hover, edge, hairline
	}

	var t theme.Tone
	switch tone {
	case ValueBarBrand:
		t = tok.Accent.Brand
	case ValueBarSuccess:
		t = tok.Status.Success
	case ValueBarWarning:
		t = tok.Status.Warning
	case ValueBarDanger:
		t = tok.Status.Danger
	default:
		t = tok.Accent.Blue
	}

	if tok.Mode == theme.AppearanceBlack {
		edge = tok.Border.Hairline
		if tok.HighContrast {
			edge = t.Border
		}
		return t.SurfacePressed, edge, hairline
	}
	edge = ui.Transparent
	if tok.HighContrast {
		edge = t.Border
	}
	return t.SurfaceHover, edge, hairline
}
