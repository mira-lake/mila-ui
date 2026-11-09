package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestPendingQueueDemo(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, w := range []int{390, 1280} {
			d := newPendingQueueDemo()
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(dark)); d.View(c) }, w, 900)
			if err := tt.Click("立即发送整组"); err != nil {
				t.Fatal(err)
			}
			if d.Last == "" {
				t.Fatal("no original intent")
			}
			shot(t, tt, fmt.Sprintf("g04-queue-%d-%v", w, dark))
		}
	}
}
