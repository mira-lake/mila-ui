package gallery

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The narrative is a reading contract preserved below the interactive turn.
var toolCallNarrative = [...]struct{ title, body string }{
	{"callStoryOpening", "callStoryOpeningBody"},
	{"callStoryActivity", "callStoryActivityBody"},
	{"callStoryDecision", "callStoryDecisionBody"},
	{"callStoryClose", "callStoryCloseBody"},
}

type storyPhase uint8

const (
	storyPhasePreDecision storyPhase = iota
	storyPhaseWaitQuestion
	storyPhaseWaitApproval
	storyPhaseApprovedStream
	storyPhaseDeniedStream
	storyPhaseDone
)

const (
	storyStreamTick          = 32 * time.Millisecond
	storyCompactionDuration  = 14200 * time.Millisecond
	storyCompactionSpeed     = 10
	storyCompactionRealDur   = storyCompactionDuration / storyCompactionSpeed // 1.42s
	storyRecapDuration       = 1100 * time.Millisecond
	storyInvestigateRowCount = 5
	storyVerifyRowCount      = 3
)

type toolCallStoryDemo struct {
	initialized bool

	phase        storyPhase
	playing      bool
	paused       bool
	lastTick     time.Time
	phaseElapsed time.Duration

	planOpen bool

	investigateGroup card.ToolGroupState
	investigateRows  [storyInvestigateRowCount]sessionRowState

	compactionOpen    bool
	compactionStart   time.Time
	compactionRestart bool

	questionOpen    bool
	questionPending bool
	questionChoice  string

	approvalOpen     bool
	approvalDecision string // "" | "pending" | "approved" | "denied"
	approvalReader   sessionRowState

	verifyGroup card.ToolGroupState
	verifyRows  [storyVerifyRowCount]sessionRowState

	recapState       card.RecapState
	recapRestart     bool
	recapReplayUntil time.Time
}

func (d *toolCallStoryDemo) ensureInit() {
	if d.initialized {
		return
	}
	d.initialized = true
	d.phase = storyPhasePreDecision
	d.playing = true
	d.questionChoice = "keep_input"
}

func (d *toolCallStoryDemo) replayFromStart() {
	*d = toolCallStoryDemo{}
	d.ensureInit()
}

func (d *toolCallStoryDemo) skipToEnd() {
	choice := d.questionChoice
	if choice == "" {
		choice = "keep_input"
	}
	*d = toolCallStoryDemo{
		initialized:      true,
		phase:            storyPhaseDone,
		playing:          false,
		questionChoice:   choice,
		approvalDecision: "approved",
	}
}

func (d *toolCallStoryDemo) stepClock(c *ui.Context) {
	if !d.playing || d.paused || c.WindowHidden() {
		d.lastTick = time.Time{}
		return
	}
	now := c.Now()
	if !d.lastTick.IsZero() && now.After(d.lastTick) {
		d.phaseElapsed += now.Sub(d.lastTick)
	}
	d.lastTick = now
}

func storyScheduleMin(cur, candidate time.Duration) time.Duration {
	if candidate <= 0 {
		return cur
	}
	if cur <= 0 || candidate < cur {
		return candidate
	}
	return cur
}

func isStoryTrailingPunct(r rune) bool {
	switch r {
	case '，', '。', '、', '：', '；', '！', '？', '」', '』', '）', ',', '.', ':', ';', '!', '?', ')':
		return true
	}
	return false
}

func storyNextChunkEnd(runes []rune, pos int) int {
	n := len(runes)
	if pos >= n {
		return n
	}
	if runes[pos] < 128 {
		end := min(n, pos+4)
		for i := pos + 1; i < min(n, pos+6); i++ {
			if runes[i] == ' ' || runes[i] == '\n' {
				return i + 1
			}
		}
		return end
	}
	end := min(n, pos+2)
	if end < n && isStoryTrailingPunct(runes[end]) {
		end++
	}
	return end
}

// storyTextSteps returns the cumulative rune end offsets for each 32ms step.
func storyTextSteps(full string) []int {
	runes := []rune(full)
	if len(runes) == 0 {
		return nil
	}
	steps := make([]int, 0, len(runes)/2+1)
	for pos := 0; pos < len(runes); {
		pos = storyNextChunkEnd(runes, pos)
		steps = append(steps, pos)
	}
	return steps
}

func storyTextDuration(full string) time.Duration {
	steps := storyTextSteps(full)
	if len(steps) <= 1 {
		return storyStreamTick
	}
	return time.Duration(len(steps)-1) * storyStreamTick
}

func storyTextAt(full string, elapsed time.Duration) (visible string, typing bool, next time.Duration) {
	if elapsed < 0 {
		return "", false, 0
	}
	runes := []rune(full)
	steps := storyTextSteps(full)
	if len(steps) == 0 {
		return "", false, 0
	}
	idx := int(elapsed / storyStreamTick)
	if idx >= len(steps)-1 {
		return full, false, 0
	}
	end := steps[idx]
	return string(runes[:end]), true, storyStreamTick - elapsed%storyStreamTick
}

func storyStreamLines(full string, runningLines int, elapsed, duration time.Duration) string {
	lines := strings.Split(strings.TrimSuffix(full, "\n"), "\n")
	if runningLines > len(lines) {
		runningLines = len(lines)
	}
	if runningLines <= 0 || elapsed <= 0 || duration <= 0 {
		return ""
	}
	// Hold initial lines briefly so the "waiting for output" notice is observable.
	const initialWait = 220 * time.Millisecond
	if elapsed < initialWait || duration <= initialWait {
		return ""
	}
	span := duration - initialWait
	prog := float64(elapsed-initialWait) / float64(span)
	count := min(runningLines, 1+int(prog*float64(runningLines)))
	return strings.Join(lines[:count], "\n")
}

type storyWindow struct {
	start, dur time.Duration
}

func (w storyWindow) end() time.Duration { return w.start + w.dur }

type storyPreTimeline struct {
	openDur      time.Duration
	planAt       time.Duration
	invStart     time.Duration
	invRows      [storyInvestigateRowCount]storyWindow
	diagStart    time.Duration
	diagDur      time.Duration
	diagEnd      time.Duration
	compactStart time.Duration
	compactEnd   time.Duration
	questionAt   time.Duration
}

func buildStoryPreTimeline(locale string) storyPreTimeline {
	openText := galleryText(locale, "callStoryTurnOpening")
	diagText := galleryText(locale, "callStoryDiagnosisProse")
	openDur := storyTextDuration(openText)
	planAt := openDur + 200*time.Millisecond
	invStart := planAt + 240*time.Millisecond

	durs := [storyInvestigateRowCount]time.Duration{
		900 * time.Millisecond,  // Thinking
		450 * time.Millisecond,  // Search
		400 * time.Millisecond,  // Read test
		400 * time.Millisecond,  // Read go
		1400 * time.Millisecond, // Command fail
	}
	gaps := [storyInvestigateRowCount]time.Duration{
		0,
		180 * time.Millisecond,
		180 * time.Millisecond,
		180 * time.Millisecond,
		200 * time.Millisecond,
	}
	var rows [storyInvestigateRowCount]storyWindow
	cursor := invStart
	for i := range rows {
		cursor += gaps[i]
		rows[i] = storyWindow{start: cursor, dur: durs[i]}
		cursor = rows[i].end()
	}

	diagStart := cursor + 350*time.Millisecond
	diagDur := storyTextDuration(diagText)
	diagEnd := diagStart + diagDur
	compactStart := diagEnd + 250*time.Millisecond
	compactEnd := compactStart + storyCompactionRealDur
	questionAt := compactEnd + 300*time.Millisecond

	return storyPreTimeline{
		openDur:      openDur,
		planAt:       planAt,
		invStart:     invStart,
		invRows:      rows,
		diagStart:    diagStart,
		diagDur:      diagDur,
		diagEnd:      diagEnd,
		compactStart: compactStart,
		compactEnd:   compactEnd,
		questionAt:   questionAt,
	}
}

