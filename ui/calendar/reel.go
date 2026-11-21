package calendar

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	sharedi18n "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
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

// DateReelPickerOptions configures a trigger button and popover hosting a DateReel.
// Opening initializes the popover draft from *value; Cancel, Escape, and outside
// dismissal discard the draft and return focus to the trigger.
type DateReelPickerOptions struct {
	DateReelOptions
	// Placeholder is shown on the trigger when *value is zero.
	Placeholder string
	// Clearable adds an explicit clear action when *value is non-zero.
	Clearable bool
	// OnChange runs after explicit Confirm or Clear updates *value.
	OnChange func(time.Time)
}

const maxReelColumns = 6

// DateReelState retains uncommitted draft and per-column motion state for one
// DateReel instance. Give each instance its own state and stable Context key.
type DateReelState struct {
	initialized     bool
	hasObserved     bool
	observed        time.Time
	draft           time.Time
	dragOriginDraft time.Time
	announced       string
	pendingSpeak    bool
	focusCol        int
	requestFocus    bool
	cols            [maxReelColumns]reelColumnState
	handles         [maxReelColumns]ui.Handle
	metrics         reelMetricsCache
	lastColCount    int
	lastLayout      DateReelLayout
	lastTwentyFour  bool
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

// DateReelFieldState retains popover open state and uncommitted reel state for
// one DateReelPicker instance. Do not share across instances or windows.
type DateReelFieldState struct {
	Open    bool
	wasOpen bool
	reel    DateReelState
}

// Draft returns the popover's current uncommitted candidate while open, or zero
// before opening.
func (s *DateReelFieldState) Draft() time.Time {
	if s == nil {
		return time.Time{}
	}
	return s.reel.Draft()
}

func reelLocale(c *ui.Context) string {
	if loc := c.Locale(); loc != "" {
		return loc
	}
	return "zh-Hans"
}

func reelText(c *ui.Context, key string, args map[string]any) string {
	return sharedi18n.Text(c, "calendarReel"+key, args)
}

func normalizeMinuteStep(step int) int {
	switch {
	case step == 0:
		return 5
	case step <= 1:
		return 1
	case step <= 5:
		return 5
	case step <= 10:
		return 10
	case step <= 15:
		return 15
	case step <= 20:
		return 20
	default:
		return 30
	}
}

func resolveTwentyFourHour(c *ui.Context, clock DateReelClock) bool {
	switch clock {
	case DateReelClock12:
		return false
	case DateReelClock24:
		return true
	default:
		switch c.Region().HourCycle {
		case 12:
			return false
		case 24:
			return true
		}
		sample := time.Date(2026, time.January, 1, 15, 0, 0, 0, time.UTC)
		formatted := i18n.FormatDate(reelLocale(c), sample, i18n.DateOptions{Skeleton: "jm"})
		return strings.Contains(formatted, "15")
	}
}

func reelReferenceNow(c *ui.Context, value, today time.Time) time.Time {
	ref := today
	if ref.IsZero() {
		ref = c.Now()
	}
	if !value.IsZero() {
		return ref.In(value.Location())
	}
	return ref
}

func sameWallMoment(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return a.IsZero() && b.IsZero()
	}
	return a.Year() == b.Year() &&
		a.Month() == b.Month() &&
		a.Day() == b.Day() &&
		a.Hour() == b.Hour() &&
		a.Minute() == b.Minute() &&
		a.Second() == b.Second() &&
		a.Nanosecond() == b.Nanosecond() &&
		a.Location().String() == b.Location().String() &&
		a.Equal(b)
}

