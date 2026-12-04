package table

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	// still rendering their formatted text. Values above Scale use the maximum
	// bar width and retain their original readout.
	Scale float64
	// Text is the caller-formatted exact readout, rendered with tabular
	// numerals aligned to the column's trailing edge. Assistive technology
	// always receives Text (plus Unit) from the first frame even while visual
	// count-up animation is in progress.
	Text string
	// FormatValue optionally formats an intermediate nonnegative value during
	// the entrance count-up (for example func(v float64) string { return fmt.Sprintf("%.1f%%", v*100) }).
	// When nil, ValueBarCell animates Text only when Text contains a single
	// unambiguous decimal span whose magnitude matches Value; otherwise Text
	// is displayed verbatim throughout the entrance.
	FormatValue func(value float64) string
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
	// EntranceKey optionally identifies an entrance generation. Changing it
	// on a cell with motion enabled replays the bar sweep and count-up (for
	// example after a dataset swap) without moving rows or alignment.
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
	// to the target length and exact readout. System Preferences.ReduceMotion,
	// Context.Instant(), hidden or inactive windows and disabled cells also snap.
	// Set this field independently of Table's row motion option.
	ReduceMotion bool
}

const (
	valueBarDefaultMinHeight float32 = 26
	valueBarInsetY           float32 = 1
	valueBarMinPositiveW     float32 = 3
	valueBarZeroHairlineW    float32 = 1.5
	valueBarUpdateDuration           = 260 * time.Millisecond
)

var (
	valueBarEase       = ui.CubicBezier(0.22, 1, 0.36, 1)
	valueBarUpdateAnim = ui.Animation{Duration: valueBarUpdateDuration, Ease: valueBarEase}
)

type valueBarRatioLocal struct {
	mounted     bool
	entranceKey string
	hasBar      bool
}

type valueBarMotion struct {
	inView, windowInstant, cellInstant bool
	lateDisabled                       *bool
}

type valueBarVisibility struct {
	seen, disabled bool
}

func valueBarMotionFor(c *ui.Context, host ui.Element, reduced bool) valueBarMotion {
	m := valueBarMotion{
		windowInstant: motion.Reduced(c, false) || c.WindowHidden() || !c.WindowActive() || c.Instant(),
		cellInstant:   reduced,
	}
	if m.windowInstant || reduced || !host.Valid() {
		return m
	}
	m.inView = host.InView()
	m.cellInstant = host.IsDisabled()
	visibility := ui.Local(host, "value-bar-visibility", func() valueBarVisibility { return valueBarVisibility{} })
	if !m.inView {
		// A fresh mount has no committed bounds yet. Start the clock, but
		// schedule its first frame only once layout puts the cell in view.
		r := host.LayoutBounds()
		m.cellInstant = m.cellInstant || visibility.seen || r.W > 0 && r.H > 0
	} else {
		visibility.seen = true
		m.lateDisabled = &visibility.disabled
		m.cellInstant = m.cellInstant || *m.lateDisabled
	}
	return m
}

type valueBarProbeKey uint64

