package table_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
)

func TestValueBarEntranceClockFollowsTableState(t *testing.T) {
	for _, tc := range []struct {
		name  string
		state *ui.ListState
		want  float32
	}{
		{"shared", &ui.ListState{}, 1},
		{"cell-local", nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host := 0
			var progress float32
			tt := ui.NewTester(func(c *ui.Context) {
				table.Table(c, tc.state, []ui.TableColumn{{Title: "Metric", Width: 200}}, 1, func(_, _ int) {
					progress = table.ValueBarEntranceProgress(c, ui.Box(c.Key(host)).Size(50, 26),
						table.ValueBarEntranceOptions{EntranceKey: "open", Duration: 100 * time.Millisecond})
				}, table.Options{}).Height(120)
			}, 320, 160)
			tt.Advance(time.Second)
			if progress != 1 || tt.FramePending() {
				t.Fatal("initial entrance did not settle")
			}
			host++
			tt.Frame()
			if progress != tc.want || tt.FramePending() != (tc.want == 0) {
				t.Fatalf("new cell progress=%g pending=%t, want progress=%g", progress, tt.FramePending(), tc.want)
			}
		})
	}
}

func TestValueBarLocalReduceMotionInTable(t *testing.T) {
	keys := [2]string{"open", "open"}
	reduced := [2]bool{true, false}
	var list ui.ListState
	progress := [2]float32{-1, -1}
	tt := ui.NewTester(func(c *ui.Context) {
		table.Table(c, &list, []ui.TableColumn{{Title: "Metric", Width: 200}}, 2, func(row, _ int) {
			progress[row] = table.ValueBarEntranceProgress(c, ui.Box(c).Size(50, 26), table.ValueBarEntranceOptions{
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
		progress = table.ValueBarEntranceProgress(c, ui.Box(c).Size(50, 26), table.ValueBarEntranceOptions{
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
			progress[row] = table.ValueBarEntranceProgress(c, ui.Box(c).Size(50, 26), table.ValueBarEntranceOptions{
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

func TestValueBarMotionFollowsAvailability(t *testing.T) {
	for _, cause := range []string{"inactive window", "scroll", "disabled", "late disabled"} {
		t.Run(cause, func(t *testing.T) {
			var scroll ui.ScrollState
			var paused bool
			var progress float32
			builds := 0
			value, text := 50., "50"
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				ui.Scroll(c).Fill().TrackScroll(&scroll).Scrollbars(false).Children(func() {
					ui.Column(c).FillWidth().Shrink(0).Disabled(paused && cause == "disabled").Children(func() {
						table.ValueBarCell(c, table.ValueBarOptions{Value: value, Text: text, Scale: 100}).
							DrawOver(func(*ui.Painter, ui.Rect) {})
						host := ui.Box(c).Size(60, 24)
						progress = table.ValueBarEntranceProgress(c, host, table.ValueBarEntranceOptions{})
						if again := table.ValueBarEntranceProgress(c, host, table.ValueBarEntranceOptions{}); again != progress {
							t.Fatalf("same host returned two samples: %v, %v", progress, again)
						}
					}).Disabled(paused && (cause == "disabled" || cause == "late disabled"))
					ui.Box(c).Height(600).Shrink(0)
				})
			}, 240, 120)
			tt.Advance(80 * time.Millisecond)
			if progress <= 0 || progress >= 1 || !tt.FramePending() {
				t.Fatalf("visible entrance: progress=%v pending=%v", progress, tt.FramePending())
			}
			pause := func() {
				paused = true
				switch cause {
				case "scroll":
					scroll.Y = scroll.MaxY
				case "inactive window":
					tt.SetWindowActive(false)
				}
			}
			pause()
			tt.Frame()
			if progress != 1 || tt.FramePending() {
				t.Fatalf("interrupted entrance: progress=%v pending=%v", progress, tt.FramePending())
			}
			value, text = 100, "100"
			tt.Frame()
			before := builds
			tt.Advance(3 * time.Second)
			if tt.FramePending() || builds != before {
				t.Fatalf("unavailable update scheduled %d builds", builds-before)
			}
			paused, scroll.Y = false, 0
			tt.SetWindowActive(true)
			tt.Frame()
			if !tt.HasText("100") || progress != 1 || tt.FramePending() {
				t.Fatalf("return replayed motion: progress=%v, text=%v", progress, tt.Texts())
			}
			value, text = 25, "25"
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("next visible value change did not animate")
			}
			tt.Advance(48 * time.Millisecond)
			pause()
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("interrupting a running value change left an animation pending")
			}
		})
	}
}

func TestValueBarCollapsedColumnSettles(t *testing.T) {
	width := float32(60)
	var progress float32
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).FillWidth().Children(func() {
			host := ui.Box(c).Size(width, 26).Shrink(0)
			progress = table.ValueBarEntranceProgress(c, host, table.ValueBarEntranceOptions{})
		})
	}, 120, 80)
	tt.Advance(80 * time.Millisecond)
	width = 0
	tt.Frame()
	if progress != 1 || tt.FramePending() {
		t.Fatalf("collapsed column: progress=%v pending=%v", progress, tt.FramePending())
	}
	width = 60
	tt.Frame()
	if progress != 1 || tt.FramePending() {
		t.Fatal("restoring the column replayed the entrance")
	}
}
