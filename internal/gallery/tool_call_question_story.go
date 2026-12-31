package gallery

import (
	"fmt"
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/speechbubble"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

const (
	qStoryModeAuto        = "auto"
	qStoryModeInteractive = "interactive"

	qStorySpeed1x = "1"
	qStorySpeed2x = "2"
	qStorySpeed4x = "4"

	qStoryVerifyRow = 2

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

	clock     toolReplayClock
	nameWidth narrativeNameWidth

	// Top-level standalone question states (never wrapped in a toolcall.Group).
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
	prepGroup   toolcall.GroupState
	verifyGroup toolcall.GroupState
	finishGroup toolcall.GroupState
	turn2Group  toolcall.GroupState
	rowOpen     [5]*ui.Signal[bool]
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
	d.prepGroup = toolcall.GroupState{}
	d.verifyGroup = toolcall.GroupState{}
	d.finishGroup = toolcall.GroupState{}
	d.turn2Group = toolcall.GroupState{}
	d.rowOpen = [5]*ui.Signal[bool]{}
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
	d.qBlocking.draft(m1.question.steps()[0]).choice.Set(optionChoice("customers"))
	d.qBlocking.submit(m1.question, false, now)

	d.qInTurn = newStoryQuestionReplay(now, true)
	d.qInTurn.draft(m2.question.steps()[0]).choice.Set(optionChoice("verify"))
	d.qInTurn.submit(m2.question, false, now)

	d.qParkSkip = questionReplay{phase: questionSkipped, open: ui.NewSignal(false), noReplay: true}

	d.qQueued = newStoryQuestionReplay(now, true)
	d.qQueued.draft(m4.question.steps()[0]).choice.Set(optionChoice("compact"))
	d.qQueued.submit(m4.question, true, now)
	d.qQueued.receiveQueued(nil)
	d.dispatchedMask = [3]bool{false, false, true}
	d.receiptDispatched = true
}

func newStoryQuestionReplay(now time.Time, async bool) questionReplay {
	r := questionReplay{
		phase:    questionPending,
		open:     ui.NewSignal(true),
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
			d.qBlocking.draft(m1.question.steps()[0]).choice.Set(optionChoice("customers"))
		}
		if d.autoStep < 2 && d.elapsed >= qStoryBlockingSubmitMs && d.qBlocking.phase == questionPending {
			d.autoStep = 2
			d.qBlocking.submit(m1.question, false, now)
		}
		if d.autoStep < 3 && d.elapsed >= qStoryInTurnPickMs && d.qInTurn.phase == questionPending {
			d.autoStep = 3
			d.qInTurn.draft(m2.question.steps()[0]).choice.Set(optionChoice("verify"))
		}
		if d.autoStep < 4 && d.elapsed >= qStoryInTurnSubmitMs && d.qInTurn.phase == questionPending {
			d.autoStep = 4
			d.qInTurn.submit(m2.question, false, now)
		}
		if d.autoStep < 5 && d.elapsed >= qStorySkipDraftMs && d.qParkSkip.phase == questionPending {
			d.autoStep = 5
			d.qParkSkip.draft(m3.question.steps()[0]).choice.Set(optionChoice("zoom"))
		}
		if d.autoStep < 6 && d.elapsed >= qStorySkipParkMs && d.qParkSkip.phase == questionPending {
			d.autoStep = 6
			d.qParkSkip.phase = questionParked
			d.qParkSkip.open.Set(false)
		}
		if d.autoStep < 7 && d.elapsed >= qStorySkipResumeMs && d.qParkSkip.phase == questionParked {
			d.autoStep = 7
			d.qParkSkip.phase = questionPending
			d.qParkSkip.open.Set(true)
		}
		if d.autoStep < 8 && d.elapsed >= qStorySkipDeclineMs && d.qParkSkip.phase == questionPending {
			d.autoStep = 8
			d.qParkSkip.reset(questionSkipped)
		}
		if d.autoStep < 9 && d.elapsed >= qStorySkipFoldMs && d.qParkSkip.phase == questionSkipped {
			d.autoStep = 9
			d.qParkSkip.open.Set(false)
		}
		if d.autoStep < 10 && d.elapsed >= qStoryQueuePickMs && d.qQueued.phase == questionPending {
			d.autoStep = 10
			d.qQueued.draft(m4.question.steps()[0]).choice.Set(optionChoice("compact"))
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

func (d *toolCallQuestionStoryDemo) measureNameWidth(locale string) float32 {
	c := ui.Current()
	font := ui.Untrack(c.Theme).Font
	if d.nameWidth.width > 0 && d.nameWidth.locale == locale && d.nameWidth.font == font {
		return d.nameWidth.width
	}
	var width float32
	for _, key := range []string{
		"callTraceRead", "callCommand", "callHeadAskName", "callAskReceiptName",
	} {
		w := ui.ShapeRichText([]ui.Span{{Text: galleryText(locale, key)}}, s.Of(s.Font(font), s.FontSize(13), s.FontWeight(600)), 0).Width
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

func (r questionStoryRow) options(locale string, nameWidth float32, prefs *toolCallIconSettings, pos *storyClock) toolcall.Options {
	text := func(k string) string { return galleryText(locale, k) }
	busy := ui.NewMemo(func() bool { return pos.Get().elapsed < r.endMs })
	final := toolCallElapsed(time.Duration(r.endMs-r.startMs) * time.Millisecond)
	return toolcall.Options{
		NameWidth: nameWidth, Name: prop.Str(text(r.nameKey)), Icon: r.icon,
		BusyIconAccent: prefs.readBusyAccent,
		Summary:        prop.Str(r.summary),
		Elapsed: func() string {
			if !busy.Get() {
				return final
			}
			return toolCallElapsed(time.Duration(pos.Get().elapsed-r.startMs) * time.Millisecond)
		},
		Busy: busy.Get, Succeeded: inverted(busy), HideStatusText: prop.True,
		Status: func() string { return ternaryStr(busy.Get(), text("callBusy"), text("callDone")) },
		Detail: func() {
			ui.Text(r.detail).Style(s.Font(theme.TokensOf().Peek().Typography.MonoFont), s.FontSize(12), s.LineHeight(1.45), s.TextColor(s.Palette.TextMuted))
		},
	}
}

// A reply can lengthen a paragraph. Base its typing interval on the
// localized text actually shown, including any custom answer.
type questionStoryClock struct {
	*storyClock
	textEnds map[int64]int64
}

func (pos questionStoryClock) prose(key, body string, at int64) {
	text := newNarrativeText(body)
	pos.textEnds[at] = at + text.duration().Milliseconds()
	ui.Show(func() bool { return pos.Get().elapsed >= at }, func() {
		renderStoryProse(key, text, at, pos.storyClock)
	})
}

func (pos questionStoryClock) nextBeat(d *toolCallQuestionStoryDemo) time.Duration {
	next := min(narrativeHeartbeat, time.Duration(d.nextWakeupMs())*time.Millisecond)
	for _, span := range [][2]int64{
		{qStoryPrepStartMs, qStoryPrepCmd1EndMs}, {qStoryPrepCmd2StartMs, qStoryPrepCmd2EndMs},
		{qStoryVerifyStartMs, qStoryVerifyEndMs}, {qStoryFinishCmdStartMs, qStoryFinishCmdEndMs}, {qStoryTurn2CmdStartMs, qStoryTurn2CmdEndMs},
	} {
		if d.elapsed >= span[0] && d.elapsed < span[1] {
			next = storyScheduleMin(next, narrativeDefaultTick-time.Duration(d.elapsed-span[0])*time.Millisecond%narrativeDefaultTick)
		}
	}
	for _, at := range [...]int64{qStoryProse1Ms, qStoryProse2Ms, qStoryProse3Ms, qStoryProse4Ms, qStoryProse5Ms} {
		// A newly arrived paragraph mounts after its first tick.
		if d.elapsed >= at && d.elapsed < max(at+storyStreamTick.Milliseconds(), pos.textEnds[at]) {
			next = storyScheduleMin(next, storyStreamTick-time.Duration(d.elapsed-at)*time.Millisecond%storyStreamTick)
		}
	}
	return max(time.Millisecond, next/time.Duration(questionStorySpeedValue(d.speed)))
}

func renderQuestionStorySimpleGroup(locale string, d *toolCallQuestionStoryDemo, state *toolcall.GroupState, followingAt int64, rows []questionStoryRow, nameWidth float32, prefs *toolCallIconSettings, pos *storyClock) {
	text := func(k string) string { return galleryText(locale, k) }
	ui.Show(func() bool { return pos.Get().elapsed >= rows[0].startMs }, func() {
		type counts struct {
			visible, running int
			following        bool
		}
		var curProgress counts
		var hasProgress bool
		progressVer := memoVersion(func() bool {
			ms := pos.Get().elapsed
			at := counts{following: ms >= followingAt}
			for _, r := range rows {
				if ms >= r.startMs {
					at.visible++
					if ms < r.endMs {
						at.running++
					}
				}
			}
			if !hasProgress || at != curProgress {
				curProgress, hasProgress = at, true
				return true
			}
			return false
		})
		progress := func() counts { progressVer.Get(); return curProgress }
		header := toolReceipt(func() toolcall.Options {
			at := progress()
			runningCount, visibleCount := at.running, at.visible
			summary := galleryText(locale, "callGroupCount", map[string]any{"count": visibleCount})
			if runningCount > 0 {
				summary = galleryText(locale, "callGroupRunning", map[string]any{"count": runningCount}) + " · " + summary
			}
			statusKey := "callDone"
			if runningCount > 0 {
				statusKey = "callBusy"
			}
			return toolcall.Options{
				Name: prop.Str(text("callGroupName")), Icon: icons.Layers(), BusyIconAccent: prefs.readBusyAccent,
				Summary: prop.Str(summary), ExpandedSummary: prop.Str(summary), Status: prop.Str(text(statusKey)), Busy: prop.Flag(runningCount > 0), Succeeded: prop.Flag(at.following && runningCount == 0), HideStatusText: prop.True,
			}
		})
		ui.DynamicOn(func() toolGroupChromeKey { return prefs.readGroupChrome("system") }, func(k toolGroupChromeKey) {
			hdr := header
			hdr.IconTone, hdr.IconTint = k.tone, k.tint
			toolcall.Group(state, toolcall.GroupOptions{
				Style:         k.style,
				Header:        hdr,
				FollowingText: func() bool { return progress().following },
				Reading: func() bool {
					for _, r := range rows[:progress().visible] {
						if toolOpen(&d.rowOpen[r.rowIdx]).Get() {
							return true
						}
					}
					return false
				},
				Rows: func() {
					for _, r := range rows {
						ui.Show(func() bool { return pos.Get().elapsed >= r.startMs }, func() {
							ro := r.options(locale, nameWidth, prefs, pos)
							node := prefs.mountToolCall(r.catID, toolOpen(&d.rowOpen[r.rowIdx]), ro)
							storyRowEnterTransition(node, d.elapsed-r.startMs < 180 && d.playing)
						})
					}
				},
			})
		})
	})
}

// A reply can fold its card under the pointer. Observe the native click
// count before it restarts on the new target, preserving double-clicks
// inside the same card (including word selection in an editor).
type questionClicks struct {
	first, shield ui.Element
}

func (clicks *questionClicks) bind(card ui.Element) {
	c := ui.Current()
	mount.ObserveInput(card, func(ev ui.InputEvent) {
		if ev.Kind != ui.InputPointerDown || ev.Button != 0 {
			return
		}
		if ev.Clicks <= 1 {
			clicks.first = card
		} else if clicks.first != card {
			// Absorb this press without blurring the first card's disclosure.
			clicks.shield.PassThrough(false)
			c.Post(func() { clicks.shield.PassThrough(true) })
		}
	})
}

func renderQuestionStoryTurn2(locale string, d *toolCallQuestionStoryDemo, nameWidth float32, prefs *toolCallIconSettings, m2, m3, m4 *inventoryMaterial, pos questionStoryClock, clicks *questionClicks) {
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
		node := slot.receipt.render(nameWidth, prefs)
		clicks.bind(node)
		storyRowEnterTransition(node, d.elapsed-qStoryTurn2DispatchMs < 180 && d.playing)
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
		case stringContains(ans.options, "wide"):
			turn2Detail = fmt.Sprintf("viewport: wide · answer: %s", d.receipt.answer)
			prose5Body = text("callQuestionStoryProse5Wide")
		case !stringContains(ans.options, "compact") && strings.TrimSpace(ans.writeIn) != "":
			turn2Detail = fmt.Sprintf("viewport: custom · answer: %s", d.receipt.answer)
			prose5Body = galleryText(locale, "callQuestionStoryProse5Custom", map[string]any{"answer": d.receipt.answer})
		}
	}
	renderQuestionStorySimpleGroup(locale, d, &d.turn2Group, qStoryProse5Ms, []questionStoryRow{
		{"turn2-viewport", "callTraceRead", turn2File, "read", turn2Detail, icons.FileText(), qStoryTurn2CmdStartMs, qStoryTurn2CmdEndMs, 4},
	}, nameWidth, prefs, pos.storyClock)
	pos.prose("prose-5", prose5Body, qStoryProse5Ms)
}

// Let the conversation above the optional questions absorb the verification
// fold in its gaps. Only reserve the space that was actually on screen, and
// only while an answer is outstanding at the same reading width.
func renderQuestionStoryLead(d *toolCallQuestionStoryDemo, pos *storyClock, content func()) {
	if d.mode != qStoryModeInteractive {
		content()
		return
	}
	lead := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Justify(s.SpaceBetween))
	size := lead.Size()
	minHeight := ui.NewSignal(float32(0))
	lead.Style(s.MinHeight(minHeight))
	// toolcall.Group may publish the fold later in the same update. Once the
	// following prose has been shown, a close is the reader's own action.
	type layout struct {
		width                            float32
		following, pending               bool
		prepOpen, answerOpen, verifyOpen bool
		prepRows                         [2]bool
	}
	var folding bool
	ui.Watch(func() layout {
		p := pos.Get()
		now := layout{verifyOpen: d.verifyGroup.Open()}
		if p.elapsed < qStoryProse3Ms {
			return now
		}
		now.following = true
		now.pending = p.transport.pending > 0
		now.width = size.Get().Width
		now.prepOpen = d.prepGroup.Open()
		now.answerOpen = d.qBlocking.open.Get()
		for i := range now.prepRows {
			if row := d.rowOpen[i]; row != nil {
				now.prepRows[i] = row.Get()
			}
		}
		return now
	}, func(now, prev layout) {
		if !now.following {
			return
		}
		if !prev.following && prev.verifyOpen && now.pending {
			folding = true
			if now.verifyOpen {
				ui.AfterFrame(func() { folding = false })
				return
			}
		}
		if folding && !now.verifyOpen && now.pending {
			minHeight.Set(size.Peek().Height)
		} else {
			// A manual disclosure, resize or final reply releases the gap.
			minHeight.Set(0)
		}
		folding = false
	})
	lead.Children(content)
}

func renderToolCallQuestionStory(d *toolCallQuestionStoryDemo, prefs *toolCallIconSettings, active bool) {
	c := ui.Current()

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(780), s.Gap(14))
	if d == nil {
		d = &toolCallQuestionStoryDemo{}
	}
	d.ensureInit()
	if prefs == nil {
		prefs = &toolCallIconSettings{}
	}
	prefs.ensureInit()

	run := ui.NewSignal(0)
	type storyKey struct {
		generation int
		locale     string
	}
	root.Children(func() {
		ui.DynamicOn(func() storyKey { return storyKey{run.Get(), c.Locale()} }, func(k storyKey) {
			generation, locale := k.generation, k.locale
			text := func(key string) string { return galleryText(locale, key) }
			m1 := questionStoryBlockingMaterial(locale)
			m2 := questionStoryInTurnMaterial(locale)
			m3 := questionStorySkipMaterial(locale)
			m4 := questionStoryQueueMaterial(locale)
			nameWidth := d.measureNameWidth(locale)
			var clicks questionClicks
			clicks.shield = ui.Box().Style(paintutil.OverlayStyle).AccessHidden(true).
				KeepFocus().PassThrough(true).OnPointer(func(ui.PointerEvent) {})
			reset := func() { run.Set(generation + 1) }
			frame := d.clock.toolFrame(active)
			d.lastTick = time.Time{}
			pos := questionStoryClock{ui.NewSignalFunc(&storyProgress{}, func(a, b *storyProgress) bool { return *a == *b }), make(map[int64]int64, 5)}
			dispatched := ui.NewSignalFunc(new(d.dispatchedMask), func(a, b *[3]bool) bool { return *a == *b })
			queued := ui.NewSignal(uint8(d.qQueued.phase))
			tick := frame.drive(func(now time.Time, on bool) time.Duration {
				d.stepClock(now, on)
				d.advanceState(now, &m1, &m2, &m3, &m4)
				for _, q := range []*questionReplay{&d.qBlocking, &d.qInTurn, &d.qParkSkip, &d.qQueued} {
					q.publish()
				}
				dispatched.Set(new(d.dispatchedMask))
				queued.Set(uint8(d.qQueued.phase))
				pos.Set(&storyProgress{d.elapsed, storyTransport{d.playing, d.paused, d.blockingWaiting(), d.optionalPendingCount()}})
				if !on || !d.playing || d.paused {
					return 0
				}
				d.lastTick = now
				return pos.nextBeat(d)
			})
			renderQuestionStoryControls(pos.storyClock, prefs, func() {
				segmented.Segmented(ui.NewSignal(d.mode), []segmented.SegmentOption{
					{ID: qStoryModeAuto, Label: text("callQuestionStoryAuto")},
					{ID: qStoryModeInteractive, Label: text("callQuestionStoryInteractive")},
				}, segmented.Options{
					Size:     button.Small,
					Label:    prop.Str(text("callQuestionStoryMode")),
					OnChange: func(id string) { d.setMode(id); reset() },
				})
				segmented.Segmented(ui.NewSignal(d.speed), []segmented.SegmentOption{
					{ID: qStorySpeed1x, Label: "1×"},
					{ID: qStorySpeed2x, Label: "2×"},
					{ID: qStorySpeed4x, Label: "4×"},
				}, segmented.Options{
					Size:     button.Small,
					Label:    prop.Str(text("callStorySpeed")),
					OnChange: func(id string) { d.speed = id; d.lastTick = time.Time{}; tick() },
				})
			}, func() { d.paused = !d.paused; d.lastTick = time.Time{}; tick() }, func() { d.skipToEnd(frame.now()); reset() }, func() { d.replayFromStart(); reset() })
			renderQuestionStoryLead(d, pos.storyClock, func() {
				// Turn 1: User opening bubble.
				speechbubble.Bubble(speechbubble.Options{
					Text:         prop.Str(text("callQuestionStoryUserTurn1")),
					Metadata:     prop.Str(galleryText(locale, "callStoryTurn", map[string]any{"turn": 1})),
					Alignment:    speechbubble.End,
					MaxWidth:     640,
					PreviewLines: -1,
				})

				// Prep execution group (peer to standalone question cards below).
				renderQuestionStorySimpleGroup(locale, d, &d.prepGroup, qStoryProse1Ms, []questionStoryRow{
					{"prep-viewer", "callTraceRead", "ui/imageviewer/viewer.go", "read", "Viewer actions: open, zoom, close", icons.FileText(), qStoryPrepStartMs, qStoryPrepCmd1EndMs, 0},
					{"prep-viewport", "callTraceRead", "tests/imageviewer/viewport_test.go", "read", "Viewport sizes: compact, wide", icons.FileText(), qStoryPrepCmd2StartMs, qStoryPrepCmd2EndMs, 1},
				}, nameWidth, prefs, pos.storyClock)

				pos.prose("prose-1", text("callQuestionStoryProse1"), qStoryProse1Ms)

				// Scenario 1: Blocking native question — top-level standalone card, settles in place.
				ui.Show(func() bool { return pos.Get().elapsed >= qStoryBlockingAtMs }, func() {
					node := d.qBlocking.renderQuestion(nameWidth, &m1, prefs, frame, tick)
					clicks.bind(node)
					storyRowEnterTransition(node, d.elapsed-qStoryBlockingAtMs < 180 && d.playing)
				})
				ui.Show(func() bool { return pos.Get().elapsed >= qStoryProse2Ms }, func() {
					audience := strings.TrimSpace(d.qBlocking.submittedSummary(m1.question))
					if audience == "" {
						audience = text("callAskSeriesCustomers")
					}
					pos.prose("prose-2", galleryText(locale, "callQuestionStoryProse2", map[string]any{"audience": audience}), qStoryProse2Ms)
				})

				// Concurrent background execution group during Turn 1.
				renderQuestionStorySimpleGroup(locale, d, &d.verifyGroup, qStoryProse3Ms, []questionStoryRow{
					{"check-image", "callCommand", "file internal/gallery/preview-assets/light-384.png", "command", "PNG image data, 520 x 300, 8-bit/color RGB, non-interlaced", icons.Terminal(), qStoryVerifyStartMs, qStoryVerifyEndMs, qStoryVerifyRow},
				}, nameWidth, prefs, pos.storyClock)
			})

			// Scenario 2: In-turn mid-flight reply — top-level standalone card, settles in place.
			ui.Show(func() bool { return pos.Get().elapsed >= qStoryInTurnAtMs }, func() {
				node := d.qInTurn.renderQuestion(nameWidth, &m2, prefs, frame, tick)
				clicks.bind(node)
				storyRowEnterTransition(node, d.elapsed-qStoryInTurnAtMs < 180 && d.playing)
			})

			// Scenario 3: Deferred (parked) -> resumed with draft -> skipped in place — top-level standalone card.
			ui.Show(func() bool { return pos.Get().elapsed >= qStorySkipAtMs }, func() {
				node := d.qParkSkip.renderQuestion(nameWidth, &m3, prefs, frame, tick)
				clicks.bind(node)
				storyRowEnterTransition(node, d.elapsed-qStorySkipAtMs < 180 && d.playing)
			})

			pos.prose("prose-3", text("callQuestionStoryProse3"), qStoryProse3Ms)

			// Scenario 4: Cross-turn "Send next turn" — top-level standalone card.
			// Collapses to a single-line spinning summary while Turn 1 finishes, then
			// stops spinning and settles the instant Turn 2 opens with a receipt card.
			ui.Show(func() bool { return pos.Get().elapsed >= qStoryQueueAtMs }, func() {
				node := d.qQueued.renderQuestion(nameWidth, &m4, prefs, frame, tick)
				clicks.bind(node)
				storyRowEnterTransition(node, d.elapsed-qStoryQueueAtMs < 180 && d.playing)
			})

			// Turn 1 wrap-up execution group while qQueued is spinning above.
			renderQuestionStorySimpleGroup(locale, d, &d.finishGroup, qStoryProse4Ms, []questionStoryRow{
				{"finish-tests", "callCommand", "go test ./tests/imageviewer", "command", "ok  github.com/mira-lake/mila-ui/tests/imageviewer", icons.Terminal(), qStoryFinishCmdStartMs, qStoryFinishCmdEndMs, 3},
			}, nameWidth, prefs, pos.storyClock)

			// Turn 1 closing assistant prose.
			ui.DynamicOn(func() string {
				prose4Key := "callQuestionStoryProse4Pending"
				switch {
				case questionPhase(queued.Get()) == questionQueued || (*dispatched.Get())[2]:
					prose4Key = "callQuestionStoryProse4"
				case questionPhase(queued.Get()) == questionDelivered:
					prose4Key = "callQuestionStoryProse4Direct"
				case questionPhase(queued.Get()) == questionSkipped:
					prose4Key = "callQuestionStoryProse4Skipped"
				}
				return prose4Key
			}, func(prose4Key string) { pos.prose("prose-4", text(prose4Key), qStoryProse4Ms) })

			ui.DynamicOn(func() [3]bool { return *dispatched.Get() }, func(mask [3]bool) {
				if mask != [3]bool{} {
					renderQuestionStoryTurn2(locale, d, nameWidth, prefs, &m2, &m3, &m4, pos, &clicks)
				}
			})
		})
	})
}
