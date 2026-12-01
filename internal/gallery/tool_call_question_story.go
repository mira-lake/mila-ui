package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	qStoryModeAuto        = "auto"
	qStoryModeInteractive = "interactive"

	qStorySpeed1x = "1"
	qStorySpeed2x = "2"
	qStorySpeed4x = "4"

	// Timeline offsets (ms) at 1x speed.
	qStoryPrepStartMs      int64 = 300
	qStoryPrepCmd1EndMs    int64 = 850
	qStoryPrepCmd2StartMs  int64 = 900
	qStoryPrepCmd2EndMs    int64 = 1350
	qStoryProse1Ms         int64 = 1450
	qStoryBlockingAtMs     int64 = 2150
	qStoryBlockingPickMs   int64 = 3050
	qStoryBlockingSubmitMs int64 = 3750
	qStoryProse2Ms         int64 = 4100
	qStoryVerifyStartMs    int64 = 4700
	qStoryInTurnAtMs       int64 = 4900
	qStoryInTurnPickMs     int64 = 5800
	qStoryInTurnSubmitMs   int64 = 6500
	qStoryVerifyEndMs      int64 = 7200
	qStorySkipAtMs         int64 = 7550
	qStorySkipDraftMs      int64 = 8350
	qStorySkipParkMs       int64 = 9000
	qStorySkipResumeMs     int64 = 9950
	qStorySkipDeclineMs    int64 = 10750
	qStorySkipFoldMs       int64 = 11450
	qStoryProse3Ms         int64 = 11800
	qStoryQueueAtMs        int64 = 12550
	qStoryQueuePickMs      int64 = 13450
	qStoryQueueSubmitMs    int64 = 14150
	qStoryFinishCmdStartMs int64 = 14450
	qStoryFinishCmdEndMs   int64 = 16050
	qStoryProse4Ms         int64 = 16150
	qStoryTurn1EndMs       int64 = 17150
	qStoryTurn2DispatchMs  int64 = 18050
	qStoryTurn2CmdStartMs  int64 = 18500
	qStoryTurn2CmdEndMs    int64 = 19200
	qStoryProse5Ms         int64 = 19300
	qStoryEndMs            int64 = 20500
)

type toolCallQuestionStoryDemo struct {
	initialized bool
	mode        string // qStoryModeAuto | qStoryModeInteractive
	speed       string // qStorySpeed1x | qStorySpeed2x | qStorySpeed4x
	playing     bool
	paused      bool
	lastTick    time.Time
	elapsed     int64

	clock     stageClock
	nameWidth narrativeNameWidth

	// Top-level standalone question states (never wrapped in a ToolGroup).
	qBlocking questionReplay
	qInTurn   questionReplay
	qParkSkip questionReplay
	qQueued   questionReplay

	// Applied auto-play milestones so each scripted action fires once.
	autoStep int

	// Cross-turn receipt cards dropped at the opening of Turn 2 for any
	// deferrable question(s) queued with "Send next turn" during Turn 1.
	receiptDispatched bool
	dispatchedMask    [3]bool // [qInTurn, qParkSkip, qQueued]
	inTurnReceipt     questionTurnReceipt
	parkSkipReceipt   questionTurnReceipt
	receipt           questionTurnReceipt

	// Execution groups along the timeline (strictly peers to top-level questions).
	prepGroup   card.ToolGroupState
	verifyGroup card.ToolGroupState
	finishGroup card.ToolGroupState
	turn2Group  card.ToolGroupState
	rowOpen     [5]bool
}

func (d *toolCallQuestionStoryDemo) ensureInit() {
	if d.initialized {
		return
	}
	d.initialized = true
	if d.mode == "" {
		d.mode = qStoryModeAuto
	}
	if d.speed == "" {
		d.speed = qStorySpeed1x
	}
	d.resetPlayback()
}

func (d *toolCallQuestionStoryDemo) resetPlayback() {
	d.playing = true
	d.paused = false
	d.elapsed = 0
	d.lastTick = time.Time{}
	d.autoStep = 0
	d.qBlocking = questionReplay{}
	d.qInTurn = questionReplay{}
	d.qParkSkip = questionReplay{}
	d.qQueued = questionReplay{}
	d.receiptDispatched = false
	d.dispatchedMask = [3]bool{}
	d.inTurnReceipt = questionTurnReceipt{}
	d.parkSkipReceipt = questionTurnReceipt{}
	d.receipt = questionTurnReceipt{}
	d.prepGroup = card.ToolGroupState{}
	d.verifyGroup = card.ToolGroupState{}
	d.finishGroup = card.ToolGroupState{}
	d.turn2Group = card.ToolGroupState{}
	d.rowOpen = [5]bool{}
}

func (d *toolCallQuestionStoryDemo) replayFromStart() {
	mode, speed := d.mode, d.speed
	*d = toolCallQuestionStoryDemo{mode: mode, speed: speed}
	d.ensureInit()
}

