package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBrowserDocumentNavigationAndExampleStructure(t *testing.T) {
	for _, width := range []int{1440, 1180, 768, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/sidebar-navigation")
			var heading, viewport ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				s.View(c)
				d := s.documentState()
				heading, viewport = d.heading("icons").Bounds(c), d.Scroll.Bounds(c)
			}, width, 844)
			jump := func(title string) {
				if width < 1200 {
					mustClick(t, tt, "本页目录")
				}
				mustClick(t, tt, "跳转到"+title)
				tt.Frame()
				tt.Frame()
			}
			jump("图标版本")
			d := s.documentState()
			if d.Active != "icons" || s.Browser.InfoOpen {
				t.Fatalf("page navigation did not arrive: active=%s drawer=%v", d.Active, s.Browser.InfoOpen)
			}
			if heading.Y < viewport.Y-1 || heading.Y > viewport.Y+40 {
				t.Fatalf("heading not aligned with reading viewport: heading=%v viewport=%v", heading, viewport)
			}
			preview, ok := tt.AccessByRole(ui.RoleTree, "图标侧栏示例")
			if !ok {
				t.Fatal("real icon variant missing")
			}
			settings, ok := tt.AccessByRole(ui.RoleCheckBox, "显示图标")
			if !ok || settings.Bounds.Y < preview.Bounds.Y+preview.Bounds.H {
				t.Fatal("demo settings were inserted above or inside the preview")
			}
			mustClick(t, tt, "代码展示")
			mustClick(t, tt, "显示图标")
			if s.Sidebar.Selected != "code" || s.Sidebar.Text.Selected != "buttons" || tt.HasText("icons[") {
				t.Fatal("variant state leaked or its matching usage did not update")
			}
			if tt.HasText("已切换") || tt.HasText("用法节选") {
				t.Fatal("old counter or detached usage panel remains")
			}
			jump("API")
			if d.Active != "api" {
				t.Fatal("API target does not match current page section")
			}
			jump("基础用法")
			tt.Scroll(viewport.X+viewport.W-8, viewport.Y+100, 0, 10000)
			tt.Frame()
			tt.Frame()
			if d.Active != "api" {
				t.Fatalf("manual scrolling did not update current section: %s", d.Active)
			}
			offset := d.Scroll.Y
			s.browserNavigate(1, "~")
			tt.Frame()
			s.BrowserBack()
			tt.Frame()
			if s.Sidebar.Selected != "code" || s.Sidebar.WithIcons || s.documentState() != d || d.Scroll.Y != offset {
				t.Fatal("returning discarded the document or example state")
			}
		})
	}
}

func TestSidebarDocumentUsageIsGoSyntax(t *testing.T) {
	for _, extended := range []bool{false, true} {
		d := &sidebarExample{}
		o := sidebarOptions(d, extended)
		source := "package example\nfunc view(c *ui.Context) {\n" + sidebarCode(o, 260) + "\n}"
		if _, err := parser.ParseFile(token.NewFileSet(), "sidebar-example.go", source, 0); err != nil {
			t.Fatal(err)
		}
	}
}
