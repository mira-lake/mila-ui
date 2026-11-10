package gallery

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Exercise the rendered consumer: a wide window must leave room outside the
// form, while narrowing it must keep both the field and native popup usable.
func TestComponentMeasures(t *testing.T) {
	for _, dark := range []bool{false, true} {
		var wideSelectWidth float32
		for _, width := range []int{390, 900, 1280, 1440, 1920} {
			for _, page := range []int{8, 65} {
				t.Run(fmt.Sprintf("page%d-dark%v-%d", page, dark, width), func(t *testing.T) {
					s := New()
					s.ComponentsOnly, s.Dark, s.Page = true, dark, page
					tt := ui.NewTester(s.View, width, 900)
					label := "动作 object-a"
					if page == 65 {
						label = "简体中文"
					}
					r, ok := tt.Find(label)
					if page == 65 {
						// Find(label) identifies the text inside the native Select.
						// Measure the trigger itself, including its padding/chevron.
						selectInfo, found := tt.AccessByRole(ui.RolePopUpButton, "界面语言")
						if !found {
							t.Fatal("native language Select trigger missing")
						}
						r, ok = selectInfo.Bounds, true
					}
					if !ok || r.X < 0 || r.W <= 0 || r.X+r.W > float32(width) {
						t.Fatalf("%s outside available width: %+v", label, r)
					}
					if info, visible := tt.Find("当前组件"); visible && r.X+r.W > info.X {
						t.Fatalf("example overlaps its contextual information: %+v", r)
					}
					t.Logf("%s: x=%v width=%v right=%v", label, r.X, r.W, r.X+r.W)
					shot(t, tt, fmt.Sprintf("measure-page%d-dark%v-%d", page, dark, width))
					if page == 65 {
						// Both larger viewports have room for the capped form
						// beside navigation and usage; 1280 must compress it.
						if width == 1440 {
							wideSelectWidth = r.W
						}
						if width == 1920 && r.W != wideSelectWidth {
							t.Fatalf("form grew beyond its content cap: 1440=%v 1920=%v", wideSelectWidth, r.W)
						}
						// Use the measured native trigger: both the toolbar and
						// the static field label can display the same language.
						tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
						if err := tt.Click("English"); err != nil {
							t.Fatal(err)
						}
						if s.SettingsGeneral.Model.Language.Value != "English" || len(s.SettingsGeneral.Host.Pending) != 1 {
							t.Fatal("bounded form lost the original native selection/write intent")
						}
					}
				})
			}
		}
	}
}