func (d *toolCallQuestionStoryDemo) setMode(mode string) {
	if mode != qStoryModeAuto && mode != qStoryModeInteractive {
		mode = qStoryModeAuto
	}
	speed := d.speed
	*d = toolCallQuestionStoryDemo{mode: mode, speed: speed}
	d.ensureInit()
}

func (d *toolCallQuestionStoryDemo) hasQueuedQuestions() bool {
	return d.qInTurn.phase == questionQueued ||
		d.qParkSkip.phase == questionQueued ||
		d.qQueued.phase == questionQueued
}

func (d *toolCallQuestionStoryDemo) hasTurn2() bool {
	if d.receiptDispatched || d.hasQueuedQuestions() {
		return true
	}
	return d.mode == qStoryModeAuto && d.qQueued.phase != questionDelivered && d.qQueued.phase != questionSkipped && d.qQueued.phase != questionParked
}

func (d *toolCallQuestionStoryDemo) blockingWaiting() bool {
	return d.elapsed >= qStoryBlockingAtMs && d.qBlocking.phase == questionPending
}

func (d *toolCallQuestionStoryDemo) optionalPendingCount() int {
	count := 0
	for _, item := range []struct {
		at int64
		q  *questionReplay
	}{
		{qStoryInTurnAtMs, &d.qInTurn},
		{qStorySkipAtMs, &d.qParkSkip},
		{qStoryQueueAtMs, &d.qQueued},
	} {
		if d.elapsed >= item.at && item.q.phase == questionPending {
			count++
		}
	}
	return count
}

func (d *toolCallQuestionStoryDemo) effectiveEndMs() int64 {
	if d.hasTurn2() {
		return qStoryEndMs
	}
	return qStoryTurn1EndMs
}

func (d *toolCallQuestionStoryDemo) skipToEnd(now time.Time) {
	mode, speed := d.mode, d.speed
	*d = toolCallQuestionStoryDemo{
		initialized: true,
		mode:        mode,
		speed:       speed,
		playing:     false,
		elapsed:     qStoryEndMs,
		autoStep:    100,
	}
	m1 := questionStoryBlockingMaterial("en")
	m2 := questionStoryInTurnMaterial("en")
	m4 := questionStoryQueueMaterial("en")

	d.qBlocking = newStoryQuestionReplay(now, false)
	d.qBlocking.draft(m1.question.steps()[0]).choice = optionChoice("customers")
	d.qBlocking.submit(m1.question, false, now)

	d.qInTurn = newStoryQuestionReplay(now, true)
	d.qInTurn.draft(m2.question.steps()[0]).choice = optionChoice("verify")
	d.qInTurn.submit(m2.question, false, now)

	d.qParkSkip = questionReplay{phase: questionSkipped, open: false, noReplay: true}

	d.qQueued = newStoryQuestionReplay(now, true)
	d.qQueued.draft(m4.question.steps()[0]).choice = optionChoice("compact")
	d.qQueued.submit(m4.question, true, now)
	d.qQueued.receiveQueued(nil)
	d.dispatchedMask = [3]bool{false, false, true}
	d.receiptDispatched = true
}

func newStoryQuestionReplay(now time.Time, async bool) questionReplay {
	r := questionReplay{
		phase:    questionPending,
		open:     true,
		noReplay: true,
		send:     func(map[string]questionAnswer, bool) error { return nil },
	}
	if async {
		r.turnEndsAt = now.Add(24 * time.Hour)
	}
	return r
}

func questionStorySpeedValue(id string) int64 {
	switch id {
	case qStorySpeed2x:
		return 2
	case qStorySpeed4x:
		return 4
	default:
		return 1
	}
}

func (d *toolCallQuestionStoryDemo) stepClock(now time.Time, active bool) {
	if !d.playing || d.paused || !active {
		d.lastTick = time.Time{}
		return
	}
	if !d.lastTick.IsZero() && now.After(d.lastTick) {
		d.elapsed += now.Sub(d.lastTick).Milliseconds() * questionStorySpeedValue(d.speed)
	}
	d.lastTick = now
}

func questionStoryBlockingMaterial(locale string) inventoryMaterial {
	text := func(k string) string { return galleryText(locale, k) }
	no := false
	return inventoryMaterial{
		Event:   "qstory-blocking",
		Summary: text("callQuestionStoryBlockingTopic"),
		question: &recordedQuestion{
			QuestionID:         "blocking",
			Question:           text("callAskSeriesAudience"),
			ResponseCapability: "live",
			IsBlocking:         true,
			AllowCustomAnswer:  &no,
			Options: []questionOption{
				{ID: "customers", Label: text("callAskSeriesCustomers"), Description: text("callAskSeriesCustomersDetail")},
				{ID: "team", Label: text("callAskSeriesTeam"), Description: text("callAskSeriesTeamDetail")},
			},
		},
	}
}

