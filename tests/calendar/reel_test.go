package calendar_test

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func reelMoment(y int, m time.Month, d, hr, mn int, loc *time.Location) time.Time {
	return time.Date(y, m, d, hr, mn, 0, 0, loc)
}

func TestDateReelDraftSeparationConfirmResetAndExternalSync(t *testing.T) {
	loc := time.FixedZone("UTC-05", -5*3600)
	today := reelMoment(2026, time.November, 12, 9, 0, loc)
	committed := ui.NewSignal(reelMoment(2026, time.November, 13, 9, 0, loc))
	var state calendar.DateReelState
	confirmedCount := 0

	presets := []calendar.DateReelPreset{
		{ID: "evening", Label: "This evening", Time: reelMoment(2026, time.November, 12, 18, 0, loc)},
		{ID: "monday", Label: "Next Monday", Time: reelMoment(2026, time.November, 16, 9, 30, loc)},
	}

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateReel(&state, committed, calendar.DateReelOptions{
				Title:        prop.Str("Send later"),
				Today:        constTime(today),
				Clock:        calendar.DateReelClock12,
				MinuteStep:   5,
				Presets:      constReelPresets(presets),
				ConfirmLabel: prop.Str("Schedule"),
				ShowCancel:   true,
				OnConfirm: func(got time.Time) {
					if !got.Equal(committed.Peek()) {
						t.Fatalf("OnConfirm fired before binding updated: got %v, committed %v", got, committed.Peek())
					}
					confirmedCount++
				},
			})
		})
	}, testkit.WithSize(560, 560), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")

	if state.Draft().Format("2006-01-02 15:04 -0700") != "2026-11-13 09:00 -0500" {
		t.Fatalf("unexpected initial draft: %v", state.Draft())
	}

	// Choosing a preset updates only draft, not committed value.
	if err := tt.Click("Next Monday"); err != nil {
		t.Fatal(err)
	}
	if committed.Peek().Day() != 13 || confirmedCount != 0 {
		t.Fatalf("preset mutated committed value prematurely: %v", committed.Peek())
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

	if committed.Peek().Day() != 13 || committed.Peek().Hour() != 9 {
		t.Fatalf("keyboard navigation mutated committed value before confirm: %v", committed.Peek())
	}

	// Confirm immediately while springs are still in motion: must commit exact target 2026-11-14 23:15 -0500!
	if err := tt.Click("Schedule"); err != nil {
		t.Fatal(err)
	}
	if confirmedCount != 1 {
		t.Fatalf("expected 1 confirm, got %d", confirmedCount)
	}
	if got := committed.Peek().Format("2006-01-02 15:04 -0700"); got != "2026-11-14 23:15 -0500" {
		t.Fatalf("mid-animation confirm committed wrong moment: %s", got)
	}
	if committed.Peek().Location() != loc {
		t.Fatalf("location lost: got %v, want %v", committed.Peek().Location(), loc)
	}

	// External update from host syncs draft cleanly.
	committed.Set(reelMoment(2026, time.December, 1, 8, 45, loc))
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
	value := ui.NewSignal(time.Time{}) // Initially empty!
	var field calendar.DateReelFieldState
	changes := 0

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			calendar.DateReelPicker(&field, value, calendar.DateReelPickerOptions{
				DateReelOptions: calendar.DateReelOptions{
					Layout:     layout,
					Label:      prop.Str("Publish at"),
					Today:      constTime(today),
					Clock:      calendar.DateReelClock24,
					MinuteStep: 5,
				},
				Placeholder: prop.Str("Pick moment"),
				Clearable:   true,
				OnChange: func(next time.Time) {
					if !next.Equal(value.Peek()) {
						t.Fatalf("OnChange preceded value write")
					}
					changes++
				},
			})
		})
	}, testkit.WithSize(640, 680), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")

	// Render with zero value must never rewrite caller value.
	if !value.Peek().IsZero() {
		t.Fatalf("zero value mutated on render: %v", value.Peek())
	}

	openTrigger := func() {
		t.Helper()
		if err := tt.Click("Publish at"); err != nil {
			t.Fatal(err)
		}
		if !field.Open() {
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
		}
		if !field.Open() {
			t.Fatal("failed to open DateReelPicker")
		}
	}

	// 1. Open, modify draft, press Escape -> closes, discards draft, returns focus to trigger, halts motion.
	openTrigger()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if field.Open() || !value.Peek().IsZero() || changes != 0 {
		t.Fatalf("Escape adopted draft or stayed open: open=%v value=%v changes=%d", field.Open(), value.Peek(), changes)
	}
	if !tt.Focused("Publish at") {
		t.Fatalf("Escape did not return focus to trigger")
	}
	if motionPending(tt.Tester) {
		t.Fatalf("animation still pending after Escape close")
	}

	// 2. Open, modify draft, click Cancel -> closes without adopting.
	openTrigger()
	tt.Key(0, ui.KeyDown)
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if field.Open() || !value.Peek().IsZero() || changes != 0 {
		t.Fatalf("Cancel adopted draft: open=%v value=%v", field.Open(), value.Peek())
	}

	// 3. Open, modify draft, click outside -> closes without adopting.
	openTrigger()
	tt.Key(0, ui.KeyDown)
	tt.ClickAt(ui.Point{X: 635, Y: 5})
	tt.Frame()
	if field.Open() || !value.Peek().IsZero() || changes != 0 {
		t.Fatalf("outside click adopted draft: open=%v value=%v", field.Open(), value.Peek())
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
	if field.Open() || changes != 1 {
		t.Fatalf("Confirm failed: open=%v changes=%d", field.Open(), changes)
	}
	want := "2026-11-14 11:00"
	if layout == calendar.DateReelTime {
		want = "2026-11-12 12:05"
	}
	if got := value.Peek().Format("2006-01-02 15:04 -0700"); got != want+" +0800" {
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
	if !value.Peek().IsZero() || changes != 2 {
		t.Fatalf("Clear failed: value=%v changes=%d", value.Peek(), changes)
	}
}

func TestDateReelMonthEndLeapYearCrossYearAndTimeExtremes(t *testing.T) {
	loc := time.FixedZone("UTC+09", 9*3600)
	today := reelMoment(2024, time.January, 31, 23, 59, loc)
	value := ui.NewSignal(today)
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateReel(&state, value, calendar.DateReelOptions{
				Layout:     calendar.DateReelCalendar,
				Clock:      calendar.DateReelClock24,
				MinuteStep: 1,
				Today:      constTime(today),
			})
		})
	}, testkit.WithSize(560, 540), testkit.WithMode(theme.AppearanceLight))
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
	if got := value.Peek().Format("2006-01-02 15:04 -0700"); got != "2026-01-31 23:59 +0900" {
		t.Fatalf("Enter confirm at 23:59 failed: %s", got)
	}

	if err := tt.Click("Month"); err != nil {
		t.Fatal(err)
	}
	tt.Type("oCt")
	if got := state.Draft().Month(); got != time.October || value.Peek().Month() != time.January {
		t.Fatalf("month prefix: draft=%v, committed=%v", got, value.Peek().Month())
	}
}