func snapMomentToStep(t time.Time, step int) time.Time {
	loc := t.Location()
	totalMin := t.Hour()*60 + t.Minute()
	snapped := int(math.Round(float64(totalMin)/float64(step))) * step
	maxSlot := 24*60 - step
	if snapped > maxSlot {
		snapped = maxSlot
	}
	if snapped < 0 {
		snapped = 0
	}
	return time.Date(t.Year(), t.Month(), t.Day(), snapped/60, snapped%60, 0, 0, loc)
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func reelBounds(today time.Time, layout DateReelLayout, cons DateConstraints) (minDay, maxDay time.Time) {
	loc := today.Location()
	base := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, loc)
	if layout == DateReelCalendar {
		minDay = time.Date(base.Year()-100, time.January, 1, 0, 0, 0, 0, loc)
		maxDay = time.Date(base.Year()+10, time.December, 31, 0, 0, 0, 0, loc)
	} else {
		minDay = base.AddDate(0, 0, -30)
		maxDay = base.AddDate(1, 0, 0)
	}
	if !cons.Min.IsZero() {
		minDay = time.Date(cons.Min.Year(), cons.Min.Month(), cons.Min.Day(), 0, 0, 0, 0, loc)
	}
	if !cons.Max.IsZero() {
		maxDay = time.Date(cons.Max.Year(), cons.Max.Month(), cons.Max.Day(), 0, 0, 0, 0, loc)
	}
	if dateNumber(maxDay) < dateNumber(minDay) {
		maxDay = minDay
	}
	return minDay, maxDay
}

func dayAllowed(d time.Time, minDay, maxDay time.Time, cons DateConstraints) bool {
	dn := dateNumber(d)
	if dn < dateNumber(minDay) || dn > dateNumber(maxDay) {
		return false
	}
	if cons.DisabledDate != nil && cons.DisabledDate(civil(d)) {
		return false
	}
	return true
}

func clampMomentToValidDay(candidate, minDay, maxDay time.Time, cons DateConstraints) (time.Time, bool) {
	loc := candidate.Location()
	hr, mn := candidate.Hour(), candidate.Minute()
	d := time.Date(candidate.Year(), candidate.Month(), candidate.Day(), 0, 0, 0, 0, loc)
	if dateNumber(d) < dateNumber(minDay) {
		d = minDay
	}
	if dateNumber(d) > dateNumber(maxDay) {
		d = maxDay
	}
	if dayAllowed(d, minDay, maxDay, cons) {
		return time.Date(d.Year(), d.Month(), d.Day(), hr, mn, 0, 0, loc), true
	}
	// Search outward symmetrically within bounded window for nearest allowed civil day.
	totalSpan := min(dateDays(minDay, maxDay), 732)
	for offset := 1; offset <= totalSpan; offset++ {
		fwd := d.AddDate(0, 0, offset)
		if dateNumber(fwd) <= dateNumber(maxDay) && dayAllowed(fwd, minDay, maxDay, cons) {
			return time.Date(fwd.Year(), fwd.Month(), fwd.Day(), hr, mn, 0, 0, loc), true
		}
		back := d.AddDate(0, 0, -offset)
		if dateNumber(back) >= dateNumber(minDay) && dayAllowed(back, minDay, maxDay, cons) {
			return time.Date(back.Year(), back.Month(), back.Day(), hr, mn, 0, 0, loc), true
		}
	}
	return time.Date(d.Year(), d.Month(), d.Day(), hr, mn, 0, 0, loc), false
}

func formatReelTime(c *ui.Context, t time.Time, twentyFour bool) string {
	hc := 12
	skel := "jm"
	if twentyFour {
		hc = 24
		skel = "Hm"
	}
	return i18n.FormatDate(reelLocale(c), t, i18n.DateOptions{Skeleton: skel, HourCycle: hc})
}

func formatRelativeDayWord(locale string, target, today time.Time) (string, bool) {
	diff := dateDays(today, target) - 1
	if diff >= -1 && diff <= 1 {
		word := i18n.FormatRelativeTime(locale, float64(diff), i18n.RelativeDay, i18n.RelativeTimeOptions{Auto: true})
		if word != "" {
			r := []rune(word)
			if r[0] >= 'a' && r[0] <= 'z' {
				r[0] -= 'a' - 'A'
				word = string(r)
			}
			return word, true
		}
	}
	return "", false
}

func formatReelHeadline(c *ui.Context, t, today time.Time, twentyFour bool) string {
	locale := reelLocale(c)
	dayPart, ok := formatRelativeDayWord(locale, t, today)
	if !ok {
		skel := "MMMEd"
		if t.Year() != today.Year() {
			skel = "yMMMEd"
		}
		dayPart = formatReelDate(locale, t, skel)
	}
	timePart := formatReelTime(c, t, twentyFour)
	return reelText(c, "At", map[string]any{"day": dayPart, "time": timePart})
}