type storyApprovedTimeline struct {
	verifyStart time.Duration
	verifyRows  [storyVerifyRowCount]storyWindow
	closeStart  time.Duration
	closeDur    time.Duration
	closeEnd    time.Duration
	recapStart  time.Duration
	recapEnd    time.Duration
}

func buildStoryApprovedTimeline(locale string) storyApprovedTimeline {
	closeText := galleryText(locale, "callStoryCloseApproved")
	durs := [storyVerifyRowCount]time.Duration{
		700 * time.Millisecond,  // Edit
		1300 * time.Millisecond, // Command pass
		150 * time.Millisecond,  // Plan 4/4
	}
	gaps := [storyVerifyRowCount]time.Duration{
		0,
		180 * time.Millisecond,
		180 * time.Millisecond,
	}
	var rows [storyVerifyRowCount]storyWindow
	cursor := time.Duration(0)
	for i := range rows {
		cursor += gaps[i]
		rows[i] = storyWindow{start: cursor, dur: durs[i]}
		cursor = rows[i].end()
	}
	closeStart := cursor + 250*time.Millisecond
	closeDur := storyTextDuration(closeText)
	closeEnd := closeStart + closeDur
	recapStart := closeEnd + 200*time.Millisecond
	recapEnd := recapStart + storyRecapDuration
	return storyApprovedTimeline{
		verifyStart: 0,
		verifyRows:  rows,
		closeStart:  closeStart,
		closeDur:    closeDur,
		closeEnd:    closeEnd,
		recapStart:  recapStart,
		recapEnd:    recapEnd,
	}
}

type storyDeniedTimeline struct {
	closeStart time.Duration
	closeDur   time.Duration
	closeEnd   time.Duration
	recapStart time.Duration
	recapEnd   time.Duration
}

func buildStoryDeniedTimeline(locale string) storyDeniedTimeline {
	closeText := galleryText(locale, "callStoryCloseDenied")
	closeDur := storyTextDuration(closeText)
	closeEnd := closeDur
	recapStart := closeEnd + 200*time.Millisecond
	recapEnd := recapStart + storyRecapDuration
	return storyDeniedTimeline{
		closeStart: 0,
		closeDur:   closeDur,
		closeEnd:   closeEnd,
		recapStart: recapStart,
		recapEnd:   recapEnd,
	}
}

const (
	storyOrderTestSnippet = `package export_test

import (
	"testing"

	"example.com/app/export"
)

func TestExportOrder(t *testing.T) {
	items := []export.Item{
		{ID: "B", Name: "Alpha"},
		{ID: "A", Name: "Alpha"},
	}
	export.SortExportItems(items)
	if items[0].ID != "B" || items[1].ID != "A" {
		t.Fatalf("want: [B A]\n got: [%s %s]", items[0].ID, items[1].ID)
	}
}`

	storyOrderGoSnippet = `package export

import "sort"

type Item struct {
	ID   string
	Name string
}

func SortExportItems(items []Item) {
	if len(items) < 2 {
		return
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})
}`

	storyFailLog = `=== RUN   TestExportOrder
    order_test.go:16: want: [B A]
         got: [A B]
--- FAIL: TestExportOrder (0.01s)
FAIL
FAIL	tests/export	1.812s
exit status 1`

	storyOrderDiff = `--- a/export/order.go
+++ b/export/order.go
@@ -11,7 +11,7 @@ func SortExportItems(items []Item) {
 	if len(items) < 2 {
 		return
 	}
-	sort.Slice(items, func(i, j int) bool {
+	sort.SliceStable(items, func(i, j int) bool {
 		return items[i].Name < items[j].Name
 	})
 }`

	storyPassLog = `=== RUN   TestExportOrder
--- PASS: TestExportOrder (0.01s)
PASS
ok  	tests/export	2.084s`
)

func storyToolNameWidth(c *ui.Context) float32 {
	var width float32
	for _, key := range []string{
		"callPlanName",
		"callHeadApproachName",
		"callTraceSearch",
		"callTraceRead",
		"callCommand",
		"callHeadCompactName",
		"callHeadAskName",
		"callHeadPermissionName",
		"callHeadEditName",
		"callHeadRecapName",
		"callGroupName",
	} {
		w, _ := c.MeasureText(0, ui.Span{Text: galleryText(c.Locale(), key), Font: c.Theme().Font, Size: 13, Weight: 600})
		width = max(width, float32(math.Ceil(float64(w))))
	}
	return width + 2
}

func storyPlanSteps(locale string, done int) toolPlanSteps {
	keys := [...]string{"callStoryStep1", "callStoryStep2", "callStoryStep3", "callStoryStep4"}
	steps := make(toolPlanSteps, len(keys))
	for i, key := range keys {
		state := "pending"
		if i < done {
			state = "completed"
		} else if i == done {
			state = "in_progress"
		}
		steps[i] = toolPlanStep{Text: galleryText(locale, key), Status: state}
	}
	return steps
}

func storyCodeBlock(c *ui.Context, row *sessionRowState, key, title, language, value string, wrap bool, followOutput ...bool) {
	if row.blocks == nil {
		row.blocks = make(map[string]*sessionBlock)
	}
	multiline := strings.Contains(strings.TrimSuffix(value, "\n"), "\n")
	state := row.blocks[key]
	if state == nil {
		state = &sessionBlock{}
		state.Wrap, state.LineNumbers = wrap, multiline
		row.blocks[key] = state
	}
	follow := len(followOutput) > 0 && followOutput[0]
	codeblock.CodeBlock(c.Key(key), &state.CodeBlockState, value, codeblock.CodeBlockOptions{
		Title:        title,
		Language:     language,
		Compact:      true,
		Embedded:     true,
		Controls:     true,
		Copy:         true,
		FollowOutput: follow,
		MaxHeight:    280,
	})
}

func renderStoryProse(c *ui.Context, key, full string, active bool, elapsed time.Duration) (next time.Duration) {
	if !active {
		ui.Text(c.Key(key), full).FillWidth().MinWidth(0).FontSize(15).LineHeight(1.55)
		return 0
	}
	visible, typing, stepNext := storyTextAt(full, elapsed)
	if typing {
		t := c.Theme()
		ui.RichText(c.Key(key),
			ui.Span{Text: visible},
			ui.Span{Text: "|", Weight: 600, Color: t.Focus.Alpha(.82)},
		).FillWidth().MinWidth(0).FontSize(15).LineHeight(1.55)
		return stepNext
	}
	ui.Text(c.Key(key), full).FillWidth().MinWidth(0).FontSize(15).LineHeight(1.55)
	return 0
}

