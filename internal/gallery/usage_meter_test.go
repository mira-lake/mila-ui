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
)

func TestUsageMeterGalleryRegistrationAndIndependentState(t *testing.T) {
	for i, id := range usageMeterIDs {
		entry, registered := LookupCatalogID(usageMeterIDs[i])
		if !registered {
			t.Fatal("missing stable catalog ID")
		}
		if entry.ID != id || entry.Legacy || entry.sections == nil || navigationGroup(entry) == pendingGroup {
			t.Fatalf("bad registration: %+v", entry)
		}
		d := usageDemo{}
		source := usageMeterSource(i, &d, "zh-Hans")
		if !strings.Contains(source, "meter.") {
			t.Fatal("missing public usage")
		}
		if a := testing.AllocsPerRun(20, func() { usageMeterSource(i, &d, "zh-Hans") }); a != 0 {
			t.Fatalf("cached source allocated %g", a)
		}
		d.Added = true
		if source == usageMeterSource(i, &d, "zh-Hans") {
			t.Fatal("source did not follow sample values")
		}
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/UsageMeter-02")
	tt := ui.NewTester(s.View, 1280, 1000)
	mustClick(t, tt, usageCopy("zh-Hans", "Add"))
	if !s.UsageMeters.Forms[1].Added || s.UsageMeters.Previews[1].Added || s.UsageMeters.Forms[0].Added {
		t.Fatal("state crossed form/preview boundaries")
	}
	if !tt.HasText("82.0%") {
		t.Fatal("actual meter did not update")
	}
	s.RestoreBrowserLocation("#components/ContextUsage-01")
	tt.Frame()
	if !tt.HasText("75.0%") {
		t.Fatal("missing context summary")
	}
	toggle, ok := tt.AccessByRole(ui.RoleDisclosure, "上下文")
	if !ok {
		t.Fatal("missing context disclosure")
	}
	tt.ClickAt(toggle.Bounds.X+toggle.Bounds.W/2, toggle.Bounds.Y+toggle.Bounds.H/2)
	tt.Advance(time.Second)
	if s.UsageMeters.Forms[6].Expanded {
		t.Fatal("actual context disclosure did not close")
	}
	s.RestoreBrowserLocation("#components/ExpandableCard-08")
	tt.Frame()
	s.RestoreBrowserLocation("#components/ContextUsage-01")
	tt.Frame()
	if s.UsageMeters.Forms[6].Expanded || !tt.HasText("590.0k / 786.4k") {
		t.Fatal("returning to context reset its local disclosure or lost the larger reading")
	}
}

func TestContextUsageGalleryLargeReadablePartition(t *testing.T) {
	for _, added := range []bool{false, true} {
		d := usageDemo{Added: added}
		v, o := usageContext(&d, "en"), usageContextOptions(&d)
		sum, fileCategory := 0.0, 0.0
		for _, category := range v.Categories {
			sum += category.Value.Amount
			if category.Value.Amount/v.Window.Amount < .05 {
				t.Fatal("a gallery category is too small to inspect comfortably")
			}
			if category.ID == "files" {
				fileCategory = category.Value.Amount
			}
		}
		files := 0.0
		for _, file := range o.Files {
			files += file.Value.Amount
		}
		if sum != v.Used.Amount || files != fileCategory || v.Used.Amount+v.Remaining.Amount+o.Buffer.Amount != v.Window.Amount || v.Used.Amount/v.Window.Amount < .7 {
			t.Fatal("larger gallery values lost their common observed partition")
		}
	}
}

func TestUsageMeterGalleryLayoutsAndEvidence(t *testing.T) {
	dir := os.Getenv("MILA_USAGE_EVIDENCE")
	for _, width := range []int{390, 1280} {
		for _, dark := range []bool{false, true} {
			for i := range usageMeterIDs {
				entry, registered := LookupCatalogID(usageMeterIDs[i])
				if !registered {
					t.Fatal("missing stable catalog ID")
				}
				s := New()
				s.ComponentsOnly = true
				s.Dark = dark
				s.RestoreBrowserLocation("#components/" + entry.Code)
				tt := ui.NewTester(s.View, width, 1000)
				exampleKey := "Example"
				if i >= 7 {
					exampleKey = "ReadingExample"
				}
				if !tt.HasText(entry.Code) || !tt.HasText(usageCopy("zh-Hans", exampleKey)) {
					t.Fatalf("missing detail %s at %d", entry.Code, width)
				}
				if dir != "" && (i == 1 || i == 4 || i == 6) {
					file, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%d-%t.png", entry.Code, width, dark)))
					if err != nil {
						t.Fatal(err)
					}
					err = png.Encode(file, tt.Image())
					closeErr := file.Close()
					if err != nil {
						t.Fatal(err)
					}
					if closeErr != nil {
						t.Fatal(closeErr)
					}
				}
				s.Close()
			}
		}
	}
}

func TestUsageMeterIdleAndHidden(t *testing.T) {
	for _, route := range []string{"UsageMeter-02", "UsageMeter-05", "ContextUsage-01", "module/usage-meter"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + route)
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 1000)
		tt.Advance(time.Second)
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("idle %s did not settle", route)
		}
		s.RestoreBrowserLocation("#components/Button-01")
		tt.Frame()
		tt.Advance(time.Second)
		before = builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("hidden %s did not settle", route)
		}
		s.Close()
	}
}

func TestContextUsagePanelDemoOptionsAndSource(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ContextUsage-01")
	tt := ui.NewTester(s.View, 1280, 1100)
	d := &s.UsageMeters.Forms[6]
	code := usageMeterSource(6, d, "zh-Hans")
	if !strings.Contains(code, "ContextUsagePanel") || !strings.Contains(code, "Remaining:") || !strings.Contains(code, "FilesExpanded:") {
		t.Fatal("panel snippet omitted public reserve/remainder/disclosure wiring")
	}
	mustClick(t, tt, "已加载文件 · 2")
	tt.Advance(time.Second)
	if !d.FilesOpen || s.UsageMeters.Previews[6].FilesOpen {
		t.Fatal("file disclosure crossed preview/consumer state")
	}
	contextPanelEvidence(t, tt, "context-files-expanded")
	if code != usageMeterSource(6, d, "zh-Hans") {
		t.Fatal("presentation disclosure regenerated data source")
	}
	mustClick(t, tt, usageCopy("zh-Hans", "Estimates"))
	if !tt.HasText("分类与总量未对齐") || !strings.Contains(usageMeterSource(6, d, "zh-Hans"), `Quality: "≈"`) {
		t.Fatal("mismatch setting did not follow data and source")
	}
	contextPanelEvidence(t, tt, "context-mismatch")
	mustClick(t, tt, usageCopy("zh-Hans", "UnknownContext"))
	if !tt.HasText("总量未知") || !strings.Contains(usageMeterSource(6, d, "zh-Hans"), "Used: meter.ContextAmount{Known: false") {
		t.Fatal("unknown setting fabricated a known total")
	}
	contextPanelEvidence(t, tt, "context-unknown")
}

func contextPanelEvidence(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("MILA_USAGE_EVIDENCE")
	if dir == "" {
		return
	}
	file, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, tt.Image())
	closeErr := file.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}
