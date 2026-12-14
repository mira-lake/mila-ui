package calendar_test

import (
	"bytes"
	"image"
	"image/draw"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDateReelInheritedDisabledAppearance(t *testing.T) {
	today := calDay(2026, 1, 31)
	value := ui.NewSignal(today)
	mode := ui.NewSignal("enabled")
	var state calendar.DateReelState
	tt := testkit.New(t, func() {
		ui.Column().Disabled(func() bool { return mode.Get() == "ancestor" }).Children(func() {
			late := ui.Column()
			late.Children(func() {
				card := calendar.DateReel(&state, value, calendar.DateReelOptions{
					Today: constTime(today),
				})
				card.Disabled(func() bool { return mode.Get() == "chained" })
			})
			late.Disabled(func() bool { return mode.Get() == "late ancestor" })
		})
	}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	hour, ok := tt.Find("Hour")
	if !ok {
		t.Fatal("missing hour drum")
	}
	pt := ui.Point{X: hour.X + hour.W/2, Y: hour.Y + hour.H/2}
	tt.MoveTo(pt)
	columnPixels := func() []byte {
		t.Helper()
		r := image.Rect(int(hour.X), int(hour.Y), int(hour.X+hour.W), int(hour.Y+hour.H))
		column := image.NewRGBA(r)
		draw.Draw(column, r, tt.Image(), r.Min, draw.Src)
		return column.Pix
	}
	if tt.Cursor() != s.CursorPointer {
		t.Fatal("enabled drum did not advertise interaction")
	}
	enabled := columnPixels()
	mode.Set("chained")
	tt.Frame()
	tt.Frame()
	disabled := columnPixels()
	if bytes.Equal(enabled, disabled) {
		t.Fatal("disabled drum used its enabled ink")
	}
	for _, cause := range []string{"ancestor", "late ancestor", "chained"} {
		mode.Set("enabled")
		tt.Frame()
		tt.Frame()
		mode.Set(cause)
		tt.Frame()
		tt.Frame()
		tt.ClickAt(pt)
		if !bytes.Equal(columnPixels(), disabled) || tt.Cursor() == s.CursorPointer || tt.Focused("Hour") {
			t.Errorf("%s: disabled drum mismatch: pixelsEqual=%t cursor=%v focused=%t", cause, bytes.Equal(columnPixels(), disabled), tt.Cursor(), tt.Focused("Hour"))
		}
	}
	mode.Set("enabled")
	tt.Frame()
	tt.Frame()
	if !bytes.Equal(columnPixels(), enabled) || tt.Cursor() != s.CursorPointer {
		t.Fatal("clearing disabled did not restore the enabled drum")
	}
}

func TestDateReelAnimatesValueChangeOnEnable(t *testing.T) {
	for _, cause := range []string{"chained", "ancestor", "ancestor with chained disable"} {
		t.Run(cause, func(t *testing.T) {
			today := calDay(2026, 1, 31)
			value := ui.NewSignal(today)
			disabled := ui.NewSignal(true)
			chained := cause == "ancestor with chained disable"
			var state calendar.DateReelState
			tt := testkit.New(t, func() {
				ui.Column().Disabled(func() bool { return disabled.Get() && cause != "chained" }).Children(func() {
					card := calendar.DateReel(&state, value, calendar.DateReelOptions{
						Today: constTime(today),
					})
					if cause == "chained" {
						card.Disabled(disabled)
					} else if chained {
						card.Disabled(true)
					}
				})
			}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight))
			disabled.Set(false)
			nextVal := today.Add(4 * time.Hour)
			value.Set(nextVal)
			tt.Frame()
			wantMotion := !chained
			if got := state.Draft(); got != nextVal || motionPending(tt.Tester) != wantMotion {
				t.Fatalf("after enabling: draft=%v, pending=%t, chained=%t", got, motionPending(tt.Tester), chained)
			}
		})
	}
}

func TestDateReelPreciseWheelStartsFreshAfterReadOnlyOrDisabled(t *testing.T) {
	for _, mode := range []string{"read only", "read only without input", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			initial := calDay(2026, 1, 31).Add(10 * time.Hour)
			value := ui.NewSignal(initial)
			var state calendar.DateReelState
			block := ui.NewSignal(false)
			parentScrolls := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill)).OnScroll(func(_ ui.ScrollEvent) bool {
					parentScrolls++
					return true
				}).Children(func() {
					card := calendar.DateReel(&state, value, calendar.DateReelOptions{
						Layout:     calendar.DateReelTime,
						Clock:      calendar.DateReelClock24,
						MinuteStep: 1,
						Today:      constTime(initial),
						ReadOnly:   func() bool { return block.Get() && mode != "disabled" },
					})
					if mode == "disabled" {
						card.Disabled(block)
					}
				})
			}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			hpt := drumCenter(t, tt.Tester, "Hour")
			mpt := drumCenter(t, tt.Tester, "Minute")
			tt.Scroll(hpt, 0, 16)
			tt.Scroll(mpt, 0, 16)
			block.Set(true)
			tt.Frame()
			tt.Frame()
			if mode != "read only without input" {
				tt.Scroll(hpt, 0, 4)
			}
			wantParent := 0
			if mode == "disabled" {
				wantParent = 1
			}
			if parentScrolls != wantParent {
				t.Fatalf("outer scrolls=%d, want %d", parentScrolls, wantParent)
			}
			block.Set(false)
			tt.Frame()
			tt.Frame()
			tt.Scroll(hpt, 0, 12)
			tt.Scroll(mpt, 0, 12)
			if state.Draft() != initial {
				t.Fatalf("stale remainder stepped to %v", state.Draft())
			}
			tt.Scroll(hpt, 0, 12)
			tt.Scroll(mpt, 0, 12)
			if want := initial.Add(time.Hour + time.Minute); state.Draft() != want {
				t.Fatalf("fresh input gave %v, want %v", state.Draft(), want)
			}
		})
	}
}

