package calendar_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDateReelCompositionOrdersBatchedKeys(t *testing.T) {
	initial := calDay(2026, 1, 31).Add(9 * time.Hour)
	value := ui.NewSignal(initial)
	var state calendar.DateReelState
	var confirmed []int
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Layout:    calendar.DateReelTime,
			Clock:     calendar.DateReelClock24,
			Today:     constTime(initial),
			OnConfirm: func(moment time.Time) { confirmed = append(confirmed, moment.Hour()) },
		})
	}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "Hour")
	tt.Compose("12", 2)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyDown)
	tt.Type("12")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Compose("1", 1)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !slices.Equal(confirmed, []int{12, 13}) || value.Peek().Hour() != 13 || state.Draft() != value.Peek() {
		t.Fatalf("batched keys: confirmed=%v value=%v draft=%v", confirmed, value.Peek(), state.Draft())
	}
}

func TestDateReelConfirmChecksCompletedTree(t *testing.T) {
	for _, change := range []string{"state", "value", "late disable", "late disable zero-frame"} {
		t.Run(change, func(t *testing.T) {
			initial := calDay(2026, 1, 31)
			first := ui.NewSignal(initial)
			second := ui.NewSignal(initial)
			var a, b calendar.DateReelState
			stateSig := ui.NewSignal(&a)
			valueSig := ui.NewSignal(first)
			disabledSig := ui.NewSignal(false)
			confirmed := 0
			tt := testkit.New(t, func() {
				ui.DynamicOn(func() int {
					k := 0
					if stateSig.Get() == &b {
						k |= 1
					}
					if valueSig.Get() == second {
						k |= 2
					}
					return k
				}, func(_ int) {
					calendar.DateReel(stateSig.Peek(), valueSig.Peek(), calendar.DateReelOptions{
						Layout:    calendar.DateReelTime,
						Today:     constTime(initial),
						OnConfirm: func(time.Time) { confirmed++ },
					}).Disabled(disabledSig)
				})
			}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			calClick(t, tt.Tester, "Hour")
			tt.Key(0, ui.KeyDown)
			if a.Draft() == first.Peek() {
				t.Fatal("hour did not advance before confirmation")
			}
			switch change {
			case "state":
				stateSig.Set(&b)
				tt.Frame()
			case "value":
				valueSig.Set(second)
				tt.Frame()
			case "late disable":
				disabledSig.Set(true)
				tt.Frame()
				tt.Frame()
			case "late disable zero-frame":
				disabledSig.Set(true)
			}
			tt.Key(0, ui.KeyEnter)
			if first.Peek() != initial || second.Peek() != initial {
				t.Fatalf("stale edited draft reached a binding: callbacks=%d values=%v/%v", confirmed, first.Peek(), second.Peek())
			}
			if (change == "late disable" || change == "late disable zero-frame") && confirmed != 0 {
				t.Fatalf("disabled confirmation fired: callbacks=%d", confirmed)
			}
			if change == "value" && a.Draft() != initial {
				t.Fatalf("value swap did not re-seed draft: got %v want %v", a.Draft(), initial)
			}
			if change == "state" && b.Draft() != initial {
				t.Fatalf("state swap leaked old draft into replacement: got %v want %v", b.Draft(), initial)
			}
		})
	}
}

func TestDateReelPickerEscapeAfterDragHandoff(t *testing.T) {
	initial := calDay(2026, 1, 31).Add(10 * time.Hour)
	value := ui.NewSignal(initial)
	confirms := 0
	var field calendar.DateReelFieldState
	tt := testkit.New(t, func() {
		calendar.DateReelPicker(&field, value, calendar.DateReelPickerOptions{
			DateReelOptions: calendar.DateReelOptions{
				Label:     prop.Str("Schedule"),
				Layout:    calendar.DateReelTime,
				Clock:     calendar.DateReelClock24,
				Today:     constTime(initial),
				OnConfirm: func(time.Time) { confirms++ },
			},
		})
	}, testkit.WithSize(640, 680), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	clickDateField(t, tt.Tester, "Schedule")
	pt := drumCenter(t, tt.Tester, "Hour")
	tt.Press(pt, 0)
	tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 72})
	tt.Key(0, ui.KeyDown)
	if hour, _ := tt.AccessByRole(ui.RoleStepper, "Hour"); hour.Now != 13 {
		t.Fatalf("handoff hour=%g", hour.Now)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(pt)
	if field.Open() || value.Peek() != initial || confirms != 0 || !tt.Focused("Schedule") {
		t.Fatalf("Escape: open=%t value=%v confirms=%d focus=%t", field.Open(), value.Peek(), confirms, tt.Focused("Schedule"))
	}
}

func TestDateReelPickerComposition(t *testing.T) {
	for _, end := range []string{"unmark", "commit", "refocus"} {
		t.Run(end, func(t *testing.T) {
			today := calDay(2026, 1, 31).Add(9 * time.Hour)
			value := ui.NewSignal(time.Time{})
			var field calendar.DateReelFieldState
			var confirmed, changed int
			tt := testkit.New(t, func() {
				calendar.DateReelPicker(&field, value, calendar.DateReelPickerOptions{
					DateReelOptions: calendar.DateReelOptions{
						Label:     prop.Str("When"),
						Layout:    calendar.DateReelTime,
						Clock:     calendar.DateReelClock24,
						Today:     constTime(today),
						OnConfirm: func(time.Time) { confirmed++ },
					},
					OnChange: func(time.Time) { changed++ },
				})
			}, testkit.WithSize(560, 640), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			clickDateField(t, tt.Tester, "When")
			calClick(t, tt.Tester, "Hour")
			tt.Compose("12", 2)
			tt.Frame()
			for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyPageDown, ui.KeyPageUp, ui.KeyEnd, ui.KeyHome, ui.KeyRight, ui.KeyLeft, ui.KeyEnter} {
				tt.Key(0, key)
				if !field.Open() || !tt.Focused("Hour") || field.Draft() != today || !value.Peek().IsZero() || confirmed != 0 || changed != 0 {
					t.Fatalf("key %v during composition: open=%t hour focused=%t draft=%v value=%v callbacks=%d/%d",
						key, field.Open(), tt.Focused("Hour"), field.Draft(), value.Peek(), confirmed, changed)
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
				calClick(t, tt.Tester, "Minute")
				calClick(t, tt.Tester, "Hour")
			}
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if field.Open() || value.Peek() != want || confirmed != 1 || changed != 1 {
				t.Fatalf("after %s: open=%t value=%v want=%v callbacks=%d/%d", end, field.Open(), value.Peek(), want, confirmed, changed)
			}
		})
	}
}

func TestDateReelRebindingDuringDrag(t *testing.T) {
	for _, releaseOn := range []string{"original", "replacement"} {
		t.Run(releaseOn, func(t *testing.T) {
			initial := calDay(2026, 1, 30)
			values := [2]*ui.Signal[time.Time]{
				ui.NewSignal(initial),
				ui.NewSignal(calDay(2026, 10, 5)),
			}
			var states [2]calendar.DateReelState
			owner := ui.NewSignal(0)
			tt := testkit.New(t, func() {
				ui.DynamicOn(owner.Get, func(idx int) {
					calendar.DateReel(&states[idx], values[idx], calendar.DateReelOptions{
						Layout: calendar.DateReelCalendar,
						Clock:  calendar.DateReelClock24,
						Today:  constTime(initial),
					})
				})
			}, testkit.WithSize(600, 540), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			calClick(t, tt.Tester, "Day")
			tt.Key(0, ui.KeyEnd)
			origin := initial.AddDate(0, 0, 1)
			month, ok := tt.Find("Month")
			if !ok || states[0].Draft() != origin {
				t.Fatalf("missing month or January 31 draft: %v", states[0].Draft())
			}
			pt := ui.Point{X: month.X + month.W/2, Y: month.Y + month.H/2}
			tt.Press(pt, 0)
			tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 42})
			if got := states[0].Draft(); got.Month() != time.February || got.Day() != 28 {
				t.Fatalf("drag did not preview the clamped day: %v", got)
			}
			owner.Set(1)
			tt.Frame()
			if got := states[0].Draft(); got != origin {
				t.Errorf("replaced state still holds the preview: %v", got)
			}
			tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 84})
			if got := states[1].Draft(); got != values[1].Peek() {
				t.Fatalf("held pointer moved the replacement draft: %v", got)
			}
			if releaseOn == "original" {
				owner.Set(0)
				tt.Frame()
			}
			tt.Release(ui.Point{X: pt.X, Y: pt.Y - 84})
			owner.Set(0)
			tt.Frame()
			if states[0].Draft() != origin || states[1].Draft() != values[1].Peek() || values[0].Peek() != initial {
				t.Fatalf("retired gesture affected a binding: drafts=%v/%v values=%v/%v", states[0].Draft(), states[1].Draft(), values[0].Peek(), values[1].Peek())
			}
			calClick(t, tt.Tester, "Day")
			tt.Key(0, ui.KeyUp)
			if got := states[0].Draft(); got != initial {
				t.Fatalf("day drum stepped from the retired target: %v", got)
			}
			tt.ClickAt(ui.Point{X: pt.X, Y: pt.Y + 42})
			if got := states[0].Draft(); got.Month() != time.February {
				t.Fatalf("new month press did not take effect: %v", got)
			}
		})
	}
}

