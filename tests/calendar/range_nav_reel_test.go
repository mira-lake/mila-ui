package calendar_test

import (
	"fmt"
	"hash/fnv"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCalendarDisabledDayInActiveRangePreservesFill(t *testing.T) {
	today := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
	val := calendar.CalendarValue{
		DateRange: calendar.DateRange{
			Start: time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC),
			End:   time.Date(2026, time.May, 14, 0, 0, 0, 0, time.UTC),
		},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			var st calendar.State
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(16).Children(func() {
					calendar.Calendar(c, &st, calendar.Options{
						Label: "Schedule",
						Mode:  calendar.CalendarRange,
						Today: today,
						Value: val,
						Constraints: calendar.DateConstraints{
							DisabledDate: func(d time.Time) bool { return d.Day() == 12 },
						},
					})
				})
			}, 360, 360)
			tt.Frame()

			cell, ok := tt.AccessByRole(ui.RoleButton, "May 12, 2026")
			if !ok || !cell.Disabled {
				t.Fatalf("mode=%s May 12 not present+disabled: ok=%t disabled=%t", mode, ok, cell.Disabled)
			}
			// Sample top-left interior pixel of the disabled mid-range cell; it must retain
			// a visible muted selection range fill rather than erasing back to plain Canvas.
			canvas := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
			got := tt.Image().RGBAAt(int(cell.Bounds.X+3), int(cell.Bounds.Y+3))
			if got == canvas {
				t.Fatalf("mode=%s disabled mid-range cell erased range fill back to canvas %v", mode, canvas)
			}
		})
	}
}

func TestCalendarNavigationArrowsRespectMinMax(t *testing.T) {
	today := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
	minDay := time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC)
	maxDay := time.Date(2026, time.June, 20, 0, 0, 0, 0, time.UTC)

	t.Run("day-single-month", func(t *testing.T) {
		var st calendar.State
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			calendar.Calendar(c, &st, calendar.Options{
				Label: "Bounded",
				Today: today,
				Constraints: calendar.DateConstraints{
					Min: minDay,
					Max: maxDay,
				},
			})
		}, 360, 360)
		tt.SetLocale("en")

		prev, okPrev := tt.AccessByRole(ui.RoleButton, "Previous page")
		next, okNext := tt.AccessByRole(ui.RoleButton, "Next page")
		if !okPrev || !okNext {
			t.Fatalf("missing nav arrows: prev=%t next=%t", okPrev, okNext)
		}
		if !prev.Disabled {
			t.Fatal("Previous page should be disabled on Min month (May 2026)")
		}
		if next.Disabled {
			t.Fatal("Next page should be enabled to reach Max month (June 2026)")
		}
		if err := tt.Click("Next page"); err != nil {
			t.Fatalf("click Next page: %v", err)
		}
		prev, _ = tt.AccessByRole(ui.RoleButton, "Previous page")
		next, _ = tt.AccessByRole(ui.RoleButton, "Next page")
		if prev.Disabled {
			t.Fatal("Previous page should be enabled on June 2026")
		}
		if !next.Disabled {
			t.Fatal("Next page should be disabled on Max month (June 2026)")
		}
	})

	t.Run("two-month-grid-clamps-both-ends", func(t *testing.T) {
		var st calendar.State
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			calendar.Calendar(c, &st, calendar.Options{
				Label:  "Range",
				Mode:   calendar.CalendarRange,
				Months: 2,
				Today:  today,
				Constraints: calendar.DateConstraints{
					Min: minDay,
					Max: maxDay,
				},
			})
		}, 760, 380)
		tt.SetLocale("en")
		prev, _ := tt.AccessByRole(ui.RoleButton, "Previous page")
		next, _ := tt.AccessByRole(ui.RoleButton, "Next page")
		if !prev.Disabled || !next.Disabled {
			t.Fatalf("2-month grid covering May-June should disable both arrows: prev=%t next=%t", prev.Disabled, next.Disabled)
		}
	})
}

