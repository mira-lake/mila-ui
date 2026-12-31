package calendar_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pixelWithinOne(got color.RGBA, want s.Color) bool {
	dr := int(got.R) - int(want.R)
	dg := int(got.G) - int(want.G)
	db := int(got.B) - int(want.B)
	return got.A == want.A && max(dr, dg, db) <= 1 && min(dr, dg, db) >= -1
}

func rectHasColor(img *image.RGBA, r ui.Rect, want s.Color) bool {
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W), int(r.Y+r.H)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if pixelWithinOne(img.RGBAAt(x, y), want) {
				return true
			}
		}
	}
	return false
}

func TestCalendarRangeSelectionColors(t *testing.T) {
	for _, o := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		name := string(o.Mode)
		if o.HighContrast {
			name += "-high-contrast"
		}
		t.Run(name, func(t *testing.T) {
			today := calDay(2026, time.November, 20)
			start := calDay(2026, time.November, 10)
			value := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: start, End: start.AddDate(0, 0, 2)}})
			var state calendar.State
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
					calendar.Calendar(&state, value, calendar.Options{
						Today: constTime(today),
						Mode:  calendar.Range,
					})
				})
			}, testkit.WithSize(340, 420), testkit.WithAppearanceOptions(o), testkit.WithHighContrast(o.HighContrast))
			tt.SetLocale("en")
			tok := tt.Tokens().Peek()

			day := func(label string, wantSelected bool) ui.Rect {
				t.Helper()
				info, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok || info.Selected != wantSelected {
					t.Fatalf("day %q selected=%v, want %v: %+v", label, info.Selected, wantSelected, info)
				}
				return info.Bounds
			}
			endpoint := day("November 10, 2026", true)
			middle := day("November 11, 2026", true)
			todayCell := day("November 20, 2026", false)
			ordinaryCell := day("November 18, 2026", false)
			check := func(label string, x, y float32, c s.Color) {
				t.Helper()
				got := tt.Image().RGBAAt(int(x), int(y))
				if !pixelWithinOne(got, c) {
					t.Errorf("%s = %v, want %v", label, got, color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A})
				}
			}

			// Endpoints use high-contrast solid Primary fill, distinct from the softer range interior.
			check("endpoint fill", endpoint.X+10, endpoint.Y+6, tok.Action.Primary)
			middleFace := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
			check("range interior", middle.X+6, middle.Y+6, middleFace)
			if middleFace == tok.Action.Primary {
				t.Fatalf("endpoint and range interior collapsed to the same color %v", middleFace)
			}
			if o.Mode == theme.AppearanceBlack {
				wantRule := tok.Border.Subtle
				if o.HighContrast {
					wantRule = tok.Selection.Border
				}
				check("OLED range edge", middle.X+middle.W/2, middle.Y, wantRule)
			}

			// Unselected Today stays on the resting canvas and shows a subtle bottom indicator dot.
			check("today resting backdrop", todayCell.X+6, todayCell.Y+6, tok.Surface.Canvas)
			check("today top edge unframed", todayCell.X+todayCell.W/2, todayCell.Y, tok.Surface.Canvas)
			dotArea := ui.Rect{X: todayCell.X + todayCell.W/2 - 4, Y: todayCell.Y + todayCell.H - 10, W: 8, H: 8}
			if !rectHasColor(tt.Image(), dotArea, tok.Action.InlineText) {
				t.Errorf("unselected today missing bottom indicator dot in %v", tok.Action.InlineText)
			}
			ordinaryDotArea := ui.Rect{X: ordinaryCell.X + ordinaryCell.W/2 - 4, Y: ordinaryCell.Y + ordinaryCell.H - 10, W: 8, H: 8}
			if rectHasColor(tt.Image(), ordinaryDotArea, tok.Action.InlineText) {
				t.Errorf("ordinary day unexpectedly painted a today dot")
			}

			// Selected endpoint hover & press follow Action.PrimaryHover / PrimaryPressed.
			tt.MoveTo(ui.Point{X: endpoint.X + endpoint.W/2, Y: endpoint.Y + endpoint.H/2})
			check("selected hover", endpoint.X+10, endpoint.Y+6, tok.Action.PrimaryHover)
			tt.Press(ui.Point{X: endpoint.X + endpoint.W/2, Y: endpoint.Y + endpoint.H/2}, 0)
			check("selected press", endpoint.X+10, endpoint.Y+6, tok.Action.PrimaryPressed)
		})
	}
}

