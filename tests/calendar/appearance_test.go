package calendar_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pixelWithinOne(got color.RGBA, want ui.Color) bool {
	dr := int(got.R) - int(want.R)
	dg := int(got.G) - int(want.G)
	db := int(got.B) - int(want.B)
	return got.A == want.A && max(dr, dg, db) <= 1 && min(dr, dg, db) >= -1
}

func rectHasColor(img *image.RGBA, r ui.Rect, want ui.Color) bool {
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
			a := theme.NewAppearance(o)
			tok := theme.TokensForAppearance(a)
			today := calDay(2026, time.November, 20)
			start := calDay(2026, time.November, 10)
			value := calendar.CalendarValue{DateRange: calendar.DateRange{Start: start, End: start.AddDate(0, 0, 2)}}
			var state calendar.State
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				ui.Column(c).Fill().Padding(20).Children(func() {
					calendar.Calendar(c, &state, calendar.Options{
						Today: today, Value: value, Mode: calendar.CalendarRange,
						OnChange: func(next calendar.CalendarValue) { value = next },
					})
				})
			}, 340, 420)
			tt.SetLocale("en")
			day := func(label string, wantSelected bool) ui.Rect {
				t.Helper()
				info, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok || info.Checked != wantSelected {
					t.Fatalf("day %q selected=%v, want %v: %+v", label, info.Checked, wantSelected, info)
				}
				return info.Bounds
			}
			endpoint := day("November 10, 2026", true)
			middle := day("November 11, 2026", true)
			todayCell := day("November 20, 2026", false)
			ordinaryCell := day("November 18, 2026", false)
			check := func(label string, x, y float32, c ui.Color) {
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

			// Unselected Today stays on the resting canvas (no box border colliding with selection)
			// and shows a subtle bottom indicator dot distinct from both ordinary and selected days.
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
			tt.Move(endpoint.X+endpoint.W/2, endpoint.Y+endpoint.H/2)
			check("selected hover", endpoint.X+10, endpoint.Y+6, tok.Action.PrimaryHover)
			tt.Press(endpoint.X+endpoint.W/2, endpoint.Y+endpoint.H/2)
			check("selected press", endpoint.X+10, endpoint.Y+6, tok.Action.PrimaryPressed)
		})
	}
}

