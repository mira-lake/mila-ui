package table

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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

// ValueBarEntranceOptions configures table-scoped one-shot entrance progress
// shared by ValueBarCell and custom synchronized numeric cells (for example a
// plain currency column alongside value-bar columns).
type ValueBarEntranceOptions struct {
	// RowIndex optionally staggers the one-shot entrance delay (capped at 8
	// rows). Negative values disable stagger delay.
	RowIndex int
	// EntranceKey identifies the generation. A changed key restarts the table
	// clock when motion is enabled. Locally reduced cells leave it running.
	EntranceKey string
	// Duration optionally overrides the one-shot entrance duration. Nonpositive
	// values use the default (2100ms).
	Duration time.Duration
	// Stagger optionally overrides the per-row entrance stagger delay (capped at
	// 8 rows). Zero uses the default (200ms); negative values disable stagger.
	Stagger time.Duration
	// ReduceMotion snaps only this cell's entrance progress to 1. System
	// Preferences.ReduceMotion, Context.Instant(), and hidden or inactive
	// windows settle the table's clock.
	ReduceMotion bool
	// Static marks a cell whose visual output does not vary during entrance (for
	// example a known zero or unknown value) so it joins the table's entrance
	// generation without scheduling animation frames on its own.
	Static bool
}

const (
	valueBarDefaultMinHeight    float32 = 26
	valueBarRadius              float32 = 4
	valueBarInsetY              float32 = 1
	valueBarMinPositiveW        float32 = 3
	valueBarZeroHairlineW       float32 = 1.5
	valueBarEntranceDuration            = 2100 * time.Millisecond
	valueBarUpdateDuration              = 260 * time.Millisecond
	valueBarStaggerStep                 = 200 * time.Millisecond
	valueBarStaggerMaxRows              = 8
	valueBarMaxInferredDecimals         = 9
)

var (
	valueBarEase       = ui.CubicBezier(0.22, 1, 0.36, 1)
	valueBarUpdateAnim = ui.Animation{Duration: valueBarUpdateDuration, Ease: valueBarEase}
)

type activeTableClockKey struct{}
type valueBarClockKey struct{}

type activeTableClockSlot struct {
	clock *valueBarEntranceClock
}

type valueBarEntranceClock struct {
	initialized bool
	entranceKey string
	startedAt   time.Time // zero means settled immediately for this generation
}

type valueBarEntranceCellLocal struct {
	entranceKey string
	maxProgress float32
	initialized bool
}

type valueBarRatioLocal struct {
	mounted     bool
	entranceKey string
	hasBar      bool
}

func withActiveTableEntranceClock(c *ui.Context, tableEl ui.Element, fn func()) {
	if !tableEl.Valid() {
		fn()
		return
	}
	root := c.Root()
	if !root.Valid() {
		fn()
		return
	}
	clock := ui.Local(tableEl, valueBarClockKey{}, func() valueBarEntranceClock {
		return valueBarEntranceClock{}
	})
	slot := ui.Local(root, activeTableClockKey{}, func() activeTableClockSlot {
		return activeTableClockSlot{}
	})
	prev := slot.clock
	slot.clock = clock
	defer func() { slot.clock = prev }()
	fn()
}

func activeTableEntranceClock(c *ui.Context, fallback ui.Element) (clock *valueBarEntranceClock, shared bool) {
	if root := c.Root(); root.Valid() {
		slot := ui.Local(root, activeTableClockKey{}, func() activeTableClockSlot {
			return activeTableClockSlot{}
		})
		if slot != nil && slot.clock != nil {
			return slot.clock, true
		}
	}
	if fallback.Valid() {
		return ui.Local(fallback, valueBarClockKey{}, func() valueBarEntranceClock {
			return valueBarEntranceClock{}
		}), false
	}
	return nil, false
}

