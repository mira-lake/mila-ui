package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
	"time"
)

func TestMessageFlowGalleryModesSizes(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, w := range []int{1280, 390} {
			t.Run(fmt.Sprintf("%v-%d", dark, w), func(t *testing.T) {
				d := newMessageFlow()
				h := 900
				if w == 390 {
					h = 844
				}
				scroll := ui.ScrollState{}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(mila.Theme(dark))
					ui.Scroll(c).Fill().TrackScroll(&scroll).Children(func() { ui.Column(c).Padding(mila.SpaceControl).FillWidth().Children(func() { d.View(c) }) })
				}, w, h)
				shot(t, tt, fmt.Sprintf("message-dark%v-%d", dark, w))
				if len(d.Flows[0].Rounds) != 9 || len(d.Flows[0].Rounds[8].Records) < 54 {
					t.Fatal("insufficient fixture")
				}
				for _, label := range []string{"normal", "verbose", "thinking", "每项结束归组", "下一正文归组", "不自动收起", "切换对象"} {
					if err := tt.Click(label); err != nil {
						t.Fatal(err)
					}
					tt.Advance(200 * time.Millisecond)
				}
				if d.Target != 1 {
					t.Fatal("object switch")
				}
				shot(t, tt, fmt.Sprintf("message-other-dark%v-%d", dark, w))
			})
		}
	}
}
