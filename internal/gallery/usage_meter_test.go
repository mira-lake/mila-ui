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
		entry := catalogEntry(216 + i)
		if entry.ID != id || entry.Legacy || entry.sections == nil || navigationGroup(entry) == pendingGroup {
			t.Fatalf("bad registration: %+v", entry)
		}
		d := usageDemo{}
		source := usageMeterSource(i, &d, "zh-Hans")
		if !strings.Contains(source, "mila.") {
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
	if !tt.HasText("67.0%") {
		t.Fatal("missing context summary")
	}
	mustClick(t, tt, "分类明细")
	tt.Advance(time.Second)
	if s.UsageMeters.Forms[6].Expanded {
		t.Fatal("actual context disclosure did not close")
	}
}

func TestUsageMeterGalleryLayoutsAndEvidence(t *testing.T) {
	dir := os.Getenv("MILA_USAGE_EVIDENCE")
	for _, width := range []int{390, 1280} {
		for _, dark := range []bool{false, true} {
			for i := range usageMeterIDs {
				entry := catalogEntry(216 + i)
				s := New()
				s.ComponentsOnly = true
				s.Dark = dark
				s.RestoreBrowserLocation("#components/" + entry.Code)
				tt := ui.NewTester(s.View, width, 1000)
				if !tt.HasText(entry.Code) || !tt.HasText(usageCopy("zh-Hans", "Example")) {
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
