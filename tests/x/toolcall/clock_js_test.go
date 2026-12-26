package toolcall_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func toolCallTesterAt(t *testing.T, at time.Time, recap bool) *testkit.Harness {
	t.Helper()
	state := toolcall.NewRecapState()
	return testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8)).Children(func() {
			o := toolcall.Options{Name: prop.Str("Read"), Busy: prop.True}
			if recap {
				toolcall.Recap(state, o).Label("Card")
			} else {
				toolcall.ToolCall(nil, o).Label("Card")
			}
		})
	}, testkit.WithSize(320, 60), testkit.WithMode(theme.AppearanceDark), testkit.WithNow(at))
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
					for _, h := range []*testkit.Harness{before, after} {
						h.Advance(delta)
						h.Frame()
					}
					got := edge(before.Tester)
					if !bytes.Equal(got, edge(after.Tester)) {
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
