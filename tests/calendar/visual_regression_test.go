package calendar_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDatePickersEmbedClearButtonInsideTrigger(t *testing.T) {
	today := time.Date(2026, time.November, 12, 14, 30, 0, 0, time.UTC)

	for _, dir := range []struct {
		name string
		val  ui.Direction
	}{
		{"LTR", ui.LeftToRight},
		{"RTL", ui.RightToLeft},
	} {
		t.Run(dir.name+"/DatePicker", func(t *testing.T) {
			var st calendar.DateFieldState
			val := today
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.DatePicker(c, &st, &val, calendar.DatePickerOptions{
					Label:     "Due date",
					Today:     today,
					Clearable: true,
				})
			}, 480, 200)
			tt.SetLocale("en")
			tt.SetDirection(dir.val)
			tt.Frame()
			trig, ok := tt.AccessByRole(ui.RolePopUpButton, "Due date")
			if !ok {
				t.Fatal("missing DatePicker trigger")
			}
			clr, ok := tt.AccessByRole(ui.RoleButton, "Clear date")
			if !ok {
				t.Fatal("missing DatePicker clear button")
			}
			if clr.Bounds.X < trig.Bounds.X || clr.Bounds.X+clr.Bounds.W > trig.Bounds.X+trig.Bounds.W ||
				clr.Bounds.Y < trig.Bounds.Y || clr.Bounds.Y+clr.Bounds.H > trig.Bounds.Y+trig.Bounds.H {
				t.Fatalf("%s clear button outside trigger frame: clear=%+v trigger=%+v", dir.name, clr.Bounds, trig.Bounds)
			}
			// Verify Tab order: trigger first, then embedded clear button.
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if cur, _ := tt.AccessByRole(ui.RolePopUpButton, "Due date"); !cur.Focused {
				t.Fatalf("%s expected trigger focused on first Tab", dir.name)
			}
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if cur, _ := tt.AccessByRole(ui.RoleButton, "Clear date"); !cur.Focused {
				t.Fatalf("%s expected clear button focused on second Tab", dir.name)
			}
			if err := tt.Click("Clear date"); err != nil {
				t.Fatal(err)
			}
			if !val.IsZero() || st.Open {
				t.Fatalf("%s clicking inline clear failed or opened popup: val=%v open=%v", dir.name, val, st.Open)
			}
		})

		t.Run(dir.name+"/DateRangePicker", func(t *testing.T) {
			var st calendar.DateFieldState
			val := calendar.DateRange{Start: today, End: today.AddDate(0, 0, 5)}
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.DateRangePicker(c, &st, &val, calendar.DateRangePickerOptions{
					Label:     "Period",
					Today:     today,
					Clearable: true,
				})
			}, 480, 200)
			tt.SetLocale("en")
			tt.SetDirection(dir.val)
			tt.Frame()
			trig, ok := tt.AccessByRole(ui.RolePopUpButton, "Period")
			if !ok {
				t.Fatal("missing DateRangePicker trigger")
			}
			clr, ok := tt.AccessByRole(ui.RoleButton, "Clear date")
			if !ok {
				t.Fatal("missing DateRangePicker clear button")
			}
			if clr.Bounds.X < trig.Bounds.X || clr.Bounds.X+clr.Bounds.W > trig.Bounds.X+trig.Bounds.W ||
				clr.Bounds.Y < trig.Bounds.Y || clr.Bounds.Y+clr.Bounds.H > trig.Bounds.Y+trig.Bounds.H {
				t.Fatalf("%s range clear button outside trigger: clear=%+v trigger=%+v", dir.name, clr.Bounds, trig.Bounds)
			}
			if err := tt.Click("Clear date"); err != nil {
				t.Fatal(err)
			}
			if !val.Start.IsZero() || !val.End.IsZero() || st.Open {
				t.Fatalf("%s clicking inline range clear failed or opened popup: val=%+v open=%v", dir.name, val, st.Open)
			}
		})

		t.Run(dir.name+"/DateReelPicker", func(t *testing.T) {
			var st calendar.DateReelFieldState
			val := today
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.DateReelPicker(c, &st, &val, calendar.DateReelPickerOptions{
					DateReelOptions: calendar.DateReelOptions{
						Label:        "Schedule",
						Today:        today,
						ReduceMotion: true,
					},
					Clearable: true,
				})
			}, 480, 200)
			tt.SetLocale("en")
			tt.SetDirection(dir.val)
			tt.Frame()
			trig, ok := tt.AccessByRole(ui.RolePopUpButton, "Schedule")
			if !ok {
				t.Fatal("missing DateReelPicker trigger")
			}
			clr, ok := tt.AccessByRole(ui.RoleButton, "Clear date and time")
			if !ok {
				t.Fatal("missing DateReelPicker clear button")
			}
			if clr.Bounds.X < trig.Bounds.X || clr.Bounds.X+clr.Bounds.W > trig.Bounds.X+trig.Bounds.W ||
				clr.Bounds.Y < trig.Bounds.Y || clr.Bounds.Y+clr.Bounds.H > trig.Bounds.Y+trig.Bounds.H {
				t.Fatalf("%s reel clear button outside trigger: clear=%+v trigger=%+v", dir.name, clr.Bounds, trig.Bounds)
			}
			if err := tt.Click("Clear date and time"); err != nil {
				t.Fatal(err)
			}
			if !val.IsZero() || st.Open {
				t.Fatalf("%s clicking inline reel clear failed or opened popup: val=%v open=%v", dir.name, val, st.Open)
			}
		})
	}

	t.Run("LongTruncatedTextStillHitsInlineClear", func(t *testing.T) {
		var st calendar.DateFieldState
		val := calendar.DateRange{
			Start: time.Date(2026, time.September, 28, 0, 0, 0, 0, time.UTC),
			End:   time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC),
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(220).Children(func() {
				calendar.DateRangePicker(c, &st, &val, calendar.DateRangePickerOptions{
					Label:     "Long period",
					Today:     today,
					Clearable: true,
				})
			})
		}, 260, 200)
		tt.SetLocale("en")
		tt.Frame()
		trig, ok := tt.AccessByRole(ui.RolePopUpButton, "Long period")
		if !ok {
			t.Fatal("missing trigger")
		}
		clr, ok := tt.AccessByRole(ui.RoleButton, "Clear date")
		if !ok {
			t.Fatal("missing clear button")
		}
		if clr.Bounds.X < trig.Bounds.X || clr.Bounds.X+clr.Bounds.W > trig.Bounds.X+trig.Bounds.W {
			t.Fatalf("narrow clear button escaped trigger: clear=%+v trigger=%+v", clr.Bounds, trig.Bounds)
		}
		tt.ClickAt(clr.Bounds.X+clr.Bounds.W/2, clr.Bounds.Y+clr.Bounds.H/2)
		tt.Frame()
		if !val.Start.IsZero() || !val.End.IsZero() || st.Open {
			t.Fatalf("clicking clear button in narrow truncated trigger failed: val=%+v open=%v", val, st.Open)
		}
	})
}

