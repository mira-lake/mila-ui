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
			tt := newGalleryTester(t, s.View, float32(width), 844)
			status, ok := tt.AccessByRole(ui.RoleStatus, "更新任务，状态未知")
			if !ok || status.Bounds.X < 0 || status.Bounds.X+status.Bounds.W > float32(width) || status.Bounds.Y+status.Bounds.H > 844 {
				t.Fatalf("first status is clipped: %+v", status)
			}
			mustClick(t, tt, "处理中")
			if uistatus.State(s.StatusIndicator.State.Peek()) != uistatus.Running {
				t.Fatal("demo action did not update its own status")
			}
			tt.Advance(time.Second)
			if uistatus.State(s.StatusIndicator.State.Peek()) != uistatus.Running {
				t.Fatal("demo automatically completed")
			}
			mustClick(t, tt, "已完成")
			if _, ok := tt.AccessByRole(ui.RoleStatus, "更新任务，已完成"); !ok {
				t.Fatal("manual completion did not reach the real public component")
			}
			mustClick(t, tt, "减少动效")
			tt.SetLocale("en")
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Update task, Completed"); !ok || !s.StatusIndicator.ReduceMotion.Peek() {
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
			tt.Close()
		}
	}
	wantCode := compiledExample("StatusIndicator-01")
	if _, err := parser.ParseFile(token.NewFileSet(), "indicator.go", "package example\nfunc view() {\n"+wantCode+"\n}", 0); err != nil {
		t.Fatalf("compiled StatusIndicator-01 failed syntax check: %v", err)
	}
	for _, spec := range indicatorSpecs {
		if !strings.Contains(wantCode, spec.Symbol) {
			t.Fatalf("compiled StatusIndicator-01 missing %s", spec.Symbol)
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
	tt := newGalleryTester(t, func() {
		builds++
		s.View()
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
	if builds != before || tt.Timers() != 0 || !bytes.Equal(hidden, tt.Image().Pix) {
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

func TestStatusIndicatorDemoLiveCodeAndVisibility(t *testing.T) {
	var d statusIndicatorSettings
	visible := ui.NewSignal(true)
	wantCode := compiledExample("StatusIndicator-01")
	tt := newGalleryTester(t, func() {
		detail := d.detail(ui.Current().Locale())
		if detail.BuildCode != nil || detail.resolveCode() != wantCode {
			t.Errorf("StatusIndicator-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
		}
		ui.Column().Hidden(func() bool { return !visible.Get() }).Children(func() {
			detail.Stages[0].Preview(720)
			detail.Stages[0].Settings()
		})
	}, 720, 240)
	tt.SetLocale("zh-Hans")
	mustClick(t, tt, "处理中")
	if uistatus.State(d.State.Peek()) != uistatus.Running {
		t.Fatal("current status did not update live demo")
	}
	visible.Set(false)
	tt.Advance(time.Second)
	if tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatal("hidden status kept scheduling")
	}
	visible.Set(true)
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleStatus, "更新任务，处理中"); !ok || a.Offscreen {
		t.Fatal("running status did not return")
	}
	mustClick(t, tt, "减少动效")
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Update task, In progress"); !ok || !d.ReduceMotion.Peek() {
		t.Fatal("motion and language changes did not reach live status indicator")
	}
	if got := d.detail("en").resolveCode(); got != wantCode {
		t.Fatal("StatusIndicator-01 compiled snippet drifted across settings/locale")
	}
	if tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatal("reduced status kept scheduling")
	}
}