func TestDateReelStepStaysOnDisplayedTurnAfterLongDrag(t *testing.T) {
	// Compare the hour lens through a one-slot spring from 17 to 18. Getting
	// to 17 by dragging past half a revolution should give the same frames.
	lensFrames := func(hour int, drag bool) [][]byte {
		initial := calDay(2026, 1, 31).Add(time.Duration(hour) * time.Hour)
		value := ui.NewSignal(initial)
		var state calendar.DateReelState
		tt := testkit.New(t, func() {
			calendar.DateReel(&state, value, calendar.DateReelOptions{
				Layout: calendar.DateReelTime,
				Clock:  calendar.DateReelClock24,
				Today:  constTime(initial),
			})
		}, testkit.WithSize(520, 540), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Advance(time.Second)
		pt := drumCenter(t, tt.Tester, "Hour")
		tt.Press(pt, 0)
		if drag {
			tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 15*36})
		} else {
			tt.Release(pt)
		}
		if state.Draft().Hour() != 17 {
			t.Fatalf("start of step: %v", state.Draft())
		}
		tt.Key(0, ui.KeyDown)
		if state.Draft().Hour() != 18 {
			t.Fatalf("step gave %v", state.Draft())
		}
		center := image.Rect(int(pt.X)-15, int(pt.Y)-32, int(pt.X)+15, int(pt.Y)+32)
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
	for _, source := range []string{"scoped", "preference"} {
		t.Run(source, func(t *testing.T) {
			initial := calDay(2026, 1, 31)
			value := ui.NewSignal(initial)
			var state calendar.DateReelState
			tt := testkit.New(t, func() {
				build := func() {
					calendar.DateReel(&state, value, calendar.DateReelOptions{
						Layout: calendar.DateReelCalendar,
						Today:  constTime(initial),
					})
				}
				if source == "scoped" {
					theme.WithReducedMotion(ui.NewSignal(true), build)
				} else {
					build()
				}
			}, testkit.WithSize(600, 540), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			if source == "preference" {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				tt.Frame()
			}
			month, ok := tt.Find("Month")
			if !ok {
				t.Fatal("missing month drum")
			}
			pt := ui.Point{X: month.X + month.W/2, Y: month.Y + month.H/2}
			center := image.Rect(int(month.X+3), int(pt.Y-16), int(month.X+month.W-3), int(pt.Y+16))
			capture := func() []byte {
				ink := image.NewRGBA(center)
				draw.Draw(ink, center, tt.Image(), center.Min, draw.Src)
				return ink.Pix
			}
			tt.Press(pt, 0)
			january := capture()
			tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - 42})
			february := capture()
			tt.Release(ui.Point{X: pt.X, Y: pt.Y - 42})
			if state.Draft().Month() != time.February || state.Draft().Day() != 28 ||
				bytes.Equal(january, february) || !bytes.Equal(february, capture()) {
				t.Fatal("month lens did not show the February draft before release")
			}
		})
	}
}
