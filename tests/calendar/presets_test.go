package calendar_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type presetChoice struct {
	id, label string
	day       int
}

type presetForm struct {
	view        *testkit.Harness
	choices     *ui.Signal[[]presetChoice]
	readOnly    *ui.Signal[bool]
	constraints *ui.Signal[calendar.DateConstraints]
	moment      *ui.Signal[time.Time]
	period      *ui.Signal[calendar.DateRange]
	events      int
	draftMoment func() time.Time
}

func presetDay(day int) time.Time {
	return time.Date(2026, time.November, day, 0, 0, 0, 0, time.UTC)
}

func presetRange(day int) calendar.DateRange {
	return calendar.DateRange{Start: presetDay(day), End: presetDay(day + 1)}
}

func newPresetForm(t *testing.T, form string, choices ...presetChoice) *presetForm {
	t.Helper()
	f := &presetForm{
		choices:     ui.NewSignalFunc(slices.Clone(choices), nil),
		readOnly:    ui.NewSignal(false),
		constraints: ui.NewSignalFunc(calendar.DateConstraints{}, nil),
		moment:      ui.NewSignal(presetDay(4)),
		period:      ui.NewSignal(presetRange(4)),
	}
	var inline calendar.DateReelState
	var popup calendar.DateReelFieldState
	popup.SetOpen(true)
	var field calendar.DateFieldState
	field.SetOpen(true)

	recordMoment := func(value time.Time) {
		f.events++
		if value != f.moment.Peek() {
			t.Fatalf("callback %v preceded binding %v", value, f.moment.Peek())
		}
	}
	f.view = testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			if form == "range" {
				calendar.DateRangePicker(&field, f.period, calendar.DateRangePickerOptions{
					Today:       constTime(presetDay(4)),
					Label:       prop.Str("Period"),
					ReadOnly:    f.readOnly.Get,
					Constraints: f.constraints.Get,
					Presets: func() []calendar.DateRangePreset {
						cs := f.choices.Get()
						presets := make([]calendar.DateRangePreset, len(cs))
						for i, p := range cs {
							presets[i] = calendar.DateRangePreset{ID: p.id, Label: p.label, Range: presetRange(p.day)}
						}
						return presets
					},
					OnChange: func(value calendar.DateRange) {
						f.events++
						if value != f.period.Peek() {
							t.Fatalf("callback %v preceded binding %v", value, f.period.Peek())
						}
					},
				})
				return
			}
			o := calendar.DateReelOptions{
				Today:        constTime(presetDay(4)),
				Label:        prop.Str("Schedule"),
				ConfirmLabel: prop.Str("Apply"),
				ReadOnly:     f.readOnly.Get,
				Constraints:  f.constraints.Get,
				Presets: func() []calendar.DateReelPreset {
					cs := f.choices.Get()
					presets := make([]calendar.DateReelPreset, len(cs))
					for i, p := range cs {
						presets[i] = calendar.DateReelPreset{ID: p.id, Label: p.label, Time: presetDay(p.day)}
					}
					return presets
				},
			}
			if form == "inline" {
				o.OnConfirm = recordMoment
				calendar.DateReel(&inline, f.moment, o)
			} else {
				calendar.DateReelPicker(&popup, f.moment, calendar.DateReelPickerOptions{DateReelOptions: o, OnChange: recordMoment})
			}
		})
	}, testkit.WithSize(960, 820), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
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
	if f.moment.Peek() != presetDay(4) || f.period.Peek() != presetRange(4) || f.events != 0 {
		t.Fatalf("preset committed before Apply: moment=%v range=%v callbacks=%d", f.moment.Peek(), f.period.Peek(), f.events)
	}
	if f.draftMoment != nil {
		if got := f.draftMoment(); got != presetDay(day) {
			t.Fatalf("draft = %v, want %v", got, presetDay(day))
		}
		return
	}
	for d := day - 1; d <= day+2; d++ {
		cell, ok := f.view.AccessByRole(ui.RoleButton, presetDay(d).Format("January 2, 2006"))
		if !ok || cell.Selected != (d == day || d == day+1) {
			t.Fatalf("day %d selected=%t present=%t, want range %d–%d", d, cell.Selected, ok, day, day+1)
		}
	}
}

