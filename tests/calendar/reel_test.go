package calendar_test

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func reelMoment(y int, m time.Month, d, hr, mn int, loc *time.Location) time.Time {
	return time.Date(y, m, d, hr, mn, 0, 0, loc)
}

func TestDateReelDraftSeparationConfirmResetAndExternalSync(t *testing.T) {
	loc := time.FixedZone("UTC-05", -5*3600)
	today := reelMoment(2026, time.November, 12, 9, 0, loc)
	committed := reelMoment(2026, time.November, 13, 9, 0, loc)
	var state calendar.DateReelState
	confirmedCount := 0

	presets := []calendar.DateReelPreset{
		{ID: "evening", Label: "This evening", Time: reelMoment(2026, time.November, 12, 18, 0, loc)},
		{ID: "monday", Label: "Next Monday", Time: reelMoment(2026, time.November, 16, 9, 30, loc)},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("reel")
			calendar.DateReel(c, &state, &committed, calendar.DateReelOptions{
				Title:        "Send later",
				Today:        today,
				Clock:        calendar.DateReelClock12,
				MinuteStep:   5,
				Presets:      presets,
				ConfirmLabel: "Schedule",
				ShowCancel:   true,
				OnConfirm: func(got time.Time) {
					if !got.Equal(committed) {
						t.Fatalf("OnConfirm fired before binding updated: got %v, committed %v", got, committed)
					}
					confirmedCount++
				},
			})
		})
	}, 560, 560)
	tt.SetLocale("en")

	if state.Draft().Format("2006-01-02 15:04 -0700") != "2026-11-13 09:00 -0500" {
		t.Fatalf("unexpected initial draft: %v", state.Draft())
	}

	// Choosing a preset updates only draft, not committed value.
	if err := tt.Click("Next Monday"); err != nil {
		t.Fatal(err)
	}
	if committed.Day() != 13 || confirmedCount != 0 {
		t.Fatalf("preset mutated committed value prematurely: %v", committed)
	}
	if state.Draft().Day() != 16 || state.Draft().Hour() != 9 || state.Draft().Minute() != 30 {
		t.Fatalf("preset did not update draft: %v", state.Draft())
	}

	// Reset reverts draft back to committed value without confirming.
	if err := tt.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	if state.Draft().Day() != 13 || state.Draft().Minute() != 0 || confirmedCount != 0 {
		t.Fatalf("reset failed: draft=%v confirmed=%d", state.Draft(), confirmedCount)
	}

	// Focus Day reel, step +1 day, move right to Hour, step +2 hours, move right to Minute, step +3 (15m), move right to Period -> PM.
	if err := tt.Click("Day"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown) // Nov 14
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown) // 10
	tt.Key(0, ui.KeyDown) // 11
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown) // :15
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown) // PM -> 23:15

	if committed.Day() != 13 || committed.Hour() != 9 {
		t.Fatalf("keyboard navigation mutated committed value before confirm: %v", committed)
	}

	// Confirm immediately while springs are still in motion: must commit exact target 2026-11-14 23:15 -0500!
	if err := tt.Click("Schedule"); err != nil {
		t.Fatal(err)
	}
	if confirmedCount != 1 {
		t.Fatalf("expected 1 confirm, got %d", confirmedCount)
	}
	if got := committed.Format("2006-01-02 15:04 -0700"); got != "2026-11-14 23:15 -0500" {
		t.Fatalf("mid-animation confirm committed wrong moment: %s", got)
	}
	if committed.Location() != loc {
		t.Fatalf("location lost: got %v, want %v", committed.Location(), loc)
	}

	// External update from host syncs draft cleanly.
	committed = reelMoment(2026, time.December, 1, 8, 45, loc)
	tt.Frame()
	if got := state.Draft().Format("2006-01-02 15:04 -0700"); got != "2026-12-01 08:45 -0500" {
		t.Fatalf("external update did not sync draft: %s", got)
	}
}

func TestDateReelPickerPopoverDismissFocusAndClear(t *testing.T) {
	for _, layout := range []calendar.DateReelLayout{calendar.DateReelRelative, calendar.DateReelTime} {
		t.Run(map[calendar.DateReelLayout]string{calendar.DateReelRelative: "date", calendar.DateReelTime: "time"}[layout], func(t *testing.T) { testReelPickerDismiss(t, layout) })
	}
}