func storyRowEnterTransition(c *ui.Context, row ui.Element, fresh bool) {
	if fresh && !c.Preferences().ReduceMotion {
		row.Transition(ui.ElementTransition{
			Duration: 150 * time.Millisecond,
			Enter:    &ui.Motion{Y: -4, Opacity: .18, Collapse: true},
		})
	}
}

func renderToolCallStory(c *ui.Context, story *toolCallStoryDemo, prefs *toolCallIconSettings) {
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

	// Advance deterministic timeline clock according to current phase.
	story.stepClock(c)

	preTL := buildStoryPreTimeline(locale)
	appTL := buildStoryApprovedTimeline(locale)
	denTL := buildStoryDeniedTimeline(locale)

	var nextWakeup time.Duration
	switch story.phase {
	case storyPhasePreDecision:
		if story.phaseElapsed >= preTL.questionAt {
			story.phase = storyPhaseWaitQuestion
			story.playing = false
			story.paused = false
			story.lastTick = time.Time{}
			story.questionOpen = true
			story.questionPending = true
		} else if story.playing && !story.paused {
			milestones := []time.Duration{
				preTL.openDur, preTL.planAt, preTL.invStart,
				preTL.invRows[0].end(), preTL.invRows[1].start, preTL.invRows[1].end(),
				preTL.invRows[2].start, preTL.invRows[2].end(),
				preTL.invRows[3].start, preTL.invRows[3].end(),
				preTL.invRows[4].start, preTL.invRows[4].end(),
				preTL.diagStart, preTL.diagEnd,
				preTL.compactStart, preTL.compactEnd, preTL.questionAt,
			}
			for _, m := range milestones {
				if m > story.phaseElapsed {
					nextWakeup = storyScheduleMin(nextWakeup, m-story.phaseElapsed)
					break
				}
			}
		}
	case storyPhaseApprovedStream:
		if story.phaseElapsed >= appTL.recapEnd {
			story.phase = storyPhaseDone
			story.playing = false
			story.paused = false
			story.lastTick = time.Time{}
		} else if story.playing && !story.paused {
			milestones := []time.Duration{
				appTL.verifyRows[0].end(), appTL.verifyRows[1].start, appTL.verifyRows[1].end(),
				appTL.verifyRows[2].start, appTL.verifyRows[2].end(),
				appTL.closeStart, appTL.closeEnd,
				appTL.recapStart, appTL.recapEnd,
			}
			for _, m := range milestones {
				if m > story.phaseElapsed {
					nextWakeup = storyScheduleMin(nextWakeup, m-story.phaseElapsed)
					break
				}
			}
		}
	case storyPhaseDeniedStream:
		if story.phaseElapsed >= denTL.recapEnd {
			story.phase = storyPhaseDone
			story.playing = false
			story.paused = false
			story.lastTick = time.Time{}
		} else if story.playing && !story.paused {
			milestones := []time.Duration{
				denTL.closeEnd, denTL.recapStart, denTL.recapEnd,
			}
			for _, m := range milestones {
				if m > story.phaseElapsed {
					nextWakeup = storyScheduleMin(nextWakeup, m-story.phaseElapsed)
					break
				}
			}
		}
	}

	nameWidth := storyToolNameWidth(c)
	cardStyle := prefs.selectedCardStyle()
	groupStyle := prefs.selectedGroupStyle()

	initialPlan := storyPlanSteps(locale, 1)
	completedPlan := storyPlanSteps(locale, 4)

	preActive := story.phase == storyPhasePreDecision
	preElapsed := story.phaseElapsed

	showOpening := true
	showPlan := !preActive || preElapsed >= preTL.planAt
	showInvGroup := !preActive || preElapsed >= preTL.invStart
	showDiagnosis := !preActive || preElapsed >= preTL.diagStart
	showCompaction := !preActive || preElapsed >= preTL.compactStart
	showQuestion := story.phase >= storyPhaseWaitQuestion
	showApproval := story.phase >= storyPhaseWaitApproval

	root.Children(func() {
		// Compact live comparison & playback control bar synchronized with ToolCall-06 & localStorage.
		ui.Row(c.Key("controls")).FillWidth().MinWidth(0).Wrap().Gap(8).Padding(8, 10).Radius(10).
			Background(t.Surface.Alpha(.30)).Border(1, t.Border.Alpha(.52)).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Row(c.Key("styles")).MinWidth(0).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				segmented.Segmented(c.Key("card-style"), &prefs.cardStyle, []segmented.SegmentOption{
					{ID: "quiet", Label: text("callStyleQuiet")},
					{ID: "soft", Label: text("callStyleSoft")},
					{ID: "outlined", Label: text("callStyleOutlined")},
				}, segmented.SegmentedOptions{
					Size:     button.Small,
					Label:    text("callStyleCardSection"),
					OnChange: func(string) { prefs.savePersisted() },
				})
				segmented.Segmented(c.Key("group-style"), &prefs.groupStyle, []segmented.SegmentOption{
					{ID: "contained", Label: text("callStyleContained")},
					{ID: "separated", Label: text("callStyleSeparated")},
				}, segmented.SegmentedOptions{
					Size:     button.Small,
					Label:    text("callStyleGroupSection"),
					OnChange: func(string) { prefs.savePersisted() },
				})
			})
			ui.Row(c.Key("playback")).MinWidth(0).Wrap().Gap(4).AlignItems(ui.Center).Children(func() {
				switch {
				case story.playing:
					pauseLabel, pauseIcon := text("callStoryPause"), icons.Pause()
					if story.paused {
						pauseLabel, pauseIcon = text("callStoryResume"), icons.Play()
					}
					button.Button(c.Key("toggle-pause"), pauseLabel, button.ButtonOptions{
						Icon:  pauseIcon,
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() {
						story.paused = !story.paused
						story.lastTick = time.Time{}
					})
					button.Button(c.Key("skip-story"), text("callStorySkipToEnd"), button.ButtonOptions{
						Icon:  icons.SkipForward(),
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() { story.skipToEnd() })
					button.Button(c.Key("reset-story"), text("callStoryReplay"), button.ButtonOptions{
						Icon:  icons.RotateCcw(),
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() { story.replayFromStart() })
				case story.phase == storyPhaseWaitQuestion || story.phase == storyPhaseWaitApproval:
					ui.Row(c.Key("await-pill")).Padding(2, 7).Radius(4).Background(t.Warning.Alpha(.12)).Border(1, t.Warning.Alpha(.26)).AlignItems(ui.Center).Children(func() {
						ui.Text(c, text("callStoryAwaitingInput")).FontSize(11).FontWeight(500).TextColor(t.Warning.Mix(t.Text, .26))
					})
					button.Button(c.Key("skip-story"), text("callStorySkipToEnd"), button.ButtonOptions{
						Icon:  icons.SkipForward(),
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() { story.skipToEnd() })
					button.Button(c.Key("reset-story"), text("callStoryReplay"), button.ButtonOptions{
						Icon:  icons.RotateCcw(),
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() { story.replayFromStart() })
				default:
					button.Button(c.Key("reset-story"), text("callStoryReplayLive"), button.ButtonOptions{
						Icon:  icons.RotateCcw(),
						Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
					}).OnClick(func() { story.replayFromStart() })
				}
			})
		})

		// 1. User message bubble (always visible immediately).
		c.Key("user-turn")
		speechbubble.Bubble(c, speechbubble.Options{
			Text:         text("callStoryUserPrompt"),
			Metadata:     text("callStoryUserMeta"),
			Alignment:    speechbubble.End,
			MaxWidth:     640,
			PreviewLines: -1,
		})

		// 2. Assistant opening prose + initial plan card.
		if showOpening {
			ui.Column(c.Key("opening")).FillWidth().MinWidth(0).Gap(5).Children(func() {
				if step := renderStoryProse(c, "opening-prose", text("callStoryTurnOpening"), preActive, preElapsed); step > 0 {
					nextWakeup = storyScheduleMin(nextWakeup, step)
				}
				if showPlan {
					planNode := card.ToolCall(c.Key("plan-initial"), &story.planOpen, card.ToolCallOptions{
						Style:      cardStyle,
						NameWidth:  nameWidth,
						Name:       text("callPlanName"),
						Icon:       icons.ListTodo(),
						IconColor:  prefs.colorForCategory(t, "plan"),
						Summary:    initialPlan.summary(locale, nil),
						Status:     text("callPlanRecorded"),
						Succeeded:  true,
						ResultMark: toolCallPlanMark(c, initialPlan.completed(), len(initialPlan)),
						Detail:     func() { initialPlan.render(c) },
					})
					storyRowEnterTransition(c, planNode, preActive && preElapsed-preTL.planAt < 180*time.Millisecond)
				}
			})
		}

		// 3. Execution Group #1: investigation & failure reproduction.
		if showInvGroup {
			invReading := false
			for i := range story.investigateRows {
				if story.investigateRows[i].open {
					invReading = true
					break
				}
			}
			type invRowMeta struct {
				id, cat string
			}
			invMeta := [storyInvestigateRowCount]invRowMeta{
				{"inv-think", "thought"},
				{"inv-search", "search"},
				{"inv-read-test", "read"},
				{"inv-read-code", "read"},
				{"inv-test-fail", "command"},
			}
			var invVisible [storyInvestigateRowCount]bool
			var invBusy [storyInvestigateRowCount]bool
			var invElapsed [storyInvestigateRowCount]time.Duration
			catCounts := make(map[string]int, 4)
			invCallCount, invRunningCount, invFailCount := 0, 0, 0
			for i := range invMeta {
				w := preTL.invRows[i]
				if preActive && preElapsed < w.start {
					continue
				}
				invVisible[i] = true
				catCounts[invMeta[i].cat]++
				if invMeta[i].cat != "thought" {
					invCallCount++
				}
				if preActive && preElapsed < w.end() {
					invBusy[i] = true
					invRunningCount++
					invElapsed[i] = preElapsed - w.start
					nextWakeup = storyScheduleMin(nextWakeup, 100*time.Millisecond-invElapsed[i]%(100*time.Millisecond))
				} else {
					invElapsed[i] = w.dur
					if i == 4 {
						invFailCount++
					}
				}
			}

			invSummary := galleryText(locale, "callGroupCount", map[string]any{"count": invCallCount})
			if invRunningCount > 0 {
				invSummary = galleryText(locale, "callGroupRunning", map[string]any{"count": invRunningCount}) + " \u00b7 " + invSummary
			}
			var invFailures string
			if invFailCount > 0 {
				invFailures = galleryText(locale, "callGroupFailures", map[string]any{"count": invFailCount})
			}
			invStatus := text("callDone")
			if invRunningCount > 0 {
				invStatus = text("callBusy")
			}
			var invFilters []card.ToolGroupFilter
			for _, cat := range []string{"thought", "search", "read", "command"} {
				if cnt := catCounts[cat]; cnt > 0 {
					invFilters = append(invFilters, card.ToolGroupFilter{ID: cat, Label: text("callGroupFilter_" + cat), Count: cnt})
				}
			}

			card.ToolGroup(c.Key("investigate-group"), &story.investigateGroup, card.ToolGroupOptions{
				Style: groupStyle,
				Header: card.ToolCallOptions{
					Name:            text("callGroupName"),
					Icon:            icons.Layers(),
					IconColor:       prefs.colorForCategory(t, "system"),
					Summary:         invSummary,
					ExpandedSummary: invSummary,
					Status:          invStatus,
					Busy:            invRunningCount > 0,
					Succeeded:       invRunningCount == 0 && (!preActive || preElapsed >= preTL.invRows[4].end()),
					HideStatusText:  true,
				},
				FailureText:   invFailures,
				FollowingText: showDiagnosis,
				Reading:       invReading,
				Filters:       invFilters,
				FilterLabel:   text("callGroupCategories"),
				MoreLabel:     text("callGroupMore"),
				Rows: func() {
					if invVisible[0] && story.investigateGroup.Includes("inv-think", "thought") {
						fullThink := text("callStoryThinkDetail")
						busy := invBusy[0]
						thinkBody := fullThink
						if busy {
							if v, _, step := storyTextAt(fullThink, invElapsed[0]); v != "" {
								thinkBody = v
								if step > 0 {
									nextWakeup = storyScheduleMin(nextWakeup, step)
								}
							} else {
								thinkBody = ""
							}
						}
						node := card.ToolCall(c.Key("inv-think"), &story.investigateRows[0].open, card.ToolCallOptions{
							Style:          cardStyle,
							NameWidth:      nameWidth,
							Name:           text("callHeadApproachName"),
							Icon:           icons.Sparkles(),
							IconColor:      prefs.colorForCategory(t, "think"),
							Summary:        text("callStoryThinkSummary"),
							Status:         ternaryStr(busy, text("callBusy"), text("callHeadApproachStatus")),
							HideStatusText: true,
							Elapsed:        toolCallElapsed(invElapsed[0]),
							Busy:           busy,
							Succeeded:      !busy,
							Detail: func() {
								if thinkBody == "" {
									toolCallNotice(c, text("callHeadApproachName"), text("callGroupAwaitOutput"))
									return
								}
								story.investigateRows[0].reasoning(c, thinkBody, busy)
							},
						})
						storyRowEnterTransition(c, node, preActive && invElapsed[0] < 180*time.Millisecond)
					}
					if invVisible[1] && story.investigateGroup.Includes("inv-search", "search") {
						busy := invBusy[1]
						node := card.ToolCall(c.Key("inv-search"), &story.investigateRows[1].open, card.ToolCallOptions{
							Style:          cardStyle,
							NameWidth:      nameWidth,
							Name:           text("callTraceSearch"),
							Icon:           icons.Search(),
							IconColor:      prefs.colorForCategory(t, "search"),
							Summary:        "TestExportOrder",
							Status:         ternaryStr(busy, text("callBusy"), text("callDone")),
							HideStatusText: busy,
							Elapsed:        toolCallElapsed(invElapsed[1]),
							Busy:           busy,
							Succeeded:      !busy,
							Detail: func() {
								storyCodeBlock(c, &story.investigateRows[1], "cmd", text("callInputBlock"), "sh", "rg -n \"TestExportOrder\" tests/export", true)
								if busy {
									toolCallNotice(c, text("callFeedbackBlock"), text("callGroupAwaitOutput"))
									return
								}
								storyCodeBlock(c, &story.investigateRows[1], "out", text("callFeedbackBlock"), "", "tests/export/order_test.go:9:func TestExportOrder(t *testing.T) {", false)
							},
						})
						storyRowEnterTransition(c, node, preActive && invElapsed[1] < 180*time.Millisecond)
					}
					if invVisible[2] && story.investigateGroup.Includes("inv-read-test", "read") {
						busy := invBusy[2]
						node := card.ToolCall(c.Key("inv-read-test"), &story.investigateRows[2].open, card.ToolCallOptions{
							Style:          cardStyle,
							NameWidth:      nameWidth,
							Name:           text("callTraceRead"),
							Icon:           icons.FileText(),
							IconColor:      prefs.colorForCategory(t, "read"),
							Summary:        "tests/export/order_test.go",
							Status:         ternaryStr(busy, text("callBusy"), text("callDone")),
							HideStatusText: busy,
							Elapsed:        toolCallElapsed(invElapsed[2]),
							Busy:           busy,
							Succeeded:      !busy,
							Detail: func() {
								if busy {
									toolCallNotice(c, "tests/export/order_test.go", text("callGroupAwaitOutput"))
									return
								}
								storyCodeBlock(c, &story.investigateRows[2], "out", "tests/export/order_test.go", "go", storyOrderTestSnippet, false)
							},
						})
						storyRowEnterTransition(c, node, preActive && invElapsed[2] < 180*time.Millisecond)
					}
					if invVisible[3] && story.investigateGroup.Includes("inv-read-code", "read") {
						busy := invBusy[3]
						node := card.ToolCall(c.Key("inv-read-code"), &story.investigateRows[3].open, card.ToolCallOptions{
							Style:          cardStyle,
							NameWidth:      nameWidth,
							Name:           text("callTraceRead"),
							Icon:           icons.FileText(),
							IconColor:      prefs.colorForCategory(t, "read"),
							Summary:        "export/order.go",
							Status:         ternaryStr(busy, text("callBusy"), text("callDone")),
							HideStatusText: busy,
							Elapsed:        toolCallElapsed(invElapsed[3]),
							Busy:           busy,
							Succeeded:      !busy,
							Detail: func() {
								if busy {
									toolCallNotice(c, "export/order.go", text("callGroupAwaitOutput"))
									return
								}
								storyCodeBlock(c, &story.investigateRows[3], "out", "export/order.go", "go", storyOrderGoSnippet, false)
							},
						})
						storyRowEnterTransition(c, node, preActive && invElapsed[3] < 180*time.Millisecond)
					}
					if invVisible[4] && story.investigateGroup.Includes("inv-test-fail", "command") {
						busy := invBusy[4]
						statusText := galleryText(locale, "callSessionExit", map[string]any{"code": 1})
						if busy {
							statusText = text("callBusy")
						}
						node := card.ToolCall(c.Key("inv-test-fail"), &story.investigateRows[4].open, card.ToolCallOptions{
							Style:          cardStyle,
							NameWidth:      nameWidth,
							Name:           text("callCommand"),
							Icon:           icons.Terminal(),
							IconColor:      prefs.colorForCategory(t, "command"),
							Summary:        "go test -race ./tests/export",
							Status:         statusText,
							HideStatusText: busy,
							Elapsed:        toolCallElapsed(invElapsed[4]),
							Busy:           busy,
							Failed:         !busy,
							Detail: func() {
								storyCodeBlock(c, &story.investigateRows[4], "cmd", text("callInputBlock"), "sh", "go test -race ./tests/export", true)
								if busy {
									partial := storyStreamLines(storyFailLog, 5, invElapsed[4], preTL.invRows[4].dur)
									if partial == "" {
										toolCallNotice(c, text("callFeedbackBlock"), text("callGroupAwaitOutput"))
									} else {
										storyCodeBlock(c, &story.investigateRows[4], "out", text("callFeedbackBlock"), "", partial, false, true)
									}
									return
								}
								storyCodeBlock(c, &story.investigateRows[4], "out", text("callFeedbackBlock"), "", storyFailLog, false)
								toolCallExit(c, 1)
							},
						})
						storyRowEnterTransition(c, node, preActive && invElapsed[4] < 180*time.Millisecond)
					}
				},
			})
		}

		// 4. Assistant diagnosis prose (starts at preTL.diagStart, triggering Group #1 auto-fold).
		if showDiagnosis {
			if step := renderStoryProse(c, "diagnosis-prose", text("callStoryDiagnosisProse"), preActive, preElapsed-preTL.diagStart); step > 0 {
				nextWakeup = storyScheduleMin(nextWakeup, step)
			}
		}

		// 5. Context compaction bar (runs particle field then settles at 164k -> 48k).
		if showCompaction {
			compActive := preActive && preElapsed < preTL.compactEnd
			var compTimelineElapsed time.Duration
			if compActive {
				compTimelineElapsed = preElapsed - preTL.compactStart
				nextWakeup = storyScheduleMin(nextWakeup, 100*time.Millisecond-compTimelineElapsed%(100*time.Millisecond))
			}
			story.renderCompaction(c, nameWidth, cardStyle, prefs, compActive, compTimelineElapsed)
		}

		// 6. Decision point: question card -> approval request card.
		if showQuestion || showApproval {
			ui.Column(c.Key("decisions")).FillWidth().MinWidth(0).Gap(5).Children(func() {
				if showQuestion {
					story.renderQuestion(c, nameWidth, cardStyle, prefs)
				}
				if showApproval {
					story.renderApproval(c, nameWidth, cardStyle, prefs)
				}
			})
		}

		// 7. Post-decision branch: Execution Group #2 + final prose + /recap.
		appActive := story.phase == storyPhaseApprovedStream
		denActive := story.phase == storyPhaseDeniedStream
		switch story.approvalDecision {
		case "approved":
			if story.phase < storyPhaseApprovedStream {
				break
			}
			var verVisible [storyVerifyRowCount]bool
			var verBusy [storyVerifyRowCount]bool
			var verElapsed [storyVerifyRowCount]time.Duration
			verMeta := [storyVerifyRowCount]struct{ id, cat string }{
				{"fix-edit", "edit"},
				{"fix-test", "command"},
				{"fix-plan", "plan"},
			}
			verCounts := make(map[string]int, 3)
			verRunning := 0
			for i := range verMeta {
				w := appTL.verifyRows[i]
				if appActive && story.phaseElapsed < w.start {
					continue
				}
				verVisible[i] = true
				verCounts[verMeta[i].cat]++
				if appActive && story.phaseElapsed < w.end() {
					verBusy[i] = true
					verRunning++
					verElapsed[i] = story.phaseElapsed - w.start
					nextWakeup = storyScheduleMin(nextWakeup, 100*time.Millisecond-verElapsed[i]%(100*time.Millisecond))
				} else {
					verElapsed[i] = w.dur
				}
			}

			verifySummary := galleryText(locale, "callGroupCount", map[string]any{"count": verCounts["edit"] + verCounts["command"] + verCounts["plan"]})
			if verRunning > 0 {
				verifySummary = galleryText(locale, "callGroupRunning", map[string]any{"count": verRunning}) + " \u00b7 " + verifySummary
			}
			verifyStatus := text("callDone")
			if verRunning > 0 {
				verifyStatus = text("callBusy")
			}
			var verifyFilters []card.ToolGroupFilter
			for _, cat := range []string{"edit", "command", "plan"} {
				if cnt := verCounts[cat]; cnt > 0 {
					verifyFilters = append(verifyFilters, card.ToolGroupFilter{ID: cat, Label: text("callGroupFilter_" + cat), Count: cnt})
				}
			}
			verifyReading := story.verifyRows[0].open || story.verifyRows[1].open || story.verifyRows[2].open
			showCloseApproved := !appActive || story.phaseElapsed >= appTL.closeStart
			showRecapApproved := !appActive || story.phaseElapsed >= appTL.recapStart

			card.ToolGroup(c.Key("verify-group"), &story.verifyGroup, card.ToolGroupOptions{
				Style: groupStyle,
				Header: card.ToolCallOptions{
					Name:            text("callGroupName"),
					Icon:            icons.Layers(),
					IconColor:       prefs.colorForCategory(t, "system"),
					Summary:         verifySummary,
					ExpandedSummary: verifySummary,
					Status:          verifyStatus,
					Busy:            verRunning > 0,
					Succeeded:       verRunning == 0 && (!appActive || story.phaseElapsed >= appTL.verifyRows[2].end()),
					HideStatusText:  true,
				},
				FollowingText: showCloseApproved,
				Reading:       verifyReading,
				Filters:       verifyFilters,
				FilterLabel:   text("callGroupCategories"),
				MoreLabel:     text("callGroupMore"),
				Rows: func() {
					if verVisible[0] && story.verifyGroup.Includes("fix-edit", "edit") {
						busy := verBusy[0]
						summary := "export/order.go  +1 \u22121"
						if busy {
							summary = "export/order.go"
						}
						node := card.ToolCall(c.Key("fix-edit"), &story.verifyRows[0].open, card.ToolCallOptions{
							Style:          cardStyle,
							NameWidth:      nameWidth,
							Name:           text("callHeadEditName"),
							Icon:           icons.FilePenLine(),
							IconColor:      prefs.colorForCategory(t, "edit"),
							Summary:        summary,
							Status:         ternaryStr(busy, text("callBusy"), text("callDone")),
							HideStatusText: busy,
							Elapsed:        toolCallElapsed(verElapsed[0]),
							Busy:           busy,
							Succeeded:      !busy,
							Detail: func() {
								if busy {
									toolCallNotice(c, "export/order.go", text("callGroupAwaitOutput"))
									return
								}
								storyCodeBlock(c, &story.verifyRows[0], "diff", "export/order.go", "diff", storyOrderDiff, false)
							},
						})
						storyRowEnterTransition(c, node, appActive && verElapsed[0] < 180*time.Millisecond)
					}
					if verVisible[1] && story.verifyGroup.Includes("fix-test", "command") {
						busy := verBusy[1]
						node := card.ToolCall(c.Key("fix-test"), &story.verifyRows[1].open, card.ToolCallOptions{
							Style:          cardStyle,
							NameWidth:      nameWidth,
							Name:           text("callCommand"),
							Icon:           icons.Terminal(),
							IconColor:      prefs.colorForCategory(t, "command"),
							Summary:        "go test -race ./tests/export",
							Status:         ternaryStr(busy, text("callBusy"), text("callDone")),
							HideStatusText: busy,
							Elapsed:        toolCallElapsed(verElapsed[1]),
							Busy:           busy,
							Succeeded:      !busy,
							Detail: func() {
								storyCodeBlock(c, &story.verifyRows[1], "cmd", text("callInputBlock"), "sh", "go test -race ./tests/export", true)
								if busy {
									partial := storyStreamLines(storyPassLog, 3, verElapsed[1], appTL.verifyRows[1].dur)
									if partial == "" {
										toolCallNotice(c, text("callFeedbackBlock"), text("callGroupAwaitOutput"))
									} else {
										storyCodeBlock(c, &story.verifyRows[1], "out", text("callFeedbackBlock"), "", partial, false, true)
									}
									return
								}
								storyCodeBlock(c, &story.verifyRows[1], "out", text("callFeedbackBlock"), "", storyPassLog, false)
								toolCallExit(c, 0)
							},
						})
						storyRowEnterTransition(c, node, appActive && verElapsed[1] < 180*time.Millisecond)
					}
					if verVisible[2] && story.verifyGroup.Includes("fix-plan", "plan") {
						busy := verBusy[2]
						var mark func()
						if !busy {
							mark = toolCallPlanMark(c, completedPlan.completed(), len(completedPlan))
						}
						node := card.ToolCall(c.Key("fix-plan"), &story.verifyRows[2].open, card.ToolCallOptions{
							Style:          cardStyle,
							NameWidth:      nameWidth,
							Name:           text("callPlanName"),
							Icon:           icons.ListTodo(),
							IconColor:      prefs.colorForCategory(t, "plan"),
							Summary:        completedPlan.summary(locale, initialPlan),
							Status:         ternaryStr(busy, text("callBusy"), text("callPlanRecorded")),
							HideStatusText: busy,
							Busy:           busy,
							Succeeded:      !busy,
							ResultMark:     mark,
							Detail:         func() { completedPlan.render(c) },
						})
						storyRowEnterTransition(c, node, appActive && verElapsed[2] < 180*time.Millisecond)
					}
				},
			})

			if showCloseApproved {
				if step := renderStoryProse(c, "close-approved", text("callStoryCloseApproved"), appActive, story.phaseElapsed-appTL.closeStart); step > 0 {
					nextWakeup = storyScheduleMin(nextWakeup, step)
				}
			}
			if showRecapApproved {
				recapBusy := appActive && story.phaseElapsed < appTL.recapEnd
				story.renderRecap(c, nameWidth, cardStyle, prefs, text("callStoryRecapApproved"), text("callStoryRecapApprovedNext"), recapBusy)
			}

		case "denied":
			if story.phase < storyPhaseDeniedStream {
				break
			}
			showRecapDenied := !denActive || story.phaseElapsed >= denTL.recapStart
			if step := renderStoryProse(c, "close-denied", text("callStoryCloseDenied"), denActive, story.phaseElapsed-denTL.closeStart); step > 0 {
				nextWakeup = storyScheduleMin(nextWakeup, step)
			}
			if showRecapDenied {
				recapBusy := denActive && story.phaseElapsed < denTL.recapEnd
				story.renderRecap(c, nameWidth, cardStyle, prefs, text("callStoryRecapDenied"), text("callStoryRecapDeniedNext"), recapBusy)
			}
		}

		// 8. Narrative design contract preserved below the conversation at every stage.
		ui.Divider(c.Key("contract-divider"))
		ui.Column(c.Key("contract")).FillWidth().MinWidth(0).Gap(10).Children(func() {
			ui.Text(c, text("callStoryContractHeading")).FontSize(12).FontWeight(600).TextColor(t.TextMuted)
			ui.Text(c, text("callStoryScenario")).FillWidth().MinWidth(0).FontSize(13).LineHeight(1.55).TextColor(t.TextMuted)
			for _, part := range toolCallNarrative {
				ui.Column(c.Key(part.title)).FillWidth().MinWidth(0).Gap(3).Children(func() {
					ui.Text(c, text(part.title)).FontSize(13).FontWeight(600).TextColor(t.Text.Mix(t.TextMuted, .28))
					ui.Text(c, text(part.body)).FillWidth().MinWidth(0).FontSize(13).LineHeight(1.5).TextColor(t.TextMuted)
				})
			}
		})
	})

	if story.playing && !story.paused && !c.WindowHidden() && nextWakeup > 0 {
		c.After(nextWakeup)
	}
}

func ternaryStr(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}

func (d *toolCallStoryDemo) renderCompaction(c *ui.Context, nameWidth float32, cardStyle card.ToolCallStyle, prefs *toolCallIconSettings, timelineBusy bool, timelineElapsed time.Duration) {
	const (
		before = 164210
		after  = 48120
	)
	now := c.Now()
	if d.compactionRestart {
		d.compactionStart, d.compactionRestart = now, false
	}
	elapsed := storyCompactionDuration
	replayRunning := false
	if timelineBusy {
		elapsed = min(storyCompactionDuration, timelineElapsed*storyCompactionSpeed)
	} else if !d.compactionStart.IsZero() {
		elapsed = min(storyCompactionDuration, now.Sub(d.compactionStart)*storyCompactionSpeed)
		if elapsed >= storyCompactionDuration {
			d.compactionStart = time.Time{}
		} else {
			replayRunning = true
			if !c.WindowHidden() {
				c.After(min(time.Second-elapsed%time.Second, storyCompactionDuration-elapsed) / storyCompactionSpeed)
			}
		}
	}
	running := timelineBusy || replayRunning
	text := func(key string) string { return galleryText(c.Locale(), key) }
	o := card.ToolCallOptions{
		Style:           cardStyle,
		NameWidth:       nameWidth,
		Name:            text("callHeadCompactName"),
		Icon:            icons.Layers(),
		IconColor:       prefs.colorForCategory(c.Theme(), "system"),
		CompactionField: true,
		Summary:         compactionShort(before) + " \u2192 " + compactionShort(after),
		Status:          text("callDone"),
		Succeeded:       !running,
		Elapsed:         toolCallElapsed(elapsed),
		Busy:            running,
		HideStatusText:  true,
	}
	if running {
		o.Summary, o.Status = text("callCompactActive"), text("callBusy")
	} else {
		o.Elapsed = fmt.Sprintf("%.3f s", storyCompactionDuration.Seconds())
	}
	o.Detail = func() {
		t := c.Theme()
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, compactionTokens(before)).FontFeatures("tnum").FontSize(19).FontWeight(600).TextColor(t.TextMuted)
			ui.Icon(c, icons.ArrowRight()).Size(14, 14).Shrink(0).TextColor(t.TextMuted).AccessHidden(true)
			value, ink := compactionTokens(after), t.Focus.Mix(t.Text, .55)
			if running {
				value, ink = "\u2026", t.TextMuted
			}
			ui.Text(c, value).FontFeatures("tnum").FontSize(19).FontWeight(600).TextColor(ink)
			ui.Text(c, "tokens").FontSize(11).TextColor(t.TextMuted)
			if !running {
				ui.Box(c).Grow(1).AccessHidden(true)
				button.IconButton(c.Key("replay"), text("callCompactReplay"), icons.RotateCcw(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).
					Size(26, 26).Tooltip(text("callCompactReplay")).OnClick(func() { d.compactionRestart = true })
			}
		})
		if !running {
			ui.Row(c).FillWidth().Height(5).Radius(2.5).Clip().Background(t.Text.Alpha(.09)).AccessHidden(true).Children(func() {
				ui.Box(c).WidthPercent(min(100, 100*float32(after)/float32(before))).Height(5).Radius(2.5).Background(t.Focus.Mix(t.TextMuted, .22))
			})
		}
	}
	card.ToolCall(c.Key("compaction"), &d.compactionOpen, o)
}

