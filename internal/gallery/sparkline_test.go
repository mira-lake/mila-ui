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

func TestSparklineReceiptRelocalizesOnLocaleSwitch(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Sparkline-01")
	tt := ui.NewTester(s.View, 1280, 1000)
	tt.Advance(500 * time.Millisecond)

	// Enable missing gap so we test both finite activation and missing inspection receipts.
	if err := tt.Click(sparklineCopy("zh-Hans", "Missing")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)

	plot, ok := tt.AccessByRole(ui.RoleGroup, sparklineCopy("zh-Hans", "MetricSpeed"))
	if !ok {
		t.Fatal("missing MetricSpeed plot in zh-Hans")
	}

	// Click leftmost sample to record an Activated receipt in zh-Hans, then move pointer away.
	tt.ClickAt(plot.Bounds.X+10, plot.Bounds.Y+plot.Bounds.H/2)
	tt.Move(4, 4)
	if !tt.HasText("已触发激活：生成速度") {
		t.Fatalf("expected Chinese activated receipt, got texts=%v", tt.Texts())
	}

	// Switch to English: existing Activated receipt must immediately re-localize without stale Chinese.
	s.locale = "en"
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText(sparklineCopy("en", "ActivatedPrefix")+"Generation speed") || tt.HasText("生成速度") {
		t.Fatalf("activated receipt kept stale locale text after switching to en: %v", tt.Texts())
	}

	// Hover the missing sample slot (index 5 of 14 -> ~38.5% width) in zh-Hans, then switch to English.
	s.locale = "zh-Hans"
	tt.SetLocale("zh-Hans")
	tt.Frame()
	plotZH, ok := tt.AccessByRole(ui.RoleGroup, sparklineCopy("zh-Hans", "MetricSpeed"))
	if !ok {
		t.Fatal("missing MetricSpeed plot after switching back to zh-Hans")
	}
	tt.Move(plotZH.Bounds.X+plotZH.Bounds.W*0.385, plotZH.Bounds.Y+plotZH.Bounds.H/2)
	if !tt.HasText("正在检查样本：生成速度") || !tt.HasText("缺测") {
		t.Fatalf("expected Chinese missing inspection receipt, got %v", tt.Texts())
	}

	s.locale = "en"
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("Inspecting sample: Generation speed") || !tt.HasText("Missing") || tt.HasText("缺测") || tt.HasText("生成速度") {
		t.Fatalf("inspecting receipt kept stale Chinese after switching to en: %v", tt.Texts())
	}
}
