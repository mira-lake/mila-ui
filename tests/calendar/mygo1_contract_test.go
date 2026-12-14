package calendar_test

import (
	"bytes"
	"image"
	"image/draw"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCalendarMyGo1NilAndConstantClosures(t *testing.T) {
	today := calDay(2026, time.November, 12)
	var typedNilTime *ui.Signal[time.Time]
	var typedNilRange *ui.Signal[calendar.DateRange]
	var typedNilCalVal *ui.Signal[calendar.CalendarValue]
	var typedNilCalState *calendar.State
	var typedNilFieldState *calendar.DateFieldState
	var typedNilReelState *calendar.DateReelState
	var typedNilReelField *calendar.DateReelFieldState

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			// Nil & typed-nil states/signals must never panic.
			calendar.Calendar(nil, nil, calendar.Options{})
			calendar.Calendar(typedNilCalState, typedNilCalVal, calendar.Options{
				Mode:        calendar.CalendarDay,
				Months:      1,
				Today:       constTime(today),
				ReadOnly:    prop.Flag(false),
				ShowToday:   true,
				Constraints: constConstraints(calendar.DateConstraints{}),
			})
			calendar.DatePicker(nil, nil, calendar.DatePickerOptions{})
			calendar.DatePicker(typedNilFieldState, typedNilTime, calendar.DatePickerOptions{
				Label:       prop.Str("Nil picker"),
				Placeholder: prop.Str("Pick"),
				Today:       constTime(today),
				Clearable:   true,
				Confirm:     true,
				ReadOnly:    prop.Flag(false),
			})
			calendar.DateRangePicker(nil, nil, calendar.DateRangePickerOptions{})
			calendar.DateRangePicker(typedNilFieldState, typedNilRange, calendar.DateRangePickerOptions{
				Label:       prop.Str("Nil range"),
				Placeholder: prop.Str("Range"),
				Today:       constTime(today),
				Months:      2,
				Clearable:   true,
				ReadOnly:    prop.Flag(false),
				Presets:     func() []calendar.DateRangePreset { return nil },
			})
			calendar.DateReel(typedNilReelState, typedNilTime, calendar.DateReelOptions{
				Title:        prop.Str("Constant reel"),
				Label:        prop.Str("Reel"),
				ConfirmLabel: prop.Str("OK"),
				CancelLabel:  prop.Str("Reset"),
				Layout:       calendar.DateReelTime,
				Clock:        calendar.DateReelClock24,
				MinuteStep:   5,
				Today:        constTime(today),
				ReadOnly:     prop.Flag(false),
				ShowCancel:   true,
				Presets:      func() []calendar.DateReelPreset { return nil },
			})
			calendar.DateReelPicker(typedNilReelField, typedNilTime, calendar.DateReelPickerOptions{
				DateReelOptions: calendar.DateReelOptions{
					Label: prop.Str("Constant reel picker"),
					Today: constTime(today),
				},
				Placeholder: prop.Str("When"),
				Clearable:   true,
			})

			// Mounted with real state + constant closures must also emit zero StaticEffects.
			var st calendar.State
			calVal := newCalValue(calendar.CalendarValue{})
			calendar.Calendar(&st, calVal, calendar.Options{
				Today:     constTime(today),
				ReadOnly:  prop.Flag(false),
				ShowToday: true,
			}).Label("Mounted const")
			var df calendar.DateFieldState
			sig := ui.NewSignal(today)
			calendar.DatePicker(&df, sig, calendar.DatePickerOptions{
				Label:     prop.Str("Mounted picker"),
				Today:     constTime(today),
				Confirm:   false,
				Clearable: true,
				ReadOnly:  prop.Flag(false),
			})
		})
	}, testkit.WithSize(640, 760), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.Frame()
	tt.AssertClean()
}

func TestCalendarMyGo1ThemeModesLiveSwitchAndDynamicThemed(t *testing.T) {
	today := calDay(2026, time.November, 12)
	val := ui.NewSignal(today)
	calVal := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: today, End: today.AddDate(0, 0, 2)}})
	var calState calendar.State
	var reelState calendar.DateReelState

	subTheme := ui.NewSignal(theme.Theme(false))
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12), s.Gap(16)).Children(func() {
			calendar.Calendar(&calState, calVal, calendar.Options{
				Today: constTime(today),
				Mode:  calendar.CalendarRange,
			})
			ui.Themed(subTheme).Children(func() {
				calendar.DateReel(&reelState, val, calendar.DateReelOptions{
					Label:  prop.Str("Scoped reel"),
					Layout: calendar.DateReelTime,
					Today:  constTime(today),
				})
			})
		})
	}, testkit.WithSize(800, 500), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	captureRect := func(r ui.Rect) []byte {
		t.Helper()
		b := image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
		out := image.NewRGBA(b)
		draw.Draw(out, b, tt.Image(), b.Min, draw.Src)
		return out.Pix
	}

	reelNode, ok := tt.AccessByRole(ui.RoleGroup, "Scoped reel")
	if !ok {
		t.Fatal("missing scoped reel")
	}
	lightScoped := captureRect(reelNode.Bounds)

	// Flipping dynamic ui.Themed(signal) updates subtree painted pixels even while root stays Light.
	subTheme.Set(theme.Theme(true))
	tt.Frame()
	tt.Frame()
	darkScoped := captureRect(reelNode.Bounds)
	if bytes.Equal(lightScoped, darkScoped) {
		t.Fatal("dynamic ui.Themed(signal) did not update DateReel paint tokens")
	}

	// Live root mode switching across Light -> Dark -> Pure-Black OLED -> HighContrast stays clean.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
		tt.SetMode(mode)
		tt.Frame()
	}
	tt.SetPreferences(ui.Preferences{HighContrast: true})
	tt.Frame()
	tt.AssertClean()
}