func (d *toolCallStoryDemo) renderQuestion(c *ui.Context, nameWidth float32, cardStyle card.ToolCallStyle, prefs *toolCallIconSettings) {
	t := c.Theme()
	text := func(key string) string { return galleryText(c.Locale(), key) }

	choiceLabel := text("callStoryQuestionOptInput")
	if d.questionChoice == "sort_id" {
		choiceLabel = text("callStoryQuestionOptID")
	}

	o := card.ToolCallOptions{
		Style:     cardStyle,
		NameWidth: nameWidth,
		Name:      text("callHeadAskName"),
		Icon:      icons.MessageCircle(),
		IconColor: prefs.colorForCategory(t, "interaction"),
		Summary:   text("callStoryQuestionTitle"),
		Status:    text("callHeadAskStatus"),
	}
	if d.questionPending {
		o.Attention = true
		o.Status = text("callNeedsAnswer")
	} else {
		o.Summary += " \u00b7 " + choiceLabel
	}
	o.Detail = func() {
		ui.Column(c).FillWidth().MinWidth(0).Padding(3, 4, 2).Gap(10).Children(func() {
			ui.Text(c, text("callStoryQuestionPrompt")).FillWidth().MinWidth(0).FontSize(14).FontWeight(550).LineHeight(1.5)
			locked := !d.questionPending
			snapshot := d.questionChoice
			binding := &d.questionChoice
			if locked {
				binding = &snapshot
			}
			options := []struct{ id, label string }{
				{"keep_input", text("callStoryQuestionOptInput")},
				{"sort_id", text("callStoryQuestionOptID")},
			}
			ui.RadioGroup(c.Key("q-options"), func() {
				for _, opt := range options {
					chip := ui.RadioBase(c.Key(opt.id), binding, opt.id).Label(opt.label).Disabled(locked).DimDisabled(false).
						MinWidth(0).MaxWidthPercent(100).MinHeight(34).Gap(6).Padding(6, 12).Radius(17).AlignItems(ui.Center)
					if !locked {
						chip.Cursor(ui.CursorPointer)
					}
					chosen := *binding == opt.id
					fill, edge, ink := t.Surface, t.Border, t.Text
					if chosen {
						fill, edge, ink = t.Focus.Alpha(.105), t.Focus.Mix(t.Border, .25), t.Focus
						if locked {
							fill, edge, ink = t.TextMuted.Alpha(.08), t.TextMuted, t.Text
						}
					} else if !locked && chip.Hovered() {
						fill = t.SurfaceHover
					}
					chip.Background(fill).Border(1, edge).TextColor(ink).Children(func() {
						glyph := icons.CornerDownRight()
						if chosen {
							glyph = icons.Check()
						}
						ui.Icon(c, glyph).Size(14, 14).Shrink(0).AccessHidden(true)
						ui.Text(c, opt.label).MinWidth(0).FontSize(theme.FontBody).LineHeight(1.4).AccessHidden(true)
					})
				}
			}).Label(text("callAskChoices")).Disabled(locked).DimDisabled(false).Row().Wrap().FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6)

			ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(.52)).AccessHidden(true)
			ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(6).Justify(ui.End).AlignItems(ui.Center).Children(func() {
				if d.questionPending {
					ui.Text(c, text("callAskReplyHere")).MinWidth(0).Basis(170).Grow(1).FontSize(12).LineHeight(1.4).TextColor(t.TextMuted)
					send := button.Button(c.Key("send"), text("callAskSend"), button.ButtonOptions{
						Icon:  icons.ArrowUp(),
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
					})
					fill := t.Text
					if send.Hovered() || send.Pressed() {
						fill = fill.Mix(t.Background, .14)
					}
					send.FontSize(13).Radius(14).Padding(0, 13).Background(fill).Border(1, fill).TextColor(t.Background).OnClick(func() {
						d.questionPending = false
						d.questionOpen = false
						if d.phase == storyPhaseWaitQuestion {
							d.phase = storyPhaseWaitApproval
							d.playing = false
							d.paused = false
							d.lastTick = time.Time{}
							d.approvalOpen = true
							d.approvalDecision = "pending"
						}
					})
					return
				}
				ui.Text(c, text("callAskNativeReceipt")).MinWidth(0).Basis(170).Grow(1).FontSize(12).LineHeight(1.4).TextColor(t.TextMuted)
				button.Button(c.Key("replay"), text("callAskReplay"), button.ButtonOptions{
					Icon:  icons.RotateCcw(),
					Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() {
					d.questionPending = true
					d.questionOpen = true
				})
			})
		})
	}
	card.ToolCall(c.Key("story-question"), &d.questionOpen, o)
}

