package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

type presetChoice struct {
	id, label string
	day       int
}

type presetForm struct {
	view        *ui.Tester
	choices     []presetChoice
	readOnly    bool
	constraints calendar.DateConstraints
	moment      time.Time
	period      calendar.DateRange
	events      int
	draftMoment func() time.Time // The range picker exposes its draft through the calendar.
}

func presetDay(day int) time.Time {
	return time.Date(2026, time.November, day, 0, 0, 0, 0, time.UTC)
}

func presetRange(day int) calendar.DateRange {
	return calendar.DateRange{Start: presetDay(day), End: presetDay(day + 1)}
}

func newPresetForm(t *testing.T, form string, choices ...presetChoice) *presetForm {
	t.Helper()
	f := &presetForm{choices: choices, moment: presetDay(4), period: presetRange(4)}
	var inline calendar.DateReelState
	popup := calendar.DateReelFieldState{Open: true}
	field := calendar.DateFieldState{Open: true}
	recordMoment := func(value time.Time) {
		f.events++
		if value != f.moment {
			t.Fatalf("callback %v preceded binding %v", value, f.moment)
		}
	}
	f.view = ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		ui.Column(c).Fill().Padding(16).Children(func() {
			if form == "range" {
				var presets []calendar.DateRangePreset
				for _, p := range f.choices {
					presets = append(presets, calendar.DateRangePreset{ID: p.id, Label: p.label, Range: presetRange(p.day)})
				}
				calendar.DateRangePicker(c, &field, &f.period, calendar.DateRangePickerOptions{
					DatePickerOptions: calendar.DatePickerOptions{Today: presetDay(4), Label: "Period", ReadOnly: f.readOnly, Constraints: f.constraints},
					Presets:           presets,
					OnChange: func(value calendar.DateRange) {
						f.events++
						if value != f.period {
							t.Fatalf("callback %v preceded binding %v", value, f.period)
						}
					},
				})
				return
			}
			o := calendar.DateReelOptions{Today: presetDay(4), Label: "Schedule", ConfirmLabel: "Apply", ReadOnly: f.readOnly, Constraints: f.constraints}
			for _, p := range f.choices {
				o.Presets = append(o.Presets, calendar.DateReelPreset{ID: p.id, Label: p.label, Time: presetDay(p.day)})
			}
			if form == "inline" {
				o.OnConfirm = recordMoment
				calendar.DateReel(c, &inline, &f.moment, o)
			} else {
				calendar.DateReelPicker(c, &popup, &f.moment, calendar.DateReelPickerOptions{DateReelOptions: o, OnChange: recordMoment})
			}
		})
	}, 960, 820)
	switch form {
	case "inline":
		f.draftMoment = inline.Draft
	case "popup":
		f.draftMoment = popup.Draft
	}
	f.view.SetLocale("en")
	return f
}

func (f *presetForm) checkDraft(t *testing.T, day int) {
	t.Helper()
	if f.moment != presetDay(4) || f.period != presetRange(4) || f.events != 0 {
		t.Fatalf("preset committed before Apply: moment=%v range=%v callbacks=%d", f.moment, f.period, f.events)
	}
	if f.draftMoment != nil {
		if got := f.draftMoment(); got != presetDay(day) {
			t.Fatalf("draft = %v, want %v", got, presetDay(day))
		}
		return
	}
	for d := day - 1; d <= day+2; d++ {
		cell, ok := f.view.AccessByRole(ui.RoleButton, presetDay(d).Format("January 2, 2006"))
		if !ok || cell.Checked != (d == day || d == day+1) {
			t.Fatalf("day %d selected=%t present=%t, want range %d–%d", d, cell.Checked, ok, day, day+1)
		}
	}
}

func (f *presetForm) apply(t *testing.T, day int) {
	t.Helper()
	calClick(t, f.view, "Apply")
	if f.events != 1 {
		t.Fatalf("Apply called back %d times", f.events)
	}
	if f.draftMoment == nil {
		if f.period != presetRange(day) {
			t.Fatalf("committed range = %v, want %v", f.period, presetRange(day))
		}
	} else if f.moment != presetDay(day) {
		t.Fatalf("committed moment = %v, want %v", f.moment, presetDay(day))
	}
}