func testReelPickerDismiss(t *testing.T, layout calendar.DateReelLayout) {
	loc := time.FixedZone("Asia/Shanghai", 8*3600)
	today := reelMoment(2026, time.November, 12, 10, 0, loc)
	var value time.Time // Initially empty!
	var field calendar.DateReelFieldState
	changes := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(20).Children(func() {
			c.Key("picker")
			calendar.DateReelPicker(c, &field, &value, calendar.DateReelPickerOptions{
				DateReelOptions: calendar.DateReelOptions{
					Layout:     layout,
					Label:      "Publish at",
					Today:      today,
					Clock:      calendar.DateReelClock24,
					MinuteStep: 5,
				},
				Placeholder: "Pick moment",
				Clearable:   true,
				OnChange: func(next time.Time) {
					if !next.Equal(value) {
						t.Fatalf("OnChange preceded value write")
					}
					changes++
				},
			})
		})
	}, 640, 680)
	tt.SetLocale("en")

	// Render with zero value must never rewrite caller value.
	if !value.IsZero() {
		t.Fatalf("zero value mutated on render: %v", value)
	}

	openTrigger := func() {
		t.Helper()
		if err := tt.Click("Publish at"); err != nil {
			t.Fatal(err)
		}
		if !field.Open {
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
		}
		if !field.Open {
			t.Fatal("failed to open DateReelPicker")
		}
	}

	// 1. Open, modify draft, press Escape -> closes, discards draft, returns focus to trigger, halts motion.
	openTrigger()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if field.Open || !value.IsZero() || changes != 0 {
		t.Fatalf("Escape adopted draft or stayed open: open=%v value=%v changes=%d", field.Open, value, changes)
	}
	if !tt.Focused("Publish at") {
		t.Fatalf("Escape did not return focus to trigger")
	}
	if tt.FramePending() {
		t.Fatalf("animation still pending after Escape close")
	}

	// 2. Open, modify draft, click Cancel -> closes without adopting.
	openTrigger()
	tt.Key(0, ui.KeyDown)
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if field.Open || !value.IsZero() || changes != 0 {
		t.Fatalf("Cancel adopted draft: open=%v value=%v", field.Open, value)
	}

	// 3. Open, modify draft, click outside -> closes without adopting.
	openTrigger()
	tt.Key(0, ui.KeyDown)
	tt.ClickAt(635, 5)
	tt.Frame()
	if field.Open || !value.IsZero() || changes != 0 {
		t.Fatalf("outside click adopted draft: open=%v value=%v", field.Open, value)
	}

	// 4. Open, step +2 days and +1 hour, click Confirm -> adopts exact date+time in loc!
	openTrigger()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown) // Nov 14
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown) // 11:00
	if err := tt.Click("Confirm"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if field.Open || changes != 1 {
		t.Fatalf("Confirm failed: open=%v changes=%d", field.Open, changes)
	}
	want := "2026-11-14 11:00"
	if layout == calendar.DateReelTime {
		want = "2026-11-12 12:05"
	}
	if got := value.Format("2006-01-02 15:04 -0700"); got != want+" +0800" {
		t.Fatalf("unexpected confirmed value: %s", got)
	}

	// 5. Reopen after previous cancelled edit: starts from committed Nov 14 11:00.
	openTrigger()
	if got := field.Draft().Format("2006-01-02 15:04"); got != want {
		t.Fatalf("reopen did not start from committed value: %s", got)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// 6. Clearable button resets to zero time and invokes OnChange(zero).
	if err := tt.Click(map[bool]string{true: "Clear time", false: "Clear date and time"}[layout == calendar.DateReelTime]); err != nil {
		t.Fatal(err)
	}
	if !value.IsZero() || changes != 2 {
		t.Fatalf("Clear failed: value=%v changes=%d", value, changes)
	}
}

func TestDateReelMonthEndLeapYearCrossYearAndTimeExtremes(t *testing.T) {
	loc := time.FixedZone("UTC+09", 9*3600)
	today := reelMoment(2024, time.January, 31, 23, 59, loc)
	value := today
	var state calendar.DateReelState

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("cal-reel")
			calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
				Layout:     calendar.DateReelCalendar,
				Clock:      calendar.DateReelClock24,
				MinuteStep: 1,
				Today:      today,
			})
		})
	}, 560, 540)
	tt.SetLocale("en")

	// Focus Month (col 0): Jan 31, 2024 -> step Down to Feb -> must clamp Day to Feb 29 (leap year 2024)!
	if err := tt.Click("Month"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if got := state.Draft().Format("2006-01-02 15:04"); got != "2024-02-29 23:59" {
		t.Fatalf("leap year Feb clamp failed: %s", got)
	}

	// Move right twice to Year (col 2): 2024 -> 2025 -> must clamp Feb 29 to Feb 28!
	tt.Key(0, ui.KeyRight) // Day
	tt.Key(0, ui.KeyRight) // Year
	tt.Key(0, ui.KeyDown)  // 2025
	if got := state.Draft().Format("2006-01-02 15:04"); got != "2025-02-28 23:59" {
		t.Fatalf("non-leap year Feb clamp failed: %s", got)
	}

	// Move right to Hour (23) -> Down wraps to 00; right to Minute (59) -> Down wraps to 00 -> 00:00!
	tt.Key(0, ui.KeyRight) // Hour
	tt.Key(0, ui.KeyDown)  // 00
	tt.Key(0, ui.KeyRight) // Minute
	tt.Key(0, ui.KeyDown)  // 00
	if got := state.Draft().Format("2006-01-02 15:04"); got != "2025-02-28 00:00" {
		t.Fatalf("00:00 boundary failed: %s", got)
	}

	// Move back to Month, jump End (December), Day -> End (31): 2025-12-31 00:00!
	if err := tt.Click("Month"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd) // Dec
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd) // 31
	if got := state.Draft().Format("2006-01-02 15:04"); got != "2025-12-31 00:00" {
		t.Fatalf("Dec 31 boundary failed: %s", got)
	}

	// Step Month +1 (Dec -> Jan) and Year +1 (2025 -> 2026), Hour -> End (23), Minute -> End (59): 2026-01-31 23:59!
	if err := tt.Click("Month"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown) // Jan
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight) // Year
	tt.Key(0, ui.KeyDown)  // 2026
	tt.Key(0, ui.KeyRight) // Hour
	tt.Key(0, ui.KeyEnd)   // 23
	tt.Key(0, ui.KeyRight) // Minute
	tt.Key(0, ui.KeyEnd)   // 59

	// Press Enter directly on reel to confirm!
	tt.Key(0, ui.KeyEnter)
	if got := value.Format("2006-01-02 15:04 -0700"); got != "2026-01-31 23:59 +0900" {
		t.Fatalf("Enter confirm at 23:59 failed: %s", got)
	}

	if err := tt.Click("Month"); err != nil {
		t.Fatal(err)
	}
	tt.Type("oCt")
	if got := state.Draft().Month(); got != time.October || value.Month() != time.January {
		t.Fatalf("month prefix: draft=%v, committed=%v", got, value.Month())
	}
}

func TestDateReelWheelDragTapCancelAndIdle(t *testing.T) {
	loc := time.FixedZone("UTC+08", 8*3600)
	today := reelMoment(2026, time.December, 31, 10, 0, loc)
	value := today
	var state calendar.DateReelState
	var outerScroll ui.ScrollState

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Scroll(c).Size(520, 420).TrackScroll(&outerScroll).Children(func() {
			ui.Column(c).Padding(16).Gap(20).Children(func() {
				c.Key("reel")
				calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
					Today:      today,
					Clock:      calendar.DateReelClock24,
					MinuteStep: 5,
				})
				ui.Box(c).Size(400, 500)
			})
		})
	}, 520, 420)
	tt.SetLocale("en")

	// Idle at rest initially.
	if tt.FramePending() {
		t.Fatal("DateReel should not request animation frames while idle at rest")
	}

	hourRect, ok := tt.Find("Hour")
	if !ok {
		t.Fatal("missing Hour reel")
	}
	minRect, ok := tt.Find("Minute")
	if !ok {
		t.Fatal("missing Minute reel")
	}
	dayRect, ok := tt.Find("Day")
	if !ok {
		t.Fatal("missing Day reel")
	}

	// 1. Discrete wheel on Minute steps 1 item per notch and never scrolls the outer Scroll container!
	tt.Wheel(minRect.X+minRect.W/2, minRect.Y+minRect.H/2, 0, 120) // +1 step -> :05
	tt.Wheel(minRect.X+minRect.W/2, minRect.Y+minRect.H/2, 0, 120) // +1 step -> :10
	if outerScroll.Y != 0 {
		t.Fatalf("reel wheel leaked to behind scroll container: %v", outerScroll.Y)
	}
	if state.Draft().Minute() != 10 || state.Draft().Hour() != 10 {
		t.Fatalf("wheel changed wrong column: %v", state.Draft())
	}

	// Settle animation and verify idle again!
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("reel did not return to idle after wheel spring settled")
	}

	// 2. Click visible slot below lens on Day (Dec 31 -> Jan 1, 2027 cross-year!):
	// Slot +1 sits ~41.4 DIP below center.
	tt.ClickAt(dayRect.X+dayRect.W/2, dayRect.Y+dayRect.H/2+41)
	if got := state.Draft().Format("2006-01-02"); got != "2027-01-01" {
		t.Fatalf("tap on lower visible day slot did not select Jan 1, 2027: %s", got)
	}
	tt.Advance(800 * time.Millisecond)
	tt.Frame()

	// 3. Vertical drag on Hour upward by ~84 DIP (+2 hours: 10 -> 12):
	hx, hy := hourRect.X+hourRect.W/2, hourRect.Y+hourRect.H/2
	tt.Press(hx, hy)
	tt.Move(hx, hy-42)
	tt.Move(hx, hy-84)
	tt.Release(hx, hy-84)
	if state.Draft().Hour() < 12 {
		t.Fatalf("upward drag did not advance Hour: %v", state.Draft())
	}
	settledHour := state.Draft().Hour()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("reel did not stop animating after drag settled")
	}

	// 4. PressCanceled during a drag restores pre-drag target and starts no fling!
	tt.Press(hx, hy)
	tt.Move(hx, hy-126)
	tt.CancelPress()
	tt.Frame()
	if state.Draft().Hour() != settledHour {
		t.Fatalf("PressCanceled did not restore pre-drag hour: got %d, want %d", state.Draft().Hour(), settledHour)
	}
}