func TestDateReelMyGo1PurePaintBudgetAndMidFlightReduceMotion(t *testing.T) {
	today := calDay(2026, time.November, 12).Add(10 * time.Hour)
	value := ui.NewSignal(today)
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateReel(&state, value, calendar.DateReelOptions{
				Label:  prop.Str("Budget reel"),
				Layout: calendar.DateReelTime,
				Clock:  calendar.DateReelClock24,
				Today:  constTime(today),
			})
		})
	}, testkit.WithSize(520, 520), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	// Kick off a multi-slot spring by updating the bound value.
	nextVal := today.Add(6 * time.Hour)
	value.Set(nextVal)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("expected DateReel spring animation after value update")
	}

	// Steady animation frames must stay pure paint: zero element creation or layout work.
	tt.AssertBudget("steady reel spring", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
		Arranged: testkit.Zero,
	}, func() {
		tt.Advance(48 * time.Millisecond)
	})

	// Toggling ReduceMotion mid-flight snaps immediately with zero residual animation/timers.
	tt.SetReduceMotion(true)
	tt.Frame()
	if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("mid-flight ReduceMotion left motion work: anim=%t req=%t timers=%d",
			tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
	if !state.Draft().Equal(nextVal) {
		t.Fatalf("mid-flight ReduceMotion lost target: got %v, want %v", state.Draft(), nextVal)
	}
}

func TestDateReelMyGo1OffscreenHiddenAndInactiveZeroIdleFrames(t *testing.T) {
	for _, tc := range []string{"initially-offscreen", "hidden-ancestor", "inactive-window"} {
		t.Run(tc, func(t *testing.T) {
			today := calDay(2026, time.November, 12).Add(10 * time.Hour)
			value := ui.NewSignal(today)
			var state calendar.DateReelState

			tt := testkit.New(t, func() {
				switch tc {
				case "initially-offscreen":
					ui.ScrollView().Style(s.Size(400, 300)).Children(func() {
						ui.Column().Style(s.Gap(16)).Children(func() {
							ui.Box().Style(s.Size(360, 1400), s.NoShrink(true))
							calendar.DateReel(&state, value, calendar.DateReelOptions{
								Label:  prop.Str("Offscreen reel"),
								Layout: calendar.DateReelTime,
								Today:  constTime(today),
							})
						})
					})
				case "hidden-ancestor":
					ui.Column().Hidden(true).Children(func() {
						calendar.DateReel(&state, value, calendar.DateReelOptions{
							Label:  prop.Str("Hidden reel"),
							Layout: calendar.DateReelTime,
							Today:  constTime(today),
						})
					})
				default:
					calendar.DateReel(&state, value, calendar.DateReelOptions{
						Label:  prop.Str("Inactive reel"),
						Layout: calendar.DateReelTime,
						Today:  constTime(today),
					})
				}
			}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			if tc == "inactive-window" {
				tt.SetWindowActive(false)
			}
			tt.Frame()

			if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("%s idle startup work: anim=%t req=%t timers=%d", tc, tt.Animating(), tt.FrameRequested(), tt.Timers())
			}

			// Mutating value while offscreen/hidden/inactive must snap without starting frames or timers.
			value.Set(today.Add(5 * time.Hour))
			tt.Frame()
			if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("%s started motion while unavailable: anim=%t req=%t timers=%d", tc, tt.Animating(), tt.FrameRequested(), tt.Timers())
			}
		})
	}
}

func TestCalendarMyGo1NonClobberingSlotsAndCallerDisabledOwnership(t *testing.T) {
	today := calDay(2026, time.November, 12)
	dayVal := ui.NewSignal(today)
	reelVal := ui.NewSignal(today.Add(9 * time.Hour))
	calVal := newCalValue(calendar.CalendarValue{})
	var calState calendar.State
	var fieldState calendar.DateFieldState
	var reelState calendar.DateReelState

	calDis := ui.NewSignal(false)
	reelDis := ui.NewSignal(false)
	scopedRed := ui.NewSignal(false)
	drawCalls, drawOverCalls, hoverCalls := 0, 0, 0

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(12)).Children(func() {
			cal := calendar.Calendar(&calState, calVal, calendar.Options{
				Today: constTime(today),
			})
			cal.Label("Slot cal").
				Disabled(calDis).
				Draw(func(_ *ui.Painter, _ ui.Rect) { drawCalls++ }).
				DrawOver(func(_ *ui.Painter, _ ui.Rect) { drawOverCalls++ }).
				OnHover(func(_ bool) { hoverCalls++ })

			dp := calendar.DatePicker(&fieldState, dayVal, calendar.DatePickerOptions{
				Label: prop.Str("Slot picker"),
				Today: constTime(today),
			})
			dp.Draw(func(_ *ui.Painter, _ ui.Rect) { drawCalls++ })

			theme.WithReducedMotion(scopedRed, func() {
				reel := calendar.DateReel(&reelState, reelVal, calendar.DateReelOptions{
					Label:  prop.Str("Slot reel"),
					Layout: calendar.DateReelTime,
					Today:  constTime(today),
				})
				reel.Disabled(reelDis).
					Draw(func(_ *ui.Painter, _ ui.Rect) { drawCalls++ }).
					DrawOver(func(_ *ui.Painter, _ ui.Rect) { drawOverCalls++ })
			})
		})
	}, testkit.WithSize(640, 760), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	if drawCalls < 3 || drawOverCalls < 2 {
		t.Fatalf("caller Draw/DrawOver slots were clobbered: draw=%d drawOver=%d", drawCalls, drawOverCalls)
	}

	clickDateField(t, tt.Tester, "Slot picker")
	if !fieldState.Open() {
		t.Fatal("DatePicker did not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// DateReel animates when scoped reduced motion is false, and snaps immediately when scoped reduced motion turns true.
	reelVal.Set(today.Add(14 * time.Hour))
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("DateReel did not animate with scoped reduced motion false")
	}
	scopedRed.Set(true)
	tt.Frame()
	if tt.Animating() {
		t.Fatal("theme.WithReducedMotion(true) did not snap DateReel immediately")
	}
	scopedRed.Set(false)
	tt.Frame()
	reelVal.Set(today.Add(18 * time.Hour))
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("clearing theme.WithReducedMotion did not restore DateReel animations")
	}
	// System ReduceMotion preference overrides scoped false.
	tt.SetReduceMotion(true)
	tt.Frame()
	if tt.Animating() {
		t.Fatal("system ReduceMotion preference did not snap DateReel")
	}

	// Hovering calendar fires caller OnHover slot.
	calNode, ok := tt.AccessByRole(ui.RoleTable, "Slot cal")
	if !ok {
		t.Fatal("missing Slot cal")
	}
	tt.MoveTo(ui.Point{X: calNode.Bounds.X + 4, Y: calNode.Bounds.Y + 4})
	if hoverCalls == 0 {
		t.Fatal("caller OnHover on Calendar root was clobbered")
	}

	// Caller-owned Disabled on Calendar/DateReel roots propagates cleanly to interactive descendants.
	calDis.Set(true)
	reelDis.Set(true)
	tt.Frame()
	tt.Frame()
	dayCell, ok := tt.AccessByRole(ui.RoleButton, "November 12, 2026")
	if !ok || !dayCell.Disabled {
		t.Fatalf("caller-owned Disabled on Calendar root was not honored: %+v", dayCell)
	}
	hourDrum, ok := tt.AccessByRole(ui.RoleStepper, "Hour")
	if !ok || !hourDrum.Disabled {
		t.Fatalf("caller-owned Disabled on DateReel root was not honored: %+v", hourDrum)
	}
}

