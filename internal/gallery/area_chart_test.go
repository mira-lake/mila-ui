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
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
				tt := newGalleryTester(t, s.View, float32(width), 1000)
				tt.Advance(400 * time.Millisecond)
				if !tt.HasText(areaCopy("zh-Hans", "ChartLabel")) {
					t.Fatal("real chart missing")
				}
				formCode := fmt.Sprintf("AreaChart-%02d", i+1)
				detail := s.areaChartSections(i)
				code := detail.resolveCode()
				if detail.BuildCode != nil || code != compiledExample(formCode) || !strings.Contains(code, "chart.AreaChart(") || !strings.Contains(code, "model.Chart.Replace(") {
					t.Fatalf("%s expected static compiled example matching public API, dynamic=%v", formCode, detail.BuildCode != nil)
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
					tt.ClickAt(ui.Point{X: r.X + 8, Y: r.Y + r.H*.6})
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
				tt.Close()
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
func TestAreaChartExampleSourceRemainsStaticAcrossSettings(t *testing.T) {
	s := New()
	defer s.Close()
	d := &s.AreaCharts.Forms[4]
	d.init()
	want := compiledExample("AreaChart-05")
	if detail := s.areaChartSections(4); detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatalf("AreaChart-05 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	d.Update.Set(d.Update.Peek() + 1)
	d.Missing.Set(true)
	d.Mode.Set(3)
	if detail := s.areaChartSections(4); detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatal("AreaChart-05 compiled example drifted after settings change")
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
		formCode := fmt.Sprintf("AreaChart-%02d", i+1)
		fmt.Fprintf(&source, "t.Run(%q, func(t *testing.T) {\n", areaChartIDs[i])
		source.WriteString("var model struct { Chart chart.AreaChartState; Initialized bool }\n")
		source.WriteString("tt := ui.NewTester(func() {\n" + compiledExample(formCode) + "\n}, 640, 450)\ntt.Frame()\ntt.Close()\n})\n")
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
		d.init()
		d.Missing.Set(test.missing)
		d.Zero.Set(test.zero)
		d.Negative.Set(test.negative)
		d.Mode.Set(test.mode)
		tt := newGalleryTester(t, s.View, 390, 1000)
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
		tt.Close()
		s.Close()
	}
}

func TestAreaChartNormalizedNegativeConflictLifecycle(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.selectAppearance(theme.AppearanceBlack)
	s.RestoreBrowserLocation("#components/AreaChart-05")
	d := &s.AreaCharts.Forms[4]
	d.init()
	tt := newGalleryTester(t, s.View, 1280, 1000, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Frame()

	hint := areaCopy("en", "NormalizedNegativeHint")
	invalidMsg := i18n.TextFor("en", "areaInvalidData", nil)
	if tt.HasText(invalidMsg) || tt.HasExactText(hint) {
		t.Fatalf("default AreaChart-05 unexpectedly reported conflict: %v", tt.Texts())
	}
	reduced := chartControl(t, tt, lineCopy("en", "Reduced"))
	disabled := chartControl(t, tt, lineCopy("en", "Disabled"))
	failure := chartControl(t, tt, lineCopy("en", "Mode2"))
	mustClick(t, tt, areaCopy("en", "Negative"))
	tt.Frame()
	if !d.Negative.Peek() || !tt.HasText(invalidMsg) || !tt.HasExactText(hint) {
		t.Fatalf("enabling negative values did not trigger normalized conflict: %v", tt.Texts())
	}
	for _, before := range []ui.AccessInfo{reduced, disabled, failure} {
		if after := chartControl(t, tt, before.Name); after.Bounds != before.Bounds {
			t.Fatalf("negative values moved %q from %v to %v", before.Name, before.Bounds, after.Bounds)
		}
	}
	mustClick(t, tt, areaCopy("en", "Zero"))
	tt.Frame()
	if tt.HasText(invalidMsg) || tt.HasExactText(hint) {
		t.Fatalf("all-zero override should clear negative conflict: %v", tt.Texts())
	}
	mustClick(t, tt, areaCopy("en", "Zero"))
	tt.Frame()
	if !tt.HasText(invalidMsg) || !tt.HasExactText(hint) {
		t.Fatalf("clearing all-zero should restore negative conflict: %v", tt.Texts())
	}
	mustClick(t, tt, areaCopy("en", "Negative"))
	tt.Frame()
	if d.Negative.Peek() || tt.HasText(invalidMsg) || tt.HasExactText(hint) {
		t.Fatalf("unchecking negative values did not recover AreaChart-05: %v", tt.Texts())
	}
}