func TestDateReelDisableReadOnlyReduceMotionAndMultiInstance(t *testing.T) {
	loc := time.FixedZone("UTC+08", 8*3600)
	today := reelMoment(2026, time.November, 12, 9, 0, loc)
	valA := reelMoment(2026, time.November, 12, 9, 0, loc)
	valB := reelMoment(2026, time.November, 20, 15, 30, loc)
	var stateA, stateB calendar.DateReelState
	disabledA := false
	readOnlyB := true

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Padding(12).Gap(12).Children(func() {
			c.Key("reel-a")
			calendar.DateReel(c, &stateA, &valA, calendar.DateReelOptions{
				Label:        "Reel A",
				Today:        today,
				Clock:        calendar.DateReelClock24,
				ConfirmLabel: "Save A",
				Disabled:     disabledA,
			})
			c.Key("reel-b")
			calendar.DateReel(c, &stateB, &valB, calendar.DateReelOptions{
				Label:        "Reel B",
				Today:        today,
				Clock:        calendar.DateReelClock24,
				ConfirmLabel: "Save B",
				ReadOnly:     readOnlyB,
			})
		})
	}, 1080, 560)
	tt.SetLocale("en")

	// Instance A and B have independent initial drafts.
	if stateA.Draft().Day() != 12 || stateB.Draft().Day() != 20 {
		t.Fatalf("instances cross-contaminated: A=%v B=%v", stateA.Draft(), stateB.Draft())
	}

	// Start animating A, then disable A mid-animation -> immediately stops animation!
	if err := tt.Click("Day"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if !tt.FramePending() {
		t.Fatal("expected spring animation before disable")
	}
	disabledA = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("disabling DateReel did not stop active animation")
	}

	// Re-enable A with ReduceMotion preference -> steps land immediately with zero animation frames!
	disabledA = false
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if err := tt.Click("Day"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown) // Nov 14
	if tt.FramePending() {
		t.Fatal("ReduceMotion should settle immediately without pending animation frames")
	}
	if err := tt.Click("Save A"); err != nil {
		t.Fatal(err)
	}
	if valA.Day() != 14 || valB.Day() != 20 {
		t.Fatalf("confirming A affected B or failed: A=%v B=%v", valA, valB)
	}

	// ReadOnly B rejects changes and Confirm.
	_ = tt.Click("Save B")
	if valB.Day() != 20 || valB.Hour() != 15 {
		t.Fatalf("ReadOnly instance mutated value: %v", valB)
	}
}

func TestDateReelConstraintsNeverMutateCommittedValue(t *testing.T) {
	loc := time.FixedZone("UTC+08", 8*3600)
	today := reelMoment(2026, time.November, 12, 9, 0, loc)
	// Caller holds an existing historical value before Min constraint.
	committed := reelMoment(2026, time.November, 1, 14, 20, loc)
	var state calendar.DateReelState

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("constrained")
			calendar.DateReel(c, &state, &committed, calendar.DateReelOptions{
				Today: today,
				Clock: calendar.DateReelClock24,
				Constraints: calendar.DateConstraints{
					Min: today,
					Max: today.AddDate(0, 0, 14),
					DisabledDate: func(d time.Time) bool {
						return d.Weekday() == time.Sunday
					},
				},
			})
		})
	}, 520, 520)
	tt.SetLocale("en")
	tt.Frame()

	// Rendering MUST NOT overwrite caller's committed value!
	if committed.Day() != 1 || committed.Month() != time.November || committed.Minute() != 20 {
		t.Fatalf("rendering rewrote committed value: %v", committed)
	}
	// Draft is clamped into the valid window preserving 14:20!
	if state.Draft().Before(today) || state.Draft().Hour() != 14 || state.Draft().Minute() != 20 {
		t.Fatalf("draft did not clamp cleanly into valid window: %v", state.Draft())
	}
}

func TestDateReelRenderEvidence(t *testing.T) {
	dir := os.Getenv("MILA_CALENDAR_EVIDENCE")
	if dir == "" {
		t.Skip("set MILA_CALENDAR_EVIDENCE to capture native DateReel PNGs")
	}
	loc := time.FixedZone("UTC+08", 8*3600)
	today := reelMoment(2026, time.November, 12, 9, 0, loc)
	for _, dark := range []bool{false, true} {
		for _, width := range []int{360, 1000} {
			val := reelMoment(2026, time.November, 13, 9, 0, loc)
			var state calendar.DateReelState
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Background(c.Theme().Background).Padding(16).Children(func() {
					c.Key("reel")
					calendar.DateReel(c, &state, &val, calendar.DateReelOptions{
						Title:        "Send later",
						Today:        today,
						Clock:        calendar.DateReelClock12,
						ConfirmLabel: "Schedule",
						Presets: []calendar.DateReelPreset{
							{ID: "eve", Label: "This evening", Time: reelMoment(2026, time.November, 12, 18, 0, loc)},
							{ID: "tom", Label: "Tomorrow", Time: reelMoment(2026, time.November, 13, 9, 0, loc)},
							{ID: "mon", Label: "Monday", Time: reelMoment(2026, time.November, 16, 9, 0, loc)},
						},
					})
				})
			}, width, 560)
			tt.SetLocale("en")
			tt.Frame()
			mode := "light"
			if dark {
				mode = "dark"
			}
			sz := "wide"
			if width == 360 {
				sz = "narrow"
			}
			f, err := os.Create(filepath.Join(dir, "date-reel-"+mode+"-"+sz+".png"))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, tt.Image())
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestDateReelRapidReverseTypeaheadAndShortViewport(t *testing.T) {
	loc := time.FixedZone("UTC+08", 8*3600)
	today := reelMoment(2026, time.November, 12, 10, 0, loc)
	value := today
	var state calendar.DateReelState

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(8).Children(func() {
			c.Key("reel")
			calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
				Today:      today,
				Clock:      calendar.DateReelClock12,
				MinuteStep: 5,
			})
		})
	}, 320, 340)
	tt.SetLocale("en")

	// 1. Narrow & short viewport (320x340): every reel column and Confirm button must fit inside viewport!
	for _, name := range []string{"Day", "Hour", "Minute", "AM or PM", "Confirm"} {
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("missing %s in 320x340 viewport", name)
		}
		if r.X < 0 || r.Y < 0 || r.X+r.W > 320.5 || r.Y+r.H > 340.5 || r.W < 28 || r.H < 24 {
			t.Fatalf("%s clipped or collapsed in 320x340 viewport: %+v", name, r)
		}
	}

	// 2. Rapid reverse input + mid-flight Confirm:
	hourRect, _ := tt.Find("Hour")
	hx, hy := hourRect.X+hourRect.W/2, hourRect.Y+hourRect.H/2
	tt.ClickAt(hx, hy)
	tt.Wheel(hx, hy, 0, 120) // +1 (11:00 AM)
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	tt.Wheel(hx, hy, 0, -120) // -1 (10:00 AM)
	tt.Wheel(hx, hy, 0, -120) // -1 -> net -1 (9:00 AM)
	tt.Advance(40 * time.Millisecond)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown) // +2 -> net +1 (11:00 AM)
	if !tt.FramePending() {
		t.Fatal("expected spring still in motion during rapid reverse")
	}

	// Typeahead on Minute ("35") and AM or PM ("p" -> PM):
	if err := tt.Click("Minute"); err != nil {
		t.Fatal(err)
	}
	tt.Type("35")
	if err := tt.Click("AM or PM"); err != nil {
		t.Fatal(err)
	}
	tt.Type("p")

	// Confirm immediately while springs are still moving!
	if err := tt.Click("Confirm"); err != nil {
		t.Fatal(err)
	}
	if got := value.Format("2006-01-02 15:04 -0700"); got != "2026-11-12 23:35 +0800" {
		t.Fatalf("rapid reverse + typeahead mid-motion confirm committed wrong moment: %s", got)
	}
}

