package gallery

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
)

type executionEffectsDemo struct {
	active string
	until  time.Time
}

func (d *executionEffectsDemo) render(c *ui.Context) {
	now := c.Now()
	if d.active != "" && d.until.IsZero() {
		d.until = now.Add(6 * time.Second)
	}
	on := now.Before(d.until)
	if on && !c.WindowHidden() {
		c.After(d.until.Sub(now))
	}
	ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Gap(7).Children(func() {
		for _, effect := range []struct {
			name, caption string
			icon          *ui.SVG
		}{
			{"callCommand", "callEffectOutline", icons.Terminal()},
			{"callHeadCompactName", "callEffectFold", icons.Layers()},
			{"callHeadRetryName", "callEffectWave", icons.RotateCw()},
			{"callHeadRecapName", "callEffectBeam", icons.BookOpenText()},
		} {
			name := galleryText(c.Locale(), effect.name)
			busy := on && d.active == effect.name
			status := "callEffectIdle"
			if busy {
				status = "callBusy"
			}
			ui.Row(c.Key(effect.name)).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Children(func() {
					card.ToolCall(c, nil, card.ToolCallOptions{Name: name, Icon: effect.icon, Summary: galleryText(c.Locale(), effect.caption),
						Status: galleryText(c.Locale(), status), Busy: busy, HideStatusText: true, CompactionField: effect.name == "callHeadCompactName",
						RetryField: effect.name == "callHeadRetryName", RecapBeam: effect.name == "callHeadRecapName"})
				})
				label := galleryText(c.Locale(), "callEffectPlay", map[string]any{"name": name})
				button.IconButton(c, label, icons.Play(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).Tooltip(label).OnClick(func() {
					d.active, d.until = effect.name, time.Time{}
				})
			})
		}
	})
}
