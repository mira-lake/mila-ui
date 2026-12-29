package calendar_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDateReelStateRebindAcrossUnmountWithEqualInitialValue(t *testing.T) {
	initial := time.Date(2026, time.June, 15, 15, 0, 0, 0, time.UTC)
	sigA := ui.NewSignal(initial)
	sigB := ui.NewSignal(initial)
	var state calendar.DateReelState
	mounted := ui.NewSignal(true)
	useB := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Show(mounted, func() {
			target := sigA
			if useB.Peek() {
				target = sigB
			}
			calendar.DateReel(&state, target, calendar.DateReelOptions{
				Label:  prop.Str("Schedule"),
				Layout: calendar.DateReelTime,
				Clock:  calendar.DateReelClock24,
				Today:  constTime(initial),
			})
		})
	}, testkit.WithSize(460, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Edit A's draft to 16:00 without confirming.
	calClick(t, tt.Tester, "Hour")
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if state.Draft().Hour() != 16 {
		t.Fatalf("expected draft hour 16 before unmount, got %v", state.Draft())
	}

	// Unmount for a full frame, then remount reusing state bound to sigB (also 15:00).
	mounted.Set(false)
	tt.Frame()
	useB.Set(true)
	mounted.Set(true)
	tt.Frame()

	if state.Draft().Hour() != 15 {
		t.Fatalf("unmount+rebind leaked old draft hour %d into new signal with equal initial time", state.Draft().Hour())
	}
	calClick(t, tt.Tester, "Confirm")
	tt.Frame()
	if sigB.Peek().Hour() != 15 || sigA.Peek().Hour() != 15 {
		t.Fatalf("Confirm wrote stale draft into B: A=%v B=%v", sigA.Peek(), sigB.Peek())
	}
}

func TestDateReelSameBindingDynamicRemountPreservesDraft(t *testing.T) {
	initial := time.Date(2026, time.June, 15, 15, 0, 0, 0, time.UTC)
	sig := ui.NewSignal(initial)
	var state calendar.DateReelState
	clock := ui.NewSignal(calendar.DateReelClock24)

	tt := testkit.New(t, func() {
		ui.DynamicOn(clock.Get, func(clk calendar.DateReelClock) {
			calendar.DateReel(&state, sig, calendar.DateReelOptions{
				Label:  prop.Str("Schedule"),
				Layout: calendar.DateReelTime,
				Clock:  clk,
				Today:  constTime(initial),
			})
		})
	}, testkit.WithSize(460, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	calClick(t, tt.Tester, "Hour")
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if state.Draft().Hour() != 16 {
		t.Fatalf("expected edited draft hour 16, got %v", state.Draft())
	}

	// Remount with the same binding signal (e.g. toggling clock format).
	clock.Set(calendar.DateReelClock12)
	tt.Frame()
	if state.Draft().Hour() != 16 {
		t.Fatalf("same-binding remount dropped uncommitted draft: got %v want hour 16", state.Draft())
	}
}

func TestDateReelPickerMidDragEnterMatchesCallbackDraft(t *testing.T) {
	initial := time.Date(2026, time.June, 15, 15, 0, 0, 0, time.UTC)
	val := ui.NewSignal(initial)
	var field calendar.DateReelFieldState
	var callbackArg, callbackDraft time.Time
	confirms := 0

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateReelPicker(&field, val, calendar.DateReelPickerOptions{
				DateReelOptions: calendar.DateReelOptions{
					Label:  prop.Str("Meeting"),
					Layout: calendar.DateReelTime,
					Clock:  calendar.DateReelClock24,
					Today:  constTime(initial),
					OnConfirm: func(moment time.Time) {
						confirms++
						callbackArg = moment
						callbackDraft = field.Draft()
					},
				},
			})
		})
	}, testkit.WithSize(560, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	clickDateField(t, tt.Tester, "Meeting")
	calClick(t, tt.Tester, "Hour")
	tt.Key(0, ui.KeyDown) // 16:00
	tt.Frame()
	if field.Draft().Hour() != 16 {
		t.Fatalf("expected 16:00 before drag, got %v", field.Draft())
	}

	hour, ok := tt.AccessByRole(ui.RoleStepper, "Hour")
	if !ok {
		t.Fatal("missing Hour drum")
	}
	pt := hour.Bounds.Center()
	tt.Press(pt, 0)
	tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 72}) // drag to 18:00 (2 rows @ compact 36px)
	tt.Frame()
	dragHour := field.Draft().Hour()
	if dragHour == 16 {
		t.Fatalf("drag did not advance preview hour from 16: %v", field.Draft())
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	if confirms != 1 || val.Peek().Hour() != dragHour || callbackArg.Hour() != dragHour {
		t.Fatalf("mid-drag Enter commit mismatch: confirms=%d val=%v arg=%v wantHour=%d", confirms, val.Peek(), callbackArg, dragHour)
	}
	if callbackDraft.Hour() != dragHour {
		t.Fatalf("OnConfirm read stale Draft()=%v while confirming %v", callbackDraft, callbackArg)
	}
	if field.Draft().Hour() != dragHour {
		t.Fatalf("post-close Draft()=%v diverged from confirmed %v", field.Draft(), callbackArg)
	}
}

