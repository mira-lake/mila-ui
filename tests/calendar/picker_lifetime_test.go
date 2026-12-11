package calendar_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func clickDateField(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	field, ok := tt.AccessByRole(ui.RolePopUpButton, label)
	if !ok {
		t.Fatalf("missing date field %q", label)
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
}

func TestCalendarFieldDiscardsUnavailableDraft(t *testing.T) {
	for _, form := range []string{"date", "range"} {
		for _, cause := range []string{"disabled", "ancestor", "late-ancestor", "late-release", "hidden", "unmounted", "window", "replaced"} {
			t.Run(form+"/"+cause, func(t *testing.T) { testCalendarFieldUnavailable(t, form, cause) })
		}
	}
}

func testCalendarFieldUnavailable(t *testing.T, form, cause string) {
	today := calDay(2026, 11, 12)
	original := calendar.DateRange{Start: today, End: today}
	day := ui.NewSignal(today)
	period := ui.NewSignal(original)
	var originalState, nextState calendar.DateFieldState
	stateSig := ui.NewSignal(&originalState)
	events := 0
	unavailable := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		route := ui.Column().Style(s.Padding(16))
		if cause == "hidden" {
			route.Hidden(unavailable)
		}
		if cause == "ancestor" {
			route.Disabled(unavailable)
		}
		route.Children(func() {
			renderField := func() {
				o := calendar.DatePickerOptions{
					Label:        "Due",
					Today:        today,
					Confirm:      true,
					StateFunc:    stateSig.Get,
					DisabledFunc: func() bool { return unavailable.Get() && cause == "disabled" },
				}
				if form == "date" {
					o.OnChange = func(time.Time) { events++ }
					calendar.DatePicker(&originalState, day, o)
				} else {
					calendar.DateRangePicker(&originalState, period, calendar.DateRangePickerOptions{
						Label:        o.Label,
						Today:        o.Today,
						StateFunc:    stateSig.Get,
						DisabledFunc: o.DisabledFunc,
						OnChange:     func(calendar.DateRange) { events++ },
					})
				}
			}
			if cause == "unmounted" {
				ui.Show(func() bool { return !unavailable.Get() }, renderField)
			} else {
				renderField()
			}
		})
		if cause == "late-ancestor" || cause == "late-release" {
			route.Disabled(unavailable)
		}
	}, testkit.WithSize(500, 650), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("zh-Hans")
	clickDateField(t, tt.Tester, "Due")
	if form == "range" {
		calClick(t, tt.Tester, "2026年11月14日")
	}
	calClick(t, tt.Tester, "2026年11月17日")
	apply, ok := tt.AccessByRole(ui.RoleButton, "确定")
	if !ok || !originalState.Open() || day.Peek() != today || period.Peek() != original || events != 0 {
		t.Fatalf("candidate setup failed: popup=%t day=%v period=%v events=%d", originalState.Open(), day.Peek(), period.Peek(), events)
	}
	pt := ui.Point{X: apply.Bounds.X + apply.Bounds.W/2, Y: apply.Bounds.Y + apply.Bounds.H/2}

	if cause == "late-release" {
		tt.Press(pt, 0)
	}
	unavailable.Set(true)
	switch cause {
	case "late-release":
		tt.Release(pt)
	case "window":
		tt.SetWindowHidden(true)
	case "replaced":
		stateSig.Set(&nextState)
	}
	tt.Frame()
	tt.Frame()
	if originalState.Open() {
		t.Error("unavailable field did not close")
	}
	if cause == "window" {
		tt.SetWindowHidden(false)
	}
	tt.ClickAt(pt)
	if originalState.Open() || events != 0 || day.Peek() != today || period.Peek() != original {
		t.Errorf("unavailable field retained or adopted its draft: open=%t day=%v period=%v events=%d",
			originalState.Open(), day.Peek(), period.Peek(), events)
	}

	unavailable.Set(false)
	stateSig.Set(&originalState)
	tt.Frame()
	tt.Frame()
	if _, visible := tt.AccessByRole(ui.RolePopup, "Due"); visible {
		t.Error("restoring the host resurrected the old popup")
	}
	tt.ClickAt(pt)
	if originalState.Open() || events != 0 || day.Peek() != today || period.Peek() != original {
		t.Fatalf("restoring the host retained or adopted the discarded draft: open=%t day=%v period=%v events=%d",
			originalState.Open(), day.Peek(), period.Peek(), events)
	}

	latest := today.AddDate(0, 0, 7)
	day.Set(latest)
	period.Set(calendar.DateRange{Start: latest, End: latest})
	tt.Frame()
	clickDateField(t, tt.Tester, "Due")
	calClick(t, tt.Tester, "确定")
	if originalState.Open() || day.Peek() != latest || period.Peek().Start != latest || period.Peek().End != latest || events != 1 {
		t.Fatalf("reopened field did not start from the latest binding: open=%t day=%v period=%v events=%d",
			originalState.Open(), day.Peek(), period.Peek(), events)
	}
}

