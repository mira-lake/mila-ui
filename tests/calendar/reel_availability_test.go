package calendar_test

import (
	"bytes"
	"image"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDateReelInheritedDisabledAppearance(t *testing.T) {
	value := calDay(2026, 1, 31)
	mode := "enabled"
	var state calendar.DateReelState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		root := ui.Column(c).Disabled(mode == "ancestor")
		root.Children(func() {
			card := calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
				Disabled: mode == "option", Today: value, ReduceMotion: true,
			})
			if mode == "chained" {
				card.Disabled(true)
			}
		})
		if mode == "late ancestor" {
			root.Disabled(true)
		}
	}, 520, 540)
	tt.SetLocale("en")
	hour, ok := tt.Find("Hour")
	if !ok {
		t.Fatal("missing hour drum")
	}
	x, y := hour.X+hour.W/2, hour.Y+hour.H/2
	tt.Move(x, y)
	columnPixels := func() []byte {
		t.Helper()
		r := image.Rect(int(hour.X), int(hour.Y), int(hour.X+hour.W), int(hour.Y+hour.H))
		column := image.NewRGBA(r)
		draw.Draw(column, r, tt.Image(), r.Min, draw.Src)
		return column.Pix
	}
	if tt.Cursor() != ui.CursorPointer {
		t.Fatal("enabled drum did not advertise interaction")
	}
	enabled := columnPixels()
	mode = "option"
	tt.Frame()
	disabled := columnPixels()
	if bytes.Equal(enabled, disabled) {
		t.Fatal("disabled drum used its enabled ink")
	}
	for _, cause := range []string{"ancestor", "late ancestor", "chained"} {
		mode = "enabled"
		tt.Frame()
		mode = cause
		tt.Frame()
		tt.ClickAt(x, y)
		if !bytes.Equal(columnPixels(), disabled) || tt.Cursor() == ui.CursorPointer || tt.Focused("Hour") {
			t.Errorf("%s: disabled drum ink, cursor or focus differs from the explicit disabled state", cause)
		}
	}
	mode = "enabled"
	tt.Frame()
	if !bytes.Equal(columnPixels(), enabled) || tt.Cursor() != ui.CursorPointer {
		t.Fatal("clearing disabled did not restore the enabled drum")
	}
}

func TestDateReelAnimatesValueChangeOnEnable(t *testing.T) {
	for _, cause := range []string{"option", "ancestor", "ancestor with chained disable"} {
		t.Run(cause, func(t *testing.T) {
			today := calDay(2026, 1, 31)
			value := today
			disabled := true
			chained := cause == "ancestor with chained disable"
			var state calendar.DateReelState
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Disabled(disabled && cause != "option").Children(func() {
					card := calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
						Today: today, Disabled: disabled && cause == "option",
					})
					if chained {
						card.Disabled(true)
					}
				})
			}, 520, 540)
			disabled = false
			value = today.Add(4 * time.Hour)
			tt.Frame()
			wantMotion := !chained
			if got := state.Draft(); got != value || tt.FramePending() != wantMotion {
				t.Fatalf("after enabling: draft=%v, pending=%t, chained=%t", got, tt.FramePending(), chained)
			}
		})
	}
}

func TestDateReelReducedMotionShowsDraggedMonth(t *testing.T) {
	for _, source := range []string{"option", "preference"} {
		t.Run(source, func(t *testing.T) {
			value := calDay(2026, 1, 31)
			var state calendar.DateReelState
			tt := ui.NewTesterWith(func(c *ui.Context) {
				calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
					Layout: calendar.DateReelCalendar, ReduceMotion: source == "option", Today: value,
				})
			}, 600, 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: source == "preference"}})
			tt.SetLocale("en")
			month, ok := tt.Find("Month")
			if !ok {
				t.Fatal("missing month drum")
			}
			x, y := month.X+month.W/2, month.Y+month.H/2
			center := image.Rect(int(month.X+3), int(y-16), int(month.X+month.W-3), int(y+16))
			capture := func() []byte {
				ink := image.NewRGBA(center)
				draw.Draw(ink, center, tt.Image(), center.Min, draw.Src)
				return ink.Pix
			}
			tt.Press(x, y)
			january := capture()
			tt.Move(x, y-42)
			february := capture()
			tt.Release(x, y-42)
			if state.Draft().Month() != time.February || state.Draft().Day() != 28 ||
				bytes.Equal(january, february) || !bytes.Equal(february, capture()) {
				t.Fatal("month lens did not show the February draft before release")
			}
		})
	}
}
