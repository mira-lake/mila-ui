package calendar_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestDateReelCompositionOrdersBatchedKeys(t *testing.T) {
	initial := calDay(2026, 1, 31).Add(9 * time.Hour)
	value := initial
	var state calendar.DateReelState
	var confirmed []int
	var events []func()
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
			Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24, Today: initial,
			OnConfirm: func(moment time.Time) { confirmed = append(confirmed, moment.Hour()) },
		})
		for _, event := range events {
			c.WriteClipboardThen("", func(error) { event() })
		}
		events = nil
	}, 520, 540)
	tt.SetLocale("en")
	calClick(t, tt, "Hour")
	enter := func() { tt.Key(0, ui.KeyEnter) }
	down := func() { tt.Key(0, ui.KeyDown) }
	events = []func(){
		func() { tt.Compose("12", 2) }, enter, down,
		func() { tt.Type("12") }, enter, down, enter,
		func() { tt.Compose("1", 1) }, down, enter,
	}
	tt.Frame()
	if !slices.Equal(confirmed, []int{12, 13}) || value.Hour() != 13 || state.Draft() != value {
		t.Fatalf("batched keys: confirmed=%v value=%v draft=%v", confirmed, value, state.Draft())
	}
}

func TestDateReelConfirmChecksCompletedTree(t *testing.T) {
	for _, change := range []string{"state", "value", "late disable"} {
		t.Run(change, func(t *testing.T) {
			initial := calDay(2026, 1, 31)
			first, second := initial, initial
			var a, b calendar.DateReelState
			state, value := &a, &first
			confirmed, disabled := 0, false
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.DateReel(c.Key("schedule"), state, value, calendar.DateReelOptions{
					Layout: calendar.DateReelTime, Today: initial, OnConfirm: func(time.Time) { confirmed++ },
				}).Disabled(disabled)
			}, 520, 540)
			tt.SetLocale("en")
			calClick(t, tt, "Hour")
			tt.Key(0, ui.KeyDown)
			if a.Draft() == first {
				t.Fatal("hour did not advance before confirmation")
			}
			switch change {
			case "state":
				state = &b
			case "value":
				value = &second
			case "late disable":
				disabled = true
			}
			// Enter reaches the previous column before the host rebuilds.
			tt.Key(0, ui.KeyEnter)
			if confirmed != 0 || first != initial || second != initial {
				t.Fatalf("stale confirmation reached a binding: callbacks=%d values=%v/%v", confirmed, first, second)
			}
		})
	}
}

func TestDateReelPickerEscapeAfterDragHandoff(t *testing.T) {
	initial := calDay(2026, 1, 31).Add(10 * time.Hour)
	value, confirms := initial, 0
	var field calendar.DateReelFieldState
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DateReelPicker(c, &field, &value, calendar.DateReelPickerOptions{
			DateReelOptions: calendar.DateReelOptions{
				Label: "Schedule", Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24, Today: initial,
				ReduceMotion: true, OnConfirm: func(time.Time) { confirms++ },
			},
		})
	}, 640, 680)
	tt.SetLocale("en")
	clickDateField(t, tt, "Schedule")
	x, y := drumCenter(t, tt, "Hour")
	tt.Press(x, y)
	tt.Move(x, y-72)
	tt.Key(0, ui.KeyDown)
	if hour, _ := tt.AccessByRole(ui.RoleStepper, "Hour"); hour.Now != 13 {
		t.Fatalf("handoff hour=%g", hour.Now)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(x, y)
	if field.Open || value != initial || confirms != 0 || !tt.Focused("Schedule") {
		t.Fatalf("Escape: open=%t value=%v confirms=%d focus=%t", field.Open, value, confirms, tt.Focused("Schedule"))
	}
}

