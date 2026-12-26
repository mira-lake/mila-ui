package calendar

import (
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// DateReelLayout selects date-and-time or time-only drums.
type DateReelLayout uint8

const (
	// DateReelRelative displays a single continuous day drum ("Today" for the
	// current day and localized dates such as "Fri, Nov 13" for other days)
	// paired with hour, minute, and optional AM/PM.
	DateReelRelative DateReelLayout = iota
	// DateReelCalendar displays independent month, day-of-month, and year
	// drums paired with hour, minute, and optional AM/PM.
	DateReelCalendar
	// DateReelTime displays only hour, minute, and optional AM/PM drums.
	// Dates and Location are retained; date constraints are ignored.
	DateReelTime
)

// DateReelClock controls 12-hour vs 24-hour time drums.
type DateReelClock uint8

const (
	// DateReelClockAuto follows Context.Region().Get().HourCycle and the active locale.
	DateReelClockAuto DateReelClock = iota
	// DateReelClock12 shows 1..12 hours with an AM/PM drum.
	DateReelClock12
	// DateReelClock24 shows 00..23 hours without a period drum.
	DateReelClock24
)

// DateReelPreset defines a caller-supplied quick-pick moment in the caller's
// intended time.Location. Choosing a preset updates only the local draft.
// DateReelTime uses only Time.Hour and Time.Minute as wall-clock components,
// retaining the draft date and Location rather than converting the preset.
// An empty ID identifies a preset by its position in Presets. Repeated
// nonempty IDs identify presets by their occurrence order within that ID.
type DateReelPreset struct {
	// ID stably identifies the preset; empty falls back to slice position.
	ID string
	// Label is the caller-localized button text shown for the preset.
	Label string
	// Time is the quick-pick moment applied to the local reel draft.
	Time time.Time
}

// DateReelOptions configures an inline cylindrical date-and-time or time-only reel card.
// Committed values remain caller-owned in value; turning reels or clicking
// presets edits only the local draft until Confirm is activated. A zero value
// means absent and seeds the initial draft from Today (or Context.Now) in that
// seed's time.Location without mutating value during rendering.
// Apply disabled state via the returned element's .Disabled(...) method and
// reduced motion via window preferences, motion.Adopt, or theme.WithReducedMotion.
type DateReelOptions struct {
	// Title is an optional eyebrow heading above the live summary.
	Title prop.Text
	// Label names the picker group for assistive technology.
	Label prop.Text
	// ConfirmLabel overrides the primary confirm action text.
	ConfirmLabel prop.Text
	// CancelLabel overrides the optional reset/cancel action text.
	CancelLabel prop.Text
	// Layout chooses relative days, month/day/year, or time-only drums.
	Layout DateReelLayout
	// Clock chooses locale-automatic, 12-hour, or 24-hour time drums.
	Clock DateReelClock
	// MinuteStep is the finite minute interval (1, 5, 10, 15, 20, or 30; 0 defaults to 5).
	MinuteStep int
	// Constraints limits selectable civil dates via inclusive Min/Max and DisabledDate.
	// DateReelTime ignores these constraints because it does not edit dates.
	Constraints func() DateConstraints
	// Today provides a deterministic local reference moment and fallback Location.
	Today func() time.Time
	// Presets supplies optional quick-pick moments in the footer.
	Presets func() []DateReelPreset
	// Accent overrides the focused lens text and active preset highlight color.
	Accent func() s.Color
	// ReadOnly allows focus inspection without modifying the draft or confirming.
	ReadOnly prop.Bool
	// ShowCancel renders an explicit reset/cancel button beside Confirm.
	ShowCancel bool
	// OnConfirm runs after value is updated when the user activates Confirm.
	OnConfirm func(time.Time)
	// OnCancel runs when the optional cancel/reset button is activated.
	OnCancel func()
}

// DateReelState retains uncommitted draft and per-column motion state for one
// DateReel instance. The zero value is ready. Give each instance its own state.
type DateReelState struct {
	core        calendarcore.ReelState
	metrics     reelMetricsCache
	rev         *ui.Signal[uint64]
	draftSig    *ui.Signal[time.Time]
	owner       *reelCardCtrl
	boundSig    weak.Pointer[ui.Signal[time.Time]]
	boundHasSig bool
	boundInit   bool
}

// Draft returns the current uncommitted date-time candidate reactively, or zero
// before the first frame initializes state.
func (st *DateReelState) Draft() time.Time {
	if st == nil {
		return time.Time{}
	}
	st.ensureSignals()
	return st.draftSig.Get()
}

// DateReel renders an inline cylindrical date-and-time or time-only wheel card.
// Turning any column, clicking visible entries, scrolling the wheel, typing
// digits/letters, or choosing a quick-pick preset modifies only state.Draft();
// value is written and OnConfirm is called only when Confirm is explicitly
// activated. A nil state uses component-local fallback state scoped to the
// mounted wheel card. A nil value uses component-local committed state scoped
// to the mounted wheel card so callback-only usage retains confirmed moments.
// Columns step forward on KeyDown and backward on KeyUp to match the visual
// cylinder order; assistive stepper increment and decrement currently map
// directly onto KeyUp and KeyDown and follow those same key directions.
func DateReel(state *DateReelState, value *ui.Signal[time.Time], o DateReelOptions) ui.Element {
	return dateReelCard(state, value, o, nil, nil, nil)
}