func (m valueBarMotion) observe(c *ui.Context, host ui.Element, moving bool) func(*ui.Painter, ui.Rect) {
	if m.lateDisabled == nil || (!moving && !*m.lateDisabled) {
		return nil
	}
	// A caller can sample one host more than once or supply its own drawing.
	// Observe the completed tree once without replacing either paint slot.
	ref := handlepool.Local(c, host, valueBarProbeKey(0))
	if c.Resolve(*ref).Valid() {
		return nil
	}
	host.Bind(ref)
	watch := paintutil.WatchDisabledHandle(c, ref)
	return func(_ *ui.Painter, _ ui.Rect) { watch.Sample(c, m.lateDisabled) }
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
// while an entrance progress sweeps each horizontal bar from its anchor edge
// and counts up compatible tabular numeric readouts in lockstep; once settled
// it requests no further frames. Inside a Table with a non-nil *ui.ListState,
// cells share one table-scoped clock so virtualized scrolling and keyed row
// reorders preserve the settled generation without replaying entrance motion;
// with a nil state or outside a Table, the clock belongs to the cell host.
// Assistive technology receives exact Text and Unit from the
// first frame, and readout ink keeps full semantic token contrast throughout.
// ReduceMotion, Context.Instant(), and hidden or inactive windows snap to the
// target length and exact readout. Disabled and fully clipped cells request
// no animation frames.
func ValueBarCell(c *ui.Context, o ValueBarOptions) ui.Element {
	tok := theme.TokensOf(c)
	isUnknown := o.Unknown || math.IsNaN(o.Value) || math.IsInf(o.Value, 0) || o.Value < 0
	isZero := !isUnknown && o.Value == 0
	hasValidScale := !math.IsNaN(o.Scale) && !math.IsInf(o.Scale, 0) && o.Scale > 0
	hasPositiveBar := !isUnknown && o.Value > 0 && hasValidScale

	var targetRatio float32
	if hasPositiveBar {
		ratio := o.Value / o.Scale
		if ratio > 1 {
			ratio = 1
		}
		if ratio > 0 {
			targetRatio = float32(ratio)
		}
	}

	minH := o.MinHeight
	if !(minH > 0 && minH <= math.MaxFloat32) {
		minH = valueBarDefaultMinHeight
	}

	rtl := c.Direction() == ui.RightToLeft
	anchorRight := (o.Anchor == ValueBarEnd) != rtl
	fill, edge, hairline := valueBarColors(tok, o.Tone)

	root := ui.Row(c).FillWidth().MinWidth(0).MinHeight(minH).
		Padding(0, 6).AlignItems(ui.Center).Justify(ui.End).Gap(4)
	m := valueBarMotionFor(c, root, o.ReduceMotion)

	entranceP, delay := valueBarEntrance(c, root, ValueBarEntranceOptions{
		RowIndex:     o.RowIndex,
		EntranceKey:  o.EntranceKey,
		Duration:     o.EntranceDuration,
		Stagger:      o.EntranceStagger,
		ReduceMotion: m.cellInstant,
	}, m.windowInstant)

	ratioState := ui.Local(root, "mila-value-bar-ratio-state", func() valueBarRatioLocal {
		return valueBarRatioLocal{}
	})

	var drawnRatio float32
	switch {
	case !hasPositiveBar:
		// Entering unknown, measured zero, or invalid scale clears any prior bar
		// immediately instead of decaying a stale positive bar behind the readout.
		drawnRatio = root.Jump("mila-value-bar-ratio", 0)
		ratioState.mounted = true
		ratioState.entranceKey = o.EntranceKey
		ratioState.hasBar = false
	case entranceP < 1:
		// During entrance, entranceP is the single progress source for both bar
		// width and numeric count-up; keep the update channel pinned to targetRatio
		// so data updates mid-entrance stay synchronized with the row delay/curve.
		drawnRatio = root.Jump("mila-value-bar-ratio", targetRatio)
		ratioState.mounted = true
		ratioState.entranceKey = o.EntranceKey
		ratioState.hasBar = true
	case m.windowInstant || m.cellInstant || !m.inView || !ratioState.mounted || ratioState.entranceKey != o.EntranceKey || !ratioState.hasBar:
		// Newly materialized settled rows (for example via virtualized scroll)
		// and reduced-motion updates jump straight to targetRatio.
		drawnRatio = root.Jump("mila-value-bar-ratio", targetRatio)
		ratioState.mounted = true
		ratioState.entranceKey = o.EntranceKey
		ratioState.hasBar = true
	default:
		// Settled positive-to-positive data update eases smoothly to the new ratio.
		drawnRatio = root.AnimateTo("mila-value-bar-ratio", targetRatio, valueBarUpdateAnim)
	}

	barRadius := tok.Radius.Control
	var sample func(*ui.Painter, ui.Rect)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if sample != nil {
			sample(p, r)
		}
		if isUnknown || r.W <= 0 || r.H <= 0 {
			return
		}
		barH := max(0, r.H-valueBarInsetY*2)
		if barH <= 0 {
			return
		}
		if isZero {
			lineH := max(2, barH-6)
			lineW := min(r.W, valueBarZeroHairlineW)
			x := r.X
			if anchorRight {
				x = r.X + r.W - lineW
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-lineH)/2, W: lineW, H: lineH}, hairline, lineW/2)
			return
		}
		if !hasPositiveBar {
			return
		}
		sliver := min(r.W, valueBarMinPositiveW)
		baseW := max(r.W*drawnRatio, sliver)
		baseW = min(baseW, r.W)
		barW := baseW * entranceP
		if barW <= 0 {
			return
		}
		x := r.X
		if anchorRight {
			x = r.X + r.W - barW
		}
		barRect := ui.Rect{X: x, Y: r.Y + valueBarInsetY, W: barW, H: barH}
		radius := min(barRadius, min(barW, barH)/2)
		p.Fill(barRect, fill, radius)
		if edge != ui.Transparent && edge != (ui.Color{}) {
			p.Stroke(barRect, edge, radius, 1)
		}
	})

	moving := drawnRatio != targetRatio
	root.Children(func() {
		if isUnknown {
			unknownText := o.UnknownText
			if unknownText == "" {
				unknownText = "—"
			}
			ui.Text(c, unknownText).FontSize(tok.Typography.Body).FontWeight(400).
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
		displayText := o.Text
		if entranceP < 1 && !isZero {
			var animates bool
			displayText, animates = formatValueBarEntranceText(o, entranceP)
			moving = hasPositiveBar || animates
			if m.inView && moving {
				requestValueBarFrame(c, delay)
			}
		}
		valEl := ui.Text(c, displayText).FontSize(tok.Typography.Body).FontWeight(valueWeight).
			FontFeatures("tnum").TextColor(valueColor).SingleLine().Ellipsis("…")
		if o.Text != "" && displayText != o.Text {
			// Expose the exact settled reading to assistive technology from frame 0.
			valEl.Label(o.Text)
		}
		if o.Unit != "" {
			ui.Text(c, o.Unit).FontSize(tok.Typography.Body).FontWeight(400).
				FontFeatures("tnum").TextColor(unitColor).SingleLine().Shrink(0)
		}
	})
	sample = m.observe(c, root, moving)
	return root
}

func clampUnit(v float32) float32 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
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
		fallthrough
	case ValueBarAccent:
		t = tok.ToneFromSeed(tok.Action.Primary)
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
