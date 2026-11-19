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
	ui.Row(c).FillWidth().MinWidth(0).Gap(10).AlignItems(ui.Stretch).Children(func() {
		ui.Box(c).Width(2).Radius(1).Background(t.Accent.Mix(t.Border, .68)).AccessHidden(true)
		ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
			ui.Text(c, galleryText(c.Locale(), "callPlanModeFocus")).FontSize(13).FontWeight(600).TextColor(t.Text)
			ui.Text(c, galleryText(c.Locale(), "callPlanModeExit")).FontSize(12).TextColor(t.TextMuted)
			ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(8).Padding(3, 0, 0).Children(func() {
				ui.Text(c, m.Agent).Font("monospace").FontSize(11).TextColor(t.TextMuted).Background(t.Text.Alpha(.055)).Radius(4).Padding(1, 5)
				if m.Time.Created != 0 {
					ui.Text(c, time.UnixMilli(m.Time.Created).UTC().Format("2006-01-02 15:04 UTC")).FontSize(11).TextColor(t.TextMuted)
				}
			})
		})
	})
}
