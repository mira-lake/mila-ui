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
	uimeter "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestContextWindowGalleryRegistrationAndReceipts(t *testing.T) {
	for i, id := range contextWindowIDs {
		entry := catalogEntry(228 + i)
		if entry.ID != id || entry.Code != fmt.Sprintf("ContextWindow-%02d", i+1) || entry.sections == nil || entry.Legacy {
			t.Fatalf("bad registration: %+v", entry)
		}
		d := contextWindowDemo{}
		source := contextWindowSource(i, &d, "zh-Hans")
		if !strings.Contains(source, "meter.ContextWindow") || !strings.Contains(source, `ModelIcon: brands.OpenAI(), Reasoning: "xhigh"`) {
			t.Fatal("missing public usage or model identity")
		}
		if n := testing.AllocsPerRun(20, func() { contextWindowSource(i, &d, "zh-Hans") }); n != 0 {
			t.Fatalf("cached source allocated %g", n)
		}
		d.Open, d.Completed, d.Unknown, d.Mismatch = false, true, true, true
		if source != contextWindowSource(i, &d, "zh-Hans") {
			t.Fatal("host snapshot changes regenerated model-bound usage")
		}
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ContextWindow-02")
	tt := ui.NewTester(s.View, 1280, 1400)
	d := &s.ContextWindows.Forms[1]
	mustClick(t, tt, "文件与记忆, 21.2k, 4.5%")
	tt.Advance(250 * time.Millisecond)
	mustClick(t, tt, "压缩上下文")
	if d.Compaction.Phase != uimeter.ContextCompactionRunning || s.ContextWindows.Previews[1].Compaction.Phase != uimeter.ContextCompactionIdle {
		t.Fatal("intent crossed consumer/preview ownership")
	}
	tt.Advance(9 * time.Second)
	if !d.Completed || !tt.HasText("122.0k") || !tt.HasText("325.0k 可用") {
		t.Fatal("successful receipt lost snapshot")
	}
	firstID := d.Compaction.ID
	mustClick(t, tt, "压缩上下文")
	if d.Compaction.ID == firstID || d.Compaction.Phase != uimeter.ContextCompactionRunning {
		t.Fatal("second compaction did not start a new request")
	}
	tt.Advance(9 * time.Second)
	if d.Compaction.Released.Amount != 15000 || !tt.HasText("107.0k") {
		t.Fatal("second compaction did not update the retained snapshot")
	}
	mustClick(t, tt, windowCopy("zh-Hans", "Reset"))
	tt.Advance(time.Second)
	mustClick(t, tt, "压缩上下文")
	mustClick(t, tt, windowCopy("zh-Hans", "Cancel"))
	tt.Advance(9 * time.Second)
	if d.Completed || d.Compaction.Phase != uimeter.ContextCompactionCancelled || !tt.HasText("318.4k") {
		t.Fatal("cancel was overwritten by a former scheduled receipt")
	}
	mustClick(t, tt, windowCopy("zh-Hans", "FailNext"))
	mustClick(t, tt, "压缩上下文")
	tt.Advance(9 * time.Second)
	if d.Completed || d.Compaction.Phase != uimeter.ContextCompactionFailed || !tt.HasText("318.4k") {
		t.Fatal("failure changed observed usage")
	}
}

func contextWindowEvidence(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("MILA_CONTEXT_EVIDENCE")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, tt.Image())
	e := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if e != nil {
		t.Fatal(e)
	}
}
func TestContextWindowNativeLayoutsAndEvidence(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, dark := range []bool{false, true} {
			for index := range contextWindowIDs {
				d := contextWindowDemo{}
				d.init()
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).FillWidth().Padding(16).Children(func() { renderContextWindow(c, index, &d) })
				}, width, 1000)
				name := fmt.Sprintf("window-%d-%d-dark%t-", index+1, width, dark)
				meter, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
				if !ok || meter.Bounds.X < 16 || meter.Bounds.X+meter.Bounds.W > float32(width)-16 {
					t.Fatalf("map escaped host: %+v", meter)
				}
				contextWindowEvidence(t, tt, name+"initial")
				if index == 0 {
					d.Open = false
					tt.Frame()
					tt.Advance(time.Second)
					contextWindowEvidence(t, tt, name+"closed")
					continue
				}
				d.start()
				tt.Frame()
				tt.Advance(250 * time.Millisecond)
				contextWindowEvidence(t, tt, name+"running")
				tt.Advance(8 * time.Second)
				contextWindowEvidence(t, tt, name+"releasing")
				tt.Advance(time.Second)
				contextWindowEvidence(t, tt, name+"completed")
				d.Completed = false
				d.Compaction = uimeter.ContextCompaction{ID: "failed", Phase: uimeter.ContextCompactionFailed}
				tt.Frame()
				tt.Advance(time.Second)
				contextWindowEvidence(t, tt, name+"failed")
				d.Unknown = true
				tt.Frame()
				tt.Advance(time.Second)
				contextWindowEvidence(t, tt, name+"unknown")
			}
		}
	}
}
func TestContextWindowGalleryIdleAndHidden(t *testing.T) {
	for _, route := range []string{"ContextWindow-01", "ContextWindow-02", "module/context-window"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + route)
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 1100)
		tt.Advance(2 * time.Second)
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("idle %s did not settle", route)
		}
		contextWindowEvidence(t, tt, "gallery-"+strings.ReplaceAll(route, "/", "-"))
		s.RestoreBrowserLocation("#components/Button-01")
		tt.Frame()
		tt.Advance(2 * time.Second)
		before = builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("hidden %s kept rebuilding", route)
		}
		s.Close()
	}
}