func questionStoryInTurnMaterial(locale string) inventoryMaterial {
	text := func(k string) string { return galleryText(locale, k) }
	return inventoryMaterial{
		Event:   "qstory-inturn",
		Summary: text("callQuestionStoryInTurnTopic"),
		question: &recordedQuestion{
			QuestionID:         "inturn",
			Question:           text("callQuestionStoryInTurnPrompt"),
			ResponseCapability: "message",
			Options: []questionOption{
				{ID: "verify", Label: text("callQuestionStoryInTurnOpt1"), Description: text("callQuestionStoryInTurnOpt1")},
				{ID: "light-only", Label: text("callQuestionStoryInTurnOpt2"), Description: text("callQuestionStoryInTurnOpt2")},
			},
		},
	}
}

func questionStorySkipMaterial(locale string) inventoryMaterial {
	text := func(k string) string { return galleryText(locale, k) }
	no := false
	return inventoryMaterial{
		Event:   "qstory-park-skip",
		Summary: text("callQuestionStorySkipTopic"),
		question: &recordedQuestion{
			QuestionID:         "park-skip",
			Question:           text("callQuestionStorySkipPrompt"),
			ResponseCapability: "message",
			AllowCustomAnswer:  &no,
			canDecline:         true,
			Options: []questionOption{
				{ID: "open", Label: text("callQuestionStorySkipOpt1"), Description: text("callQuestionStorySkipOpt1Desc")},
				{ID: "zoom", Label: text("callQuestionStorySkipOpt2"), Description: text("callQuestionStorySkipOpt2Desc")},
				{ID: "both", Label: text("callQuestionStorySkipOpt3"), Description: text("callQuestionStorySkipOpt3Desc")},
			},
		},
	}
}

func questionStoryQueueMaterial(locale string) inventoryMaterial {
	text := func(k string) string { return galleryText(locale, k) }
	return inventoryMaterial{
		Event:   "qstory-queued",
		Summary: text("callQuestionStoryQueueTopic"),
		question: &recordedQuestion{
			QuestionID:         "queued",
			Question:           text("callQuestionStoryQueuePrompt"),
			ResponseCapability: "message",
			QuestionTurn:       1,
			AnswerTurn:         2,
			Options: []questionOption{
				{ID: "compact", Label: text("callQuestionStoryQueueOpt1"), Description: text("callQuestionStoryQueueOpt1")},
				{ID: "wide", Label: text("callQuestionStoryQueueOpt2"), Description: text("callQuestionStoryQueueOpt2")},
			},
		},
	}
}