func formatReelDetail(c *ui.Context, t time.Time) string {
	return formatReelDate(reelLocale(c), t, "yMMMMEEEEd")
}

// Chinese CLDR patterns join dates and weekdays without whitespace. Separate
// those reading groups consistently in the summary, drum and width measurement.
func formatReelDate(locale string, t time.Time, skeleton string) string {
	if strings.EqualFold(locale, "zh") || strings.HasPrefix(strings.ToLower(locale), "zh-") {
		weekday := "EEE"
		if strings.Contains(skeleton, "EEEE") {
			weekday = "EEEE"
		}
		if strings.Contains(skeleton, "E") {
			date := i18n.FormatDate(locale, t, i18n.DateOptions{Skeleton: strings.ReplaceAll(skeleton, "E", "")})
			return date + " · " + i18n.FormatDate(locale, t, i18n.DateOptions{Skeleton: weekday})
		}
	}
	return i18n.FormatDate(locale, t, i18n.DateOptions{Skeleton: skeleton})
}

func formatReelFieldText(c *ui.Context, t time.Time, twentyFour bool) string {
	if t.IsZero() {
		return ""
	}
	datePart := i18n.FormatDate(reelLocale(c), t, i18n.DateOptions{Skeleton: "yMMMd"})
	timePart := formatReelTime(c, t, twentyFour)
	return datePart + " · " + timePart
}

func (s *DateReelState) retireActiveHolds() {
	if s == nil {
		return
	}
	for i := range s.cols {
		if s.cols[i].dragging || s.cols[i].pointerDown {
			s.cols[i].suppressHold = true
		}
		s.cols[i].dragging = false
		s.cols[i].dragMoved = false
		s.cols[i].dragAccum = 0
		s.cols[i].flingVel = 0
		s.cols[i].useFlingVel = false
	}
}

func (s *DateReelState) abortDrag(today, minDay, maxDay time.Time, cons DateConstraints, layout DateReelLayout, twentyFour bool, step int) bool {
	if s == nil {
		return false
	}
	anyDragging := false
	for i := range s.cols {
		if s.cols[i].dragging {
			anyDragging = true
			s.cols[i].suppressHold = true
			s.cols[i].target = s.cols[i].dragOriginTarget
			s.cols[i].shown = s.cols[i].dragOriginTarget
			s.cols[i].forceJump = true
			s.cols[i].dragging = false
			s.cols[i].dragMoved = false
			s.cols[i].dragAccum = 0
			s.cols[i].flingVel = 0
			s.cols[i].useFlingVel = false
		}
	}
	if !anyDragging {
		return false
	}
	if !s.dragOriginDraft.IsZero() {
		restored, _ := resolveReelMoment(snapMomentToStep(s.dragOriginDraft, step), minDay, maxDay, cons, layout)
		s.draft = restored
		s.pendingSpeak = false
		s.syncColumns(today, minDay, maxDay, layout, twentyFour, step, true)
	}
	return true
}

func (s *DateReelState) halt() {
	if s == nil {
		return
	}
	anyDragging := false
	for i := range s.cols {
		if s.cols[i].dragging {
			anyDragging = true
			s.cols[i].target = s.cols[i].dragOriginTarget
		}
		s.cols[i].halt()
	}
	if anyDragging && !s.dragOriginDraft.IsZero() {
		s.draft = s.dragOriginDraft
	}
	for i := range s.handles {
		s.handles[i].CancelFocus()
	}
	s.pendingSpeak = false
}

func (s *DateReelState) seedFrom(value, refNow time.Time, step int, layout DateReelLayout, cons DateConstraints) {
	if layout == DateReelTime {
		cons = DateConstraints{}
	}
	minDay, maxDay := reelBounds(refNow, layout, cons)
	var base time.Time
	if !value.IsZero() {
		base = snapMomentToStep(value, step)
	} else {
		base = snapMomentToStep(refNow, step)
	}
	clamped, _ := resolveReelMoment(base, minDay, maxDay, cons, layout)
	s.draft = clamped
}

