package table

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
)

const (
	valueBarEntranceDuration    = 2100 * time.Millisecond
	valueBarStaggerStep         = 200 * time.Millisecond
	valueBarStaggerMaxRows      = 8
	valueBarMaxInferredDecimals = 9
)

// ValueBarEntranceOptions configures one-shot entrance progress for ValueBarCell
// and custom numeric cells. A Table with a non-nil *ui.ListState synchronizes
// those cells on its shared clock.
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

// ValueBarEntranceProgress returns the eased entrance progress in [0, 1].
// A Table with a non-nil *ui.ListState shares its generation clock with
// ValueBarCell and other cells in the table. In a Table with nil state or
// outside a Table, the clock belongs to host.
//
// With a shared clock, scrolling rows out of view and back preserves a settled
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
		progress = uimath.Clamp01(valueBarEase(u))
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
		motion.RequestContextFrame(c)
	}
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