func (d *toolCallQuestionStoryDemo) advanceState(now time.Time, m1, m2, m3, m4 *inventoryMaterial) {
	// Blocking question arrives first; in interactive mode clamp elapsed to its
	// arrival beat while waiting so downstream prose and deferrable cards never
	// appear or stream below an unanswered blocking question.
	if d.elapsed >= qStoryBlockingAtMs && d.qBlocking.phase == questionHistory {
		d.qBlocking = newStoryQuestionReplay(now, false)
	}
	if d.mode == qStoryModeInteractive && d.elapsed >= qStoryBlockingAtMs && d.qBlocking.phase == questionPending {
		d.elapsed = qStoryBlockingAtMs
		d.playing = false
		d.lastTick = time.Time{}
		return
	}

	// Ensure deferrable question cards initialize as soon as their beats arrive.
	if d.elapsed >= qStoryInTurnAtMs && d.qInTurn.phase == questionHistory {
		d.qInTurn = newStoryQuestionReplay(now, true)
	}
	if d.elapsed >= qStorySkipAtMs && d.qParkSkip.phase == questionHistory {
		d.qParkSkip = newStoryQuestionReplay(now, true)
	}
	if d.elapsed >= qStoryQueueAtMs && d.qQueued.phase == questionHistory {
		d.qQueued = newStoryQuestionReplay(now, true)
	}

	endMs := d.effectiveEndMs()
	if d.mode == qStoryModeInteractive {
		// Once the blocking question is answered, skip past auto-only script
		// delays so follow-up prose resumes immediately. Deferrable questions
		// ("Can answer later") never block playback whether pending or parked.
		if !d.playing && d.elapsed < endMs {
			if d.qBlocking.phase == questionDelivered && d.elapsed < qStoryProse2Ms-150 {
				d.elapsed = qStoryProse2Ms - 150
			}
			d.playing = true
		}
	} else {
		// Scripted auto-play steps. Each fires at most once per run.
		if d.autoStep < 1 && d.elapsed >= qStoryBlockingPickMs && d.qBlocking.phase == questionPending {
			d.autoStep = 1
			d.qBlocking.draft(m1.question.steps()[0]).choice = optionChoice("customers")
		}
		if d.autoStep < 2 && d.elapsed >= qStoryBlockingSubmitMs && d.qBlocking.phase == questionPending {
			d.autoStep = 2
			d.qBlocking.submit(m1.question, false, now)
		}
		if d.autoStep < 3 && d.elapsed >= qStoryInTurnPickMs && d.qInTurn.phase == questionPending {
			d.autoStep = 3
			d.qInTurn.draft(m2.question.steps()[0]).choice = optionChoice("verify")
		}
		if d.autoStep < 4 && d.elapsed >= qStoryInTurnSubmitMs && d.qInTurn.phase == questionPending {
			d.autoStep = 4
			d.qInTurn.submit(m2.question, false, now)
		}
		if d.autoStep < 5 && d.elapsed >= qStorySkipDraftMs && d.qParkSkip.phase == questionPending {
			d.autoStep = 5
			d.qParkSkip.draft(m3.question.steps()[0]).choice = optionChoice("zoom")
		}
		if d.autoStep < 6 && d.elapsed >= qStorySkipParkMs && d.qParkSkip.phase == questionPending {
			d.autoStep = 6
			d.qParkSkip.phase = questionParked
			d.qParkSkip.open = false
		}
		if d.autoStep < 7 && d.elapsed >= qStorySkipResumeMs && d.qParkSkip.phase == questionParked {
			d.autoStep = 7
			d.qParkSkip.phase = questionPending
			d.qParkSkip.open = true
		}
		if d.autoStep < 8 && d.elapsed >= qStorySkipDeclineMs && d.qParkSkip.phase == questionPending {
			d.autoStep = 8
			d.qParkSkip = questionReplay{open: true, phase: questionSkipped, noReplay: true, send: d.qParkSkip.send}
		}
		if d.autoStep < 9 && d.elapsed >= qStorySkipFoldMs && d.qParkSkip.phase == questionSkipped {
			d.autoStep = 9
			d.qParkSkip.open = false
		}
		if d.autoStep < 10 && d.elapsed >= qStoryQueuePickMs && d.qQueued.phase == questionPending {
			d.autoStep = 10
			d.qQueued.draft(m4.question.steps()[0]).choice = optionChoice("compact")
		}
		if d.autoStep < 11 && d.elapsed >= qStoryQueueSubmitMs && d.qQueued.phase == questionPending {
			d.autoStep = 11
			d.qQueued.submit(m4.question, true, now)
		}
	}

	// Cross-turn dispatch moment: Turn 1 has finished; Turn 2 opens by dropping
	// a compact single-line receipt card for every queued deferrable question
	// and settling each spinning original card.
	if d.elapsed >= qStoryTurn2DispatchMs {
		for idx, q := range []*questionReplay{&d.qInTurn, &d.qParkSkip, &d.qQueued} {
			if q.phase == questionQueued {
				q.receiveQueued(nil)
				d.dispatchedMask[idx] = true
				d.receiptDispatched = true
			}
		}
	}

	endMs = d.effectiveEndMs()
	if d.playing && d.elapsed >= endMs {
		d.playing = false
		d.lastTick = time.Time{}
	}
}

func (d *toolCallQuestionStoryDemo) nextWakeupMs() int64 {
	endMs := d.effectiveEndMs()
	milestones := [...]int64{
		qStoryPrepStartMs, qStoryPrepCmd1EndMs, qStoryPrepCmd2StartMs, qStoryPrepCmd2EndMs,
		qStoryProse1Ms, qStoryBlockingAtMs, qStoryBlockingPickMs, qStoryBlockingSubmitMs,
		qStoryProse2Ms, qStoryVerifyStartMs, qStoryInTurnAtMs, qStoryInTurnPickMs, qStoryInTurnSubmitMs,
		qStoryVerifyEndMs, qStorySkipAtMs, qStorySkipDraftMs, qStorySkipParkMs, qStorySkipResumeMs,
		qStorySkipDeclineMs, qStorySkipFoldMs, qStoryProse3Ms, qStoryQueueAtMs, qStoryQueuePickMs,
		qStoryQueueSubmitMs, qStoryFinishCmdStartMs, qStoryFinishCmdEndMs, qStoryProse4Ms,
		qStoryTurn1EndMs, qStoryTurn2DispatchMs, qStoryTurn2CmdStartMs, qStoryTurn2CmdEndMs, qStoryProse5Ms, qStoryEndMs,
	}
	for _, at := range milestones {
		if at > endMs {
			break
		}
		if at == qStoryTurn1EndMs && d.hasTurn2() {
			continue
		}
		if at > d.elapsed {
			return at - d.elapsed
		}
	}
	return 0
}