func TestCalendarRangePreviewBand(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := theme.TokensForAppearance(a)
			today := calDay(2026, time.November, 12)
			value := calendar.CalendarValue{}
			var state calendar.State
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				ui.Column(c).Fill().Padding(20).Children(func() {
					calendar.Calendar(c, &state, calendar.Options{
						Today: today, Value: value, Mode: calendar.CalendarRange,
						Constraints: calendar.DateConstraints{MaxDays: 5},
						OnChange:    func(next calendar.CalendarValue) { value = next },
					})
				})
			}, 340, 420)
			tt.SetLocale("en")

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
			calClick(t, tt, "November 10, 2026")
			nov10 := dayRect("November 10, 2026")
			nov12 := dayRect("November 12, 2026")
			nov13 := dayRect("November 13, 2026")
			nov14 := dayRect("November 14, 2026")
			nov18 := dayRect("November 18, 2026")
			canvasRGBA := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
			if got := sample(nov12); got != canvasRGBA {
				t.Fatalf("before hover: nov12 = %v, want canvas %v", got, canvasRGBA)
			}

			// 2. Hover candidate End (Nov 14): interior (Nov 12, Nov 13) paints preview band,
			// candidate End paints Selection.SurfaceHover, Start remains Action.Primary.
			tt.Move(nov14.X+nov14.W/2, nov14.Y+nov14.H/2)
			if got := sample(nov12); got == canvasRGBA {
				t.Fatalf("forward hover preview did not tint interior day nov12 (%v)", got)
			}
			if got := sample(nov13); got == canvasRGBA {
				t.Fatalf("forward hover preview did not tint interior day nov13 (%v)", got)
			}
			if !pixelWithinOne(sample(nov10), tok.Action.Primary) {
				t.Fatalf("start endpoint changed during preview: got %v", sample(nov10))
			}
			wantEnd := theme.Composite(tok.Selection.SurfaceHover, tok.Surface.Canvas)
			if !pixelWithinOne(sample(nov14), wantEnd) {
				t.Fatalf("preview candidate end = %v, want %v", sample(nov14), wantEnd)
			}

			// 3. Hovering a blocked day beyond MaxDays (Nov 18) clears the preview band.
			tt.Move(nov18.X+nov18.W/2, nov18.Y+nov18.H/2)
			if got := sample(nov12); got != canvasRGBA {
				t.Fatalf("blocked candidate left stale preview on nov12: got %v", got)
			}

			// 4. Reverse preview: hover earlier day (Nov 7) tints Nov 8 and Nov 9.
			nov7 := dayRect("November 7, 2026")
			nov8 := dayRect("November 8, 2026")
			tt.Move(nov7.X+nov7.W/2, nov7.Y+nov7.H/2)
			if got := sample(nov8); got == canvasRGBA {
				t.Fatalf("reverse hover preview did not tint nov8 (%v)", got)
			}

			// 5. Moving pointer outside the grid clears preview cleanly.
			tt.Move(2, 2)
			if got := sample(nov8); got != canvasRGBA {
				t.Fatalf("leaving calendar did not clear preview on nov8: got %v", got)
			}

			// 6. Keyboard focus navigation previews the span and Enter commits it.
			calClick(t, tt, "November 10, 2026")
			calClick(t, tt, "November 10, 2026") // re-start range at Nov 10
			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeyRight) // cursor on Nov 12
			nov11 := dayRect("November 11, 2026")
			if got := sample(nov11); got == canvasRGBA {
				t.Fatalf("keyboard range preview did not tint nov11 (%v)", got)
			}
			tt.Key(0, ui.KeyEnter)
			if value.Start.Day() != 10 || value.End.Day() != 12 {
				t.Fatalf("keyboard Enter did not complete previewed range: %+v", value.DateRange)
			}
		})
	}

	// Closing a DateRangePicker popover mid-preview and reopening with a bound
	// single-endpoint Start must not retain stale preview state, and a two-month
	// picker must preview cleanly across month boundaries.
	t.Run("popover-dismiss-and-cross-month-preview", func(t *testing.T) {
		a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tok := theme.TokensForAppearance(a)
		today := calDay(2026, time.November, 12)
		value := calendar.DateRange{Start: calDay(2026, time.November, 10)}
		var field calendar.DateFieldState
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(a.Theme)
			ui.Column(c).Fill().Padding(20).Children(func() {
				calendar.DateRangePicker(c, &field, &value, calendar.DateRangePickerOptions{
					Label: "Period", Today: today, Months: 2,
				})
			})
		}, 900, 700)
		tt.SetLocale("en")
		clickDateField(t, tt, "Period")
		nov14, _ := tt.AccessByRole(ui.RoleButton, "November 14, 2026")
		nov12, _ := tt.AccessByRole(ui.RoleButton, "November 12, 2026")
		tt.Move(nov14.Bounds.X+nov14.Bounds.W/2, nov14.Bounds.Y+nov14.Bounds.H/2)
		overlayRGBA := color.RGBA{R: tok.Surface.Overlay.R, G: tok.Surface.Overlay.G, B: tok.Surface.Overlay.B, A: 255}
		if got := tt.Image().RGBAAt(int(nov12.Bounds.X+6), int(nov12.Bounds.Y+6)); got == overlayRGBA {
			t.Fatalf("expected active range preview in DateRangePicker before dismiss")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.Move(2, 2)
		clickDateField(t, tt, "Period")
		nov10After, _ := tt.AccessByRole(ui.RoleButton, "November 10, 2026")
		nov12After, _ := tt.AccessByRole(ui.RoleButton, "November 12, 2026")
		if got := tt.Image().RGBAAt(int(nov10After.Bounds.X+10), int(nov10After.Bounds.Y+6)); !pixelWithinOne(got, tok.Action.Primary) {
			t.Fatalf("bound Start endpoint missing after reopen: got %v, want %v", got, tok.Action.Primary)
		}
		if got := tt.Image().RGBAAt(int(nov12After.Bounds.X+6), int(nov12After.Bounds.Y+6)); got != overlayRGBA {
			t.Fatalf("reopened DateRangePicker with bound Start retained stale preview tint on nov12: got %v, want %v", got, overlayRGBA)
		}

		// Cross-month preview: complete current range then start a new one at Nov 28 and hover Dec 3.
		calClick(t, tt, "November 28, 2026")
		calClick(t, tt, "November 28, 2026")
		dec3, ok := tt.AccessByRole(ui.RoleButton, "December 3, 2026")
		if !ok {
			t.Fatal("missing December 3, 2026 in two-month picker")
		}
		tt.Move(dec3.Bounds.X+dec3.Bounds.W/2, dec3.Bounds.Y+dec3.Bounds.H/2)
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

	// Hover preview must resolve in the same build pass without a second build or duplicate candidate range scan.
	t.Run("single-pass-preview-avoids-extra-build", func(t *testing.T) {
		a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tok := theme.TokensForAppearance(a)
		today := calDay(2026, time.November, 12)
		value := calendar.CalendarValue{DateRange: calendar.DateRange{Start: calDay(2026, time.November, 10)}}
		var state calendar.State
		builds, predicateCalls := 0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			c.SetTheme(a.Theme)
			ui.Column(c).Fill().Padding(20).Children(func() {
				calendar.Calendar(c, &state, calendar.Options{
					Today: today, Value: value, Mode: calendar.CalendarRange,
					Constraints: calendar.DateConstraints{
						DisabledDate: func(d time.Time) bool {
							predicateCalls++
							return d.Day() == 25
						},
					},
					OnChange: func(next calendar.CalendarValue) { value = next },
				})
			})
		}, 340, 420)
		tt.SetLocale("en")
		nov12, _ := tt.AccessByRole(ui.RoleButton, "November 12, 2026")
		nov14, _ := tt.AccessByRole(ui.RoleButton, "November 14, 2026")
		canvasRGBA := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}

		builds, predicateCalls = 0, 0
		tt.Move(nov14.Bounds.X+nov14.Bounds.W/2, nov14.Bounds.Y+nov14.Bounds.H/2)
		if builds != 1 {
			t.Fatalf("hover preview ran %d builds, want 1", builds)
		}
		if tt.FramePending() {
			t.Fatal("hover preview scheduled an unnecessary follow-up frame")
		}
		if got := tt.Image().RGBAAt(int(nov12.Bounds.X+6), int(nov12.Bounds.Y+6)); got == canvasRGBA {
			t.Fatalf("same-pass hover preview did not tint nov12 (%v)", got)
		}
		hoverCalls := predicateCalls

		// Leaving the grid should also resolve in one pass with the same single-grid predicate count.
		builds, predicateCalls = 0, 0
		tt.Move(2, 2)
		if builds != 1 {
			t.Fatalf("leaving preview ran %d builds, want 1", builds)
		}
		if hoverCalls != predicateCalls {
			t.Fatalf("candidate hover ran extra DisabledDate scans: hover=%d leave=%d", hoverCalls, predicateCalls)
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
		{"month", calendar.CalendarMonth, "Nov", "Mar", "Jun", calDay(2026, time.March, 1)},
		{"quarter", calendar.CalendarQuarter, "Q4", "Q1", "Q2", calDay(2026, time.January, 1)},
		{"year", calendar.CalendarYear, "2026", "2025", "2027", calDay(2025, time.January, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			tok := theme.TokensForAppearance(a)
			today := calDay(2026, time.November, 12)
			value := calendar.CalendarValue{DateRange: calendar.DateRange{Start: tc.valueDate, End: tc.valueDate}}
			var state calendar.State
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				ui.Column(c).Fill().Padding(20).Children(func() {
					calendar.Calendar(c, &state, calendar.Options{
						Today: today, Value: value, Mode: tc.mode,
						OnChange: func(next calendar.CalendarValue) { value = next },
					})
				})
			}, 340, 340)
			tt.SetLocale("en")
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
			calClick(t, tt, tc.current)
			tt.Move(2, 2)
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
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := theme.TokensForAppearance(a)
			today := calDay(2026, time.November, 12)
			value := calendar.CalendarValue{DateRange: calendar.DateRange{Start: today, End: today}}
			var state calendar.State
			pad := float32(20)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				ui.Column(c).Fill().Padding(pad).Children(func() {
					calendar.Calendar(c, &state, calendar.Options{
						Today: today, Value: value, Mode: calendar.CalendarDay,
						OnChange: func(next calendar.CalendarValue) { value = next },
					})
				})
			}, 340, 420)
			tt.SetLocale("en")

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
			tt.Move(nov15.X+nov15.W/2, nov15.Y+nov15.H/2)
			tt.ClickAt(nov15.X+nov15.W/2, nov15.Y+nov15.H/2)

			// Press Right arrow without moving the mouse: focus moves to Nov 16 and MUST show the focus ring,
			// while stationary pointer over Nov 15 must NOT show hover wash.
			tt.Key(0, ui.KeyRight)
			if !tt.Focused("November 16, 2026") {
				t.Fatal("Right arrow did not focus November 16, 2026")
			}
			img := tt.Image()
			if !rectHasColor(img, ui.Rect{X: nov16.X, Y: nov16.Y, W: nov16.W, H: 4}, tok.Focus.Ring) {
				t.Errorf("focused cell missing visible keyboard focus ring (%v) while pointer rested in grid", tok.Focus.Ring)
			}
			// Nov 15 is selected (solid Primary); check it does not show PrimaryHover while pointer is stationary.
			if got := img.RGBAAt(int(nov15.X+10), int(nov15.Y+6)); !pixelWithinOne(got, tok.Action.Primary) {
				t.Errorf("stationary pointer kept hover fill on selected cell: got %v, want rest %v", got, tok.Action.Primary)
			}

			// Shifting the calendar's layout without moving the pointer must NOT falsely exit keyboard navigation.
			pad = 24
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
			tt.Move(nov15Shifted.X+nov15Shifted.W/2+2, nov15Shifted.Y+nov15Shifted.H/2)
			if got := tt.Image().RGBAAt(int(nov15Shifted.X+10), int(nov15Shifted.Y+6)); !pixelWithinOne(got, tok.Action.PrimaryHover) {
				t.Errorf("real pointer move after layout shift did not restore hover fill: got %v, want %v", got, tok.Action.PrimaryHover)
			}

			// Re-enter keyboard navigation on Nov 16, then test unselected hover restoration and PageDown suppression.
			tt.Key(0, ui.KeyLeft)
			tt.Key(0, ui.KeyRight)
			nov17 := dayRect("November 17, 2026")
			tt.Move(nov17.X+nov17.W/2, nov17.Y+nov17.H/2) // real move restores hover on nov17
			hoverFace := theme.Composite(tok.Surface.Hover, tok.Surface.Canvas)
			if got := tt.Image().RGBAAt(int(nov17.X+6), int(nov17.Y+6)); !pixelWithinOne(got, hoverFace) {
				t.Fatalf("real pointer move did not restore hover on nov17: got %v, want %v", got, hoverFace)
			}

			// Now press PageDown while pointer stays stationary over nov17's screen coordinates.
			tt.Key(0, ui.KeyPageDown)
			if !tt.Focused("December 16, 2026") {
				t.Fatal("PageDown did not focus December 16, 2026")
			}
			dec16 := dayRect("December 16, 2026")
			imgAfterPage := tt.Image()
			if !rectHasColor(imgAfterPage, ui.Rect{X: dec16.X, Y: dec16.Y, W: dec16.W, H: 4}, tok.Focus.Ring) {
				t.Errorf("PageDown target missing visible keyboard focus ring while pointer rested in grid")
			}
			// The cell underneath the stationary pointer at nov17's coordinates must not show hover fill.
			if got := imgAfterPage.RGBAAt(int(nov17.X+6), int(nov17.Y+6)); pixelWithinOne(got, hoverFace) {
				t.Errorf("stationary pointer painted hover fill during keyboard PageDown navigation")
			}

			// Real pointer motion restores hover immediately.
			beforeMove := append([]byte(nil), imgAfterPage.Pix...)
			tt.Move(nov17.X+nov17.W/2+4, nov17.Y+nov17.H/2)
			if bytes.Equal(beforeMove, tt.Image().Pix) {
				t.Errorf("real pointer movement did not restore hover visual state")
			}
		})
	}
}
