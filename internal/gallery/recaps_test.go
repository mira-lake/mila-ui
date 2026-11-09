package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestG02RecapsDemo(t *testing.T) {
	for _, w := range []int{1280, 390} {
		for _, dark := range []bool{false, true} {
			d := newRecapsDemo()
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(dark))
				ui.Column(c).Fill().Padding(mila.SpaceControl).Gap(mila.SpaceControl).Children(func() { d.View(c) })
			}, w, 844)
			if e := tt.Click("↓ 放入输入框"); e != nil {
				t.Fatal(e)
			}
			if d.Input != d.Snapshot.Suggestion || len(d.Attachments) != 1 || !tt.Focused("回顾所属正文") {
				t.Fatal("adopt/focus/attachments")
			}
			old := d.State.Ref
			if e := tt.Click("生成新回顾"); e != nil {
				t.Fatal(e)
			}
			if old.Event == d.State.Ref.Event || !d.Snapshot.Running {
				t.Fatal("new event")
			}
			tt.Click("生成新回顾")
			if d.Generated != 1 {
				t.Fatal("duplicate")
			}
		}
	}
}
