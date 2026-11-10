package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestG02EnvironmentDemo(t *testing.T) {
	for _, w := range []int{1280, 390} {
		for _, dark := range []bool{false, true} {
			d := newEnvironmentDemo()
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(dark))
				ui.Column(c).Fill().Padding(mila.SpaceControl).Gap(mila.SpaceControl).Children(func() { d.View(c) })
			}, w, 844)
			if e := tt.Click("执行环境 · Codex · Builder · node-b"); e != nil {
				t.Fatal(e)
			}
			tt.Click("切换合成会话")
			if !d.Expanded || d.PreferenceChanges != 1 || d.Session != 1 {
				t.Fatal("preference reset")
			}
		}
	}
}
