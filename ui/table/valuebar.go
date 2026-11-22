package table

import (
	"math"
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
	// (for example on an explicit dataset swap or replay) replays the short bar
	// growth entrance without moving rows or digits.
	EntranceKey string
	// MinHeight sets the minimum cell content height in DIPs. Nonpositive or
	// nonfinite values default to 26 DIPs.
	MinHeight float32
	// ReduceMotion skips bar entrance and value transitions, snapping directly
	// to the target length. System Preferences.ReduceMotion is also respected.
	ReduceMotion bool
}

const (
	valueBarDefaultMinHeight float32 = 26
	valueBarRadius           float32 = 4
	valueBarInsetY           float32 = 1
	valueBarMinPositiveW     float32 = 3
	valueBarZeroHairlineW    float32 = 1.5
	valueBarEntranceDuration         = 260 * time.Millisecond
	valueBarUpdateDuration           = 200 * time.Millisecond
	valueBarStaggerStep              = 18 * time.Millisecond
	valueBarStaggerMaxRows           = 8
)

var (
	valueBarEase       = ui.CubicBezier(0.16, 1, 0.3, 1)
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
// On initial appearance, row order and digits settle immediately while only the
// bar grows smoothly to its target fraction; once settled it requests no
// further frames. Reordering keyed table rows preserves each bar's settled
// length without replaying entrance motion. ReduceMotion and hidden windows
// snap directly to the target length.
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
	var drawn float32
	switch {
	case reduceMotion:
		st.entered = true
		st.entranceKey = o.EntranceKey
		drawn = root.Jump("mila-value-bar-ratio", target)
	case !st.entered || st.entranceKey != o.EntranceKey:
		st.entered = true
		st.entranceKey = o.EntranceKey
		root.Jump("mila-value-bar-ratio", 0)
		if target > 0 {
			drawn = root.AnimateTo("mila-value-bar-ratio", target, valueBarEntranceAnim(o.RowIndex))
		}
	default:
		drawn = root.AnimateTo("mila-value-bar-ratio", target, valueBarUpdateAnim)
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

	root.Children(func() {
		if isUnknown {
			unknownText := o.UnknownText
			if unknownText == "" {
				unknownText = "—"
			}
			ui.Text(c, unknownText).FontSize(theme.FontBody).FontWeight(400).
				FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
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
		ui.Text(c, o.Text).FontSize(theme.FontBody).FontWeight(valueWeight).
			FontFeatures("tnum").TextColor(valueColor).SingleLine().Ellipsis("…")
		if o.Unit != "" {
			ui.Text(c, o.Unit).FontSize(theme.FontBody).FontWeight(400).
				FontFeatures("tnum").TextColor(unitColor).SingleLine().Shrink(0)
		}
	})

	return root
}

func valueBarEntranceAnim(rowIndex int) ui.Animation {
	var delay time.Duration
	if rowIndex > 0 {
		delay = time.Duration(min(rowIndex, valueBarStaggerMaxRows)) * valueBarStaggerStep
	}
	return ui.Animation{
		Duration: valueBarEntranceDuration,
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
