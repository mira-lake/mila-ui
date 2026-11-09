package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestG08RuntimeConsumer(t *testing.T) {
	d := newRuntimeDemo()
	d.State.Expanded = map[string]bool{"shared": true, "unmapped": true}
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(false)); d.View(c) }, 390, 844)
	d.sample(true)
	tt.Frame()
	if d.State.SampledAt != "合成采样 01:00:00" || len(d.State.Rows) != 3 {
		t.Fatal("failed sample replaced rows")
	}
	_ = tt.Click("结束此进程")
	if len(d.Intents) != 0 {
		t.Fatal("stale sample ended resource")
	}
	shot(t, tt, "g08-runtime-failed")
}