func (d *toolCallQuestionStoryDemo) measureNameWidth(c *ui.Context) float32 {
	locale, font := c.Locale(), c.Theme().Font
	if d.nameWidth.width > 0 && d.nameWidth.locale == locale && d.nameWidth.font == font {
		return d.nameWidth.width
	}
	var width float32
	for _, key := range []string{
		"callTraceRead", "callCommand", "callHeadAskName", "callAskReceiptName",
	} {
		w, _ := c.MeasureText(0, ui.Span{Text: galleryText(locale, key), Font: font, Size: 13, Weight: 600})
		width = max(width, float32(math.Ceil(float64(w))))
	}
	d.nameWidth = narrativeNameWidth{locale, font, width + 2}
	return d.nameWidth.width
}

type questionStoryRow struct {
	id, nameKey, summary, catID, detail string
	icon                                *ui.SVG
	startMs, endMs                      int64
	rowIdx                              int
}

func renderQuestionStoryProse(c *ui.Context, d *toolCallQuestionStoryDemo, key, body string, at, endMs int64, blockingPending bool, nextWakeup *time.Duration) {
	if d.elapsed < at {
		return
	}
	nt := newNarrativeText(body)
	live := !blockingPending && d.elapsed < endMs && d.elapsed < at+nt.duration().Milliseconds()
	if step := renderStoryProse(c, key, nt, live, time.Duration(d.elapsed-at)*time.Millisecond); step > 0 {
		*nextWakeup = storyScheduleMin(*nextWakeup, step)
	}
}

func renderQuestionStorySimpleGroup(c *ui.Context, d *toolCallQuestionStoryDemo, key string, state *card.ToolGroupState, following bool, rows []questionStoryRow, nameWidth float32, prefs *toolCallIconSettings, nextWakeup *time.Duration) {
	t := c.Theme()
	locale := c.Locale()
	text := func(k string) string { return galleryText(locale, k) }
	cardStyle := prefs.selectedCardStyle()
	groupStyle := prefs.selectedGroupStyle()

	visibleCount, runningCount := 0, 0
	for _, r := range rows {
		if d.elapsed >= r.startMs {
			visibleCount++
			if d.elapsed < r.endMs {
				runningCount++
				rem := time.Duration(r.endMs-d.elapsed) * time.Millisecond
				*nextWakeup = storyScheduleMin(*nextWakeup, min(rem, narrativeDefaultTick))
			}
		}
	}
	if visibleCount == 0 {
		return
	}
	reading := false
	for _, r := range rows {
		if d.elapsed >= r.startMs && d.rowOpen[r.rowIdx] {
			reading = true
		}
	}
	summary := galleryText(locale, "callGroupCount", map[string]any{"count": visibleCount})
	if runningCount > 0 {
		summary = galleryText(locale, "callGroupRunning", map[string]any{"count": runningCount}) + " · " + summary
	}
	statusKey := "callDone"
	if runningCount > 0 {
		statusKey = "callBusy"
	}
	card.ToolGroup(c.Key(key), state, card.ToolGroupOptions{
		Style: groupStyle,
		Header: card.ToolCallOptions{
			Name:            text("callGroupName"),
			Icon:            icons.Layers(),
			IconColor:       prefs.colorForCategory(c, "system"),
			BusyIconAccent:  prefs.busyIconAccentEnabled(),
			Summary:         summary,
			ExpandedSummary: summary,
			Status:          text(statusKey),
			Busy:            runningCount > 0,
			Succeeded:       following && runningCount == 0,
			HideStatusText:  true,
		},
		FollowingText: following,
		Reading:       reading,
		Rows: func() {
			for _, r := range rows {
				if d.elapsed < r.startMs {
					continue
				}
				busy := d.elapsed < r.endMs
				elapsedDur := time.Duration(min(d.elapsed, r.endMs)-r.startMs) * time.Millisecond
				ro := card.ToolCallOptions{
					Style:          cardStyle,
					NameWidth:      nameWidth,
					Name:           text(r.nameKey),
					Icon:           r.icon,
					IconColor:      prefs.colorForCategory(c, r.catID),
					BusyIconAccent: prefs.busyIconAccentEnabled(),
					Summary:        r.summary,
					Elapsed:        toolCallElapsed(elapsedDur),
					Busy:           busy,
					Succeeded:      !busy,
					HideStatusText: true,
					Status:         ternaryStr(busy, text("callBusy"), text("callDone")),
					Detail: func() {
						ui.Text(c, r.detail).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(12).LineHeight(1.45).TextColor(t.TextMuted)
					},
				}
				node := card.ToolCall(c.Key(r.id), &d.rowOpen[r.rowIdx], ro)
				storyRowEnterTransition(c, node, d.elapsed-r.startMs < 180 && d.playing)
			}
		},
	})
}