func TestDateReelDragReleasedBeforeBuild(t *testing.T) {
	initial := calDay(2026, 1, 31).Add(9 * time.Hour)
	value := ui.NewSignal(initial)
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Clock: calendar.DateReelClock24,
			Today: constTime(initial),
		})
	}, testkit.WithSize(560, 540), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	hour, ok := tt.Find("Hour")
	if !ok {
		t.Fatal("missing hour drum")
	}
	x, y := hour.X+hour.W/2, hour.Y+hour.H/2
	for _, start := range []float32{y + 84, y} {
		want := state.Draft().Add(2 * time.Hour)
		tt.Press(ui.Point{X: x, Y: start}, 0)
		tt.MoveTo(ui.Point{X: x, Y: start - 84})
		tt.Release(ui.Point{X: x, Y: start - 84})
		tt.Frame()
		if got := state.Draft(); got != want {
			t.Fatalf("drag released at y=%v: draft=%v, want %v", start-84, got, want)
		}
	}
}

func TestDateReelTapDuringSpringPreservesDraft(t *testing.T) {
	today := calDay(2026, 1, 31)
	value := ui.NewSignal(today.Add(9 * time.Hour))
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Today: constTime(today),
			Clock: calendar.DateReelClock24,
		})
	}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	nextVal := today.Add(15 * time.Hour)
	value.Set(nextVal)
	tt.Frame()
	if !tt.MotionPending() {
		t.Fatal("expected the hour drum to be moving toward the new value")
	}
	hour, ok := tt.Find("Hour")
	if !ok {
		t.Fatal("missing hour drum")
	}
	pt := ui.Point{X: hour.X + hour.W/2, Y: hour.Y + hour.H/2}
	tt.Press(pt, 0)
	tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 2})
	tt.Release(ui.Point{X: pt.X, Y: pt.Y - 2})
	if got := state.Draft(); got != nextVal {
		t.Fatalf("small pointer movement changed the moving drum: draft=%v, want %v", got, nextVal)
	}
}

