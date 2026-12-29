package calendar_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCalendarUnitPageFocus(t *testing.T) {
	for _, tc := range []struct {
		name             string
		cons             calendar.DateConstraints
		target, restored string
	}{
		{"partial-month", calendar.DateConstraints{Max: calDay(2027, time.January, 12)}, "Previous page", "May"},
		{"blocked-year", calendar.DateConstraints{DisabledDate: func(d time.Time) bool { return d.Year() == 2027 }}, "Previous page", "May"},
		{"nearest-month", calendar.DateConstraints{Max: calDay(2027, time.April, 30)}, "Apr", "Apr"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state calendar.State
			val := newCalValue(calendar.CalendarValue{})
			tt := testkit.New(t, func() {
				calendar.Calendar(&state, val, calendar.Options{
					Mode:        calendar.Month,
					Today:       constTime(calDay(2026, time.May, 1)),
					Constraints: constConstraints(tc.cons),
				})
			}, testkit.WithSize(360, 360))
			tt.SetLocale("en")
			tt.MustClick("May")
			tt.Key(0, ui.KeyPageDown)
			if !slices.Contains(tt.Texts(), "2027") || !tt.Focused(tc.target) {
				t.Errorf("expected focus on %s in 2027, texts=%v", tc.target, tt.Texts())
			}
			if tc.cons.DisabledDate != nil {
				tt.Key(0, ui.KeyPageDown)
				if !slices.Contains(tt.Texts(), "2028") || !tt.Focused("May") {
					t.Error("expected focus on May in 2028")
				}
				tt.Key(0, ui.KeyPageUp)
			}
			tt.Key(0, ui.KeyPageUp)
			if !slices.Contains(tt.Texts(), "2026") || !tt.Focused(tc.restored) {
				t.Errorf("missing restored grid focus in 2026, texts=%v", tt.Texts())
			}
		})
	}
}

func TestCalendarUnitEmptyPageFocusOnConstraintChange(t *testing.T) {
	var state calendar.State
	val := newCalValue(calendar.CalendarValue{})
	blocked := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, val, calendar.Options{
			Mode: calendar.Month, Today: constTime(calDay(2026, time.May, 1)),
			Constraints: func() calendar.DateConstraints {
				cons := calendar.DateConstraints{Min: calDay(2026, time.January, 1)}
				if blocked.Get() {
					cons.DisabledDate = func(d time.Time) bool { return d.Year() == 2026 }
				}
				return cons
			},
		})
	}, testkit.WithSize(360, 360))
	tt.SetLocale("en")
	blocked.Set(true)
	tt.Frame()
	if tt.Focused("Next page") {
		t.Fatal("constraint change took focus from outside the calendar")
	}
	blocked.Set(false)
	tt.Frame()
	tt.MustClick("May")
	blocked.Set(true)
	tt.Frame()
	if !tt.Focused("Next page") {
		t.Fatal("expected focus on the only available arrow")
	}
	tt.Key(0, ui.KeyPageDown)
	if !tt.Focused("May") || !slices.Contains(tt.Texts(), "2027") {
		t.Fatal("next page did not restore May focus")
	}
}

