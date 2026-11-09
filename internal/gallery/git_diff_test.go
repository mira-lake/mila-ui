package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestGitDiffDemo(t *testing.T) {
	for _, width := range []int{1280, 390} {
		for _, dark := range []bool{false, true} {
			d := newGitDiffDemo()
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(dark)); ui.Column(c).Fill().Children(func() { d.View(c) }) }, width, 844)
			if e := tt.Click("统一／并排"); e != nil {
				t.Fatal(e)
			}
			tt.Click("全部折叠")
			for _, f := range d.State.Files {
				if f.Open {
					t.Fatal("not collapsed")
				}
			}
			tt.Click("全部展开")
			tt.Frame()
		}
	}
}
