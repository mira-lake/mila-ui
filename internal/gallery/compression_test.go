package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestCompressionGalleryAllPhases(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, w := range []int{1280, 390} {
			d := newCompression()
			h := 900
			if w == 390 {
				h = 844
			}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(dark))
				ui.Scroll(c).Fill().Children(func() { ui.Column(c).Padding(mila.SpaceControl).FillWidth().Children(func() { d.View(c) }) })
			}, w, h)
			if err := tt.Click("减少动画"); err != nil {
				t.Fatal(err)
			}
			if !d.Reduced {
				t.Fatal("reduced motion")
			}
			shot(t, tt, fmt.Sprintf("compression-dark%v-%d", dark, w))
		}
	}
}