func TestCalendarUnitLockedPageFocus(t *testing.T) {
	for _, tc := range []struct {
		mode        calendar.CalendarMode
		unit, title string
	}{
		{calendar.Month, "May", "2026"},
		{calendar.Quarter, "Q2", "2026"},
		{calendar.Year, "2026", "2016 – 2027"},
	} {
		t.Run(tc.unit, func(t *testing.T) {
			var state calendar.State
			val := newCalValue(calendar.CalendarValue{})
			blocked := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				calendar.Calendar(&state, val, calendar.Options{
					Mode: tc.mode, Today: constTime(calDay(2026, time.May, 1)),
					Constraints: func() calendar.DateConstraints {
						cons := calendar.DateConstraints{Min: calDay(2026, time.January, 1), Max: calDay(2026, time.December, 31)}
						if blocked.Get() {
							cons.DisabledDate = func(time.Time) bool { return true }
						}
						return cons
					},
				})
			}, testkit.WithSize(360, 360), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.Key(0, ui.KeyTab)
			if tt.Focused(tc.title) {
				t.Fatal("unit title added a tab stop")
			}
			if title, ok := tt.AccessByRole(ui.RoleText, tc.title); ok {
				tt.ClickAt(title.Bounds.Center())
				if tt.Focused(tc.title) {
					t.Fatal("clicking the title took keyboard focus")
				}
			}
			tt.MustClick(tc.unit)
			if !tt.Focused(tc.unit) {
				t.Fatal("unit did not take focus")
			}
			blocked.Set(true)
			tt.Frame()
			title, ok := tt.AccessByRole(ui.RoleText, tc.title)
			if !ok || !title.Focused {
				t.Fatalf("expected focus on text title %q, got %+v", tc.title, title)
			}
			focus := tt.Tokens().Peek().Focus
			r := title.Bounds
			edge := ui.Rect{X: r.X + r.W/2, Y: r.Y + r.H, W: 8, H: focus.Offset + focus.Width + 1}
			if !rectHasColor(tt.Image(), edge, focus.Ring) {
				t.Errorf("missing focus ring on %q", tc.title)
			}
		})
	}
}

func TestCalendarUnitYearLabelsFollowPage(t *testing.T) {
	var state calendar.State
	val := newCalValue(calendar.CalendarValue{})
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, val, calendar.Options{Mode: calendar.Year, Today: constTime(calDay(2026, time.May, 1))})
	}, testkit.WithSize(360, 360))
	tt.SetLocale("en")
	tt.MustClick("2026")
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("2027") {
		t.Fatal("missing next year")
	}
	tt.Key(0, ui.KeyPageDown)
	if !tt.Focused("2039") || slices.Contains(tt.Texts(), "2027") {
		t.Fatalf("stale year labels: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyPageUp)
	if !tt.Focused("2027") {
		t.Fatal("missing restored year label")
	}
}

func TestCalendarUnitPressAcrossPageRoundTrip(t *testing.T) {
	may := calDay(2026, time.May, 1)
	val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: may, End: may}})
	var state calendar.State
	changes := 0
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, val, calendar.Options{Mode: calendar.Month, Today: constTime(may), OnChange: func(calendar.CalendarValue) { changes++ }})
	}, testkit.WithSize(360, 360))
	tt.SetLocale("en")
	jun, ok := tt.AccessByRole(ui.RoleButton, "Jun")
	if !ok {
		t.Fatal("missing June")
	}
	pt := jun.Bounds.Center()
	tt.Press(pt, 0)
	tt.Key(0, ui.KeyPageDown)
	if !slices.Contains(tt.Texts(), "2027") {
		t.Fatal("did not leave 2026")
	}
	tt.Key(0, ui.KeyPageUp)
	if !slices.Contains(tt.Texts(), "2026") {
		t.Fatal("did not return to 2026")
	}
	tt.Release(pt)
	if changes != 0 || !val.Peek().Start.Equal(may) {
		t.Fatalf("stale press committed: changes=%d start=%v", changes, val.Peek().Start)
	}
}