func TestDateReelWheelDragTapCancelAndIdle(t *testing.T) {
	loc := time.FixedZone("UTC+08", 8*3600)
	today := reelMoment(2026, time.December, 31, 10, 0, loc)
	value := ui.NewSignal(today)
	var state calendar.DateReelState
	outerScroll := ui.NewScrollState()

	tt := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(520, 420)).TrackScroll(outerScroll).Children(func() {
			ui.Column().Style(s.Padding(16), s.Gap(20)).Children(func() {
				calendar.DateReel(&state, value, calendar.DateReelOptions{
					Today:      constTime(today),
					Clock:      calendar.DateReelClock24,
					MinuteStep: 5,
				})
				ui.Box().Style(s.Size(400, 500))
			})
		})
	}, testkit.WithSize(520, 420), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")

	// Idle at rest initially.
	if motionPending(tt.Tester) {
		t.Fatalf("DateReel should not request animation frames while idle at rest: frameReq=%t animating=%t", tt.FrameRequested(), tt.Animating())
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
	mpt := ui.Point{X: minRect.X + minRect.W/2, Y: minRect.Y + minRect.H/2}
	tt.Wheel(mpt, 0, 120, false, 0) // +1 step -> :05
	tt.Wheel(mpt, 0, 120, false, 0) // +1 step -> :10
	if outerScroll.Y() != 0 {
		t.Fatalf("reel wheel leaked to behind scroll container: %v", outerScroll.Y())
	}
	if state.Draft().Minute() != 10 || state.Draft().Hour() != 10 {
		t.Fatalf("wheel changed wrong column: %v", state.Draft())
	}

	// Settle animation and verify idle again!
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if motionPending(tt.Tester) {
		t.Fatal("reel did not return to idle after wheel spring settled")
	}

	// 2. Click visible slot below lens on Day (Dec 31 -> Jan 1, 2027 cross-year!):
	// Slot +1 sits ~41.4 DIP below center.
	tt.ClickAt(ui.Point{X: dayRect.X + dayRect.W/2, Y: dayRect.Y + dayRect.H/2 + 41})
	if got := state.Draft().Format("2006-01-02"); got != "2027-01-01" {
		t.Fatalf("tap on lower visible day slot did not select Jan 1, 2027: %s", got)
	}
	tt.Advance(800 * time.Millisecond)
	tt.Frame()

	// 3. Vertical drag on Hour upward by ~84 DIP (+2 hours: 10 -> 12):
	hx, hy := hourRect.X+hourRect.W/2, hourRect.Y+hourRect.H/2
	tt.Press(ui.Point{X: hx, Y: hy}, 0)
	tt.MoveTo(ui.Point{X: hx, Y: hy - 42})
	tt.MoveTo(ui.Point{X: hx, Y: hy - 84})
	tt.Release(ui.Point{X: hx, Y: hy - 84})
	if state.Draft().Hour() < 12 {
		t.Fatalf("upward drag did not advance Hour: %v", state.Draft())
	}
	settledHour := state.Draft().Hour()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if motionPending(tt.Tester) {
		t.Fatal("reel did not stop animating after drag settled")
	}

	// 4. PressCanceled during a drag restores pre-drag target and starts no fling!
	tt.Press(ui.Point{X: hx, Y: hy}, 0)
	tt.MoveTo(ui.Point{X: hx, Y: hy - 126})
	tt.CancelPress()
	tt.Frame()
	if state.Draft().Hour() != settledHour {
		t.Fatalf("PressCanceled did not restore pre-drag hour: got %d, want %d", state.Draft().Hour(), settledHour)
	}
}

func TestDateReelDisableReadOnlyReduceMotionAndMultiInstance(t *testing.T) {
	loc := time.FixedZone("UTC+08", 8*3600)
	today := reelMoment(2026, time.November, 12, 9, 0, loc)
	valA := ui.NewSignal(reelMoment(2026, time.November, 12, 9, 0, loc))
	valB := ui.NewSignal(reelMoment(2026, time.November, 20, 15, 30, loc))
	var stateA, stateB calendar.DateReelState
	disabledA := ui.NewSignal(false)
	readOnlyB := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12), s.Gap(12)).Children(func() {
			calendar.DateReel(&stateA, valA, calendar.DateReelOptions{
				Label:        prop.Str("Reel A"),
				Today:        constTime(today),
				Clock:        calendar.DateReelClock24,
				ConfirmLabel: prop.Str("Save A"),
			}).Disabled(disabledA)
			calendar.DateReel(&stateB, valB, calendar.DateReelOptions{
				Label:        prop.Str("Reel B"),
				Today:        constTime(today),
				Clock:        calendar.DateReelClock24,
				ConfirmLabel: prop.Str("Save B"),
				ReadOnly:     readOnlyB.Get,
			})
		})
	}, testkit.WithSize(1080, 560), testkit.WithMode(theme.AppearanceDark))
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
	if !motionPending(tt.Tester) {
		t.Fatal("expected spring animation before disable")
	}
	disabledA.Set(true)
	tt.Frame()
	tt.Frame()
	if motionPending(tt.Tester) {
		t.Fatalf("disabling DateReel did not stop active animation: frameReq=%t animating=%t", tt.FrameRequested(), tt.Animating())
	}

	// Re-enable A with ReduceMotion preference -> steps land immediately with zero animation frames!
	disabledA.Set(false)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Frame()
	if err := tt.Click("Day"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown) // Nov 14
	if motionPending(tt.Tester) {
		t.Fatal("ReduceMotion should settle immediately without pending animation frames")
	}
	if err := tt.Click("Save A"); err != nil {
		t.Fatal(err)
	}
	if valA.Peek().Day() != 14 || valB.Peek().Day() != 20 {
		t.Fatalf("confirming A affected B or failed: A=%v B=%v", valA.Peek(), valB.Peek())
	}

	// ReadOnly B rejects changes and Confirm.
	_ = tt.Click("Save B")
	if valB.Peek().Day() != 20 || valB.Peek().Hour() != 15 {
		t.Fatalf("ReadOnly instance mutated value: %v", valB.Peek())
	}
}