func TestDateReelMidDragDisableReadOnlyAndUnmount(t *testing.T) {
	loc := time.FixedZone("UTC+08", 8*3600)
	today := reelMoment(2026, time.November, 12, 10, 0, loc)
	value := today
	var state calendar.DateReelState
	disabled := false
	readOnly := false
	mounted := true

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			if mounted {
				c.Key("reel")
				calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
					Today:    today,
					Clock:    calendar.DateReelClock24,
					Disabled: disabled,
					ReadOnly: readOnly,
				})
			}
		})
	}, 520, 520)
	tt.SetLocale("en")
	tt.Frame()

	hourNode, ok := tt.AccessByRole(ui.RoleStepper, "Hour")
	if !ok {
		t.Fatal("missing Hour stepper")
	}
	hx, hy := hourNode.Bounds.X+hourNode.Bounds.W/2, hourNode.Bounds.Y+hourNode.Bounds.H/2

	// 1. Press + Move (held, NOT released!) -> toggle Disabled = true:
	tt.Press(hx, hy)
	tt.Move(hx, hy-126) // previewed ~+3 hours (13:00)
	if state.Draft().Hour() == 10 {
		t.Fatal("expected mid-drag preview to move away from 10:00")
	}
	disabled = true
	tt.Frame()
	if state.Draft().Hour() != 10 {
		t.Fatalf("mid-drag Disabled did not restore pre-drag draft: got %d, want 10", state.Draft().Hour())
	}
	hourNode, _ = tt.AccessByRole(ui.RoleStepper, "Hour")
	if hourNode.Value != "10" {
		t.Fatalf("mid-drag Disabled left Hour drum value diverged from draft: %q", hourNode.Value)
	}
	if tt.FramePending() {
		t.Fatal("Disabled mid-drag left animation pending")
	}
	tt.Release(hx, hy-126)
	disabled = false
	tt.Frame()

	// 2. Press + Move (held, NOT released!) -> toggle ReadOnly = true:
	tt.Press(hx, hy)
	tt.Move(hx, hy-126)
	if state.Draft().Hour() == 10 {
		t.Fatal("expected mid-drag preview to move away from 10:00")
	}
	readOnly = true
	tt.Frame()
	if state.Draft().Hour() != 10 {
		t.Fatalf("mid-drag ReadOnly did not restore pre-drag draft: got %d, want 10", state.Draft().Hour())
	}
	hourNode, _ = tt.AccessByRole(ui.RoleStepper, "Hour")
	if hourNode.Value != "10" {
		t.Fatalf("mid-drag ReadOnly left Hour drum value diverged from draft: %q", hourNode.Value)
	}
	tt.Release(hx, hy-126)
	readOnly = false
	tt.Frame()

	// 3. Press + Move (held, NOT released!) -> unmount component:
	tt.Press(hx, hy)
	tt.Move(hx, hy-126)
	if state.Draft().Hour() == 10 {
		t.Fatal("expected mid-drag preview to move away from 10:00 before unmount")
	}
	mounted = false
	tt.Frame()
	if state.Draft().Hour() != 10 {
		t.Fatalf("mid-drag unmount did not restore pre-drag draft via canceled pointer-up: got %d, want 10", state.Draft().Hour())
	}
	if tt.FramePending() {
		t.Fatal("mid-drag unmount left animation pending")
	}
	tt.Release(hx, hy-126)
	mounted = true
	tt.Frame()
	hourNode, _ = tt.AccessByRole(ui.RoleStepper, "Hour")
	if hourNode.Value != "10" || state.Draft().Hour() != 10 {
		t.Fatalf("remount after mid-drag unmount diverged: drum=%q draft=%v", hourNode.Value, state.Draft())
	}
}

func TestDateReelDynamicWindowAndTodayShift(t *testing.T) {
	loc := time.FixedZone("UTC+08", 8*3600)
	today := reelMoment(2026, time.November, 12, 9, 0, loc)

	// 1. Relative layout: shifting Min from Oct 13 -> Nov 1 while draft Nov 13 stays valid.
	relVal := reelMoment(2026, time.November, 13, 9, 0, loc)
	minDay := reelMoment(2026, time.October, 13, 0, 0, loc)
	var relState calendar.DateReelState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("rel")
			calendar.DateReel(c, &relState, &relVal, calendar.DateReelOptions{
				Today:  today,
				Layout: calendar.DateReelRelative,
				Clock:  calendar.DateReelClock24,
				Constraints: calendar.DateConstraints{
					Min: minDay,
					Max: reelMoment(2026, time.December, 31, 0, 0, loc),
				},
				ReduceMotion: true,
			})
		})
	}, 520, 520)
	tt.SetLocale("en")
	tt.Frame()

	// Shift Min forward by 19 days; draft Nov 13 is still legal!
	minDay = reelMoment(2026, time.November, 1, 0, 0, loc)
	tt.Frame()
	if got := relState.Draft().Format("2006-01-02"); got != "2026-11-13" {
		t.Fatalf("shifting Min unexpectedly altered valid draft: %s", got)
	}
	if err := tt.Click("Day"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if got := relState.Draft().Format("2006-01-02"); got != "2026-11-14" {
		t.Fatalf("after Min shift, stepping Day Down jumped to wrong slot (stale column index): got %s, want 2026-11-14", got)
	}

	// 2. Calendar layout: shifting Min year from 2020 -> 2024 while draft 2026 stays valid.
	calVal := reelMoment(2026, time.June, 15, 14, 0, loc)
	calMin := reelMoment(2020, time.January, 1, 0, 0, loc)
	var calState calendar.DateReelState
	ttCal := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("cal")
			calendar.DateReel(c, &calState, &calVal, calendar.DateReelOptions{
				Today:  today,
				Layout: calendar.DateReelCalendar,
				Clock:  calendar.DateReelClock24,
				Constraints: calendar.DateConstraints{
					Min: calMin,
					Max: reelMoment(2030, time.December, 31, 0, 0, loc),
				},
				ReduceMotion: true,
			})
		})
	}, 560, 520)
	ttCal.SetLocale("en")
	ttCal.Frame()

	calMin = reelMoment(2024, time.January, 1, 0, 0, loc)
	ttCal.Frame()
	yearNode, ok := ttCal.AccessByRole(ui.RoleStepper, "Year")
	if !ok || yearNode.Value != "2026" {
		t.Fatalf("Year stepper out of sync after Min year shift: %+v", yearNode)
	}
	if err := ttCal.Click("Year"); err != nil {
		t.Fatal(err)
	}
	ttCal.Key(0, ui.KeyDown)
	if calState.Draft().Year() != 2027 {
		t.Fatalf("after Min year shift, stepping Year Down produced %d, want 2027", calState.Draft().Year())
	}

	// 3. Direct Today shift: both fixed-bounds (only lastTodayNum changes) and
	// default rolling window ([Today-30d, Today+1y]).
	liveToday := reelMoment(2026, time.November, 12, 9, 0, loc)
	fixedVal := reelMoment(2026, time.November, 13, 9, 0, loc)
	var fixedTodayState calendar.DateReelState
	ttFixedToday := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("fixed-today")
			calendar.DateReel(c, &fixedTodayState, &fixedVal, calendar.DateReelOptions{
				Today:  liveToday,
				Layout: calendar.DateReelRelative,
				Clock:  calendar.DateReelClock24,
				Constraints: calendar.DateConstraints{
					Min: reelMoment(2026, time.November, 1, 0, 0, loc),
					Max: reelMoment(2026, time.November, 30, 0, 0, loc),
				},
				ReduceMotion: true,
			})
		})
	}, 520, 520)
	ttFixedToday.SetLocale("en")
	ttFixedToday.Frame()
	dayNode, ok := ttFixedToday.AccessByRole(ui.RoleStepper, "Day")
	if !ok || dayNode.Value != "Fri, Nov 13" {
		t.Fatalf("initial Day stepper before Today shift = %+v, want Fri, Nov 13", dayNode)
	}
	// Advance Today to Nov 13 while Min/Max remain unchanged (isolates lastTodayNum).
	liveToday = reelMoment(2026, time.November, 13, 9, 0, loc)
	ttFixedToday.Frame()
	dayNode, ok = ttFixedToday.AccessByRole(ui.RoleStepper, "Day")
	if !ok || dayNode.Value != "Today" {
		t.Fatalf("Day stepper after fixed-bounds Today shift = %+v, want Today", dayNode)
	}

	rollingToday := reelMoment(2026, time.November, 12, 9, 0, loc)
	rollingVal := reelMoment(2026, time.November, 13, 9, 0, loc)
	var rollingState calendar.DateReelState
	ttRolling := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("rolling-today")
			calendar.DateReel(c, &rollingState, &rollingVal, calendar.DateReelOptions{
				Today:        rollingToday,
				Layout:       calendar.DateReelRelative,
				Clock:        calendar.DateReelClock24,
				ReduceMotion: true,
			})
		})
	}, 520, 520)
	ttRolling.SetLocale("en")
	ttRolling.Frame()
	// Shift Today forward by 1 day with default rolling [-30d, +1y] window:
	// draft Nov 13 remains valid, label becomes "Today", and Down steps to Nov 14.
	rollingToday = reelMoment(2026, time.November, 13, 9, 0, loc)
	ttRolling.Frame()
	dayNode, ok = ttRolling.AccessByRole(ui.RoleStepper, "Day")
	if !ok || dayNode.Value != "Today" {
		t.Fatalf("Day stepper after rolling Today shift = %+v, want Today", dayNode)
	}
	if err := ttRolling.Click("Day"); err != nil {
		t.Fatal(err)
	}
	ttRolling.Key(0, ui.KeyDown)
	if got := rollingState.Draft().Format("2006-01-02"); got != "2026-11-14" {
		t.Fatalf("after rolling Today shift, stepping Day Down got %s, want 2026-11-14", got)
	}
}