func renderQuestionStoryControls(c *ui.Context, d *toolCallQuestionStoryDemo, prefs *toolCallIconSettings, endMs int64, blockingPending bool, now time.Time) {
	t := c.Theme()
	locale := c.Locale()
	text := func(k string) string { return galleryText(locale, k) }

	// Control bar synchronized with ToolCall-04 / ToolCall-07 framing preferences.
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
		ui.Row(c.Key("playback")).MinWidth(0).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
			segmented.Segmented(c.Key("mode"), &d.mode, []segmented.SegmentOption{
				{ID: qStoryModeAuto, Label: text("callQuestionStoryAuto")},
				{ID: qStoryModeInteractive, Label: text("callQuestionStoryInteractive")},
			}, segmented.Options{
				Size:     button.Small,
				Label:    text("callQuestionStoryMode"),
				OnChange: func(id string) { d.setMode(id) },
			})
			segmented.Segmented(c.Key("speed"), &d.speed, []segmented.SegmentOption{
				{ID: qStorySpeed1x, Label: "1×"},
				{ID: qStorySpeed2x, Label: "2×"},
				{ID: qStorySpeed4x, Label: "4×"},
			}, segmented.Options{
				Size:     button.Small,
				Label:    text("callStorySpeed"),
				OnChange: func(string) { d.lastTick = time.Time{} },
			})
			tok := theme.TokensFor(t)
			optionalPending := d.optionalPendingCount()
			switch {
			case d.playing:
				if optionalPending > 0 && !d.paused && !blockingPending {
					optText := text("callQuestionStoryRunningOptionalOne")
					if optionalPending > 1 {
						optText = galleryText(locale, "callQuestionStoryRunningOptionalMany", map[string]any{"count": optionalPending})
					}
					ui.Row(c.Key("running-optional-pill")).Padding(2, 7).Radius(4).Gap(5).
						Background(tok.Status.Neutral.Surface).Border(1, tok.Status.Neutral.Border).
						AlignItems(ui.Center).Children(func() {
						ui.Box(c).Size(6, 6).Radius(3).Background(tok.Status.Info.Mark).Shrink(0)
						ui.Text(c, optText).FontSize(11).FontWeight(500).TextColor(tok.Text.Secondary)
					})
				}
				pauseLabel, pauseIcon := text("callStoryPause"), icons.Pause()
				if d.paused {
					pauseLabel, pauseIcon = text("callStoryResume"), icons.Play()
				}
				button.Button(c.Key("toggle-pause"), pauseLabel, button.Options{
					Icon:  pauseIcon,
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() {
					d.paused = !d.paused
					d.lastTick = time.Time{}
				})
				button.Button(c.Key("skip-story"), text("callStorySkipToEnd"), button.Options{
					Icon:  icons.SkipForward(),
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() { d.skipToEnd(now) })
				button.Button(c.Key("reset-story"), text("callStoryReplay"), button.Options{
					Icon:  icons.RotateCcw(),
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() { d.replayFromStart() })
			case d.elapsed < endMs && blockingPending:
				ui.Row(c.Key("await-pill")).Padding(2, 7).Radius(4).Background(tok.Status.Warning.Surface).Border(1, tok.Status.Warning.Border).AlignItems(ui.Center).Children(func() {
					ui.Text(c, text("callStoryAwaitingInput")).FontSize(11).FontWeight(500).TextColor(tok.Status.Warning.Text)
				})
				button.Button(c.Key("skip-story"), text("callStorySkipToEnd"), button.Options{
					Icon:  icons.SkipForward(),
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() { d.skipToEnd(now) })
				button.Button(c.Key("reset-story"), text("callStoryReplay"), button.Options{
					Icon:  icons.RotateCcw(),
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() { d.replayFromStart() })
			default:
				button.Button(c.Key("reset-story"), text("callStoryReplayLive"), button.Options{
					Icon:  icons.RotateCcw(),
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).OnClick(func() { d.replayFromStart() })
			}
		})
	})
}

func renderQuestionStoryTurn2(c *ui.Context, d *toolCallQuestionStoryDemo, nameWidth float32, prefs *toolCallIconSettings, m2, m3, m4 *inventoryMaterial, endMs int64, blockingPending bool, nextWakeup *time.Duration) {
	locale := c.Locale()
	text := func(k string) string { return galleryText(locale, k) }

	// Turn 2 opening: compact single-line cross-turn answer receipt card(s)
	// (separates Turn 1 and Turn 2 assistant replies without a user bubble).
	slots := [3]struct {
		key      string
		q        *questionReplay
		m        *inventoryMaterial
		receipt  *questionTurnReceipt
		fallback string
	}{
		{"qstory-turn2-receipt-inturn", &d.qInTurn, m2, &d.inTurnReceipt, text("callQuestionStoryInTurnOpt1")},
		{"qstory-turn2-receipt-skip", &d.qParkSkip, m3, &d.parkSkipReceipt, text("callQuestionStorySkipOpt1")},
		{"qstory-turn2-receipt", &d.qQueued, m4, &d.receipt, text("callQuestionStoryQueueOpt1")},
	}
	primaryAnswer := ""
	for i, slot := range slots {
		if !d.dispatchedMask[i] {
			continue
		}
		slot.receipt.key = slot.key
		slot.receipt.topic = slot.m.Summary
		slot.receipt.question = slot.m.question.Question
		slot.receipt.answer = slot.q.submittedSummary(slot.m.question)
		if strings.TrimSpace(slot.receipt.answer) == "" {
			slot.receipt.answer = slot.fallback
		}
		slot.receipt.askedTurn = 1
		slot.receipt.answerTurn = 2
		if primaryAnswer == "" {
			primaryAnswer = slot.receipt.answer
		}
		node := slot.receipt.render(c, nameWidth, prefs)
		storyRowEnterTransition(c, node, d.elapsed-qStoryTurn2DispatchMs < 180 && d.playing)
	}

	// Turn 2 follow-up work and closing assistant prose adapt to the queued choice(s).
	turn2File := "tests/imageviewer/viewport_test.go"
	turn2Detail := fmt.Sprintf("follow-up · answer: %s", primaryAnswer)
	prose5Body := galleryText(locale, "callQuestionStoryProse5Custom", map[string]any{"answer": primaryAnswer})
	if d.dispatchedMask[2] {
		ans := d.qQueued.submitted["queued"]
		turn2Detail = fmt.Sprintf("viewport: compact · answer: %s", d.receipt.answer)
		prose5Body = text("callQuestionStoryProse5")
		switch {
		case slices.Contains(ans.options, "wide"):
			turn2Detail = fmt.Sprintf("viewport: wide · answer: %s", d.receipt.answer)
			prose5Body = text("callQuestionStoryProse5Wide")
		case !slices.Contains(ans.options, "compact") && strings.TrimSpace(ans.writeIn) != "":
			turn2Detail = fmt.Sprintf("viewport: custom · answer: %s", d.receipt.answer)
			prose5Body = galleryText(locale, "callQuestionStoryProse5Custom", map[string]any{"answer": d.receipt.answer})
		}
	}
	renderQuestionStorySimpleGroup(c, d, "group-turn2", &d.turn2Group, d.elapsed >= qStoryProse5Ms, []questionStoryRow{
		{"turn2-viewport", "callTraceRead", turn2File, "read", turn2Detail, icons.FileText(), qStoryTurn2CmdStartMs, qStoryTurn2CmdEndMs, 4},
	}, nameWidth, prefs, nextWakeup)
	renderQuestionStoryProse(c, d, "prose-5", prose5Body, qStoryProse5Ms, endMs, blockingPending, nextWakeup)
}

func renderToolCallQuestionStory(c *ui.Context, d *toolCallQuestionStoryDemo, prefs *toolCallIconSettings, active bool) {
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	root := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(780).Gap(14)
	if d == nil {
		d = ui.Local(root, "question-story-state", func() toolCallQuestionStoryDemo { return toolCallQuestionStoryDemo{} })
	}
	d.ensureInit()
	if prefs == nil {
		prefs = ui.Local(root, "question-story-prefs", func() toolCallIconSettings { return toolCallIconSettings{} })
	}
	prefs.ensureInit()

	frame := d.clock.toolFrame(c, active)
	d.stepClock(frame.now, frame.active)

	m1 := questionStoryBlockingMaterial(locale)
	m2 := questionStoryInTurnMaterial(locale)
	m3 := questionStorySkipMaterial(locale)
	m4 := questionStoryQueueMaterial(locale)
	d.advanceState(frame.now, &m1, &m2, &m3, &m4)

	endMs := d.effectiveEndMs()
	nameWidth := d.measureNameWidth(c)
	// Narrative clock owns all scheduling; keep question card frame passive so
	// paused/interactive gates do not spin FramePending with a distant timer.
	qFrame := toolReplayFrame{now: frame.now, active: false}

	var nextWakeup time.Duration
	blockingPending := d.blockingWaiting()

	root.Children(func() {
		renderQuestionStoryControls(c, d, prefs, endMs, blockingPending, frame.now)

		// Turn 1: User opening bubble.
		speechbubble.Bubble(c.Key("turn-1-user"), speechbubble.Options{
			Text:         text("callQuestionStoryUserTurn1"),
			Metadata:     galleryText(locale, "callStoryTurn", map[string]any{"turn": 1}),
			Alignment:    speechbubble.End,
			MaxWidth:     640,
			PreviewLines: -1,
		})

		// Prep execution group (peer to standalone question cards below).
		renderQuestionStorySimpleGroup(c, d, "group-prep", &d.prepGroup, d.elapsed >= qStoryProse1Ms, []questionStoryRow{
			{"prep-viewer", "callTraceRead", "ui/imageviewer/viewer.go", "read", "Viewer actions: open, zoom, close", icons.FileText(), qStoryPrepStartMs, qStoryPrepCmd1EndMs, 0},
			{"prep-viewport", "callTraceRead", "tests/imageviewer/viewport_test.go", "read", "Viewport sizes: compact, wide", icons.FileText(), qStoryPrepCmd2StartMs, qStoryPrepCmd2EndMs, 1},
		}, nameWidth, prefs, &nextWakeup)

		renderQuestionStoryProse(c, d, "prose-1", text("callQuestionStoryProse1"), qStoryProse1Ms, endMs, blockingPending, &nextWakeup)

		// Scenario 1: Blocking native question — top-level standalone card, settles in place.
		if d.elapsed >= qStoryBlockingAtMs {
			node := d.qBlocking.render(c, nameWidth, &m1, prefs, qFrame)
			storyRowEnterTransition(c, node, d.elapsed-qStoryBlockingAtMs < 180 && d.playing)
		}
		if blockingPending {
			return
		}

		audience := strings.TrimSpace(d.qBlocking.submittedSummary(m1.question))
		if audience == "" {
			audience = text("callAskSeriesCustomers")
		}
		renderQuestionStoryProse(c, d, "prose-2", galleryText(locale, "callQuestionStoryProse2", map[string]any{"audience": audience}), qStoryProse2Ms, endMs, blockingPending, &nextWakeup)

		// Concurrent background execution group during Turn 1.
		renderQuestionStorySimpleGroup(c, d, "group-verify", &d.verifyGroup, d.elapsed >= qStoryProse3Ms, []questionStoryRow{
			{"check-image", "callCommand", "file internal/gallery/preview-assets/light-384.png", "command", "PNG image data, 520 x 300, 8-bit/color RGB, non-interlaced", icons.Terminal(), qStoryVerifyStartMs, qStoryVerifyEndMs, 2},
		}, nameWidth, prefs, &nextWakeup)

		// Scenario 2: In-turn mid-flight reply — top-level standalone card, settles in place.
		if d.elapsed >= qStoryInTurnAtMs {
			node := d.qInTurn.render(c, nameWidth, &m2, prefs, qFrame)
			storyRowEnterTransition(c, node, d.elapsed-qStoryInTurnAtMs < 180 && d.playing)
		}

		// Scenario 3: Deferred (parked) -> resumed with draft -> skipped in place — top-level standalone card.
		if d.elapsed >= qStorySkipAtMs {
			node := d.qParkSkip.render(c, nameWidth, &m3, prefs, qFrame)
			storyRowEnterTransition(c, node, d.elapsed-qStorySkipAtMs < 180 && d.playing)
		}

		renderQuestionStoryProse(c, d, "prose-3", text("callQuestionStoryProse3"), qStoryProse3Ms, endMs, blockingPending, &nextWakeup)

		// Scenario 4: Cross-turn "Send next turn" — top-level standalone card.
		// Collapses to a single-line spinning summary while Turn 1 finishes, then
		// stops spinning and settles the instant Turn 2 opens with a receipt card.
		if d.elapsed >= qStoryQueueAtMs {
			node := d.qQueued.render(c, nameWidth, &m4, prefs, qFrame)
			storyRowEnterTransition(c, node, d.elapsed-qStoryQueueAtMs < 180 && d.playing)
		}

		// Turn 1 wrap-up execution group while qQueued is spinning above.
		renderQuestionStorySimpleGroup(c, d, "group-finish", &d.finishGroup, d.elapsed >= qStoryProse4Ms, []questionStoryRow{
			{"finish-tests", "callCommand", "go test ./tests/imageviewer", "command", "ok  github.com/mira-lake/mila-ui/tests/imageviewer", icons.Terminal(), qStoryFinishCmdStartMs, qStoryFinishCmdEndMs, 3},
		}, nameWidth, prefs, &nextWakeup)

		// Turn 1 closing assistant prose.
		prose4Key := "callQuestionStoryProse4Pending"
		switch {
		case d.qQueued.phase == questionQueued || d.dispatchedMask[2]:
			prose4Key = "callQuestionStoryProse4"
		case d.qQueued.phase == questionDelivered:
			prose4Key = "callQuestionStoryProse4Direct"
		case d.qQueued.phase == questionSkipped:
			prose4Key = "callQuestionStoryProse4Skipped"
		}
		renderQuestionStoryProse(c, d, "prose-4", text(prose4Key), qStoryProse4Ms, endMs, blockingPending, &nextWakeup)

		if d.receiptDispatched {
			renderQuestionStoryTurn2(c, d, nameWidth, prefs, &m2, &m3, &m4, endMs, blockingPending, &nextWakeup)
		}
	})

	speed := time.Duration(questionStorySpeedValue(d.speed))
	if d.playing && !d.paused && frame.active {
		if nextMs := d.nextWakeupMs(); nextMs > 0 {
			nextWakeup = storyScheduleMin(nextWakeup, time.Duration(nextMs)*time.Millisecond)
		}
		nextWakeup = storyScheduleMin(nextWakeup, narrativeHeartbeat)
		if nextWakeup > 0 {
			c.After(max(time.Millisecond, nextWakeup/speed))
		}
	}
}
