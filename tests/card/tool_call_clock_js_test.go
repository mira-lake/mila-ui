package card_test

import (
	"bytes"
	"syscall/js"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func toolCallTesterAt(t *testing.T, at time.Time, recap bool) *ui.Tester {
	t.Helper()
	// Tester samples the host clock on mount, then owns its clock.
	date := js.Global().Get("Date")
	prototype := date.Get("prototype")
	getTime := prototype.Get("getTime")
	prototype.Set("getTime", getTime.Call("bind", date.New(at.UnixMilli())))
	defer prototype.Set("getTime", getTime)

	var state card.RecapState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(8).Children(func() {
			o := card.ToolCallOptions{Name: "Read", Busy: true}
			if recap {
				card.Recap(c, &state, o).Label("Card")
			} else {
				card.ToolCall(c, nil, o).Label("Card")
			}
		})
	}, 320, 60)
	if !tt.Now().Equal(at) {
		t.Fatalf("tester clock = %v, want %v", tt.Now(), at)
	}
	return tt
}

func TestToolCallActivityClock(t *testing.T) {
	for _, kind := range []string{"outline", "recap"} {
		for _, clock := range []struct {
			name string
			at   time.Time
		}{
			{"before epoch", time.Unix(-1, 0)},
			{"tail across orbit seam", time.Unix(-5, 0)},
			{"zero time", time.Time{}},
		} {
			t.Run(kind+"/"+clock.name, func(t *testing.T) {
				// 468 seconds is a whole number of 4 s breaths, 5.2 s
				// orbits and 3.6 s beam sweeps.
				const cycle = 468
				positive := time.Unix(2*cycle+clock.at.Unix()%cycle, int64(clock.at.Nanosecond()))
				before := toolCallTesterAt(t, clock.at, kind == "recap")
				after := toolCallTesterAt(t, positive, kind == "recap")
				edge := func(tt *ui.Tester) []byte {
					r, ok := tt.Find("Card")
					if !ok || r.H < 8 {
						t.Fatalf("missing card bounds: %v", r)
					}
					x, y := int(r.X), int(r.Y)
					right, bottom := int(r.X+r.W), int(r.Y+r.H)
					return append(regionPixels(tt, x, y, right, y+4), regionPixels(tt, x, bottom-4, right, bottom)...)
				}
				var first []byte
				for _, delta := range []time.Duration{0, 650 * time.Millisecond} {
					for _, tt := range []*ui.Tester{before, after} {
						tt.Advance(delta)
						tt.Frame()
					}
					got := edge(before)
					if !bytes.Equal(got, edge(after)) {
						t.Fatalf("edge geometry or opacity differs at equal phases %v and %v", before.Now(), after.Now())
					}
					if bytes.Equal(got, first) {
						t.Fatal("edge pixels did not move between phases")
					}
					first = got
				}
			})
		}
	}
}