func TestDateReelMinuteStep20(t *testing.T) {
	loc := time.FixedZone("UTC+08", 8*3600)
	today := reelMoment(2026, time.November, 12, 9, 0, loc)
	value := reelMoment(2026, time.November, 12, 14, 18, loc)
	var state calendar.DateReelState

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("step20")
			calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
				Today:        today,
				Clock:        calendar.DateReelClock24,
				MinuteStep:   20,
				ReduceMotion: true,
			})
		})
	}, 520, 520)
	tt.SetLocale("en")
	tt.Frame()

	// 14:18 snaps to nearest 20-minute slot -> 14:20 (NOT 14:30!).
	if state.Draft().Hour() != 14 || state.Draft().Minute() != 20 {
		t.Fatalf("MinuteStep 20 did not snap 14:18 to 14:20: got %v", state.Draft())
	}
	if value.Minute() != 18 {
		t.Fatalf("MinuteStep 20 mutated committed value during render: %v", value)
	}
	if err := tt.Click("Minute"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown) // 20 -> 40
	if state.Draft().Minute() != 40 {
		t.Fatalf("MinuteStep 20 step Down expected 40, got %d", state.Draft().Minute())
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp) // 40 -> 20 -> 00
	if state.Draft().Minute() != 0 {
		t.Fatalf("MinuteStep 20 step Up expected 0, got %d", state.Draft().Minute())
	}
}

func TestDateReelMidDragConfirmAndPresetSuppressRelease(t *testing.T) {
	for _, layout := range []calendar.DateReelLayout{calendar.DateReelRelative, calendar.DateReelTime} {
		t.Run(map[calendar.DateReelLayout]string{calendar.DateReelRelative: "date", calendar.DateReelTime: "time"}[layout], func(t *testing.T) { testReelMidDrag(t, layout) })
	}
}

func testReelMidDrag(t *testing.T, layout calendar.DateReelLayout) {
	loc := time.FixedZone("UTC+08", 8*3600)
	today := reelMoment(2026, time.November, 12, 9, 0, loc)
	value := reelMoment(2026, time.November, 12, 10, 0, loc)
	var state calendar.DateReelState

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("mid-hold-confirm")
			calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
				Layout:       layout,
				Today:        today,
				Clock:        calendar.DateReelClock24,
				MinuteStep:   15,
				ReduceMotion: true,
				Presets: []calendar.DateReelPreset{
					{ID: "tonight", Label: "Tonight", Time: reelMoment(2026, time.November, 12, 20, 0, loc)},
				},
			})
		})
	}, 520, 520)
	tt.SetLocale("en")
	tt.Frame()

	hourNode, ok := tt.AccessByRole(ui.RoleStepper, "Hour")
	if !ok {
		t.Fatal("Hour stepper not found")
	}
	hx := hourNode.Bounds.X + hourNode.Bounds.W/2
	hy := hourNode.Bounds.Y + hourNode.Bounds.H/2

	dragScale := float32(1)
	if layout == calendar.DateReelTime {
		dragScale = 36.0 / 42.0
	}

	// 1. Press -> Move (10 -> 13) -> Enter Confirm while holding -> further Move -> off-center Release.
	tt.Press(hx, hy)
	tt.Move(hx, hy-126*dragScale)
	if state.Draft().Hour() != 13 {
		t.Fatalf("expected mid-drag hour 13 before Enter, got %d", state.Draft().Hour())
	}
	tt.Key(0, ui.KeyEnter)
	if value.Hour() != 13 || state.Draft().Hour() != 13 {
		t.Fatalf("Enter mid-drag did not commit 13:00: value=%v draft=%v", value, state.Draft())
	}
	// Pointer is still held; moving and releasing on an off-center curved slot must NOT mutate draft!
	tt.Move(hx, hy-168*dragScale)
	tt.Release(hx, hy-76*dragScale)
	tt.Frame()
	if value.Hour() != 13 || state.Draft().Hour() != 13 {
		t.Fatalf("off-center release after mid-drag Enter mutated state: value=%v draft=%v", value, state.Draft())
	}

	// Ensure subsequent normal curved-slot tap still works once the retired press is released.
	tt.Press(hx, hy+38*dragScale)
	tt.Release(hx, hy+38*dragScale)
	tt.Frame()
	if state.Draft().Hour() != 14 {
		t.Fatalf("subsequent curved-slot tap failed after retired press: got hour %d, want 14", state.Draft().Hour())
	}

	// 2. Press -> Move -> keyboard activate Preset while pointer is still held -> off-center Release.
	tt.Press(hx, hy)
	tt.Move(hx, hy-84*dragScale)
	if state.Draft().Hour() != 16 {
		t.Fatalf("expected mid-drag hour 16 before preset, got %d", state.Draft().Hour())
	}
	// Tab from Hour -> Minute -> Tonight preset chip, then activate with Enter while pointer remains held.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if state.Draft().Hour() != 20 || state.Draft().Minute() != 0 {
		t.Fatalf("keyboard preset activation while holding did not set 20:00: got %v", state.Draft())
	}
	tt.Release(hx, hy-76*dragScale)
	tt.Frame()
	if state.Draft().Hour() != 20 || state.Draft().Minute() != 0 {
		t.Fatalf("off-center release after mid-drag preset overwrote 20:00: got %v", state.Draft())
	}
}