// ValueBarEntranceProgress returns the eased entrance progress in [0, 1] for a
// cell inside the enclosing Table (or anchored to host when called outside a
// Table), sharing the same table-instance generation clock as ValueBarCell.
//
// Because the clock lives on the Table element rather than virtualized row
// elements, scrolling rows out of view and back does not replay a settled
// entrance. Inside a Hidden(true) container the table remains mounted so
// elapsed time advances while hidden, matching native MyGo Hidden semantics;
// unmounting and remounting the table starts a fresh entrance generation.
// Use the visible readout or its cell as host. A laid-out host with no
// visible area requests no animation frames. Set o.ReduceMotion to skip the
// entrance for this cell independently of Table's row motion option.
func ValueBarEntranceProgress(c *ui.Context, host ui.Element, o ValueBarEntranceOptions) float32 {
	m := valueBarMotionFor(c, host, o.ReduceMotion)
	o.ReduceMotion = m.cellInstant
	progress, delay := valueBarEntrance(c, host, o, m.windowInstant)
	moving := progress < 1 && !o.Static
	if sample := m.observe(c, host, moving); sample != nil {
		// The host can be an inline text span and owns both its paint slots.
		overlay.Owner(c, valueBarProbeKey(host.ID())).AccessHidden(true).Draw(sample)
	}
	if m.inView && moving {
		requestValueBarFrame(c, delay)
	}
	return progress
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
		windowInstant: c.Preferences().ReduceMotion || c.WindowHidden() || !c.WindowActive() || c.Instant(),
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

// valueBarEntrance samples the shared clock without scheduling work. A positive
// delay is the time until this row starts moving.
func valueBarEntrance(c *ui.Context, host ui.Element, o ValueBarEntranceOptions, windowInstant bool) (progress float32, delay time.Duration) {
	var cell *valueBarEntranceCellLocal
	newGeneration := true
	if host.Valid() {
		cell = ui.Local(host, "mila-value-bar-entrance", func() valueBarEntranceCellLocal {
			return valueBarEntranceCellLocal{}
		})
		if cell != nil {
			newGeneration = !cell.initialized || cell.entranceKey != o.EntranceKey
			if newGeneration {
				*cell = valueBarEntranceCellLocal{initialized: true, entranceKey: o.EntranceKey}
			} else if cell.maxProgress == 1 && !windowInstant {
				return 1, 0
			}
		}
	}

	clock, shared := activeTableEntranceClock(c, host)
	now := c.Now()
	if clock != nil {
		snapClock := windowInstant || (!shared && o.ReduceMotion)
		// The first host establishes the origin even if it opts out. After
		// that, an unchanged or locally reduced host cannot restart its peers.
		if !clock.initialized || (newGeneration && (snapClock || !o.ReduceMotion) && clock.entranceKey != o.EntranceKey) {
			*clock = valueBarEntranceClock{initialized: true, entranceKey: o.EntranceKey, startedAt: now}
		}
		if snapClock {
			clock.startedAt = time.Time{}
		}
	}

	if windowInstant || o.ReduceMotion || clock == nil || clock.startedAt.IsZero() {
		if cell != nil {
			cell.maxProgress = 1
		}
		return 1, 0
	}

	dur, stagger := valueBarEntranceTiming(o.RowIndex, o.Duration, o.Stagger)
	elapsed := max(0, now.Sub(clock.startedAt))
	if elapsed < stagger {
		delay = stagger - elapsed
	} else if active := elapsed - stagger; active < dur {
		u := float32(float64(active) / float64(dur))
		progress = clampUnit(valueBarEase(u))
	} else {
		progress = 1
	}

	if cell != nil {
		progress = max(progress, cell.maxProgress)
		cell.maxProgress = progress
	}
	return progress, delay
}

func requestValueBarFrame(c *ui.Context, delay time.Duration) {
	if delay > 0 {
		c.After(delay)
	} else {
		c.AnimationFrame()
	}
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
// while one table-scoped entrance progress sweeps each horizontal bar from its
// anchor edge and counts up compatible tabular numeric readouts in lockstep;
// once settled it requests no further frames. Virtualized scrolling and keyed
// row reorders preserve the table's settled generation without replaying
// entrance motion. Assistive technology receives exact Text and Unit from the
// first frame, and readout ink keeps full semantic token contrast throughout.
// ReduceMotion, Context.Instant(), and hidden or inactive windows snap to the
// target length and exact readout. Disabled and fully clipped cells request
// no animation frames.
func ValueBarCell(c *ui.Context, o ValueBarOptions) ui.Element {
	tok := theme.TokensFor(c.Theme())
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
		radius := min(valueBarRadius, min(barW, barH)/2)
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
		displayText := o.Text
		if entranceP < 1 && !isZero {
			var animates bool
			displayText, animates = formatValueBarEntranceText(o, entranceP)
			moving = hasPositiveBar || animates
			if m.inView && moving {
				requestValueBarFrame(c, delay)
			}
		}
		valEl := ui.Text(c, displayText).FontSize(theme.FontBody).FontWeight(valueWeight).
			FontFeatures("tnum").TextColor(valueColor).SingleLine().Ellipsis("…")
		if o.Text != "" && displayText != o.Text {
			// Expose the exact settled reading to assistive technology from frame 0.
			valEl.Label(o.Text)
		}
		if o.Unit != "" {
			ui.Text(c, o.Unit).FontSize(theme.FontBody).FontWeight(400).
				FontFeatures("tnum").TextColor(unitColor).SingleLine().Shrink(0)
		}
	})
	sample = m.observe(c, root, moving)
	return root
}

// formatValueBarEntranceText reports whether a positive cell has a count-up,
// including frames where rounding still yields the same text.
func formatValueBarEntranceText(o ValueBarOptions, progress float32) (string, bool) {
	current := o.Value * float64(progress)
	if o.FormatValue != nil {
		return o.FormatValue(current), true
	}
	if spec, ok := parseNumberTemplate(o.Text, o.Value); ok {
		return spec.format(o.Text, current), true
	}
	return o.Text, false
}

type numberTemplateSpec struct {
	start    int
	end      int
	decimals int
	hasComma bool
}