func TestDateReelPickerComposition(t *testing.T) {
	for _, end := range []string{"unmark", "commit", "refocus"} {
		t.Run(end, func(t *testing.T) {
			today := calDay(2026, 1, 31).Add(9 * time.Hour)
			var value time.Time
			var field calendar.DateReelFieldState
			var confirmed, changed int
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.DateReelPicker(c, &field, &value, calendar.DateReelPickerOptions{
					DateReelOptions: calendar.DateReelOptions{
						Label: "When", Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24,
						Today: today, ReduceMotion: true, OnConfirm: func(time.Time) { confirmed++ },
					},
					OnChange: func(time.Time) { changed++ },
				})
			}, 560, 640)
			tt.SetLocale("en")
			clickDateField(t, tt, "When")
			calClick(t, tt, "Hour")
			tt.Compose("12", 2)
			tt.Frame()
			for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyPageDown, ui.KeyPageUp, ui.KeyEnd, ui.KeyHome, ui.KeyRight, ui.KeyLeft, ui.KeyEnter} {
				tt.Key(0, key)
				if !field.Open || !tt.Focused("Hour") || field.Draft() != today || !value.IsZero() || confirmed != 0 || changed != 0 {
					t.Fatalf("key %v during composition: open=%t hour focused=%t draft=%v value=%v callbacks=%d/%d",
						key, field.Open, tt.Focused("Hour"), field.Draft(), value, confirmed, changed)
				}
			}
			want := today.Add(time.Hour)
			switch end {
			case "unmark":
				tt.Compose("", 0)
			case "commit":
				tt.Type("12")
				want = today.Add(4 * time.Hour)
			case "refocus":
				calClick(t, tt, "Minute")
				calClick(t, tt, "Hour")
			}
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if field.Open || value != want || confirmed != 1 || changed != 1 {
				t.Fatalf("after %s: open=%t value=%v want=%v callbacks=%d/%d", end, field.Open, value, want, confirmed, changed)
			}
		})
	}
}

func TestDateReelRebindingDuringDrag(t *testing.T) {
	for _, releaseOn := range []string{"original", "replacement"} {
		t.Run(releaseOn, func(t *testing.T) {
			initial := calDay(2026, 1, 30)
			values := [2]time.Time{initial, calDay(2026, 10, 5)}
			var states [2]calendar.DateReelState
			owner := 0
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.DateReel(c.Key("schedule"), &states[owner], &values[owner], calendar.DateReelOptions{
					Layout: calendar.DateReelCalendar, Clock: calendar.DateReelClock24, Today: initial, ReduceMotion: true,
				})
			}, 600, 540)
			tt.SetLocale("en")
			calClick(t, tt, "Day")
			tt.Key(0, ui.KeyEnd)
			origin := initial.AddDate(0, 0, 1)
			month, ok := tt.Find("Month")
			if !ok || states[0].Draft() != origin {
				t.Fatalf("missing month or January 31 draft: %v", states[0].Draft())
			}
			x, y := month.X+month.W/2, month.Y+month.H/2
			tt.Press(x, y)
			tt.Move(x, y-42)
			if got := states[0].Draft(); got.Month() != time.February || got.Day() != 28 {
				t.Fatalf("drag did not preview the clamped day: %v", got)
			}
			owner = 1
			tt.Frame()
			if got := states[0].Draft(); got != origin {
				t.Errorf("replaced state still holds the preview: %v", got)
			}
			tt.Move(x, y-84)
			if got := states[1].Draft(); got != values[1] {
				t.Fatalf("held pointer moved the replacement draft: %v", got)
			}
			if releaseOn == "original" {
				owner = 0
				tt.Frame()
			}
			tt.Release(x, y-84)
			owner = 0
			tt.Frame()
			if states[0].Draft() != origin || states[1].Draft() != values[1] || values[0] != initial {
				t.Fatalf("retired gesture affected a binding: drafts=%v/%v values=%v", states[0].Draft(), states[1].Draft(), values)
			}
			calClick(t, tt, "Day")
			tt.Key(0, ui.KeyUp)
			if got := states[0].Draft(); got != initial {
				t.Fatalf("day drum stepped from the retired target: %v", got)
			}
			tt.ClickAt(x, y+42)
			if got := states[0].Draft(); got.Month() != time.February {
				t.Fatalf("new month press did not take effect: %v", got)
			}
		})
	}
}

func TestDateReelDragReleasedBeforeBuild(t *testing.T) {
	value := calDay(2026, 1, 31).Add(9 * time.Hour)
	var state calendar.DateReelState
	var events []func()
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
			Clock: calendar.DateReelClock24, Today: value, ReduceMotion: true,
		})
		for _, event := range events {
			c.WriteClipboardThen("", func(error) { event() })
		}
		events = nil
	}, 560, 540)
	tt.SetLocale("en")
	hour, ok := tt.Find("Hour")
	if !ok {
		t.Fatal("missing hour drum")
	}
	x, y := hour.X+hour.W/2, hour.Y+hour.H/2
	for _, start := range []float32{y + 84, y} {
		want := state.Draft().Add(2 * time.Hour)
		events = []func(){
			func() { tt.Press(x, start) },
			func() { tt.Move(x, start-84) },
			func() { tt.Release(x, start-84) },
		}
		tt.Frame()
		if got := state.Draft(); got != want {
			t.Fatalf("drag released at y=%v: draft=%v, want %v", start-84, got, want)
		}
	}
}

