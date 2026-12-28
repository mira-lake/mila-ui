package gallery

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/speechbubble"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

type storyTransport struct {
	playing, paused, waiting bool
	pending                  int
}
type storyProgress struct {
	elapsed   int64
	transport storyTransport
}
type storyClock = ui.Signal[*storyProgress]

func renderStoryProse(key string, text narrativeText, at int64, pos *storyClock) {
	visible := ui.NewMemo(func() string {
		p := *pos.Get()
		if !p.transport.playing || p.transport.waiting {
			return text.full
		}
		body, _, _ := text.at(time.Duration(p.elapsed-at) * time.Millisecond)
		return body
	})
	ui.Show(func() bool { return visible.Get() != text.full }, func() {
		ui.RichText(func() {
			ui.Text(visible.Get)
			ui.Text("|").Style(s.FontWeight(600), s.TextColor(s.Palette.Focus.Alpha(.82)))
		}).Key(key).Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(15), s.LineHeight(1.55))
	}, func() {
		ui.Text(text.full).Key(key).Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(15), s.LineHeight(1.55))
	})
}

func storyRowEnterTransition(row ui.Element, fresh bool) {
	if fresh && !motion.Reduced().Peek() {
		row.Style(s.Enter(s.Y(-4), s.Opacity(.18), s.Collapse(true)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond}}))
	}
}

func renderToolStyleSelectors(prefs *toolCallIconSettings, onStyleChange func()) {
	if prefs == nil {
		return
	}
	prefs.ensureInit()
	c := ui.Current()
	reduced := motion.Reduced()
	var pending *ui.Signal[string]
	if onStyleChange != nil {
		// Let the new group mount and establish visibility before expanding.
		pending = ui.NewSignal("")
		mount.KeyedString(pending.Get, func(style string) {
			if style != "" {
				mount.AfterFirstLayout(func() {
					pending.Set("")
					onStyleChange()
				})
			}
		})
	}
	handleChange := func(string) {
		prefs.savePersisted()
		if pending != nil {
			pending.Set("")
			onStyleChange()
		}
	}
	ui.Row().Key("styles").Style(s.MinWidth(0), s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
		segmented.Segmented(prefs.cardStyle, func() []segmented.SegmentOption {
			locale := c.Locale()
			return []segmented.SegmentOption{
				{ID: "outlined", Label: galleryText(locale, "callStyleOutlined")},
				{ID: "quiet", Label: galleryText(locale, "callStyleQuiet")},
				{ID: "soft", Label: galleryText(locale, "callStyleSoft")},
			}
		}, segmented.Options{
			Size:     button.Small,
			Label:    liveGallery("callStyleCardSection"),
			OnChange: handleChange,
		})
		segmented.Segmented(prefs.groupStyle, func() []segmented.SegmentOption {
			locale := c.Locale()
			return []segmented.SegmentOption{
				{ID: "contained", Label: galleryText(locale, "callStyleContained")},
				{ID: "separated", Label: galleryText(locale, "callStyleSeparated")},
			}
		}, segmented.Options{
			Size:  button.Small,
			Label: liveGallery("callStyleGroupSection"),
			OnChange: func(value string) {
				if pending == nil || reduced.Peek() {
					handleChange(value)
					return
				}
				prefs.savePersisted()
				pending.Set(value)
			},
		})
	})
}

func storyControlsRow() ui.Element {
	tok := theme.TokensOf()
	return ui.Row().Key("controls").Style(
		s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(theme.SpaceTight), s.Padding(theme.SpaceTight, 10),
		s.Radius(func() float32 { return tok.Get().Radius.Panel }), s.Background(s.Palette.Surface.Alpha(.30)),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border.Alpha(.52)), s.Align(s.Center), s.Justify(s.SpaceBetween),
	)
}

