package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderStoryProse(c *ui.Context, key string, text narrativeText, live bool, elapsed time.Duration) time.Duration {
	if live {
		if visible, typing, next := text.at(elapsed); typing {
			t := c.Theme()
			ui.RichText(c.Key(key),
				ui.Span{Text: visible},
				ui.Span{Text: "|", Weight: 600, Color: t.Focus.Alpha(.82)},
			).FillWidth().MinWidth(0).FontSize(15).LineHeight(1.55)
			return next
		}
	}
	ui.Text(c.Key(key), text.full).FillWidth().MinWidth(0).FontSize(15).LineHeight(1.55)
	return 0
}

func storyRowEnterTransition(c *ui.Context, row ui.Element, fresh bool) {
	if fresh && !motion.Reduced(c, false) {
		row.Transition(ui.ElementTransition{
			Duration: 150 * time.Millisecond,
			Enter:    &ui.Motion{Y: -4, Opacity: .18, Collapse: true},
		})
	}
}

// renderToolCallStory replays the recorded session on the compressed clock.
func renderToolCallStory(c *ui.Context, story *toolCallStoryDemo, prefs *toolCallIconSettings, active bool) {
	t := c.Theme()
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	root := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(780).Gap(14)
	if story == nil {
		story = ui.Local(root, "story-state", func() toolCallStoryDemo { return toolCallStoryDemo{} })
	}
	story.ensureInit()

	if prefs == nil {
		prefs = ui.Local(root, "story-prefs", func() toolCallIconSettings { return toolCallIconSettings{} })
	}
	prefs.ensureInit()

	script := narrativePlayback()

	// Advance the deterministic timeline clock at the selected speed.
	frame := story.clock.toolFrame(c, active)
	story.stepClock(frame.now, frame.active)

	// Human-decision gates stop the clock where the real turn waited: the
	// recorded question and the inserted approval request. Clamp elapsed to the
	// gate timestamp while waiting so high-speed ticks never leak downstream
	// prose or a typing caret below an unanswered blocking decision.
	var nextWakeup time.Duration
	blockingWait := false
	if script.question >= 0 && !story.answered && story.elapsed >= script.events[script.question].At {
		if story.question.phase == questionHistory {
			story.question = questionReplay{phase: questionPending, open: true, noReplay: true}
		}
		if story.question.phase == questionDelivered || story.question.phase == questionSkipped {
			story.answered = true
			story.playing = true
		} else {
			story.elapsed = script.events[script.question].At
			story.playing = false
			story.lastTick = time.Time{}
			blockingWait = true
		}
	}
	if script.approval >= 0 {
		a := &script.events[script.approval]
		if story.elapsed >= a.At && story.decision == "" {
			if story.approval.outcome == "" {
				story.approval = commandApprovalReplay{outcome: "pending", request: sessionRowState{open: true}}
			}
			if story.approval.outcome != "approved" && story.approval.outcome != "denied" {
				story.elapsed = a.At
				story.playing = false
				story.lastTick = time.Time{}
				blockingWait = true
			}
		}
		if story.decision == "" && (story.approval.outcome == "approved" || story.approval.outcome == "denied") {
			story.decision = story.approval.outcome
			story.playing = true
			story.lastTick = time.Time{}
			if story.decision == "denied" {
				// A denial ends the stage where the recorded reply began.
				story.elapsed = script.events[script.final].At - 200
			} else {
				story.elapsed = a.At
			}
		}
	}
	if story.playing && story.elapsed >= script.endAt {
		story.playing = false
		story.lastTick = time.Time{}
	}

	nameWidth := story.nameWidth.measure(c)
	groupStyle := prefs.selectedGroupStyle()

	root.Children(func() {
		// Compact live comparison & playback control bar synchronized with
		// ToolCall-07 & localStorage: card and group framing on the left,
		// speed and transport on the right.
		ui.Row(c.Key("controls")).FillWidth().MinWidth(0).Wrap().Gap(8).Padding(8, 10).Radius(theme.TokensOf(c).Radius.Panel).
			Background(t.Surface.Alpha(.30)).Border(1, t.Border.Alpha(.52)).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Row(c.Key("styles")).MinWidth(0).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				segmented.Segmented(c.Key("card-style"), &prefs.cardStyle, []segmented.SegmentOption{
					{ID: "outlined", Label: text("callStyleOutlined")},
					{ID: "quiet", Label: text("callStyleQuiet")},
					{ID: "soft", Label: text("callStyleSoft")},
				}, segmented.Options{
					Size:     button.Small,
					Label:    text("callStyleCardSection"),
					OnChange: func(string) { prefs.savePersisted() },
				})
				segmented.Segmented(c.Key("group-style"), &prefs.groupStyle, []segmented.SegmentOption{
					{ID: "contained", Label: text("callStyleContained")},
					{ID: "separated", Label: text("callStyleSeparated")},
				}, segmented.Options{
					Size:     button.Small,
					Label:    text("callStyleGroupSection"),
					OnChange: func(string) { prefs.savePersisted() },
				})
			})
			ui.Row(c.Key("playback")).MinWidth(0).Wrap().Gap(4).AlignItems(ui.Center).Children(func() {
				segmented.Segmented(c.Key("speed"), &story.speed, []segmented.SegmentOption{
					{ID: narrativeSpeed1x, Label: "1×"},
					{ID: narrativeSpeed2x, Label: "2×"},
					{ID: narrativeSpeed4x, Label: "4×"},
					{ID: narrativeSpeed8x, Label: "8×"},
				}, segmented.Options{
					Size:  button.Small,
					Label: text("callStorySpeed"),
					// Switching speed rescales only future progression.
					OnChange: func(string) { story.lastTick = time.Time{} },
				})
				switch {
				case story.playing:
					pauseLabel, pauseIcon := text("callStoryPause"), icons.Pause()
					if story.paused {
						pauseLabel, pauseIcon = text("callStoryResume"), icons.Play()
					}
					button.Button(c.Key("toggle-pause"), pauseLabel, button.Options{
						Icon:  pauseIcon,
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() {
						story.paused = !story.paused
						story.lastTick = time.Time{}
					})
					button.Button(c.Key("skip-story"), text("callStorySkipToEnd"), button.Options{
						Icon:  icons.SkipForward(),
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() { story.skipToEnd() })
					button.Button(c.Key("reset-story"), text("callStoryReplay"), button.Options{
						Icon:  icons.RotateCcw(),
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() { story.replayFromStart() })
				case story.elapsed < script.endAt:
					tok := theme.TokensFor(t)
					ui.Row(c.Key("await-pill")).Padding(2, 7).Radius(4).Background(tok.Status.Warning.Surface).Border(1, tok.Status.Warning.Border).AlignItems(ui.Center).Children(func() {
						ui.Text(c, text("callStoryAwaitingInput")).FontSize(11).FontWeight(500).TextColor(tok.Status.Warning.Text)
					})
					button.Button(c.Key("skip-story"), text("callStorySkipToEnd"), button.Options{
						Icon:  icons.SkipForward(),
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() { story.skipToEnd() })
					button.Button(c.Key("reset-story"), text("callStoryReplay"), button.Options{
						Icon:  icons.RotateCcw(),
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() { story.replayFromStart() })
				default:
					button.Button(c.Key("reset-story"), text("callStoryReplayLive"), button.Options{
						Icon:  icons.RotateCcw(),
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).OnClick(func() { story.replayFromStart() })
				}
			})
		})

		for _, node := range script.nodes {
			switch node.kind {
			case narrativeNodeUser:
				if !story.arrived(script, node.event) {
					continue
				}
				speechbubble.Bubble(c, speechbubble.Options{
					Text:         script.userText(node.event, locale),
					Metadata:     galleryText(locale, "callStoryTurn", map[string]any{"turn": script.turnOf[node.event]}),
					Alignment:    speechbubble.End,
					MaxWidth:     640,
					PreviewLines: -1,
				})
			case narrativeNodeProse:
				if !story.arrived(script, node.event) {
					continue
				}
				e := &script.events[node.event]
				prose := script.prose(node.event, story.decision, locale)
				live := !blockingWait && story.elapsed < e.At+script.proseDur[node.event]
				if step := renderStoryProse(c, fmt.Sprintf("prose-%d", node.event), prose, live, time.Duration(story.elapsed-e.At)*time.Millisecond); step > 0 {
					nextWakeup = storyScheduleMin(nextWakeup, step)
				}
			case narrativeNodeSolo:
				if !story.arrived(script, node.event) {
					continue
				}
				story.renderSolo(c, script, node.event, nameWidth, prefs, &nextWakeup, frame)
			case narrativeNodeGroup:
				story.renderGroup(c, script, node.group, nameWidth, groupStyle, prefs, &nextWakeup)
			}
		}
		story.fileDrawer.render(c)
	})

	speed := time.Duration(narrativeSpeedValue(story.speed))
	if story.playing && !story.paused && frame.active {
		// Idle spans still schedule: the next future beat, the completion
		// boundary, or the finer live spans collected during the walk. A
		// short heartbeat keeps the clock frame-dense across long recorded
		// waits so no replay step ever depends on a distant timer.
		if nextWakeup == 0 {
			for i := range script.events {
				if script.events[i].At > story.elapsed {
					nextWakeup = time.Duration(script.events[i].At-story.elapsed) * time.Millisecond
					break
				}
			}
		}
		if nextWakeup == 0 && story.elapsed < script.endAt {
			nextWakeup = time.Duration(script.endAt-story.elapsed) * time.Millisecond
		}
		nextWakeup = storyScheduleMin(nextWakeup, narrativeHeartbeat)
		if nextWakeup > 0 {
			c.After(max(time.Millisecond, nextWakeup/speed))
		}
	}
}

// renderSolo renders top-level cards (compaction, recap, and standalone
// questions) outside execution groups.
func (d *toolCallStoryDemo) renderSolo(c *ui.Context, script *narrativeScript, idx int, nameWidth float32, prefs *toolCallIconSettings, nextWakeup *time.Duration, frame toolReplayFrame) {
	switch script.events[idx].Kind {
	case "compaction":
		d.renderCompaction(c, script, idx, nameWidth, prefs, nextWakeup, frame)
	case "recap":
		d.renderRecap(c, script, idx, nameWidth, prefs, nextWakeup, frame)
	case "question":
		material := script.questionMaterial(c.Locale())
		node := d.question.render(c, nameWidth, &material, prefs, frame)
		storyRowEnterTransition(c, node, d.elapsed-script.events[idx].At < 180 && d.playing)
	}
}

func (d *toolCallStoryDemo) renderGroup(c *ui.Context, script *narrativeScript, g *narrativeGroup, nameWidth float32, groupStyle card.ToolGroupStyle, prefs *toolCallIconSettings, nextWakeup *time.Duration) {
	d.scratchVisible = d.scratchVisible[:0]
	for _, i := range g.events {
		if d.arrived(script, i) {
			d.scratchVisible = append(d.scratchVisible, i)
		}
	}
	visible := d.scratchVisible
	if len(visible) == 0 {
		return
	}
	locale := c.Locale()

	if cap(d.scratchBusy) < len(visible) {
		d.scratchBusy = make([]bool, len(visible))
	} else {
		d.scratchBusy = d.scratchBusy[:len(visible)]
	}
	busy := d.scratchBusy
	running, failed, invocations, requests := 0, 0, 0, 0
	if d.scratchCounts == nil {
		d.scratchCounts = make(map[string]int, len(narrativeCategoryOrder))
	} else {
		clear(d.scratchCounts)
	}
	if d.scratchPriorities == nil {
		d.scratchPriorities = make(map[string]card.ToolGroupFilterPriority, len(narrativeCategoryOrder))
	} else {
		clear(d.scratchPriorities)
	}
	counts := d.scratchCounts
	priorities := d.scratchPriorities
	reading := false
	d.scratchRevealIDs = d.scratchRevealIDs[:0]
	for j, i := range visible {
		e := &script.events[i]
		cat := e.category()
		isBusy := d.busy(script, i)
		busy[j] = isBusy
		prio := card.ToolGroupFilterCompleted
		if isBusy {
			running++
			prio = card.ToolGroupFilterRunning
			span := script.events[i].At + max(script.busyDur[i], narrativeMinBusyMs) - d.elapsed
			tick := narrativeDefaultTick - (time.Duration(d.elapsed-script.events[i].At)*time.Millisecond)%narrativeDefaultTick
			*nextWakeup = storyScheduleMin(*nextWakeup, time.Duration(span)*time.Millisecond)
			*nextWakeup = storyScheduleMin(*nextWakeup, tick)
		}
		counts[cat]++
		if e.Kind == "approval" {
			requests++
		} else if e.countsTowardInvocations() {
			invocations++
		}
		reading = reading || d.row(narrativeRowID(script, i)).open
		if !isBusy && e.Item != nil {
			stopped, _ := stoppedToolOutcome(e.Item.Status)
			if e.Item.Status == "failed" || (e.Item.Exit != nil && *e.Item.Exit != 0 && stopped == "") {
				failed++
				prio = max(prio, card.ToolGroupFilterFailed)
			}
		}
		if e.Kind == "approval" {
			if d.decision == "" {
				d.scratchRevealIDs = append(d.scratchRevealIDs, "command-approval")
				prio = card.ToolGroupFilterPending
			}
			reading = reading || d.approval.request.open
		}
		if prio > priorities[cat] {
			priorities[cat] = prio
		}
	}
	revealIDs := d.scratchRevealIDs

	summary := galleryText(locale, "callGroupCount", map[string]any{"count": invocations})
	if invocations == 0 && requests > 0 {
		summary = galleryText(locale, "callGroupRequests", map[string]any{"count": requests})
	} else if invocations == 0 && counts["thought"] > 0 {
		summary = galleryText(locale, "callGroupThoughts", map[string]any{"count": counts["thought"]})
	}
	if running > 0 {
		summary = galleryText(locale, "callGroupRunning", map[string]any{"count": running}) + " · " + summary
	}
	following := g.following >= 0 && d.elapsed >= script.events[g.following].At
	status := "callInventoryRecorded"
	if running > 0 {
		status = "callBusy"
	} else if following {
		status = "callDone"
	}
	var failureText string
	if failed > 0 {
		failureText = galleryText(locale, "callGroupFailures", map[string]any{"count": failed})
	}

	state := d.group(g.id)
	header := card.ToolCallOptions{
		Name:            galleryText(locale, "callGroupName"),
		Icon:            icons.Layers(),
		IconColor:       prefs.colorForCategory(c, "system"),
		BusyIconAccent:  prefs.busyIconAccentEnabled(),
		Summary:         summary,
		ExpandedSummary: summary,
		Status:          galleryText(locale, status),
		Busy:            running > 0,
		Succeeded:       following && running == 0,
		HideStatusText:  true,
	}
	if len(revealIDs) > 0 {
		header.Status, header.Attention, header.Succeeded = galleryText(locale, "callWaiting"), true, false
	}
	d.scratchFilters = narrativeFilters(d.scratchFilters[:0], locale, counts, priorities)
	card.ToolGroup(c.Key(g.id), state, card.ToolGroupOptions{
		Style:         groupStyle,
		Header:        header,
		FailureText:   failureText,
		FollowingText: following,
		Reading:       reading,
		RevealIDs:     revealIDs,
		FilterLabel:   galleryText(locale, "callGroupCategories"),
		MoreLabel:     galleryText(locale, "callGroupMore"),
		Filters:       d.scratchFilters,
		Rows: func() {
			for j, i := range visible {
				e := &script.events[i]
				if !state.Includes(narrativeRowID(script, i), e.category()) {
					continue
				}
				d.renderGroupRow(c, script, i, busy[j], nameWidth, prefs, nextWakeup)
			}
		},
	})
}

func narrativeFilters(dst []card.ToolGroupFilter, locale string, counts map[string]int, priorities map[string]card.ToolGroupFilterPriority) []card.ToolGroupFilter {
	for _, id := range narrativeCategoryOrder {
		if n := counts[id]; n > 0 {
			dst = append(dst, card.ToolGroupFilter{
				ID:       id,
				Label:    galleryText(locale, "callGroupFilter_"+id),
				Count:    n,
				Priority: priorities[id],
			})
		}
	}
	return dst
}

func (d *toolCallStoryDemo) renderGroupRow(c *ui.Context, script *narrativeScript, idx int, busy bool, nameWidth float32, prefs *toolCallIconSettings, nextWakeup *time.Duration) {
	e := &script.events[idx]
	fresh := d.elapsed-e.At < 180
	switch {
	case e.Web != nil:
		d.renderWebRow(c, script, idx, busy, nameWidth, prefs, nextWakeup)
	case e.Kind == "plan":
		d.renderPlanRow(c, script, idx, busy, nameWidth, prefs, nextWakeup)
	case e.Kind == "approval":
		m := inventoryMaterials["callHeadPermission"]
		d.approval.renderRequest(c, nameWidth, m, &d.approval.request, false, prefs)
	default:
		entry := narrativeEntryView(script, idx, d.elapsed, busy, c.Locale())
		row := d.row(narrativeRowID(script, idx))
		node := entry.renderRowWithFileOpener(c, row, nameWidth, prefs, d.fileDrawer.openTarget)
		storyRowEnterTransition(c, node, fresh && d.playing)
	}
}

// narrativeEntryView projects one recorded event into the portable session
// shape. Busy rows keep their original receipt hidden while their live clock
// runs; think rows stream their recorded summary text.
func narrativeEntryView(script *narrativeScript, i int, elapsed int64, busy bool, locale string) sessionEntry {
	e := &script.events[i]
	item := e.Item
	if item == nil {
		item = script.synth[i]
	}
	entry := sessionEntry{Line: e.Line, Item: *item}
	if len(e.Think) > 0 {
		entry.Item.Summary = script.thinkSummary(i, locale)
	}
	if !busy {
		return entry
	}
	entry = entry.runningCommand()
	live := clampNarrativeMs(elapsed-e.At, narrativeMinBusyMs, narrativeBusyCapMs)
	entry.Item.Duration = &struct{ Secs, Nanos int64 }{live / 1000, (live % 1000) * 1e6}
	if prefixes := script.thinkPrefixSlice(i, locale); len(prefixes) > 0 {
		step := int(time.Duration(elapsed-e.At) * time.Millisecond / storyStreamTick)
		if step >= 0 && step < len(prefixes) {
			entry.Item.Summary = prefixes[step][:]
		}
	}
	entry.Item.Output = narrativePartialOutput(script.outputPrefixes[i], elapsed-e.At, script.busyDur[i])
	return entry
}

// The recorded web lookups read public chart references with the Codex web
// tool; the row keeps the opened targets and a fetched excerpt.
func (d *toolCallStoryDemo) renderWebRow(c *ui.Context, script *narrativeScript, idx int, busy bool, nameWidth float32, prefs *toolCallIconSettings, nextWakeup *time.Duration) {
	e := &script.events[idx]
	text := func(key string) string { return galleryText(c.Locale(), key) }
	row := d.row(narrativeRowID(script, idx))
	o := card.ToolCallOptions{
		Style:          prefs.selectedCardStyle(),
		NameWidth:      nameWidth,
		Name:           text("callHeadFetchName"),
		Icon:           icons.Link(),
		IconColor:      prefs.colorForCategory(c, "web"),
		BusyIconAccent: prefs.busyIconAccentEnabled(),
		Summary:        galleryText(c.Locale(), "callStoryWebFetch", map[string]any{"count": len(e.Web.Open)}),
		Status:         text("callDone"),
		Succeeded:      !busy,
	}
	if busy {
		o.Busy, o.HideStatusText = true, true
		o.Status = text("callBusy")
		if span := e.At + max(clampNarrativeMs(e.Web.Wall, narrativeMinBusyMs, 1500), narrativeMinBusyMs) - d.elapsed; span > 0 {
			*nextWakeup = storyScheduleMin(*nextWakeup, time.Duration(span)*time.Millisecond)
		}
	}
	o.Detail = func() {
		targets := "open:\n"
		for _, ref := range e.Web.Open {
			targets += "  - " + ref + "\n"
		}
		row.block(c, "input", text("callInputBlock"), "json", targets, false)
		if busy {
			toolCallNotice(c, text("callFeedbackBlock"), text("callGroupAwaitOutput"))
			return
		}
		row.block(c, "output", text("callFeedbackBlock"), "", e.Web.Output, false)
	}
	node := card.ToolCall(c.Key(narrativeRowID(script, idx)), &row.open, o)
	storyRowEnterTransition(c, node, d.elapsed-e.At < 180 && d.playing)
}

// Plan rows replay the recorded update_plan steps with the shared segmented
// progress ring and a retained per-invocation disclosure.
func (d *toolCallStoryDemo) renderPlanRow(c *ui.Context, script *narrativeScript, idx int, busy bool, nameWidth float32, prefs *toolCallIconSettings, nextWakeup *time.Duration) {
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }
	e := &script.events[idx]
	t := c.Theme()
	steps := script.planSteps(idx, locale)
	var previous toolPlanSteps
	if p := script.prevPlan[idx]; p >= 0 {
		previous = script.planSteps(p, locale)
	}
	row := d.row(fmt.Sprintf("plan-%d", idx))
	var mark func()
	if !busy {
		mark = toolCallPlanMark(c, steps.completed(), len(steps))
	}
	o := card.ToolCallOptions{
		Style:          prefs.selectedCardStyle(),
		NameWidth:      nameWidth,
		Name:           text("callPlanName"),
		Icon:           icons.ListTodo(),
		IconColor:      prefs.colorForCategory(c, "plan"),
		BusyIconAccent: prefs.busyIconAccentEnabled(),
		Summary:        steps.summary(locale, previous),
		Status:         ternaryStr(busy, text("callBusy"), text("callPlanRecorded")),
		HideStatusText: busy,
		Busy:           busy,
		Succeeded:      !busy,
		ResultMark:     mark,
		Detail:         func() { steps.render(c) },
	}
	if note := script.planNote(idx, locale); note != "" && !busy {
		o.Detail = func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
				steps.render(c)
				ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(.5)).AccessHidden(true)
				ui.Text(c, note).FontSize(12.5).LineHeight(1.5).TextColor(t.TextMuted)
			})
		}
	}
	node := card.ToolCall(c.Key(fmt.Sprintf("plan-%d", idx)), &row.open, o)
	storyRowEnterTransition(c, node, d.elapsed-e.At < 180 && d.playing)
}

