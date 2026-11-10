package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestG13SettingsNativeResourcesNativeBuild(t *testing.T) {
	for _, w := range []int{1280, 390} {
		for _, dark := range []bool{false, true} {
			d := NewSettingsNativeResourcesDemo()
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(dark)); ui.Column(c).Fill().Children(func() { d.View(c) }) }, w, 844)
			tt.Frame()
			tt.Frame()
			if len(d.Host.Pending) != 0 {
				t.Fatal("render submitted work")
			}
		}
	}
}

func TestG13CatalogPageAndOriginalOwnerRetained(t *testing.T) {
	d := NewSettingsNativeResourcesDemo()
	kind := mila.NativeSkill
	c := d.Model.Categories[kind]
	first := c.Rows[0]
	c.Page.Next()
	if c.Rows[0].Ref == first.Ref {
		t.Fatal("page reused same rows")
	}
	c.Catalog = true
	c.Page.Page = 1
	d.applyPage(kind)
	if c.Rows[0].Installed != "未安装" {
		t.Fatal("catalog confused installation")
	}
	if d.Installed[kind][0] != first {
		t.Fatal("navigation disposed original")
	}
	d.Scenario = "目录失败保旧"
	d.applyPage(kind)
	if c.Status.Error == "" || len(c.Rows) == 0 {
		t.Fatal("failure erased prior catalog")
	}
}
