package table

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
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
// Known zero values render Text cleanly without a bar or baseline hairline.
// Unknown values (Unknown == true, nonfinite, or negative Value) render
// UnknownText (default "—") in muted ink without a bar.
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

const valueBarUpdateDuration = 260 * time.Millisecond

var valueBarUpdateAnim = ui.Animation{Duration: valueBarUpdateDuration, Ease: tablecore.ValueBarEase}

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
	return tablecore.ValueBarScale(n, at)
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
	plan := tablecore.ResolveValueBar(tablecore.ValueBarInput{
		Value:       o.Value,
		Scale:       o.Scale,
		Unknown:     o.Unknown,
		UnknownText: o.UnknownText,
		AnchorEnd:   o.Anchor == ValueBarEnd,
		MinHeight:   o.MinHeight,
		RTL:         c.Direction() == ui.RightToLeft,
	})
	fill := valueBarColors(tok, o.Tone)

	root := ui.Row(c).FillWidth().MinWidth(0).MinHeight(plan.MinHeight).
		Padding(0, 6).AlignItems(ui.Center).Justify(ui.End).Gap(4)
	m := valueBarMotionFor(c, root, o.ReduceMotion)

	entranceP, delay := valueBarEntrance(c, root, ValueBarEntranceOptions{
		RowIndex:     o.RowIndex,
		EntranceKey:  o.EntranceKey,
		Duration:     o.EntranceDuration,
		Stagger:      o.EntranceStagger,
		ReduceMotion: m.cellInstant,
	}, m.windowInstant)

	ratioState := ui.Local(root, "mila-value-bar-ratio-state", func() tablecore.ValueBarRatioState {
		return tablecore.ValueBarRatioState{}
	})
	ratioOp, ratioTarget := ratioState.Step(
		plan.HasPositiveBar, plan.TargetRatio, entranceP,
		o.EntranceKey, m.windowInstant || m.cellInstant, m.inView,
	)

	var drawnRatio float32
	if ratioOp == tablecore.ValueBarRatioAnimate {
		drawnRatio = root.AnimateTo("mila-value-bar-ratio", ratioTarget, valueBarUpdateAnim)
	} else {
		drawnRatio = root.Jump("mila-value-bar-ratio", ratioTarget)
	}

	barRadius := tok.Radius.Control
	var sample func(*ui.Painter, ui.Rect)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if sample != nil {
			sample(p, r)
		}
		if bar, ok := tablecore.ResolveValueBarRect(
			tablecore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H},
			plan, drawnRatio, entranceP, barRadius,
		); ok {
			p.Fill(ui.Rect{X: bar.Rect.X, Y: bar.Rect.Y, W: bar.Rect.W, H: bar.Rect.H}, fill, bar.Radius)
		}
	})

	moving := drawnRatio != plan.TargetRatio
	root.Children(func() {
		if plan.IsUnknown {
			ui.Text(c, plan.UnknownText).FontSize(tok.Typography.Body).FontWeight(400).
				FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
			return
		}
		valueColor := tok.Text.Primary
		valueWeight := 500
		unitColor := tok.Text.Tertiary
		if plan.IsZero {
			valueColor = tok.Text.Secondary
			valueWeight = 400
			unitColor = tok.Text.Muted
		}
		displayText := o.Text
		if entranceP < 1 && !plan.IsZero {
			var animates bool
			displayText, animates = tablecore.FormatValueBarEntranceText(o.Text, o.Value, entranceP, o.FormatValue)
			moving = plan.HasPositiveBar || animates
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

func valueBarColors(tok theme.Tokens, tone ValueBarTone) ui.Color {
	if tone == ValueBarNeutral {
		if tok.Traits.FlatRestingSurfaces {
			return tok.Status.Neutral.SurfaceHover
		}
		return tok.Surface.Hover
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

	if tok.Traits.FlatRestingSurfaces {
		return t.SurfacePressed
	}
	return t.SurfaceHover
}
