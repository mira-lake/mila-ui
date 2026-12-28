package calendar_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDateReelPickerResizesCardWidthWithViewport(t *testing.T) {
	var state calendar.DateReelFieldState
	initial := time.Date(2026, 6, 15, 10, 30, 0, 0, time.UTC)
	val := ui.NewSignal(initial)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			calendar.DateReelPicker(&state, val, calendar.DateReelPickerOptions{
				DateReelOptions: calendar.DateReelOptions{
					Label:  prop.Str("Schedule"),
					Layout: calendar.DateReelCalendar,
					Today:  func() time.Time { return initial },
				},
			})
		})
	}, testkit.WithSize(300, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Schedule"); err != nil {
		t.Fatal(err)
	}
	if !state.Open() {
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
	}
	if !state.Open() {
		t.Fatalf("DateReelPicker did not open; texts=%v", tt.Texts())
	}

	popupBefore, ok := tt.AccessByRole(ui.RolePopup, "Schedule")
	if !ok {
		t.Fatalf("DateReelPicker popup missing; open=%v texts=%v", state.Open(), tt.Texts())
	}
	confirmBefore, ok := tt.AccessByRole(ui.RoleButton, "Confirm")
	if !ok {
		t.Fatal("Confirm button missing")
	}

	tt.Resize(640, 520)
	tt.Frame()

	popupAfter, ok := tt.AccessByRole(ui.RolePopup, "Schedule")
	if !ok {
		t.Fatal("DateReelPicker popup closed on resize")
	}
	confirmAfter, ok := tt.AccessByRole(ui.RoleButton, "Confirm")
	if !ok {
		t.Fatal("Confirm button missing after resize")
	}
	beforeRight := confirmBefore.Bounds.X + confirmBefore.Bounds.W
	afterRight := confirmAfter.Bounds.X + confirmAfter.Bounds.W
	if popupAfter.Bounds.W <= popupBefore.Bounds.W+40 {
		t.Fatalf("expected popup to widen on resize: before=%v after=%v", popupBefore.Bounds, popupAfter.Bounds)
	}
	if afterRight <= beforeRight+40 {
		t.Fatalf("DateReelPicker card stayed frozen at open-time width after viewport widened: confirmBefore=%v confirmAfter=%v popupAfter=%v",
			confirmBefore.Bounds, confirmAfter.Bounds, popupAfter.Bounds)
	}
}

