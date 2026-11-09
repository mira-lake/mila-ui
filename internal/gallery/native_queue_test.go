package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestNativeQueueDemo(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, w := range []int{390, 1280} {
			d := newNativeQueueDemo()
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(dark)); d.View(c) }, w, 900)
			if err := tt.Click("核对原生条目"); err != nil {
				t.Fatal(err)
			}
			if d.Last == "" {
				t.Fatal("no native intent")
			}
			shot(t, tt, fmt.Sprintf("g04-native-%d-%v", w, dark))
		}
	}
}
