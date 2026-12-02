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

func TestDateReelPreciseWheelStartsFreshAfterReadOnlyOrDisabled(t *testing.T) {
	for _, mode := range []string{"read only", "read only without input", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			value := calDay(2026, 1, 31).Add(10 * time.Hour)
			var state calendar.DateReelState
			block, parentScrolls := false, 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().HandleInput(func(ev ui.InputEvent) bool {
					if ev.Kind == ui.InputScroll {
						parentScrolls++
						return true
					}
					return false
				}).Children(func() {
					calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
						Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24, MinuteStep: 1, Today: value,
						ReadOnly: block && mode != "disabled", Disabled: block && mode == "disabled", ReduceMotion: true,
					})
				})
			}, 520, 540)
			tt.SetLocale("en")
			hx, hy := drumCenter(t, tt, "Hour")
			mx, my := drumCenter(t, tt, "Minute")
			tt.Scroll(hx, hy, 0, 16)
			tt.Scroll(mx, my, 0, 16)
			block = true
			tt.Frame()
			if mode != "read only without input" {
				tt.Scroll(hx, hy, 0, 4)
			}
			wantParent := 0
			if mode == "disabled" {
				wantParent = 1
			}
			if parentScrolls != wantParent {
				t.Fatalf("outer scrolls=%d, want %d", parentScrolls, wantParent)
			}
			block = false
			tt.Frame()
			tt.Scroll(hx, hy, 0, 12)
			tt.Scroll(mx, my, 0, 12)
			if state.Draft() != value {
				t.Fatalf("stale remainder stepped to %v", state.Draft())
			}
			tt.Scroll(hx, hy, 0, 12)
			tt.Scroll(mx, my, 0, 12)
			if want := value.Add(time.Hour + time.Minute); state.Draft() != want {
				t.Fatalf("fresh input gave %v, want %v", state.Draft(), want)
			}
		})
	}
}

func TestDateReelStepStaysOnDisplayedTurnAfterLongDrag(t *testing.T) {
	// Compare the hour lens through a one-slot spring from 17 to 18. Getting
	// to 17 by dragging past half a revolution should give the same frames.
	lensFrames := func(hour int, drag bool) [][]byte {
		value := calDay(2026, 1, 31).Add(time.Duration(hour) * time.Hour)
		var state calendar.DateReelState
		tt := ui.NewTester(func(c *ui.Context) {
			calendar.DateReel(c, &state, &value, calendar.DateReelOptions{
				Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24, Today: value,
			})
		}, 520, 540)
		tt.SetLocale("en")
		tt.Advance(time.Second)
		x, y := drumCenter(t, tt, "Hour")
		tt.Press(x, y)
		if drag {
			tt.Move(x, y-15*36)
		} else {
			tt.Release(x, y)
		}
		if state.Draft().Hour() != 17 {
			t.Fatalf("start of step: %v", state.Draft())
		}
		tt.Key(0, ui.KeyDown)
		if state.Draft().Hour() != 18 {
			t.Fatalf("step gave %v", state.Draft())
		}
		center := image.Rect(int(x)-15, int(y)-32, int(x)+15, int(y)+32)
		var frames [][]byte
		for range 3 {
			tt.Advance(40 * time.Millisecond)
			ink := image.NewRGBA(center)
			draw.Draw(ink, center, tt.Image(), center.Min, draw.Src)
			frames = append(frames, ink.Pix)
		}
		return frames
	}
	want, got := lensFrames(17, false), lensFrames(2, true)
	for i := range want {
		if !bytes.Equal(got[i], want[i]) {
			t.Fatalf("hour lens followed a different turn in sample %d", i)
		}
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