func TestDateReelPressWhileAnimatingWaitThenSmallDragKeepsSettledValue(t *testing.T) {
	today := calDay(2026, 1, 31)
	value := ui.NewSignal(today.Add(9 * time.Hour))
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Today: constTime(today),
			Clock: calendar.DateReelClock24,
		})
	}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(false))
	tt.SetLocale("en")
	tt.Frame()

	nextVal := today.Add(15 * time.Hour)
	value.Set(nextVal)
	tt.Frame()
	if !tt.MotionPending() {
		t.Fatal("expected the hour drum to be moving toward 15:00")
	}

	hour := tt.MustAccessByRole(ui.RoleStepper, "Hour")
	pt := hour.Bounds.Center()
	// Press while the wheel is still near 09:00, then hold until it settles at 15:00.
	tt.Press(pt, 0)
	tt.Advance(time.Second)
	tt.Frame()
	// Drag slightly past the 2.5 DIP threshold (4 DIP << half row), pause to clear velocity, then release.
	tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 4})
	tt.Frame()
	if got := state.Draft(); !got.Equal(nextVal) {
		t.Fatalf("small drag after spring settled jumped preview to %v, want %v", got, nextVal)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Release(ui.Point{X: pt.X, Y: pt.Y - 4})
	tt.Frame()
	if got := state.Draft(); !got.Equal(nextVal) {
		t.Fatalf("small drag release after spring settled landed on %v, want %v", got, nextVal)
	}
}