func TestDateReelConstraintsNeverMutateCommittedValue(t *testing.T) {
	loc := time.FixedZone("UTC+08", 8*3600)
	today := reelMoment(2026, time.November, 12, 9, 0, loc)
	// Caller holds an existing historical value before Min constraint.
	committed := ui.NewSignal(reelMoment(2026, time.November, 1, 14, 20, loc))
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateReel(&state, committed, calendar.DateReelOptions{
				Today: constTime(today),
				Clock: calendar.DateReelClock24,
				Constraints: constConstraints(calendar.DateConstraints{
					Min: today,
					Max: today.AddDate(0, 0, 14),
					DisabledDate: func(d time.Time) bool {
						return d.Weekday() == time.Sunday
					},
				}),
			})
		})
	}, testkit.WithSize(520, 520), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	// Rendering MUST NOT overwrite caller's committed value!
	if committed.Peek().Day() != 1 || committed.Peek().Month() != time.November || committed.Peek().Minute() != 20 {
		t.Fatalf("rendering rewrote committed value: %v", committed.Peek())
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
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, width := range []float32{360, 1000} {
			val := ui.NewSignal(reelMoment(2026, time.November, 13, 9, 0, loc))
			var state calendar.DateReelState
			tt := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Size(s.Fill, s.Fill), s.Background(tok.Get().Surface.Canvas), s.Padding(16))
				})).Children(func() {
					calendar.DateReel(&state, val, calendar.DateReelOptions{
						Title:        prop.Str("Send later"),
						Today:        constTime(today),
						Clock:        calendar.DateReelClock12,
						ConfirmLabel: prop.Str("Schedule"),
						Presets: constReelPresets([]calendar.DateReelPreset{
							{ID: "eve", Label: "This evening", Time: reelMoment(2026, time.November, 12, 18, 0, loc)},
							{ID: "tom", Label: "Tomorrow", Time: reelMoment(2026, time.November, 13, 9, 0, loc)},
							{ID: "mon", Label: "Monday", Time: reelMoment(2026, time.November, 16, 9, 30, loc)},
						}),
					})
				})
			}, testkit.WithSize(width, 560), testkit.WithMode(mode))
			tt.SetLocale("en")
			tt.Frame()
			modeName := "light"
			if mode == theme.AppearanceDark {
				modeName = "dark"
			}
			sz := "wide"
			if width == 360 {
				sz = "narrow"
			}
			f, err := os.Create(filepath.Join(dir, "date-reel-"+modeName+"-"+sz+".png"))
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
	value := ui.NewSignal(today)
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(8)).Children(func() {
			calendar.DateReel(&state, value, calendar.DateReelOptions{
				Today:      constTime(today),
				Clock:      calendar.DateReelClock12,
				MinuteStep: 5,
			})
		})
	}, testkit.WithSize(320, 340), testkit.WithMode(theme.AppearanceLight))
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
	hpt := ui.Point{X: hourRect.X + hourRect.W/2, Y: hourRect.Y + hourRect.H/2}
	tt.ClickAt(hpt)
	tt.Wheel(hpt, 0, 120, false, 0) // +1 (11:00 AM)
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	tt.Wheel(hpt, 0, -120, false, 0) // -1 (10:00 AM)
	tt.Wheel(hpt, 0, -120, false, 0) // -1 -> net -1 (9:00 AM)
	tt.Advance(40 * time.Millisecond)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown) // +2 -> net +1 (11:00 AM)
	if !motionPending(tt.Tester) {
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
	if got := value.Peek().Format("2006-01-02 15:04 -0700"); got != "2026-11-12 23:35 +0800" {
		t.Fatalf("rapid reverse + typeahead mid-motion confirm committed wrong moment: %s", got)
	}
}

