package working_test

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

func metricStripView(scroll *ui.ScrollState, dark bool) func(*ui.Context) {
	ref := working.MetricsRef{Round: "4", Window: "w"}
	snapshot := working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{
		{ID: "elapsed", Label: "Elapsed", Known: true, Value: "83.333", Compact: "1m 23s"},
		{ID: "hit", Label: "缓存命中", Known: true, Value: "85.714", Compact: "85.7", Unit: "%"},
	}}
	appearance := theme.Theme(dark)
	return func(c *ui.Context) {
		c.SetTheme(appearance)
		ui.Column(c).Fill().Children(func() {
			working.WorkingBar(c, working.WorkingBarOptions{
				MetricsOptions: working.MetricsOptions{
					Snapshot: snapshot, Slot: ref, IDs: []string{"elapsed", "hit"}, Scroll: scroll,
				},
				Visible: true, Execution: working.ExecutionWorking, ReduceMotion: true,
			})
		})
	}
}

func TestWorkingMetricStripWholeReadings(t *testing.T) {
	for _, name := range []string{"dark", "light"} {
		t.Run(name, func(t *testing.T) {
			var scroll ui.ScrollState
			view := metricStripView(&scroll, name == "dark")
			builds := 0
			tt := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				view(c)
			}, 340, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			// Allow one measurement pass to settle whole-group fit.
			tt.Frame()
			detail, ok := tt.AccessByRole(ui.RoleButton, "详情")
			if !ok {
				t.Fatal("Details button missing")
			}
			if _, hasScroll := tt.AccessByRole(ui.RoleScroll, ""); hasScroll {
				t.Fatal("WorkingBar should yield overflowing groups whole rather than horizontally scrolling")
			}
			const elapsed, hit = "Elapsed 1m 23s", "缓存命中 85.7 %"
			saveMetricStripImage(t, tt, name+"-initial")
			if group, ok := tt.AccessByRole(ui.RoleGroup, elapsed); !ok || !metricStripHasInk(tt.Image(), group.Bounds) {
				t.Fatalf("narrow bar did not show complete first metric %q", elapsed)
			}
			if _, ok := tt.AccessByRole(ui.RoleGroup, hit); ok {
				t.Fatalf("narrow bar should hide overflowing second metric %q whole", hit)
			}
			tt.ClickAt(detail.Bounds.X+detail.Bounds.W/2, detail.Bounds.Y+detail.Bounds.H/2)
			if _, ok := tt.Find("85.714 %"); !ok {
				t.Fatal("pinned Details did not open the exact readings")
			}
			saveMetricStripImage(t, tt, name+"-details")
			tt.Key(0, ui.KeyEscape)
			if _, ok := tt.Find("85.714 %"); ok {
				t.Fatal("Escape did not dismiss Details")
			}
			tt.SetSize(720, 360)
			tt.Frame()
			saveMetricStripImage(t, tt, name+"-wide")
			for _, label := range []string{elapsed, hit} {
				if group, ok := tt.AccessByRole(ui.RoleGroup, label); !ok || !metricStripHasInk(tt.Image(), group.Bounds) {
					t.Errorf("wide bar did not paint %q", label)
				}
			}
			tt.SetSize(340, 360)
			tt.Frame()
			saveMetricStripImage(t, tt, name+"-renarrowed")
			if _, ok := tt.AccessByRole(ui.RoleGroup, hit); ok {
				t.Fatalf("re-narrowed bar did not yield %q whole", hit)
			}
			before := builds
			tt.Advance(time.Second)
			if builds != before || tt.FramePending() {
				t.Fatalf("settled bar did not idle: %d extra builds, pending=%t", builds-before, tt.FramePending())
			}
		})
	}
}

func TestWorkingMetricStripWarmFrameAllocations(t *testing.T) {
	var scroll ui.ScrollState
	tt := ui.NewTester(metricStripView(&scroll, true), 370, 36)
	tt.Frame()
	const budget = 32
	if allocs := testing.AllocsPerRun(100, tt.Frame); allocs > budget {
		t.Errorf("initial: %.0f allocations per warm frame, budget %d", allocs, budget)
	} else {
		t.Logf("initial: %.0f allocations per warm frame", allocs)
	}
}

func metricStripHasInk(img *image.RGBA, bounds ui.Rect) bool {
	for x := int(bounds.X) + 1; x < int(bounds.X+bounds.W); x++ {
		face := img.RGBAAt(x, 6)
		for y := 10; y < 25; y++ {
			if img.RGBAAt(x, y) != face {
				return true
			}
		}
	}
	return false
}

func saveMetricStripImage(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("WORKING_STRIP_EVIDENCE")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img := tt.Image()
	if name != "dark-details" && name != "light-details" {
		img = img.SubImage(image.Rect(0, 0, img.Bounds().Dx(), 54)).(*image.RGBA)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
