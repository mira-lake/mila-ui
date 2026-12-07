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

func TestAreaChartGalleryFormsAndLayouts(t *testing.T) {
	output := os.Getenv("MILA_AREA_CAPTURE")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, width := range []int{390, 1280} {
			for i := range areaChartIDs {
				s := New()
				s.ComponentsOnly = true
				s.selectAppearance(mode)
				s.RestoreBrowserLocation(fmt.Sprintf("#components/AreaChart-%02d", i+1))
				tt := ui.NewTester(s.View, width, 1000)
				tt.Advance(400 * time.Millisecond)
				if !tt.HasText(areaCopy("zh-Hans", "ChartLabel")) {
					t.Fatal("real chart missing")
				}
				code := s.AreaCharts.Forms[i].source(i, "zh-Hans")
				if !strings.Contains(code, "chart.AreaChart(") || !strings.Contains(code, "model.Chart.Replace(") {
					t.Fatal("usage does not match public API")
				}
				if output != "" {
					captureArea(t, tt, output, fmt.Sprintf("area-%02d-%s-%d", i+1, mode, width))
				}
				if i == 4 {
					plot, ok := tt.AccessByRole(ui.RoleGroup, areaCopy("zh-Hans", "ChartLabel"))
					if !ok {
						t.Fatal("plot missing")
					}
					r := plot.Bounds
					tt.ClickAt(r.X+8, r.Y+r.H*.6)
					tt.Key(0, ui.KeyEnd)
					if s.AreaCharts.Forms[i].Chart.SelectedID() != "11" {
						t.Fatal("resting pointer stole keyboard selection")
					}
					texts := tt.Texts()
					for _, name := range []string{"Sol", "Astra", "Terra"} {
						found := false
						for i := 0; i+1 < len(texts); i++ {
							if texts[i] == name && strings.Contains(texts[i+1], "%") {
								bounds, ok := tt.Find(texts[i+1])
								if !ok || bounds.X < r.X || bounds.X+bounds.W > r.X+r.W+1 {
									t.Fatalf("reading escaped plot: %s %s, %+v in %+v", name, texts[i+1], bounds, r)
								}
								found = true
								break
							}
						}
						if !found {
							t.Fatalf("normalized reading missing for %s: %v", name, texts)
						}
					}
					if output != "" {
						captureArea(t, tt, output, fmt.Sprintf("shared-%s-%d", mode, width))
					}
				}
				s.Close()
			}
		}
	}
}
func captureArea(t *testing.T, tt *ui.Tester, dir, name string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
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
func TestAreaChartExampleSourceTracksActualSettings(t *testing.T) {
	d := areaChartDemo{}
	first := d.source(4, "zh-Hans")
	d.Update++
	second := d.source(4, "zh-Hans")
	if second == first {
		t.Fatal("updated data not shown in usage")
	}
	d.Missing = true
	if !strings.Contains(d.source(4, "zh-Hans"), "math.NaN()") {
		t.Fatal("missing values not shown in usage")
	}
	d.Mode = 3
	if strings.Contains(d.source(4, "zh-Hans"), "series-0") {
		t.Fatal("empty example copies populated data")
	}
}

func TestAreaChartGalleryCopiedUsage(t *testing.T) {
	var source strings.Builder
	source.WriteString(`package input_test
import (
	"fmt"
	"math"
	"testing"
	"github.com/egoist/mygo/ui"
	mygochart "github.com/egoist/mygo/ui/chart"
)
func TestCopiedAreaChartUsage(t *testing.T) {
`)
	for i := range areaChartIDs {
		d := areaChartDemo{Missing: true}
		setup, view, ok := strings.Cut(d.source(i, "en"), "\n// View\n")
		if !ok {
			t.Fatal("example needs an initialization and view section")
		}
		fmt.Fprintf(&source, "t.Run(%q, func(t *testing.T) {\n", areaChartIDs[i])
		source.WriteString("var model struct { Chart chart.AreaChartState }\n")
		source.WriteString("if err := func() error {\n" + setup + "\nreturn nil\n}(); err != nil { t.Fatal(err) }\n")
		source.WriteString("ui.NewTester(func(c *ui.Context) {\n" + view + "\n}, 640, 450)\n})\n")
	}
	source.WriteString("}\n")
	testCopiedUsage(t, source.String(), "TestCopiedAreaChartUsage")
}

func TestAreaChartGalleryMissingZeroAndInvalidStates(t *testing.T) {
	output := os.Getenv("MILA_AREA_CAPTURE")
	for _, test := range []struct {
		name                    string
		index                   int
		missing, zero, negative bool
		mode                    int
		expectedLabel           string
		expected                string
	}{
		{"stack-gap", 3, true, false, false, 0, "合计", "缺测"},
		{"percent-gap", 4, true, false, false, 0, "", "占比未知"},
		{"percent-zero", 4, false, true, false, 0, "合计", "0.0"},
		{"percent-negative", 4, false, false, true, 0, "", "百分比组成须为非负值"},
		{"signed-stack", 3, false, false, true, 0, "", "每日用量"},
		{"refresh-failed", 3, false, false, false, 2, "", "刷新失败"},
	} {
		s := New()
		s.ComponentsOnly = true
		s.Dark = true
		s.RestoreBrowserLocation(fmt.Sprintf("#components/AreaChart-%02d", test.index+1))
		d := &s.AreaCharts.Forms[test.index]
		d.Missing, d.Zero, d.Negative, d.Mode = test.missing, test.zero, test.negative, test.mode
		tt := ui.NewTester(s.View, 390, 1000)
		tt.Advance(400 * time.Millisecond)
		d.Chart.Inspect("5")
		tt.Frame()
		matched := tt.HasText(test.expected)
		if test.expectedLabel != "" {
			matched = hasGalleryReadoutPair(tt, test.expectedLabel, test.expected)
		}
		if !matched {
			t.Fatalf("%s: %v", test.name, tt.Texts())
		}
		if output != "" {
			captureArea(t, tt, output, test.name)
		}
		s.Close()
	}
}