func TestDateReelTimeSemanticsAndShapeChanges(t *testing.T) {
	loc := time.FixedZone("retained", 19800)
	value := time.Date(2001, 2, 3, 23, 58, 42, 17, loc)
	original := value
	var state calendar.DateReelState
	layout := calendar.DateReelTime
	clock := calendar.DateReelClock12
	step := 5
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
			Layout: layout, Clock: clock, MinuteStep: step,
			Today:       time.Date(2026, 11, 12, 9, 0, 0, 0, loc),
			Constraints: calendar.DateConstraints{DisabledDate: func(time.Time) bool { return true }},
			Presets:     []calendar.DateReelPreset{{ID: "noon", Label: "Noon", Time: time.Date(2030, 7, 8, 12, 0, 0, 0, time.UTC)}},
			ShowCancel:  true,
		})
	}, 560, 560)
	tt.SetLocale("en")
	if !sameReelDateLocation(state.Draft(), original) || !value.Equal(original) || state.Draft().Minute() != 55 {
		t.Fatalf("initialization changed date/location/binding: %v / %v", state.Draft(), value)
	}
	if group, ok := tt.AccessByRole(ui.RoleGroup, "Time"); !ok || group.Bounds.W > 320.5 {
		t.Fatalf("time-only card should have a compact width: %+v", group)
	}
	if _, ok := tt.Find("Day"); ok {
		t.Fatal("time layout exposes a date column")
	}
	if err := tt.Click("Noon"); err != nil {
		t.Fatal(err)
	}
	if !sameReelDateLocation(state.Draft(), original) || state.Draft().Hour() != 12 {
		t.Fatalf("preset converted zone/date: %v", state.Draft())
	}
	if err := tt.Click("Confirm"); err != nil {
		t.Fatal(err)
	}
	if !sameReelDateLocation(value, original) || value.Hour() != 12 || value.Second() != 0 || value.Nanosecond() != 0 {
		t.Fatalf("confirm: %v", value)
	}
	if err := tt.Click("Hour"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyHome) // 12 PM
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd) // 55
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyHome) // midnight
	tt.Key(0, ui.KeyEnter)
	if value.Hour() != 0 || value.Minute() != 55 {
		t.Fatalf("midnight: %v", value)
	}
	if err := tt.Click("AM or PM"); err != nil {
		t.Fatal(err)
	}
	clock, step = calendar.DateReelClock24, 20
	tt.Frame()
	if !tt.Focused("Minute") {
		t.Fatal("removed period did not focus the surviving minute column")
	}
	if err := tt.Click("Minute"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if value.Minute() != 20 || !sameReelDateLocation(value, original) {
		t.Fatalf("24h/step: %v", value)
	}
	// Switching through both old layouts must not retain typeahead or motion
	// under a new column kind. Restore time mode and operate each drum.
	layout = calendar.DateReelCalendar
	tt.Frame()
	layout = calendar.DateReelRelative
	tt.Frame()
	layout = calendar.DateReelTime
	tt.Frame()
	if err := tt.Click("Hour"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if value.Hour() != 23 {
		t.Fatalf("shape change crossed columns: %v", value)
	}
	value = time.Time{}
	tt.Frame()
	if !value.IsZero() || state.Draft().Year() != 2026 || state.Draft().Location() != loc {
		t.Fatalf("empty seed: %v / %v", value, state.Draft())
	}
}

func sameReelDateLocation(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day() && a.Location() == b.Location()
}

func TestDateReelPickerReopenKeepsWindowHandlesBounded(t *testing.T) {
	var field calendar.DateReelFieldState
	value := time.Date(2026, time.November, 12, 10, 30, 0, 0, time.UTC)
	var registered int
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		calendar.DateReelPicker(c.Key("picker"), &field, &value, calendar.DateReelPickerOptions{
			DateReelOptions: calendar.DateReelOptions{Label: "Publish at"},
		})
		// The pinned SDK has no public handle count. Both tracks keep the
		// window's focus-scan registrations in this slice.
		registered = reflect.ValueOf(c).Elem().FieldByName("rt").Elem().FieldByName("refs").Len()
	}, 640, 680)
	reopen := func(byTrigger bool) {
		t.Helper()
		field.Open = false
		tt.Frame()
		if byTrigger {
			if err := tt.Click("Publish at"); err != nil {
				t.Fatal(err)
			}
			if !field.Open {
				tt.Key(0, ui.KeyEnter)
			}
		} else {
			field.Open = true
			tt.Frame()
		}
		if !field.Open {
			t.Fatal("picker did not reopen")
		}
	}
	reopen(false)
	reopen(true)
	want := registered
	for i := range 12 {
		reopen(i%2 == 0)
		if registered != want {
			t.Fatalf("reopen %d registered %d handles, want %d", i, registered, want)
		}
	}
}

func TestInlineReelWithLocalStateKeepsWindowHandlesBounded(t *testing.T) {
	value := time.Date(2026, time.November, 12, 10, 30, 0, 0, time.UTC)
	mounted := true
	var registered int
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		if mounted {
			calendar.DateReel(c.Key("reel"), nil, &value, calendar.DateReelOptions{Label: "Publish at"})
		}
		registered = reflect.ValueOf(c).Elem().FieldByName("rt").Elem().FieldByName("refs").Len()
	}, 640, 680)
	tt.Frame()
	want := registered
	for i := range 10 {
		mounted = false
		tt.Frame()
		mounted = true
		tt.Frame()
		if registered != want {
			t.Fatalf("remount %d registered %d handles, want %d", i, registered, want)
		}
	}
}

func TestDateReelRejectsInvertedBounds(t *testing.T) {
	for _, layout := range []calendar.DateReelLayout{calendar.DateReelRelative, calendar.DateReelCalendar} {
		t.Run(fmt.Sprint(layout), func(t *testing.T) {
			value := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
			initial := value
			var state calendar.DateReelState
			confirmed := 0
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
					Today: initial, Layout: layout, ConfirmLabel: "Apply date",
					Constraints: calendar.DateConstraints{Min: initial.AddDate(0, 0, 2), Max: initial},
					OnConfirm:   func(time.Time) { confirmed++ },
				})
			}, 520, 520)
			button, ok := tt.AccessByRole(ui.RoleButton, "Apply date")
			if !ok || !button.Disabled {
				t.Fatalf("confirmation for inverted constraints must be disabled: %+v", button)
			}
			tt.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
			if confirmed != 0 || value != initial {
				t.Fatalf("inverted bounds adopted %v (%d callbacks)", value, confirmed)
			}
		})
	}
}

