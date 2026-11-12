package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestHoldSessionMenuOriginalTargetAndGallery(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/%v", width, dark), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly, s.Dark = true, dark
				s.RestoreBrowserLocation("#components/SessionMenu-03")
				tt := ui.NewTester(s.View, width, 844)
				name := contextSessionName("zh-Hans", "release")
				row, ok := tt.AccessByRole(ui.RoleListItem, name)
				if !ok || row.Bounds.Y+row.Bounds.H > 844 || row.Bounds.X+row.Bounds.W > float32(width) {
					t.Fatal("session row not visible")
				}
				if err := tt.RightClick(name); err != nil {
					t.Fatal(err)
				}
				if s.HoldMenus.Form.Current != "design" {
					t.Fatal("right click selected another session")
				}
				mustClick(t, tt, menuCopy("zh-Hans", "HoldDelete"))
				if s.HoldMenus.Form.Last != "" || !s.HoldMenus.Form.Rows[1].ContextOpen {
					t.Fatal("short click dispatched or closed")
				}
				action, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy("zh-Hans", "HoldDelete"))
				if !ok || action.Bounds.X < 0 || action.Bounds.X+action.Bounds.W > float32(width) {
					t.Fatal("menu row overflow")
				}
				r := action.Bounds
				tt.Press(r.X+r.W/2, r.Y+r.H/2)
				tt.Advance(300 * time.Millisecond)
				shot(t, tt, fmt.Sprintf("hold-menu-%d-dark%v-half", width, dark))
				tt.Advance(300 * time.Millisecond)
				tt.Frame()
				if !strings.Contains(s.HoldMenus.Form.Last, name) || s.HoldMenus.Form.Current != "design" {
					t.Fatal("wrong original session")
				}
				if s.HoldMenus.Form.Rows[1].ContextOpen {
					t.Fatal("confirmed menu remained open")
				}
				if s.HoldMenus.Preview.Last != "" {
					t.Fatal("document result leaked into preview")
				}
				tt.Release(r.X+r.W/2, r.Y+r.H/2)
				mustClick(t, tt, menuCopy("zh-Hans", "HoldDisabled"))
				source := s.HoldMenus.Form.source("zh-Hans")
				if !strings.Contains(source, "Disabled: true, HoldDuration: 600 * time.Millisecond") {
					t.Fatal("usage ignores disabled or duration")
				}
				if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(c *ui.Context){\n"+source+"\n}", 0); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