func TestCalendarUnitSelectedFace(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			var state calendar.State
			val := newCalValue(calendar.CalendarValue{})
			ro, disabled := ui.NewSignal(false), ui.NewSignal(false)
			tt := testkit.New(t, func() {
				calendar.Calendar(&state, val, calendar.Options{Mode: calendar.Month, Today: constTime(calDay(2026, time.May, 1)), ReadOnly: ro.Get}).Disabled(disabled.Get)
			}, testkit.WithMode(mode), testkit.WithSize(360, 360))
			tt.SetLocale("en")
			tt.MustClick("May")
			may, ok := tt.AccessByRole(ui.RoleButton, "May")
			if !ok {
				t.Fatal("missing May")
			}
			r := may.Bounds
			tok := tt.Tokens().Peek()
			check := func(label string, want s.Color) {
				t.Helper()
				tt.Frame()
				if got := tt.Image().RGBAAt(int(r.X+10), int(r.Y+10)); !pixelWithinOne(got, want) {
					t.Errorf("%s fill=%v want %v", label, got, want)
				}
			}
			check("hover", tok.Action.PrimaryHover)
			tt.Key(0, ui.KeyRight)
			check("keyboard", tok.Action.Primary)
			ro.Set(true)
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.MoveTo(r.Center())
			check("read-only hover", tok.Action.Primary)
			tt.Press(r.Center(), 0)
			check("read-only press", tok.Action.Primary)
			tt.Release(r.Center())
			disabled.Set(true)
			check("disabled", theme.Composite(tok.Selection.Surface, tok.Surface.Canvas))
			next := theme.AppearanceDark
			if mode == next {
				next = theme.AppearanceLight
			}
			tt.SetMode(next)
			switched := tt.Tokens().Peek()
			check("disabled after theme switch", theme.Composite(switched.Selection.Surface, switched.Surface.Canvas))
			tt.SetMode(mode)
			check("disabled after theme restore", theme.Composite(tok.Selection.Surface, tok.Surface.Canvas))
			disabled.Set(false)
			ro.Set(false)
			tt.Frame()
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.MoveTo(r.Center())
			check("editable", tok.Action.PrimaryHover)
			tt.Press(r.Center(), 0)
			check("pressed", tok.Action.PrimaryPressed)
			tt.Release(r.Center())
		})
	}
}

func BenchmarkCalendarUnitNavigation(b *testing.B) {
	for _, tc := range []struct {
		name  string
		mode  calendar.CalendarMode
		label string
	}{{"Year", calendar.Year, "2026"}, {"Quarter", calendar.Quarter, "Q2"}} {
		for _, key := range []struct {
			name string
			key  ui.Key
		}{{"step", ui.KeyRight}, {"page", ui.KeyPageDown}} {
			b.Run(tc.name+"/"+key.name, func(b *testing.B) {
				var state calendar.State
				val := newCalValue(calendar.CalendarValue{})
				tt := testkit.New(b, func() {
					calendar.Calendar(&state, val, calendar.Options{Mode: tc.mode, Today: constTime(calDay(2026, time.May, 1))})
				}, testkit.WithSize(360, 360))
				tt.SetLocale("en")
				tt.MustClick(tc.label)
				tt.Key(0, ui.KeyRight)
				b.ReportAllocs()
				for b.Loop() {
					tt.Key(0, key.key)
				}
			})
		}
	}
}

func TestCalendarDayPressAcrossPageRoundTrip(t *testing.T) {
	may := calDay(2026, time.May, 1)
	val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: may, End: may}})
	var state calendar.State
	changes := 0
	h := testkit.New(t, func() {
		calendar.Calendar(&state, val, calendar.Options{Today: constTime(may), OnChange: func(calendar.CalendarValue) { changes++ }})
	}, testkit.WithSize(360, 400))
	h.SetLocale("en")
	p := h.MustAccessByRole(ui.RoleButton, "May 15, 2026").Bounds.Center()
	h.Press(p, 0)
	h.Key(0, ui.KeyPageDown)
	h.MustAccessByRole(ui.RoleButton, "June 15, 2026")
	h.Key(0, ui.KeyPageUp)
	h.MustAccessByRole(ui.RoleButton, "May 15, 2026")
	h.Release(p)
	if changes != 0 || !val.Peek().Start.Equal(may) {
		t.Fatalf("stale press committed: changes=%d start=%v", changes, val.Peek().Start)
	}
	h.ClickAt(p)
	if changes != 1 || !val.Peek().Start.Equal(calDay(2026, time.May, 15)) {
		t.Fatalf("fresh click: changes=%d start=%v", changes, val.Peek().Start)
	}
}