func TestCalendarRangePreviewBand(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			today := calDay(2026, time.November, 12)
			value := newCalValue(calendar.CalendarValue{})
			var state calendar.State
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
					calendar.Calendar(&state, value, calendar.Options{
						Today:       constTime(today),
						Mode:        calendar.Range,
						Constraints: constConstraints(calendar.DateConstraints{MaxDays: 5}),
					})
				})
			}, testkit.WithSize(340, 420), testkit.WithMode(mode))
			tt.SetLocale("en")
			tok := tt.Tokens().Peek()

			dayRect := func(label string) ui.Rect {
				t.Helper()
				info, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok {
					t.Fatalf("missing day %q", label)
				}
				return info.Bounds
			}
			sample := func(r ui.Rect) color.RGBA {
				return tt.Image().RGBAAt(int(r.X+6), int(r.Y+6))
			}

			// 1. Pick Start (Nov 10); interior days still show plain canvas before hover.
			calClick(t, tt.Tester, "November 10, 2026")
			nov10 := dayRect("November 10, 2026")
			nov12 := dayRect("November 12, 2026")
			nov13 := dayRect("November 13, 2026")
			nov14 := dayRect("November 14, 2026")
			nov18 := dayRect("November 18, 2026")
			canvasRGBA := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
			if got := sample(nov12); got != canvasRGBA {
				t.Fatalf("before hover: nov12 = %v, want canvas %v", got, canvasRGBA)
			}

			// 2. Hover candidate End (Nov 14).
			tt.MoveTo(ui.Point{X: nov14.X + nov14.W/2, Y: nov14.Y + nov14.H/2})
			if got := sample(nov12); got == canvasRGBA {
				t.Fatalf("forward hover preview did not tint interior day nov12 (%v)", got)
			}
			if got := sample(nov13); got == canvasRGBA {
				t.Fatalf("forward hover preview did not tint interior day nov13 (%v)", got)
			}
			if got := sample(nov13); pixelWithinOne(got, theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)) {
				t.Fatalf("preview and selected range share the same interior fill %v", got)
			}
			if tt.MustAccessByRole(ui.RoleButton, "November 13, 2026").Selected {
				t.Fatal("hover preview selected an interior day")
			}
			if !pixelWithinOne(sample(nov10), tok.Action.Primary) {
				t.Fatalf("start endpoint changed during preview: got %v", sample(nov10))
			}
			wantEnd := theme.Composite(tok.Selection.SurfaceHover, tok.Surface.Canvas)
			if !pixelWithinOne(sample(nov14), wantEnd) {
				t.Fatalf("preview candidate end = %v, want %v", sample(nov14), wantEnd)
			}

			// 3. Hovering a blocked day beyond MaxDays (Nov 18) clears the preview band.
			tt.MoveTo(ui.Point{X: nov18.X + nov18.W/2, Y: nov18.Y + nov18.H/2})
			if got := sample(nov12); got != canvasRGBA {
				t.Fatalf("blocked candidate left stale preview on nov12: got %v", got)
			}

			// 4. Reverse preview: hover earlier day (Nov 7) tints Nov 8 and Nov 9.
			nov7 := dayRect("November 7, 2026")
			nov8 := dayRect("November 8, 2026")
			tt.MoveTo(ui.Point{X: nov7.X + nov7.W/2, Y: nov7.Y + nov7.H/2})
			if got := sample(nov8); got == canvasRGBA {
				t.Fatalf("reverse hover preview did not tint nov8 (%v)", got)
			}

			// 5. Moving pointer outside the grid clears preview cleanly.
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			if got := sample(nov8); got != canvasRGBA {
				t.Fatalf("leaving calendar did not clear preview on nov8: got %v", got)
			}

			// 6. Keyboard focus navigation previews the span and Enter commits it.
			calClick(t, tt.Tester, "November 10, 2026")
			calClick(t, tt.Tester, "November 10, 2026") // re-start range at Nov 10
			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeyRight) // cursor on Nov 12
			nov11 := dayRect("November 11, 2026")
			if got := sample(nov11); got == canvasRGBA {
				t.Fatalf("keyboard range preview did not tint nov11 (%v)", got)
			}
			tt.Key(0, ui.KeyEnter)
			if value.Peek().Start.Day() != 10 || value.Peek().End.Day() != 12 {
				t.Fatalf("keyboard Enter did not complete previewed range: %+v", value.Peek().DateRange)
			}
		})
	}

	t.Run("popover-dismiss-and-cross-month-preview", func(t *testing.T) {
		today := calDay(2026, time.November, 12)
		value := ui.NewSignal(calendar.DateRange{Start: calDay(2026, time.November, 10)})
		var field calendar.DateFieldState
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
				calendar.DateRangePicker(&field, value, calendar.DateRangePickerOptions{
					Label:  prop.Str("Period"),
					Today:  constTime(today),
					Months: 2,
				})
			})
		}, testkit.WithSize(900, 700), testkit.WithMode(theme.AppearanceDark))
		tt.SetLocale("en")
		tok := tt.Tokens().Peek()
		clickDateField(t, tt.Tester, "Period")
		nov14, _ := tt.AccessByRole(ui.RoleButton, "November 14, 2026")
		nov12, _ := tt.AccessByRole(ui.RoleButton, "November 12, 2026")
		tt.MoveTo(ui.Point{X: nov14.Bounds.X + nov14.Bounds.W/2, Y: nov14.Bounds.Y + nov14.Bounds.H/2})
		overlayRGBA := color.RGBA{R: tok.Surface.Overlay.R, G: tok.Surface.Overlay.G, B: tok.Surface.Overlay.B, A: 255}
		if got := tt.Image().RGBAAt(int(nov12.Bounds.X+6), int(nov12.Bounds.Y+6)); got == overlayRGBA {
			t.Fatalf("expected active range preview in DateRangePicker before dismiss")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		clickDateField(t, tt.Tester, "Period")
		nov10After, _ := tt.AccessByRole(ui.RoleButton, "November 10, 2026")
		nov12After, _ := tt.AccessByRole(ui.RoleButton, "November 12, 2026")
		if got := tt.Image().RGBAAt(int(nov10After.Bounds.X+10), int(nov10After.Bounds.Y+6)); !pixelWithinOne(got, tok.Action.Primary) {
			t.Fatalf("bound Start endpoint missing after reopen: got %v, want %v", got, tok.Action.Primary)
		}
		if got := tt.Image().RGBAAt(int(nov12After.Bounds.X+6), int(nov12After.Bounds.Y+6)); got != overlayRGBA {
			t.Fatalf("reopened DateRangePicker with bound Start retained stale preview tint on nov12: got %v, want %v", got, overlayRGBA)
		}

		// Cross-month preview: complete current range then start a new one at Nov 28 and hover Dec 3.
		calClick(t, tt.Tester, "November 28, 2026")
		calClick(t, tt.Tester, "November 28, 2026")
		dec3, ok := tt.AccessByRole(ui.RoleButton, "December 3, 2026")
		if !ok {
			t.Fatal("missing December 3, 2026 in two-month picker")
		}
		tt.MoveTo(ui.Point{X: dec3.Bounds.X + dec3.Bounds.W/2, Y: dec3.Bounds.Y + dec3.Bounds.H/2})
		img := tt.Image()
		for _, label := range []string{"November 29, 2026", "November 30, 2026", "December 1, 2026", "December 2, 2026"} {
			day, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok {
				t.Fatalf("missing cross-month interior day %q", label)
			}
			if got := img.RGBAAt(int(day.Bounds.X+6), int(day.Bounds.Y+6)); got == overlayRGBA {
				t.Fatalf("cross-month preview did not tint interior day %q (%v)", label, got)
			}
		}
		wantEnd := theme.Composite(tok.Selection.SurfaceHover, tok.Surface.Overlay)
		if got := img.RGBAAt(int(dec3.Bounds.X+6), int(dec3.Bounds.Y+6)); !pixelWithinOne(got, wantEnd) {
			t.Fatalf("cross-month preview end dec3 = %v, want %v", got, wantEnd)
		}
	})

	t.Run("single-pass-preview-avoids-extra-build", func(t *testing.T) {
		today := calDay(2026, time.November, 12)
		value := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: calDay(2026, time.November, 10)}})
		var state calendar.State
		predicateCalls := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
				calendar.Calendar(&state, value, calendar.Options{
					Today: constTime(today),
					Mode:  calendar.Range,
					Constraints: constConstraints(calendar.DateConstraints{
						DisabledDate: func(d time.Time) bool {
							predicateCalls++
							return d.Day() == 25
						},
					}),
				})
			})
		}, testkit.WithSize(340, 420), testkit.WithMode(theme.AppearanceDark))
		tt.SetLocale("en")
		tok := tt.Tokens().Peek()
		nov12, _ := tt.AccessByRole(ui.RoleButton, "November 12, 2026")
		nov14, _ := tt.AccessByRole(ui.RoleButton, "November 14, 2026")
		canvasRGBA := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}

		predicateCalls = 0
		tt.AssertBudget("range-hover-preview", testkit.Budget{Made: testkit.Zero}, func() {
			tt.MoveTo(ui.Point{X: nov14.Bounds.X + nov14.Bounds.W/2, Y: nov14.Bounds.Y + nov14.Bounds.H/2})
		})
		if tt.MotionPending() {
			t.Fatal("hover preview scheduled an unnecessary follow-up frame")
		}
		if got := tt.Image().RGBAAt(int(nov12.Bounds.X+6), int(nov12.Bounds.Y+6)); got == canvasRGBA {
			t.Fatalf("same-pass hover preview did not tint nov12 (%v)", got)
		}
		if predicateCalls != 0 {
			t.Fatalf("hover preview ran %d DisabledDate scans, want 0 (cached grid)", predicateCalls)
		}

		predicateCalls = 0
		tt.AssertBudget("range-hover-leave", testkit.Budget{Made: testkit.Zero}, func() {
			tt.MoveTo(ui.Point{X: 2, Y: 2})
		})
		if predicateCalls != 0 {
			t.Fatalf("leaving hover preview ran %d DisabledDate scans, want 0", predicateCalls)
		}
	})
}

