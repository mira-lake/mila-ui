package toolbar_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

// BenchmarkToolbarNarrow measures the public closed-toolbar frame when almost
// every item folds. Icon-only actions keep text measurement out of the sample.
func BenchmarkToolbarNarrow(b *testing.B) {
	icon := icons.Play()
	for _, count := range []int{64, 256, 1024} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			groups := make([]toolbar.Group, count/4)
			for i := range groups {
				groups[i].ID = fmt.Sprint(i)
				for j := range 4 {
					groups[i].Items = append(groups[i].Items, toolbar.Item{ID: fmt.Sprint(4*i + j), Label: "Run", Icon: icon})
				}
			}
			tt := ui.NewTester(func(c *ui.Context) {
				toolbar.Toolbar(c, nil, groups, toolbar.Options{Width: 76, ReduceMotion: true})
			}, 320, 240)
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