func TestDatePickerPlaceholderColorAndDisabledHidesClear(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()
	var st calendar.DateFieldState
	val := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
	disabled := true

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Children(func() {
			calendar.DatePicker(c, &st, &val, calendar.DatePickerOptions{
				Label:       "Due",
				Placeholder: "Choose date",
				Clearable:   true,
				Disabled:    disabled,
			})
		})
	}, 360, 140)
	tt.Frame()

	// Clear button must be hidden when disabled.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Clear date"); ok {
		t.Fatal("disabled DatePicker should hide clear button")
	}

	// Re-enable and clear; placeholder must render in muted ink rather than primary ink.
	disabled = false
	val = time.Time{}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Clear date"); ok {
		t.Fatal("cleared DatePicker should not show clear button")
	}
	trig, ok := tt.AccessByRole(ui.RolePopUpButton, "Due")
	if !ok {
		t.Fatal("missing Due DatePicker trigger")
	}
	// Scan placeholder text area for muted ink pixels (approximate match allowing AA).
	img := tt.Image()
	muted := tok.Text.Muted
	primary := tok.Text.Primary
	foundMuted, foundPrimary := false, false
	for y := int(trig.Bounds.Y + 4); y < int(trig.Bounds.Y+trig.Bounds.H-4); y++ {
		for x := int(trig.Bounds.X + 36); x < int(trig.Bounds.X+140); x++ {
			px := img.RGBAAt(x, y)
			if px.R == muted.R && px.G == muted.G && px.B == muted.B {
				foundMuted = true
			}
			if px.R == primary.R && px.G == primary.G && px.B == primary.B {
				foundPrimary = true
			}
		}
	}
	if !foundMuted || foundPrimary {
		t.Fatalf("DatePicker placeholder ink: foundMuted=%t foundPrimary=%t", foundMuted, foundPrimary)
	}
}

func TestDateReelColonSeparatorAndDateTimeGap(t *testing.T) {
	moment := time.Date(2026, time.May, 15, 9, 30, 0, 0, time.UTC)
	var st calendar.DateReelState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			calendar.DateReel(c, &st, &moment, calendar.DateReelOptions{
				Label:        "Reminder",
				Today:        moment,
				Clock:        calendar.DateReelClock24,
				ReduceMotion: true,
			})
		})
	}, 520, 420)
	tt.SetLocale("en")
	tt.Frame()

	dayCol, okDay := tt.AccessByRole(ui.RoleStepper, "Day")
	hourCol, okHour := tt.AccessByRole(ui.RoleStepper, "Hour")
	minCol, okMin := tt.AccessByRole(ui.RoleStepper, "Minute")
	if !okDay || !okHour || !okMin {
		t.Fatalf("missing reel steppers: day=%t hour=%t min=%t", okDay, okHour, okMin)
	}
	dateTimeGap := hourCol.Bounds.X - (dayCol.Bounds.X + dayCol.Bounds.W)
	if dateTimeGap < 12 {
		t.Fatalf("date-to-time gap = %.1f, want >= 12px breathing room", dateTimeGap)
	}
	colonGap := minCol.Bounds.X - (hourCol.Bounds.X + hourCol.Bounds.W)
	if colonGap < 6 {
		t.Fatalf("hour-to-minute colon slot = %.1f, want >= 6px", colonGap)
	}
	hasColon := false
	for _, txt := range tt.Texts() {
		if txt == ":" {
			hasColon = true
			break
		}
	}
	if !hasColon {
		t.Fatalf("DateReel missing ':' separator between hour and minute columns (texts=%v)", tt.Texts())
	}
}