func TestCalendarCurrentUnitIndicators(t *testing.T) {
	for _, tc := range []struct {
		name      string
		mode      calendar.CalendarMode
		current   string
		selected  string
		ordinary  string
		valueDate time.Time
	}{
		{"month", calendar.Month, "Nov", "Mar", "Jun", calDay(2026, time.March, 1)},
		{"quarter", calendar.Quarter, "Q4", "Q1", "Q2", calDay(2026, time.January, 1)},
		{"year", calendar.Year, "2026", "2025", "2027", calDay(2025, time.January, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			today := calDay(2026, time.November, 12)
			value := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: tc.valueDate, End: tc.valueDate}})
			var state calendar.State
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
					calendar.Calendar(&state, value, calendar.Options{
						Today: constTime(today),
						Mode:  tc.mode,
					})
				})
			}, testkit.WithSize(340, 340), testkit.WithMode(theme.AppearanceDark))
			tt.SetLocale("en")
			tok := tt.Tokens().Peek()
			unitRect := func(label string) ui.Rect {
				t.Helper()
				info, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok {
					t.Fatalf("missing unit %q", label)
				}
				return info.Bounds
			}
			cur := unitRect(tc.current)
			ord := unitRect(tc.ordinary)
			img := tt.Image()
			dotArea := func(r ui.Rect) ui.Rect {
				return ui.Rect{X: r.X + r.W/2 - 4, Y: r.Y + r.H - 10, W: 8, H: 8}
			}
			if !rectHasColor(img, dotArea(cur), tok.Action.InlineText) {
				t.Errorf("unselected current %s missing bottom dot in %v", tc.name, tok.Action.InlineText)
			}
			if rectHasColor(img, dotArea(ord), tok.Action.InlineText) {
				t.Errorf("ordinary %s unexpectedly painted a current-unit dot", tc.name)
			}
			// Select the current unit and verify its dot switches to OnPrimary over Primary fill.
			calClick(t, tt.Tester, tc.current)
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			imgSelected := tt.Image()
			if got := imgSelected.RGBAAt(int(cur.X+6), int(cur.Y+6)); !pixelWithinOne(got, tok.Action.Primary) {
				t.Errorf("selected current %s fill = %v, want %v", tc.name, got, tok.Action.Primary)
			}
			if !rectHasColor(imgSelected, dotArea(cur), tok.Action.OnPrimary) {
				t.Errorf("selected current %s missing bottom dot in %v", tc.name, tok.Action.OnPrimary)
			}
		})
	}
}