// DateReel renders an inline cylindrical date-and-time or time-only wheel card. Turning any
// column, clicking visible entries, scrolling the wheel, typing digits/letters,
// or choosing a quick-pick preset modifies only s.Draft(); *value is written
// and OnConfirm is called only when Confirm is explicitly activated.
func DateReel(c *ui.Context, s *DateReelState, value *time.Time, o DateReelOptions) ui.Element {
	var fallback time.Time
	if value == nil {
		value = &fallback
	}
	return dateReelCard(c, s, value, o, false, nil)
}

// DateReelPicker renders a native popup trigger button paired with a PopoverBase
// hosting DateReel. Opening seeds the draft from *value; Cancel, Escape, and
// outside clicks close without mutating *value and restore focus to the trigger.
func DateReelPicker(c *ui.Context, s *DateReelFieldState, value *time.Time, o DateReelPickerOptions) ui.Element {
	if o.Layout == DateReelTime {
		o.Constraints = DateConstraints{}
	}
	if s == nil {
		var local DateReelFieldState
		s = &local
	}
	var fallback time.Time
	if value == nil {
		value = &fallback
	}
	twentyFour := resolveTwentyFourHour(c, o.Clock)
	step := normalizeMinuteStep(o.MinuteStep)
	refNow := reelReferenceNow(c, *value, o.Today)
	todayCivil := time.Date(refNow.Year(), refNow.Month(), refNow.Day(), 0, 0, 0, 0, refNow.Location())
	minDay, maxDay := reelBounds(refNow, o.Layout, o.Constraints)

	if o.Disabled && s.Open {
		s.Open = false
	}
	if !s.Open {
		if s.wasOpen {
			s.reel.halt()
			s.wasOpen = false
		} else {
			s.reel.halt()
		}
	} else if !s.wasOpen {
		reqFocus := s.reel.requestFocus
		s.reel = DateReelState{handles: s.reel.handles, requestFocus: reqFocus}
		s.reel.seedFrom(*value, refNow, step, o.Layout, o.Constraints)
		s.reel.observed = *value
		s.reel.hasObserved = true
		s.reel.syncColumns(todayCivil, minDay, maxDay, o.Layout, twentyFour, step, true)
		s.reel.initialized = true
		s.wasOpen = true
	}

	display := formatReelFieldText(c, *value, twentyFour)
	if o.Layout == DateReelTime && !value.IsZero() {
		display = formatReelTime(c, *value, twentyFour)
	}
	if display == "" {
		display = o.Placeholder
		if display == "" {
			display = reelModeText(c, o.Layout, "Placeholder")
		}
	}
	groupLabel := o.Label
	if groupLabel == "" {
		groupLabel = reelModeText(c, o.Layout, "Label")
	}

	adopt := func(next time.Time) {
		*value = next
		if o.OnChange != nil {
			o.OnChange(next)
		}
	}

	var anchor ui.Element
	ui.Column(c).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
		var caption ui.Element
		if o.Label != "" {
			caption = ui.Text(c, o.Label).FontSize(theme.FontBody).FontWeight(500)
		}
		ui.Row(c).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
			c.Key("trigger")
			anchor = button.StyleButton(c, ui.ButtonBase(c), button.ButtonStyle{Disabled: o.Disabled}).
				Role(ui.RolePopUpButton).
				Expanded(s.Open).
				Label(groupLabel).
				MinWidth(240).
				MaxWidth(360).
				Justify(ui.Start)
			if value.IsZero() {
				anchor.TextColor(c.Theme().TextMuted)
			}
			anchor.Children(func() {
				triggerIcon := icons.Calendar()
				if o.Layout == DateReelTime {
					triggerIcon = icons.Clock()
				}
				ui.Icon(c, triggerIcon).Size(theme.IconDefault, theme.IconDefault).Shrink(0).AccessHidden(true)
				ui.Text(c, display).SingleLine().FontFeatures("tnum").Grow(1)
				ui.Icon(c, icons.ChevronDown()).Size(theme.IconDefault, theme.IconDefault).Shrink(0).AccessHidden(true)
			})
			if caption.Valid() {
				anchor.LabelledBy(caption)
			}
			anchor.OnClick(func() {
				if !s.Open {
					s.reel = DateReelState{handles: s.reel.handles, requestFocus: true}
					s.reel.seedFrom(*value, refNow, step, o.Layout, o.Constraints)
					s.reel.observed = *value
					s.reel.hasObserved = true
					s.reel.syncColumns(todayCivil, minDay, maxDay, o.Layout, twentyFour, step, true)
					s.reel.initialized = true
					s.wasOpen = true
				} else {
					s.reel.halt()
					s.wasOpen = false
				}
				s.Open = !s.Open
			})
			if o.Clearable && !value.IsZero() {
				clearText := reelModeText(c, o.Layout, "Clear")
				c.Key("clear")
				button.Button(c, clearText, button.ButtonOptions{
					Icon: icons.X(),
					Style: button.ButtonStyle{
						Variant:  button.Quiet,
						IconOnly: true,
						Disabled: o.Disabled || o.ReadOnly,
					},
				}).Tooltip(clearText).OnClick(func() {
					s.Open = false
					s.wasOpen = false
					s.reel.halt()
					adopt(time.Time{})
				})
			}
		})

		if !s.Open {
			return
		}
		ui.PopoverBase(c.Key(overlay.AnchorKey(anchor.ID())), anchor, &s.Open, func(panel ui.Element) {
			vw, vh := c.Size()
			targetW := float32(480)
			if o.Layout == DateReelTime {
				targetW = 320
			}
			if o.Layout == DateReelCalendar {
				targetW = 520
			}
			panelW := max(260, min(targetW, vw-24))
			surface.StylePopover(c, panel).Padding(0).Width(panelW).Label(groupLabel)
			r := anchor.Bounds()
			room := max(r.Y, vh-r.Y-r.H) - 24
			if room < 180 {
				room = max(160, vh-24)
			}
			innerOpts := o.DateReelOptions
			innerOpts.ShowCancel = true
			if innerOpts.CancelLabel == "" {
				innerOpts.CancelLabel = calendarText(c, "Cancel")
			}
			userConfirm := innerOpts.OnConfirm
			userCancel := innerOpts.OnCancel
			innerOpts.OnConfirm = func(confirmed time.Time) {
				s.Open = false
				s.wasOpen = false
				s.reel.halt()
				if userConfirm != nil {
					userConfirm(confirmed)
				}
				if o.OnChange != nil {
					o.OnChange(confirmed)
				}
			}
			innerOpts.OnCancel = func() {
				s.Open = false
				s.wasOpen = false
				s.reel.halt()
				if userCancel != nil {
					userCancel()
				}
			}
			ui.Scroll(c).MaxHeight(room).MinHeight(0).MinWidth(0).Children(func() {
				c.Key("reel")
				dateReelCard(c, &s.reel, value, innerOpts, true, &panelW)
			})
		})
	})
	return anchor
}