// Keep pause or the waiting indicator beside the count. When playback
// wraps, skip and replay stay together on the trailing line.
func renderQuestionStoryControls(pos *storyClock, prefs *toolCallIconSettings, settings, toggle, skip, replay func()) {
	const statusWidth, actionWidth = 192, 112
	storyControlsRow().Children(func() {
		renderToolStyleSelectors(prefs, nil)
		ui.Row().Style(s.MinWidth(0), s.Wrap(true), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(settings)
		ui.Row().Key("playback").Style(
			s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(theme.SpaceInline), s.Align(s.Center), s.Justify(s.End),
		).Children(func() {
			ui.Row().Style(
				s.Basis(statusWidth+theme.SpaceInline+actionWidth), s.Grow(1), s.MinWidth(0),
				s.MinHeight(button.Small.Height()), s.Gap(theme.SpaceInline), s.Align(s.Center),
			).Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(0)).Children(func() { renderQuestionStoryStatus(pos) })
				renderStoryToggle(pos, toggle, nil)
			})
			// Budget both actions even while only Replay live is visible.
			button.ActionGroup().Style(s.Basis(2*actionWidth+theme.SpaceInline), s.MinWidth(0), s.Justify(s.End)).Children(func() {
				renderStoryActions(pos, skip, replay, s.MinWidth(actionWidth), nil)
			})
		})
	})
}

func renderQuestionStoryStatus(pos *storyClock) {
	c := ui.Current()
	tok := theme.TokensOf()
	ui.DynamicOn(func() int {
		status := pos.Get().transport
		if status.playing && !status.paused && !status.waiting {
			return status.pending
		}
		return 0
	}, func(optionalPending int) {
		if optionalPending == 0 {
			return
		}
		optText := func() string {
			if optionalPending > 1 {
				return galleryText(c.Locale(), "callQuestionStoryRunningOptionalMany", map[string]any{"count": optionalPending})
			}
			return galleryText(c.Locale(), "callQuestionStoryRunningOptionalOne")
		}
		ui.Row().Key("running-optional-pill").Style(s.Padding(2, 7), s.Radius(func() float32 { return tok.Get().Radius.Control }), s.Gap(5), s.Background(func() s.Color { return tok.Get().Status.Neutral.Surface }), s.BorderWidth(1), s.BorderColor(func() s.Color { return tok.Get().Status.Neutral.Border }), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(theme.SpaceInline), s.Height(theme.SpaceInline), s.Radius(theme.RadiusPill), s.Background(func() s.Color { return tok.Get().Status.Info.Mark }), s.NoShrink(true))
			ui.Text(optText).Style(s.FontSize(func() float32 { return tok.Get().Typography.Micro }), s.FontWeight(500), paintutil.SecondaryText(tok))
		})
	})
}

