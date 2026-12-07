package gallery

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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
	source     string
	start      time.Time
	clock      stageClock
	group      card.ToolGroupState
	rows       map[string]*sessionRowState
	approval   commandApprovalReplay
	files      fileHistoryReader
	fileDrawer toolCallFileDrawer
}

// Order is independent of event arrival and the active locale. Mixed shell
// scripts remain commands; structured reads and searches have their own lens.
var groupCategoryOrder = [...]string{"approval", "thought", "read", "search", "edit", "command", "mcp", "media", "other"}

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
	case "ApprovalRequest":
		return "approval"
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

func (i *sessionItem) groupFilterPriority() card.ToolGroupFilterPriority {
	if i.Type == "ApprovalRequest" {
		if i.Status == "pending" || i.Status == "waiting" {
			return card.ToolGroupFilterPending
		}
		return card.ToolGroupFilterCompleted
	}
	stopped, _ := stoppedToolOutcome(i.Status)
	if i.Status == "failed" || (i.Exit != nil && *i.Exit != 0 && stopped == "") {
		return card.ToolGroupFilterFailed
	}
	if sessionRunning(i.Status) {
		return card.ToolGroupFilterRunning
	}
	return card.ToolGroupFilterCompleted
}

func groupFilters(locale string, entries []sessionEntry) []card.ToolGroupFilter {
	counts := make(map[string]int)
	priorities := make(map[string]card.ToolGroupFilterPriority)
	for j := range entries {
		cat := entries[j].Item.groupCategory()
		counts[cat]++
		if p := entries[j].Item.groupFilterPriority(); p > priorities[cat] {
			priorities[cat] = p
		}
	}
	var filters []card.ToolGroupFilter
	for _, id := range groupCategoryOrder {
		if n := counts[id]; n > 0 {
			filters = append(filters, card.ToolGroupFilter{
				ID:       id,
				Label:    galleryText(locale, "callGroupFilter_"+id),
				Count:    n,
				Priority: priorities[id],
			})
		}
	}
	return filters
}

func groupHeader(c *ui.Context, events []sessionEntry, settled bool, prefs *toolCallIconSettings) (card.ToolCallOptions, string) {
	var totals groupCounts
	for i := range events {
		totals.add(&events[i].Item)
	}
	return totals.header(c, settled, prefs)
}

type groupCounts struct{ calls, thoughts, failures, running int }

func (g *groupCounts) add(item *sessionItem) {
	if sessionRunning(item.Status) {
		g.running++
	}
	if item.Type == "Reasoning" {
		g.thoughts++
		return
	}
	if item.Type == "ApprovalRequest" {
		return
	}
	g.calls++
	if item.groupFilterPriority() == card.ToolGroupFilterFailed {
		g.failures++
	}
}

func (g groupCounts) header(c *ui.Context, settled bool, prefs *toolCallIconSettings) (card.ToolCallOptions, string) {
	countText := galleryText(c.Locale(), "callGroupCount", map[string]any{"count": g.calls})
	if g.calls == 0 && g.thoughts > 0 {
		countText = galleryText(c.Locale(), "callGroupThoughts", map[string]any{"count": g.thoughts})
	}
	if g.running > 0 {
		countText = galleryText(c.Locale(), "callGroupRunning", map[string]any{"count": g.running}) + " · " + countText
	}
	var failureText string
	if g.failures > 0 {
		failureText = galleryText(c.Locale(), "callGroupFailures", map[string]any{"count": g.failures})
	}
	status := "callInventoryRecorded"
	if g.failures > 0 {
		status = "callSessionFailure"
	} else if g.running > 0 {
		status = "callBusy"
	} else if settled {
		status = "callDone"
	}
	return card.ToolCallOptions{Name: galleryText(c.Locale(), "callGroupName"), Icon: icons.Layers(), IconColor: prefs.colorForCategory(c, "system"), BusyIconAccent: prefs.busyIconAccentEnabled(),
		Summary: countText, ExpandedSummary: countText, Status: galleryText(c.Locale(), status),
		Failed: g.failures > 0, Succeeded: settled && g.running == 0 && g.failures == 0, HideStatusText: true, Busy: g.running > 0}, failureText
}

const groupArrivalStep = 1600 * time.Millisecond

// The directory example shortens the gaps between calls. Each started
// command still finishes after its recorded duration, even across arrivals.
func directoryGroupStage(elapsed time.Duration) (items []sessionEntry, following bool, next time.Duration) {
	recording := groupRecording[1 : len(groupRecording)-1]
	beat := int(elapsed / groupArrivalStep)
	following = beat >= len(recording)
	items = slices.Clone(recording[:min(1+beat, len(recording))])
	if !following {
		next = groupArrivalStep - elapsed%groupArrivalStep
	}
	for j, entry := range items {
		if entry.Item.Type != "CommandExecution" || entry.Started == nil || entry.Completed == nil {
			continue
		}
		duration := time.Duration(*entry.Completed-*entry.Started) * time.Millisecond
		remaining := time.Duration(j)*groupArrivalStep + duration - elapsed
		if remaining > 0 {
			items[j] = entry.runningCommand()
			if next == 0 || remaining < next {
				next = remaining
			}
		}
	}
	return items, following, next
}