func TestDateReelMinuteTypeaheadRoundsToLastSlot(t *testing.T) {
	value := reelMoment(2026, time.November, 12, 10, 30, time.UTC)
	initial := value
	var state calendar.DateReelState
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
			Today: initial, Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24,
			MinuteStep: 5, ReduceMotion: true,
		})
	}, 420, 440)
	tt.SetLocale("en")
	if err := tt.Click("Minute"); err != nil {
		t.Fatal(err)
	}
	tt.Type("59")
	if got := state.Draft(); got.Hour() != 10 || got.Minute() != 55 {
		t.Fatalf("typing 59 selected %v, want 10:55", got)
	}
}

func TestDateReelDecimalDigitTypeahead(t *testing.T) {
	for _, tc := range []struct {
		input       string
		first, want int
	}{
		{"35", 5, 35},
		{"３５", 5, 35},
		{"٣٥", 5, 35},
		{"９٣", 10, 5}, // Out of range: retry the last digit.
		{"𝟯𝟱", 5, 35}, // Adjacent sets of supplementary-plane decimal digits.
	} {
		t.Run(tc.input, func(t *testing.T) {
			initial := reelMoment(2026, time.November, 12, 10, 0, time.FixedZone("UTC+08", 8*3600))
			value := initial
			var state calendar.DateReelState
			var confirms []time.Time
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
					Today: initial, Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24,
					MinuteStep: 5, ReduceMotion: true,
					OnConfirm: func(v time.Time) { confirms = append(confirms, v) },
				})
			}, 420, 440)
			tt.SetLocale("en")
			if err := tt.Click("Minute"); err != nil {
				t.Fatal(err)
			}
			digits := []rune(tc.input)
			tt.Type(string(digits[0]))
			if got := state.Draft().Minute(); got != tc.first {
				t.Fatalf("first key selected minute %d, want %d", got, tc.first)
			}
			tt.Type(string(digits[1]))
			want := initial.Add(time.Duration(tc.want) * time.Minute)
			if state.Draft() != want || value != initial || len(confirms) != 0 {
				t.Fatalf("before Enter: draft=%v, value=%v, confirmations=%v", state.Draft(), value, confirms)
			}
			tt.Key(0, ui.KeyEnter)
			if value != want || len(confirms) != 1 || confirms[0] != want {
				t.Fatalf("after Enter: value=%v, confirmations=%v, want %v once", value, confirms, want)
			}
		})
	}
}

func TestDateReelTypeaheadAfterNavigation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		navigate func(*ui.Tester, ui.Rect)
		minute   int
	}{
		{"Down", func(tt *ui.Tester, _ ui.Rect) { tt.Key(0, ui.KeyDown) }, 10},
		{"PageDown", func(tt *ui.Tester, _ ui.Rect) { tt.Key(0, ui.KeyPageDown) }, 20},
		{"Home", func(tt *ui.Tester, _ ui.Rect) { tt.Key(0, ui.KeyHome) }, 0},
		{"End", func(tt *ui.Tester, _ ui.Rect) { tt.Key(0, ui.KeyEnd) }, 55},
		{"Wheel", func(tt *ui.Tester, b ui.Rect) { tt.Wheel(b.X+b.W/2, b.Y+b.H/2, 0, 40) }, 10},
		{"Click", func(tt *ui.Tester, b ui.Rect) { tt.ClickAt(b.X+b.W/2, b.Y+b.H/2) }, 5},
		{"Refocus", func(tt *ui.Tester, _ ui.Rect) {
			tt.Key(0, ui.KeyLeft)
			tt.Key(0, ui.KeyRight)
		}, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
			value := initial
			var state calendar.DateReelState
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
					Today: initial, Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24,
					MinuteStep: 5, ReduceMotion: true,
				})
			}, 420, 440)
			tt.SetLocale("en")
			if err := tt.Click("Minute"); err != nil {
				t.Fatal(err)
			}
			minute, ok := tt.AccessByRole(ui.RoleStepper, "Minute")
			if !ok {
				t.Fatal("missing minute drum")
			}
			tt.Type("3")
			tc.navigate(tt, minute.Bounds)
			if got := state.Draft().Minute(); got != tc.minute {
				t.Fatalf("navigation selected minute %d, want %d", got, tc.minute)
			}
			tt.Type("!")
			if got := state.Draft().Minute(); got != tc.minute {
				t.Errorf("punctuation changed minute %d to %d", tc.minute, got)
			}
			tt.Type("5")
			if got := state.Draft().Minute(); got != 5 || value != initial {
				t.Errorf("next digit selected minute %d, want 5 with unchanged binding, got %v", got, value)
			}
		})
	}
}

func TestDateReelLocalizedMonthTypeahead(t *testing.T) {
	for _, input := range []string{"10月", "１０月", "١٠月", "十月"} {
		t.Run(input, func(t *testing.T) {
			initial := reelMoment(2026, time.March, 12, 10, 0, time.UTC)
			value := initial
			var state calendar.DateReelState
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
					Today: initial, Layout: calendar.DateReelCalendar, ReduceMotion: true,
				})
			}, 520, 520)
			tt.SetLocale("zh-Hans")
			if err := tt.Click("月份"); err != nil {
				t.Fatal(err)
			}
			tt.Type(input)
			if got := state.Draft(); got != initial.AddDate(0, 7, 0) || value != initial {
				t.Fatalf("typing %q: draft=%v, bound=%v, want October draft and March binding", input, got, value)
			}
		})
	}
}

func TestDateReelTypeaheadAfterHostReplacement(t *testing.T) {
	initial := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
	value := initial
	var state calendar.DateReelState
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
			Today: initial, Clock: calendar.DateReelClock24, MinuteStep: 5, ReduceMotion: true,
		})
	}, 420, 440)
	tt.SetLocale("en")
	if err := tt.Click("Minute"); err != nil {
		t.Fatal(err)
	}
	tt.Type("3")
	value = initial.Add(2 * time.Hour)
	tt.Frame()
	tt.Type("5")
	if got, want := state.Draft(), value.Add(5*time.Minute); got != want {
		t.Errorf("typing into the replacement: draft=%v, want %v", got, want)
	}
}

func TestDateReelBoundsChangeCancelsActiveDrag(t *testing.T) {
	value := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
	initial := value
	maxDay := initial.AddDate(0, 0, 15)
	var state calendar.DateReelState
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
			Today: initial, Clock: calendar.DateReelClock24,
			Constraints: calendar.DateConstraints{Max: maxDay}, ReduceMotion: true,
		})
	}, 520, 520)
	tt.SetLocale("en")
	hour, ok := tt.AccessByRole(ui.RoleStepper, "Hour")
	if !ok {
		t.Fatal("missing hour drum")
	}
	x, y := hour.Bounds.X+hour.Bounds.W/2, hour.Bounds.Y+hour.Bounds.H/2
	tt.Press(x, y)
	tt.Move(x, y-90)
	if state.Draft().Hour() == initial.Hour() {
		t.Fatal("drag did not change the preview")
	}
	maxDay = maxDay.AddDate(0, 0, -1)
	tt.Frame()
	if got := state.Draft(); !got.Equal(initial) {
		t.Errorf("bounds change left the interrupted preview %v, want %v", got, initial)
	}
	tt.Move(x, y-135)
	tt.Release(x, y-90)
	if got := state.Draft(); !got.Equal(initial) {
		t.Fatalf("bounds change and release kept the interrupted preview %v, want %v", got, initial)
	}
}