func TestDateReelTapDuringSpringPreservesDraft(t *testing.T) {
	today := calDay(2026, 1, 31)
	value := today.Add(9 * time.Hour)
	var state calendar.DateReelState
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
			Today: today, Clock: calendar.DateReelClock24,
		})
	}, 520, 540)
	tt.SetLocale("en")
	value = today.Add(15 * time.Hour)
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("expected the hour drum to be moving toward the new value")
	}
	hour, ok := tt.Find("Hour")
	if !ok {
		t.Fatal("missing hour drum")
	}
	x, y := hour.X+hour.W/2, hour.Y+hour.H/2
	tt.Press(x, y)
	tt.Move(x, y-2)
	tt.Release(x, y-2)
	if got := state.Draft(); got != value {
		t.Fatalf("small pointer movement changed the moving drum: draft=%v, want %v", got, value)
	}
}

func TestDateReelPickerWithLocalState(t *testing.T) {
	value := calDay(2026, 1, 31).Add(9 * time.Hour)
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DateReelPicker(c.Key("picker"), nil, &value, calendar.DateReelPickerOptions{
			DateReelOptions: calendar.DateReelOptions{Label: "When", Layout: calendar.DateReelTime, Today: value},
		})
	}, 540, 620)
	tt.SetLocale("en")
	for _, hour := range []int{10, 11} {
		clickDateField(t, tt, "When")
		calClick(t, tt, "Hour")
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		if _, open := tt.Find("Hour"); open || value.Hour() != hour {
			t.Fatalf("local picker after Enter: open=%t value=%v", open, value)
		}
	}
}

func TestDateReelAnnouncesNavigationAfterConfirm(t *testing.T) {
	value := calDay(2026, 1, 31).Add(9 * time.Hour)
	var state calendar.DateReelState
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DateReel(c, &state, &value, calendar.DateReelOptions{Layout: calendar.DateReelTime, Today: value})
	}, 520, 540)
	tt.SetLocale("en")
	calClick(t, tt, "Hour")
	tt.Announcements()
	tt.Key(0, ui.KeyDown)
	tt.Advance(time.Second)
	first := tt.Announcements()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	confirmed := tt.Announcements()
	tt.Key(0, ui.KeyUp)
	tt.Advance(time.Second)
	back := tt.Announcements()
	if len(first) != 1 || len(confirmed) != 1 || !slices.Equal(back, first) {
		t.Fatalf("announcements before and after confirming: first=%q confirmed=%q back=%q", first, confirmed, back)
	}
}

