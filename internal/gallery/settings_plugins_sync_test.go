package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestG13SettingsPluginsSyncNativeBuild(t *testing.T) {
	for _, w := range []int{1280, 390} {
		for _, dark := range []bool{false, true} {
			d := NewSettingsPluginsSyncDemo()
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(dark)); ui.Column(c).Fill().Children(func() { d.View(c) }) }, w, 844)
			tt.Frame()
			tt.Frame()
			if len(d.Host.Pending) != 0 {
				t.Fatal("render submitted work")
			}
		}
	}
}