func TestDateReelMidDragDisableReadOnlyAndUnmount(t *testing.T) {
	loc := time.FixedZone("UTC+08", 8*3600)
	today := reelMoment(2026, time.November, 12, 10, 0, loc)
	value := ui.NewSignal(today)
	var state calendar.DateReelState
	disabled := ui.NewSignal(false)
	readOnly := ui.NewSignal(false)
	mounted := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				calendar.DateReel(&state, value, calendar.DateReelOptions{
					Today:    constTime(today),
					Clock:    calendar.DateReelClock24,
					ReadOnly: readOnly.Get,
				}).Disabled(disabled)
			})
		})
	}, testkit.WithSize(520, 520), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	hourNode, ok := tt.AccessByRole(ui.RoleStepper, "Hour")
	if !ok {
		t.Fatal("missing Hour stepper")
	}
	hx, hy := hourNode.Bounds.X+hourNode.Bounds.W/2, hourNode.Bounds.Y+hourNode.Bounds.H/2

	// 1. Press + Move (held, NOT released!) -> toggle Disabled = true:
	tt.Press(ui.Point{X: hx, Y: hy}, 0)
	tt.MoveTo(ui.Point{X: hx, Y: hy - 126}) // previewed ~+3 hours (13:00)
	if state.Draft().Hour() == 10 {
		t.Fatal("expected mid-drag preview to move away from 10:00")
	}
	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	if state.Draft().Hour() != 10 {
		t.Fatalf("mid-drag Disabled did not restore pre-drag draft: got %d, want 10", state.Draft().Hour())
	}
	hourNode, _ = tt.AccessByRole(ui.RoleStepper, "Hour")
	if hourNode.Value != "10" {
		t.Fatalf("mid-drag Disabled left Hour drum value diverged from draft: %q", hourNode.Value)
	}
	if motionPending(tt.Tester) {
		t.Fatal("Disabled mid-drag left animation pending")
	}
	tt.Release(ui.Point{X: hx, Y: hy - 126})
	disabled.Set(false)
	tt.Frame()
	tt.Frame()

	// 2. Press + Move (held, NOT released!) -> toggle ReadOnly = true:
	tt.Press(ui.Point{X: hx, Y: hy}, 0)
	tt.MoveTo(ui.Point{X: hx, Y: hy - 126})
	if state.Draft().Hour() == 10 {
		t.Fatal("expected mid-drag preview to move away from 10:00")
	}
	readOnly.Set(true)
	tt.Frame()
	if state.Draft().Hour() != 10 {
		t.Fatalf("mid-drag ReadOnly did not restore pre-drag draft: got %d, want 10", state.Draft().Hour())
	}
	hourNode, _ = tt.AccessByRole(ui.RoleStepper, "Hour")
	if hourNode.Value != "10" {
		t.Fatalf("mid-drag ReadOnly left Hour drum value diverged from draft: %q", hourNode.Value)
	}
	tt.Release(ui.Point{X: hx, Y: hy - 126})
	readOnly.Set(false)
	tt.Frame()

	// 3. Press + Move (held, NOT released!) -> unmount component:
	tt.Press(ui.Point{X: hx, Y: hy}, 0)
	tt.MoveTo(ui.Point{X: hx, Y: hy - 126})
	if state.Draft().Hour() == 10 {
		t.Fatal("expected mid-drag preview to move away from 10:00 before unmount")
	}
	mounted.Set(false)
	tt.Frame()
	if state.Draft().Hour() != 10 {
		t.Fatalf("mid-drag unmount did not restore pre-drag draft via canceled pointer-up: got %d, want 10", state.Draft().Hour())
	}
	if motionPending(tt.Tester) {
		t.Fatal("mid-drag unmount left animation pending")
	}
	tt.Release(ui.Point{X: hx, Y: hy - 126})
	mounted.Set(true)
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
	relVal := ui.NewSignal(reelMoment(2026, time.November, 13, 9, 0, loc))
	minDay := ui.NewSignal(reelMoment(2026, time.October, 13, 0, 0, loc))
	var relState calendar.DateReelState
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateReel(&relState, relVal, calendar.DateReelOptions{
				Today:  constTime(today),
				Layout: calendar.DateReelRelative,
				Clock:  calendar.DateReelClock24,
				Constraints: func() calendar.DateConstraints {
					return calendar.DateConstraints{
						Min: minDay.Get(),
						Max: reelMoment(2026, time.December, 31, 0, 0, loc),
					}
				},
			})
		})
	}, testkit.WithSize(520, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Shift Min forward by 19 days; draft Nov 13 is still legal!
	minDay.Set(reelMoment(2026, time.November, 1, 0, 0, loc))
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
	calVal := ui.NewSignal(reelMoment(2026, time.June, 15, 14, 0, loc))
	calMin := ui.NewSignal(reelMoment(2020, time.January, 1, 0, 0, loc))
	var calState calendar.DateReelState
	ttCal := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateReel(&calState, calVal, calendar.DateReelOptions{
				Today:  constTime(today),
				Layout: calendar.DateReelCalendar,
				Clock:  calendar.DateReelClock24,
				Constraints: func() calendar.DateConstraints {
					return calendar.DateConstraints{
						Min: calMin.Get(),
						Max: reelMoment(2030, time.December, 31, 0, 0, loc),
					}
				},
			})
		})
	}, testkit.WithSize(560, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	ttCal.SetLocale("en")
	ttCal.Frame()

	calMin.Set(reelMoment(2024, time.January, 1, 0, 0, loc))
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
	liveToday := ui.NewSignal(reelMoment(2026, time.November, 12, 9, 0, loc))
	fixedVal := ui.NewSignal(reelMoment(2026, time.November, 13, 9, 0, loc))
	var fixedTodayState calendar.DateReelState
	ttFixedToday := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateReel(&fixedTodayState, fixedVal, calendar.DateReelOptions{
				Today:  liveToday.Get,
				Layout: calendar.DateReelRelative,
				Clock:  calendar.DateReelClock24,
				Constraints: constConstraints(calendar.DateConstraints{
					Min: reelMoment(2026, time.November, 1, 0, 0, loc),
					Max: reelMoment(2026, time.November, 30, 0, 0, loc),
				}),
			})
		})
	}, testkit.WithSize(520, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	ttFixedToday.SetLocale("en")
	ttFixedToday.Frame()
	dayNode, ok := ttFixedToday.AccessByRole(ui.RoleStepper, "Day")
	if !ok || dayNode.Value != "Fri, Nov 13" {
		t.Fatalf("initial Day stepper before Today shift = %+v, want Fri, Nov 13", dayNode)
	}
	// Advance Today to Nov 13 while Min/Max remain unchanged (isolates lastTodayNum).
	liveToday.Set(reelMoment(2026, time.November, 13, 9, 0, loc))
	ttFixedToday.Frame()
	dayNode, ok = ttFixedToday.AccessByRole(ui.RoleStepper, "Day")
	if !ok || dayNode.Value != "Today" {
		t.Fatalf("Day stepper after fixed-bounds Today shift = %+v, want Today", dayNode)
	}

	rollingToday := ui.NewSignal(reelMoment(2026, time.November, 12, 9, 0, loc))
	rollingVal := ui.NewSignal(reelMoment(2026, time.November, 13, 9, 0, loc))
	var rollingState calendar.DateReelState
	ttRolling := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateReel(&rollingState, rollingVal, calendar.DateReelOptions{
				Today:  rollingToday.Get,
				Layout: calendar.DateReelRelative,
				Clock:  calendar.DateReelClock24,
			})
		})
	}, testkit.WithSize(520, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	ttRolling.SetLocale("en")
	ttRolling.Frame()
	// Shift Today forward by 1 day with default rolling [-30d, +1y] window:
	// draft Nov 13 remains valid, label becomes "Today", and Down steps to Nov 14.
	rollingToday.Set(reelMoment(2026, time.November, 13, 9, 0, loc))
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
	value := ui.NewSignal(reelMoment(2026, time.November, 12, 14, 18, loc))
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateReel(&state, value, calendar.DateReelOptions{
				Today:      constTime(today),
				Clock:      calendar.DateReelClock24,
				MinuteStep: 20,
			})
		})
	}, testkit.WithSize(520, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// 14:18 snaps to nearest 20-minute slot -> 14:20 (NOT 14:30!).
	if state.Draft().Hour() != 14 || state.Draft().Minute() != 20 {
		t.Fatalf("MinuteStep 20 did not snap 14:18 to 14:20: got %v", state.Draft())
	}
	if value.Peek().Minute() != 18 {
		t.Fatalf("MinuteStep 20 mutated committed value during render: %v", value.Peek())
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
	value := ui.NewSignal(reelMoment(2026, time.November, 12, 10, 0, loc))
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateReel(&state, value, calendar.DateReelOptions{
				Layout:     layout,
				Today:      constTime(today),
				Clock:      calendar.DateReelClock24,
				MinuteStep: 15,
				Presets: constReelPresets([]calendar.DateReelPreset{
					{ID: "tonight", Label: "Tonight", Time: reelMoment(2026, time.November, 12, 20, 0, loc)},
				}),
			})
		})
	}, testkit.WithSize(520, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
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
	tt.Press(ui.Point{X: hx, Y: hy}, 0)
	tt.MoveTo(ui.Point{X: hx, Y: hy - 126*dragScale})
	if state.Draft().Hour() != 13 {
		t.Fatalf("expected mid-drag hour 13 before Enter, got %d", state.Draft().Hour())
	}
	tt.Key(0, ui.KeyEnter)
	if value.Peek().Hour() != 13 || state.Draft().Hour() != 13 {
		t.Fatalf("Enter mid-drag did not commit 13:00: value=%v draft=%v", value.Peek(), state.Draft())
	}
	// Pointer is still held; moving and releasing on an off-center curved slot must NOT mutate draft!
	tt.MoveTo(ui.Point{X: hx, Y: hy - 168*dragScale})
	tt.Release(ui.Point{X: hx, Y: hy - 76*dragScale})
	tt.Frame()
	if value.Peek().Hour() != 13 || state.Draft().Hour() != 13 {
		t.Fatalf("off-center release after mid-drag Enter mutated state: value=%v draft=%v", value.Peek(), state.Draft())
	}

	// Ensure subsequent normal curved-slot tap still works once the retired press is released.
	tt.Press(ui.Point{X: hx, Y: hy + 38*dragScale}, 0)
	tt.Release(ui.Point{X: hx, Y: hy + 38*dragScale})
	tt.Frame()
	if state.Draft().Hour() != 14 {
		t.Fatalf("subsequent curved-slot tap failed after retired press: got hour %d, want 14", state.Draft().Hour())
	}

	// 2. Press -> Move -> keyboard activate Preset while pointer is still held -> off-center Release.
	tt.Press(ui.Point{X: hx, Y: hy}, 0)
	tt.MoveTo(ui.Point{X: hx, Y: hy - 84*dragScale})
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
	tt.Release(ui.Point{X: hx, Y: hy - 76*dragScale})
	tt.Frame()
	if state.Draft().Hour() != 20 || state.Draft().Minute() != 0 {
		t.Fatalf("off-center release after mid-drag preset overwrote 20:00: got %v", state.Draft())
	}
}

