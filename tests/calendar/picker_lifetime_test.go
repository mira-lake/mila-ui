package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func clickDateField(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	field, ok := tt.AccessByRole(ui.RolePopUpButton, label)
	if !ok {
		t.Fatalf("missing date field %q", label)
	}
	tt.ClickAt(field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2)
}

func TestCalendarFieldDiscardsUnavailableDraft(t *testing.T) {
	for _, form := range []string{"date", "range"} {
		for _, cause := range []string{"disabled", "ancestor", "late-ancestor", "late-release", "hidden", "unmounted", "window", "replaced"} {
			t.Run(form+"/"+cause, func(t *testing.T) { testCalendarFieldUnavailable(t, form, cause) })
		}
	}
}

func testCalendarFieldUnavailable(t *testing.T, form, cause string) {
	day := calDay(2026, 11, 12)
	period := calendar.DateRange{Start: day, End: day}
	today, original := day, period
	var originalState, nextState calendar.DateFieldState
	state := &originalState
	events := 0
	unavailable := false
	tt := ui.NewTester(func(c *ui.Context) {
		route := ui.Column(c).Padding(16).
			Hidden(unavailable && cause == "hidden").
			Disabled(unavailable && cause == "ancestor")
		route.Children(func() {
			if unavailable && cause == "unmounted" {
				return
			}
			o := calendar.DatePickerOptions{
				Label: "Due", Today: today, Confirm: true, Disabled: unavailable && cause == "disabled",
			}
			c.Key("date")
			if form == "date" {
				o.OnChange = func(time.Time) { events++ }
				calendar.DatePicker(c, state, &day, o)
			} else {
				calendar.DateRangePicker(c, state, &period, calendar.DateRangePickerOptions{
					Label: o.Label, Today: o.Today, Disabled: o.Disabled, OnChange: func(calendar.DateRange) { events++ },
				})
			}
		})
		if cause == "late-ancestor" || cause == "late-release" {
			route.Disabled(unavailable)
		}
	}, 500, 650)
	clickDateField(t, tt, "Due")
	if form == "range" {
		calClick(t, tt, "November 14, 2026")
	}
	calClick(t, tt, "November 17, 2026")
	apply, ok := tt.AccessByRole(ui.RoleButton, "确定")
	if !ok || !originalState.Open || day != today || period != original || events != 0 {
		t.Fatalf("candidate setup failed: popup=%t day=%v period=%v events=%d", originalState.Open, day, period, events)
	}
	x, y := apply.Bounds.X+apply.Bounds.W/2, apply.Bounds.Y+apply.Bounds.H/2

	if cause == "late-release" {
		tt.Press(x, y)
	}
	unavailable = true
	switch cause {
	case "late-release":
		tt.Release(x, y)
	case "window":
		tt.SetWindowHidden(true)
	case "replaced":
		state = &nextState
	}
	tt.Frame()
	tt.Frame()
	if originalState.Open {
		t.Error("unavailable field did not close")
	}
	if cause == "window" {
		tt.SetWindowHidden(false)
	}
	tt.ClickAt(x, y)
	if originalState.Open || events != 0 || day != today || period != original {
		t.Errorf("unavailable field retained or adopted its draft: open=%t day=%v period=%v events=%d",
			originalState.Open, day, period, events)
	}

	unavailable, state = false, &originalState
	tt.Frame()
	if _, visible := tt.AccessByRole(ui.RolePopup, "Due"); visible {
		t.Error("restoring the host resurrected the old popup")
	}
	tt.ClickAt(x, y)
	if originalState.Open || events != 0 || day != today || period != original {
		t.Fatalf("restoring the host retained or adopted the discarded draft: open=%t day=%v period=%v events=%d",
			originalState.Open, day, period, events)
	}

	latest := today.AddDate(0, 0, 7)
	day, period = latest, calendar.DateRange{Start: latest, End: latest}
	tt.Frame()
	clickDateField(t, tt, "Due")
	calClick(t, tt, "确定")
	if originalState.Open || day != latest || period.Start != latest || period.End != latest || events != 1 {
		t.Fatalf("reopened field did not start from the latest binding: open=%t day=%v period=%v events=%d",
			originalState.Open, day, period, events)
	}
}

