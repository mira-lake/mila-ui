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