func TestDateReelHonorsMaximumBeforeDefaultWindow(t *testing.T) {
	today := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
	maxDay := today.AddDate(0, -2, 0)
	value := today
	var state calendar.DateReelState
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
			Today: today, Constraints: calendar.DateConstraints{Max: maxDay}, ConfirmLabel: "Apply date",
		})
	}, 520, 520)
	if err := tt.Click("Apply date"); err != nil {
		t.Fatal(err)
	}
	if !value.Equal(maxDay) {
		t.Fatalf("confirmed %v when the only available bound was %v", value, maxDay)
	}
}

func TestDateReelDayStepSkipsDisabledDatesInDirectionOfTravel(t *testing.T) {
	for _, layout := range []calendar.DateReelLayout{calendar.DateReelRelative, calendar.DateReelCalendar} {
		t.Run(fmt.Sprint(layout), func(t *testing.T) {
			initial := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
			value := initial
			var state calendar.DateReelState
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
					Today: initial, Layout: layout, ReduceMotion: true,
					Constraints: calendar.DateConstraints{
						Min: initial.AddDate(0, 0, -4), Max: initial.AddDate(0, 0, 3),
						DisabledDate: func(d time.Time) bool { return d.Day() == 10 || d.Day() == 11 },
					},
				})
			}, 520, 520)
			tt.SetLocale("en")
			if err := tt.Click("Day"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyUp)
			if got := state.Draft(); got.Day() != 9 {
				t.Fatalf("Up stayed at or moved ahead of a blocked date: got %v, want November 9", got)
			}
			day, ok := tt.AccessByRole(ui.RoleStepper, "Day")
			if !ok {
				t.Fatal("missing day drum")
			}
			tt.Scroll(day.Bounds.X+day.Bounds.W/2, day.Bounds.Y+day.Bounds.H/2, 0, 40)
			if got := state.Draft(); !got.Equal(initial) {
				t.Fatalf("positive wheel step did not skip forward to %v: got %v", initial, got)
			}
		})
	}
}

func TestDateReelWindowHideCancelsDrag(t *testing.T) {
	initial := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
	value := initial
	var state calendar.DateReelState
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
			Today: initial, Clock: calendar.DateReelClock24, ReduceMotion: true,
		})
	}, 520, 520)
	tt.SetLocale("en")
	hour, ok := tt.AccessByRole(ui.RoleStepper, "Hour")
	if !ok {
		t.Fatal("missing hour drum")
	}
	x, y := hour.Bounds.X+hour.Bounds.W/2, hour.Bounds.Y+hour.Bounds.H/2
	tt.Press(x, y)
	tt.Move(x, y-90)
	if state.Draft().Hour() == initial.Hour() {
		t.Fatal("drag did not change the preview")
	}
	tt.SetWindowHidden(true)
	tt.SetWindowHidden(false)
	tt.Move(x, y-135)
	tt.Release(x, y-135)
	if got := state.Draft(); !got.Equal(initial) {
		t.Fatalf("a press from before the window hid still edited the draft: got %v, want %v", got, initial)
	}
}

func TestInlineReelFitsCommittedParent(t *testing.T) {
	for _, tc := range []struct {
		layout  calendar.DateReelLayout
		columns []string
	}{
		{calendar.DateReelRelative, []string{"Day", "Hour", "Minute", "AM or PM"}},
		{calendar.DateReelCalendar, []string{"Month", "Day", "Year", "Hour", "Minute", "AM or PM"}},
		{calendar.DateReelTime, []string{"Hour", "Minute", "AM or PM"}},
	} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("layout=%d/rtl=%t", tc.layout, rtl), func(t *testing.T) {
				width := float32(450)
				value := calDay(2026, 11, 12)
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Row(c).Width(width).Children(func() {
						calendar.DateReel(c, nil, &value, calendar.DateReelOptions{
							Label: "Reel", Clock: calendar.DateReelClock12, Layout: tc.layout, Today: value,
							ReduceMotion: true, ConfirmLabel: "Schedule", ShowCancel: true,
							Presets: []calendar.DateReelPreset{{Label: "This afternoon", Time: value.Add(14 * time.Hour)}},
						})
					})
				}, 980, 600)
				tt.SetLocale("en")
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				width = 200
				tt.Frame()
				root, ok := tt.AccessByRole(ui.RoleGroup, "Reel")
				if !ok || root.Bounds.W > width || tt.FramePending() {
					t.Fatalf("narrow reel did not settle at 200 DIP: %+v", root)
				}
				check := func(role ui.Role, label string) {
					t.Helper()
					node, found := tt.AccessByRole(role, label)
					r := node.Bounds
					if !found || r.W <= 0 || r.X < root.Bounds.X+.5 || r.X+r.W > root.Bounds.X+root.Bounds.W-.5 {
						t.Errorf("%q is clipped inside the reel: node=%+v root=%+v", label, r, root.Bounds)
					}
				}
				for _, label := range tc.columns {
					check(ui.RoleStepper, label)
				}
				check(ui.RoleButton, "This afternoon")
				check(ui.RoleButton, "Schedule")
			})
		}
	}
}

func TestInlineReelSettlesPendingMotionWhenUnavailable(t *testing.T) {
	for _, cause := range []string{"disabled", "chained", "late parent", "inactive", "window", "route"} {
		t.Run(cause, func(t *testing.T) {
			today := calDay(2026, 11, 12)
			value := today
			var state calendar.DateReelState
			unavailable := false
			tt := ui.NewTester(func(c *ui.Context) {
				parent := ui.Column(c).Disabled(unavailable && cause == "disabled").
					Hidden(unavailable && cause == "route").Children(func() {
					card := calendar.DateReel(c, &state, &value, calendar.DateReelOptions{Today: today})
					if cause == "chained" {
						card.Disabled(unavailable)
					}
				})
				if cause == "late parent" {
					parent.Disabled(unavailable)
				}
			}, 620, 600)
			tt.SetLocale("en")
			// A host value change moves the drum without focus/style animations.
			value = today.AddDate(0, 0, 1)
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("reel had no pending spring")
			}
			unavailable = true
			if cause == "window" {
				tt.SetWindowHidden(true)
			}
			if cause == "inactive" {
				tt.SetWindowActive(false)
			}
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("unavailable reel retained animation work")
			}
			unavailable = false
			if cause == "window" {
				tt.SetWindowHidden(false)
			}
			if cause == "inactive" {
				tt.SetWindowActive(true)
			}
			tt.Frame()
			if !state.Draft().Equal(value) || tt.FramePending() {
				t.Fatalf("restored reel did not show its settled target: %v", state.Draft())
			}
		})
	}
}

func TestDateReelChineseLocaleVariants(t *testing.T) {
	today := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
	value := reelMoment(2026, time.November, 20, 14, 30, time.UTC)
	for _, locale := range []string{"zh_CN", " ZH-HANS ", "zh"} {
		t.Run(strings.TrimSpace(locale), func(t *testing.T) {
			var state calendar.DateReelState
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
					Today: today,
				})
			}, 600, 520)
			tt.SetLocale(locale)
			tt.Frame()
			joined := strings.Join(tt.Texts(), "\n")
			if !strings.Contains(joined, " · ") {
				t.Fatalf("locale %q did not separate Chinese date and weekday with middle dot; got texts:\n%s", locale, joined)
			}
		})
	}
}
