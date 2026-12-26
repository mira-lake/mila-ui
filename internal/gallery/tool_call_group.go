package gallery

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	clock      toolReplayClock
	group      *card.ToolGroupState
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
	for _, p := range i.Parsed[1:] {
		if p.Type != first {
			return "command"
		}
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

func groupHeader(locale string, events []sessionEntry, settled bool, prefs *toolCallIconSettings) (card.ToolCallOptions, string) {
	var totals groupCounts
	for i := range events {
		totals.add(&events[i].Item)
	}
	return totals.header(locale, settled, prefs)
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

func (g groupCounts) header(locale string, settled bool, prefs *toolCallIconSettings) (card.ToolCallOptions, string) {
	countText := galleryText(locale, "callGroupCount", map[string]any{"count": g.calls})
	if g.calls == 0 && g.thoughts > 0 {
		countText = galleryText(locale, "callGroupThoughts", map[string]any{"count": g.thoughts})
	}
	if g.running > 0 {
		countText = galleryText(locale, "callGroupRunning", map[string]any{"count": g.running}) + " · " + countText
	}
	var failureText string
	if g.failures > 0 {
		failureText = galleryText(locale, "callGroupFailures", map[string]any{"count": g.failures})
	}
	status := "callInventoryRecorded"
	if g.failures > 0 {
		status = "callSessionFailure"
	} else if g.running > 0 {
		status = "callBusy"
	} else if settled {
		status = "callDone"
	}
	return card.ToolCallOptions{Name: prop.Str(galleryText(locale, "callGroupName")), Icon: icons.Layers(), BusyIconAccent: prefs.readBusyAccent,
		Summary: prop.Str(countText), ExpandedSummary: prop.Str(countText), Status: prop.Str(galleryText(locale, status)),
		Failed: prop.Flag(g.failures > 0), Succeeded: prop.Flag(settled && g.running == 0 && g.failures == 0), HideStatusText: prop.True, Busy: prop.Flag(g.running > 0)}, failureText
}

const groupArrivalStep = 1600 * time.Millisecond

// The directory example shortens the gaps between calls. Each started
// command still finishes after its recorded duration, even across arrivals.
func directoryGroupStage(elapsed time.Duration) (items []sessionEntry, following bool, next time.Duration) {
	recording := groupRecording[1 : len(groupRecording)-1]
	beat := int(elapsed / groupArrivalStep)
	following = beat >= len(recording)
	prefix := recording[:min(1+beat, len(recording))]
	items = make([]sessionEntry, len(prefix))
	copy(items, prefix)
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

type executionStage struct {
	items     []sessionEntry
	following bool
	next      time.Duration
	reveals   []string
}

func (d *executionGroupDemo) stage(elapsed time.Duration) executionStage {
	var items []sessionEntry
	var following bool
	var next time.Duration
	var reveals []string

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
	return executionStage{items, following, next, reveals}
}

func (d *executionGroupDemo) ensureOpenForStyleComparison() {
	if d.source == "files" {
		if !ui.Untrack(d.files.group.IsOpen) {
			d.files.group.SetOpen(true)
		}
		return
	}
	if d.group != nil && !ui.Untrack(d.group.IsOpen) {
		d.group.SetOpen(true)
	}
}

func (d *executionGroupDemo) render(prefs *toolCallIconSettings, active bool) {
	c := ui.Current()
	if d.source == "" {
		d.source = "directory"
	}
	run := ui.NewSignal(0)
	reset := func(id string) { *d = executionGroupDemo{source: id}; run.Set(run.Peek() + 1) }
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(780), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
		segmented.Segmented(ui.NewSignal(d.source), func() []segmented.SegmentOption {
			locale := c.Locale()
			return []segmented.SegmentOption{
				{ID: "directory", Label: galleryText(locale, "callGroupShort")},
				{ID: "parallel", Label: galleryText(locale, "callGroupParallel")},
				{ID: "navigation", Label: galleryText(locale, "callGroupLong")},
				{ID: "approval", Label: galleryText(locale, "callGroupApproval")},
				{ID: "files", Label: galleryText(locale, "callGroupFileHistory")},
			}
		}, segmented.Options{Size: button.Small, Label: liveGallery("callSessionSource"),
			OnChange: reset,
		}).Style(s.AlignSelf(s.Center))
		if prefs != nil {
			renderToolStyleSelectors(prefs, d.ensureOpenForStyleComparison)
		}
	})
	ui.DynamicOn(run.Get, func(_ int) { d.renderSource(prefs, active, func() { reset(d.source) }) })
}

func (d *executionGroupDemo) renderSource(prefs *toolCallIconSettings, active bool, replay func()) {
	c := ui.Current()
	if d.source == "files" {
		d.files.render(prefs)
		return
	}
	frame := d.clock.toolFrame(active)
	now := frame.now()
	if d.start.IsZero() {
		d.start = now
		d.rows = make(map[string]*sessionRowState)
	}

	directory := d.source == "directory"
	if d.group == nil {
		d.group = &card.ToolGroupState{}
	}
	state := d.group
	stage := ui.NewSignal(&executionStage{})
	tick := frame.drive(func(now time.Time, _ bool) time.Duration {
		data := d.stage(max(time.Duration(0), now.Sub(d.start)))
		stage.Set(new(data))
		return data.next
	})
	approval := d.approval.status()
	if d.source == "approval" {
		ui.Watch(approval.Get, func(_, _ string) { tick() })
	}
	type heading struct {
		head    card.ToolCallOptions
		failure string
	}
	var curSummary heading
	summaryVer := memoVersion(func() bool {
		locale := c.Locale()
		data := *stage.Get()
		head, failure := groupHeader(locale, data.items, data.next == 0, prefs)
		if len(data.reveals) > 0 {
			head.Status, head.Attention, head.Succeeded = prop.Str(galleryText(locale, "callWaiting")), prop.True, prop.False
		}
		curSummary = heading{head, failure}
		return true
	})
	summary := func() heading { summaryVer.Get(); return curSummary }
	header := toolReceipt(func() card.ToolCallOptions { return summary().head })
	opens := map[string]*ui.Signal[bool]{}
	disclosure := func(id string) *ui.Signal[bool] {
		if opens[id] == nil {
			if row := d.rows[id]; row != nil {
				opens[id] = toolOpen(&row.open)
			} else {
				opens[id] = ui.NewSignal(false)
			}
		}
		return opens[id]
	}
	reading := func() bool {
		entries := stage.Get().items
		if toolOpen(&d.approval.request.open).Get() || toolOpen(&d.approval.execution.open).Get() {
			return true
		}
		for _, entry := range entries {
			if disclosure(entry.Item.ID).Get() {
				return true
			}
		}
		return false
	}
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(780), s.MinWidth(0), s.Gap(10)).Children(func() {
		if directory {
			groupRecording[0].Item.renderMessage()
		}
		following := func() bool { return stage.Get().following }
		prefs.mountToolGroup("system", state, card.ToolGroupOptions{
			Header:      header,
			FailureText: func() string { return summary().failure },
			RevealIDs:   func() []string { return stage.Get().reveals },
			Filters:     func() []card.ToolGroupFilter { return groupFilters(c.Locale(), stage.Get().items) },
			FilterLabel: liveGallery("callGroupCategories"), MoreLabel: liveGallery("callGroupMore"),
			FollowingText: following, Reading: reading,
			Rows: func() {
				ui.DynamicOn(c.Locale, func(locale string) {
					width := sessionToolNameWidth(locale)
					// Defer a folded transcript until it is first opened. Keep its rows
					// mounted through the closing animation and any later disclosure.
					mounted := ui.NewSignal(ui.Untrack(state.IsOpen))
					ui.Watch(state.IsOpen, func(open, _ bool) {
						if open {
							mounted.Set(true)
						}
					})
					ui.For(func() []int {
						if !mounted.Get() {
							return nil
						}
						var rows []int
						for i, entry := range stage.Get().items {
							if state.Includes(entry.Item.ID, entry.Item.groupCategory()) {
								rows = append(rows, i)
							}
						}
						return rows
					}, intKey, func(j int) {
						data := *stage.Peek()
						entry := data.items[j]
						id := entry.Item.ID
						if d.source == "approval" {
							m := inventoryMaterials["callHeadPermission"]
							if entry.Item.Type == "ApprovalRequest" {
								d.approval.renderRequest(width, m, &d.approval.request, false, prefs)
								return
							}
							if id == m.Execution.Item.ID {
								d.approval.renderExecution(width, m, prefs)
								return
							}
						}
						row := d.rows[id]
						if row == nil {
							row = &sessionRowState{open: disclosure(id)}
							d.rows[id] = row
						}
						node := row.renderEntry(func() sessionEntry { return stage.Get().items[j] }, width, prefs, d.fileDrawer.openTarget)
						if directory && !data.following && j == len(data.items)-1 && frame.now().Sub(d.start)%groupArrivalStep < 180*time.Millisecond && !motion.Reduced().Peek() {
							node.Style(s.Enter(s.Y(-4), s.Opacity(.18), s.Collapse(true)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}}))
						}
					})
				})
			}})
		if d.source == "navigation" {
			return
		}
		if directory {
			ui.Show(following, func() {
				paragraph := groupRecording[len(groupRecording)-1].Item.renderMessage()
				if !ui.Untrack(reading) && !motion.Reduced().Peek() {
					paragraph.Style(s.Enter(s.Opacity(.22)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 210 * time.Millisecond, Ease: ui.EaseInOut}}))
				}
			})
		}
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			ui.Show(func() bool { return approval.Get() == "" && d.source == "approval" }, func() {
				button.Button(liveGallery("callGroupRequest"), button.Options{Icon: icons.Shield, Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(d.approval.requestApproval)
			}, func() {
				button.Button(liveGallery("callGroupReplay"), button.Options{Icon: icons.RotateCcw, Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(replay)
			})
		})
		d.fileDrawer.render()
	})
}