func TestDateReelTimeSemanticsAndShapeChanges(t *testing.T) {
	loc := time.FixedZone("retained", 19800)
	original := time.Date(2001, 2, 3, 23, 58, 42, 17, loc)
	value := ui.NewSignal(original)
	var state calendar.DateReelState
	layout := ui.NewSignal(calendar.DateReelTime)
	clock := ui.NewSignal(calendar.DateReelClock12)
	step := ui.NewSignal(5)
	tt := testkit.New(t, func() {
		ui.DynamicOn(func() int {
			return int(layout.Get())<<16 | int(clock.Get())<<8 | step.Get()
		}, func(_ int) {
			calendar.DateReel(&state, value, calendar.DateReelOptions{
				Layout:      layout.Peek(),
				Clock:       clock.Peek(),
				MinuteStep:  step.Peek(),
				Today:       constTime(time.Date(2026, 11, 12, 9, 0, 0, 0, loc)),
				Constraints: constConstraints(calendar.DateConstraints{DisabledDate: func(time.Time) bool { return true }}),
				Presets:     constReelPresets([]calendar.DateReelPreset{{ID: "noon", Label: "Noon", Time: time.Date(2030, 7, 8, 12, 0, 0, 0, time.UTC)}}),
				ShowCancel:  true,
			})
		})
	}, testkit.WithSize(560, 560), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	if !sameReelDateLocation(state.Draft(), original) || !value.Peek().Equal(original) || state.Draft().Minute() != 55 {
		t.Fatalf("initialization changed date/location/binding: %v / %v", state.Draft(), value.Peek())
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
	if !sameReelDateLocation(value.Peek(), original) || value.Peek().Hour() != 12 || value.Peek().Second() != 0 || value.Peek().Nanosecond() != 0 {
		t.Fatalf("confirm: %v", value.Peek())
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
	if value.Peek().Hour() != 0 || value.Peek().Minute() != 55 {
		t.Fatalf("midnight: %v", value.Peek())
	}
	clock.Set(calendar.DateReelClock24)
	step.Set(20)
	tt.Frame()
	if err := tt.Click("Minute"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if value.Peek().Minute() != 20 || !sameReelDateLocation(value.Peek(), original) {
		t.Fatalf("24h/step: %v", value.Peek())
	}
	// Switching through both old layouts must not retain typeahead or motion
	// under a new column kind. Restore time mode and operate each drum.
	layout.Set(calendar.DateReelCalendar)
	tt.Frame()
	layout.Set(calendar.DateReelRelative)
	tt.Frame()
	layout.Set(calendar.DateReelTime)
	tt.Frame()
	if err := tt.Click("Hour"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if value.Peek().Hour() != 23 {
		t.Fatalf("shape change crossed columns: %v", value.Peek())
	}
	value.Set(time.Time{})
	tt.Frame()
	if !value.Peek().IsZero() || state.Draft().Year() != 2026 || state.Draft().Location() != loc {
		t.Fatalf("empty seed: %v / %v", value.Peek(), state.Draft())
	}
}

func sameReelDateLocation(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day() && a.Location() == b.Location()
}

func TestDateReelPickerReopenKeepsBindingsBounded(t *testing.T) {
	var field calendar.DateReelFieldState
	value := ui.NewSignal(time.Date(2026, time.November, 12, 10, 30, 0, 0, time.UTC))
	tt := testkit.New(t, func() {
		calendar.DateReelPicker(&field, value, calendar.DateReelPickerOptions{
			DateReelOptions: calendar.DateReelOptions{Label: prop.Str("Publish at")},
		})
	}, testkit.WithSize(640, 680), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	reopen := func(byTrigger bool) {
		t.Helper()
		field.SetOpen(false)
		tt.Frame()
		if byTrigger {
			if err := tt.Click("Publish at"); err != nil {
				t.Fatal(err)
			}
			if !field.Open() {
				tt.Key(0, ui.KeyEnter)
			}
		} else {
			field.SetOpen(true)
			tt.Frame()
		}
		if !field.Open() {
			t.Fatal("picker did not reopen")
		}
	}
	reopen(false)
	reopen(true)
	baselineBefore := tt.Stats().Bindings
	reopen(false)
	reopen(true)
	wantDelta := tt.Stats().Bindings - baselineBefore
	for i := range 6 {
		before := tt.Stats().Bindings
		reopen(false)
		reopen(true)
		if got := tt.Stats().Bindings - before; got > wantDelta+16 {
			t.Fatalf("reopen cycle %d ran %d bindings, want <= %d", i, got, wantDelta+16)
		}
	}
}

func TestInlineReelWithLocalStateKeepsBindingsBounded(t *testing.T) {
	value := ui.NewSignal(time.Date(2026, time.November, 12, 10, 30, 0, 0, time.UTC))
	mounted := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Show(mounted, func() {
			calendar.DateReel(nil, value, calendar.DateReelOptions{Label: prop.Str("Publish at")})
		})
	}, testkit.WithSize(640, 680), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.Frame()
	baselineBefore := tt.Stats().Bindings
	mounted.Set(false)
	tt.Frame()
	mounted.Set(true)
	tt.Frame()
	wantDelta := tt.Stats().Bindings - baselineBefore
	for i := range 10 {
		before := tt.Stats().Bindings
		mounted.Set(false)
		tt.Frame()
		mounted.Set(true)
		tt.Frame()
		if got := tt.Stats().Bindings - before; got > wantDelta+16 {
			t.Fatalf("remount %d ran %d bindings, want <= %d", i, got, wantDelta+16)
		}
	}
}

func TestDateReelRejectsInvertedBounds(t *testing.T) {
	for _, layout := range []calendar.DateReelLayout{calendar.DateReelRelative, calendar.DateReelCalendar} {
		t.Run(fmt.Sprint(layout), func(t *testing.T) {
			initial := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
			value := ui.NewSignal(initial)
			var state calendar.DateReelState
			confirmed := 0
			tt := testkit.New(t, func() {
				calendar.DateReel(&state, value, calendar.DateReelOptions{
					Today:        constTime(initial),
					Layout:       layout,
					ConfirmLabel: prop.Str("Apply date"),
					Constraints:  constConstraints(calendar.DateConstraints{Min: initial.AddDate(0, 0, 2), Max: initial}),
					OnConfirm:    func(time.Time) { confirmed++ },
				})
			}, testkit.WithSize(520, 520), testkit.WithMode(theme.AppearanceLight))
			button, ok := tt.AccessByRole(ui.RoleButton, "Apply date")
			if !ok || !button.Disabled {
				t.Fatalf("confirmation for inverted constraints must be disabled: %+v", button)
			}
			tt.ClickAt(ui.Point{X: button.Bounds.X + button.Bounds.W/2, Y: button.Bounds.Y + button.Bounds.H/2})
			if confirmed != 0 || value.Peek() != initial {
				t.Fatalf("inverted bounds adopted %v (%d callbacks)", value.Peek(), confirmed)
			}
		})
	}
}

func TestDateReelMinuteTypeaheadRoundsToLastSlot(t *testing.T) {
	initial := reelMoment(2026, time.November, 12, 10, 30, time.UTC)
	value := ui.NewSignal(initial)
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Today:      constTime(initial),
			Layout:     calendar.DateReelTime,
			Clock:      calendar.DateReelClock24,
			MinuteStep: 5,
		})
	}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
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
			value := ui.NewSignal(initial)
			var state calendar.DateReelState
			var confirms []time.Time
			tt := testkit.New(t, func() {
				calendar.DateReel(&state, value, calendar.DateReelOptions{
					Today:      constTime(initial),
					Layout:     calendar.DateReelTime,
					Clock:      calendar.DateReelClock24,
					MinuteStep: 5,
					OnConfirm:  func(v time.Time) { confirms = append(confirms, v) },
				})
			}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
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
			if state.Draft() != want || value.Peek() != initial || len(confirms) != 0 {
				t.Fatalf("before Enter: draft=%v, value=%v, confirmations=%v", state.Draft(), value.Peek(), confirms)
			}
			tt.Key(0, ui.KeyEnter)
			if value.Peek() != want || len(confirms) != 1 || confirms[0] != want {
				t.Fatalf("after Enter: value=%v, confirmations=%v, want %v once", value.Peek(), confirms, want)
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
		{"Wheel", func(tt *ui.Tester, b ui.Rect) { tt.Wheel(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0, 40, false, 0) }, 10},
		{"Click", func(tt *ui.Tester, b ui.Rect) { tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}) }, 5},
		{"Refocus", func(tt *ui.Tester, _ ui.Rect) {
			tt.Key(0, ui.KeyLeft)
			tt.Key(0, ui.KeyRight)
		}, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
			value := ui.NewSignal(initial)
			var state calendar.DateReelState
			tt := testkit.New(t, func() {
				calendar.DateReel(&state, value, calendar.DateReelOptions{
					Today:      constTime(initial),
					Layout:     calendar.DateReelTime,
					Clock:      calendar.DateReelClock24,
					MinuteStep: 5,
				})
			}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			if err := tt.Click("Minute"); err != nil {
				t.Fatal(err)
			}
			minute, ok := tt.AccessByRole(ui.RoleStepper, "Minute")
			if !ok {
				t.Fatal("missing minute drum")
			}
			tt.Type("3")
			tc.navigate(tt.Tester, minute.Bounds)
			if got := state.Draft().Minute(); got != tc.minute {
				t.Fatalf("navigation selected minute %d, want %d", got, tc.minute)
			}
			tt.Type("!")
			if got := state.Draft().Minute(); got != tc.minute {
				t.Errorf("punctuation changed minute %d to %d", tc.minute, got)
			}
			tt.Type("5")
			if got := state.Draft().Minute(); got != 5 || value.Peek() != initial {
				t.Errorf("next digit selected minute %d, want 5 with unchanged binding, got %v", got, value.Peek())
			}
		})
	}
}

func TestDateReelLocalizedMonthTypeahead(t *testing.T) {
	for _, input := range []string{"10月", "１０月", "١٠月", "十月"} {
		t.Run(input, func(t *testing.T) {
			initial := reelMoment(2026, time.March, 12, 10, 0, time.UTC)
			value := ui.NewSignal(initial)
			var state calendar.DateReelState
			tt := testkit.New(t, func() {
				calendar.DateReel(&state, value, calendar.DateReelOptions{
					Today:  constTime(initial),
					Layout: calendar.DateReelCalendar,
				})
			}, testkit.WithSize(520, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("zh-Hans")
			if err := tt.Click("月份"); err != nil {
				t.Fatal(err)
			}
			tt.Type(input)
			if got := state.Draft(); got != initial.AddDate(0, 7, 0) || value.Peek() != initial {
				t.Fatalf("typing %q: draft=%v, bound=%v, want October draft and March binding", input, got, value.Peek())
			}
		})
	}
}

func TestDateReelTypeaheadAfterHostReplacement(t *testing.T) {
	initial := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
	value := ui.NewSignal(initial)
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Today:      constTime(initial),
			Clock:      calendar.DateReelClock24,
			MinuteStep: 5,
		})
	}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if err := tt.Click("Minute"); err != nil {
		t.Fatal(err)
	}
	tt.Type("3")
	nextVal := initial.Add(2 * time.Hour)
	value.Set(nextVal)
	tt.Frame()
	tt.Type("5")
	if got, want := state.Draft(), nextVal.Add(5*time.Minute); got != want {
		t.Errorf("typing into the replacement: draft=%v, want %v", got, want)
	}
}