func TestDateReelCJKColumnOrderFocusPreservationAndLeapDay(t *testing.T) {
	today := time.Date(2026, time.November, 12, 14, 30, 0, 0, time.UTC)

	t.Run("CJK-YMD-order-and-focus-identity", func(t *testing.T) {
		val := today
		var state calendar.DateReelState
		tt := ui.NewTester(func(c *ui.Context) {
			calendar.DateReel(c, &state, &val, calendar.DateReelOptions{
				Label:        "日期时间",
				Layout:       calendar.DateReelCalendar,
				Clock:        calendar.DateReelClock24,
				Today:        today,
				ReduceMotion: true,
			})
		}, 620, 460)
		// Start in English (M-D-Y) and focus the Month column.
		tt.SetLocale("en")
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		enMonth, okEM := tt.AccessByRole(ui.RoleStepper, "Month")
		enDay, okED := tt.AccessByRole(ui.RoleStepper, "Day")
		enYear, okEY := tt.AccessByRole(ui.RoleStepper, "Year")
		if !okEM || !okED || !okEY {
			t.Fatalf("missing English calendar reel columns: m=%v d=%v y=%v", okEM, okED, okEY)
		}
		if !(enMonth.Bounds.X < enDay.Bounds.X && enDay.Bounds.X < enYear.Bounds.X) {
			t.Fatalf("expected en M-D-Y order, got X: month=%.1f day=%.1f year=%.1f", enMonth.Bounds.X, enDay.Bounds.X, enYear.Bounds.X)
		}
		if !enMonth.Focused {
			t.Fatalf("expected English Month column focused before locale switch, got %+v", enMonth)
		}

		// Switch to zh-Hans (Y-M-D): columns reorder AND logical Month keeps focus.
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		year, okY := tt.AccessByRole(ui.RoleStepper, "年份")
		month, okM := tt.AccessByRole(ui.RoleStepper, "月份")
		day, okD := tt.AccessByRole(ui.RoleStepper, "日期")
		hour, okH := tt.AccessByRole(ui.RoleStepper, "小时")
		minute, okMin := tt.AccessByRole(ui.RoleStepper, "分钟")
		if !okY || !okM || !okD || !okH || !okMin {
			t.Fatalf("missing Chinese calendar reel columns: y=%v m=%v d=%v h=%v min=%v", okY, okM, okD, okH, okMin)
		}
		if !(year.Bounds.X < month.Bounds.X && month.Bounds.X < day.Bounds.X && day.Bounds.X < hour.Bounds.X && hour.Bounds.X < minute.Bounds.X) {
			t.Fatalf("expected zh-Hans Y-M-D-H-M order, got X: year=%.1f month=%.1f day=%.1f hour=%.1f min=%.1f",
				year.Bounds.X, month.Bounds.X, day.Bounds.X, hour.Bounds.X, minute.Bounds.X)
		}
		if !month.Focused || year.Focused {
			t.Fatalf("expected logical Month column to keep focus after en->zh-Hans reorder: month.Focused=%v year.Focused=%v",
				month.Focused, year.Focused)
		}

		// Step down once: must advance Month (Nov -> Dec), NOT Year.
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if got := state.Draft(); got.Month() != time.December || got.Year() != 2026 {
			t.Fatalf("expected KeyDown on preserved Month focus to select 2026-12, got %v", got)
		}

		// Switch back to English: Month still retains focus.
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		if cur, ok := tt.AccessByRole(ui.RoleStepper, "Month"); !ok || !cur.Focused {
			t.Fatalf("expected Month column to keep focus after zh-Hans->en reorder, got ok=%v node=%+v", ok, cur)
		}
	})

	t.Run("LeapDay2024CrossYearConsistency", func(t *testing.T) {
		leap := time.Date(2024, time.February, 29, 9, 15, 0, 0, time.UTC)
		for _, tc := range []struct {
			locale    string
			yearLabel string
		}{
			{"zh-Hans", "年份"},
			{"en", "Year"},
		} {
			t.Run(tc.locale, func(t *testing.T) {
				val := leap
				var state calendar.DateReelState
				tt := ui.NewTester(func(c *ui.Context) {
					calendar.DateReel(c, &state, &val, calendar.DateReelOptions{
						Label:        "Leap",
						Layout:       calendar.DateReelCalendar,
						Clock:        calendar.DateReelClock24,
						Today:        leap,
						ReduceMotion: true,
					})
				}, 620, 460)
				tt.SetLocale(tc.locale)
				tt.Frame()
				yr, ok := tt.AccessByRole(ui.RoleStepper, tc.yearLabel)
				if !ok {
					t.Fatalf("missing %s column", tc.yearLabel)
				}
				tt.ClickAt(yr.Bounds.X+yr.Bounds.W/2, yr.Bounds.Y+yr.Bounds.H/2)
				tt.Frame()
				// Step year 2024 -> 2025: Feb 29 must clamp cleanly to 2025-02-28.
				tt.Key(0, ui.KeyDown)
				tt.Frame()
				if got := state.Draft(); got.Year() != 2025 || got.Month() != time.February || got.Day() != 28 {
					t.Fatalf("%s stepping 2024-02-29 -> 2025 produced %v, want 2025-02-28", tc.locale, got)
				}
				// Type "2024" directly into the Year column to jump back to leap year.
				tt.Type("2024")
				tt.Frame()
				if got := state.Draft(); got.Year() != 2024 || got.Month() != time.February {
					t.Fatalf("%s typing 2024 into Year column produced %v, want 2024-02", tc.locale, got)
				}
			})
		}
	})

	t.Run("LensScopedFocusRing", func(t *testing.T) {
		val := today
		var state calendar.DateReelState
		darkTheme := theme.Theme(true)
		tok := theme.TokensFor(darkTheme)
		ring := color.RGBA{R: tok.Focus.Ring.R, G: tok.Focus.Ring.G, B: tok.Focus.Ring.B, A: 255}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(darkTheme)
			calendar.DateReel(c, &state, &val, calendar.DateReelOptions{
				Label:        "Reel",
				Layout:       calendar.DateReelCalendar,
				Clock:        calendar.DateReelClock24,
				Today:        today,
				ReduceMotion: true,
			})
		}, 620, 460)
		tt.SetLocale("en")
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		col, ok := tt.AccessByRole(ui.RoleStepper, "Month")
		if !ok || !col.Focused {
			t.Fatalf("expected Month column focused after Tab, got %+v", col)
		}
		img := tt.Image()
		// Upper edge of the drum (well above the center lens) must NOT show the focus ring.
		topEdgeY := int(col.Bounds.Y) + 2
		for x := int(col.Bounds.X) + 4; x < int(col.Bounds.X+col.Bounds.W)-4; x++ {
			if img.RGBAAt(x, topEdgeY) == ring {
				t.Fatalf("full-column focus ring leaked above lens band at (%d,%d)", x, topEdgeY)
			}
		}
		// Center lens band MUST display the focused contour.
		centerY := int(col.Bounds.Y + col.Bounds.H/2)
		foundInLens := false
		for y := centerY - 22; y <= centerY+22; y++ {
			for x := int(col.Bounds.X); x < int(col.Bounds.X+col.Bounds.W); x++ {
				if img.RGBAAt(x, y) == ring {
					foundInLens = true
					break
				}
			}
			if foundInLens {
				break
			}
		}
		if !foundInLens {
			t.Fatalf("focused drum missing lens-scoped focus contour (%v) around centerY=%d", ring, centerY)
		}
	})
}