// The compaction card shares Button-18's folding pixel field with the
// context-window action and replays its recorded interval locally.
func (d *toolCallStoryDemo) renderCompaction(c *ui.Context, script *narrativeScript, idx int, nameWidth float32, prefs *toolCallIconSettings, nextWakeup *time.Duration, frame toolReplayFrame) {
	e := &script.events[idx]
	if d.compactionRestart {
		d.compactionStart, d.compactionRestart = frame.now, false
	}
	replayElapsed := narrativeCompactionReplay
	replayRunning := false
	if !d.compactionStart.IsZero() {
		replayElapsed = min(narrativeCompactionReplay, frame.now.Sub(d.compactionStart))
		if replayElapsed >= narrativeCompactionReplay {
			d.compactionStart = time.Time{}
		} else {
			replayRunning = true
			frame.after(c, narrativeCompactionReplay-replayElapsed)
		}
	}
	running := d.busy(script, idx) || replayRunning
	if d.busy(script, idx) {
		if span := e.At + narrativeCompaction.Milliseconds() - d.elapsed; span > 0 {
			*nextWakeup = storyScheduleMin(*nextWakeup, time.Duration(span)*time.Millisecond)
		}
	}
	o := compactionOptions(c, nameWidth, e.Before, e.After, time.Duration(e.Real)*time.Millisecond, running, prefs, func() { d.compactionRestart = true })
	d.compactionReading.render(c.Key("compaction"), o)
}

