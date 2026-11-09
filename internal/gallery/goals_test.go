package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestG02GoalsDemo(t *testing.T) {
	for _, w := range []int{1280, 390} {
		for _, dark := range []bool{false, true} {
			d := newGoalsDemo()
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(dark))
				ui.Column(c).Fill().Padding(mila.SpaceControl).Gap(mila.SpaceControl).Children(func() { d.View(c) })
			}, w, 844)
			if e := tt.Click("创建 / 编辑稿"); e != nil {
				t.Fatal(e)
			}
			d.State.Draft.Body = "保留稿"
			if e := tt.Click("返回详情"); e != nil {
				t.Fatal(e)
			}
			if d.State.Draft.Body != "保留稿" || d.State.Editing {
				t.Fatal("return lost draft")
			}
			tt.Key(0, ui.KeyEscape)
			if e := tt.Click("创建 / 编辑稿"); e != nil {
				t.Fatal(e)
			}
			if d.State.Draft.Body != "保留稿" {
				t.Fatal("reopen lost draft")
			}
		}
	}
}