func TestCalendarMyGo1SubtreeRTLAndWindowRTL(t *testing.T) {
	today := calDay(2026, time.November, 12).Add(14 * time.Hour)
	val := ui.NewSignal(today)
	calVal := newCalValue(calendar.CalendarValue{})
	var calState calendar.State
	var reelState calendar.DateReelState

	tt := testkit.New(t, func() {
		ui.Column().Direction(ui.RightToLeft).Style(s.Padding(16), s.Gap(12)).Children(func() {
			calendar.Calendar(&calState, calVal, calendar.Options{Today: constTime(today)}).Label("RTL cal")
			calendar.DateReel(&reelState, val, calendar.DateReelOptions{
				Label:  prop.Str("RTL reel"),
				Layout: calendar.DateReelCalendar,
				Clock:  calendar.DateReelClock24,
				Today:  constTime(today),
			})
		})
	}, testkit.WithSize(640, 760), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Under subtree RTL, Left arrow in day grid moves forward (+1 day), Right moves backward (-1 day).
	if err := tt.Click("November 12, 2026"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("November 13, 2026") {
		t.Fatal("subtree RTL Left arrow did not move forward to November 13, 2026")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("November 12, 2026") {
		t.Fatal("subtree RTL Right arrow did not move back to November 12, 2026")
	}

	// Subtree RTL DateReel keeps all columns mounted and interactive.
	if err := tt.Click("Hour"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if reelState.Draft().Hour() != 15 {
		t.Fatalf("subtree RTL DateReel Hour step gave %v, want 15:00", reelState.Draft())
	}
}

func TestCalendarValueSwapSessionIsolation(t *testing.T) {
	today := calDay(2026, time.November, 12).Add(10 * time.Hour)
	dayA := calDay(2026, time.November, 12)
	dayOther := calDay(2026, time.November, 20)

	for _, kind := range []string{"equal-initial", "different-initial", "nil"} {
		t.Run("DatePicker/"+kind, func(t *testing.T) {
			sigA := ui.NewSignal(dayA)
			var sigB *ui.Signal[time.Time]
			switch kind {
			case "equal-initial":
				sigB = ui.NewSignal(dayA)
			case "different-initial":
				sigB = ui.NewSignal(dayOther)
			}
			activeVal := ui.NewSignal(sigA)
			var field calendar.DateFieldState
			changes := 0
			tt := testkit.New(t, func() {
				ui.DynamicOn(activeVal.Get, func(sig *ui.Signal[time.Time]) {
					calendar.DatePicker(&field, sig, calendar.DatePickerOptions{
						Label:    prop.Str("Due"),
						Today:    constTime(dayA),
						Confirm:  true,
						OnChange: func(time.Time) { changes++ },
					})
				})
			}, testkit.WithSize(500, 620), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			clickDateField(t, tt.Tester, "Due")
			calClick(t, tt.Tester, "November 17, 2026")
			apply, ok := tt.AccessByRole(ui.RoleButton, "Apply")
			if !ok || !field.Open() {
				t.Fatalf("expected open popup with Apply button, ok=%v open=%v", ok, field.Open())
			}
			pt := ui.Point{X: apply.Bounds.X + apply.Bounds.W/2, Y: apply.Bounds.Y + apply.Bounds.H/2}
			tt.Press(pt, 0)
			activeVal.Set(sigB)
			tt.Release(pt)
			tt.Frame()
			if field.Open() || changes != 0 || sigA.Peek() != dayA {
				t.Fatalf("DatePicker value swap (%s) leaked commit: open=%v changes=%d A=%v", kind, field.Open(), changes, sigA.Peek())
			}
			if sigB != nil {
				wantB := dayA
				if kind == "different-initial" {
					wantB = dayOther
				}
				if sigB.Peek() != wantB {
					t.Fatalf("DatePicker value swap (%s) corrupted B: got %v want %v", kind, sigB.Peek(), wantB)
				}
			}
		})

		t.Run("DateRangePicker/"+kind, func(t *testing.T) {
			rangeA := calendar.DateRange{Start: dayA, End: dayA}
			rangeOther := calendar.DateRange{Start: dayOther, End: dayOther}
			sigA := ui.NewSignal(rangeA)
			var sigB *ui.Signal[calendar.DateRange]
			switch kind {
			case "equal-initial":
				sigB = ui.NewSignal(rangeA)
			case "different-initial":
				sigB = ui.NewSignal(rangeOther)
			}
			activeVal := ui.NewSignal(sigA)
			var field calendar.DateFieldState
			changes := 0
			tt := testkit.New(t, func() {
				ui.DynamicOn(activeVal.Get, func(sig *ui.Signal[calendar.DateRange]) {
					calendar.DateRangePicker(&field, sig, calendar.DateRangePickerOptions{
						Label:    prop.Str("Window"),
						Today:    constTime(dayA),
						OnChange: func(calendar.DateRange) { changes++ },
					})
				})
			}, testkit.WithSize(500, 620), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			clickDateField(t, tt.Tester, "Window")
			calClick(t, tt.Tester, "November 14, 2026")
			calClick(t, tt.Tester, "November 17, 2026")
			apply, ok := tt.AccessByRole(ui.RoleButton, "Apply")
			if !ok || !field.Open() {
				t.Fatalf("expected open range popup with Apply button, ok=%v open=%v", ok, field.Open())
			}
			pt := ui.Point{X: apply.Bounds.X + apply.Bounds.W/2, Y: apply.Bounds.Y + apply.Bounds.H/2}
			tt.Press(pt, 0)
			activeVal.Set(sigB)
			tt.Release(pt)
			tt.Frame()
			if field.Open() || changes != 0 || sigA.Peek() != rangeA {
				t.Fatalf("DateRangePicker value swap (%s) leaked commit: open=%v changes=%d A=%v", kind, field.Open(), changes, sigA.Peek())
			}
			if sigB != nil {
				wantB := rangeA
				if kind == "different-initial" {
					wantB = rangeOther
				}
				if sigB.Peek() != wantB {
					t.Fatalf("DateRangePicker value swap (%s) corrupted B: got %v want %v", kind, sigB.Peek(), wantB)
				}
			}
		})

		t.Run("DateReelPicker/"+kind, func(t *testing.T) {
			sigA := ui.NewSignal(today)
			otherTime := today.Add(3 * time.Hour)
			var sigB *ui.Signal[time.Time]
			switch kind {
			case "equal-initial":
				sigB = ui.NewSignal(today)
			case "different-initial":
				sigB = ui.NewSignal(otherTime)
			}
			activeVal := ui.NewSignal(sigA)
			var field calendar.DateReelFieldState
			confirms, changes := 0, 0
			tt := testkit.New(t, func() {
				ui.DynamicOn(activeVal.Get, func(sig *ui.Signal[time.Time]) {
					calendar.DateReelPicker(&field, sig, calendar.DateReelPickerOptions{
						DateReelOptions: calendar.DateReelOptions{
							Label:        prop.Str("Publish"),
							ConfirmLabel: prop.Str("Save time"),
							Layout:       calendar.DateReelTime,
							Clock:        calendar.DateReelClock24,
							Today:        constTime(today),
							OnConfirm:    func(time.Time) { confirms++ },
						},
						OnChange: func(time.Time) { changes++ },
					})
				})
			}, testkit.WithSize(640, 680), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			clickDateField(t, tt.Tester, "Publish")
			calClick(t, tt.Tester, "Hour")
			tt.Key(0, ui.KeyDown)
			if field.Draft().Hour() != 11 {
				t.Fatalf("expected edited hour 11, got %v", field.Draft())
			}
			save, ok := tt.AccessByRole(ui.RoleButton, "Save time")
			if !ok {
				t.Fatal("missing Save time button")
			}
			pt := ui.Point{X: save.Bounds.X + save.Bounds.W/2, Y: save.Bounds.Y + save.Bounds.H/2}
			tt.Press(pt, 0)
			activeVal.Set(sigB)
			tt.Release(pt)
			tt.Frame()
			if field.Open() || confirms != 0 || changes != 0 || sigA.Peek() != today {
				t.Fatalf("DateReelPicker value swap (%s) leaked commit: open=%v confirms=%d changes=%d A=%v", kind, field.Open(), confirms, changes, sigA.Peek())
			}
			if sigB != nil {
				wantB := today
				if kind == "different-initial" {
					wantB = otherTime
				}
				if sigB.Peek() != wantB {
					t.Fatalf("DateReelPicker value swap (%s) corrupted B: got %v want %v", kind, sigB.Peek(), wantB)
				}
			}
		})

		t.Run("DateReel/"+kind, func(t *testing.T) {
			sigA := ui.NewSignal(today)
			otherTime := today.Add(3 * time.Hour)
			var sigB *ui.Signal[time.Time]
			switch kind {
			case "equal-initial":
				sigB = ui.NewSignal(today)
			case "different-initial":
				sigB = ui.NewSignal(otherTime)
			}
			activeVal := ui.NewSignal(sigA)
			var reelState calendar.DateReelState
			confirms := 0
			tt := testkit.New(t, func() {
				ui.DynamicOn(activeVal.Get, func(sig *ui.Signal[time.Time]) {
					calendar.DateReel(&reelState, sig, calendar.DateReelOptions{
						Label:        prop.Str("Inline reel"),
						ConfirmLabel: prop.Str("Confirm time"),
						Layout:       calendar.DateReelTime,
						Clock:        calendar.DateReelClock24,
						Today:        constTime(today),
						OnConfirm:    func(time.Time) { confirms++ },
					})
				})
			}, testkit.WithSize(540, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			calClick(t, tt.Tester, "Hour")
			tt.Key(0, ui.KeyDown)
			if reelState.Draft().Hour() != 11 {
				t.Fatalf("expected edited draft hour 11, got %v", reelState.Draft())
			}

			// Swap value signal between Confirm Press and Release.
			confirmBtn, ok := tt.AccessByRole(ui.RoleButton, "Confirm time")
			if !ok {
				t.Fatal("missing Confirm time button")
			}
			pt := ui.Point{X: confirmBtn.Bounds.X + confirmBtn.Bounds.W/2, Y: confirmBtn.Bounds.Y + confirmBtn.Bounds.H/2}
			tt.Press(pt, 0)
			activeVal.Set(sigB)
			tt.Release(pt)
			tt.Frame()
			if confirms != 0 || sigA.Peek() != today {
				t.Fatalf("DateReel mid-press value swap (%s) leaked commit: confirms=%d A=%v", kind, confirms, sigA.Peek())
			}

			// Draft must have re-seeded from the new binding (NOT retaining A's edited 11:00 preview,
			// even when B had the exact same initial 10:00 wall moment as A!).
			wantSeed := today
			if kind == "different-initial" {
				wantSeed = otherTime
			}
			if reelState.Draft().Hour() != wantSeed.Hour() {
				t.Fatalf("DateReel value swap (%s) kept stale preview: draft=%v want hour=%d", kind, reelState.Draft(), wantSeed.Hour())
			}

			// A fresh Confirm click after swap commits B's own value, never A's prior draft.
			calClick(t, tt.Tester, "Confirm time")
			if confirms != 1 || sigA.Peek() != today {
				t.Fatalf("DateReel fresh confirm (%s): confirms=%d A=%v", kind, confirms, sigA.Peek())
			}
			if sigB != nil && sigB.Peek().Hour() != wantSeed.Hour() {
				t.Fatalf("DateReel fresh confirm (%s) wrote wrong value to B: got %v want hour=%d", kind, sigB.Peek(), wantSeed.Hour())
			}
		})
	}
}

func TestDateReelPickerSingleStateOwnerDraftIsolation(t *testing.T) {
	today := calDay(2026, time.November, 12).Add(10 * time.Hour)
	val := ui.NewSignal(today)
	var fieldA, fieldB calendar.DateReelFieldState
	fieldSig := ui.NewSignal(&fieldA)
	disabled := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.DynamicOn(fieldSig.Get, func(st *calendar.DateReelFieldState) {
			calendar.DateReelPicker(st, val, calendar.DateReelPickerOptions{
				DateReelOptions: calendar.DateReelOptions{
					Label:  prop.Str("Schedule"),
					Layout: calendar.DateReelTime,
					Clock:  calendar.DateReelClock24,
					Today:  constTime(today),
				},
			}).Disabled(disabled)
		})
	}, testkit.WithSize(640, 680), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	// Open and edit: fieldA.Draft() owns the edit.
	clickDateField(t, tt.Tester, "Schedule")
	calClick(t, tt.Tester, "Hour")
	tt.Key(0, ui.KeyDown)
	if fieldA.Draft().Hour() != 11 {
		t.Fatalf("fieldA.Draft() did not reflect popover edit: got %v", fieldA.Draft())
	}

	// Cancel closes without mutating committed value; reopening re-seeds from value.
	calClick(t, tt.Tester, "Cancel")
	if fieldA.Open() || val.Peek() != today {
		t.Fatalf("Cancel state: open=%v val=%v", fieldA.Open(), val.Peek())
	}
	clickDateField(t, tt.Tester, "Schedule")
	if fieldA.Draft().Hour() != 10 {
		t.Fatalf("reopen did not re-seed fieldA.Draft() from committed value: got %v", fieldA.Draft())
	}

	// Edit again then disable: unavailability zeroes fieldA.Draft().
	calClick(t, tt.Tester, "Hour")
	tt.Key(0, ui.KeyDown)
	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	if fieldA.Open() || !fieldA.Draft().IsZero() {
		t.Fatalf("disable did not discard fieldA draft: open=%v draft=%v", fieldA.Open(), fieldA.Draft())
	}

	// Re-enable, open, edit, then swap field state A -> B: fieldA discards cleanly.
	disabled.Set(false)
	tt.Frame()
	tt.Frame()
	clickDateField(t, tt.Tester, "Schedule")
	calClick(t, tt.Tester, "Hour")
	tt.Key(0, ui.KeyDown)
	fieldSig.Set(&fieldB)
	tt.Frame()
	if fieldA.Open() || !fieldA.Draft().IsZero() || fieldB.Open() || !fieldB.Draft().IsZero() {
		t.Fatalf("field swap did not isolate drafts: A=(%v,%v) B=(%v,%v)", fieldA.Open(), fieldA.Draft(), fieldB.Open(), fieldB.Draft())
	}
}

func TestDateReelDragAbortCaptureStealFocusAndEscape(t *testing.T) {
	for _, cause := range []string{"sibling-middle-press", "sibling-secondary-press", "tab-focus-loss", "escape"} {
		t.Run(cause, func(t *testing.T) {
			initial := calDay(2026, time.November, 12).Add(10 * time.Hour)
			val := ui.NewSignal(initial)
			var st calendar.DateReelState
			siblingClicks := 0

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12), s.Gap(12)).Children(func() {
					ui.Button("Sibling action").OnClick(func() { siblingClicks++ })
					calendar.DateReel(&st, val, calendar.DateReelOptions{
						Label:  prop.Str("Meeting time"),
						Layout: calendar.DateReelTime,
						Clock:  calendar.DateReelClock24,
						Today:  constTime(initial),
					})
				})
			}, testkit.WithSize(600, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			pt := drumCenter(t, tt.Tester, "Hour")
			tt.Press(pt, 0)
			tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 72})
			if st.Draft().Hour() == initial.Hour() {
				t.Fatalf("primary drag did not preview a new hour: draft=%v", st.Draft())
			}

			switch cause {
			case "sibling-middle-press", "sibling-secondary-press":
				sib, ok := tt.AccessByRole(ui.RoleButton, "Sibling action")
				if !ok {
					t.Fatal("missing sibling button")
				}
				sibPt := ui.Point{X: sib.Bounds.X + sib.Bounds.W/2, Y: sib.Bounds.Y + sib.Bounds.H/2}
				btn := 2
				if cause == "sibling-secondary-press" {
					btn = 1
				}
				tt.PressButton(sibPt, btn, 1)
				if st.Draft() != initial {
					t.Fatalf("%s did not restore pre-press draft: got %v want %v", cause, st.Draft(), initial)
				}
				// Subsequent move and releasing both buttons must not move the reel.
				tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 120})
				tt.ReleaseButton(sibPt, btn)
				tt.ReleaseButton(pt, 0)
			case "tab-focus-loss":
				tt.Key(0, ui.KeyTab)
				if st.Draft() != initial {
					t.Fatalf("Tab mid-drag did not restore pre-press draft: got %v want %v", st.Draft(), initial)
				}
				tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 120})
				tt.Release(pt)
			case "escape":
				tt.Key(0, ui.KeyEscape)
				if st.Draft() != initial {
					t.Fatalf("Escape mid-drag did not restore pre-press draft: got %v want %v", st.Draft(), initial)
				}
				tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 120})
				tt.Release(pt)
			}

			if st.Draft() != initial || val.Peek() != initial || siblingClicks != 0 {
				t.Fatalf("%s stale drag mutated state: draft=%v val=%v siblingClicks=%d", cause, st.Draft(), val.Peek(), siblingClicks)
			}

			// A fresh primary drag must work normally after abort.
			tt.Press(pt, 0)
			tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 72})
			tt.Release(ui.Point{X: pt.X, Y: pt.Y - 72})
			if st.Draft().Hour() == initial.Hour() {
				t.Fatalf("%s fresh primary drag after abort did not take effect: draft=%v", cause, st.Draft())
			}
		})
	}
}