func TestDateReelPickerWithLocalState(t *testing.T) {
	initial := calDay(2026, 1, 31).Add(9 * time.Hour)
	value := ui.NewSignal(initial)
	tt := testkit.New(t, func() {
		calendar.DateReelPicker(nil, value, calendar.DateReelPickerOptions{
			DateReelOptions: calendar.DateReelOptions{
				Label:  prop.Str("When"),
				Layout: calendar.DateReelTime,
				Today:  constTime(initial),
			},
		})
	}, testkit.WithSize(540, 620), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	for _, hour := range []int{10, 11} {
		clickDateField(t, tt.Tester, "When")
		calClick(t, tt.Tester, "Hour")
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		if _, open := tt.Find("Hour"); open || value.Peek().Hour() != hour {
			t.Fatalf("local picker after Enter: open=%t value=%v", open, value.Peek())
		}
	}
}

func TestDateReelAnnouncesNavigationAfterConfirm(t *testing.T) {
	initial := calDay(2026, 1, 31).Add(9 * time.Hour)
	value := ui.NewSignal(initial)
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Layout: calendar.DateReelTime,
			Today:  constTime(initial),
		})
	}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "Hour")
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
	value := ui.NewSignal(initial)
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Layout:     calendar.DateReelTime,
			Clock:      calendar.DateReelClock24,
			Today:      constTime(initial),
			MinuteStep: 5,
		})
	}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	hour, ok := tt.Find("Hour")
	if !ok {
		t.Fatal("missing Hour drum")
	}
	hpt := ui.Point{X: hour.X + hour.W/2, Y: hour.Y + hour.H/2}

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
		tt.Wheel(hpt, 0, tc.dy, false, 0)
		if got := state.Draft().Hour(); got != tc.wantHour {
			t.Fatalf("discrete wheel dy=%v: hour=%d, want %d", tc.dy, got, tc.wantHour)
		}
	}

	// Three consecutive discrete browser notches step exactly 3 items.
	for range 3 {
		tt.Wheel(hpt, 0, 120, false, 0)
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
	mpt := ui.Point{X: minRect.X + minRect.W/2, Y: minRect.Y + minRect.H/2}
	tt.Scroll(mpt, 0, 10)
	if got := state.Draft().Minute(); got != 0 {
		t.Fatalf("small precise delta stepped prematurely: minute=%d", got)
	}
	tt.Advance(40 * time.Millisecond)
	tt.Scroll(mpt, 0, 10)
	if got := state.Draft().Minute(); got != 0 {
		t.Fatalf("sub-threshold accumulated precise deltas stepped prematurely: minute=%d", got)
	}
	tt.Advance(40 * time.Millisecond)
	tt.Scroll(mpt, 0, 10) // cumulative 30 > threshold (~27) -> +1 step (:05)
	if got := state.Draft().Minute(); got != 5 {
		t.Fatalf("accumulated precise scroll did not step once: minute=%d, want 5", got)
	}

	// Pause > 260ms clears residual accumulator; direction reversal clears partial positive delta cleanly.
	tt.Advance(300 * time.Millisecond)
	tt.Scroll(mpt, 0, 12)
	if got := state.Draft().Minute(); got != 5 {
		t.Fatalf("sub-threshold positive delta stepped unexpectedly: minute=%d", got)
	}
	tt.Advance(40 * time.Millisecond)
	tt.Scroll(mpt, 0, -10)
	if got := state.Draft().Minute(); got != 5 {
		t.Fatalf("reversed small precise delta stepped unexpectedly: minute=%d", got)
	}
	tt.Advance(40 * time.Millisecond)
	tt.Scroll(mpt, 0, -15) // cumulative -25 crosses threshold -> steps back to :00
	if got := state.Draft().Minute(); got != 0 {
		t.Fatalf("continued reversed precise scroll did not step back: minute=%d, want 0", got)
	}

	// Multi-row continuous trackpad swipe steps proportionally.
	tt.Advance(300 * time.Millisecond)
	tt.Scroll(mpt, 0, 90)
	if got := state.Draft().Minute(); got < 10 {
		t.Fatalf("continuous multi-row precise swipe did not advance proportionally: minute=%d", got)
	}
}