func (d *executionGroupDemo) render(c *ui.Context, prefs *toolCallIconSettings, active bool) {
	if d.source == "" {
		d.source = "directory"
	}
	segmented.Segmented(c.Key("source"), &d.source, []segmented.SegmentOption{
		{ID: "directory", Label: galleryText(c.Locale(), "callGroupShort")},
		{ID: "parallel", Label: galleryText(c.Locale(), "callGroupParallel")},
		{ID: "navigation", Label: galleryText(c.Locale(), "callGroupLong")},
		{ID: "approval", Label: galleryText(c.Locale(), "callGroupApproval")},
		{ID: "files", Label: galleryText(c.Locale(), "callGroupFileHistory")},
	}, segmented.Options{Size: button.Small, Label: galleryText(c.Locale(), "callSessionSource"),
		OnChange: func(id string) { *d = executionGroupDemo{source: id} },
	}).AlignSelf(ui.Center)
	if d.source == "files" {
		d.files.render(c, prefs)
		return
	}
	frame := d.clock.toolFrame(c, active)
	now := frame.now
	if d.start.IsZero() {
		d.start = now
		d.rows = make(map[string]*sessionRowState)
	}
	elapsed := max(time.Duration(0), now.Sub(d.start))
	var items []sessionEntry
	var following bool
	var next time.Duration
	var reveals []string
	directory := d.source == "directory"
	switch d.source {
	case "approval":
		items = []sessionEntry{groupRecording[4], groupRecording[5]}
		if d.approval.outcome != "" {
			m := inventoryMaterials["callHeadPermission"]
			id := "request/" + m.Execution.Item.ID
			items = append(items, sessionEntry{Item: sessionItem{ID: id, Type: "ApprovalRequest", Status: d.approval.outcome}})
			if d.approval.outcome == "pending" {
				reveals = []string{id}
			}
			if d.approval.outcome == "approved" {
				items = append(items, *m.Execution)
			}
		}
	case "navigation":
		items, following = navigationReview, true
	case "parallel":
		items, next = parallelCommandStage(elapsed)
	default:
		items, following, next = directoryGroupStage(elapsed)
	}
	if next > 0 {
		frame.after(c, next)
	}
	ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Gap(10).Children(func() {
		if directory {
			groupRecording[0].Item.renderMessage(c)
		}
		reading := d.approval.request.open || d.approval.execution.open
		for _, row := range d.rows {
			reading = reading || row.open
		}
		header, failureText := groupHeader(c, items, next == 0, prefs)
		if len(reveals) > 0 {
			header.Status, header.Attention, header.Succeeded = galleryText(c.Locale(), "callWaiting"), true, false
		}
		card.ToolGroup(c.Key(d.source), &d.group, card.ToolGroupOptions{Style: prefs.selectedGroupStyle(), Header: header, FailureText: failureText, RevealIDs: reveals,
			Filters: groupFilters(c.Locale(), items), FilterLabel: galleryText(c.Locale(), "callGroupCategories"), MoreLabel: galleryText(c.Locale(), "callGroupMore"),
			FollowingText: following, Reading: reading, Rows: func() {
				nameWidth := sessionToolNameWidth(c)
				for j := range items {
					entry := &items[j]
					if !d.group.Includes(entry.Item.ID, entry.Item.groupCategory()) {
						continue
					}
					if d.source == "approval" {
						m := inventoryMaterials["callHeadPermission"]
						if entry.Item.Type == "ApprovalRequest" {
							d.approval.renderRequest(c, nameWidth, m, &d.approval.request, false, prefs)
							continue
						}
						if entry.Item.ID == m.Execution.Item.ID {
							d.approval.renderExecution(c, nameWidth, m, prefs)
							continue
						}
					}
					id := entry.Item.ID
					row := d.rows[id]
					if row == nil {
						row = &sessionRowState{}
						d.rows[id] = row
					}
					node := entry.renderRowWithFileOpener(c, row, nameWidth, prefs, d.fileDrawer.openTarget)
					// Animate newly arriving receipts only. Revisiting or manually
					// reopening the group restores existing rows in place.
					if directory && !following && j == len(items)-1 && elapsed%groupArrivalStep < 180*time.Millisecond && !motion.Reduced(c, false) {
						node.Transition(ui.ElementTransition{Duration: 160 * time.Millisecond,
							Enter: &ui.Motion{Y: -4, Opacity: .18, Collapse: true}})
					}
				}
			}})
		if d.source == "navigation" {
			return
		}
		if directory && following {
			paragraph := groupRecording[len(groupRecording)-1].Item.renderMessage(c)
			if !reading && !motion.Reduced(c, false) {
				paragraph.Transition(ui.ElementTransition{Duration: 210 * time.Millisecond, Ease: ui.EaseInOut,
					Colors: true, Enter: &ui.Motion{Opacity: .22}})
			}
		}
		ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
			if d.source == "approval" && d.approval.outcome == "" {
				button.Button(c.Key("request"), galleryText(c.Locale(), "callGroupRequest"), button.Options{Icon: icons.Shield(), Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(func() { d.approval = commandApprovalReplay{outcome: "pending", request: sessionRowState{open: true}} })
				return
			}
			button.Button(c.Key("replay"), galleryText(c.Locale(), "callGroupReplay"), button.Options{
				Icon: icons.RotateCcw(), Style: button.Style{Size: button.Small, Variant: button.Quiet},
			}).OnClick(func() { *d = executionGroupDemo{source: d.source} })
		})
		d.fileDrawer.render(c)
	})
}
