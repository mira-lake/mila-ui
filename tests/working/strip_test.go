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
			}, 370, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			detail, ok := tt.AccessByRole(ui.RoleButton, "详情")
			if !ok {
				t.Fatal("Details button missing")
			}
			check := func(stage, visible, clipped string) {
				t.Helper()
				saveMetricStripImage(t, tt, name+"-"+stage)
				viewport, ok := tt.AccessByRole(ui.RoleScroll, "")
				if !ok {
					t.Fatal("native scroll viewport missing")
				}
				clip := viewport.Bounds
				for _, entry := range []struct {
					label string
					ink   bool
				}{{visible, true}, {clipped, false}} {
					group, ok := tt.AccessByRole(ui.RoleGroup, entry.label)
					left := max(group.Bounds.X, clip.X)
					right := min(group.Bounds.X+group.Bounds.W, clip.X+clip.W)
					if !ok || right <= left {
						t.Errorf("%s: native metric group %q has no bounds within the viewport: %+v", stage, entry.label, group.Bounds)
						continue
					}
					part := ui.Rect{X: left, W: right - left}
					ink := metricStripHasInk(tt.Image(), part)
					t.Logf("%s: %s x=%.0f width=%.0f (group %.0f), ink=%t", stage, entry.label, left, part.W, group.Bounds.W, ink)
					whole := group.Bounds.W-part.W <= .5
					if ink != entry.ink || whole != entry.ink {
						t.Errorf("%s: %q has ink=%t and whole=%t, want both %t", stage, entry.label, ink, whole, entry.ink)
					}
				}
			}
			const elapsed, hit = "Elapsed 1m 23s", "缓存命中 85.7 %"
			check("initial", elapsed, hit)
			// Native wheel settling can leave the first reading a fraction
			// of a pixel past the edge. Keep its ink and suppress hover on
			// the covered next reading.
			tt.Scroll(200, 18, .125, 0)
			check("subpixel-offset", elapsed, hit)
			clipped, ok := tt.AccessByRole(ui.RoleGroup, hit)
			if !ok {
				t.Fatal("covered metric lost its accessible group")
			}
			tt.Move(clipped.Bounds.X+5, clipped.Bounds.Y+clipped.Bounds.H/2)
			tt.Advance(time.Second)
			if _, ok := tt.AccessByRole(ui.RoleTooltip, hit); ok {
				t.Fatal("covered metric displayed a tooltip on its blank space")
			}
			tt.Move(0, 50)
			scroll.X = 0
			tt.Frame()
			tt.Wheel(200, 18, 24, 0)
			tt.Advance(time.Second)
			if scroll.X != scroll.MaxX || scroll.X == 0 {
				t.Fatalf("could not scroll to the last metric: X=%g MaxX=%g", scroll.X, scroll.MaxX)
			}
			check("scrolled", hit, elapsed)
			for _, text := range []string{"缓存命中", "85.7", "%"} {
				if item, ok := tt.AccessByRole(ui.RoleText, text); !ok || item.Bounds.W <= 0 {
					t.Errorf("scrolled metric lost native text %q", text)
				}
			}
			if after, ok := tt.AccessByRole(ui.RoleButton, "详情"); !ok || detail.Bounds != after.Bounds {
				t.Fatalf("Details moved after horizontal scroll: before=%+v after=%+v", detail.Bounds, after.Bounds)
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
			tt.Move(0, 50)
			tt.SetSize(720, 360)
			saveMetricStripImage(t, tt, name+"-wide")
			if scroll.X != 0 || scroll.MaxX != 0 {
				t.Fatalf("wide strip still scrolls: X=%g MaxX=%g", scroll.X, scroll.MaxX)
			}
			for _, label := range []string{elapsed, hit} {
				if group, ok := tt.AccessByRole(ui.RoleGroup, label); !ok || !metricStripHasInk(tt.Image(), group.Bounds) {
					t.Errorf("wide bar did not paint %q", label)
				}
			}
			tt.SetSize(370, 360)
			check("renarrowed", hit, elapsed)
			tt.Scroll(200, 18, -500, 0)
			tt.Advance(time.Second)
			check("back-at-start", elapsed, hit)
			tt.Scroll(200, 18, 48, 0)
			viewport, ok := tt.AccessByRole(ui.RoleScroll, "")
			if ink := metricStripHasInk(tt.Image(), viewport.Bounds); !ok || scroll.X != 48 || ink {
				t.Errorf("between readings: scroll=%g viewport=%+v ink=%t", scroll.X, viewport.Bounds, ink)
			}
			tt.Advance(time.Second)
			check("touchpad-settled", hit, elapsed)
			before := builds
			tt.Advance(time.Second)
			if builds != before || tt.FramePending() {
				t.Fatalf("settled strip did not idle: %d extra builds, pending=%t", builds-before, tt.FramePending())
			}
			tt.SetSize(310, 360)
			tt.Scroll(175, 18, 500, 0)
			unit, ok := tt.AccessByRole(ui.RoleText, "%")
			viewport, okViewport := tt.AccessByRole(ui.RoleScroll, "")
			if !ok || !okViewport || unit.Offscreen ||
				unit.Bounds.X+unit.Bounds.W > viewport.Bounds.X+viewport.Bounds.W ||
				!metricStripHasInk(tt.Image(), unit.Bounds) {
				t.Fatal("a metric wider than the viewport could not be read by panning")
			}
		})
	}
}

func TestWorkingMetricStripWarmFrameAllocations(t *testing.T) {
	var scroll ui.ScrollState
	tt := ui.NewTester(metricStripView(&scroll, true), 370, 36)
	check := func(stage string) {
		t.Helper()
		const budget = 19
		if allocs := testing.AllocsPerRun(100, tt.Frame); allocs > budget {
			t.Errorf("%s: %.0f allocations per warm frame, budget %d", stage, allocs, budget)
		} else {
			t.Logf("%s: %.0f allocations per warm frame", stage, allocs)
		}
	}
	check("initial")
	tt.Scroll(200, 18, 500, 0)
	tt.Advance(time.Second)
	check("scrolled")
}

func metricStripHasInk(img *image.RGBA, bounds ui.Rect) bool {
	// The first metric line has a solid face. Compare the text band to a
	// blank row of that same face, above both the text and scrollbar.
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