func TestDateReelDiscreteWheelAndPreciseTrackpad(t *testing.T) {
	initial := calDay(2026, 11, 12).Add(10 * time.Hour)
	value := initial
	var state calendar.DateReelState
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
			Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24,
			Today: initial, MinuteStep: 5, ReduceMotion: true,
		})
	}, 520, 540)
	tt.SetLocale("en")
	hour, ok := tt.Find("Hour")
	if !ok {
		t.Fatal("missing Hour drum")
	}
	hx, hy := hour.X+hour.W/2, hour.Y+hour.H/2

	// 1. Discrete mouse wheel (!Precise): every single notch advances or retreats by exactly 1 item,
	// regardless of whether the host sends 40, 100, or 120 DIP per detent.
	for _, tc := range []struct {
		dy       float32
		wantHour int
	}{
		{100, 11},
		{120, 12},
		{40, 13},
		{-100, 12},
		{-120, 11},
		{-40, 10},
	} {
		tt.Wheel(hx, hy, 0, tc.dy)
		if got := state.Draft().Hour(); got != tc.wantHour {
			t.Fatalf("discrete wheel dy=%v: hour=%d, want %d", tc.dy, got, tc.wantHour)
		}
	}

	// Three consecutive discrete browser notches step exactly 3 items.
	for range 3 {
		tt.Wheel(hx, hy, 0, 120)
	}
	if got := state.Draft().Hour(); got != 13 {
		t.Fatalf("three discrete notches: hour=%d, want 13", got)
	}

	// 2. Precise trackpad continuous scroll (Precise): accumulates small deltas smoothly
	// until crossing the row threshold (rowH * 0.62) and resets on reversal or pause.
	minRect, ok := tt.Find("Minute")
	if !ok {
		t.Fatal("missing Minute drum")
	}
	mx, my := minRect.X+minRect.W/2, minRect.Y+minRect.H/2
	tt.Scroll(mx, my, 0, 10)
	if got := state.Draft().Minute(); got != 0 {
		t.Fatalf("small precise delta stepped prematurely: minute=%d", got)
	}
	tt.Advance(40 * time.Millisecond)
	tt.Scroll(mx, my, 0, 10)
	if got := state.Draft().Minute(); got != 0 {
		t.Fatalf("sub-threshold accumulated precise deltas stepped prematurely: minute=%d", got)
	}
	tt.Advance(40 * time.Millisecond)
	tt.Scroll(mx, my, 0, 10) // cumulative 30 > threshold (~27) -> +1 step (:05)
	if got := state.Draft().Minute(); got != 5 {
		t.Fatalf("accumulated precise scroll did not step once: minute=%d, want 5", got)
	}

	// Pause > 260ms clears residual accumulator; direction reversal clears partial positive delta cleanly.
	tt.Advance(300 * time.Millisecond)
	tt.Scroll(mx, my, 0, 12)
	if got := state.Draft().Minute(); got != 5 {
		t.Fatalf("sub-threshold positive delta stepped unexpectedly: minute=%d", got)
	}
	tt.Advance(40 * time.Millisecond)
	tt.Scroll(mx, my, 0, -10)
	if got := state.Draft().Minute(); got != 5 {
		t.Fatalf("reversed small precise delta stepped unexpectedly: minute=%d", got)
	}
	tt.Advance(40 * time.Millisecond)
	tt.Scroll(mx, my, 0, -15) // cumulative -25 crosses threshold -> steps back to :00
	if got := state.Draft().Minute(); got != 0 {
		t.Fatalf("continued reversed precise scroll did not step back: minute=%d, want 0", got)
	}

	// Multi-row continuous trackpad swipe steps proportionally.
	tt.Advance(300 * time.Millisecond)
	tt.Scroll(mx, my, 0, 90)
	if got := state.Draft().Minute(); got < 10 {
		t.Fatalf("continuous multi-row precise swipe did not advance proportionally: minute=%d", got)
	}
}

func TestDateReelIgnoresNonFiniteWheelAndScroll(t *testing.T) {
	initial := calDay(2026, 11, 12).Add(10 * time.Hour)
	value := initial
	var state calendar.DateReelState
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
			Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24,
			Today: initial, MinuteStep: 5, ReduceMotion: true,
		})
	}, 520, 540)
	tt.SetLocale("en")
	hour, ok := tt.Find("Hour")
	if !ok {
		t.Fatal("missing Hour drum")
	}
	hx, hy := hour.X+hour.W/2, hour.Y+hour.H/2

	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))
	nanVal := float32(math.NaN())
	for _, dy := range []float32{posInf, negInf, nanVal} {
		tt.Wheel(hx, hy, 0, dy)
		tt.Scroll(hx, hy, 0, dy)
		if got := state.Draft(); got != initial {
			t.Fatalf("non-finite dy=%v mutated draft to %v, want %v", dy, got, initial)
		}
	}

	// Normal wheel and precise scroll continue working without accumulator corruption.
	tt.Wheel(hx, hy, 0, 120)
	if got := state.Draft().Hour(); got != 11 {
		t.Fatalf("discrete wheel after +/-Inf gave hour=%d, want 11", got)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Scroll(hx, hy, 0, 40)
	if got := state.Draft().Hour(); got != 12 {
		t.Fatalf("precise scroll after +/-Inf gave hour=%d, want 12", got)
	}
}

