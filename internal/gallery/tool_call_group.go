package gallery

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func (i *sessionItem) hasProse() bool {
	if i.Type == "AgentMessage" {
		for _, part := range i.Content {
			if strings.TrimSpace(part.Text) != "" {
				return true
			}
		}
	}
	return false
}

// Keep every captured event between these two paragraphs, including the
// public reasoning summary after the fourth tool receipt.
var groupRecording = func() []sessionEntry {
	for start, e := range directorySession {
		if e.Line != 1463 || !e.Item.hasProse() {
			continue
		}
		for i := start + 1; i < len(directorySession) && directorySession[i].Turn == e.Turn; i++ {
			if directorySession[i].Item.hasProse() {
				return directorySession[start : i+1]
			}
		}
	}
	panic("missing recorded execution stage")
}()

type executionGroupDemo struct {
	start time.Time
	group card.ToolGroupState
	rows  map[string]*sessionRowState
}

func groupHeader(c *ui.Context, events []sessionEntry, settled bool) card.ToolCallOptions {
	count, failures := 0, 0
	for _, e := range events {
		if e.Item.Type == "Reasoning" {
			continue
		}
		count++
		if e.Item.Status == "failed" || (e.Item.Exit != nil && *e.Item.Exit != 0) {
			failures++
		}
	}
	countText := galleryText(c.Locale(), "callGroupCount", map[string]any{"count": count})
	summary := countText
	if failures > 0 {
		summary += " · " + galleryText(c.Locale(), "callGroupFailures", map[string]any{"count": failures})
	}
	status := "callBusy"
	if settled {
		status = "callDone"
	}
	return card.ToolCallOptions{Name: galleryText(c.Locale(), "callGroupName"), Icon: icons.Layers(),
		Summary: summary, ExpandedSummary: countText, Status: galleryText(c.Locale(), status),
		Succeeded: settled, HideStatusText: true, Busy: !settled}
}

func (d *executionGroupDemo) render(c *ui.Context) {
	now := c.Now()
	if d.start.IsZero() {
		d.start = now
		d.rows = make(map[string]*sessionRowState)
	}
	// Recorded receipts retain their order, content and durations. Only the
	// gallery's arrival intervals are paced for a single reading pass.
	const step = 1600 * time.Millisecond
	elapsed := max(time.Duration(0), now.Sub(d.start))
	items := groupRecording[1 : len(groupRecording)-1]
	beat := int(elapsed / step)
	shown := min(1+beat, len(items))
	following := beat >= len(items)
	if !following && !c.WindowHidden() {
		c.After(step - elapsed%step)
	}
	ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Gap(10).Children(func() {
		groupRecording[0].Item.renderMessage(c)
		reading := false
		for _, row := range d.rows {
			reading = reading || row.open
		}
		card.ToolGroup(c.Key("stage"), &d.group, card.ToolGroupOptions{Header: groupHeader(c, items[:shown], following),
			FollowingText: following, Reading: reading, Rows: func() {
				for j := range shown {
					entry := &items[j]
					id := entry.Item.ID
					row := d.rows[id]
					if row == nil {
						row = &sessionRowState{}
						d.rows[id] = row
					}
					node := entry.renderRow(c, row, 92)
					// Animate newly arriving receipts only. Revisiting or manually
					// reopening the group restores existing rows in place.
					if !following && j == shown-1 && elapsed%step < 180*time.Millisecond && !c.Preferences().ReduceMotion {
						node.Transition(ui.ElementTransition{Duration: 160 * time.Millisecond,
							Enter: &ui.Motion{Y: -4, Opacity: .18, Collapse: true}})
					}
				}
			}})
		if following {
			paragraph := groupRecording[len(groupRecording)-1].Item.renderMessage(c)
			if !reading && !c.Preferences().ReduceMotion {
				paragraph.Transition(ui.ElementTransition{Duration: 210 * time.Millisecond, Ease: ui.EaseInOut,
					Colors: true, Enter: &ui.Motion{Opacity: .22}})
			}
		}
		ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
			button.Button(c.Key("replay"), galleryText(c.Locale(), "callGroupReplay"), button.ButtonOptions{
				Icon: icons.RotateCcw(), Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet},
			}).OnClick(func() { *d = executionGroupDemo{} })
		})
	})
}
