package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// DateReelLayout selects date-and-time or time-only drums.
type DateReelLayout uint8

const (
	// DateReelRelative displays a single continuous day drum ("Today",
	// "Tomorrow", "Fri, Nov 13") paired with hour, minute, and optional AM/PM.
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
	// DateReelClockAuto follows Context.Region().HourCycle and the active locale.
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
	ID, Label string
	Time      time.Time
}

// DateReelOptions configures an inline cylindrical date-and-time or time-only reel card.
// Committed values remain caller-owned in *value; turning reels or clicking
// presets edits only the local draft until Confirm is activated. Zero *value
// means absent and seeds the initial draft from Today (or Context.Now) in that
// seed's time.Location without mutating *value during rendering.
type DateReelOptions struct {
	// Title is an optional eyebrow heading above the live summary.
	Title string
	// Label names the picker group for assistive technology.
	Label string
	// ConfirmLabel overrides the primary confirm action text.
	ConfirmLabel string
	// CancelLabel overrides the optional reset/cancel action text.
	CancelLabel string
	// Layout chooses relative days, month/day/year, or time-only drums.
	Layout DateReelLayout
	// Clock chooses locale-automatic, 12-hour, or 24-hour time drums.
	Clock DateReelClock
	// MinuteStep is the finite minute interval (1, 5, 10, 15, 20, or 30; 0 defaults to 5).
	MinuteStep int
	// Constraints limits selectable civil dates via inclusive Min/Max and DisabledDate.
	// DateReelTime ignores these constraints because it does not edit dates.
	Constraints DateConstraints
	// Today provides a deterministic local reference moment and fallback Location.
	Today time.Time
	// Presets supplies optional quick-pick moments in the footer.
	Presets []DateReelPreset
	// Accent overrides the focused lens text and active preset highlight color.
	Accent ui.Color
	// Disabled blocks all interaction and halts active reel motion.
	Disabled bool
	// ReadOnly allows focus inspection without modifying the draft or confirming.
	ReadOnly bool
	// ReduceMotion disables inertia, stagger, and spring travel, snapping at once.
	ReduceMotion bool
	// ShowCancel renders an explicit reset/cancel button beside Confirm.
	ShowCancel bool
	// OnConfirm runs after *value is updated when the user activates Confirm.
	OnConfirm func(time.Time)
	// OnCancel runs when the optional cancel/reset button is activated.
	OnCancel func()
}

const (
	maxReelColumns        = 6
	maxReelDateSearchDays = 732
)

// DateReelState retains uncommitted draft and per-column motion state for one
// DateReel instance. Give each instance its own state and stable Context key.
type DateReelState struct {
	initialized     bool
	observed        time.Time
	draft           time.Time
	dragOriginDraft time.Time
	announced       string
	pendingSpeak    bool
	keyCommits      []reelKeyCommit
	focusCol        int
	requestFocus    bool
	cols            [maxReelColumns]reelColumnState
	handles         [maxReelColumns]ui.Handle
	metrics         reelMetricsCache
	lastColCount    int
	lastColKinds    [maxReelColumns]reelColKind
	lastLayout      DateReelLayout
	lastTwentyFour  bool
	lastYMDOrder    bool
	lastStep        int
	lastTodayNum    int
	lastMinDayNum   int
	lastMaxDayNum   int
}

// Draft returns the current uncommitted date-time candidate, or zero before
// the first frame initializes state.
func (s *DateReelState) Draft() time.Time {
	if s == nil {
		return time.Time{}
	}
	return s.draft
}

// DateReel renders an inline cylindrical date-and-time or time-only wheel card. Turning any
// column, clicking visible entries, scrolling the wheel, typing digits/letters,
// or choosing a quick-pick preset modifies only s.Draft(); *value is written
// and OnConfirm is called only when Confirm is explicitly activated.
// A nil state uses element-local fallback state scoped to the mounted wheel card.
func DateReel(c *ui.Context, s *DateReelState, value *time.Time, o DateReelOptions) ui.Element {
	return dateReelCard(c, s, value, o, 0, nil)
}
