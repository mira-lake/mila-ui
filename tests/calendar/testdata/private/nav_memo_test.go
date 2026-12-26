package calendar

import (
	"testing"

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