func (f *presetForm) apply(t *testing.T, day int) {
	t.Helper()
	calClick(t, f.view.Tester, "Apply")
	if f.events != 1 {
		t.Fatalf("Apply called back %d times", f.events)
	}
	if f.draftMoment == nil {
		if f.period.Peek() != presetRange(day) {
			t.Fatalf("committed range = %v, want %v", f.period.Peek(), presetRange(day))
		}
	} else if f.moment.Peek() != presetDay(day) {
		t.Fatalf("committed moment = %v, want %v", f.moment.Peek(), presetDay(day))
	}
}

func TestDateRangePresetTracksUniqueDraftMatch(t *testing.T) {
	early, late := presetChoice{"work", "Shift", 4}, presetChoice{"work", "Shift", 8}
	f := newPresetForm(t, "range", late, early)
	check := func(want ...bool) {
		t.Helper()
		var checked []bool
		for _, btn := range f.view.AccessAll() {
			if btn.Role == ui.RoleButton && btn.Name == "Shift" {
				checked = append(checked, btn.Checked)
			}
		}
		if !slices.Equal(checked, want) {
			t.Fatalf("same-label preset states = %v, want %v", checked, want)
		}
	}
	check(false, true)
	calClick(t, f.view.Tester, "Shift") // First occurrence.
	check(true, false)
	f.checkDraft(t, 8)

	calClick(t, f.view.Tester, "November 4, 2026")
	check(false, false)
	calClick(t, f.view.Tester, "November 5, 2026")
	check(false, true)

	f.choices.Set([]presetChoice{early, early})
	f.view.Frame()
	check(false, false)
	f.choices.Set([]presetChoice{early, late})
	f.view.Frame()
	check(true, false)
	f.checkDraft(t, 4)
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
				btn, ok := f.view.AccessByRole(ui.RoleButton, "Later")
				if !ok {
					t.Fatal("missing Later button")
				}
				pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
				f.view.Press(pt, 0)
				nextChoices := slices.Clone(f.choices.Peek())
				nextChoices[1] = presetChoice{tc.after, "Later", 18}
				f.choices.Set(nextChoices)
				f.readOnly.Set(tc.name == "read-only")
				if tc.name == "blocked" {
					f.constraints.Set(calendar.DateConstraints{Max: presetDay(12)})
				}
				f.view.Release(pt)
				f.checkDraft(t, tc.wantDraft)

				f.readOnly.Set(false)
				f.constraints.Set(calendar.DateConstraints{})
				f.view.Frame()
				calClick(t, f.view.Tester, "Later")
				f.checkDraft(t, 18)
				f.apply(t, 18)
			})
		}
	}
}

func TestPresetKeyboardFocusFollowsOccurrence(t *testing.T) {
	for _, form := range []string{"inline", "popup", "range"} {
		t.Run(form, func(t *testing.T) {
			initial := []presetChoice{
				{"", "Morning", 6}, {"preset-0", "Evening", 8},
				{"", "Weekend", 10}, {"work", "First shift", 12},
				{"work", "Second shift", 14},
			}
			f := newPresetForm(t, form, initial...)
			calClick(t, f.view.Tester, "Morning")
			f.checkDraft(t, 6)
			for _, p := range initial[1:] {
				f.view.Key(0, ui.KeyTab)
				if !f.view.Focused(p.label) {
					t.Fatalf("Tab missed %q", p.label)
				}
				f.view.Key(0, ui.KeySpace)
				f.checkDraft(t, p.day)
			}

			// The second shift moves but remains the second occurrence of its ID.
			f.choices.Set([]presetChoice{{"work", "First shift", 12}, {"work", "Late shift", 18}, {"other", "Weekend", 10}})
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
			calClick(t, f.view.Tester, "Work")
			f.choices.Set([]presetChoice{{"", "Early", 12}, {"", "Lunch", 14}, {"work", "Work", 16}})
			f.view.Frame()
			if !f.view.Focused("Work") {
				t.Fatal("named preset lost focus when moved")
			}
			f.view.Key(0, ui.KeySpace)
			f.checkDraft(t, 16)

			calClick(t, f.view.Tester, "Lunch")
			next := slices.Clone(f.choices.Peek())
			next[0].id = "early"
			next[1] = presetChoice{"", "Noon", 18}
			f.choices.Set(next)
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
