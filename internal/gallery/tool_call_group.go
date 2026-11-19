package gallery

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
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
	source string
	start  time.Time
	group  card.ToolGroupState
	rows   map[string]*sessionRowState
}

// Order is independent of event arrival and the active locale. Mixed shell
// scripts remain commands; structured reads and searches have their own lens.
var groupCategoryOrder = [...]string{"thought", "read", "search", "edit", "command", "mcp", "media", "other"}

func (i *sessionItem) commandCategory() string {
	if len(i.Parsed) == 0 {
		return "command"
	}
	first := i.Parsed[0].Type
	if slices.ContainsFunc(i.Parsed, func(p parsedSessionCommand) bool { return p.Type != first }) {
		return "command"
	}
	switch first {
	case "read":
		return "read"
	case "search", "list_files":
		return "search"
	default:
		return "command"
	}
}

func (i *sessionItem) groupCategory() string {
	switch i.Type {
	case "Reasoning":
		return "thought"
	case "CommandExecution":
		return i.commandCategory()
	case "FileChange":
		return "edit"
	case "McpToolCall":
		return "mcp"
	case "ImageView":
		return "media"
	default:
		return "other"
	}
}

func groupFilters(locale string, entries []sessionEntry) []card.ToolGroupFilter {
	counts := make(map[string]int)
	for j := range entries {
		counts[entries[j].Item.groupCategory()]++
	}
	var filters []card.ToolGroupFilter
	for _, id := range groupCategoryOrder {
		if n := counts[id]; n > 0 {
			filters = append(filters, card.ToolGroupFilter{ID: id, Label: galleryText(locale, "callGroupFilter_"+id), Count: n})
		}
	}
	return filters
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
	if d.source == "" {
		d.source = "directory"
	}
	segmented.Segmented(c.Key("source"), &d.source, []segmented.SegmentOption{
		{ID: "directory", Label: galleryText(c.Locale(), "callGroupShort")},
		{ID: "navigation", Label: galleryText(c.Locale(), "callGroupLong")},
	}, segmented.SegmentedOptions{Size: button.Small, Label: galleryText(c.Locale(), "callSessionSource"),
		OnChange: func(id string) { *d = executionGroupDemo{source: id} },
	}).AlignSelf(ui.Start)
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
	dense := d.source == "navigation"
	if dense {
		items = navigationReview
	}
	beat := int(elapsed / step)
	if dense {
		beat = len(items)
	}
	shown := min(1+beat, len(items))
	following := beat >= len(items)
	if !following && !c.WindowHidden() {
		c.After(step - elapsed%step)
	}
	ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Gap(10).Children(func() {
		if !dense {
			groupRecording[0].Item.renderMessage(c)
		}
		reading := false
		for _, row := range d.rows {
			reading = reading || row.open
		}
		card.ToolGroup(c.Key(d.source), &d.group, card.ToolGroupOptions{Header: groupHeader(c, items[:shown], following),
			Filters: groupFilters(c.Locale(), items[:shown]), FilterLabel: galleryText(c.Locale(), "callGroupCategories"), MoreLabel: galleryText(c.Locale(), "callGroupMore"),
			FollowingText: following, Reading: reading, Rows: func() {
				nameWidth := sessionToolNameWidth(c)
				for j := range shown {
					entry := &items[j]
					if selected := d.group.Filter(); selected != "" && selected != entry.Item.groupCategory() {
						continue
					}
					id := entry.Item.ID
					row := d.rows[id]
					if row == nil {
						row = &sessionRowState{}
						d.rows[id] = row
					}
					node := entry.renderRow(c, row, nameWidth)
					// Animate newly arriving receipts only. Revisiting or manually
					// reopening the group restores existing rows in place.
					if !following && j == shown-1 && elapsed%step < 180*time.Millisecond && !c.Preferences().ReduceMotion {
						node.Transition(ui.ElementTransition{Duration: 160 * time.Millisecond,
							Enter: &ui.Motion{Y: -4, Opacity: .18, Collapse: true}})
					}
				}
			}})
		if dense {
			return
		}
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