func TestCalendarKeyboardFocusSuppressesStationaryHover(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			today := calDay(2026, time.November, 12)
			value := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: today, End: today}})
			var state calendar.State
			pad := ui.NewSignal(float32(20))
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(pad.Get()))
				})).Children(func() {
					calendar.Calendar(&state, value, calendar.Options{
						Today: constTime(today),
						Mode:  calendar.Day,
					})
				})
			}, testkit.WithSize(340, 420), testkit.WithMode(mode))
			tt.SetLocale("en")
			tok := tt.Tokens().Peek()

			dayRect := func(label string) ui.Rect {
				t.Helper()
				info, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok {
					t.Fatalf("missing day %q", label)
				}
				return info.Bounds
			}
			nov15 := dayRect("November 15, 2026")
			nov16 := dayRect("November 16, 2026")

			// Click Nov 15 with the mouse (focusVisible is initially false) and keep pointer resting on Nov 15.
			tt.MoveTo(ui.Point{X: nov15.X + nov15.W/2, Y: nov15.Y + nov15.H/2})
			tt.ClickAt(ui.Point{X: nov15.X + nov15.W/2, Y: nov15.Y + nov15.H/2})

			// Press Right arrow without moving the mouse.
			tt.Key(0, ui.KeyRight)
			if !tt.Focused("November 16, 2026") {
				t.Fatal("Right arrow did not focus November 16, 2026")
			}
			img := tt.Image()
			if !rectHasColor(img, ui.Rect{X: nov16.X, Y: nov16.Y, W: nov16.W, H: 4}, tok.Focus.Ring) {
				t.Errorf("focused cell missing visible keyboard focus ring (%v) while pointer rested in grid", tok.Focus.Ring)
			}
			if got := img.RGBAAt(int(nov15.X+10), int(nov15.Y+6)); !pixelWithinOne(got, tok.Action.Primary) {
				t.Errorf("stationary pointer kept hover fill on selected cell: got %v, want rest %v", got, tok.Action.Primary)
			}

			// Shifting the calendar's layout without moving the pointer must NOT falsely exit keyboard navigation.
			pad.Set(24)
			tt.Frame()
			tt.Frame()
			nov15Shifted := dayRect("November 15, 2026")
			nov16Shifted := dayRect("November 16, 2026")
			if nov15Shifted.X <= nov15.X || nov15Shifted.Y <= nov15.Y {
				t.Fatalf("expected padding shift to move calendar layout: before=%+v after=%+v", nov15, nov15Shifted)
			}
			imgShifted := tt.Image()
			if !rectHasColor(imgShifted, ui.Rect{X: nov16Shifted.X, Y: nov16Shifted.Y, W: nov16Shifted.W, H: 4}, tok.Focus.Ring) {
				t.Errorf("layout shift dropped visible keyboard focus ring")
			}
			if got := imgShifted.RGBAAt(int(nov15Shifted.X+10), int(nov15Shifted.Y+6)); !pixelWithinOne(got, tok.Action.Primary) {
				t.Errorf("layout shift falsely restored hover fill on selected cell: got %v, want rest %v", got, tok.Action.Primary)
			}

			// A real pointer move on the shifted selected cell restores PrimaryHover immediately.
			tt.MoveTo(ui.Point{X: nov15Shifted.X + nov15Shifted.W/2 + 2, Y: nov15Shifted.Y + nov15Shifted.H/2})
			if got := tt.Image().RGBAAt(int(nov15Shifted.X+10), int(nov15Shifted.Y+6)); !pixelWithinOne(got, tok.Action.PrimaryHover) {
				t.Errorf("real pointer move after layout shift did not restore hover fill: got %v, want %v", got, tok.Action.PrimaryHover)
			}

			// Re-enter keyboard navigation on Nov 16, then test unselected hover restoration and PageDown suppression.
			tt.Key(0, ui.KeyLeft)
			tt.Key(0, ui.KeyRight)
			nov17 := dayRect("November 17, 2026")
			tt.MoveTo(ui.Point{X: nov17.X + nov17.W/2, Y: nov17.Y + nov17.H/2})
			hoverFace := theme.Composite(tok.Surface.Hover, tok.Surface.Canvas)
			if got := tt.Image().RGBAAt(int(nov17.X+6), int(nov17.Y+6)); !pixelWithinOne(got, hoverFace) {
				t.Fatalf("real pointer move did not restore hover on nov17: got %v, want %v", got, hoverFace)
			}

			tt.Key(0, ui.KeyPageDown)
			if !tt.Focused("December 16, 2026") {
				t.Fatal("PageDown did not focus December 16, 2026")
			}
			dec16 := dayRect("December 16, 2026")
			imgAfterPage := tt.Image()
			if !rectHasColor(imgAfterPage, ui.Rect{X: dec16.X, Y: dec16.Y, W: dec16.W, H: 4}, tok.Focus.Ring) {
				t.Errorf("PageDown target missing visible keyboard focus ring while pointer rested in grid")
			}
			if got := imgAfterPage.RGBAAt(int(nov17.X+6), int(nov17.Y+6)); pixelWithinOne(got, hoverFace) {
				t.Errorf("stationary pointer painted hover fill during keyboard PageDown navigation")
			}

			beforeMove := append([]byte(nil), imgAfterPage.Pix...)
			tt.MoveTo(ui.Point{X: nov17.X + nov17.W/2 + 4, Y: nov17.Y + nov17.H/2})
			if bytes.Equal(beforeMove, tt.Image().Pix) {
				t.Errorf("real pointer movement did not restore hover visual state")
			}
		})
	}
}

