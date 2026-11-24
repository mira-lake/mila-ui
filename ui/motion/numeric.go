package motion

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

// NumericTempo selects the shared rolling spring cadence for dynamic numeric readouts.
type NumericTempo uint8

const (
	// NumericDefault uses a balanced spring (260ms, subtle 0.06 bounce) suited
	// to inline counters, checklist totals and status readouts.
	NumericDefault NumericTempo = iota
	// NumericCompact uses a brisker spring (240ms, 0.14 bounce) suited to
	// count badges, compact pills and step-by-step indicators.
	NumericCompact
	// NumericMetric uses a deliberate zero-bounce spring (320ms) suited to
	// larger KPI totals, capacity meters and chart readouts.
	NumericMetric
)

var (
	numericDefaultAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: .06}}
	numericCompactAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: .14}}
	numericMetricAnim  = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond}}
	numericInstantAnim = ui.Animation{Duration: -1}
)

// NumericOptions configures direction-aware per-digit rolling for NumericText
// and ApplyNumeric. Its zero value is safe: tabular numerals stay enabled,
// changes roll using NumericDefault, and reduced-motion, disabled or hidden
// window states settle immediately without stale replay.
type NumericOptions struct {
	// Tempo selects the shared rolling cadence (defaults to NumericDefault).
	Tempo NumericTempo
	// Animation overrides Tempo when non-nil.
	Animation *ui.Animation
	// ReduceMotion suppresses rolling for this instance, converging with the
	// system ReduceMotion preference.
	ReduceMotion bool
	// InheritFontFeatures keeps the surrounding text's OpenType features
	// instead of assigning "tnum" for this readout.
	InheritFontFeatures bool
	// RollUpOnly keeps the upward roll on both increases and decreases.
	RollUpOnly bool
	// AnimateFormatChanges rolls when only the displayed text changes.
	AnimateFormatChanges bool
}

type numericRollKey struct{}
type numericHandleKey struct{}

type numericRollState struct {
	valid        bool
	value        float64
	down         bool
	hasText      bool
	lastText     string
	animUntil    time.Time
	lateDisabled bool
}

func numericSettleWindow(o NumericOptions) time.Duration {
	a := numericAnimation(o)
	d := a.Duration
	if a.Spring.Duration > d {
		d = a.Spring.Duration
	}
	if d <= 0 {
		d = 350 * time.Millisecond
	}
	return d*2 + 100*time.Millisecond
}

func numericAnimation(o NumericOptions) *ui.Animation {
	if o.Animation != nil {
		return o.Animation
	}
	switch o.Tempo {
	case NumericCompact:
		return &numericCompactAnim
	case NumericMetric:
		return &numericMetricAnim
	default:
		return &numericDefaultAnim
	}
}

// NumericText creates a native ui.Text element displaying text with tabular
// numerals ("tnum") and direction-aware per-digit rolling by default.
// Increasing values roll upward; decreasing values roll downward. Non-finite
// values (NaN or Inf) render without directional rolling and clear the stored
// direction baseline. Formatting-only text changes that keep the same finite
// value synchronize immediately unless AnimateFormatChanges is set. The returned element
// is the native ui.Text node so callers chain typography, color and
// accessibility modifiers directly on it.
func NumericText(c *ui.Context, text string, value float64, o NumericOptions) ui.Element {
	return applyNumeric(c, ui.Text(c, text), text, true, value, o)
}

// ApplyNumeric attaches tabular numerals ("tnum") and direction-aware per-digit
// rolling to an existing ui.Text element by default, returning el for chaining.
// When ReduceMotion (instance or system), disabled or hidden-window conditions
// hold, rolling is suppressed and any in-flight transition settles immediately
// without replaying once motion resumes.
func ApplyNumeric(c *ui.Context, el ui.Element, value float64, o NumericOptions) ui.Element {
	return applyNumeric(c, el, "", false, value, o)
}

func applyNumeric(c *ui.Context, el ui.Element, text string, hasText bool, value float64, o NumericOptions) ui.Element {
	if !o.InheritFontFeatures {
		el.FontFeatures("tnum")
	}
	st := ui.Local(el, numericRollKey{}, func() numericRollState { return numericRollState{} })
	if math.IsNaN(value) || math.IsInf(value, 0) {
		st.valid = false
		st.down = false
		st.hasText = false
		st.lastText = ""
		return el
	}
	valueChanged := st.valid && value != st.value
	if valueChanged {
		st.down = value < st.value
	}
	formatOnly := st.valid && !valueChanged && hasText && st.hasText && text != st.lastText
	st.value = value
	st.valid = true
	if hasText {
		st.hasText = true
		st.lastText = text
	}

	disabledNow := el.IsDisabled()
	if disabledNow {
		st.lateDisabled = true
		st.animUntil = time.Time{}
	}
	now := c.Now()
	suppressed := o.ReduceMotion || c.Preferences().ReduceMotion || disabledNow || st.lateDisabled || c.WindowHidden()
	if (valueChanged || formatOnly && o.AnimateFormatChanges) && !suppressed {
		st.animUntil = now.Add(numericSettleWindow(o))
	} else if suppressed {
		st.animUntil = time.Time{}
	}
	if (!st.animUntil.IsZero() && now.Before(st.animUntil)) || (st.lateDisabled && !disabledNow) {
		ref := handlepool.Local(c, el, numericHandleKey{})
		el.Bind(ref)
		services := c.Services()
		el.Draw(func(_ *ui.Painter, _ ui.Rect) {
			target := c.Resolve(*ref)
			if !target.Valid() {
				return
			}
			d := target.IsDisabled()
			if d != st.lateDisabled {
				st.lateDisabled = d
				if d {
					st.animUntil = time.Time{}
				}
				services.Invalidate()
			}
		})
	}

	if suppressed {
		return el
	}
	if formatOnly && !o.AnimateFormatChanges {
		// Synchronize MyGo's content record immediately without animating, so
		// the next genuine value change still rolls cleanly from the new text.
		return el.ContentTransition(ui.ContentTransition{
			Numeric:   true,
			Down:      st.down && !o.RollUpOnly,
			Animation: &numericInstantAnim,
		})
	}
	return el.ContentTransition(ui.ContentTransition{
		Numeric:   true,
		Down:      st.down && !o.RollUpOnly,
		Animation: numericAnimation(o),
	})
}