func renderStoryControlsWithStyleChange(pos *storyClock, prefs *toolCallIconSettings, links *storyDecisions, onStyleChange, settings, toggle, skip, replay func()) {
	storyControlsRow().Children(func() {
		renderToolStyleSelectors(prefs, onStyleChange)
		ui.Row().Key("playback").Style(s.MinWidth(0), s.Wrap(true), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(func() {
			settings()
			renderStoryToggle(pos, toggle, links)
			renderStoryActions(pos, skip, replay, s.Attr{}, liveGallery("callStoryRecordedPath"))
		})
	})
}

func renderStoryToggle(pos *storyClock, toggle func(), links *storyDecisions) {
	tok := theme.TokensOf()
	mount.Keyed(func() storyTransport {
		status := pos.Get().transport
		status.pending = 0 // Changing the count must not replace a focused action.
		return status
	}, func(status storyTransport) {
		switch {
		case status.playing:
			pauseLabel, pauseIcon := liveGallery("callStoryPause"), icons.Pause()
			if status.paused {
				pauseLabel, pauseIcon = liveGallery("callStoryResume"), icons.Play()
			}
			button.Button(pauseLabel, button.Options{
				Icon:  func() *ui.SVG { return pauseIcon },
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).OnClick(toggle)
		case status.waiting:
			if links.renderJump() {
				return
			}
			ui.Row().Key("await-pill").Style(s.Padding(2, 7), s.Radius(func() float32 { return tok.Get().Radius.Control }), s.Background(func() s.Color { return tok.Get().Status.Warning.Surface }), s.BorderWidth(1), s.BorderColor(func() s.Color { return tok.Get().Status.Warning.Border }), s.Align(s.Center)).Children(func() {
				ui.Text(liveGallery("callStoryAwaitingInput")).Style(s.FontSize(func() float32 { return tok.Get().Typography.Micro }), s.FontWeight(500), s.TextColor(func() s.Color { return tok.Get().Status.Warning.Text }))
			})
		}
	})
}

func renderStoryActions(pos *storyClock, skip, replay func(), replayStyle s.Attr, skipHint prop.Text) {
	ui.DynamicOn(func() bool {
		status := pos.Get().transport
		return status.playing || status.waiting
	}, func(active bool) {
		if !active {
			button.Button(liveGallery("callStoryReplayLive"), button.Options{
				Icon: icons.RotateCcw, Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).Style(replayStyle).OnClick(replay)
			return
		}
		end := button.Button(liveGallery("callStorySkipToEnd"), button.Options{
			Icon: icons.SkipForward, Style: button.Style{Variant: button.Quiet, Size: button.Small},
		}).OnClick(skip)
		if skipHint != nil {
			end.Tooltip(skipHint)
		}
		button.Button(liveGallery("callStoryReplay"), button.Options{
			Icon: icons.RotateCcw, Style: button.Style{Variant: button.Quiet, Size: button.Small},
		}).Style(replayStyle).OnClick(replay)
	})
}

func (story *toolCallStoryDemo) advance(script *narrativeScript) bool {
	// Human-decision gates stop the clock where the real turn waited: the
	// recorded question and the inserted approval request. Clamp elapsed to the
	// gate timestamp while waiting so high-speed ticks never leak downstream
	// prose or a typing caret below an unanswered blocking decision.

	blockingWait := false
	if script.question >= 0 && !story.answered && story.elapsed >= script.events[script.question].At {
		if story.question.phase == questionHistory {
			story.question = questionReplay{phase: questionPending, open: ui.NewSignal(true), noReplay: true}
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
				story.approval.requestApproval()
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

	return blockingWait
}

// Use the next recorded boundary, including partial text and live clocks.
// Waiting for a person or pausing the transcript disarms the deadline.
func (d *toolCallStoryDemo) nextBeat(script *narrativeScript) time.Duration {
	delay := min(narrativeHeartbeat, time.Duration(script.endAt-d.elapsed)*time.Millisecond)
	for i := range script.events {
		e := &script.events[i]
		if e.At > d.elapsed {
			delay = storyScheduleMin(delay, time.Duration(e.At-d.elapsed)*time.Millisecond)
			break
		}
		elapsed := time.Duration(d.elapsed-e.At) * time.Millisecond
		busy := d.busy(script, i)
		if busy {
			remaining := time.Duration(max(script.busyDur[i], narrativeMinBusyMs))*time.Millisecond - elapsed
			// The two summary cards show fixed durations. Only their
			// completion, not every speed tick, changes the displayed row.
			if e.Kind != "recap" && e.Kind != "compaction" {
				remaining = min(remaining, narrativeDefaultTick-elapsed%narrativeDefaultTick)
			}
			delay = storyScheduleMin(delay, remaining)
		}
		if (len(e.Think) > 0 && busy) || elapsed.Milliseconds() < script.proseDur[i] {
			delay = storyScheduleMin(delay, storyStreamTick-elapsed%storyStreamTick)
		}
	}
	return max(time.Millisecond, delay/time.Duration(narrativeSpeedValue(d.speed)))
}

// The window may outlive the gallery. Unmount the whole story, including
// any local replay deadlines, as soon as its host closes.
func (s *State) showToolCallStory() {
	if s.storyVisible == nil {
		s.storyVisible = ui.NewSignal(!s.closed)
	}
	d, active := s.toolCallOwner(), s.documentStageActive()
	ui.Show(s.storyVisible, func() { renderToolCallStory(&d.story, &d.iconSettings, active) })
}

func (d *toolCallStoryDemo) ensureOpenGroupForStyleComparison(script *narrativeScript) {
	var first, firstMulti *toolcall.GroupState
	for _, node := range script.nodes {
		if node.kind != narrativeNodeGroup || node.group == nil {
			continue
		}
		arrived := 0
		for _, i := range node.group.events {
			if d.arrived(script, i) {
				arrived++
			}
		}
		if arrived == 0 {
			continue
		}
		st := d.group(node.group.id)
		if ui.Untrack(st.IsOpen) {
			return
		}
		if first == nil {
			first = st
		}
		if firstMulti == nil && arrived > 1 {
			firstMulti = st
		}
	}
	if firstMulti != nil {
		firstMulti.SetOpen(true)
	} else if first != nil {
		first.SetOpen(true)
	}
}

// renderToolCallStory replays the recorded session on the compressed clock.
func renderToolCallStory(story *toolCallStoryDemo, prefs *toolCallIconSettings, active bool) {
	c := ui.Current()

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(780), s.Gap(14))
	if story == nil {
		story = &toolCallStoryDemo{}
	}
	story.ensureInit()

	if prefs == nil {
		prefs = &toolCallIconSettings{}
	}
	prefs.ensureInit()

	script := narrativePlayback()

	run := ui.NewSignal(0)
	type storyKey struct {
		id     int
		locale string
	}
	root.Children(func() {
		ui.DynamicOn(func() storyKey { return storyKey{run.Get(), c.Locale()} }, func(k storyKey) {
			id, locale := k.id, k.locale
			text := func(key string) string { return galleryText(locale, key) }
			nameWidth := story.nameWidth.measure(locale)
			reset := func() { run.Set(id + 1) }
			frame := story.clock.toolFrame(active)
			story.lastTick = time.Time{}
			pos := ui.NewSignalFunc(&storyProgress{}, func(a, b *storyProgress) bool { return *a == *b })
			tick := frame.drive(func(now time.Time, on bool) time.Duration {
				story.stepClock(now, on)
				waiting := story.advance(script)
				pos.Set(&storyProgress{story.elapsed, storyTransport{playing: story.playing, paused: story.paused, waiting: waiting}})
				if !on || !story.playing || story.paused {
					return 0
				}
				story.lastTick = now
				return story.nextBeat(script)
			})
			ui.Watch(story.approval.status().Get, func(outcome, _ string) {
				if story.decision == "" && (outcome == "approved" || outcome == "denied") {
					tick()
				}
			})
			links := &storyDecisions{story: story, revealApproval: ui.NewSignal(false), jumping: ui.NewSignal(false)}
			if script.approvalGroup != "" {
				links.group = story.group(script.approvalGroup)
			}
			renderStoryControlsWithStyleChange(pos, prefs, links, func() {
				story.ensureOpenGroupForStyleComparison(script)
			}, func() {
				segmented.Segmented(ui.NewSignal(story.speed), []segmented.SegmentOption{
					{ID: narrativeSpeed1x, Label: "1×"},
					{ID: narrativeSpeed2x, Label: "2×"},
					{ID: narrativeSpeed4x, Label: "4×"},
					{ID: narrativeSpeed8x, Label: "8×"},
				}, segmented.Options{
					Size:  button.Small,
					Label: prop.Str(text("callStorySpeed")),
					// Switching speed rescales only future progression.
					OnChange: func(id string) { story.speed = id; story.lastTick = time.Time{}; tick() },
				})
			}, func() { story.paused = !story.paused; story.lastTick = time.Time{}; tick() }, func() { story.skipToEnd(); reset() }, func() { story.replayFromStart(); reset() })

			if story.recorded {
				ui.Text(liveGallery("callStoryRecordedPath")).Style(theme.TextRoleStyle(theme.TextCaption), s.Width(s.Fill), s.MinWidth(0), s.TextColor(s.Palette.TextMuted))
			}
			for _, node := range script.nodes {
				if node.kind == narrativeNodeGroup {
					story.renderGroup(locale, script, node.group, nameWidth, prefs, pos, links)
					continue
				}
				ui.Show(func() bool { _ = *pos.Get(); return story.arrived(script, node.event) }, func() {
					switch node.kind {
					case narrativeNodeUser:
						speechbubble.Bubble(speechbubble.Options{
							Text:         prop.Str(script.userText(node.event, locale)),
							Metadata:     prop.Str(galleryText(locale, "callStoryTurn", map[string]any{"turn": script.turnOf[node.event]})),
							Alignment:    speechbubble.End,
							MaxWidth:     640,
							PreviewLines: -1,
						})
					case narrativeNodeProse:
						renderStoryProse(fmt.Sprintf("prose-%d", node.event), script.prose(node.event, story.decision, locale), script.events[node.event].At, pos)
					case narrativeNodeSolo:
						story.renderSolo(locale, script, node.event, nameWidth, prefs, pos, frame, tick, links)
					}
				})
			}
			story.fileDrawer.render()
		})
	})
}

// renderSolo renders top-level cards (compaction, recap, and standalone
// questions) outside execution groups.
func (d *toolCallStoryDemo) renderSolo(locale string, script *narrativeScript, idx int, nameWidth float32, prefs *toolCallIconSettings, pos *storyClock, frame toolReplayFrame, tick func(), links *storyDecisions) {
	switch script.events[idx].Kind {
	case "compaction":
		d.renderCompaction(script, idx, nameWidth, prefs, pos, frame)
	case "recap":
		d.renderRecap(locale, script, idx, nameWidth, prefs, pos, frame)
	case "question":
		material := script.questionMaterial(locale)
		node := d.question.renderQuestion(nameWidth, &material, prefs, frame, tick).Ref(&links.question)
		storyRowEnterTransition(node, d.elapsed-script.events[idx].At < 180 && d.playing)
	}
}

func (d *toolCallStoryDemo) renderGroup(locale string, script *narrativeScript, g *narrativeGroup, nameWidth float32, prefs *toolCallIconSettings, pos *storyClock, links *storyDecisions) {
	// Header facts change only at arrivals, completions and decisions.
	type groupProgress struct {
		visible, finished int
		following         bool
		decision          string
	}
	var curProgress groupProgress
	var hasProgress bool
	progressVer := memoVersion(func() bool {
		p := *pos.Get()
		at := groupProgress{following: g.following >= 0 && p.elapsed >= script.events[g.following].At, decision: d.decision}
		for _, i := range g.events {
			if d.arrived(script, i) {
				at.visible++
				if !d.busy(script, i) {
					at.finished++
				}
			}
		}
		if !hasProgress || at != curProgress {
			curProgress, hasProgress = at, true
			return true
		}
		return false
	})
	progress := func() groupProgress { progressVer.Get(); return curProgress }
	ui.Show(func() bool { return progress().visible > 0 }, func() {
		state := d.group(g.id)
		type groupSnapshot struct {
			header    toolcall.Options
			failure   string
			revealIDs []string
			filters   []toolcall.GroupFilter
		}
		var curSnapshot groupSnapshot
		snapshotVer := memoVersion(func() bool {
			at := progress()
			running, failed, invocations, requests := 0, 0, 0, 0
			counts := make(map[string]int)
			priorities := make(map[string]toolcall.GroupFilterPriority)
			var revealIDs []string
			for _, i := range g.events {
				if !d.arrived(script, i) {
					continue
				}
				e := &script.events[i]
				cat := e.category()
				isBusy := d.busy(script, i)
				prio := toolcall.GroupFilterCompleted
				if isBusy {
					running++
					prio = toolcall.GroupFilterRunning
				}
				counts[cat]++
				if e.Kind == "approval" {
					requests++
				} else if e.countsTowardInvocations() {
					invocations++
				}
				if !isBusy && e.Item != nil {
					stopped, _ := stoppedToolOutcome(e.Item.Status)
					if e.Item.Status == "failed" || (e.Item.Exit != nil && *e.Item.Exit != 0 && stopped == "") {
						failed++
						prio = max(prio, toolcall.GroupFilterFailed)
					}
				}
				if e.Kind == "approval" {
					if d.decision == "" {
						revealIDs = append(revealIDs, narrativeRowID(script, i))
						prio = toolcall.GroupFilterPending
					}
				}
				if prio > priorities[cat] {
					priorities[cat] = prio
				}
			}

			summary := galleryText(locale, "callGroupCount", map[string]any{"count": invocations})
			if invocations == 0 && requests > 0 {
				summary = galleryText(locale, "callGroupRequests", map[string]any{"count": requests})
			} else if invocations == 0 && counts["thought"] > 0 {
				summary = galleryText(locale, "callGroupThoughts", map[string]any{"count": counts["thought"]})
			}
			if running > 0 {
				summary = galleryText(locale, "callGroupRunning", map[string]any{"count": running}) + " · " + summary
			}
			following := at.following
			status := "callInventoryRecorded"
			if running > 0 {
				status = "callBusy"
			} else if following {
				status = "callDone"
				if failed > 0 {
					status = "callStoryEndedWithFailures"
				}
			}
			var failureText string
			if failed > 0 {
				failureText = galleryText(locale, "callGroupFailures", map[string]any{"count": failed})
			}

			header := toolcall.Options{
				Name:           prop.Str(galleryText(locale, "callGroupName")),
				Icon:           icons.Layers(),
				BusyIconAccent: prefs.readBusyAccent,
				Summary:        prop.Str(summary),
				Status:         prop.Str(galleryText(locale, status)),
				Busy:           prop.Flag(running > 0),
				Succeeded:      prop.Flag(following && running == 0 && failed == 0),
				HideStatusText: prop.True,
			}
			if len(revealIDs) > 0 {
				header.Status, header.Attention, header.Succeeded = prop.Str(galleryText(locale, "callWaiting")), prop.True, prop.False
			} else if requests > 0 && invocations == 0 && at.decision == "denied" {
				header.Status, header.Succeeded = prop.Str(galleryText(locale, "callDenied")), prop.False
				header.HideStatusText = prop.False
				applyToolCallOutcome(&header, at.decision)
			}
			curSnapshot = groupSnapshot{header: header, failure: failureText, revealIDs: revealIDs, filters: narrativeFilters(locale, counts, priorities)}
			return true
		})
		snapshot := func() groupSnapshot { snapshotVer.Get(); return curSnapshot }
		header := toolReceipt(func() toolcall.Options { return snapshot().header })
		options := toolcall.GroupOptions{
			Header:        header,
			FailureText:   func() string { return snapshot().failure },
			FollowingText: func() bool { return progress().following },
			RevealIDs:     func() []string { return snapshot().revealIDs },
			Filters:       func() []toolcall.GroupFilter { return snapshot().filters },
			FilterLabel:   prop.Str(galleryText(locale, "callGroupCategories")),
			MoreLabel:     prop.Str(galleryText(locale, "callGroupMore")),
			Reading: func() bool {
				_ = progress()
				for _, i := range g.events {
					if !d.arrived(script, i) {
						continue
					}
					row := d.row(narrativeRowID(script, i))
					if script.events[i].Kind == "approval" {
						row = &d.approval.request
					}
					if toolOpen(&row.open).Get() {
						return true
					}
				}
				return false
			},
			Rows: func() {
				for _, i := range g.events {
					ui.Show(func() bool {
						at := progress()
						if !d.arrived(script, i) {
							return false
						}
						// Keep the reader's category choice and admit just the pending request.
						if i == script.approval && at.decision == "" && links.revealApproval.Get() {
							return true
						}
						return state.Includes(narrativeRowID(script, i), script.events[i].category())
					}, func() {
						d.renderGroupRow(locale, script, i, nameWidth, prefs, pos, links)
					})
				}
			},
		}
		if state == links.group {
			// During a jump the scroll range must include the full approval card
			// at first layout. Manual disclosure keeps its normal animation.
			theme.WithReducedMotion(links.jumping, func() { prefs.mountToolGroup("system", state, options) }).Style(s.Width(s.Fill), s.MinWidth(0))
			return
		}
		prefs.mountToolGroup("system", state, options)
	})
}

func narrativeFilters(locale string, counts map[string]int, priorities map[string]toolcall.GroupFilterPriority) []toolcall.GroupFilter {
	var dst []toolcall.GroupFilter
	for _, id := range narrativeCategoryOrder {
		if n := counts[id]; n > 0 {
			dst = append(dst, toolcall.GroupFilter{
				ID:       id,
				Label:    galleryText(locale, "callGroupFilter_"+id),
				Count:    n,
				Priority: priorities[id],
			})
		}
	}
	return dst
}

func (d *toolCallStoryDemo) renderGroupRow(locale string, script *narrativeScript, idx int, nameWidth float32, prefs *toolCallIconSettings, pos *storyClock, links *storyDecisions) {
	c := ui.Current()
	e := &script.events[idx]
	busy := ui.NewMemo(func() bool { _ = *pos.Get(); return d.busy(script, idx) })
	fresh := d.elapsed-e.At < 180
	switch {
	case e.Web != nil:
		d.renderWebRow(locale, script, idx, busy.Get, nameWidth, prefs)
	case e.Kind == "plan":
		d.renderPlanRow(locale, script, idx, busy.Get, nameWidth, prefs)
	case e.Kind == "approval":
		m := inventoryMaterials[e.Supplement]
		approval := liveGallery("callApprovalAllowedOnce")
		if d.recorded {
			approval = liveGallery("callStoryRecordedApproval")
		}
		d.approval.requestCard(nameWidth, m, &d.approval.request, false, prefs, approval).Ref(&links.approval)
	default:
		elapsed := ui.NewMemo(func() int64 {
			if !busy.Get() {
				return -1
			}
			return pos.Get().elapsed
		})
		row := d.row(narrativeRowID(script, idx))
		read := func() sessionEntry {
			ms := elapsed.Get()
			return narrativeEntryView(script, idx, ms, ms >= 0, c.Locale())
		}
		var node ui.Element
		if e.SupplementExec != "" {
			node = row.renderApprovedCommand(nameWidth, inventoryMaterials[e.SupplementExec], prefs, read)
		} else {
			node = row.renderEntry(read, nameWidth, prefs, d.fileDrawer.openTarget)
		}
		storyRowEnterTransition(node, fresh && d.playing)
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

func (d *toolCallStoryDemo) renderWebRow(locale string, script *narrativeScript, idx int, busy func() bool, nameWidth float32, prefs *toolCallIconSettings) {
	e := &script.events[idx]
	text := func(key string) string { return galleryText(locale, key) }
	row := d.row(narrativeRowID(script, idx))
	o := toolcall.Options{
		NameWidth:      nameWidth,
		Name:           prop.Str(text("callHeadFetchName")),
		Icon:           icons.Link(),
		BusyIconAccent: prefs.readBusyAccent,
		Summary:        prop.Str(galleryText(locale, "callStoryWebFetch", map[string]any{"count": len(e.Web.Open)})),
		Status:         func() string { return ternaryStr(busy(), text("callBusy"), text("callDone")) }, Busy: busy, HideStatusText: busy, Succeeded: func() bool { return !busy() },
	}
	o.Detail = func() {
		targets := "open:\n"
		for _, ref := range e.Web.Open {
			targets += "  - " + ref + "\n"
		}
		row.block("input", text("callInputBlock"), "json", targets, false)
		ui.Show(busy, func() {
			toolCallNotice(text("callFeedbackBlock"), text("callGroupAwaitOutput"))
		}, func() { row.block("output", text("callFeedbackBlock"), "", e.Web.Output, false) })
	}
	node := prefs.mountToolCall("web", toolOpen(&row.open), o)
	storyRowEnterTransition(node, d.elapsed-e.At < 180 && d.playing)
}

// Plan rows replay the recorded update_plan steps with the shared segmented
// progress ring and a retained per-invocation disclosure.
func (d *toolCallStoryDemo) renderPlanRow(locale string, script *narrativeScript, idx int, busy func() bool, nameWidth float32, prefs *toolCallIconSettings) {
	text := func(key string) string { return galleryText(locale, key) }
	e := &script.events[idx]

	steps := script.planSteps(idx, locale)
	var previous toolPlanSteps
	if p := script.prevPlan[idx]; p >= 0 {
		previous = script.planSteps(p, locale)
	}
	row := d.row(narrativeRowID(script, idx))
	mark := toolCallPlanMark(steps.completed(), len(steps))
	o := toolcall.Options{
		NameWidth:      nameWidth,
		Name:           prop.Str(text("callPlanName")),
		Icon:           icons.ListTodo(),
		BusyIconAccent: prefs.readBusyAccent,
		Summary:        prop.Str(steps.summary(locale, previous)),
		Status:         func() string { return ternaryStr(busy(), text("callBusy"), text("callPlanRecorded")) },
		HideStatusText: busy, Busy: busy, Succeeded: func() bool { return !busy() },
		ResultMark: mark,
		Detail:     func() { steps.render() },
	}
	if note := script.planNote(idx, locale); note != "" {
		o.Detail = func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
				steps.render()
				ui.Show(func() bool { return !busy() }, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border.Alpha(.5))).AccessHidden(true)
					ui.Text(note).Style(s.FontSize(12.5), s.LineHeight(1.5), s.TextColor(s.Palette.TextMuted))
				})
			})
		}
	}
	node := prefs.mountToolCall("plan", toolOpen(&row.open), o)
	storyRowEnterTransition(node, d.elapsed-e.At < 180 && d.playing)
}