func TestDateReelIgnoresNonFiniteWheelAndScroll(t *testing.T) {
	initial := calDay(2026, 11, 12).Add(10 * time.Hour)
	value := ui.NewSignal(initial)
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Layout:     calendar.DateReelTime,
			Clock:      calendar.DateReelClock24,
			Today:      constTime(initial),
			MinuteStep: 5,
		})
	}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	hour, ok := tt.Find("Hour")
	if !ok {
		t.Fatal("missing Hour drum")
	}
	hpt := ui.Point{X: hour.X + hour.W/2, Y: hour.Y + hour.H/2}

	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))
	nanVal := float32(math.NaN())
	for _, dy := range []float32{posInf, negInf, nanVal} {
		tt.Wheel(hpt, 0, dy, false, 0)
		tt.Scroll(hpt, 0, dy)
		if got := state.Draft(); got != initial {
			t.Fatalf("non-finite dy=%v mutated draft to %v, want %v", dy, got, initial)
		}
	}

	// Normal wheel and precise scroll continue working without accumulator corruption.
	tt.Wheel(hpt, 0, 120, false, 0)
	if got := state.Draft().Hour(); got != 11 {
		t.Fatalf("discrete wheel after +/-Inf gave hour=%d, want 11", got)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Scroll(hpt, 0, 40)
	if got := state.Draft().Hour(); got != 12 {
		t.Fatalf("precise scroll after +/-Inf gave hour=%d, want 12", got)
	}
}

func TestDateReelInputTakesDraggedDraft(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*ui.Tester, ui.Point)
		hour int
	}{
		{"wheel", func(tt *ui.Tester, pt ui.Point) { tt.Wheel(pt, 0, 120, false, 0) }, 13},
		{"precise wheel", func(tt *ui.Tester, pt ui.Point) { tt.Scroll(pt, 0, 25) }, 13},
		{"arrow", func(tt *ui.Tester, _ ui.Point) { tt.Key(0, ui.KeyUp) }, 11},
		{"home", func(tt *ui.Tester, _ ui.Point) { tt.Key(0, ui.KeyHome) }, 0},
		{"end", func(tt *ui.Tester, _ ui.Point) { tt.Key(0, ui.KeyEnd) }, 23},
		{"type", func(tt *ui.Tester, _ ui.Point) { tt.Type("18") }, 18},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := calDay(2026, 1, 31).Add(10 * time.Hour)
			value := ui.NewSignal(initial)
			confirms := 0
			var state calendar.DateReelState
			tt := testkit.New(t, func() {
				calendar.DateReel(&state, value, calendar.DateReelOptions{
					Layout:    calendar.DateReelTime,
					Clock:     calendar.DateReelClock24,
					Today:     constTime(initial),
					OnConfirm: func(time.Time) { confirms++ },
				})
			}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			pt := drumCenter(t, tt.Tester, "Hour")
			tt.Press(pt, 0)
			moved := ui.Point{X: pt.X, Y: pt.Y - 72}
			tt.MoveTo(moved)
			if got := state.Draft().Hour(); got != 12 {
				t.Fatalf("drag preview hour=%d", got)
			}
			tc.edit(tt.Tester, moved)
			tt.MoveTo(pt)
			tt.Release(pt)
			if state.Draft().Hour() != tc.hour || value.Peek() != initial || confirms != 0 {
				t.Fatalf("after release: draft=%v value=%v confirms=%d", state.Draft(), value.Peek(), confirms)
			}
			tt.Key(0, ui.KeyEnter)
			if value.Peek().Hour() != tc.hour || confirms != 1 {
				t.Fatalf("Enter: value=%v confirms=%d", value.Peek(), confirms)
			}
		})
	}
}