func TestDateReelDateColumnRepaintsOnConstraintsAndTodayChange(t *testing.T) {
	t.Run("relative-disabled-date-repaints", func(t *testing.T) {
		june15 := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
		val := ui.NewSignal(june15)
		blockNext := ui.NewSignal(false)
		var state calendar.DateReelState

		tt := testkit.New(t, func() {
			calendar.DateReel(&state, val, calendar.DateReelOptions{
				Label:  prop.Str("Date"),
				Layout: calendar.DateReelRelative,
				Clock:  calendar.DateReelClock24,
				Today:  constTime(june15),
				Constraints: func() calendar.DateConstraints {
					b := blockNext.Get()
					return calendar.DateConstraints{
						DisabledDate: func(d time.Time) bool {
							return b && d.Day() == 16
						},
					}
				},
			})
		}, testkit.WithSize(520, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		dayCol := tt.MustAccessByRole(ui.RoleStepper, "Day")
		before := captureRectPixels(t, tt, dayCol.Bounds)
		blockNext.Set(true)
		tt.Frame()
		after := captureRectPixels(t, tt, dayCol.Bounds)
		if bytes.Equal(before, after) {
			t.Fatal("Relative day drum pixels did not repaint when neighbor day became disabled")
		}
	})

	t.Run("calendar-disabled-date-repaints", func(t *testing.T) {
		june15 := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
		val := ui.NewSignal(june15)
		blockNext := ui.NewSignal(false)
		var state calendar.DateReelState

		tt := testkit.New(t, func() {
			calendar.DateReel(&state, val, calendar.DateReelOptions{
				Label:  prop.Str("Date"),
				Layout: calendar.DateReelCalendar,
				Clock:  calendar.DateReelClock24,
				Today:  constTime(june15),
				Constraints: func() calendar.DateConstraints {
					b := blockNext.Get()
					return calendar.DateConstraints{
						DisabledDate: func(d time.Time) bool {
							return b && d.Day() == 16
						},
					}
				},
			})
		}, testkit.WithSize(560, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		dayCol := tt.MustAccessByRole(ui.RoleStepper, "Day")
		before := captureRectPixels(t, tt, dayCol.Bounds)
		blockNext.Set(true)
		tt.Frame()
		after := captureRectPixels(t, tt, dayCol.Bounds)
		if bytes.Equal(before, after) {
			t.Fatal("Calendar day drum pixels did not repaint when neighbor day became disabled")
		}
	})

	t.Run("fixed-bounds-today-change-repaints", func(t *testing.T) {
		june15 := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
		june16 := time.Date(2026, time.June, 16, 10, 0, 0, 0, time.UTC)
		val := ui.NewSignal(june15)
		todaySig := ui.NewSignal(june15)
		var state calendar.DateReelState

		tt := testkit.New(t, func() {
			calendar.DateReel(&state, val, calendar.DateReelOptions{
				Label:  prop.Str("Date"),
				Layout: calendar.DateReelRelative,
				Clock:  calendar.DateReelClock24,
				Today:  todaySig.Get,
				Constraints: constConstraints(calendar.DateConstraints{
					Min: time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC),
					Max: time.Date(2026, time.June, 30, 0, 0, 0, 0, time.UTC),
				}),
			})
		}, testkit.WithSize(520, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		dayCol := tt.MustAccessByRole(ui.RoleStepper, "Day")
		before := captureRectPixels(t, tt, dayCol.Bounds)
		todaySig.Set(june16)
		tt.Frame()
		after := captureRectPixels(t, tt, dayCol.Bounds)
		if bytes.Equal(before, after) {
			t.Fatal("Relative day drum pixels did not repaint when Today changed within fixed bounds")
		}
	})
}

func TestDateReelHorizontalDragOutDoesNotTapSelect(t *testing.T) {
	initial := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
	val := ui.NewSignal(initial)
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		calendar.DateReel(&state, val, calendar.DateReelOptions{
			Label:  prop.Str("Time"),
			Layout: calendar.DateReelTime,
			Clock:  calendar.DateReelClock24,
			Today:  constTime(initial),
		})
	}, testkit.WithSize(460, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	hour := tt.MustAccessByRole(ui.RoleStepper, "Hour")
	startPt := ui.Point{X: hour.Bounds.X + hour.Bounds.W/2, Y: hour.Bounds.Y + hour.Bounds.H/2 + 36}
	outPt := ui.Point{X: hour.Bounds.X + hour.Bounds.W + 100, Y: startPt.Y}

	tt.Press(startPt, 0)
	tt.MoveTo(outPt)
	tt.Release(outPt)
	tt.Frame()
	if state.Draft().Hour() != 10 {
		t.Fatalf("dragging horizontally out of Hour drum tapped next item: got hour %d, want 10", state.Draft().Hour())
	}
}

func TestDateReelSubSlotDragAvoidsRedundantOptionAndConstraintEvaluations(t *testing.T) {
	t.Run("time-mode-skips-constraints-and-presets", func(t *testing.T) {
		initial := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
		val := ui.NewSignal(initial)
		var state calendar.DateReelState
		consCalls, presetCalls := 0, 0

		tt := testkit.New(t, func() {
			calendar.DateReel(&state, val, calendar.DateReelOptions{
				Label:  prop.Str("Time"),
				Layout: calendar.DateReelTime,
				Clock:  calendar.DateReelClock24,
				Today:  constTime(initial),
				Constraints: func() calendar.DateConstraints {
					consCalls++
					return calendar.DateConstraints{}
				},
				Presets: func() []calendar.DateReelPreset {
					presetCalls++
					return []calendar.DateReelPreset{{ID: "noon", Label: "Noon", Time: initial.Add(2 * time.Hour)}}
				},
			})
		}, testkit.WithSize(460, 440), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		if consCalls != 0 {
			t.Fatalf("DateReelTime evaluated Constraints getter %d times on mount, want 0", consCalls)
		}
		presetCalls = 0
		hour := tt.MustAccessByRole(ui.RoleStepper, "Hour")
		pt := hour.Bounds.Center()
		tt.Press(pt, 0)
		for i := 1; i <= 12; i++ {
			tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - float32(i)})
		}
		tt.Release(ui.Point{X: pt.X, Y: pt.Y - 12})
		tt.Frame()
		if consCalls != 0 || presetCalls != 0 {
			t.Fatalf("12 sub-slot drag moves evaluated Constraints=%d Presets=%d, want 0/0", consCalls, presetCalls)
		}
	})

	t.Run("calendar-mode-all-blocked-sub-slot-drag", func(t *testing.T) {
		initial := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
		val := ui.NewSignal(initial)
		var state calendar.DateReelState
		predCalls := 0
		todayCalls := 0

		tt := testkit.New(t, func() {
			calendar.DateReel(&state, val, calendar.DateReelOptions{
				Label:  prop.Str("Date"),
				Layout: calendar.DateReelCalendar,
				Clock:  calendar.DateReelClock24,
				Today: func() time.Time {
					todayCalls++
					return initial
				},
				Constraints: constConstraints(calendar.DateConstraints{
					Min:          initial.AddDate(-2, 0, 0),
					Max:          initial.AddDate(2, 0, 0),
					DisabledDate: func(time.Time) bool { predCalls++; return true },
				}),
			})
		}, testkit.WithSize(560, 440), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		dayCol := tt.MustAccessByRole(ui.RoleStepper, "Day")
		pt := dayCol.Bounds.Center()
		tt.Press(pt, 0)
		predCalls = 0
		todayCalls = 0
		for i := 1; i <= 12; i++ {
			tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - float32(i)})
		}
		if todayCalls != 0 {
			t.Fatalf("12 sub-slot drag moves rebuilt card snapshot %d times, want 0", todayCalls)
		}
		if predCalls > 150 {
			t.Fatalf("12 sub-slot drag moves invoked DisabledDate %d times during drag, want <= 150", predCalls)
		}
		tt.Advance(250 * time.Millisecond)
		tt.Release(ui.Point{X: pt.X, Y: pt.Y - 12})
		tt.Frame()
		if todayCalls != 0 || predCalls > 200 {
			t.Fatalf("sub-slot drag+release evaluated todayCalls=%d predCalls=%d, want 0 and <= 200", todayCalls, predCalls)
		}
	})
}

func TestDateReelReadOnlyBlocksResetAndPopoverCancelPreservesDraft(t *testing.T) {
	t.Run("inline-readonly-reset-blocked", func(t *testing.T) {
		initial := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
		val := ui.NewSignal(initial)
		readOnly := ui.NewSignal(false)
		var state calendar.DateReelState
		cancels := 0

		tt := testkit.New(t, func() {
			calendar.DateReel(&state, val, calendar.DateReelOptions{
				Label:      prop.Str("Time"),
				Layout:     calendar.DateReelTime,
				Clock:      calendar.DateReelClock24,
				Today:      constTime(initial),
				ReadOnly:   readOnly.Get,
				ShowCancel: true,
				OnCancel:   func() { cancels++ },
			})
		}, testkit.WithSize(460, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		calClick(t, tt.Tester, "Hour")
		tt.Key(0, ui.KeyDown) // 11:00
		tt.Frame()
		if state.Draft().Hour() != 11 {
			t.Fatalf("expected edited draft 11:00, got %v", state.Draft())
		}

		readOnly.Set(true)
		tt.Frame()
		resetBtn, ok := tt.AccessByRole(ui.RoleButton, "Reset")
		if !ok || !resetBtn.Disabled {
			t.Fatalf("ReadOnly inline Reset button must be disabled: ok=%v disabled=%v", ok, resetBtn.Disabled)
		}
		tt.ClickAt(resetBtn.Bounds.Center())
		tt.Frame()
		if state.Draft().Hour() != 11 || cancels != 0 {
			t.Fatalf("ReadOnly Reset mutated draft or fired OnCancel: draft=%v cancels=%d", state.Draft(), cancels)
		}
	})

	t.Run("popover-cancel-allowed-in-readonly-and-preserves-draft", func(t *testing.T) {
		initial := time.Date(2026, time.June, 15, 15, 0, 0, 0, time.UTC)
		val := ui.NewSignal(initial)
		readOnly := ui.NewSignal(false)
		var field calendar.DateReelFieldState
		cancels := 0

		tt := testkit.New(t, func() {
			calendar.DateReelPicker(&field, val, calendar.DateReelPickerOptions{
				DateReelOptions: calendar.DateReelOptions{
					Label:    prop.Str("Schedule"),
					Layout:   calendar.DateReelTime,
					Clock:    calendar.DateReelClock24,
					Today:    constTime(initial),
					ReadOnly: readOnly.Get,
					OnCancel: func() { cancels++ },
				},
			})
		}, testkit.WithSize(560, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		clickDateField(t, tt.Tester, "Schedule")
		calClick(t, tt.Tester, "Hour")
		tt.Key(0, ui.KeyDown) // 16:00
		tt.Frame()
		if field.Draft().Hour() != 16 {
			t.Fatalf("expected 16:00 draft, got %v", field.Draft())
		}
		// Even in ReadOnly, popover Cancel closes without resetting Draft.
		readOnly.Set(true)
		tt.Frame()
		calClick(t, tt.Tester, "Cancel")
		tt.Frame()
		if field.Open() || cancels != 1 {
			t.Fatalf("popover Cancel did not close in ReadOnly: open=%v cancels=%d", field.Open(), cancels)
		}
		if field.Draft().Hour() != 16 {
			t.Fatalf("popover Cancel overwrote last edited Draft(): got %v want hour 16", field.Draft())
		}
	})
}

func TestDateReelAutoClockUsesLocaleHourCycleForNonASCIIDigits(t *testing.T) {
	for _, locale := range []string{"fa-IR", "my-MM", "ar-EG-u-hc-h23"} {
		t.Run(locale, func(t *testing.T) {
			initial := time.Date(2026, time.June, 15, 15, 0, 0, 0, time.UTC)
			val := ui.NewSignal(initial)
			var state calendar.DateReelState

			tt := testkit.New(t, func() {
				calendar.DateReel(&state, val, calendar.DateReelOptions{
					Label:  prop.Str("Time"),
					Layout: calendar.DateReelTime,
					Clock:  calendar.DateReelClockAuto,
					Today:  constTime(initial),
				})
			}, testkit.WithSize(460, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale(locale)
			tt.SetRegion(i18n.Region{Locale: locale, HourCycle: 0})
			tt.Frame()

			steppers := 0
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleStepper {
					steppers++
				}
			}
			if steppers != 2 {
				t.Fatalf("locale %s expected 24h mode (2 steppers), got %d steppers", locale, steppers)
			}
		})
	}
}

func TestDateReelNilValueRetainsConfirmedDraft(t *testing.T) {
	today := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
	var state calendar.DateReelState
	var confirmed time.Time
	confirms := 0

	tt := testkit.New(t, func() {
		calendar.DateReel(&state, nil, calendar.DateReelOptions{
			Label:  prop.Str("Time"),
			Layout: calendar.DateReelTime,
			Clock:  calendar.DateReelClock24,
			Today:  constTime(today),
			OnConfirm: func(moment time.Time) {
				confirms++
				confirmed = moment
			},
		})
	}, testkit.WithSize(460, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	calClick(t, tt.Tester, "Hour")
	tt.Key(0, ui.KeyDown) // 11:00
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()

	if confirms != 1 || confirmed.Hour() != 11 {
		t.Fatalf("expected OnConfirm(11:00), got confirms=%d moment=%v", confirms, confirmed)
	}
	if state.Draft().Hour() != 11 {
		t.Fatalf("nil-value DateReel jumped Draft() back to %v after Confirm, want hour 11", state.Draft())
	}
}

func TestDateReelReadOnlyCompositionStateLifecycle(t *testing.T) {
	initial := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
	val := ui.NewSignal(initial)
	readOnly := ui.NewSignal(false)
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		calendar.DateReel(&state, val, calendar.DateReelOptions{
			Label:    prop.Str("Time"),
			Layout:   calendar.DateReelTime,
			Clock:    calendar.DateReelClock24,
			Today:    constTime(initial),
			ReadOnly: readOnly.Get,
		})
	}, testkit.WithSize(460, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	calClick(t, tt.Tester, "Hour")
	tt.Compose("12", 2)
	// Active preedit guards navigation keys before entering ReadOnly.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if state.Draft().Hour() != 10 {
		t.Fatalf("active composition should guard KeyDown before ReadOnly: got %v", state.Draft())
	}

	// Entering ReadOnly clears local marked composition without mutating draft.
	readOnly.Set(true)
	tt.Frame()
	if state.Draft().Hour() != 10 {
		t.Fatalf("entering ReadOnly mutated draft: got %v", state.Draft())
	}
	// Preedit arriving while ReadOnly is ignored and does not linger.
	tt.Compose("15", 2)
	tt.Frame()
	if state.Draft().Hour() != 10 {
		t.Fatalf("composition during ReadOnly mutated draft: got %v", state.Draft())
	}

	// Leaving ReadOnly immediately restores keyboard stepping and Enter without Compose("", 0).
	readOnly.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if state.Draft().Hour() != 11 {
		t.Fatalf("after leaving ReadOnly, KeyDown was swallowed by stale marked state: got %v, want hour 11", state.Draft())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if val.Peek().Hour() != 11 {
		t.Fatalf("after leaving ReadOnly, Enter did not confirm 11:00: got %v", val.Peek())
	}
}

func TestDateReelPickerClearButtonGuardsHostValueChange(t *testing.T) {
	t10 := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
	t11 := time.Date(2026, time.June, 15, 11, 0, 0, 0, time.UTC)
	val := ui.NewSignal(t10)
	var field calendar.DateReelFieldState
	changes := 0

	tt := testkit.New(t, func() {
		calendar.DateReelPicker(&field, val, calendar.DateReelPickerOptions{
			DateReelOptions: calendar.DateReelOptions{
				Label:  prop.Str("Schedule"),
				Layout: calendar.DateReelTime,
				Clock:  calendar.DateReelClock24,
				Today:  constTime(t10),
			},
			Clearable: true,
			OnChange:  func(time.Time) { changes++ },
		})
	}, testkit.WithSize(460, 260), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	clearBtn, ok := tt.AccessByRole(ui.RoleButton, "Clear time")
	if !ok {
		t.Fatal("missing Clear time button")
	}
	pt := clearBtn.Bounds.Center()
	tt.Press(pt, 0)
	val.Set(t11)
	tt.Frame()
	tt.Release(pt)
	tt.Frame()
	if changes != 0 || !val.Peek().Equal(t11) {
		t.Fatalf("DateReelPicker Clear wiped updated value: changes=%d val=%v", changes, val.Peek())
	}
}

func TestDateReelPickerOpenSignalBatchedBounceResetsDraft(t *testing.T) {
	t10 := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
	val := ui.NewSignal(t10)
	var field calendar.DateReelFieldState
	var ctx *ui.Context
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		calendar.DateReelPicker(&field, val, calendar.DateReelPickerOptions{
			DateReelOptions: calendar.DateReelOptions{
				Label:  prop.Str("Schedule"),
				Layout: calendar.DateReelTime,
				Clock:  calendar.DateReelClock24,
				Today:  constTime(t10),
			},
		})
	}, testkit.WithSize(560, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	clickDateField(t, tt.Tester, "Schedule")
	calClick(t, tt.Tester, "Hour")
	tt.Key(0, ui.KeyDown) // 11:00
	tt.Frame()
	if field.Draft().Hour() != 11 {
		t.Fatalf("expected 11:00 draft before bounce, got %v", field.Draft())
	}
	ctx.Post(func() {
		field.OpenSignal().Set(false)
		field.OpenSignal().Set(true)
	})
	tt.Frame()
	if field.Draft().Hour() != 10 {
		t.Fatalf("DateReelPicker OpenSignal batched bounce kept stale draft %v, want 10:00", field.Draft())
	}
}

func TestDateReelPickerCommitRevalidatesAfterAnchorFocusCallback(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	t10 := time.Date(2026, time.June, 15, 10, 0, 0, 0, ny)
	fixed := time.FixedZone(ny.String(), -4*3600)
	for _, kind := range []string{"readonly", "close-and-reopen", "replace-zone", "replace-zone-held"} {
		t.Run(kind, func(t *testing.T) {
			val := ui.NewSignal(t10)
			readOnly := ui.NewSignal(false)
			var field calendar.DateReelFieldState
			confirms := 0
			armed := false

			tt := testkit.New(t, func() {
				trig := calendar.DateReelPicker(&field, val, calendar.DateReelPickerOptions{
					DateReelOptions: calendar.DateReelOptions{
						Label:     prop.Str("Schedule"),
						Layout:    calendar.DateReelTime,
						Clock:     calendar.DateReelClock24,
						Today:     constTime(t10),
						ReadOnly:  readOnly.Get,
						OnConfirm: func(time.Time) { confirms++ },
					},
				})
				trig.OnFocus(func(focused bool) {
					if !focused || !armed {
						return
					}
					armed = false
					switch kind {
					case "replace-zone":
						val.Set(t10.In(fixed))
					case "readonly":
						readOnly.Set(true)
					case "close-and-reopen":
						field.SetOpen(false)
						field.SetOpen(true)
					}
				})
			}, testkit.WithSize(560, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			clickDateField(t, tt.Tester, "Schedule")
			calClick(t, tt.Tester, "Hour")
			tt.Key(0, ui.KeyDown) // 11:00
			armed = true
			pt := tt.MustAccessByRole(ui.RoleButton, "Confirm").Bounds.Center()
			tt.Press(pt, 0)
			if kind == "replace-zone-held" {
				val.Set(t10.In(fixed))
				tt.Frame()
			}
			tt.Release(pt)
			tt.Frame()
			if confirms != 0 || !val.Peek().Equal(t10) {
				t.Fatalf("%s: focus callback failed to block DateReelPicker commit: confirms=%d val=%v", kind, confirms, val.Peek())
			}
			if kind == "close-and-reopen" && !field.Open() {
				t.Fatalf("close-and-reopen: stale commit closed newly reopened DateReelPicker")
			}
		})
	}
}

func TestDateReelPickerSetOpenIdempotentAndResponsive(t *testing.T) {
	t10 := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)

	t.Run("direct-set-open-allows-confirm", func(t *testing.T) {
		val := ui.NewSignal(t10)
		var field calendar.DateReelFieldState
		tt := testkit.New(t, func() {
			calendar.DateReelPicker(&field, val, calendar.DateReelPickerOptions{
				DateReelOptions: calendar.DateReelOptions{
					Label:  prop.Str("Schedule"),
					Layout: calendar.DateReelTime,
					Clock:  calendar.DateReelClock24,
					Today:  constTime(t10),
				},
			})
		}, testkit.WithSize(560, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		field.SetOpen(true)
		tt.Frame()
		calClick(t, tt.Tester, "Hour")
		tt.Key(0, ui.KeyDown) // 11:00
		calClick(t, tt.Tester, "Confirm")
		tt.Frame()
		if field.Open() || val.Peek().Hour() != 11 {
			t.Fatalf("direct DateReelPicker SetOpen(true) failed Confirm: open=%v val=%v", field.Open(), val.Peek())
		}
	})

	t.Run("repeated-set-open-while-open-allows-cancel-and-confirm", func(t *testing.T) {
		val := ui.NewSignal(t10)
		var field calendar.DateReelFieldState
		tt := testkit.New(t, func() {
			calendar.DateReelPicker(&field, val, calendar.DateReelPickerOptions{
				DateReelOptions: calendar.DateReelOptions{
					Label:  prop.Str("Schedule"),
					Layout: calendar.DateReelTime,
					Clock:  calendar.DateReelClock24,
					Today:  constTime(t10),
				},
			})
		}, testkit.WithSize(560, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		clickDateField(t, tt.Tester, "Schedule")
		field.SetOpen(true)
		tt.Frame()
		calClick(t, tt.Tester, "Cancel")
		tt.Frame()
		if field.Open() {
			t.Fatal("repeated DateReelPicker SetOpen(true) broke Cancel")
		}
	})
}

func TestDateReelCommitGuardsHostValueUpdates(t *testing.T) {
	t10 := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
	t14 := time.Date(2026, time.June, 15, 14, 0, 0, 0, time.UTC)
	t1402 := time.Date(2026, time.June, 15, 14, 2, 0, 0, time.UTC)

	t.Run("popover-focus-callback-updates-host-value", func(t *testing.T) {
		val := ui.NewSignal(t10)
		var field calendar.DateReelFieldState
		confirms := 0
		armed := false

		tt := testkit.New(t, func() {
			trig := calendar.DateReelPicker(&field, val, calendar.DateReelPickerOptions{
				DateReelOptions: calendar.DateReelOptions{
					Label:     prop.Str("Schedule"),
					Layout:    calendar.DateReelTime,
					Clock:     calendar.DateReelClock24,
					Today:     constTime(t10),
					OnConfirm: func(time.Time) { confirms++ },
				},
			})
			trig.OnFocus(func(focused bool) {
				if focused && armed {
					armed = false
					val.Set(t14)
				}
			})
		}, testkit.WithSize(560, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		clickDateField(t, tt.Tester, "Schedule")
		calClick(t, tt.Tester, "Hour")
		tt.Key(0, ui.KeyDown) // draft 11:00
		armed = true
		calClick(t, tt.Tester, "Confirm")
		tt.Frame()
		if confirms != 0 || !val.Peek().Equal(t14) {
			t.Fatalf("stale popover Confirm overwrote host value updated in OnFocus: confirms=%d val=%v want=%v", confirms, val.Peek(), t14)
		}
	})

	t.Run("inline-confirm-hold-host-updates-value", func(t *testing.T) {
		val := ui.NewSignal(t10)
		var state calendar.DateReelState
		confirms := 0

		tt := testkit.New(t, func() {
			calendar.DateReel(&state, val, calendar.DateReelOptions{
				Label:      prop.Str("Schedule"),
				Layout:     calendar.DateReelTime,
				Clock:      calendar.DateReelClock24,
				MinuteStep: 5,
				Today:      constTime(t10),
				OnConfirm:  func(time.Time) { confirms++ },
			})
		}, testkit.WithSize(460, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		btn := tt.MustAccessByRole(ui.RoleButton, "Confirm")
		pt := btn.Bounds.Center()
		tt.Press(pt, 0)
		val.Set(t1402)
		tt.Frame()
		tt.Release(pt)
		tt.Frame()
		if confirms != 0 || !val.Peek().Equal(t1402) {
			t.Fatalf("inline Confirm release overwrote newly written host value: confirms=%d val=%v want=%v", confirms, val.Peek(), t1402)
		}
	})
}

func TestDateReelDragSameSlotReevaluatesOnConstraintChange(t *testing.T) {
	for _, nested := range []bool{false, true} {
		t.Run(map[bool]string{false: "getter", true: "predicate"}[nested], func(t *testing.T) {
			june24 := time.Date(2026, time.June, 24, 10, 0, 0, 0, time.UTC)
			june24Day := time.Date(2026, time.June, 24, 0, 0, 0, 0, time.UTC)
			val := ui.NewSignal(june24)
			blockBefore24 := ui.NewSignal(true)
			var state calendar.DateReelState

			tt := testkit.New(t, func() {
				calendar.DateReel(&state, val, calendar.DateReelOptions{
					Label:  prop.Str("Date"),
					Layout: calendar.DateReelRelative,
					Clock:  calendar.DateReelClock24,
					Today:  constTime(june24),
					Constraints: func() calendar.DateConstraints {
						block := !nested && blockBefore24.Get()
						return calendar.DateConstraints{
							DisabledDate: func(d time.Time) bool {
								return d.Before(june24Day) && (block || nested && blockBefore24.Get())
							},
						}
					},
				})
			}, testkit.WithSize(520, 440), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.Frame()

			dayCol := tt.MustAccessByRole(ui.RoleStepper, "Day")
			pt := dayCol.Bounds.Center()
			// Drag down 1 row (to June 23, which is currently disabled -> draft stays June 24).
			tt.Press(pt, 0)
			tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y + 42})
			tt.Frame()
			if state.Draft().Day() != 24 {
				t.Fatalf("expected blocked June 23 drag to clamp draft to 24, got %v", state.Draft())
			}

			// Unblock June 23 while holding pointer in the same slot, then nudge 1px.
			blockBefore24.Set(false)
			tt.Frame()
			tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y + 43})
			tt.Frame()
			if state.Draft().Day() != 23 {
				t.Fatalf("unblocking slot during same-slot drag left stale draft %v, want June 23", state.Draft())
			}
			tt.Release(ui.Point{X: pt.X, Y: pt.Y + 43})
			tt.Frame()
		})
	}
}

func TestDateReelDateColumnRepaintsFarDraggedSlotOnConstraintChange(t *testing.T) {
	june24 := time.Date(2026, time.June, 24, 10, 0, 0, 0, time.UTC)
	june24Day := time.Date(2026, time.June, 24, 0, 0, 0, 0, time.UTC)
	val := ui.NewSignal(june24)
	block17 := ui.NewSignal(true)
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		calendar.DateReel(&state, val, calendar.DateReelOptions{
			Label:  prop.Str("Date"),
			Layout: calendar.DateReelRelative,
			Clock:  calendar.DateReelClock24,
			Today:  constTime(june24),
			Constraints: func() calendar.DateConstraints {
				b17 := block17.Get()
				return calendar.DateConstraints{
					DisabledDate: func(d time.Time) bool {
						if d.Day() == 17 {
							return b17
						}
						return d.Before(june24Day)
					},
				}
			},
		})
	}, testkit.WithSize(520, 440), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	dayCol := tt.MustAccessByRole(ui.RoleStepper, "Day")
	pt := dayCol.Bounds.Center()
	// Drag 7 rows (>5 rows from draft June 24) to June 17 and hold still.
	tt.Press(pt, 0)
	tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y + 7*42})
	tt.Frame()

	before := captureRectPixels(t, tt, dayCol.Bounds)
	block17.Set(false)
	tt.Frame()
	after := captureRectPixels(t, tt, dayCol.Bounds)
	tt.Release(ui.Point{X: pt.X, Y: pt.Y + 7*42})
	tt.Frame()
	if bytes.Equal(before, after) {
		t.Fatal("Relative day drum did not repaint displayed slot >5 rows from draft when constraints changed")
	}
}

func TestDateReelReducedMotionDragReleaseAnnouncesDraft(t *testing.T) {
	initial := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
	val := ui.NewSignal(initial)
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		calendar.DateReel(&state, val, calendar.DateReelOptions{
			Label:  prop.Str("Time"),
			Layout: calendar.DateReelTime,
			Clock:  calendar.DateReelClock24,
			Today:  constTime(initial),
		})
	}, testkit.WithSize(460, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	hour := tt.MustAccessByRole(ui.RoleStepper, "Hour")
	pt := hour.Bounds.Center()
	tt.Press(pt, 0)
	tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 42}) // 11:00
	tt.Frame()
	if state.Draft().Hour() != 11 {
		t.Fatalf("expected 11:00 during drag, got %v", state.Draft())
	}
	tt.Advance(250 * time.Millisecond)
	tt.Release(ui.Point{X: pt.X, Y: pt.Y - 42})
	tt.Frame()
	if len(tt.Announcements()) == 0 {
		t.Fatal("reduced-motion drag release dropped accessibility announcement")
	}
}

func TestDateReelPresetButtonGuardsTargetChangeWhilePressed(t *testing.T) {
	initial := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
	t12 := time.Date(2026, time.June, 15, 12, 0, 0, 0, time.UTC)
	t18 := time.Date(2026, time.June, 15, 18, 0, 0, 0, time.UTC)
	val := ui.NewSignal(initial)
	presetTime := ui.NewSignal(t12)
	presetLabel := ui.NewSignal("Noon")
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		calendar.DateReel(&state, val, calendar.DateReelOptions{
			Label:  prop.Str("Time"),
			Layout: calendar.DateReelTime,
			Clock:  calendar.DateReelClock24,
			Today:  constTime(initial),
			Presets: func() []calendar.DateReelPreset {
				return []calendar.DateReelPreset{
					{ID: "slot", Label: presetLabel.Get(), Time: presetTime.Get()},
				}
			},
		})
	}, testkit.WithSize(460, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	btn := tt.MustAccessByRole(ui.RoleButton, "Noon")
	pt := btn.Bounds.Center()
	tt.Press(pt, 0)
	presetLabel.Set("Evening")
	presetTime.Set(t18)
	tt.Frame()
	tt.Release(pt)
	tt.Frame()
	if state.Draft().Hour() != 10 {
		t.Fatalf("preset release adopted changed target while held: got %v, want 10:00", state.Draft())
	}
}

func TestDateReelPickerClearGuardsPopupSessionChange(t *testing.T) {
	t10 := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
	val := ui.NewSignal(t10)
	var field calendar.DateReelFieldState
	changes := 0

	tt := testkit.New(t, func() {
		calendar.DateReelPicker(&field, val, calendar.DateReelPickerOptions{
			DateReelOptions: calendar.DateReelOptions{
				Label:  prop.Str("Schedule"),
				Layout: calendar.DateReelTime,
				Clock:  calendar.DateReelClock24,
				Today:  constTime(t10),
			},
			Clearable: true,
			OnChange:  func(time.Time) { changes++ },
		})
	}, testkit.WithSize(560, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	clearBtn := tt.MustAccessByRole(ui.RoleButton, "Clear time")
	pt := clearBtn.Bounds.Center()
	tt.Press(pt, 0)
	// Host opens popup while Clear is held.
	field.OpenSignal().Set(true)
	tt.Frame()
	tt.Release(pt)
	tt.Frame()
	if changes != 0 || !val.Peek().Equal(t10) || !field.Open() {
		t.Fatalf("Clear release cleared value or closed newly opened popover: changes=%d val=%v open=%v", changes, val.Peek(), field.Open())
	}
}

func TestDateReelRelativeDefaultClockRefreshesAcrossMidnight(t *testing.T) {
	start := time.Date(2026, time.November, 12, 23, 0, 0, 0, time.UTC)
	val := ui.NewSignal(time.Date(2026, time.November, 12, 10, 0, 0, 0, time.UTC))
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		calendar.DateReel(&state, val, calendar.DateReelOptions{
			Label:  prop.Str("Schedule"),
			Layout: calendar.DateReelRelative,
			Clock:  calendar.DateReelClock24,
		})
	}, testkit.WithSize(520, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true), testkit.WithNow(start))
	tt.SetLocale("en")
	tt.Frame()

	dayCol := tt.MustAccessByRole(ui.RoleStepper, "Day")
	if dayCol.Value != "Today" {
		t.Fatalf("before midnight expected Day drum value Today, got %q", dayCol.Value)
	}
	tt.Advance(24 * time.Hour)
	tt.Frame()
	dayColAfter := tt.MustAccessByRole(ui.RoleStepper, "Day")
	if dayColAfter.Value == "Today" {
		t.Fatalf("after crossing midnight relative DateReel Day drum still showed Today")
	}
}

func TestDateReelHomeTracksNewVisibleDays(t *testing.T) {
	first := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	second := first.AddDate(0, 0, 1)
	initial := first.AddDate(0, 0, 1<<24)
	blockSecond := ui.NewSignal(false)
	value := ui.NewSignal(initial)
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Layout: calendar.DateReelRelative,
			Clock:  calendar.DateReelClock24,
			Today:  constTime(initial),
			Constraints: constConstraints(calendar.DateConstraints{
				Min: first,
				DisabledDate: func(day time.Time) bool {
					return day.Equal(second) && blockSecond.Get()
				},
			}),
		})
	}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "Day")
	tt.Key(0, ui.KeyPageUp)
	if got := state.Draft(); !got.Equal(initial.AddDate(0, 0, -7)) {
		t.Fatalf("PageUp selected %v", got)
	}
	tt.Key(0, ui.KeyHome)
	if got := state.Draft(); !got.Equal(first) {
		t.Fatalf("Home selected %v", got)
	}
	bounds := tt.MustAccessByRole(ui.RoleStepper, "Day").Bounds
	before := captureRectPixels(t, tt, bounds)
	blockSecond.Set(true)
	tt.Frame()
	if bytes.Equal(before, captureRectPixels(t, tt, bounds)) {
		t.Fatal("visible day did not dim after Home changed the drum origin")
	}
}

func TestDateReelDayTypeaheadUsesCurrentMonth(t *testing.T) {
	initial := calDay(2026, 3, 10)
	value := ui.NewSignal(initial)
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		calendar.DateReel(&state, value, calendar.DateReelOptions{
			Layout: calendar.DateReelCalendar,
			Clock:  calendar.DateReelClock24,
			Today:  constTime(initial),
			Constraints: constConstraints(calendar.DateConstraints{
				DisabledDate: func(day time.Time) bool { return day.Month() == time.March && day.Day() <= 6 },
			}),
		})
	}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "Day")
	tt.Type("3")
	if got := state.Draft(); !got.Equal(calDay(2026, 2, 28)) {
		t.Fatalf("first digit selected %v", got)
	}
	tt.Type("1")
	if got := state.Draft(); !got.Equal(calDay(2026, 2, 1)) {
		t.Fatalf("31 in February selected %v, want fallback to February 1", got)
	}
}

func TestDateReelDateColumnTracksDisabledDateAfterAnimationSettles(t *testing.T) {
	initial := time.Date(2026, time.June, 10, 10, 0, 0, 0, time.UTC)
	val := ui.NewSignal(initial)
	block18 := ui.NewSignal(false)
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		calendar.DateReel(&state, val, calendar.DateReelOptions{
			Label:  prop.Str("Schedule"),
			Layout: calendar.DateReelRelative,
			Clock:  calendar.DateReelClock24,
			Today:  constTime(initial),
			Constraints: func() calendar.DateConstraints {
				return calendar.DateConstraints{
					DisabledDate: func(d time.Time) bool {
						if d.Month() == time.June && d.Day() == 18 {
							return block18.Get()
						}
						return false
					},
				}
			},
		})
	}, testkit.WithSize(520, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(false))
	tt.SetLocale("en")
	tt.Frame()

	calClick(t, tt.Tester, "Day")
	tt.Key(0, ui.KeyPageDown)
	tt.Advance(time.Second)
	tt.Frame()
	if state.Draft().Day() != 17 {
		t.Fatalf("draft after PageDown = %v, want June 17", state.Draft())
	}
	if tt.Animating() {
		t.Fatal("expected Day drum animation to settle")
	}

	dayCol := tt.MustAccessByRole(ui.RoleStepper, "Day")
	before := captureRectPixels(t, tt, dayCol.Bounds)
	block18.Set(true)
	tt.Frame()
	after := captureRectPixels(t, tt, dayCol.Bounds)
	if bytes.Equal(before, after) {
		t.Fatal("Day drum did not repaint visible June 18 slot after animation settled and block18 changed")
	}

	// Also verify a long drag (>5 rows) followed by release/settle tracks newly visible day signals.
	t.Run("long-drag-then-settle", func(t *testing.T) {
		block24 := ui.NewSignal(false)
		val2 := ui.NewSignal(initial)
		var state2 calendar.DateReelState
		tt2 := testkit.New(t, func() {
			calendar.DateReel(&state2, val2, calendar.DateReelOptions{
				Label:  prop.Str("Schedule"),
				Layout: calendar.DateReelRelative,
				Clock:  calendar.DateReelClock24,
				Today:  constTime(initial),
				Constraints: func() calendar.DateConstraints {
					return calendar.DateConstraints{
						DisabledDate: func(d time.Time) bool {
							if d.Month() == time.June && d.Day() == 24 {
								return block24.Get()
							}
							return false
						},
					}
				},
			})
		}, testkit.WithSize(520, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(false))
		tt2.SetLocale("en")
		tt2.Frame()

		dayCol2 := tt2.MustAccessByRole(ui.RoleStepper, "Day")
		pt := dayCol2.Bounds.Center()
		// Drag upward 13 rows to June 23 so June 24 sits at +1 slot, pause, release and settle.
		tt2.Press(pt, 0)
		tt2.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 13*42})
		tt2.Frame()
		tt2.Advance(200 * time.Millisecond)
		tt2.Release(ui.Point{X: pt.X, Y: pt.Y - 13*42})
		tt2.Advance(time.Second)
		tt2.Frame()
		if state2.Draft().Day() != 23 {
			t.Fatalf("draft after long drag = %v, want June 23", state2.Draft())
		}
		before2 := captureRectPixels(t, tt2, dayCol2.Bounds)
		block24.Set(true)
		tt2.Frame()
		after2 := captureRectPixels(t, tt2, dayCol2.Bounds)
		if bytes.Equal(before2, after2) {
			t.Fatal("Day drum did not repaint visible June 24 slot after long drag settled")
		}
	})
}

func TestDateReelCenterPressAcrossSnapBackSettleStillAnnounces(t *testing.T) {
	initial := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
	val := ui.NewSignal(initial)
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		calendar.DateReel(&state, val, calendar.DateReelOptions{
			Label:  prop.Str("Time"),
			Layout: calendar.DateReelTime,
			Clock:  calendar.DateReelClock24,
			Today:  constTime(initial),
		})
	}, testkit.WithSize(460, 540), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(false))
	tt.SetLocale("en")
	tt.Frame()

	hour := tt.MustAccessByRole(ui.RoleStepper, "Hour")
	pt := hour.Bounds.Center()
	calClick(t, tt.Tester, "Hour")
	beforeAnn := len(tt.Announcements())

	// Drag up ~1.25 rows (52 DIP) so draft becomes 11:00 and release snaps back 0.25 row.
	tt.Press(pt, 0)
	tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 52})
	tt.Frame()
	if state.Draft().Hour() != 11 {
		t.Fatalf("draft during drag = %v, want 11:00", state.Draft())
	}
	tt.Advance(200 * time.Millisecond)
	tt.Release(ui.Point{X: pt.X, Y: pt.Y - 52})
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("expected snap-back animation after releasing 0.25 row off-center")
	}

	// Press and hold center across the moment the snap-back settles, then release at center.
	tt.Press(pt, 0)
	tt.Advance(time.Second)
	tt.Frame()
	tt.Release(pt)
	tt.Frame()

	if len(tt.Announcements()) <= beforeAnn {
		t.Fatal("holding center across snap-back settle dropped pending accessibility announcement")
	}
}

func TestDateReelDayTypeaheadAcrossMissingHour(t *testing.T) {
	loc, err := time.LoadLocation("Australia/Sydney")
	if err != nil {
		t.Fatal(err)
	}
	initial := time.Date(2022, 10, 1, 2, 30, 0, 0, loc)
	for _, layout := range []calendar.DateReelLayout{calendar.DateReelCalendar, calendar.DateReelRelative} {
		var state calendar.DateReelState
		h := testkit.New(t, func() {
			calendar.DateReel(&state, ui.NewSignal(initial), calendar.DateReelOptions{Layout: layout, Clock: calendar.DateReelClock24, Today: constTime(initial)})
		}, testkit.WithSize(520, 540), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		calClick(t, h.Tester, "Day")
		h.Type("2")
		h.Type("0")
		if got := state.Draft(); !got.Equal(initial.AddDate(0, 0, 19)) {
			t.Errorf("layout %v: October 20 draft = %v, want 02:30", layout, got)
		}
	}
}