func TestDateReelDraftReadInLabelsDoesNotDoubleEvaluateOptions(t *testing.T) {
	initial := time.Date(2026, 6, 15, 10, 30, 0, 0, time.UTC)
	next := time.Date(2026, 6, 20, 10, 30, 0, 0, time.UTC)

	for _, field := range []string{"Title", "Label", "ConfirmLabel", "CancelLabel"} {
		t.Run(field, func(t *testing.T) {
			var state calendar.DateReelState
			val := ui.NewSignal(initial)
			constraintCalls := 0
			draftTag := func() string {
				return field + ": " + state.Draft().Format("2006-01-02")
			}

			opts := calendar.DateReelOptions{
				Label:      prop.Str("Appointment"),
				Layout:     calendar.DateReelCalendar,
				ShowCancel: true,
				Today:      func() time.Time { return initial },
				Constraints: func() calendar.DateConstraints {
					constraintCalls++
					return calendar.DateConstraints{}
				},
			}
			switch field {
			case "Title":
				opts.Title = draftTag
			case "Label":
				opts.Label = draftTag
			case "ConfirmLabel":
				opts.ConfirmLabel = draftTag
			case "CancelLabel":
				opts.CancelLabel = draftTag
			}

			tt := testkit.New(t, func() {
				ui.Box().Style(s.Padding(16)).Children(func() {
					calendar.DateReel(&state, val, opts)
				})
			}, testkit.WithSize(460, 360), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			constraintCalls = 0
			val.Set(next)
			tt.Frame()

			if constraintCalls != 1 {
				t.Fatalf("%s reading Draft triggered %d option evaluations (want 1)", field, constraintCalls)
			}
			if !state.Draft().Equal(next) {
				t.Fatalf("draft = %v, want %v", state.Draft(), next)
			}
			wantText := field + ": 2026-06-20"
			switch field {
			case "Label":
				if _, ok := tt.AccessByRole(ui.RoleGroup, wantText); !ok {
					t.Fatalf("group label did not update to %q", wantText)
				}
			default:
				if _, ok := tt.Find(wantText); !ok {
					t.Fatalf("%s text did not update to %q; texts=%v", field, wantText, tt.Texts())
				}
			}
		})
	}
}

func TestTimeReelHourColumnCentersDigitsAwayFromFocusRing(t *testing.T) {
	var state calendar.DateReelState
	initial := time.Date(2026, 6, 15, 9, 0, 0, 0, time.UTC)
	val := ui.NewSignal(initial)

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Padding(16)).Children(func() {
			calendar.DateReel(&state, val, calendar.DateReelOptions{
				Label:  prop.Str("Reminder time"),
				Layout: calendar.DateReelTime,
				Clock:  calendar.DateReelClock12,
				Today:  func() time.Time { return initial },
			})
		})
	}, testkit.WithSize(420, 340), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	hour := tt.MustAccessByRole(ui.RoleStepper, "Hour")
	img := tt.Image()
	// Sample the center selection band inside the Hour drum (excluding 4px outer
	// focus-ring margin) to find the horizontal bounding span of digit ink ("9").
	midY0 := int(hour.Bounds.Y + hour.Bounds.H/2 - 8)
	midY1 := int(hour.Bounds.Y + hour.Bounds.H/2 + 8)
	bg := img.RGBAAt(int(hour.Bounds.X+hour.Bounds.W/2), int(hour.Bounds.Y+hour.Bounds.H/2-14))
	minInkX, maxInkX := int(hour.Bounds.X+hour.Bounds.W), int(hour.Bounds.X)
	for y := midY0; y <= midY1; y++ {
		for x := int(hour.Bounds.X) + 4; x < int(hour.Bounds.X+hour.Bounds.W)-4; x++ {
			p := img.RGBAAt(x, y)
			diff := absDiffU8(p.R, bg.R) + absDiffU8(p.G, bg.G) + absDiffU8(p.B, bg.B)
			if diff > 90 {
				if x < minInkX {
					minInkX = x
				}
				if x > maxInkX {
					maxInkX = x
				}
			}
		}
	}
	if minInkX > maxInkX {
		t.Fatalf("no digit ink found in Hour column %+v", hour.Bounds)
	}
	leftGap := float32(minInkX) - hour.Bounds.X
	rightGap := (hour.Bounds.X + hour.Bounds.W) - float32(maxInkX+1)
	if rightGap < 8 || leftGap-rightGap > 6 || rightGap-leftGap > 6 {
		t.Fatalf("Hour numeral pressed against edge instead of centered: leftGap=%.1f rightGap=%.1f ink=[%d..%d] hour=%+v",
			leftGap, rightGap, minInkX, maxInkX, hour.Bounds)
	}
}

func absDiffU8(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func TestDateReelReducedMotionDynamicConstraintKeepsDragAndEscapeRollback(t *testing.T) {
	initial := time.Date(2026, time.May, 10, 12, 0, 0, 0, time.UTC)
	val := ui.NewSignal(initial)
	blockDay12 := ui.NewSignal(false)
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Padding(16)).Children(func() {
			calendar.DateReel(&state, val, calendar.DateReelOptions{
				Label:  prop.Str("Schedule"),
				Layout: calendar.DateReelRelative,
				Clock:  calendar.DateReelClock24,
				Today:  func() time.Time { return initial },
				Constraints: func() calendar.DateConstraints {
					blocked := blockDay12.Get()
					return calendar.DateConstraints{
						DisabledDate: func(d time.Time) bool {
							return blocked && d.Day() == 12
						},
					}
				},
			})
		})
	}, testkit.WithSize(520, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	day := tt.MustAccessByRole(ui.RoleStepper, "Day")
	pt := day.Bounds.Center()
	tt.Press(pt, 0)
	// Drag upward by 2 rows (42 DIP/row) to preview 2026-05-12.
	tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 84})
	tt.Frame()
	if state.Draft().Day() != 12 {
		t.Fatalf("drag preview day = %v, want May 12", state.Draft())
	}

	// Block May 12 mid-drag under reduced motion; drag must stay live.
	blockDay12.Set(true)
	tt.Frame()
	if state.Draft().Day() != 13 {
		t.Fatalf("reclamped preview day = %v, want May 13", state.Draft())
	}

	// Continue dragging further while holding the pointer down.
	tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 168})
	tt.Frame()
	if state.Draft().Day() != 14 {
		t.Fatalf("continued drag day = %v, want May 14", state.Draft())
	}

	// Escape cancels the active drag and rolls back to May 10.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.Draft().Day() != 10 {
		t.Fatalf("Escape rollback day = %v, want May 10", state.Draft())
	}
	tt.Release(ui.Point{X: pt.X, Y: pt.Y - 168})
}