type localReel struct {
	state DateReelState
	pool  *handlepool.Pool
}

// Close returns the columns of an inline reel with locally owned state.
func (r *localReel) Close() error {
	for _, handle := range r.state.handles {
		r.pool.Put(handle)
	}
	return nil
}

func dateReelCard(c *ui.Context, s *DateReelState, value *time.Time, o DateReelOptions, inPopover bool, fixedWidth *float32) ui.Element {
	root := ui.Column(c)
	if s == nil {
		local := ui.Local(root, "date-reel-state", func() localReel {
			r := localReel{pool: handlepool.For(c)}
			for i := range r.state.handles {
				r.state.handles[i] = r.pool.Take()
			}
			return r
		})
		s = &local.state
	}
	if o.Layout == DateReelTime {
		o.Constraints = DateConstraints{}
	}
	t := c.Theme()
	pal := theme.Colors(t.Dark)
	step := normalizeMinuteStep(o.MinuteStep)
	twentyFour := resolveTwentyFourHour(c, o.Clock)
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion || o.Disabled
	refNow := reelReferenceNow(c, *value, o.Today)
	todayCivil := time.Date(refNow.Year(), refNow.Month(), refNow.Day(), 0, 0, 0, 0, refNow.Location())
	minDay, maxDay := reelBounds(refNow, o.Layout, o.Constraints)

	if o.Disabled || o.ReadOnly {
		s.abortDrag(todayCivil, minDay, maxDay, o.Constraints, o.Layout, twentyFour, step)
	}

	boundsChanged := s.initialized && (s.lastMinDayNum != dateNumber(minDay) || s.lastMaxDayNum != dateNumber(maxDay) || s.lastTodayNum != dateNumber(todayCivil))
	externalChanged := s.hasObserved && !sameWallMoment(s.observed, *value)
	if !s.initialized || externalChanged {
		s.retireActiveHolds()
		s.seedFrom(*value, refNow, step, o.Layout, o.Constraints)
		s.observed = *value
		s.hasObserved = true
		firstInit := !s.initialized
		s.initialized = true
		s.syncColumns(todayCivil, minDay, maxDay, o.Layout, twentyFour, step, firstInit || reduced)
	} else if s.lastLayout != o.Layout || s.lastTwentyFour != twentyFour || s.lastStep != step || boundsChanged {
		// Read actual committed focus before the handles are rebound to the new
		// column positions. Preserve its semantic column, or the nearest survivor.
		for i := 0; i < s.lastColCount; i++ {
			if s.handles[i].Focused(c) {
				s.focusCol = i
				s.requestFocus = true
				break
			}
		}
		s.draft = snapMomentToStep(s.draft, step)
		s.draft, _ = resolveReelMoment(s.draft, minDay, maxDay, o.Constraints, o.Layout)
		s.syncColumns(todayCivil, minDay, maxDay, o.Layout, twentyFour, step, reduced || boundsChanged)
	}

	if o.Disabled {
		s.halt()
	}

	_, draftValid := resolveReelMoment(s.draft, minDay, maxDay, o.Constraints, o.Layout)
	if o.Layout != DateReelTime && !dayAllowed(s.draft, minDay, maxDay, o.Constraints) {
		var ok bool
		s.draft, ok = resolveReelMoment(s.draft, minDay, maxDay, o.Constraints, o.Layout)
		draftValid = ok
		s.syncColumns(todayCivil, minDay, maxDay, o.Layout, twentyFour, step, reduced)
	}

	vw, vh := c.Size()
	cardMaxW := float32(520)
	if o.Layout == DateReelTime {
		cardMaxW = 320
	}
	if fixedWidth != nil && *fixedWidth > 0 {
		cardMaxW = *fixedWidth
	}
	estW := min(cardMaxW, max(260, vw-24))
	compact := estW < 440
	shortViewport := vh > 0 && vh < 480

	pad := float32(20)
	if compact {
		pad = 14
	}
	if shortViewport {
		pad = min(pad, 12)
	}

	groupLabel := o.Label
	if groupLabel == "" {
		groupLabel = reelModeText(c, o.Layout, "Label")
	}
	accent := o.Accent
	if accent == (ui.Color{}) {
		accent = t.Accent
	}

	headline := formatReelHeadline(c, s.draft, todayCivil, twentyFour)
	detail := formatReelDetail(c, s.draft)
	if o.Layout == DateReelTime {
		headline = formatReelTime(c, s.draft, twentyFour)
		detail = ""
	}

	confirmText := o.ConfirmLabel
	if confirmText == "" {
		confirmText = reelText(c, "Confirm", nil)
	}
	cancelText := o.CancelLabel
	if cancelText == "" {
		cancelText = reelText(c, "Reset", nil)
	}

	canConfirm := !o.Disabled && !o.ReadOnly && draftValid
	commitDraft := func() {
		if !canConfirm {
			return
		}
		s.retireActiveHolds()
		// Always commit the discrete resolved draft target so mid-flight springs
		// or rapid consecutive steps never adopt an intermediate or stale index.
		s.syncColumns(todayCivil, minDay, maxDay, o.Layout, twentyFour, step, true)
		confirmed := s.draft
		*value = confirmed
		s.observed = confirmed
		s.hasObserved = true
		c.Announce(fmt.Sprintf("%s — %s", confirmText, headline))
		if o.OnConfirm != nil {
			o.OnConfirm(confirmed)
		}
	}

	resetDraft := func() {
		if o.Disabled {
			return
		}
		s.halt()
		s.seedFrom(*value, refNow, step, o.Layout, o.Constraints)
		s.syncColumns(todayCivil, minDay, maxDay, o.Layout, twentyFour, step, reduced)
		if o.OnCancel != nil {
			o.OnCancel()
		}
	}

	root.Role(ui.RoleGroup).
		Label(groupLabel).
		Disabled(o.Disabled).
		FillWidth().
		MaxWidth(cardMaxW).
		MinWidth(0).
		Padding(pad).
		Gap(14)
	if shortViewport {
		root.Gap(10)
	}
	if !inPopover {
		root.Radius(theme.RadiusPanel).Background(t.Surface).Border(1, t.Border)
	}

	root.Children(func() {
		// Header: optional eyebrow title + live localized headline & full date detail.
		c.Key("header")
		ui.Column(c).FillWidth().MinWidth(0).Gap(3).Children(func() {
			if o.Title != "" {
				ui.Text(c, o.Title).
					FontSize(13).
					FontWeight(400).
					TextColor(pal.Secondary).
					SingleLine()
			}
			summary := ui.Column(c).FillWidth().MinWidth(0).Gap(2).AccessHidden(true)
			summary.Children(func() {
				headlineSize := float32(20)
				if compact {
					headlineSize = 17
				}
				ui.Text(c, headline).
					FontSize(headlineSize).
					FontWeight(500).
					FontFeatures("tnum").
					TextColor(t.Text).
					SingleLine()
				if detail != "" {
					ui.Text(c, detail).
						FontSize(13).
						FontWeight(400).
						TextColor(pal.Secondary).
						SingleLine()
				}
			})
		})

		// Cylindrical reel stage + full-width glass lens.
		c.Key("stage")
		contentW := max(220, estW-2*pad)
		anyMoving := renderReelStage(c, s, reelStageParams{
			today:          todayCivil,
			minDay:         minDay,
			maxDay:         maxDay,
			constraints:    o.Constraints,
			layout:         o.Layout,
			twentyFour:     twentyFour,
			minuteStep:     step,
			accent:         accent,
			disabled:       o.Disabled,
			readOnly:       o.ReadOnly,
			reduced:        reduced,
			compact:        compact,
			shortViewport:  shortViewport,
			availableWidth: contentW,
			onConfirmKey:   commitDraft,
		})

		if !anyMoving && s.pendingSpeak {
			s.pendingSpeak = false
			spoken := headline
			if detail != "" {
				spoken += ", " + detail
			}
			if spoken != s.announced {
				s.announced = spoken
				c.Announce(spoken)
			}
		}

		// Footer: quick-pick chips + Confirm / optional Cancel or Reset.
		c.Key("footer")
		hasPresets := len(o.Presets) > 0
		draftDirty := value.IsZero() || !sameWallMoment(s.draft, snapMomentToStep(*value, step))
		showReset := o.ShowCancel || (!inPopover && o.OnCancel != nil) || (!inPopover && !value.IsZero() && draftDirty && !o.ReadOnly)

		measureBtnText := func(txt string, size float32) float32 {
			w, _ := c.MeasureText(0, ui.Span{Text: txt, Size: size, Weight: 500})
			return float32(math.Ceil(float64(w)))
		}
		presetsSingleW := float32(0)
		for idx, p := range o.Presets {
			if idx > 0 {
				presetsSingleW += 6
			}
			presetsSingleW += measureBtnText(p.Label, theme.FontCaption) + 26
		}
		actionsSingleW := max(88, measureBtnText(confirmText, theme.FontBody)+28)
		if showReset {
			actionsSingleW += 8 + measureBtnText(cancelText, theme.FontBody) + 24
		}
		singleRowFits := !hasPresets || (presetsSingleW+12+actionsSingleW+4 <= contentW)

		renderPresets := func(singleLine bool) {
			if !hasPresets {
				return
			}
			c.Key("presets")
			presetsGroup := ui.Row(c).
				Role(ui.RoleGroup).
				Label(reelText(c, "Presets", nil)).
				MinWidth(0).
				Gap(6).
				AlignItems(ui.Center)
			if singleLine {
				presetsGroup.Grow(1)
			} else {
				presetsGroup.Wrap().FillWidth()
			}
			presetsGroup.Children(func() {
				for idx, p := range o.Presets {
					key := p.ID
					if key == "" {
						key = fmt.Sprintf("preset-%d", idx)
					}
					c.Key(key)
					target := snapMomentToStep(p.Time.In(refNow.Location()), step)
					if o.Layout == DateReelTime {
						// Presets specify a wall-clock time, not a moment to convert.
						target = snapMomentToStep(time.Date(s.draft.Year(), s.draft.Month(), s.draft.Day(), p.Time.Hour(), p.Time.Minute(), 0, 0, s.draft.Location()), step)
					}
					allowed := o.Layout == DateReelTime || dayAllowed(target, minDay, maxDay, o.Constraints)
					active := sameWallMoment(s.draft, target)
					chip := button.StyleButton(c, ui.ButtonBase(c), button.ButtonStyle{
						Variant:  button.Neutral,
						Size:     button.Small,
						Disabled: o.Disabled || o.ReadOnly || !allowed,
					}).AccessSelected(active)
					if active {
						chip.Background(accent.Alpha(0.14)).Border(1, accent.Alpha(0.55)).TextColor(accent)
					}
					chip.Children(func() {
						fg := t.Text
						if active {
							fg = accent
						}
						if o.Disabled || o.ReadOnly || !allowed {
							fg = t.TextMuted
						}
						ui.Text(c, p.Label).FontSize(theme.FontCaption).FontWeight(500).TextColor(fg).SingleLine()
					})
					presetTarget := target
					chip.OnClick(func() {
						if o.Disabled || o.ReadOnly || !allowed {
							return
						}
						s.retireActiveHolds()
						s.draft = presetTarget
						s.pendingSpeak = true
						s.syncColumns(todayCivil, minDay, maxDay, o.Layout, twentyFour, step, reduced)
					})
				}
			})
		}

		renderActions := func(fillRow, stretchConfirm bool) {
			c.Key("actions")
			row := ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center)
			if fillRow {
				row.FillWidth().Justify(ui.End)
			}
			row.Children(func() {
				if showReset {
					c.Key("cancel")
					cancelBtn := button.Button(c, cancelText, button.ButtonOptions{
						Style: button.ButtonStyle{
							Variant:  button.Quiet,
							Size:     button.Small,
							Disabled: o.Disabled || (!inPopover && o.ReadOnly && o.OnCancel == nil),
						},
					})
					if stretchConfirm && !inPopover {
						cancelBtn.Height(36)
					}
					cancelBtn.OnClick(resetDraft)
				}
				c.Key("confirm")
				confirmBtn := button.Button(c, confirmText, button.ButtonOptions{
					Style: button.ButtonStyle{
						Variant:  button.Primary,
						Size:     button.Small,
						Disabled: !canConfirm,
					},
				})
				if stretchConfirm {
					confirmBtn.Grow(1).Height(38)
				} else {
					confirmBtn.MinWidth(88)
				}
				confirmBtn.OnClick(commitDraft)
			})
		}

		switch {
		case compact && hasPresets:
			ui.Column(c).FillWidth().Gap(10).Children(func() {
				renderPresets(false)
				renderActions(true, o.Layout != DateReelTime)
			})
		case compact:
			renderActions(true, o.Layout != DateReelTime)
		case hasPresets && !singleRowFits:
			ui.Column(c).FillWidth().Gap(10).Children(func() {
				renderPresets(false)
				renderActions(true, false)
			})
		default:
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
				if hasPresets {
					renderPresets(true)
				} else {
					ui.Box(c).Grow(1)
				}
				renderActions(false, false)
			})
		}
	})
	return root
}

func reelModeText(c *ui.Context, layout DateReelLayout, key string) string {
	if layout == DateReelTime {
		key = "Time" + key
	}
	return reelText(c, key, nil)
}

func resolveReelMoment(candidate, minDay, maxDay time.Time, cons DateConstraints, layout DateReelLayout) (time.Time, bool) {
	if layout == DateReelTime {
		return candidate, true
	}
	return clampMomentToValidDay(candidate, minDay, maxDay, cons)
}