func TestCalendarUnitGridKeyboardPagingRespectsMinMax(t *testing.T) {
	today := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
	minDay := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	maxDay := time.Date(2026, time.May, 31, 0, 0, 0, 0, time.UTC)

	t.Run("month-grid-clamped", func(t *testing.T) {
		var st calendar.State
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			calendar.Calendar(c, &st, calendar.Options{
				Label:       "Month",
				Mode:        calendar.CalendarMonth,
				Today:       today,
				Constraints: calendar.DateConstraints{Min: minDay, Max: maxDay},
			})
		}, 360, 360)
		tt.SetLocale("en")
		if err := tt.Click("May"); err != nil {
			t.Fatalf("click May: %v", err)
		}
		tt.Key(0, ui.KeyPageDown)
		if !slices.Contains(tt.Texts(), "2026") {
			t.Fatalf("PageDown left bounded year 2026: texts=%v", tt.Texts())
		}
		tt.Key(0, ui.KeyPageUp)
		if !slices.Contains(tt.Texts(), "2026") {
			t.Fatalf("PageUp left bounded year 2026: texts=%v", tt.Texts())
		}
	})

	t.Run("year-grid-clamped", func(t *testing.T) {
		var st calendar.State
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			calendar.Calendar(c, &st, calendar.Options{
				Label:       "Year",
				Mode:        calendar.CalendarYear,
				Today:       today,
				Constraints: calendar.DateConstraints{Min: minDay, Max: maxDay},
			})
		}, 360, 360)
		tt.SetLocale("en")
		if err := tt.Click("2026"); err != nil {
			t.Fatalf("click 2026: %v", err)
		}
		tt.Key(0, ui.KeyPageDown)
		if _, ok := tt.AccessByRole(ui.RoleButton, "2026"); !ok {
			t.Fatalf("PageDown left bounded decade containing 2026: texts=%v", tt.Texts())
		}
		tt.Key(0, ui.KeyPageUp)
		if _, ok := tt.AccessByRole(ui.RoleButton, "2026"); !ok {
			t.Fatalf("PageUp left bounded decade containing 2026: texts=%v", tt.Texts())
		}
	})

	t.Run("zoomed-day-grid-clamped", func(t *testing.T) {
		var st calendar.State
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			calendar.Calendar(c, &st, calendar.Options{
				Label:       "Day",
				Mode:        calendar.CalendarDay,
				Today:       today,
				Constraints: calendar.DateConstraints{Min: minDay, Max: maxDay},
			})
		}, 360, 360)
		tt.SetLocale("en")
		// Click month heading to zoom into year/month grid.
		if err := tt.Click("May 2026"); err != nil {
			t.Fatalf("click May 2026 heading to zoom: %v", err)
		}
		tt.Key(0, ui.KeyPageDown)
		if !slices.Contains(tt.Texts(), "2026") {
			t.Fatalf("zoomed PageDown left bounded year 2026: texts=%v", tt.Texts())
		}
		tt.Key(0, ui.KeyPageUp)
		if !slices.Contains(tt.Texts(), "2026") {
			t.Fatalf("zoomed PageUp left bounded year 2026: texts=%v", tt.Texts())
		}
	})
}

func TestDateRangePresetKeysAvoidAnonymousRepeatedAndHashCollisions(t *testing.T) {
	today := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
	r := calendar.DateRange{Start: today, End: today.AddDate(0, 0, 2)}
	h := fnv.New64a()
	_, _ = h.Write([]byte("bad\x00id"))
	hashLookalike := fmt.Sprintf("h-%016x", h.Sum64())

	presets := []calendar.DateRangePreset{
		{ID: "", Label: "Anon0", Range: r},
		{ID: "idx-0", Label: "NamedIdx0", Range: r},
		{ID: "anon-0", Label: "NamedAnon0", Range: r},
		{ID: "foo-1", Label: "FooDash1", Range: r},
		{ID: "foo", Label: "FooFirst", Range: r},
		{ID: "foo", Label: "FooSecond", Range: r},
		{ID: "bad\x00id", Label: "BadID", Range: r},
		{ID: hashLookalike, Label: "HashLookalike", Range: r},
	}
	var st calendar.DateFieldState
	st.Open = true
	var val calendar.DateRange
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		calendar.DateRangePicker(c, &st, &val, calendar.DateRangePickerOptions{
			Label:   "Period",
			Today:   today,
			Presets: presets,
		})
	}, 520, 560)
	tt.SetLocale("en")
	tt.Frame()

	for _, p := range presets {
		if _, ok := tt.AccessByRole(ui.RoleButton, p.Label); !ok {
			t.Fatalf("missing preset button %q (possible key collision)", p.Label)
		}
	}
}