func TestDateReelInputTakesDraggedDraft(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*ui.Tester, float32, float32)
		hour int
	}{
		{"wheel", func(tt *ui.Tester, x, y float32) { tt.Wheel(x, y, 0, 120) }, 13},
		{"precise wheel", func(tt *ui.Tester, x, y float32) { tt.Scroll(x, y, 0, 25) }, 13},
		{"arrow", func(tt *ui.Tester, _, _ float32) { tt.Key(0, ui.KeyUp) }, 11},
		{"home", func(tt *ui.Tester, _, _ float32) { tt.Key(0, ui.KeyHome) }, 0},
		{"end", func(tt *ui.Tester, _, _ float32) { tt.Key(0, ui.KeyEnd) }, 23},
		{"type", func(tt *ui.Tester, _, _ float32) { tt.Type("18") }, 18},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := calDay(2026, 1, 31).Add(10 * time.Hour)
			value, confirms := initial, 0
			var state calendar.DateReelState
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
					Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24, Today: initial, ReduceMotion: true,
					OnConfirm: func(time.Time) { confirms++ },
				})
			}, 520, 540)
			tt.SetLocale("en")
			x, y := drumCenter(t, tt, "Hour")
			tt.Press(x, y)
			tt.Move(x, y-72)
			if got := state.Draft().Hour(); got != 12 {
				t.Fatalf("drag preview hour=%d", got)
			}
			tc.edit(tt, x, y-72)
			tt.Move(x, y)
			tt.Release(x, y)
			if state.Draft().Hour() != tc.hour || value != initial || confirms != 0 {
				t.Fatalf("after release: draft=%v value=%v confirms=%d", state.Draft(), value, confirms)
			}
			tt.Key(0, ui.KeyEnter)
			if value.Hour() != tc.hour || confirms != 1 {
				t.Fatalf("Enter: value=%v confirms=%d", value, confirms)
			}
		})
	}
}

func drumCenter(t *testing.T, tt *ui.Tester, label string) (float32, float32) {
	t.Helper()
	col, ok := tt.AccessByRole(ui.RoleStepper, label)
	if !ok {
		t.Fatalf("missing reel column %q", label)
	}
	return col.Bounds.X + col.Bounds.W/2, col.Bounds.Y + col.Bounds.H/2
}

func TestDateReelIneffectiveInputPreservesDragRollback(t *testing.T) {
	for _, edit := range []string{"small wheel", "same hour", "unmatched text"} {
		t.Run(edit, func(t *testing.T) {
			value := calDay(2026, 1, 31).Add(10 * time.Hour)
			var state calendar.DateReelState
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
					Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24, Today: value, ReduceMotion: true,
				})
			}, 520, 540)
			tt.SetLocale("en")
			x, y := drumCenter(t, tt, "Hour")
			tt.Press(x, y)
			tt.Move(x, y-72)
			switch edit {
			case "small wheel":
				tt.Scroll(x, y-72, 0, 12)
			case "same hour":
				tt.Type("12")
			case "unmatched text":
				tt.Type("z")
			}
			if state.Draft().Hour() != 12 {
				t.Fatalf("preview changed after %s: %v", edit, state.Draft())
			}
			tt.SetFocused(false)
			if state.Draft() != value {
				t.Fatalf("focus loss kept the uncommitted drag: %v", state.Draft())
			}
		})
	}
}

func TestDateReelDragHandoffWithDateConstraints(t *testing.T) {
	for _, tc := range []struct {
		name, column, nextColumn string
		from, preview, target    time.Time
	}{
		{"clamped month", "Month", "Month", calDay(2026, 1, 31), calDay(2026, 2, 28), calDay(2026, 3, 28)},
		{"other column", "Month", "Day", calDay(2026, 1, 31), calDay(2026, 2, 28), calDay(2026, 2, 27)},
		{"blocked days", "Day", "Day", calDay(2026, 1, 9), calDay(2026, 1, 10), calDay(2026, 1, 13)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := tc.from
			var state calendar.DateReelState
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
					Layout: calendar.DateReelCalendar, Today: value, Clock: calendar.DateReelClock24, ReduceMotion: true,
					Constraints: calendar.DateConstraints{DisabledDate: func(d time.Time) bool { return d.Day() == 11 || d.Day() == 12 }},
				})
			}, 600, 540)
			tt.SetLocale("en")
			x, y := drumCenter(t, tt, tc.column)
			tt.Press(x, y)
			tt.Move(x, y-42)
			if !state.Draft().Equal(tc.preview) {
				t.Fatalf("drag preview=%v, want %v", state.Draft(), tc.preview)
			}
			if tc.column == tc.nextColumn {
				tt.Key(0, ui.KeyDown)
			} else {
				x2, y2 := drumCenter(t, tt, tc.nextColumn)
				tt.Wheel(x2, y2-42, 0, -120)
			}
			tt.Release(x, y)
			if !state.Draft().Equal(tc.target) || value != tc.from {
				t.Fatalf("released draft=%v value=%v, want draft %v", state.Draft(), value, tc.target)
			}
		})
	}
}