func TestDateReelResetAnimatesWhenMotionEnabled(t *testing.T) {
	initial := time.Date(2026, time.May, 10, 14, 0, 0, 0, time.UTC)
	val := ui.NewSignal(initial)
	var state calendar.DateReelState

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Padding(16)).Children(func() {
			calendar.DateReel(&state, val, calendar.DateReelOptions{
				Label:      prop.Str("Reminder"),
				Layout:     calendar.DateReelTime,
				Clock:      calendar.DateReelClock24,
				Today:      func() time.Time { return initial },
				ShowCancel: true,
			})
		})
	}, testkit.WithSize(460, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(false))
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Hour"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Advance(time.Second)
	tt.Frame()
	if state.Draft().Hour() != 16 {
		t.Fatalf("draft before reset = %v, want 16:00", state.Draft())
	}
	if tt.Animating() {
		t.Fatal("expected settled drums before clicking Reset")
	}

	if err := tt.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	if state.Draft().Hour() != 14 {
		t.Fatalf("draft after reset = %v, want 14:00", state.Draft())
	}
	if !tt.Animating() {
		t.Fatal("Reset with reduced motion disabled hard-jumped instead of starting spring animation")
	}
	tt.Advance(time.Second)
	tt.Frame()
	if tt.Animating() {
		t.Fatal("Reset animation did not settle")
	}
}

func TestDateReelSkippedCivilDaySlotBlankInRelativeAndSkippedByKeys(t *testing.T) {
	apia, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Skipf("Pacific/Apia tzdata unavailable: %v", err)
	}
	dec28 := time.Date(2011, time.December, 28, 0, 0, 0, 0, apia)
	dec29 := time.Date(2011, time.December, 29, 12, 0, 0, 0, apia)
	jan02 := time.Date(2012, time.January, 2, 0, 0, 0, 0, apia)
	cons := calendar.DateConstraints{Min: dec28, Max: jan02}

	t.Run("relative-slot-blank-and-keys-skip", func(t *testing.T) {
		val := ui.NewSignal(dec29)
		var state calendar.DateReelState
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Padding(16)).Children(func() {
				calendar.DateReel(&state, val, calendar.DateReelOptions{
					Label:       prop.Str("Date"),
					Layout:      calendar.DateReelRelative,
					Clock:       calendar.DateReelClock24,
					Today:       func() time.Time { return dec29 },
					Constraints: func() calendar.DateConstraints { return cons },
				})
			})
		}, testkit.WithSize(520, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		dayCol := tt.MustAccessByRole(ui.RoleStepper, "Day")
		img := tt.Image()
		// Center row (slot for Dec 29 "Today") sits at midY; the skipped Dec 30 slot
		// sits ~42 DIP below center, and Dec 31 sits ~81 DIP below center.
		midY := dayCol.Bounds.Y + dayCol.Bounds.H/2
		// Sample background from a corner inside the drum outside the lens band.
		bg := img.RGBAAt(int(dayCol.Bounds.X+4), int(dayCol.Bounds.Y+4))
		countInk := func(yCenter float32) int {
			ink := 0
			for y := int(yCenter - 10); y <= int(yCenter+10); y++ {
				for x := int(dayCol.Bounds.X) + 6; x < int(dayCol.Bounds.X+dayCol.Bounds.W)-6; x++ {
					p := img.RGBAAt(x, y)
					if absDiffU8(p.R, bg.R)+absDiffU8(p.G, bg.G)+absDiffU8(p.B, bg.B) > 40 {
						ink++
					}
				}
			}
			return ink
		}
		// Skipped Dec 30 slot (+1 slot, yOff = +42) must have no text ink, while
		// existing Dec 31 slot (+2 slots, yOff ≈ +79) must render its label.
		skippedInk := countInk(midY + 42)
		nextDayInk := countInk(midY + 79)
		if nextDayInk == 0 {
			t.Fatalf("expected visible ink for 2011-12-31 at +2 slot band, got 0")
		}
		if skippedInk != 0 {
			t.Fatalf("skipped 2011-12-30 relative slot rendered %d ink pixels (borrowed adjacent day label), want 0", skippedInk)
		}

		// Keyboard stepping from Dec 29 skips Dec 30 to Dec 31 and back.
		if err := tt.Click("Day"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if state.Draft().Day() != 31 {
			t.Fatalf("KeyDown from 2011-12-29 landed on %v, want 2011-12-31", state.Draft())
		}
		tt.Key(0, ui.KeyUp)
		tt.Frame()
		if state.Draft().Day() != 29 {
			t.Fatalf("KeyUp from 2011-12-31 landed on %v, want 2011-12-29", state.Draft())
		}
	})
}
