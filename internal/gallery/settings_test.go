package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func settingsTester(s *State, w, h int) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(s.Dark)); s.settings(c, float32(w), w < 720) }, w, h)
}
func clickSettings(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}
func TestSettingsTargetsAndWait(t *testing.T) {
	s := New()
	s.Page = 24
	d := s.Settings[0]
	tt := settingsTester(s, 1050, 900)
	clickSettings(t, tt, "搜索设置或关键词")
	tt.Type("正文")
	clickSettings(t, tt, "模拟字段等待")
	clickSettings(t, tt, "正文")
	if d.Page != "document" || !d.Location.Pending || d.Arrivals != 0 {
		t.Fatalf("selection/wait %+v", d)
	}
	clickSettings(t, tt, "字段准备完成")
	if d.Location.Pending || d.Arrivals != 1 || !tt.Focused("正文") {
		t.Fatalf("arrival=%d pending=%v focus=%v", d.Arrivals, d.Location.Pending, tt.Focused("正文"))
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("真实编辑稿")
	tt.Scroll(1000, 800, 0, 500)
	tt.Frame()
	y := d.Scroll[1].Y
	if y <= 0 {
		t.Fatal("body not scrolled")
	}
	for range 4 {
		tt.Frame()
	}
	if d.Arrivals != 1 || d.Scroll[1].Y != y {
		t.Fatal("repeat build relocated")
	}
	// Clear through native SearchField Escape before using a different target.
	clickSettings(t, tt, "搜索设置或关键词")
	tt.Key(0, ui.KeyEscape)
	if d.Query != "" {
		t.Fatal("search Escape did not clear")
	}
	clickSettings(t, tt, "外观小页")
	clickSettings(t, tt, "独立正文小页")
	if d.Scroll[1].Y != y || d.Body != "真实编辑稿" {
		t.Fatalf("page lost edit/scroll %q %v -> %v", d.Body, y, d.Scroll[1].Y)
	}
	// Revisit original native editor and undo its real typing.
	tt.Scroll(1000, 300, 0, -2000)
	tt.Frame()
	clickSettings(t, tt, "正文")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.Body == "真实编辑稿" {
		t.Fatal("original undo history lost")
	}
}
func TestSettingsNarrowAndCopy(t *testing.T) {
	s := New()
	s.Page = 24
	d := s.Settings[0]
	tt := settingsTester(s, 1050, 900)
	clickSettings(t, tt, "示例名称")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("宽窄保稿")
	clickSettings(t, tt, "容器内窄布局")
	clickSettings(t, tt, "设置目录")
	clickSettings(t, tt, "独立正文小页")
	clickSettings(t, tt, "正文")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("独立编辑稿")
	clickSettings(t, tt, "保存正文")
	clickSettings(t, tt, "正文失败回执")
	if d.BodySave != mila.SaveFailed || d.Body != "独立编辑稿" || d.Name != "宽窄保稿" {
		t.Fatal("failure changed other editor")
	}
	clickSettings(t, tt, "设置目录")
	clickSettings(t, tt, "外观小页")
	clickSettings(t, tt, "容器内窄布局")
	if d.NameSave == mila.Saving {
		clickSettings(t, tt, "名称失败回执")
	}
	clickSettings(t, tt, "示例名称")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.SetClipboard("")
	tt.Key(ui.Ctrl, ui.KeyC)
	if tt.Clipboard() != "宽窄保稿" {
		t.Fatalf("fresh copy=%q", tt.Clipboard())
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.Name == "宽窄保稿" {
		t.Fatal("undo lost across container and page changes")
	}
}
func TestSettingsConditionalInput(t *testing.T) {
	s := New()
	s.Page = 25
	d := s.Settings[1]
	tt := settingsTester(s, 900, 900)
	clickSettings(t, tt, "子字段")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("子项编辑")
	for _, label := range []string{"启用从属设置", "父项已知", "父项只读", "依赖可用"} {
		clickSettings(t, tt, label)
		info, ok := tt.AccessByRole(ui.RoleTextField, "子字段")
		if !ok || !info.Disabled {
			t.Fatalf("%s did not disable child %+v", label, info)
		}
		clickSettings(t, tt, "子字段")
		tt.Type("不应输入")
		for range 8 {
			tt.Key(0, ui.KeyTab)
			if tt.Focused("子字段") {
				t.Fatal("disabled child entered by Tab")
			}
		}
		if d.Child != "子项编辑" {
			t.Fatal("disabled input changed")
		}
		clickSettings(t, tt, label)
	}
	clickSettings(t, tt, "子字段")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.Child == "子项编辑" {
		t.Fatal("condition removed original editor")
	}
}
func TestSettingsThemesWidths(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, w := range []int{1280, 390} {
			for _, page := range []int{24, 25} {
				t.Run(fmt.Sprintf("%v-%d-%d", dark, w, page), func(t *testing.T) {
					s := New()
					s.Dark = dark
					s.Page = page
					tt := ui.NewTester(s.View, w, 844)
					shot(t, tt, fmt.Sprintf("settings-%v-%d-%d", dark, w, page))
					if _, ok := tt.Find("设置目录"); !ok && w == 390 {
						t.Fatal("missing recovery")
					}
				})
			}
		}
	}
}