func TestDateReelBoundsChangeCancelsActiveDrag(t *testing.T) {
	initial := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
	value := ui.NewSignal(initial)
	maxDay := ui.NewSignal(initial.AddDate(0, 0, 15))
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Today:       constTime(initial),
			Clock:       calendar.DateReelClock24,
			Constraints: func() calendar.DateConstraints { return calendar.DateConstraints{Max: maxDay.Get()} },
		})
	}, testkit.WithSize(520, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	hour, ok := tt.AccessByRole(ui.RoleStepper, "Hour")
	if !ok {
		t.Fatal("missing hour drum")
	}
	x, y := hour.Bounds.X+hour.Bounds.W/2, hour.Bounds.Y+hour.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: y - 90})
	if state.Draft().Hour() == initial.Hour() {
		t.Fatal("drag did not change the preview")
	}
	maxDay.Set(maxDay.Peek().AddDate(0, 0, -1))
	tt.Frame()
	if got := state.Draft(); !got.Equal(initial) {
		t.Errorf("bounds change left the interrupted preview %v, want %v", got, initial)
	}
	tt.MoveTo(ui.Point{X: x, Y: y - 135})
	tt.Release(ui.Point{X: x, Y: y - 90})
	if got := state.Draft(); !got.Equal(initial) {
		t.Fatalf("bounds change and release kept the interrupted preview %v, want %v", got, initial)
	}
}

