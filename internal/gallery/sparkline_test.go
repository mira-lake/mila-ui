package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSparklineGalleryFormsLocalesAndInteractions(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{390, 1280} {
			for i := range sparklineIDs {
				t.Run(fmt.Sprintf("%t-%d-%d", dark, width, i), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly = true
					s.Dark = dark
					code := fmt.Sprintf("Sparkline-%02d", i+1)
					s.RestoreBrowserLocation("#components/" + code)
					tt := ui.NewTester(s.View, width, 1000)
					tt.Advance(500 * time.Millisecond)

					if !tt.HasText(code) {
						t.Fatalf("missing catalog code %s", code)
					}
					src := s.Sparklines.Forms[i].source(i, "zh-Hans")
					if !strings.Contains(src, "chart.Sparkline(") || !strings.Contains(src, "model.Sparkline.Replace(") {
						t.Fatalf("usage code does not match public Sparkline API: %s", src)
					}

					tt.SetLocale("en")
					tt.Frame()
					entry, ok := LookupCatalogCode(code)
					if !ok || catalogText("en", entry, "purpose") == entry.Purpose {
						t.Fatalf("English catalog purpose for %s fell back to Chinese: %q", code, catalogText("en", entry, "purpose"))
					}
					enSrc := s.Sparklines.Forms[i].source(i, "en")
					if !strings.Contains(enSrc, "chart.Sparkline(") {
						t.Fatalf("English usage code missing public Sparkline API: %s", enSrc)
					}
				})
			}
		}
	}
}

func TestSparklineModuleShowcaseAndMetricScrubbing(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/sparkline")
	tt := ui.NewTester(s.View, 1280, 1000)
	tt.Advance(500 * time.Millisecond)
	for _, code := range []string{"Sparkline-01", "Sparkline-02", "Sparkline-03"} {
		if !tt.HasText(code) {
			t.Fatalf("module showcase missing %s", code)
		}
	}

	s.RestoreBrowserLocation("#components/Sparkline-01")
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	d := &s.Sparklines.Forms[0]

	plot, ok := tt.AccessByRole(ui.RoleGroup, sparklineCopy("zh-Hans", "MetricSpeed"))
	if !ok || plot.Bounds.W < 80 {
		t.Fatalf("metric sparkline plot missing RoleGroup: %+v", plot)
	}
	tt.ClickAt(plot.Bounds.X+12, plot.Bounds.Y+plot.Bounds.H/2)
	if d.ActivatedID == "" {
		t.Fatal("clicking metric sparkline sample did not fire OnActivate receipt")
	}

	if err := tt.Click(sparklineCopy("zh-Hans", "Range24H")); err != nil {
		t.Fatal(err)
	}
	if d.RangeIdx != 1 {
		t.Fatalf("range switch did not update RangeIdx: %d", d.RangeIdx)
	}

	if err := tt.Click(sparklineCopy("zh-Hans", "PushSample")); err != nil {
		t.Fatal(err)
	}
	if d.Step != 1 {
		t.Fatalf("PushSample did not advance sample window: %d", d.Step)
	}
}