// parseNumberTemplate parses a single unambiguous nonnegative decimal readout
// from template and checks that its parsed numeric magnitude matches target.
// Ambiguous inputs (rescaled units such as "12.3%" for 0.123, European decimal
// commas such as "12,3 h", zero-padded integers such as "0012.3", scientific
// notation, multiple numeric spans, or excessive fractional precision) are
// rejected so callers fall back to Text verbatim unless FormatValue is set.
func parseNumberTemplate(template string, target float64) (numberTemplateSpec, bool) {
	if template == "" || math.IsNaN(target) || math.IsInf(target, 0) || target <= 0 {
		return numberTemplateSpec{}, false
	}
	start := -1
	end := -1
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
			if (ch == '.' || ch == ',') && i+1 < len(template) && template[i+1] >= '0' && template[i+1] <= '9' {
				end = i + 1
				continue
			}
			break
		}
	}
	if start < 0 {
		return numberTemplateSpec{}, false
	}
	// Reject adjacent sign or separator characters before/after the span.
	if start > 0 {
		prev := template[start-1]
		if prev == '-' || prev == '+' || prev == '.' || prev == ',' {
			return numberTemplateSpec{}, false
		}
	}
	if end < len(template) {
		next := template[end]
		if next == '.' || next == ',' {
			return numberTemplateSpec{}, false
		}
		if (next == 'e' || next == 'E') && end+1 < len(template) {
			afterE := template[end+1]
			if afterE == '+' || afterE == '-' || (afterE >= '0' && afterE <= '9') {
				return numberTemplateSpec{}, false
			}
		}
	}
	// Reject templates with additional disjoint numeric spans (e.g. "12:30", "1.2e5").
	for i := end; i < len(template); i++ {
		if template[i] >= '0' && template[i] <= '9' {
			return numberTemplateSpec{}, false
		}
	}

	token := template[start:end]
	intPart, fracPart, hasDot := strings.Cut(token, ".")
	if intPart == "" {
		return numberTemplateSpec{}, false
	}
	decimals := 0
	if hasDot {
		if len(fracPart) == 0 || len(fracPart) > valueBarMaxInferredDecimals {
			return numberTemplateSpec{}, false
		}
		for i := 0; i < len(fracPart); i++ {
			if fracPart[i] < '0' || fracPart[i] > '9' {
				return numberTemplateSpec{}, false
			}
		}
		decimals = len(fracPart)
	}

	if len(intPart) > 1 && intPart[0] == '0' {
		return numberTemplateSpec{}, false
	}
	comma := strings.IndexByte(intPart, ',')
	numeral := token
	if comma >= 0 {
		if comma > 3 {
			return numberTemplateSpec{}, false
		}
		// A finite float64 has at most 309 integer digits. Strip grouping
		// into scratch and let ParseFloat round the complete decimal once.
		const maxIntegerDigits = 309
		var buf [maxIntegerDigits + 1 + valueBarMaxInferredDecimals]byte
		clean := append(buf[:0], intPart[:comma]...)
		for group := range strings.SplitSeq(intPart[comma+1:], ",") {
			if len(group) != 3 || len(clean)+3 > maxIntegerDigits {
				return numberTemplateSpec{}, false
			}
			clean = append(clean, group...)
		}
		clean = append(clean, token[len(intPart):]...)
		numeral = string(clean)
	}
	parsed, err := strconv.ParseFloat(numeral, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return numberTemplateSpec{}, false
	}
	// Ensure the displayed numeral represents target on the same unit scale.
	step := math.Pow10(-decimals)
	tol := 0.500001*step + 1e-9*max(1, math.Abs(target))
	if math.Abs(parsed-target) > tol {
		return numberTemplateSpec{}, false
	}

	return numberTemplateSpec{
		start:    start,
		end:      end,
		decimals: decimals,
		hasComma: comma >= 0,
	}, true
}

func (s numberTemplateSpec) format(template string, current float64) string {
	var buf [32]byte
	number := strconv.AppendFloat(buf[:0], current, 'f', s.decimals, 64)
	integerDigits := len(number)
	if s.decimals > 0 {
		integerDigits -= 1 + s.decimals
	}
	if !s.hasComma || integerDigits <= 3 {
		return template[:s.start] + string(number) + template[s.end:]
	}

	var b strings.Builder
	b.Grow(s.start + len(number) + (integerDigits-1)/3 + len(template[s.end:]))
	b.WriteString(template[:s.start])
	first := (integerDigits-1)%3 + 1
	b.Write(number[:first])
	for i := first; i < integerDigits; i += 3 {
		b.WriteByte(',')
		b.Write(number[i : i+3])
	}
	b.Write(number[integerDigits:])
	b.WriteString(template[s.end:])
	return b.String()
}

func valueBarEntranceTiming(rowIndex int, duration, stagger time.Duration) (dur, delay time.Duration) {
	dur = valueBarEntranceDuration
	if duration > 0 {
		dur = duration
	}
	step := valueBarStaggerStep
	if stagger < 0 {
		step = 0
	} else if stagger > 0 {
		step = stagger
	}
	if rowIndex > 0 && step > 0 {
		n := time.Duration(min(rowIndex, valueBarStaggerMaxRows))
		if step > math.MaxInt64/n {
			delay = math.MaxInt64
		} else {
			delay = n * step
		}
	}
	return dur, delay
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