func TestDateReelPickerDiscardsUnavailableDraft(t *testing.T) {
	for _, cause := range []string{"disabled", "ancestor", "late-ancestor", "late-release", "hidden", "unmounted", "window", "replaced"} {
		t.Run(cause, func(t *testing.T) {
			today := calDay(2026, 11, 12).Add(10 * time.Hour)
			value := today
			var originalState, nextState calendar.DateReelFieldState
			state := &originalState
			confirmed, changed, canceled := 0, 0, 0
			unavailable := false
			tt := ui.NewTester(func(c *ui.Context) {
				route := ui.Column(c).Padding(16).
					Hidden(unavailable && cause == "hidden").
					Disabled(unavailable && cause == "ancestor")
				route.Children(func() {
					if unavailable && cause == "unmounted" {
						return
					}
					calendar.DateReelPicker(c.Key("date"), state, &value, calendar.DateReelPickerOptions{
						DateReelOptions: calendar.DateReelOptions{
							Label: "Publish", ConfirmLabel: "Save time", Today: today, ReduceMotion: true,
							Disabled:  unavailable && cause == "disabled",
							OnConfirm: func(time.Time) { confirmed++ }, OnCancel: func() { canceled++ },
							Presets: []calendar.DateReelPreset{{ID: "later", Label: "Later", Time: today.Add(2 * time.Hour)}},
						},
						OnChange: func(time.Time) { changed++ },
					})
				})
				if cause == "late-ancestor" || cause == "late-release" {
					route.Disabled(unavailable)
				}
			}, 640, 680)
			tt.SetLocale("en")
			clickDateField(t, tt, "Publish")
			calClick(t, tt, "Later")
			save, ok := tt.AccessByRole(ui.RoleButton, "Save time")
			if !ok || !originalState.Open || value != today || originalState.Draft() != today.Add(2*time.Hour) {
				t.Fatalf("candidate setup failed: popup=%t value=%v draft=%v", originalState.Open, value, originalState.Draft())
			}
			x, y := save.Bounds.X+save.Bounds.W/2, save.Bounds.Y+save.Bounds.H/2
			if cause == "late-release" {
				tt.Press(x, y)
			}
			unavailable = true
			switch cause {
			case "late-release":
				tt.Release(x, y)
			case "window":
				tt.SetWindowHidden(true)
			case "replaced":
				state = &nextState
			}
			tt.Frame()
			tt.Frame()
			if originalState.Open || !originalState.Draft().IsZero() {
				t.Errorf("unavailable DateReelPicker retained its popup or draft: open=%t draft=%v", originalState.Open, originalState.Draft())
			}
			if cause == "window" {
				tt.SetWindowHidden(false)
			}
			tt.ClickAt(x, y)
			unavailable, state = false, &originalState
			tt.Frame()
			if _, visible := tt.AccessByRole(ui.RolePopup, "Publish"); visible {
				t.Error("restoring the host resurrected the DateReelPicker popup")
			}
			tt.ClickAt(x, y)
			if originalState.Open || value != today || confirmed != 0 || changed != 0 || canceled != 0 {
				t.Fatalf("unavailability adopted or canceled the reel draft: open=%t value=%v callbacks=%d/%d/%d",
					originalState.Open, value, confirmed, changed, canceled)
			}
			latest := today.Add(3 * time.Hour)
			value = latest
			tt.Frame()
			clickDateField(t, tt, "Publish")
			calClick(t, tt, "Save time")
			if originalState.Open || value != latest || confirmed != 1 || changed != 1 || canceled != 0 {
				t.Fatalf("reopened DateReelPicker did not confirm the latest binding: open=%t value=%v callbacks=%d/%d/%d",
					originalState.Open, value, confirmed, changed, canceled)
			}
		})
	}
}

func TestCalendarFieldApplyClosesBeforeHostCallback(t *testing.T) {
	today := calDay(2026, 11, 12)
	day, latest := today, today.AddDate(0, 0, 7)
	var state calendar.DateFieldState
	events := 0
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DatePicker(c, &state, &day, calendar.DatePickerOptions{
			Label: "Due", Today: today, Confirm: true,
			OnChange: func(d time.Time) {
				events++
				if state.Open || day != d {
					t.Errorf("OnChange saw open=%t day=%v while adopting %v", state.Open, day, d)
				}
				if events == 1 {
					day = latest
					state.Open = true
				}
			},
		})
	}, 500, 650)
	clickDateField(t, tt, "Due")
	calClick(t, tt, "November 17, 2026")
	calClick(t, tt, "确定")
	if !state.Open || day != latest || events != 1 {
		t.Fatalf("OnChange could not reopen from the new host value: open=%t day=%v events=%d", state.Open, day, events)
	}
	calClick(t, tt, "确定")
	if state.Open || day != latest || events != 2 {
		t.Fatalf("reentrant reopen retained a stale candidate: open=%t day=%v events=%d", state.Open, day, events)
	}
}

func TestCalendarFieldReplacementRejectsPreviousApplyRelease(t *testing.T) {
	today := calDay(2026, 11, 12)
	day := today
	var first, next calendar.DateFieldState
	state := &first
	events := 0
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DatePicker(c.Key("due"), state, &day, calendar.DatePickerOptions{
			Label: "Due", Today: today, Confirm: true, OnChange: func(time.Time) { events++ },
		})
	}, 500, 650)
	clickDateField(t, tt, "Due")
	calClick(t, tt, "November 17, 2026")
	apply, ok := tt.AccessByRole(ui.RoleButton, "确定")
	if !ok {
		t.Fatal("missing the first state's Apply")
	}
	x, y := apply.Bounds.X+apply.Bounds.W/2, apply.Bounds.Y+apply.Bounds.H/2
	tt.Press(x, y)
	state, next.Open = &next, true
	tt.Release(x, y)
	if first.Open || !next.Open || day != today || events != 0 {
		t.Fatalf("old Apply release crossed state ownership: first=%t next=%t day=%v events=%d", first.Open, next.Open, day, events)
	}
	calClick(t, tt, "确定")
	if next.Open || day != today || events != 1 {
		t.Fatalf("replacement could not adopt its own seed: open=%t day=%v events=%d", next.Open, day, events)
	}
}

func TestCalendarFieldStartsOpenWithHostValue(t *testing.T) {
	today := calDay(2026, 11, 12)
	day := today
	state := calendar.DateFieldState{Open: true}
	events := 0
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.DatePicker(c.Key("due"), &state, &day, calendar.DatePickerOptions{
			Label: "Due", Today: today, Confirm: true, OnChange: func(time.Time) { events++ },
		})
	}, 500, 650)
	if _, visible := tt.AccessByRole(ui.RolePopup, "Due"); !state.Open || !visible || events != 0 {
		t.Fatalf("first-frame Open did not show the mounted field: open=%t popup=%t callbacks=%d", state.Open, visible, events)
	}
	calClick(t, tt, "确定")
	if state.Open || day != today || events != 1 {
		t.Fatalf("initial popup did not adopt the bound seed: open=%t day=%v events=%d", state.Open, day, events)
	}
}