func TestInlineClearButtonLogicalEndCoordinatesUnderChainedRTL(t *testing.T) {
	chosen := time.Date(2026, time.May, 15, 14, 30, 0, 0, time.UTC)

	check := func(t *testing.T, name string, build func(c *ui.Context, dir ui.Direction) ui.Element, clearLabel string) {
		t.Helper()
		for _, tc := range []struct {
			mode       string
			windowDir  ui.Direction
			chainedRTL bool
		}{
			{"LTR", ui.LeftToRight, false},
			{"WindowRTL", ui.RightToLeft, false},
			{"ChainedRTL", ui.LeftToRight, true},
		} {
			t.Run(name+"/"+tc.mode, func(t *testing.T) {
				var triggerBounds ui.Rect
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					container := ui.Column(c).Fill().Padding(20)
					container.Children(func() {
						trigger := build(c, tc.windowDir)
						triggerBounds = trigger.Bounds()
					})
					if tc.chainedRTL {
						container.Direction(ui.RightToLeft)
					}
				}, 460, 140)
				tt.SetLocale("en")
				tt.SetDirection(tc.windowDir)
				tt.Frame()
				tt.Frame()

				clearBtn, ok := tt.AccessByRole(ui.RoleButton, clearLabel)
				if !ok {
					t.Fatalf("%s/%s: missing clear button %q", name, tc.mode, clearLabel)
				}
				if clearBtn.Bounds.X < triggerBounds.X || clearBtn.Bounds.X+clearBtn.Bounds.W > triggerBounds.X+triggerBounds.W {
					t.Fatalf("%s/%s: clear button %+v escaped trigger %+v", name, tc.mode, clearBtn.Bounds, triggerBounds)
				}
				isRTL := tc.windowDir == ui.RightToLeft || tc.chainedRTL
				if isRTL {
					// In RTL, logical End is the left side of the trigger, inset past the chevron.
					leftGap := clearBtn.Bounds.X - triggerBounds.X
					if leftGap < 24 || leftGap > 56 {
						t.Fatalf("%s/%s: RTL clear button left inset = %.1f, want [24, 56] (btn=%+v trigger=%+v)", name, tc.mode, leftGap, clearBtn.Bounds, triggerBounds)
					}
				} else {
					// In LTR, logical End is the right side of the trigger, inset past the chevron.
					rightGap := (triggerBounds.X + triggerBounds.W) - (clearBtn.Bounds.X + clearBtn.Bounds.W)
					if rightGap < 24 || rightGap > 56 {
						t.Fatalf("%s/%s: LTR clear button right inset = %.1f, want [24, 56] (btn=%+v trigger=%+v)", name, tc.mode, rightGap, clearBtn.Bounds, triggerBounds)
					}
				}
			})
		}
	}

	check(t, "DatePicker", func(c *ui.Context, _ ui.Direction) ui.Element {
		var st calendar.DateFieldState
		val := chosen
		return calendar.DatePicker(c, &st, &val, calendar.DatePickerOptions{
			Label:     "Date",
			Clearable: true,
			Today:     chosen,
		})
	}, "Clear date")

	check(t, "DateReelPicker", func(c *ui.Context, _ ui.Direction) ui.Element {
		var st calendar.DateReelFieldState
		val := chosen
		return calendar.DateReelPicker(c, &st, &val, calendar.DateReelPickerOptions{
			DateReelOptions: calendar.DateReelOptions{
				Label:        "Schedule",
				Today:        chosen,
				ReduceMotion: true,
			},
			Clearable: true,
		})
	}, "Clear date and time")
}
