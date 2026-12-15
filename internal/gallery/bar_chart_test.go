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

func captureBar(t *testing.T, tt *ui.Tester, dir, name string) {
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
func TestBarChartGalleryFormsAndNativeLayouts(t *testing.T) {
	dir := os.Getenv("MILA_BAR_CAPTURE")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, width := range []int{390, 1280} {
			for index := range barChartIDs {
				s := New()
				s.ComponentsOnly = true
				s.selectAppearance(mode)
				s.RestoreBrowserLocation(fmt.Sprintf("#components/BarChart-%02d", index+1))
				tt := newGalleryTester(t, s.View, float32(width), 1000)
				tt.Advance(400 * time.Millisecond)
				label := barCopy("zh-Hans", "ChartLabel")
				if index == 5 {
					label = barCopy("zh-Hans", "DeltaLabel")
				}
				plot, ok := tt.AccessByRole(ui.RoleGroup, label)
				if !ok || plot.Bounds.W < 100 {
					t.Fatal("native plot missing or squeezed", index, width, plot)
				}
				formCode := fmt.Sprintf("BarChart-%02d", index+1)
				if detail := s.barChartSections(index); detail.BuildCode != nil || detail.resolveCode() != compiledExample(formCode) {
					t.Fatalf("%s expected static compiled example, dynamic=%v", formCode, detail.BuildCode != nil)
				}
				if dir != "" {
					captureBar(t, tt, dir, fmt.Sprintf("bar-%02d-%s-%d", index+1, mode, width))
				}
				if index >= 1 && index <= 4 || index == 6 {
					r := plot.Bounds
					tt.ClickAt(ui.Point{X: r.X + 8, Y: r.Y + r.H*.6})
					fixture := barFixture(index, 0, false, false, false, "zh-Hans")
					selected := len(fixture.Categories) - 1
					if index == 2 || index == 3 {
						selected = len(fixture.Categories) / 2
						tt.Key(0, ui.KeyHome)
						for range selected {
							tt.Key(0, ui.KeyRight)
						}
					} else {
						tt.Key(0, ui.KeyEnd)
					}
					tt.Advance(400 * time.Millisecond)
					d := &s.BarCharts.Forms[index]
					id := fixture.Categories[selected].ID
					if d.Chart.SelectedID() != id {
						t.Fatalf("form %d keyboard selection=%q, want %q", index+1, d.Chart.SelectedID(), id)
					}
					if index == 2 || index == 3 {
						for _, series := range fixture.Series {
							if !hasGalleryReadoutPair(tt, series.Label, formatBarValue(series.Values[selected])) {
								t.Fatalf("form %d missing reading for %q: %v", index+1, series.Label, tt.Texts())
							}
						}
					}
					if dir != "" {
						captureBar(t, tt, dir, fmt.Sprintf("shared-%02d-%s-%d", index+1, mode, width))
					}
					if index == 6 && !tt.HasText(barCopy("zh-Hans", "Target")) {
						t.Fatal("goal not included in shared readout")
					}
					d.Reversed.Set(true)
					tt.Frame()
					tt.Advance(400 * time.Millisecond)
					if d.Chart.SelectedID() != id {
						t.Fatal("reordering changed original selection")
					}
				}
				tt.Close()
				s.Close()
			}
		}
	}
}
func TestBarChartSourceRemainsStaticAcrossSettings(t *testing.T) {
	s := New()
	defer s.Close()
	d := &s.BarCharts.Forms[6]
	d.init()
	want := compiledExample("BarChart-07")
	if !strings.Contains(want, "Targets: []chart.BarChartTarget") {
		t.Fatal("target usage missing")
	}
	if detail := s.barChartSections(6); detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatalf("BarChart-07 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	d.Missing.Set(true)
	d.Mode.Set(3)
	if detail := s.barChartSections(6); detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatal("BarChart-07 compiled example drifted after settings change")
	}
}

func TestBarChartMissingZeroAndFailedRefresh(t *testing.T) {
	dir := os.Getenv("MILA_BAR_CAPTURE")
	for _, test := range []struct {
		name          string
		index         int
		missing, zero bool
		mode          int
		expectedLabel string
		expected      string
	}{
		{"stack-gap", 3, true, false, 0, "合计", "缺测"},
		{"percent-zero", 4, false, true, 0, "合计", "0"},
		{"goal-missing", 6, true, false, 0, "目标", "45"},
		{"ranking-failed", 1, false, false, 2, "", "刷新失败"},
	} {
		s := New()
		s.ComponentsOnly = true
		s.Dark = true
		s.RestoreBrowserLocation(fmt.Sprintf("#components/BarChart-%02d", test.index+1))
		d := &s.BarCharts.Forms[test.index]
		d.init()
		d.Missing.Set(test.missing)
		d.Zero.Set(test.zero)
		d.Mode.Set(test.mode)
		tt := newGalleryTester(t, s.View, 390, 1000)
		tt.Advance(400 * time.Millisecond)
		d.Chart.Inspect("category-3")
		tt.Frame()
		tt.Advance(400 * time.Millisecond)
		matched := tt.HasText(test.expected)
		if test.expectedLabel != "" {
			matched = hasGalleryReadoutPair(tt, test.expectedLabel, test.expected)
		}
		if !matched {
			t.Fatalf("%s: %v", test.name, tt.Texts())
		}
		if dir != "" {
			captureBar(t, tt, dir, test.name)
		}
		tt.Close()
		s.Close()
	}
}
