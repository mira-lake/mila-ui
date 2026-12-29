package calendar

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCalendarNavMemoRefreshAllocFree(t *testing.T) {
	ui.TakeTurn(t)
	var state State
	rtl := ui.NewSignal(false)
	var nav ui.Reader[calendarViewSnap]
	tt := ui.NewTester(func() {
		nav = buildCalendarNavMemo(ui.NewSignal(&calendarGridSnap{}), &state, nil, rtl, ui.Element{})
	}, 80, 80)
	defer tt.Close()
	tt.Frame()
	if nav.Peek().rtl {
		t.Fatal("unexpected initial direction")
	}
	if n := testing.AllocsPerRun(32, func() {
		next := !rtl.Peek()
		rtl.Set(next)
		if nav.Peek().rtl != next {
			t.Fatal("direction did not refresh")
		}
	}); n != 0 {
		t.Fatalf("navigation refresh allocated %v times", n)
	}
}

func TestCalendarKeyboardOwnership(t *testing.T) {
	for _, mode := range []string{"replace", "exit"} {
		t.Run(mode, func(t *testing.T) {
			ui.TakeTurn(t)
			var state State
			value := ui.NewSignalFunc(CalendarValue{}, nil)
			option := ui.NewSignal(true)
			today := func() time.Time { return time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC) }
			tt := ui.NewTester(func() {
				if mode == "exit" {
					ui.Show(option, func() {
						Calendar(&state, value, Options{Today: today}).Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Second}, Opacity: true}), s.Exit(s.Opacity(0)))
					})
				} else {
					ui.DynamicOn(option.Get, func(show bool) {
						Calendar(&state, value, Options{Today: today, ShowToday: show})
						if !show {
							// The new mount owns requests queued before the old mount retires.
							state.nav.UnitFocus = true
						}
					})
				}
			}, 480, 540)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()
			if mode == "exit" {
				option.Set(false)
				tt.Frame()
				tt.Advance(50 * time.Millisecond)
				option.Set(true)
				tt.Frame()
			}
			if err := tt.Focus("November 12, 2026"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyRight)
			tt.Frame()
			if !state.nav.KeyNav {
				t.Fatal("keyboard navigation did not start")
			}
			if mode == "replace" {
				option.Set(false)
				if !state.nav.UnitFocus {
					t.Error("old calendar consumed the replacement's pending request")
				}
				state.nav.UnitFocus = false
			} else {
				tt.Advance(2 * time.Second)
			}
			tt.Frame()
			if !state.nav.KeyNav {
				t.Error("retiring calendar cleared keyboard navigation")
			}
			day, ok := tt.AccessNamed("November 18, 2026")
			if !ok {
				t.Fatal("missing day")
			}
			pt := day.Bounds.Center()
			tt.MoveTo(pt)
			pt.X++
			tt.MoveTo(pt)
			tt.Frame()
			if state.nav.KeyNav {
				t.Error("pointer did not end keyboard navigation")
			}
		})
	}
}