func TestDateReelPickerDiscardsUnavailableDraft(t *testing.T) {
	for _, cause := range []string{"disabled", "ancestor", "late-ancestor", "late-release", "hidden", "unmounted", "window", "replaced"} {
		t.Run(cause, func(t *testing.T) {
			today := calDay(2026, 11, 12).Add(10 * time.Hour)
			value := ui.NewSignal(today)
			var originalState, nextState calendar.DateReelFieldState
			stateSig := ui.NewSignal(&originalState)
			confirmed, changed, canceled := 0, 0, 0
			unavailable := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				route := ui.Column().Style(s.Padding(16))
				if cause == "hidden" {
					route.Hidden(unavailable)
				}
				if cause == "ancestor" {
					route.Disabled(unavailable)
				}
				route.Children(func() {
					renderField := func() {
						calendar.DateReelPicker(&originalState, value, calendar.DateReelPickerOptions{
							DateReelOptions: calendar.DateReelOptions{
								Label:        "Publish",
								ConfirmLabel: "Save time",
								Today:        today,
								ReduceMotion: true,
								DisabledFunc: func() bool { return unavailable.Get() && cause == "disabled" },
								OnConfirm:    func(time.Time) { confirmed++ },
								OnCancel:     func() { canceled++ },
								Presets:      []calendar.DateReelPreset{{ID: "later", Label: "Later", Time: today.Add(2 * time.Hour)}},
							},
							FieldStateFunc: stateSig.Get,
							OnChange:       func(time.Time) { changed++ },
						})
					}
					if cause == "unmounted" {
						ui.Show(func() bool { return !unavailable.Get() }, renderField)
					} else {
						renderField()
					}
				})
				if cause == "late-ancestor" || cause == "late-release" {
					route.Disabled(unavailable)
				}
			}, testkit.WithSize(640, 680), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			clickDateField(t, tt.Tester, "Publish")
			calClick(t, tt.Tester, "Later")
			save, ok := tt.AccessByRole(ui.RoleButton, "Save time")
			if !ok || !originalState.Open() || value.Peek() != today || originalState.Draft() != today.Add(2*time.Hour) {
				t.Fatalf("candidate setup failed: popup=%t value=%v draft=%v", originalState.Open(), value.Peek(), originalState.Draft())
			}
			pt := ui.Point{X: save.Bounds.X + save.Bounds.W/2, Y: save.Bounds.Y + save.Bounds.H/2}
			if cause == "late-release" {
				tt.Press(pt, 0)
			}
			unavailable.Set(true)
			switch cause {
			case "late-release":
				tt.Release(pt)
			case "window":
				tt.SetWindowHidden(true)
			case "replaced":
				stateSig.Set(&nextState)
			}
			tt.Frame()
			tt.Frame()
			if originalState.Open() || !originalState.Draft().IsZero() {
				t.Errorf("unavailable DateReelPicker retained its popup or draft: open=%t draft=%v", originalState.Open(), originalState.Draft())
			}
			if cause == "window" {
				tt.SetWindowHidden(false)
			}
			tt.ClickAt(pt)
			unavailable.Set(false)
			stateSig.Set(&originalState)
			tt.Frame()
			tt.Frame()
			if _, visible := tt.AccessByRole(ui.RolePopup, "Publish"); visible {
				t.Error("restoring the host resurrected the DateReelPicker popup")
			}
			tt.ClickAt(pt)
			if originalState.Open() || value.Peek() != today || confirmed != 0 || changed != 0 || canceled != 0 {
				t.Fatalf("unavailability adopted or canceled the reel draft: open=%t value=%v callbacks=%d/%d/%d",
					originalState.Open(), value.Peek(), confirmed, changed, canceled)
			}
			latest := today.Add(3 * time.Hour)
			value.Set(latest)
			tt.Frame()
			clickDateField(t, tt.Tester, "Publish")
			calClick(t, tt.Tester, "Save time")
			if originalState.Open() || value.Peek() != latest || confirmed != 1 || changed != 1 || canceled != 0 {
				t.Fatalf("reopened DateReelPicker did not confirm the latest binding: open=%t value=%v callbacks=%d/%d/%d",
					originalState.Open(), value.Peek(), confirmed, changed, canceled)
			}
		})
	}
}