func TestCalendarHeaderTextFollowsDynamicThemedSubtree(t *testing.T) {
	today := calDay(2026, time.November, 12)
	// Disable today so the header "Today" button renders its disabled text color,
	// and also hover the month heading button to test Hover text color.
	cons := calendar.DateConstraints{
		DisabledDate: func(d time.Time) bool { return d.Day() == 12 },
	}
	render := func(dynamicFlip bool) (headingHoverPix, disabledTodayPix []byte) {
		val := newCalValue(calendar.CalendarValue{})
		var state calendar.State
		darkTheme := ui.DarkTheme()
		var subTheme *ui.Signal[*ui.Theme]
		var opts []testkit.Option
		if dynamicFlip {
			subTheme = ui.NewSignal(ui.LightTheme())
			opts = []testkit.Option{testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true)}
		} else {
			subTheme = ui.NewSignal(darkTheme)
			opts = []testkit.Option{testkit.WithSize(420, 440), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true)}
		}
		tt := testkit.New(t, func() {
			ui.Themed(subTheme).Children(func() {
				ui.Box().Style(s.Padding(16), s.Background(s.RGB(0x18, 0x18, 0x1B))).Children(func() {
					calendar.Calendar(&state, val, calendar.Options{
						Today:       constTime(today),
						ShowToday:   true,
						Constraints: constConstraints(cons),
					})
				})
			})
		}, opts...)
		tt.SetLocale("en")
		tt.Frame()
		if dynamicFlip {
			subTheme.Set(darkTheme)
			tt.Frame()
			tt.Frame()
		}
		heading := tt.MustAccessByRole(ui.RoleButton, "November 2026")
		todayBtn := tt.MustAccessByRole(ui.RoleButton, "Today")
		tt.MoveTo(heading.Bounds.Center())
		tt.Frame()
		return captureRectPixels(t, tt, heading.Bounds), captureRectPixels(t, tt, todayBtn.Bounds)
	}

	refHeading, refToday := render(false)
	dynHeading, dynToday := render(true)
	if !bytes.Equal(refHeading, dynHeading) {
		t.Fatal("hovered calendar heading text ignored dynamic ui.Themed dark subtree override")
	}
	if !bytes.Equal(refToday, dynToday) {
		t.Fatal("disabled calendar Today button text ignored dynamic ui.Themed dark subtree override")
	}
}