func (d *toolCallStoryDemo) renderCompaction(script *narrativeScript, idx int, nameWidth float32, prefs *toolCallIconSettings, pos *storyClock, frame toolReplayFrame) {
	e := &script.events[idx]
	live := ui.NewSignal(false)
	tick := frame.drive(func(now time.Time, _ bool) time.Duration {
		if d.compactionRestart {
			d.compactionStart, d.compactionRestart = now, false
		}
		remaining := d.compactionStart.Add(narrativeCompactionReplay).Sub(now)
		if d.compactionStart.IsZero() || remaining <= 0 {
			d.compactionStart = time.Time{}
			live.Set(false)
			return 0
		}
		live.Set(true)
		return remaining
	})
	busy := ui.NewMemo(func() bool { _ = *pos.Get(); return d.busy(script, idx) || live.Get() })
	duration := time.Duration(e.Real) * time.Millisecond
	d.compactionReading.render(prefs, busy.Get, func(running bool) toolcall.Options {
		return compactionOptions(nameWidth, e.Before, e.After, duration, running, prefs, func() { d.compactionRestart = true; tick() })
	}, func() time.Duration { return duration })
}

func (d *toolCallStoryDemo) renderRecap(locale string, script *narrativeScript, idx int, nameWidth float32, prefs *toolCallIconSettings, pos *storyClock, frame toolReplayFrame) {
	m := inventoryMaterials["callHeadRecap"]
	if m.recap != nil && !strings.HasPrefix(locale, "en") {
		rec := *m.recap
		rec.Summary = galleryText(locale, "callStoryRecapSummary")
		rec.Next = galleryText(locale, "callStoryRecapNext")
		m.recap = &rec
	}
	busy := ui.NewMemo(func() bool { _ = *pos.Get(); return d.busy(script, idx) })
	d.recap.renderSource(nameWidth, func() inventoryMaterial {
		current := m
		if busy.Get() {
			current.Status = "running"
		}
		return current
	}, prefs, frame)
}