func TestCalendarZeroFrameAncestorDisableDuringPress(t *testing.T) {
	today := calDay(2026, time.November, 12)

	t.Run("calendar-day-cell", func(t *testing.T) {
		var st calendar.State
		calVal := newCalValue(calendar.CalendarValue{})
		parentDis := ui.NewSignal(false)
		picks := 0
		tt := testkit.New(t, func() {
			ui.Column().Disabled(parentDis).Style(s.Padding(12)).Children(func() {
				calendar.Calendar(&st, calVal, calendar.Options{
					Today:    constTime(today),
					OnChange: func(calendar.CalendarValue) { picks++ },
				}).Label("Schedule")
			})
		}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")

		dayBtn, ok := tt.AccessByRole(ui.RoleButton, "November 17, 2026")
		if !ok {
			t.Fatal("missing November 17, 2026")
		}
		pt := ui.Point{X: dayBtn.Bounds.X + dayBtn.Bounds.W/2, Y: dayBtn.Bounds.Y + dayBtn.Bounds.H/2}
		tt.Press(pt, 0)
		parentDis.Set(true)
		// ZERO intermediate Frame() before Release!
		tt.Release(pt)
		if picks != 0 {
			t.Fatalf("day cell fired OnChange after zero-frame ancestor disable: picks=%d", picks)
		}

		// Off-element release while disabled followed by re-enable and keyboard Enter must NOT swallow activation.
		parentDis.Set(false)
		tt.Frame()
		tt.Frame()
		tt.Press(pt, 0)
		parentDis.Set(true)
		tt.Release(ui.Point{X: 2, Y: 2})
		parentDis.Set(false)
		tt.Frame()
		tt.Frame()
		if err := tt.Focus("November 17, 2026"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		if picks != 1 {
			t.Fatalf("keyboard activation after off-element disabled release failed: picks=%d", picks)
		}
	})

	t.Run("datepicker-clear-button", func(t *testing.T) {
		val := ui.NewSignal(today)
		var field calendar.DateFieldState
		parentDis := ui.NewSignal(false)
		changes := 0
		tt := testkit.New(t, func() {
			ui.Column().Disabled(parentDis).Style(s.Padding(12)).Children(func() {
				calendar.DatePicker(&field, val, calendar.DatePickerOptions{
					Label:     prop.Str("Due"),
					Today:     constTime(today),
					Clearable: true,
					OnChange:  func(time.Time) { changes++ },
				})
			})
		}, testkit.WithSize(420, 320), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")

		clearBtn, ok := tt.AccessByRole(ui.RoleButton, "Clear date")
		if !ok {
			t.Fatal("missing Clear date button")
		}
		pt := ui.Point{X: clearBtn.Bounds.X + clearBtn.Bounds.W/2, Y: clearBtn.Bounds.Y + clearBtn.Bounds.H/2}
		tt.Press(pt, 0)
		parentDis.Set(true)
		// ZERO intermediate Frame() before Release!
		tt.Release(pt)
		if changes != 0 || val.Peek() != today {
			t.Fatalf("Clear button fired after zero-frame ancestor disable: changes=%d val=%v", changes, val.Peek())
		}

		// Re-enable, press -> ancestor disable -> off-element release -> re-enable -> keyboard Enter.
		parentDis.Set(false)
		tt.Frame()
		tt.Frame()
		tt.Press(pt, 0)
		parentDis.Set(true)
		tt.Release(ui.Point{X: 2, Y: 2})
		parentDis.Set(false)
		tt.Frame()
		tt.Frame()
		if err := tt.Focus("Clear date"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		if changes != 1 || !val.Peek().IsZero() {
			t.Fatalf("keyboard Clear after off-element disabled release failed: changes=%d val=%v", changes, val.Peek())
		}
	})
}

func TestCalendarProbeNeverMutatesDuringMeasureOrDraw(t *testing.T) {
	today := calDay(2026, time.November, 12)
	val := ui.NewSignal(today)
	var field calendar.DateFieldState
	parentDis := ui.NewSignal(false)

	inMeasure := false
	inDraw := false
	midPhaseMutations := 0
	var beforeDraws, afterDraws int
	var beforeMeasures, afterMeasures int

	probeStyle := s.Of(s.Width(1), s.Disabled(s.Width(2)))
	tt := testkit.New(t, func() {
		ui.Column().Disabled(parentDis).Style(s.Padding(12)).Children(func() {
			ui.Box().Style(probeStyle).
				Measure(func(_, _ float32) (float32, float32) {
					beforeMeasures++
					inMeasure = true
					return 1, 1
				}).
				Draw(func(p *ui.Painter, _ ui.Rect) {
					_ = p.Disabled()
					beforeDraws++
					inDraw = true
				})
			picker := calendar.DatePicker(&field, val, calendar.DatePickerOptions{
				Label:     prop.Str("Due"),
				Today:     constTime(today),
				Clearable: true,
				Confirm:   true,
			})
			ui.Box().Style(probeStyle).
				Measure(func(_, _ float32) (float32, float32) {
					afterMeasures++
					inMeasure = false
					return 1, 1
				}).
				Draw(func(p *ui.Painter, _ ui.Rect) {
					_ = p.Disabled()
					afterDraws++
					inDraw = false
				})
			ui.Watch(field.Open, func(_, _ bool) {
				if inMeasure || inDraw {
					midPhaseMutations++
				}
			})
			ui.Watch(picker.FocusWithin, func(_, _ bool) {
				if inMeasure || inDraw {
					midPhaseMutations++
				}
			})
		})
	}, testkit.WithSize(500, 620), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")

	clickDateField(t, tt.Tester, "Due")
	if !field.Open() {
		t.Fatal("popup did not open")
	}

	preDraws, preMeasures := beforeDraws, beforeMeasures
	parentDis.Set(true)
	tt.Frame()
	tt.Frame()
	if beforeDraws == preDraws || afterDraws < beforeDraws || beforeMeasures == preMeasures || afterMeasures < beforeMeasures {
		t.Fatalf("sandwich probes did not bracket disable frame: measures=%d/%d draws=%d/%d", beforeMeasures, afterMeasures, beforeDraws, afterDraws)
	}
	if midPhaseMutations != 0 {
		t.Fatalf("reactive open/focus watcher ran inside Measure/Draw %d times", midPhaseMutations)
	}
	if field.Open() {
		t.Fatal("popup did not close after ancestor disable settled")
	}
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Fatalf("settled disabled calendar left pending work: frame=%v anim=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
}

func TestCalendarMultiSelectInPlaceDaysMutation(t *testing.T) {
	today := calDay(2026, time.November, 12)
	dayA := calDay(2026, time.November, 14)
	dayB := calDay(2026, time.November, 18)
	dayC := calDay(2026, time.November, 20)

	days := []time.Time{dayA, dayC}
	val := newCalValue(calendar.CalendarValue{Days: days})
	var st calendar.State

	tt := testkit.New(t, func() {
		calendar.Calendar(&st, val, calendar.Options{
			Mode:  calendar.CalendarMultiple,
			Today: constTime(today),
		}).Label("Multi")
	}, testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")

	infoA, ok := tt.AccessByRole(ui.RoleButton, "November 14, 2026")
	if !ok || !infoA.Selected {
		t.Fatalf("initial dayA not selected: %+v", infoA)
	}
	infoB, ok := tt.AccessByRole(ui.RoleButton, "November 18, 2026")
	if !ok || infoB.Selected {
		t.Fatalf("initial dayB unexpectedly selected: %+v", infoB)
	}

	// Mutate days[0] IN PLACE keeping equal length & same backing array, then publish.
	days[0] = dayB
	val.Set(calendar.CalendarValue{Days: days})
	tt.Frame()

	infoA, _ = tt.AccessByRole(ui.RoleButton, "November 14, 2026")
	infoB, _ = tt.AccessByRole(ui.RoleButton, "November 18, 2026")
	if infoA.Selected || !infoB.Selected {
		t.Fatalf("in-place Days mutation did not propagate: dayA.Selected=%v dayB.Selected=%v", infoA.Selected, infoB.Selected)
	}
}

func TestDateReelPickerCloseDiscardReopenDraftContract(t *testing.T) {
	today := calDay(2026, time.November, 12).Add(10 * time.Hour)
	val := ui.NewSignal(today)
	var field calendar.DateReelFieldState
	dis := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			ui.Button("Outside")
			calendar.DateReelPicker(&field, val, calendar.DateReelPickerOptions{
				DateReelOptions: calendar.DateReelOptions{
					Label:  prop.Str("Reminder"),
					Layout: calendar.DateReelTime,
					Clock:  calendar.DateReelClock24,
					Today:  constTime(today),
				},
			}).Disabled(dis)
		})
	}, testkit.WithSize(640, 680), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	// Before first open, Draft is zero.
	if !field.Draft().IsZero() {
		t.Fatalf("initial Draft = %v, want zero", field.Draft())
	}

	// 1. SetOpen(false) detaches the session (retaining last edited Draft until next open).
	clickDateField(t, tt.Tester, "Reminder")
	calClick(t, tt.Tester, "Hour")
	tt.Key(0, ui.KeyDown)
	edited := today.Add(time.Hour)
	if field.Draft() != edited {
		t.Fatalf("edited Draft = %v, want %v", field.Draft(), edited)
	}
	field.SetOpen(false)
	tt.Frame()
	if field.Open() || field.Draft() != edited || val.Peek() != today {
		t.Fatalf("SetOpen(false): open=%v draft=%v val=%v", field.Open(), field.Draft(), val.Peek())
	}
	// Reopening re-seeds Draft from committed value.
	clickDateField(t, tt.Tester, "Reminder")
	if field.Draft() != today {
		t.Fatalf("reopen after SetOpen(false): draft=%v want %v", field.Draft(), today)
	}

	// 2. Escape detaches and retains Draft until reopen re-seeds.
	calClick(t, tt.Tester, "Hour")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEscape)
	if field.Open() || field.Draft() != edited || val.Peek() != today {
		t.Fatalf("Escape: open=%v draft=%v val=%v", field.Open(), field.Draft(), val.Peek())
	}
	clickDateField(t, tt.Tester, "Reminder")
	if field.Draft() != today {
		t.Fatalf("reopen after Escape: draft=%v want %v", field.Draft(), today)
	}

	// 3. Outside click detaches and retains Draft until reopen re-seeds.
	calClick(t, tt.Tester, "Hour")
	tt.Key(0, ui.KeyDown)
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	if field.Open() || field.Draft() != edited || val.Peek() != today {
		t.Fatalf("outside click: open=%v draft=%v val=%v", field.Open(), field.Draft(), val.Peek())
	}
	clickDateField(t, tt.Tester, "Reminder")
	if field.Draft() != today {
		t.Fatalf("reopen after outside click: draft=%v want %v", field.Draft(), today)
	}

	// 4. Unavailability discards popup and zeroes Draft immediately.
	calClick(t, tt.Tester, "Hour")
	tt.Key(0, ui.KeyDown)
	dis.Set(true)
	tt.Frame()
	tt.Frame()
	if field.Open() || !field.Draft().IsZero() || val.Peek() != today {
		t.Fatalf("unavailable discard: open=%v draft=%v val=%v", field.Open(), field.Draft(), val.Peek())
	}
	dis.Set(false)
	tt.Frame()
	tt.Frame()
	clickDateField(t, tt.Tester, "Reminder")
	if field.Draft() != today {
		t.Fatalf("reopen after unavailable discard: draft=%v want %v", field.Draft(), today)
	}
}

func TestCalendarDisabledContract(t *testing.T) {
	today := calDay(2026, time.November, 12).Add(10 * time.Hour)

	t.Run("Calendar", func(t *testing.T) {
		var val *ui.Signal[calendar.CalendarValue]
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st calendar.State
				val = newCalValue(calendar.CalendarValue{})
				return calendar.Calendar(&st, val, calendar.Options{
					Mode:     calendar.CalendarYear,
					Today:    constTime(today),
					OnChange: func(calendar.CalendarValue) { fires++ },
				}).Label("Year calendar")
			},
			ChurnInternal: func(_ *testkit.Harness) {
				val.Set(calendar.CalendarValue{DateRange: calendar.DateRange{Start: today, End: today}})
			},
			Trigger: func(h *testkit.Harness) {
				if info, ok := h.AccessByRole(ui.RoleButton, "2026"); ok {
					h.ClickAt(testkit.AccessCenter(info))
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("DatePicker", func(t *testing.T) {
		var st *calendar.DateFieldState
		var val *ui.Signal[time.Time]
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = &calendar.DateFieldState{}
				val = ui.NewSignal(today)
				return calendar.DatePicker(st, val, calendar.DatePickerOptions{
					Label: prop.Str("Due"),
					Today: constTime(today),
				})
			},
			ChurnInternal: func(_ *testkit.Harness) {
				val.Set(today.AddDate(0, 0, 1))
			},
			Trigger: func(h *testkit.Harness) {
				if info, ok := h.AccessByRole(ui.RolePopUpButton, "Due"); ok {
					h.ClickAt(testkit.AccessCenter(info))
					if st.Open() {
						fires++
						st.SetOpen(false)
						h.Frame()
					}
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("DateRangePicker", func(t *testing.T) {
		var st *calendar.DateFieldState
		var val *ui.Signal[calendar.DateRange]
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = &calendar.DateFieldState{}
				val = ui.NewSignal(calendar.DateRange{Start: today, End: today})
				return calendar.DateRangePicker(st, val, calendar.DateRangePickerOptions{
					Label: prop.Str("Period"),
					Today: constTime(today),
				})
			},
			ChurnInternal: func(_ *testkit.Harness) {
				val.Set(calendar.DateRange{Start: today, End: today.AddDate(0, 0, 2)})
			},
			Trigger: func(h *testkit.Harness) {
				if info, ok := h.AccessByRole(ui.RolePopUpButton, "Period"); ok {
					h.ClickAt(testkit.AccessCenter(info))
					if st.Open() {
						fires++
						st.SetOpen(false)
						h.Frame()
					}
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("DateReel", func(t *testing.T) {
		var val *ui.Signal[time.Time]
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st calendar.DateReelState
				val = ui.NewSignal(today)
				return calendar.DateReel(&st, val, calendar.DateReelOptions{
					Label:     prop.Str("Time reel"),
					Layout:    calendar.DateReelTime,
					Clock:     calendar.DateReelClock24,
					Today:     constTime(today),
					OnConfirm: func(time.Time) { fires++ },
				})
			},
			ChurnInternal: func(_ *testkit.Harness) {
				val.Set(today.Add(time.Hour))
			},
			Trigger: func(h *testkit.Harness) {
				if info, ok := h.AccessByRole(ui.RoleStepper, "小时"); ok {
					pt := ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: min(info.Bounds.Y+info.Bounds.H/2, 160)}
					h.ClickAt(pt)
					h.Key(0, ui.KeyDown)
					h.Key(0, ui.KeyEnter)
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("DateReelPicker", func(t *testing.T) {
		var st *calendar.DateReelFieldState
		var val *ui.Signal[time.Time]
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = &calendar.DateReelFieldState{}
				val = ui.NewSignal(today)
				return calendar.DateReelPicker(st, val, calendar.DateReelPickerOptions{
					DateReelOptions: calendar.DateReelOptions{
						Label:  prop.Str("Schedule"),
						Layout: calendar.DateReelTime,
						Today:  constTime(today),
					},
				})
			},
			ChurnInternal: func(_ *testkit.Harness) {
				val.Set(today.Add(time.Hour))
			},
			Trigger: func(h *testkit.Harness) {
				if info, ok := h.AccessByRole(ui.RolePopUpButton, "Schedule"); ok {
					h.ClickAt(testkit.AccessCenter(info))
					if st.Open() {
						fires++
						st.SetOpen(false)
						h.Frame()
					}
				}
			},
			Fires: func() int { return fires },
		})
	})
}