func TestCalendarDrawPreservesHighContrastUnderNativeTheme(t *testing.T) {
	today := calDay(2026, time.November, 12)
	rawNative := ui.LightTheme()
	adoptedNative := theme.TokensPtrForPreferences(rawNative, ui.Preferences{HighContrast: true}).Native

	t.Run("day-cell-focus-ring", func(t *testing.T) {
		capture := func(winTheme *ui.Theme) []byte {
			val := newCalValue(calendar.CalendarValue{})
			var state calendar.State
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(winTheme)
				ui.Box().Style(s.Padding(16)).Children(func() {
					calendar.Calendar(&state, val, calendar.Options{Today: constTime(today)})
				})
			}, testkit.WithSize(420, 440), testkit.WithoutTheme(), testkit.WithHighContrast(true), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			if err := tt.Focus("November 12, 2026"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyRight)
			tt.Frame()
			cell := tt.MustAccessByRole(ui.RoleButton, "November 13, 2026")
			return captureRectPixels(t, tt, cell.Bounds)
		}
		if !bytes.Equal(capture(adoptedNative), capture(rawNative)) {
			t.Fatal("day cell DrawOver focus ring dropped HighContrast under native theme")
		}
	})

	t.Run("unit-cell-focus-ring", func(t *testing.T) {
		capture := func(winTheme *ui.Theme) []byte {
			val := newCalValue(calendar.CalendarValue{})
			var state calendar.State
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(winTheme)
				ui.Box().Style(s.Padding(16)).Children(func() {
					calendar.Calendar(&state, val, calendar.Options{Mode: calendar.Month, Today: constTime(today)})
				})
			}, testkit.WithSize(420, 440), testkit.WithoutTheme(), testkit.WithHighContrast(true), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			if err := tt.Focus("Nov"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyRight)
			tt.Frame()
			cell := tt.MustAccessByRole(ui.RoleButton, "Dec")
			return captureRectPixels(t, tt, cell.Bounds)
		}
		if !bytes.Equal(capture(adoptedNative), capture(rawNative)) {
			t.Fatal("unit cell DrawOver focus ring dropped HighContrast under native theme")
		}
	})

	t.Run("date-reel-drum-focus-ring", func(t *testing.T) {
		capture := func(winTheme *ui.Theme) []byte {
			val := ui.NewSignal(today.Add(14 * time.Hour))
			var state calendar.DateReelState
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(winTheme)
				ui.Box().Style(s.Padding(16)).Children(func() {
					calendar.DateReel(&state, val, calendar.DateReelOptions{
						Label:  prop.Str("Time"),
						Layout: calendar.DateReelTime,
						Clock:  calendar.DateReelClock24,
						Today:  constTime(today),
					})
				})
			}, testkit.WithSize(460, 440), testkit.WithoutTheme(), testkit.WithHighContrast(true), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			hour := tt.MustAccessByRole(ui.RoleStepper, "Hour")
			return captureRectPixels(t, tt, hour.Bounds)
		}
		if !bytes.Equal(capture(adoptedNative), capture(rawNative)) {
			t.Fatal("DateReel drum Draw dropped HighContrast under native theme")
		}
	})
}

