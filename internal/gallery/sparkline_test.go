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
					tt := newGalleryTester(t, s.View, float32(width), 1000)
					tt.Advance(500 * time.Millisecond)

					if !tt.HasText(code) {
						t.Fatalf("missing catalog code %s", code)
					}
					detail := s.sparklineSections(i)
					want := compiledExample(code)
					if detail.BuildCode != nil || detail.resolveCode() != want {
						t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
					}
					if !strings.Contains(want, "chart.Sparkline(") || !strings.Contains(want, "model.Sparkline.Replace(") {
						t.Fatalf("usage code does not match public Sparkline API: %s", want)
					}

					s.locale = "en"
					tt.SetLocale("en")
					tt.Frame()
					entry, ok := LookupCatalogCode(code)
					if !ok || catalogText("en", entry, "purpose") == entry.Purpose {
						t.Fatalf("English catalog purpose for %s fell back to Chinese: %q", code, catalogText("en", entry, "purpose"))
					}
					if got := s.sparklineSections(i).resolveCode(); got != want {
						t.Fatalf("%s compiled example changed under English locale", code)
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
	tt := newGalleryTester(t, s.View, 1280, 1000)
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
	tt.ClickAt(ui.Point{X: plot.Bounds.X + 12, Y: plot.Bounds.Y + plot.Bounds.H/2})
	if d.Activated.Peek().PointID == "" {
		t.Fatal("clicking metric sparkline sample did not fire OnActivate receipt")
	}

	if err := tt.Click(sparklineCopy("zh-Hans", "Range24H")); err != nil {
		t.Fatal(err)
	}
	if d.RangeIdx.Peek() != 1 {
		t.Fatalf("range switch did not update RangeIdx: %d", d.RangeIdx.Peek())
	}

	if err := tt.Click(sparklineCopy("zh-Hans", "PushSample")); err != nil {
		t.Fatal(err)
	}
	if d.Step.Peek() != 1 {
		t.Fatalf("PushSample did not advance sample window: %d", d.Step.Peek())
	}
}

func TestSparklineReceiptRelocalizesOnLocaleSwitch(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Sparkline-01")
	tt := newGalleryTester(t, s.View, 1280, 1000)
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
	tt.ClickAt(ui.Point{X: plot.Bounds.X + 10, Y: plot.Bounds.Y + plot.Bounds.H/2})
	tt.MoveTo(ui.Point{X: 4, Y: 4})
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
	tt.MoveTo(ui.Point{X: plotZH.Bounds.X + plotZH.Bounds.W*0.385, Y: plotZH.Bounds.Y + plotZH.Bounds.H/2})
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

func TestSparklineLiveSampleReceiptAndEmpty(t *testing.T) {
	var d sparklineDemo
	tt := newGalleryTester(t, func() { renderSparkline(0, &d, 780) }, 780, 430, ui.TesterOptions{ReduceMotion: true})
	activateFirst := func() sparklineReceipt {
		t.Helper()
		plot, ok := tt.AccessByRole(ui.RoleGroup, sparklineCopy("zh-Hans", "MetricSpeed"))
		if !ok || plot.Bounds.W < 100 {
			t.Fatalf("no metric: %+v", plot)
		}
		tt.ClickAt(ui.Point{X: plot.Bounds.X + 1, Y: plot.Bounds.Center().Y})
		return *d.Activated.Peek()
	}
	if got := activateFirst(); got.PointID != "r0-s0" || got.Value != 46 {
		t.Fatalf("first activation: %+v", got)
	}
	d.Step.Set(1)
	tt.Frame()
	if d.Activated.Peek().PointID != "" {
		t.Fatal("stale activation after replacement")
	}
	if got := activateFirst(); got.PointID != "r0-s1" || got.Value != 48 || got.Label != "14:04" {
		t.Fatalf("live activation: %+v", got)
	}
	d.DataState.Set(3)
	tt.Frame()
	if d.Inspected.Peek().PointID != "" || d.Activated.Peek().PointID != "" || !tt.HasText("暂无样本") || tt.Timers() != 0 {
		t.Fatalf("empty view: %v", tt.Texts())
	}
}

func TestSparklineInlineTableColumnLayoutAndHover(t *testing.T) {
	t.Run("wide-table-names-alignment-and-hover", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.locale = "en"
		s.RestoreBrowserLocation("#components/Sparkline-02")
		tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{ReduceMotion: true})
		tt.SetLocale("en")
		tt.Frame()

		leftHdr, ok1 := tt.Find(sparklineCopy("en", "TableHeaderItem"))
		rightHdr, ok2 := tt.Find(sparklineCopy("en", "TableHeaderTrend"))
		if !ok1 || !ok2 || leftHdr.W <= 0 || rightHdr.W <= 0 {
			t.Fatalf("missing table headers: left=%+v right=%+v", leftHdr, rightHdr)
		}
		headerRight := rightHdr.X + rightHdr.W
		plots := make(map[string]ui.Rect, 5)
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleImage {
				if name, _, ok := strings.Cut(node.Name, ":"); ok {
					plots[name] = node.Bounds
				}
			}
		}
		for i := range 5 {
			title := sparklineCopy("en", fmt.Sprintf("Row%d", i))
			sub := sparklineCopy("en", fmt.Sprintf("Row%dSub", i))
			titleRect, okT := tt.Find(title)
			subRect, okS := tt.Find(sub)
			plot := plots[title]
			if !okT || titleRect.W < 80 || !okS || subRect.W < 60 {
				t.Fatalf("row %d text collapsed: title=%+v sub=%+v", i, titleRect, subRect)
			}
			if titleRect.X < leftHdr.X-1 || titleRect.X > leftHdr.X+1 || plot.W < 80 || plot.X < titleRect.X+titleRect.W {
				t.Fatalf("row %d misaligned: hdr=%.1f title=%+v plot=%+v", i, leftHdr.X, titleRect, plot)
			}
			if groupRight := plot.X + plot.W + 8 + 104; groupRight < headerRight-4 || groupRight > headerRight+4 {
				t.Fatalf("row %d right edge %.1f != header right %.1f", i, groupRight, headerRight)
			}
		}
		if err := tt.Click(sparklineCopy("en", "StaticRows")); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, sparklineCopy("en", "Row0"))
		if !ok || plot.Bounds.W < 80 {
			t.Fatalf("interactive inline plot missing: %+v", plot)
		}
		tt.MoveTo(ui.Point{X: plot.Bounds.X + 8, Y: plot.Bounds.Y + plot.Bounds.H/2})
		tt.Frame()
		if !tt.HasText("14:00") {
			t.Fatalf("hovering inline sparkline did not reveal time label; texts=%v", tt.Texts())
		}
	})

	t.Run("tight-widths-collapse-subtitles-first", func(t *testing.T) {
		for _, width := range []float32{390, 560} {
			var d sparklineDemo
			tt := newGalleryTester(t, func() { renderSparkline(1, &d, width) }, width, 620, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			tt.Frame()
			for i := range 5 {
				title := sparklineCopy("en", fmt.Sprintf("Row%d", i))
				if r, ok := tt.Find(title); !ok || r.W < 80 {
					t.Fatalf("width %.0f row %d title collapsed: %+v", width, i, r)
				}
				if tt.HasText(sparklineCopy("en", fmt.Sprintf("Row%dSub", i))) {
					t.Fatalf("width %.0f row %d should collapse subtitle first", width, i)
				}
			}
		}
	})
}