func (d *toolCallStoryDemo) renderApproval(c *ui.Context, nameWidth float32, cardStyle card.ToolCallStyle, prefs *toolCallIconSettings) {
	t := c.Theme()
	text := func(key string) string { return galleryText(c.Locale(), key) }

	statusKey := "callApprovalAllowedOnce"
	switch d.approvalDecision {
	case "pending":
		statusKey = "callWaiting"
	case "denied":
		statusKey = "callDenied"
	}

	o := card.ToolCallOptions{
		Style:     cardStyle,
		NameWidth: nameWidth,
		Name:      text("callHeadPermissionName"),
		Icon:      icons.Shield(),
		IconColor: prefs.colorForCategory(t, "interaction"),
		Summary:   "export/order.go",
		Status:    text(statusKey),
		Detail: func() {
			ui.Text(c, text("callStoryApprovalDesc")).FontSize(13).LineHeight(1.45).FillWidth().MinWidth(0)
			ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, text("callApprovalFile")).FontSize(11).FontWeight(500).TextColor(t.TextMuted).Shrink(0)
				ui.Row(c).Padding(1.5, 6).Radius(4).Background(t.Text.Alpha(.055)).Border(1, t.Border.Alpha(.45)).MinWidth(0).Children(func() {
					ui.Text(c, "export/order.go").Font("monospace").FontSize(11.5).MinWidth(0).SingleLine().Ellipsis("\u2026")
				})
			})
			storyCodeBlock(c, &d.approvalReader, "proposal", text("callStoryApprovalDiffBlock"), "diff", storyOrderDiff, false)
		},
	}
	applyToolCallOutcome(c, &o, d.approvalDecision)
	if d.approvalDecision == "pending" || d.approvalOpen {
		o.Actions = func() {
			if d.approvalDecision == "pending" {
				permissionDecisions(c, func(allow bool) {
					if d.approvalDecision != "pending" {
						return
					}
					d.approvalOpen = false
					d.verifyGroup = card.ToolGroupState{}
					d.verifyRows = [storyVerifyRowCount]sessionRowState{}
					d.recapState = card.RecapState{}
					d.recapRestart = false
					d.recapReplayUntil = time.Time{}
					d.phaseElapsed = 0
					d.lastTick = time.Time{}
					d.paused = false
					d.playing = true
					if allow {
						d.approvalDecision = "approved"
						d.phase = storyPhaseApprovedStream
					} else {
						d.approvalDecision = "denied"
						d.phase = storyPhaseDeniedStream
					}
				})
				return
			}
			toolCallFooter(c, func() {
				button.Button(c.Key("replay"), text("callApprovalReplay"), button.ButtonOptions{
					Icon:  icons.RotateCcw(),
					Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() {
					d.approvalDecision = "pending"
					d.approvalOpen = true
					d.phase = storyPhaseWaitApproval
					d.playing = false
					d.paused = false
					d.lastTick = time.Time{}
					d.phaseElapsed = 0
				})
			})
		}
	}
	card.ToolCall(c.Key("story-permission"), &d.approvalOpen, o)
}

