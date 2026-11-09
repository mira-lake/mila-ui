package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestChaptersGallerySizesAndRemoveOnlyMarker(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, w := range []int{1280, 390} {
			d := newChapters()
			h := 900
			if w == 390 {
				h = 844
			}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(dark))
				ui.Column(c).Fill().Padding(mila.SpaceControl).Children(func() { d.View(c) })
			}, w, h)
			shot(t, tt, fmt.Sprintf("chapters-dark%v-%d", dark, w))
			if err := tt.Click("编辑章节"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			shot(t, tt, fmt.Sprintf("chapters-edit-dark%v-%d", dark, w))
			if len(d.State.Drafts) != 1 {
				t.Fatal("draft")
			}
			for _, draft := range d.State.Drafts {
				draft.Title = ""
			}
			if err := tt.Click("保存章节"); err != nil {
				t.Fatal(err)
			}
			if !tt.HasText("标题不能为空") {
				t.Fatal("blank accepted")
			}
			if err := tt.Click("移除章节标记"); err != nil {
				t.Fatal(err)
			}
			if len(d.Entries) != 9 || d.Entries[1].Ref.Chapter != "" || d.Entries[5].Title != "同名章节" {
				t.Fatal("removed round/same name")
			}
		}
	}
}
