package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestG08OperationConsumer(t *testing.T) {
	d := newOperationFeedbackDemo()
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(false)); d.View(c) }, 390, 844)
	mustClick(t, tt, "清除本机历史提示")
	if d.State.ClearTotal != 1 || len(d.Intents) != 1 {
		t.Fatal("partial batch lost remainder")
	}
	shot(t, tt, "g08-operation-partial")
}
