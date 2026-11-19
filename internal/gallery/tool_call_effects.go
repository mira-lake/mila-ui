package gallery

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/taskcard"
)

type executionEffectsDemo struct {
	active   string
	until    time.Time
	dispatch taskcard.State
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
			{"callHeadTaskName", "", nil},
		} {
			name := galleryText(c.Locale(), effect.name)
			busy := on && d.active == effect.name
			status := "callEffectIdle"
			if busy {
				status = "callBusy"
			}
			ui.Row(c.Key(effect.name)).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Children(func() {
					if effect.name == "callHeadTaskName" {
						record := inventoryMaterials["callHeadTask"]
						taskcard.Card(c, &d.dispatch, taskcard.Options{Attempt: *record.Dispatch, ToolName: name,
							Observation: taskcard.Observation{Phase: taskcard.Dispatched}, Labels: taskLabels(c.Locale()), ReduceMotion: !busy})
						return
					}
					card.ToolCall(c, nil, card.ToolCallOptions{Name: name, Icon: effect.icon, Summary: galleryText(c.Locale(), effect.caption),
						Status: galleryText(c.Locale(), status), Busy: busy, HideStatusText: true, CompactionField: effect.name == "callHeadCompactName",
						RetryField: effect.name == "callHeadRetryName", RecapBeam: effect.name == "callHeadRecapName"})
				})
				label := galleryText(c.Locale(), "callEffectPlay", map[string]any{"name": name})
				button.IconButton(c, label, icons.Play(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).Tooltip(label).OnClick(func() {
					d.active, d.until = effect.name, time.Time{}
					if effect.name == "callHeadTaskName" {
						d.dispatch = taskcard.State{Expanded: d.dispatch.Expanded}
					}
				})
			})
		}
	})
}
