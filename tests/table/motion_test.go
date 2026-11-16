package table_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/table"
)

func TestTableReorderCapabilityAndIdle(t *testing.T) {
	rows := []string{"Alpha", "Beta", "Gamma", "Delta"}
	state := ui.ListState{Key: func(i int) any { return rows[i] }, KeepOffset: true}
	enhanced := motion.SetRowMotion(&state, false)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		table.Table(c, &state, []ui.TableColumn{{ID: "name", Title: "Name"}}, len(rows), func(row, col int) {
			ui.Text(c, rows[row]).Height(32)
		}, table.TableOptions{Label: "Records"}).Height(260)
	}, 400, 320)
	before, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("missing initial row")
	}
	slices.Reverse(rows)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	during, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("retained row disappeared during reorder")
	}
	tt.Advance(time.Second)
	after, ok := tt.Find("Alpha")
	if !ok || after.Y <= before.Y {
		t.Fatalf("host reorder not reflected: before=%+v after=%+v", before, after)
	}
	if enhanced {
		if during.Y <= before.Y || during.Y >= after.Y {
			t.Fatalf("enhanced retained row did not travel: before=%+v during=%+v after=%+v", before, during, after)
		}
	} else if during.Y != after.Y {
		t.Fatalf("official fallback was not immediate: during=%+v after=%+v", during, after)
	}
	if tt.FramePending() {
		t.Fatal("settled row transition keeps requesting frames")
	}
	old := builds
	tt.Advance(time.Second)
	if builds != old {
		t.Fatalf("settled table performed %d idle builds", builds-old)
	}
}

func TestTableMotionInterruptions(t *testing.T) {
	for _, interruption := range []string{"option", "system", "scroll", "resize", "hidden"} {
		t.Run(interruption, func(t *testing.T) {
			rows := make([]string, 80)
			for i := range rows {
				rows[i] = fmt.Sprintf("Row %02d", i)
			}
			state := ui.ListState{Key: func(i int) any { return rows[i] }, KeepOffset: true}
			if !motion.SetRowMotion(&state, false) {
				t.Skip("position transitions require the explicit enhanced SDK")
			}
			reduced, hidden := false, false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Hidden(hidden).Children(func() {
					table.Table(c, &state, []ui.TableColumn{{ID: "name", Title: "Name"}}, len(rows), func(row, col int) {
						ui.Text(c, rows[row]).Height(30)
					}, table.TableOptions{Label: "Records", ReduceMotion: reduced}).Height(280)
				})
			}, 400, 360)
			before, _ := tt.Find("Row 00")
			slices.Reverse(rows[:5])
			tt.Frame()
			tt.Advance(64 * time.Millisecond)
			during, ok := tt.Find("Row 00")
			if !ok || during.Y <= before.Y {
				t.Fatalf("interruption did not start from an active transition: before=%+v during=%+v", before, during)
			}
			switch interruption {
			case "option":
				reduced = true
				tt.Frame()
			case "system":
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			case "scroll":
				state.ScrollTo(40, ui.Start)
				tt.Frame()
			case "resize":
				tt.SetSize(480, 360)
			case "hidden":
				hidden = true
				tt.Frame()
			}
			if tt.FramePending() {
				t.Fatal("interrupted row transition keeps requesting frames")
			}
			tt.Advance(time.Second)
			if hidden {
				hidden = false
				tt.Frame()
			}
			label := "Row 00"
			if interruption == "scroll" {
				label = "Row 40"
			}
			still, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing row %q after interruption", label)
			}
			tt.Advance(80 * time.Millisecond)
			after, ok := tt.Find(label)
			if !ok || still.Y != after.Y || tt.FramePending() {
				t.Fatalf("interrupted/rematerialized row resumed movement: before=%+v after=%+v", still, after)
			}
		})
	}
}