func TestDatePopupKeyboardRingsSurviveScrollClipping(t *testing.T) {
	var state calendar.DateFieldState
	today := calDay(2026, 11, 12)
	value := ui.NewSignal(calendar.DateRange{Start: today, End: today})
	tt := testkit.New(t, func() {
		calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
			Label: prop.Str("Period"), Today: constTime(today),
			Presets: constRangePresets([]calendar.DateRangePreset{{ID: "later", Label: "Later", Range: calendar.DateRange{Start: calDay(2026, 11, 13), End: calDay(2026, 11, 14)}}}),
		})
	}, testkit.WithSize(900, 660), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	clickDateField(t, tt.Tester, "Period")
	for _, label := range []string{"November 2026", "Later"} {
		tt.MustFocus(label)
		tt.Frame()
		r := tt.MustAccessByRole(ui.RoleButton, label).Bounds
		for _, edge := range []ui.Rect{
			{X: r.X + r.W/2, Y: r.Y - 6, W: 2, H: 10},
			{X: r.X - 6, Y: r.Y + r.H/2, W: 10, H: 2},
		} {
			if !rectHasColor(tt.Image(), edge, tt.Tokens().Peek().Focus.Ring) {
				t.Errorf("%s missing keyboard ring at %v", label, edge)
			}
		}
	}
}

