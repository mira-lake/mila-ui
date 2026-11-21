package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func hasGalleryReadoutPair(tt *ui.Tester, label, value string) bool {
	texts := tt.Texts()
	for i := 0; i+1 < len(texts); i++ {
		if texts[i] == label && texts[i+1] == value {
			return true
		}
	}
	return false
}

func TestLineChartGallerySimulationOwnership(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/LineChart-06")
	tt := ui.NewTester(s.View, 1280, 1000)
	d := &s.LineCharts.Forms[5]
	source := d.source(5, "zh-Hans")
	tt.Advance(2 * time.Second)
	if d.Tick != 2 {
		t.Fatal("live chart did not advance", d.Tick)
	}
	if source != d.source(5, "zh-Hans") {
		t.Fatal("clock rewrote usage source")
	}
	if err := tt.Click(lineCopy("zh-Hans", "Pause")); err != nil {
		t.Fatal(err)
	}
	tick := d.Tick
	tt.Advance(3 * time.Second)
	if d.Tick != tick {
		t.Fatal("pause advanced samples")
	}
	if err := tt.Click(lineCopy("zh-Hans", "Pause")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if d.Tick != tick+1 {
		t.Fatal("resume caught up paused time", d.Tick)
	}
	tt.SetWindowActive(false)
	tick = d.Tick
	tt.Advance(5 * time.Second)
	if d.Tick != tick {
		t.Fatal("inactive chart advanced")
	}
	tt.SetWindowActive(true)
	tt.Advance(time.Second)
	if d.Tick != tick+1 {
		t.Fatal("inactive time was replayed")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tick = d.Tick
	tt.Advance(4 * time.Second)
	if d.Tick != tick {
		t.Fatal("hidden chart advanced")
	}
	s.RestoreBrowserLocation("#components/module/line-chart")
	tt.Frame()
	tt.Advance(time.Second)
	if s.LineCharts.Modules[5].Tick != 1 || d.Tick != tick || s.LineCharts.Previews[5].Tick != 0 {
		t.Fatal("independent surfaces shared clocks")
	}
	s.Close()
	tick = s.LineCharts.Modules[5].Tick
	tt.Frame()
	tt.Advance(2 * time.Second)
	if s.LineCharts.Modules[5].Tick != tick {
		t.Fatal("disposed chart advanced")
	}
}
func TestLineChartGalleryFormsAndNativeLayouts(t *testing.T) {
	output := os.Getenv("MILA_LINE_CAPTURE")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, width := range []int{390, 1280} {
			for i := range lineChartIDs {
				t.Run(fmt.Sprintf("%s-%d-%d", mode, width, i), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly = true
					s.selectAppearance(mode)
					s.RestoreBrowserLocation(fmt.Sprintf("#components/LineChart-%02d", i+1))
					tt := ui.NewTester(s.View, width, 1000)
					tt.Advance(400 * time.Millisecond)
					if !tt.HasText(lineCopy("zh-Hans", "ChartLabel")) {
						t.Fatal("real chart missing from detail")
					}
					source := s.LineCharts.Forms[i].source(i, "zh-Hans")
					if !strings.Contains(source, "chart.LineChart(") || !strings.Contains(source, "model.Chart.Replace(") {
						t.Fatal("usage does not consume public chart")
					}
					if output != "" {
						if err := os.MkdirAll(output, 0755); err != nil {
							t.Fatal(err)
						}
						p := filepath.Join(output, fmt.Sprintf("line-%02d-%s-%d.png", i+1, mode, width))
						f, err := os.Create(p)
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(f, tt.Image())
						closeErr := f.Close()
						if err != nil {
							t.Fatal(err)
						}
						if closeErr != nil {
							t.Fatal(closeErr)
						}
					}
				})
			}
		}
	}
}

func TestLineChartSharedReadoutFitsAndKeysWinOverRestingPointer(t *testing.T) {
	output := os.Getenv("MILA_LINE_CAPTURE")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, width := range []int{390, 1280} {
			s := New()
			s.ComponentsOnly = true
			s.selectAppearance(mode)
			s.RestoreBrowserLocation("#components/LineChart-03")
			tt := ui.NewTester(s.View, width, 1000)
			tt.Advance(400 * time.Millisecond)
			plot, ok := tt.AccessByRole(ui.RoleGroup, lineCopy("zh-Hans", "ChartLabel"))
			if !ok || plot.Bounds.W <= 0 || plot.Bounds.H <= 0 {
				t.Fatal("native plot role or geometry missing", plot)
			}
			r := plot.Bounds
			tt.ClickAt(r.X+8, r.Y+r.H*.7)
			tt.Key(0, ui.KeyEnd)
			if s.LineCharts.Forms[2].Chart.SelectedID() != "11" {
				t.Fatal("resting pointer stole keyboard inspection")
			}
			plot, _ = tt.AccessByRole(ui.RoleGroup, lineCopy("zh-Hans", "ChartLabel"))
			snapshot := lineFixture(2, 0, 0, false, "zh-Hans")
			for _, series := range snapshot.Series {
				value := fmt.Sprintf("%.0f", series.Values[11])
				if !strings.Contains(plot.Value, series.Label+": "+value+" Token/s") ||
					!hasGalleryReadoutPair(tt, series.Label, value) {
					t.Fatalf("selected point lost %s %s: %q", series.Label, value, plot.Value)
				}
				bounds, ok := tt.Find(value)
				if !ok || bounds.W <= 0 || bounds.H <= 0 || bounds.X < r.X || bounds.X+bounds.W > r.X+r.W+1 ||
					bounds.Y < r.Y || bounds.Y+bounds.H > r.Y+r.H+1 {
					t.Fatalf("%s reading %q at %+v outside plot %+v", series.Label, value, bounds, r)
				}
			}
			if output != "" {
				f, err := os.Create(filepath.Join(output, fmt.Sprintf("shared-%s-%d.png", mode, width)))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, tt.Image())
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
			s.Close()
		}
	}
}

func TestLineChartGalleryCopiedUsage(t *testing.T) {
	var source strings.Builder
	source.WriteString(`package input_test
import (
	"fmt"
	"math"
	"testing"
	"github.com/egoist/mygo/ui"
	mygochart "github.com/egoist/mygo/ui/chart"
)
func TestCopiedLineChartUsage(t *testing.T) {
`)
	for i, id := range lineChartIDs {
		d := lineChartDemo{Missing: true}
		setup, view, ok := strings.Cut(d.source(i, "en"), "\n// View: use c.Key before construction.\n")
		if !ok {
			t.Fatalf("%s has no initialization/view boundary", id)
		}
		fmt.Fprintf(&source, "t.Run(%q, func(t *testing.T) {\n", id)
		source.WriteString("var model struct { Chart chart.LineChartState }\n")
		source.WriteString("if err := func() error {\n" + setup + "\nreturn nil\n}(); err != nil { t.Fatal(err) }\n")
		source.WriteString("ui.NewTester(func(c *ui.Context) {\n" + view + "\n}, 640, 450)\n})\n")
	}
	source.WriteString("}\n")
	testCopiedUsage(t, source.String(), "TestCopiedLineChartUsage")
}

func TestLineChartGalleryUsageTracksManualUpdate(t *testing.T) {
	d := lineChartDemo{}
	before := d.source(0, "en")
	d.Update++
	if after := d.source(0, "en"); after == before {
		t.Fatal("copied usage still contains the pre-update observations")
	}
}
