package gallery

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// The OpenCode event records the destination agent and the switch time.
type recordedPlanMode struct {
	Agent string
	Time  struct{ Created int64 }
}

func (m recordedPlanMode) render(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, m.Agent).Font("monospace").FontSize(12).TextColor(t.Text).Background(t.Text.Alpha(.055)).Radius(4).Padding(1, 5)
		if m.Time.Created != 0 {
			ui.Box(c).Grow(1).AccessHidden(true)
			ui.Text(c, time.UnixMilli(m.Time.Created).UTC().Format("2006-01-02 15:04 UTC")).FontSize(11).FontFeatures("tnum").TextColor(t.TextMuted)
		}
	})
}
