package gallery

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestSystemSettingsActualContainerAndContent(t *testing.T) {
	for page, label := range map[int]string{74: "创建新工作树", 75: "立即清理 / 重新执行", 76: "应用凭据", 77: "开始检测"} {
		for _, width := range []int{1280, 390} {
			s := New()
			s.Page = page
			s.Dark = width == 1280
			tt := ui.NewTester(s.View, width, 844)
			a, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || a.Bounds.W <= 0 || a.Bounds.H <= 0 {
				t.Fatal("not registered", page, width)
			}
			var actual float32
			switch page {
			case 74:
				actual = s.SettingsWorkspace.Host.Width
			case 75:
				actual = s.SettingsStorage.Host.Width
			case 76:
				actual = s.SettingsAccess.Host.Width
			case 77:
				actual = s.SettingsAbout.Host.Width
				if s.SettingsAbout.Appearance != s.Appearance {
					t.Fatal("menu appearance diverged")
				}
			}
			if actual <= 0 || actual >= float32(width) {
				t.Fatal("not actual bounded parent", page, width, actual)
			}
		}
	}
}