func TestPresetReleaseUsesCurrentOwner(t *testing.T) {
	for _, form := range []string{"inline", "popup", "range"} {
		for _, tc := range []struct {
			name, firstID, before, after string
			wantDraft                    int
		}{
			{"anonymous-to-named", "first", "", "preset-1", 4},
			{"named-to-anonymous", "first", "preset-1", "", 4},
			{"same-position", "first", "", "", 18},
			{"same-id", "", "0", "0", 18},
			{"second-occurrence", "夜班 2", "夜班 2", "夜班 2", 18},
			{"read-only", "first", "work", "work", 4},
			{"blocked", "first", "work", "work", 4},
		} {
			t.Run(form+"/"+tc.name, func(t *testing.T) {
				f := newPresetForm(t, form, presetChoice{tc.firstID, "First", 8}, presetChoice{tc.before, "Later", 6})
				button, ok := f.view.AccessByRole(ui.RoleButton, "Later")
				if !ok {
					t.Fatal("missing Later button")
				}
				x, y := button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2
				f.view.Press(x, y)
				f.choices[1] = presetChoice{tc.after, "Later", 18}
				f.readOnly = tc.name == "read-only"
				if tc.name == "blocked" {
					f.constraints.Max = presetDay(12)
				}
				f.view.Release(x, y)
				f.checkDraft(t, tc.wantDraft)

				f.readOnly, f.constraints = false, calendar.DateConstraints{}
				f.view.Frame()
				calClick(t, f.view, "Later")
				f.checkDraft(t, 18)
				f.apply(t, 18)
			})
		}
	}
}

func TestPresetKeyboardFocusFollowsOccurrence(t *testing.T) {
	for _, form := range []string{"inline", "popup", "range"} {
		t.Run(form, func(t *testing.T) {
			f := newPresetForm(t, form,
				presetChoice{"", "Morning", 6}, presetChoice{"preset-0", "Evening", 8},
				presetChoice{"", "Weekend", 10}, presetChoice{"work", "First shift", 12},
				presetChoice{"work", "Second shift", 14})
			calClick(t, f.view, "Morning")
			f.checkDraft(t, 6)
			for _, p := range f.choices[1:] {
				f.view.Key(0, ui.KeyTab)
				if !f.view.Focused(p.label) {
					t.Fatalf("Tab missed %q", p.label)
				}
				f.view.Key(0, ui.KeySpace)
				f.checkDraft(t, p.day)
			}

			// The second shift moves but remains the second occurrence of its ID.
			f.choices = []presetChoice{{"work", "First shift", 12}, {"work", "Late shift", 18}, {"other", "Weekend", 10}}
			f.view.Frame()
			if !f.view.Focused("Late shift") {
				t.Fatal("second shift lost focus when it moved")
			}
			f.view.Key(0, ui.KeyEnter)
			f.checkDraft(t, 18)
			f.apply(t, 18)
		})
	}
}

func TestPresetFocusAcrossHostUpdates(t *testing.T) {
	for _, form := range []string{"inline", "popup", "range"} {
		t.Run(form, func(t *testing.T) {
			f := newPresetForm(t, form, presetChoice{"work", "Work", 6}, presetChoice{"", "Lunch", 8}, presetChoice{"end", "End", 10})
			calClick(t, f.view, "Work")
			f.choices = []presetChoice{{"", "Early", 12}, {"", "Lunch", 14}, {"work", "Work", 16}}
			f.view.Frame()
			if !f.view.Focused("Work") {
				t.Fatal("named preset lost focus when moved")
			}
			f.view.Key(0, ui.KeySpace)
			f.checkDraft(t, 16)

			calClick(t, f.view, "Lunch")
			f.choices[0].id = "early"
			f.choices[1] = presetChoice{"", "Noon", 18}
			f.view.Frame()
			if !f.view.Focused("Noon") {
				t.Fatal("anonymous preset lost focus when an earlier slot gained an ID")
			}
			f.view.Key(0, ui.KeyEnter)
			f.checkDraft(t, 18)
			f.apply(t, 18)
		})
	}
}
