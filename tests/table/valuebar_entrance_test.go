package table_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
)

func TestValueBarLocalReduceMotionInTable(t *testing.T) {
	keys := [2]string{"open", "open"}
	reduced := [2]bool{true, false}
	var list ui.ListState
	progress := [2]float32{-1, -1}
	tt := ui.NewTester(func(c *ui.Context) {
		table.Table(c, &list, []ui.TableColumn{{Title: "Metric", Width: 200}}, 2, func(row, _ int) {
			progress[row] = table.ValueBarEntranceProgress(c, ui.Box(c).Height(26), table.ValueBarEntranceOptions{
				RowIndex: row, EntranceKey: keys[row], ReduceMotion: reduced[row], Stagger: -1,
			})
		}, table.Options{Label: "Metrics"}).Height(160)
	}, 320, 200)

	if progress != [2]float32{1, 0} || !tt.FramePending() {
		t.Fatalf("initial progress = %v, pending = %v", progress, tt.FramePending())
	}
	tt.Advance(100 * time.Millisecond)
	before := progress[1]
	keys[0] = "local"
	tt.Advance(100 * time.Millisecond)
	if progress[0] != 1 || !(0 < before && before < progress[1] && progress[1] < 1) {
		t.Fatalf("changing the reduced cell's key interrupted its sibling: %v -> %v", before, progress)
	}

	reduced[1] = true
	tt.Frame()
	if progress != [2]float32{1, 1} || tt.FramePending() {
		t.Fatalf("all reduced: progress = %v, pending = %v", progress, tt.FramePending())
	}
	reduced[1] = false
	tt.Frame()
	if progress[1] != 1 || tt.FramePending() {
		t.Fatalf("settled cell resumed in the same generation: progress = %v, pending = %v", progress, tt.FramePending())
	}
	keys[1] = "replay"
	tt.Frame()
	if progress != [2]float32{1, 0} || !tt.FramePending() {
		t.Fatalf("replay progress = %v, pending = %v", progress, tt.FramePending())
	}
}

func TestValueBarLocalReduceMotionOutsideTable(t *testing.T) {
	key := "open"
	reduced := true
	var progress float32
	tt := ui.NewTester(func(c *ui.Context) {
		progress = table.ValueBarEntranceProgress(c, ui.Box(c), table.ValueBarEntranceOptions{
			EntranceKey: key, ReduceMotion: reduced,
		})
	}, 80, 40)
	if progress != 1 || tt.FramePending() {
		t.Fatalf("reduced host: progress = %v, pending = %v", progress, tt.FramePending())
	}
	reduced = false
	tt.Frame()
	if progress != 1 || tt.FramePending() {
		t.Fatalf("same generation: progress = %v, pending = %v", progress, tt.FramePending())
	}
	key = "replay"
	tt.Frame()
	if progress != 0 || !tt.FramePending() {
		t.Fatalf("new generation: progress = %v, pending = %v", progress, tt.FramePending())
	}
	tt.Advance(200 * time.Millisecond)
	reduced, key = true, "skip"
	tt.Frame()
	reduced, key = false, "replay"
	tt.Frame()
	if progress != 0 || !tt.FramePending() {
		t.Fatalf("return to an earlier key after a skipped generation: progress = %v, pending = %v", progress, tt.FramePending())
	}
}

func TestValueBarStaticCellsDoNotScheduleFrames(t *testing.T) {
	builds := 0
	var progress float32
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Children(func() {
			for _, row := range []int{0, 2} {
				progress = table.ValueBarEntranceProgress(c, ui.Box(c), table.ValueBarEntranceOptions{
					RowIndex: row, Static: true,
				})
				for _, o := range []table.ValueBarOptions{
					{Value: 0, Scale: 10, Text: "0"},
					{Value: 10, Scale: 10, Unknown: true},
					{Value: 1, Text: "1 of 2"},
					{Value: 1, Scale: 10, Text: "1", ReduceMotion: true},
				} {
					o.RowIndex = row
					table.ValueBarCell(c, o)
				}
			}
		})
	}, 240, 320)

	initialBuilds := builds
	if progress != 0 || tt.FramePending() {
		t.Fatalf("initial static progress = %v, pending = %v", progress, tt.FramePending())
	}
	tt.Advance(time.Second)
	if builds != initialBuilds {
		t.Fatalf("static cells caused %d extra builds across their stagger delays", builds-initialBuilds)
	}
	tt.Frame()
	if progress <= 0 || progress >= 1 || tt.FramePending() {
		t.Fatalf("sampled static progress = %v, pending = %v", progress, tt.FramePending())
	}
}

func TestValueBarTableClockForNewHosts(t *testing.T) {
	for _, mode := range []string{"preference", "hidden", "instant"} {
		t.Run(mode, func(t *testing.T) {
			var list ui.ListState
			host := 0
			key := "open"
			reduced := true
			instant := false
			var progress float32
			tt := ui.NewTester(func(c *ui.Context) {
				if instant {
					c.DisableAnimations()
				}
				table.Table(c, &list, []ui.TableColumn{{Title: "Metric", Width: 200}}, 1, func(_, _ int) {
					progress = table.ValueBarEntranceProgress(c, ui.Box(c.Key(host)).Height(26), table.ValueBarEntranceOptions{
						EntranceKey: key, ReduceMotion: reduced,
					})
				}, table.Options{Label: "Metrics"}).Height(120)
			}, 320, 160)
			tt.Advance(200 * time.Millisecond)
			host++
			reduced = false
			tt.Frame()
			if progress <= 0 || progress >= 1 {
				t.Fatalf("new host did not join the clock started by a reduced cell: progress = %v", progress)
			}

			key = "next"
			reduced = true
			switch mode {
			case "preference":
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			case "hidden":
				tt.SetWindowHidden(true)
			case "instant":
				instant = true
			}
			tt.Frame()
			host++
			reduced = false
			instant = false
			tt.SetPreferences(ui.Preferences{})
			tt.SetWindowHidden(false)
			tt.Frame()
			if progress != 1 || tt.FramePending() {
				t.Fatalf("new host replayed a globally settled generation: progress = %v, pending = %v", progress, tt.FramePending())
			}
		})
	}
}

func TestValueBarReplayOneCellWithUnchangedSiblingKey(t *testing.T) {
	var list ui.ListState
	keys := [2]string{"open", "open"}
	var progress [2]float32
	tt := ui.NewTester(func(c *ui.Context) {
		table.Table(c, &list, []ui.TableColumn{{Title: "Metric", Width: 200}}, 2, func(row, _ int) {
			progress[row] = table.ValueBarEntranceProgress(c, ui.Box(c).Height(26), table.ValueBarEntranceOptions{
				EntranceKey: keys[row],
			})
		}, table.Options{Label: "Metrics"}).Height(160)
	}, 320, 200)
	tt.Advance(200 * time.Millisecond)
	sibling := progress[1]
	keys[0] = "replay"
	tt.Frame()
	if progress[0] != 0 || progress[1] < sibling {
		t.Fatalf("replay start = %v; sibling was %v", progress, sibling)
	}
	tt.Advance(400 * time.Millisecond)
	if progress[0] <= 0 || progress[1] <= sibling {
		t.Fatalf("unchanged sibling key interrupted replay: progress = %v, sibling was %v", progress, sibling)
	}
}