// The closing /recap receipt comes from the shared inventory recording and
// replays its observed generating interval.
func (d *toolCallStoryDemo) renderRecap(c *ui.Context, script *narrativeScript, idx int, nameWidth float32, prefs *toolCallIconSettings, nextWakeup *time.Duration, frame toolReplayFrame) {
	e := &script.events[idx]
	m := inventoryMaterials["callHeadRecap"]
	text := func(key string) string { return galleryText(c.Locale(), key) }
	interval := time.Duration(e.Dur) * time.Millisecond
	if interval <= 0 {
		interval = time.Duration(e.Real) * time.Millisecond
	}
	if d.recapRestart {
		d.recapState, d.recapRestart = card.RecapState{}, false
		d.recapReplayUntil = frame.now.Add(interval)
	}
	replayRunning := frame.now.Before(d.recapReplayUntil)
	if replayRunning {
		frame.after(c, d.recapReplayUntil.Sub(frame.now))
	}
	running := d.busy(script, idx) || replayRunning
	if d.busy(script, idx) {
		if span := e.At + max(e.Dur, narrativeMinBusyMs) - d.elapsed; span > 0 {
			*nextWakeup = storyScheduleMin(*nextWakeup, time.Duration(span)*time.Millisecond)
		}
	}
	o := card.ToolCallOptions{
		Style:          prefs.selectedCardStyle(),
		NameWidth:      nameWidth,
		Name:           text("callHeadRecapName"),
		Icon:           icons.BookOpenText(),
		IconColor:      prefs.colorForCategory(c, "system"),
		BusyIconAccent: prefs.busyIconAccentEnabled(),
	}
	if running {
		o.Busy, o.HideStatusText = true, true
		o.Summary = text("callRecapGenerating")
		o.Status = text("callBusy")
	} else if m.recap != nil && strings.TrimSpace(m.recap.Summary) != "" {
		localized := m
		if !strings.HasPrefix(c.Locale(), "en") {
			rec := *m.recap
			rec.Summary = text("callStoryRecapSummary")
			rec.Next = text("callStoryRecapNext")
			localized.recap = &rec
		}
		o.Succeeded = true
		o.Status = text("callDone")
		o.Elapsed = toolCallElapsed(interval)
		setRecapDetail(c, &o, localized, func() { d.recapRestart = true })
	} else {
		o.Summary = text("callRecapMissing")
		o.Status = text("callDone")
		o.Succeeded = true
	}
	card.Recap(c.Key("story-recap"), &d.recapState, o)
}
