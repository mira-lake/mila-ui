package gallery

import (
	"bytes"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	uistatus "github.com/mira-lake/mila-ui/ui/status"
)

func TestStatusIndicatorGalleryRouteControlsAndUsage(t *testing.T) {
	entry, ok := LookupCatalogID("status-indicator")
	if !ok || entry.Legacy || entry.NavigationModule != "状态指示器" || entry.sections == nil {
		t.Fatal("status indicator is not discoverable")
	}
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/status-indicator")
			tt := ui.NewTester(s.View, width, 844)
			status, ok := tt.AccessByRole(ui.RoleStatus, "更新任务，状态未知")
			if !ok || status.Bounds.X < 0 || status.Bounds.X+status.Bounds.W > float32(width) || status.Bounds.Y+status.Bounds.H > 844 {
				t.Fatalf("first status is clipped: %+v", status)
			}
			mustClick(t, tt, "处理中")
			if s.StatusIndicator.State != uistatus.StatusRunning {
				t.Fatal("demo action did not update its own status")
			}
			tt.Advance(time.Second)
			if s.StatusIndicator.State != uistatus.StatusRunning {
				t.Fatal("demo automatically completed")
			}
			mustClick(t, tt, "已完成")
			if _, ok := tt.AccessByRole(ui.RoleStatus, "更新任务，已完成"); !ok {
				t.Fatal("manual completion did not reach the real public component")
			}
			mustClick(t, tt, "减少此示例的动效")
			tt.SetLocale("en")
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Update task, Completed"); !ok || !s.StatusIndicator.ReduceMotion {
				t.Fatal("switching to English lost the translated status or reduced motion setting")
			}
			detail, reading, isReading := s.activeDocumentContent()
			for _, section := range documentOutline(detail, reading, isReading) {
				if width < 1200 {
					mustClick(t, tt, "On this page")
				}
				mustClick(t, tt, "Jump to "+section.Title)
				tt.Frame()
			}
		}
	}
	for _, spec := range indicatorSpecs {
		source := indicatorCode(spec.Symbol, "", false)
		if _, err := parser.ParseFile(token.NewFileSet(), "indicator.go", "package example\nfunc view(c *ui.Context) {\n"+source+"\n}", 0); err != nil || !strings.Contains(source, spec.Symbol) {
			t.Fatalf("usage does not match %s: %v", spec.ID, err)
		}
	}
}

func TestStatusIndicatorGalleryRunningSurvivesReturningToDetail(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/status-indicator")
	page := s.Page
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		s.View(c)
	}, 1280, 900)
	mustClick(t, tt, "处理中")
	name := "更新任务，处理中"
	tt.Advance(time.Second)

	s.browserNavigate(-1, "~")
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleStatus, name); ok {
		t.Fatal("catalog exposed the hidden detail's status")
	}
	hidden := bytes.Clone(tt.Image().Pix)
	before := builds
	tt.Advance(300 * time.Millisecond)
	if builds != before || !bytes.Equal(hidden, tt.Image().Pix) {
		t.Fatal("hidden status detail rebuilt or changed the catalog")
	}

	s.browserNavigate(page, "~")
	tt.Frame()
	tt.Advance(time.Second)
	if status, ok := tt.AccessByRole(ui.RoleStatus, name); !ok || status.Offscreen {
		t.Fatal("returning to the detail lost the visible running status")
	}
	running := bytes.Clone(tt.Image().Pix)
	before = builds
	tt.Advance(300 * time.Millisecond)
	if builds != before || bytes.Equal(running, tt.Image().Pix) {
		t.Fatal("returning to the detail did not resume paint-only playback")
	}
}
