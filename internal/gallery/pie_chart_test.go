package gallery

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPieChartGalleryFormsAndNativeLayouts(t *testing.T) {
	dir := os.Getenv("MILA_PIE_CAPTURE")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, width := range []int{390, 1280} {
			for index := range pieChartIDs {
				s := New()
				s.ComponentsOnly = true
				s.selectAppearance(mode)
				s.RestoreBrowserLocation(fmt.Sprintf("#components/PieChart-%02d", index+1))
				tt := ui.NewTester(s.View, width, 1100)
				tt.Advance(400 * time.Millisecond)
				plot, ok := tt.AccessByRole(ui.RoleGroup, pieCopy("zh-Hans", "ChartLabel"))
				if !ok || plot.Bounds.W < 200 || plot.Bounds.H < 250 {
					t.Fatal("native pie squeezed", index, width, plot)
				}
				keys := "Keys"
				if index == 3 {
					keys = "LinkKeys"
				}
				description := pieCopy("zh-Hans", keys)
				if _, visible := tt.Find(description); !visible || plot.Description != description {
					t.Fatalf("%s %d, form %d: keyboard description not visible and accessible", mode, width, index+1)
				}
				if dir != "" {
					captureBar(t, tt, dir, fmt.Sprintf("pie-%02d-%s-%d", index+1, mode, width))
				}
				if index == 2 || index == 3 {
					r := plot.Bounds
					tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
					tt.Key(0, ui.KeyHome)
					d := &s.PieCharts.Forms[index]
					if d.SelectedID != "" || !tt.HasText("42.0%") {
						t.Fatal("reading selected a category or share missing", tt.Texts())
					}
					if index == 3 {
						tt.Key(0, ui.KeyEnter)
						if d.SelectedID != "model-0" || tt.HasText("28 kToken") {
							t.Fatal("category details not filtered", tt.Texts())
						}
					}
					if dir != "" {
						captureBar(t, tt, dir, fmt.Sprintf("read-%02d-%s-%d", index+1, mode, width))
					}
					d.Reversed = true
					tt.Frame()
					if d.Chart.InspectedID() != "model-0" || (index == 3 && d.SelectedID != "model-0") {
						t.Fatal("reordering replaced original identity")
					}
				}
				s.Close()
			}
		}
	}
}

func TestPieChartUnknownZeroFailedRefreshSamples(t *testing.T) {
	dir := os.Getenv("MILA_PIE_CAPTURE")
	for _, test := range []struct {
		name          string
		missing, zero bool
		mode          int
		expected      string
	}{
		{"missing", true, false, 0, "组成比例未知"},
		{"zero", false, true, 0, "总量为 0"},
		{"failed", false, false, 2, "刷新失败"},
		{"loading", false, false, 1, "正在读取数据"},
	} {
		s := New()
		s.ComponentsOnly, s.Dark = true, true
		s.RestoreBrowserLocation("#components/PieChart-03")
		d := &s.PieCharts.Forms[2]
		d.Missing, d.Zero, d.Mode = test.missing, test.zero, test.mode
		tt := ui.NewTester(s.View, 390, 1100)
		tt.Advance(400 * time.Millisecond)
		if !tt.HasText(test.expected) {
			t.Fatal(test.name, tt.Texts())
		}
		if dir != "" {
			captureBar(t, tt, dir, test.name)
		}
		s.Close()
	}
}

func TestPieChartSourceMatchesConfiguration(t *testing.T) {
	for i := range pieChartIDs {
		d := pieChartDemo{}
		source := d.source(i, "zh-Hans")
		if !strings.Contains(source, fmt.Sprintf("Donut: %t, ShowTotal: %t", i > 0, i >= 2)) || strings.Contains(source, "OnActivate:") != (i == 3) {
			t.Fatal("usage does not match form", i, source)
		}
		d.Missing, d.Reduced, d.Reversed = true, true, true
		next := d.source(i, "zh-Hans")
		if next == source || !strings.Contains(next, "math.NaN()") || !strings.Contains(next, "ReduceMotion: true") {
			t.Fatal("usage cache did not follow settings")
		}
		d.Mode = 3
		if strings.Contains(d.source(i, "zh-Hans"), "model-0") {
			t.Fatal("empty view copies populated snapshot")
		}
	}
}

func TestPieChart03HideReadoutToggle(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/PieChart-03")
			tt := ui.NewTesterWith(s.View, 1280, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()

			d := &s.PieCharts.Forms[2]
			if d.HideReadout {
				t.Fatal("PieChart-03 HideReadout should default to false")
			}
			if !tt.HasText("100 kToken") {
				t.Fatalf("PieChart-03 bottom readout missing by default: %v", tt.Texts())
			}
			if !strings.Contains(d.source(2, locale), "HideReadout: false") {
				t.Fatalf("PieChart-03 default source missing HideReadout: false:\n%s", d.source(2, locale))
			}

			mustClick(t, tt, pieCopy(locale, "HideReadout"))
			tt.Frame()
			if !d.HideReadout {
				t.Fatal("clicking HideReadout checkbox did not set d.HideReadout=true")
			}
			if tt.HasText("100 kToken") {
				t.Fatalf("PieChart-03 still rendered bottom readout after enabling HideReadout: %v", tt.Texts())
			}
			if !strings.Contains(d.source(2, locale), "HideReadout: true") {
				t.Fatalf("PieChart-03 source did not update to HideReadout: true:\n%s", d.source(2, locale))
			}
		})
	}
}

func TestPieChart04DetailSourceAndReversedPaletteStability(t *testing.T) {
	d := pieChartDemo{}
	normal := d.source(3, "zh-Hans")
	d.Reversed = true
	reversed := d.source(3, "zh-Hans")

	for label, src := range map[string]string{"normal": normal, "reversed": reversed} {
		for _, want := range []string{
			"tok := theme.TokensOf(c)",
			`fmt.Sscanf(item.ID, "model-%d", &slot)`,
			"dotColor := tok.Chart.Series[slot%len(tok.Chart.Series)]",
			"ui.Box(c).Size(8, 8).Radius(theme.RadiusPill).Background(dotColor)",
		} {
			if !strings.Contains(src, want) {
				t.Fatalf("PieChart-04 %s source missing %q:\n%s", label, want, src)
			}
		}
	}
	if strings.Index(normal, `"model-0"`) > strings.Index(normal, `"model-3"`) {
		t.Fatalf("expected normal order to place model-0 before model-3:\n%s", normal)
	}
	if strings.Index(reversed, `"model-3"`) > strings.Index(reversed, `"model-0"`) {
		t.Fatalf("expected reversed order to place model-3 before model-0:\n%s", reversed)
	}
}