func TestDateReelHonorsMaximumBeforeDefaultWindow(t *testing.T) {
	today := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
	maxDay := today.AddDate(0, -2, 0)
	value := ui.NewSignal(today)
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Today:        constTime(today),
			Constraints:  constConstraints(calendar.DateConstraints{Max: maxDay}),
			ConfirmLabel: prop.Str("Apply date"),
		})
	}, testkit.WithSize(520, 520), testkit.WithMode(theme.AppearanceLight))
	if err := tt.Click("Apply date"); err != nil {
		t.Fatal(err)
	}
	if !value.Peek().Equal(maxDay) {
		t.Fatalf("confirmed %v when the only available bound was %v", value.Peek(), maxDay)
	}
}

func TestDateReelDayStepSkipsDisabledDatesInDirectionOfTravel(t *testing.T) {
	for _, layout := range []calendar.DateReelLayout{calendar.DateReelRelative, calendar.DateReelCalendar} {
		t.Run(fmt.Sprint(layout), func(t *testing.T) {
			initial := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
			value := ui.NewSignal(initial)
			var state calendar.DateReelState
			tt := testkit.New(t, func() {
				calendar.DateReel(&state, value, calendar.DateReelOptions{
					Today:  constTime(initial),
					Layout: layout,
					Constraints: constConstraints(calendar.DateConstraints{
						Min:          initial.AddDate(0, 0, -4),
						Max:          initial.AddDate(0, 0, 3),
						DisabledDate: func(d time.Time) bool { return d.Day() == 10 || d.Day() == 11 },
					}),
				})
			}, testkit.WithSize(520, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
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
			tt.Scroll(ui.Point{X: day.Bounds.X + day.Bounds.W/2, Y: day.Bounds.Y + day.Bounds.H/2}, 0, 40)
			if got := state.Draft(); !got.Equal(initial) {
				t.Fatalf("positive wheel step did not skip forward to %v: got %v", initial, got)
			}
		})
	}
}

func TestDateReelWindowHideCancelsDrag(t *testing.T) {
	initial := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
	value := ui.NewSignal(initial)
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Today: constTime(initial),
			Clock: calendar.DateReelClock24,
		})
	}, testkit.WithSize(520, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	hour, ok := tt.AccessByRole(ui.RoleStepper, "Hour")
	if !ok {
		t.Fatal("missing hour drum")
	}
	x, y := hour.Bounds.X+hour.Bounds.W/2, hour.Bounds.Y+hour.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: y - 90})
	if state.Draft().Hour() == initial.Hour() {
		t.Fatal("drag did not change the preview")
	}
	tt.SetWindowHidden(true)
	tt.SetWindowHidden(false)
	tt.MoveTo(ui.Point{X: x, Y: y - 135})
	tt.Release(ui.Point{X: x, Y: y - 135})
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
				width := ui.NewSignal(float32(450))
				initial := calDay(2026, 11, 12)
				value := ui.NewSignal(initial)
				tt := testkit.New(t, func() {
					ui.Row().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
						calendar.DateReel(nil, value, calendar.DateReelOptions{
							Label:        prop.Str("Reel"),
							Clock:        calendar.DateReelClock12,
							Layout:       tc.layout,
							Today:        constTime(initial),
							ConfirmLabel: prop.Str("Schedule"),
							ShowCancel:   true,
							Presets:      constReelPresets([]calendar.DateReelPreset{{Label: "This afternoon", Time: initial.Add(14 * time.Hour)}}),
						})
					})
				}, testkit.WithSize(980, 600), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				width.Set(200)
				tt.Frame()
				tt.Frame()
				root, ok := tt.AccessByRole(ui.RoleGroup, "Reel")
				if !ok || root.Bounds.W > width.Peek()+0.5 || motionPending(tt.Tester) {
					t.Fatalf("narrow reel did not settle at 200 DIP: %+v", root)
				}
				check := func(role ui.AccessRole, label string) {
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
			value := ui.NewSignal(today)
			var state calendar.DateReelState
			unavailable := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				parent := ui.Column().
					Disabled(func() bool { return unavailable.Get() && cause == "disabled" }).
					Hidden(func() bool { return unavailable.Get() && cause == "route" })
				parent.Children(func() {
					card := calendar.DateReel(&state, value, calendar.DateReelOptions{Today: constTime(today)})
					if cause == "chained" {
						card.Disabled(unavailable)
					}
				})
				if cause == "late parent" {
					parent.Disabled(unavailable)
				}
			}, testkit.WithSize(620, 600), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			// A host value change moves the drum without focus/style animations.
			nextVal := today.AddDate(0, 0, 1)
			value.Set(nextVal)
			tt.Frame()
			if !motionPending(tt.Tester) {
				t.Fatal("reel had no pending spring")
			}
			unavailable.Set(true)
			if cause == "window" {
				tt.SetWindowHidden(true)
			}
			if cause == "inactive" {
				tt.SetWindowActive(false)
			}
			tt.Frame()
			tt.Frame()
			if motionPending(tt.Tester) {
				t.Fatal("unavailable reel retained animation work")
			}
			unavailable.Set(false)
			if cause == "window" {
				tt.SetWindowHidden(false)
			}
			if cause == "inactive" {
				tt.SetWindowActive(true)
			}
			tt.Frame()
			tt.Frame()
			if !state.Draft().Equal(nextVal) || motionPending(tt.Tester) {
				t.Fatalf("restored reel did not show its settled target: %v", state.Draft())
			}
		})
	}
}

