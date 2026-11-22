package gallery

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/taskcard"
)

type executionEffectsDemo struct {
	clock  stageClock
	active string
	until  time.Time
}

func (d *executionEffectsDemo) render(c *ui.Context, prefs *toolCallIconSettings, active bool) {
	frame := d.clock.toolFrame(c, active)
	now := frame.now
	if d.active != "" && d.until.IsZero() {
		d.until = now.Add(6 * time.Second)
	}
	on := now.Before(d.until)
	if on {
		frame.after(c, d.until.Sub(now))
	}
	owner := ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Gap(7)
	dispatch := ui.Local(owner, "dispatch", func() taskcard.State { return taskcard.State{} })
	group := ui.Local(owner, "group", func() card.ToolGroupState { return card.ToolGroupState{} })
	owner.Children(func() {
		renderRows := func(contextReceipts bool) {
			for _, effect := range []struct {
				name, caption string
				icon          *ui.SVG
				category      string
			}{
				{"callCommand", "callEffectOutline", icons.Terminal(), "command"},
				{"callHeadCompactName", "callEffectFold", icons.Layers(), "system"},
				{"callHeadRetryName", "callEffectWave", icons.RotateCw(), "system"},
				{"callHeadRecapName", "callEffectBeam", icons.BookOpenText(), "system"},
				{"callHeadTaskName", "", nil, "agent"},
			} {
				if isContextReceipt(strings.TrimSuffix(effect.name, "Name")) != contextReceipts {
					continue
				}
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
							taskcard.Card(c, dispatch, taskcard.Options{Attempt: *record.Dispatch, ToolName: name, IconColor: prefs.colorForCategory(c.Theme(), effect.category), Style: prefs.selectedCardStyle(),
								Observation: taskcard.Observation{Phase: taskcard.Dispatched}, Labels: taskLabels(c.Locale()), ReduceMotion: !busy})
							return
						}
						card.ToolCall(c, nil, card.ToolCallOptions{Style: prefs.selectedCardStyle(), Name: name, Icon: effect.icon, IconColor: prefs.colorForCategory(c.Theme(), effect.category), Summary: galleryText(c.Locale(), effect.caption),
							Status: galleryText(c.Locale(), status), Busy: busy, HideStatusText: true, CompactionField: effect.name == "callHeadCompactName",
							RetryField: effect.name == "callHeadRetryName", RecapBeam: effect.name == "callHeadRecapName"})
					})
					label := galleryText(c.Locale(), "callEffectPlay", map[string]any{"name": name})
					button.IconButton(c, label, icons.Play(), button.Style{Variant: button.Quiet, Size: button.Small}).Tooltip(label).OnClick(func() {
						d.active, d.until = effect.name, time.Time{}
						if effect.name == "callHeadTaskName" {
							*dispatch = taskcard.State{Expanded: dispatch.Expanded}
						}
					})
				})
			}
		}
		card.ToolGroup(c.Key("effects"), group, card.ToolGroupOptions{
			Style:  prefs.selectedGroupStyle(),
			Header: card.ToolCallOptions{Name: galleryText(c.Locale(), "callGroupName"), Icon: icons.Layers(), Succeeded: true, HideStatusText: true},
			Rows:   func() { renderRows(false) },
		})
		renderRows(true)
	})
}