func TestCalendarFieldApplyClosesBeforeHostCallback(t *testing.T) {
	today := calDay(2026, 11, 12)
	latest := today.AddDate(0, 0, 7)
	day := ui.NewSignal(today)
	var state calendar.DateFieldState
	events := 0
	tt := testkit.New(t, func() {
		calendar.DatePicker(&state, day, calendar.DatePickerOptions{
			Label: "Due", Today: today, Confirm: true,
			OnChange: func(d time.Time) {
				events++
				if state.Open() || day.Peek() != d {
					t.Errorf("OnChange saw open=%t day=%v while adopting %v", state.Open(), day.Peek(), d)
				}
				if events == 1 {
					day.Set(latest)
					state.SetOpen(true)
				}
			},
		})
	}, testkit.WithSize(500, 650), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("zh-Hans")
	clickDateField(t, tt.Tester, "Due")
	calClick(t, tt.Tester, "2026年11月17日")
	calClick(t, tt.Tester, "确定")
	if !state.Open() || day.Peek() != latest || events != 1 {
		t.Fatalf("OnChange could not reopen from the new host value: open=%t day=%v events=%d", state.Open(), day.Peek(), events)
	}
	calClick(t, tt.Tester, "确定")
	if state.Open() || day.Peek() != latest || events != 2 {
		t.Fatalf("reentrant reopen retained a stale candidate: open=%t day=%v events=%d", state.Open(), day.Peek(), events)
	}
}

func TestCalendarFieldReplacementRejectsPreviousApplyRelease(t *testing.T) {
	today := calDay(2026, 11, 12)
	day := ui.NewSignal(today)
	var first, next calendar.DateFieldState
	stateSig := ui.NewSignal(&first)
	events := 0
	tt := testkit.New(t, func() {
		calendar.DatePicker(&first, day, calendar.DatePickerOptions{
			Label: "Due", Today: today, Confirm: true, StateFunc: stateSig.Get,
			OnChange: func(time.Time) { events++ },
		})
	}, testkit.WithSize(500, 650), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("zh-Hans")
	clickDateField(t, tt.Tester, "Due")
	calClick(t, tt.Tester, "2026年11月17日")
	apply, ok := tt.AccessByRole(ui.RoleButton, "确定")
	if !ok {
		t.Fatal("missing the first state's Apply")
	}
	pt := ui.Point{X: apply.Bounds.X + apply.Bounds.W/2, Y: apply.Bounds.Y + apply.Bounds.H/2}
	tt.Press(pt, 0)
	next.SetOpen(true)
	stateSig.Set(&next)
	tt.Release(pt)
	if first.Open() || !next.Open() || day.Peek() != today || events != 0 {
		t.Fatalf("old Apply release crossed state ownership: first=%t next=%t day=%v events=%d", first.Open(), next.Open(), day.Peek(), events)
	}
	calClick(t, tt.Tester, "确定")
	if next.Open() || day.Peek() != today || events != 1 {
		t.Fatalf("replacement could not adopt its own seed: open=%t day=%v events=%d", next.Open(), day.Peek(), events)
	}
}

func TestCalendarFieldStartsOpenWithHostValue(t *testing.T) {
	today := calDay(2026, 11, 12)
	day := ui.NewSignal(today)
	var state calendar.DateFieldState
	state.SetOpen(true)
	events := 0
	tt := testkit.New(t, func() {
		calendar.DatePicker(&state, day, calendar.DatePickerOptions{
			Label: "Due", Today: today, Confirm: true, OnChange: func(time.Time) { events++ },
		})
	}, testkit.WithSize(500, 650), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("zh-Hans")
	if _, visible := tt.AccessByRole(ui.RolePopup, "Due"); !state.Open() || !visible || events != 0 {
		t.Fatalf("first-frame Open did not show the mounted field: open=%t popup=%t callbacks=%d", state.Open(), visible, events)
	}
	calClick(t, tt.Tester, "确定")
	if state.Open() || day.Peek() != today || events != 1 {
		t.Fatalf("initial popup did not adopt the bound seed: open=%t day=%v events=%d", state.Open(), day.Peek(), events)
	}
}