func TestDateReelChineseLocaleVariants(t *testing.T) {
	today := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
	value := ui.NewSignal(reelMoment(2026, time.November, 20, 14, 30, time.UTC))
	for _, locale := range []string{"zh_CN", " ZH-HANS ", "zh"} {
		t.Run(strings.TrimSpace(locale), func(t *testing.T) {
			var state calendar.DateReelState
			tt := testkit.New(t, func() {
				calendar.DateReel(&state, value, calendar.DateReelOptions{
					Today: constTime(today),
				})
			}, testkit.WithSize(600, 520), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale(locale)
			tt.Frame()
			joined := strings.Join(tt.Texts(), "\n")
			if !strings.Contains(joined, " · ") {
				t.Fatalf("locale %q did not separate Chinese date and weekday with middle dot; got texts:\n%s", locale, joined)
			}
		})
	}
}

func TestDateReelLongDragSettlesWithZeroIdleFrames(t *testing.T) {
	today := reelMoment(2026, time.November, 12, 10, 0, time.UTC)
	value := ui.NewSignal(reelMoment(2026, time.November, 13, 9, 30, time.UTC))
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Today: constTime(today),
			Clock: calendar.DateReelClock24,
		})
	}, testkit.WithSize(560, 480), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	minRect, ok := tt.Find("Minute")
	if !ok {
		t.Fatal("missing Minute drum")
	}
	cx := minRect.X + minRect.W/2
	cy := minRect.Y + minRect.H/2
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	for step := 1; step <= 30; step++ {
		tt.MoveTo(ui.Point{X: cx, Y: cy - float32(step*6)})
		tt.Advance(16 * time.Millisecond)
	}
	tt.Release(ui.Point{X: cx, Y: cy - 180})
	tt.Advance(2 * time.Second)
	for range 4 {
		tt.Frame()
	}
	if motionPending(tt.Tester) {
		t.Fatal("reel still reported pending animation after long drag settled")
	}
	for range 3 {
		tt.Frame()
		if tt.FrameRequested() {
			t.Fatal("settled reel requested extra idle frames after long drag")
		}
	}
}