func TestDatePopupFocusRingSurvivesNativeThemeSwitch(t *testing.T) {
	var ctx *ui.Context
	var state calendar.DateFieldState
	today := calDay(2026, 11, 12)
	value := ui.NewSignal(calendar.DateRange{Start: today, End: today})
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ctx.SetTheme(ui.LightTheme())
		ctx.SetTooltipStyle(s.Shadow(s.BoxShadow{})) // Keep the arrow tooltip from tinting the sampled edge.
		calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
			Label: prop.Str("Period"), Today: constTime(today),
			Presets: constRangePresets([]calendar.DateRangePreset{{ID: "today", Label: "Today", Range: value.Peek()}}),
		})
	}, testkit.WithSize(900, 660), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	clickDateField(t, tt.Tester, "Period")
	dark := *ui.DarkTheme()
	dark.Focus.A = 255 // Match the ring independently of the surface underneath.
	ctx.SetTheme(&dark)
	tt.Frame()
	tt.Frame()
	for _, label := range []string{"November 2026", "Next page", "Today"} {
		tt.MustFocus(label)
		r := tt.MustAccessByRole(ui.RoleButton, label).Bounds
		if !tt.AreaHasColor(ui.Rect{X: r.X + r.W/2, Y: r.Y, W: 2, H: 3}, dark.Focus, 1) {
			t.Errorf("%s lost the top of its ring after a theme switch", label)
		}
	}
}