func drumCenter(t *testing.T, tt *ui.Tester, label string) ui.Point {
	t.Helper()
	col, ok := tt.AccessByRole(ui.RoleStepper, label)
	if !ok {
		t.Fatalf("missing reel column %q", label)
	}
	return ui.Point{X: col.Bounds.X + col.Bounds.W/2, Y: col.Bounds.Y + col.Bounds.H/2}
}

func TestDateReelIneffectiveInputPreservesDragRollback(t *testing.T) {
	for _, edit := range []string{"small wheel", "same hour", "unmatched text"} {
		t.Run(edit, func(t *testing.T) {
			initial := calDay(2026, 1, 31).Add(10 * time.Hour)
			value := ui.NewSignal(initial)
			var state calendar.DateReelState
			tt := testkit.New(t, func() {
				calendar.DateReel(&state, value, calendar.DateReelOptions{
					Layout: calendar.DateReelTime,
					Clock:  calendar.DateReelClock24,
					Today:  constTime(initial),
				})
			}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			pt := drumCenter(t, tt.Tester, "Hour")
			tt.Press(pt, 0)
			moved := ui.Point{X: pt.X, Y: pt.Y - 72}
			tt.MoveTo(moved)
			switch edit {
			case "small wheel":
				tt.Scroll(moved, 0, 12)
			case "same hour":
				tt.Type("12")
			case "unmatched text":
				tt.Type("z")
			}
			if state.Draft().Hour() != 12 {
				t.Fatalf("preview changed after %s: %v", edit, state.Draft())
			}
			tt.SetWindowActive(false)
			if state.Draft() != initial {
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
			value := ui.NewSignal(tc.from)
			var state calendar.DateReelState
			tt := testkit.New(t, func() {
				calendar.DateReel(&state, value, calendar.DateReelOptions{
					Layout:      calendar.DateReelCalendar,
					Today:       constTime(tc.from),
					Clock:       calendar.DateReelClock24,
					Constraints: constConstraints(calendar.DateConstraints{DisabledDate: func(d time.Time) bool { return d.Day() == 11 || d.Day() == 12 }}),
				})
			}, testkit.WithSize(600, 540), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			pt := drumCenter(t, tt.Tester, tc.column)
			tt.Press(pt, 0)
			tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 42})
			if !state.Draft().Equal(tc.preview) {
				t.Fatalf("drag preview=%v, want %v", state.Draft(), tc.preview)
			}
			if tc.column == tc.nextColumn {
				tt.Key(0, ui.KeyDown)
			} else {
				pt2 := drumCenter(t, tt.Tester, tc.nextColumn)
				tt.Wheel(ui.Point{X: pt2.X, Y: pt2.Y - 42}, 0, -120, false, 0)
			}
			tt.Release(pt)
			if !state.Draft().Equal(tc.target) || value.Peek() != tc.from {
				t.Fatalf("released draft=%v value=%v, want draft %v", state.Draft(), value.Peek(), tc.target)
			}
		})
	}
}