func (d *toolCallStoryDemo) renderRecap(c *ui.Context, nameWidth float32, cardStyle card.ToolCallStyle, prefs *toolCallIconSettings, summary, nextAction string, timelineBusy bool) {
	now := c.Now()
	if d.recapRestart {
		d.recapState, d.recapRestart = card.RecapState{}, false
		d.recapReplayUntil = now.Add(storyRecapDuration)
	}
	replayRunning := now.Before(d.recapReplayUntil)
	if replayRunning && !c.WindowHidden() {
		c.After(d.recapReplayUntil.Sub(now))
	}
	running := timelineBusy || replayRunning
	text := func(key string) string { return galleryText(c.Locale(), key) }
	o := card.ToolCallOptions{
		Style:     cardStyle,
		NameWidth: nameWidth,
		Name:      text("callHeadRecapName"),
		Icon:      icons.BookOpenText(),
		IconColor: prefs.colorForCategory(c.Theme(), "system"),
	}
	if running {
		o.Busy, o.HideStatusText = true, true
		o.Summary = text("callRecapGenerating")
		o.Status = text("callBusy")
	} else {
		o.Succeeded = true
		o.Summary = summary
		o.ExpandedSummary = "export-order-fix"
		o.Status = text("callDone")
		o.Elapsed = toolCallElapsed(storyRecapDuration)
		o.Detail = func() {
			t := c.Theme()
			ui.Text(c, summary).FillWidth().MinWidth(0).FontSize(14).LineHeight(1.5).Selectable().PreserveSpaces()
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Padding(6, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.34)).Children(func() {
				ui.Row(c).Padding(1.5, 6).Radius(4).Background(t.Focus.Alpha(.13)).Border(1, t.Focus.Alpha(.24)).Shrink(0).Children(func() {
					ui.Text(c, "Next").FontSize(11).FontWeight(600).TextColor(t.Focus.Mix(t.Text, .32))
				})
				ui.Text(c, nextAction).MinWidth(0).Grow(1).FontSize(13).Selectable().PreserveSpaces()
				label := text("callRecapReplay")
				button.IconButton(c.Key("replay"), label, icons.RotateCcw(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).
					Shrink(0).Size(26, 26).Tooltip(label).OnClick(func() { d.recapRestart = true })
			})
		}
	}
	card.Recap(c.Key("story-recap"), &d.recapState, o)
}
