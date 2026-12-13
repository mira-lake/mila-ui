package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newQuestionStoryTester(t *testing.T, d *toolCallQuestionStoryDemo, prefs *toolCallIconSettings, locale string, width, height int, dark, reduceMotion bool) *ui.Tester {
	t.Helper()
	opts := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduceMotion}}
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		p := theme.Theme(dark)
		p.Font = galleryfont.Family
		c.SetTheme(p)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(p.Background), style.Padding(16)).Children(func() {
			renderToolCallQuestionStory(d, prefs, true)
		})
	}, float32(width), float32(height), opts)
	tt.SetLocale(locale)
	return tt
}

func advanceQuestionStory(t *testing.T, tt *ui.Tester, d *toolCallQuestionStoryDemo, targetMs int64) {
	t.Helper()
	for i := 0; i < 600 && d.elapsed < targetMs; i++ {
		if !d.playing || d.paused {
			break
		}
		step := time.Duration(targetMs-d.elapsed) * time.Millisecond
		if step > 100*time.Millisecond {
			step = 100 * time.Millisecond
		}
		if step < time.Millisecond {
			step = time.Millisecond
		}
		tt.Advance(step)
	}
	tt.Frame()
}

func TestToolCallQuestionStoryAutoPlayAndApproachBReceipt(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, tc := range []struct {
		locale string
		width  int
		dark   bool
	}{
		{"zh-Hans", 780, true},
		{"en", 780, false},
		{"zh-Hans", 390, true},
	} {
		t.Run(tc.locale+"/"+string(rune('0'+tc.width/100)), func(t *testing.T) {
			var d toolCallQuestionStoryDemo
			var prefs toolCallIconSettings
			tt := newQuestionStoryTester(t, &d, &prefs, tc.locale, tc.width, 3200, tc.dark, false)
			text := func(k string) string { return galleryText(tc.locale, k) }

			// 1. Starts in auto-play mode and advances through Scenario 1 (blocking question).
			if d.mode != qStoryModeAuto || !d.playing {
				t.Fatalf("expected auto-play on mount: mode=%q playing=%v", d.mode, d.playing)
			}
			advanceQuestionStory(t, tt, &d, qStoryBlockingAtMs+200)
			if d.qBlocking.phase != questionPending || !d.qBlocking.open.Peek() {
				t.Fatalf("scenario 1 did not open pending blocking question: phase=%v open=%v", d.qBlocking.phase, d.qBlocking.open.Peek())
			}
			// Must be top-level standalone card aligned with the prep execution group.
			prepGroup, okPrep := tt.AccessByRole(ui.RoleDisclosure, text("callGroupName")+" "+galleryText(tc.locale, "callGroupCount", map[string]any{"count": 2})+" "+text("callDone"))
			blockingHead := text("callHeadAskName") + " " + text("callQuestionStoryBlockingTopic") + " " + text("callAskWait")
			q1, okQ1 := tt.AccessByRole(ui.RoleDisclosure, blockingHead)
			if !okPrep || !okQ1 || !q1.Expanded {
				t.Fatalf("missing top-level prep group (%v) or blocking question (%v, exp=%v)", okPrep, okQ1, q1.Expanded)
			}
			if q1.Bounds.X != prepGroup.Bounds.X {
				t.Fatalf("top-level question must share X with execution group: group=%+v q1=%+v", prepGroup.Bounds, q1.Bounds)
			}

			// Scenario 1 settles in place (no user speech bubble added).
			advanceQuestionStory(t, tt, &d, qStoryBlockingSubmitMs+100)
			if d.qBlocking.phase != questionDelivered || d.qBlocking.open.Peek() {
				t.Fatalf("scenario 1 did not settle and collapse in place: phase=%v open=%v", d.qBlocking.phase, d.qBlocking.open.Peek())
			}

			// 2. Scenario 2 (in-turn mid-flight reply) settles in place.
			advanceQuestionStory(t, tt, &d, qStoryInTurnSubmitMs+100)
			if d.qInTurn.phase != questionDelivered || d.qInTurn.open.Peek() || d.qInTurn.receipt != "callAskCurrent" {
				t.Fatalf("scenario 2 did not settle in-turn: phase=%v open=%v delivery=%q", d.qInTurn.phase, d.qInTurn.open.Peek(), d.qInTurn.receipt)
			}

			// 3. Scenario 3 (defer -> resume with draft -> skip in place).
			advanceQuestionStory(t, tt, &d, qStorySkipParkMs+100)
			if d.qParkSkip.phase != questionParked || d.qParkSkip.open.Peek() {
				t.Fatalf("scenario 3 did not park/defer: phase=%v open=%v", d.qParkSkip.phase, d.qParkSkip.open.Peek())
			}
			advanceQuestionStory(t, tt, &d, qStorySkipResumeMs+100)
			if d.qParkSkip.phase != questionPending || !d.qParkSkip.open.Peek() {
				t.Fatalf("scenario 3 did not resume from deferred state: phase=%v open=%v", d.qParkSkip.phase, d.qParkSkip.open.Peek())
			}
			advanceQuestionStory(t, tt, &d, qStorySkipFoldMs+100)
			if d.qParkSkip.phase != questionSkipped || d.qParkSkip.open.Peek() {
				t.Fatalf("scenario 3 did not skip and fold in place: phase=%v open=%v", d.qParkSkip.phase, d.qParkSkip.open.Peek())
			}

			// 4. Scenario 4 (cross-turn "Send next turn"):
			// Immediately after clicking "Send next turn", original card collapses to single line and spins continuously.
			advanceQuestionStory(t, tt, &d, qStoryQueueSubmitMs+150)
			if d.qQueued.phase != questionQueued || d.qQueued.open.Peek() || d.receiptDispatched {
				t.Fatalf("scenario 4 did not enter spinning queued state: phase=%v open=%v dispatched=%v", d.qQueued.phase, d.qQueued.open.Peek(), d.receiptDispatched)
			}
			queuedHeader := text("callHeadAskName") + " " + text("callQuestionStoryQueueOpt1") + " · " + text("callQuestionStoryQueueTopic") + " " + text("callAskQueued")
			q4Spinning, okQ4 := tt.AccessByRole(ui.RoleDisclosure, queuedHeader)
			if !okQ4 || q4Spinning.Expanded {
				t.Fatalf("missing collapsed spinning queued question card %q: ok=%v exp=%v", queuedHeader, okQ4, q4Spinning.Expanded)
			}
			if q4Spinning.Bounds.X != prepGroup.Bounds.X {
				t.Fatalf("queued question card must stay top-level aligned: group=%+v q4=%+v", prepGroup.Bounds, q4Spinning.Bounds)
			}
			if !tt.FrameRequested() && tt.Timers() == 0 {
				t.Fatal("queued question card should keep spinner animating while waiting for Turn 2")
			}

			// Still queued and spinning during Turn 1 closing prose (before Turn 2 dispatch).
			advanceQuestionStory(t, tt, &d, qStoryProse4Ms+400)
			if d.qQueued.phase != questionQueued || d.receiptDispatched {
				t.Fatalf("scenario 4 dispatched too early before Turn 2: phase=%v dispatched=%v", d.qQueued.phase, d.receiptDispatched)
			}

			// 5. Turn 2 opens: compact single-line receipt card drops, and original question card stops spinning & settles!
			advanceQuestionStory(t, tt, &d, qStoryTurn2DispatchMs+150)
			if !d.receiptDispatched || d.qQueued.phase != questionDelivered || d.qQueued.receipt != "callAskNext" {
				t.Fatalf("Turn 2 dispatch did not drop receipt and settle original question: dispatched=%v phase=%v delivery=%q",
					d.receiptDispatched, d.qQueued.phase, d.qQueued.receipt)
			}
			turnReceipt := galleryText(tc.locale, "callAskTurnReceipt", map[string]any{"asked": 1, "answered": 2})
			receiptHeader := text("callAskReceiptName") + " " + text("callQuestionStoryQueueOpt1") + " · " + text("callQuestionStoryQueueTopic") + " " + turnReceipt
			receiptNode, okReceipt := tt.AccessByRole(ui.RoleDisclosure, receiptHeader)
			if !okReceipt || receiptNode.Expanded {
				t.Fatalf("missing compact folded Turn 2 receipt card %q: ok=%v exp=%v", receiptHeader, okReceipt, receiptNode.Expanded)
			}
			if receiptNode.Bounds.X != prepGroup.Bounds.X {
				t.Fatalf("Turn 2 receipt card must be a top-level peer: group=%+v receipt=%+v", prepGroup.Bounds, receiptNode.Bounds)
			}
			settledQ4Header := text("callHeadAskName") + " " + text("callQuestionStoryQueueOpt1") + " · " + text("callQuestionStoryQueueTopic") + " " + text("callAskNext")
			if _, ok := tt.AccessByRole(ui.RoleDisclosure, settledQ4Header); !ok {
				t.Fatalf("original queued question did not settle to %q", settledQ4Header)
			}

			// Finish auto-play and let status handoff settle completely without pending frames.
			advanceQuestionStory(t, tt, &d, qStoryEndMs+50)
			tt.Advance(900 * time.Millisecond)
			if d.playing {
				t.Fatal("auto-play did not stop at end")
			}
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatal("completed ToolCall-05 kept scheduling frames at rest")
			}

			// Clicking the Turn 2 receipt card opens its question/answer detail in place.
			mustClick(t, tt, receiptHeader)
			if !d.receipt.open.Peek() || !tt.HasText(text("callQuestionStoryQueuePrompt")) || !tt.HasText(text("callAskReceiptDeliveredHint")) {
				t.Fatal("expanding Turn 2 receipt card did not reveal prompt and delivery note")
			}
		})
	}
}

func TestToolCallQuestionStorySkipToEndAndInteractiveMode(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var d toolCallQuestionStoryDemo
	var prefs toolCallIconSettings
	tt := newQuestionStoryTester(t, &d, &prefs, "zh-Hans", 780, 3200, true, false)
	text := func(k string) string { return galleryText("zh-Hans", k) }

	// Skip to end must settle all four scenarios + Turn 2 receipt with zero pending frames.
	mustClick(t, tt, text("callStorySkipToEnd"))
	tt.Advance(900 * time.Millisecond)
	if d.playing || !d.receiptDispatched || d.qQueued.phase != questionDelivered {
		t.Fatalf("skip to end did not settle story: playing=%v dispatched=%v q4=%v", d.playing, d.receiptDispatched, d.qQueued.phase)
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("skip to end kept scheduling frames")
	}

	// Switch to interactive mode: timeline pauses at the first question gate without pending frames.
	mustClick(t, tt, text("callQuestionStoryInteractive"))
	if d.mode != qStoryModeInteractive {
		t.Fatalf("mode did not switch to interactive: %q", d.mode)
	}
	advanceQuestionStory(t, tt, &d, qStoryBlockingAtMs+200)
	tt.Advance(350 * time.Millisecond)
	if d.playing || d.qBlocking.phase != questionPending {
		t.Fatalf("interactive mode did not pause at blocking question: playing=%v phase=%v", d.playing, d.qBlocking.phase)
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("interactive question gate kept scheduling frames")
	}

	// Manually pick the non-default audience ("Internal team") -> prose-2 must reflect it.
	mustClick(t, tt, text("callAskSeriesTeam"))
	mustClick(t, tt, text("callAskSend"))
	if !d.playing || d.qBlocking.phase != questionDelivered {
		t.Fatalf("manual blocking reply did not resume story: playing=%v phase=%v", d.playing, d.qBlocking.phase)
	}

	// Advance through Scenario 2 and verify prose-2 reflects "Internal team".
	advanceQuestionStory(t, tt, &d, qStoryInTurnAtMs+200)
	expectedProse2 := galleryText("zh-Hans", "callQuestionStoryProse2", map[string]any{"audience": text("callAskSeriesTeam")})
	if !tt.HasText(expectedProse2) {
		t.Fatalf("prose-2 did not reflect chosen audience %q: texts=%v", expectedProse2, tt.Texts())
	}
	mustClick(t, tt, text("callQuestionStoryInTurnOpt2"))
	mustClick(t, tt, text("callAskSend"))

	// Advance through Scenario 3 and skip it manually.
	advanceQuestionStory(t, tt, &d, qStorySkipAtMs+200)
	mustClick(t, tt, text("callAskSkip"))

	// Advance to Scenario 4, pick non-default "Use a wide viewport", and click "Send next turn".
	advanceQuestionStory(t, tt, &d, qStoryQueueAtMs+200)
	mustClick(t, tt, text("callQuestionStoryQueueOpt2"))
	mustClick(t, tt, text("callAskQueue"))
	if d.qQueued.phase != questionQueued || !d.playing {
		t.Fatalf("scenario 4 manual queue did not enter queued state: phase=%v playing=%v", d.qQueued.phase, d.playing)
	}

	// Complete Turn 2 and verify receipt + prose-5 match the selected viewport.
	advanceQuestionStory(t, tt, &d, qStoryEndMs+50)
	tt.Advance(900 * time.Millisecond)
	if d.playing || !d.receiptDispatched {
		t.Fatalf("Turn 2 did not finish cleanly: playing=%v dispatched=%v", d.playing, d.receiptDispatched)
	}
	if !tt.HasText(text("callQuestionStoryProse5Wide")) {
		t.Fatalf("Turn 2 prose-5 did not adapt to wide viewport choice: texts=%v", tt.Texts())
	}
	if tt.HasText(text("callQuestionStoryProse5")) {
		t.Fatal("Turn 2 rendered compact-view continuation after selecting a wide viewport")
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("completed wide viewport flow kept scheduling frames")
	}
}

func TestToolCallQuestionStoryDirectReplyEndsWithoutIdleTail(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var d toolCallQuestionStoryDemo
	var prefs toolCallIconSettings
	tt := newQuestionStoryTester(t, &d, &prefs, "en", 780, 3200, false, false)
	text := func(k string) string { return galleryText("en", k) }

	mustClick(t, tt, text("callQuestionStoryInteractive"))
	advanceQuestionStory(t, tt, &d, qStoryBlockingAtMs+100)
	mustClick(t, tt, text("callAskSeriesCustomers"))
	mustClick(t, tt, text("callAskSend"))

	advanceQuestionStory(t, tt, &d, qStoryInTurnAtMs+100)
	mustClick(t, tt, text("callQuestionStoryInTurnOpt1"))
	mustClick(t, tt, text("callAskSend"))

	advanceQuestionStory(t, tt, &d, qStorySkipAtMs+100)
	mustClick(t, tt, text("callAskSkip"))

	// Scenario 4: choose direct in-turn "Reply" instead of "Send next turn".
	advanceQuestionStory(t, tt, &d, qStoryQueueAtMs+100)
	mustClick(t, tt, text("callQuestionStoryQueueOpt1"))
	mustClick(t, tt, text("callAskSend"))
	if d.qQueued.phase != questionDelivered || d.receiptDispatched || d.hasTurn2() {
		t.Fatalf("direct reply should settle in Turn 1 without Turn 2: phase=%v dispatched=%v hasTurn2=%v", d.qQueued.phase, d.receiptDispatched, d.hasTurn2())
	}

	// Playback must finish right at qStoryTurn1EndMs (never idling through unused Turn 2 milestones).
	advanceQuestionStory(t, tt, &d, qStoryEndMs)
	tt.Advance(900 * time.Millisecond)
	if d.playing {
		t.Fatal("direct reply story did not stop after Turn 1 closing prose")
	}
	if d.elapsed >= qStoryTurn2DispatchMs {
		t.Fatalf("direct reply idled into Turn 2 window: elapsed=%d turn1End=%d turn2Dispatch=%d", d.elapsed, qStoryTurn1EndMs, qStoryTurn2DispatchMs)
	}
	if !tt.HasText(text("callQuestionStoryProse4Direct")) {
		t.Fatal("direct reply did not render Turn 1 direct closing prose")
	}
	if tt.HasText(text("callAskReceiptName")) {
		t.Fatal("direct reply must not drop a Turn 2 answer receipt card")
	}
	if !tt.HasText(text("callStoryReplayLive")) {
		t.Fatal("completed direct reply flow should show Replay live button, not awaiting input")
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("completed direct reply flow kept scheduling frames")
	}
}

func TestToolCallQuestionStoryPlaybackControlsAndLocaleSwitch(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var d toolCallQuestionStoryDemo
	var prefs toolCallIconSettings
	tt := newQuestionStoryTester(t, &d, &prefs, "zh-Hans", 780, 3200, true, false)
	text := func(k string) string { return galleryText("zh-Hans", k) }

	// Advance briefly, then pause -> elapsed must freeze and resume must continue.
	advanceQuestionStory(t, tt, &d, 900)
	mustClick(t, tt, text("callStoryPause"))
	if !d.paused {
		t.Fatal("Pause button did not pause playback")
	}
	frozenAt := d.elapsed
	tt.Advance(500 * time.Millisecond)
	if d.elapsed != frozenAt {
		t.Fatalf("paused timeline still advanced: before=%d after=%d", frozenAt, d.elapsed)
	}

	// Switch speed to 4x and resume -> 200ms wall clock advances ~800ms story time.
	mustClick(t, tt, "4×")
	if d.speed != qStorySpeed4x {
		t.Fatalf("speed did not switch to 4x: %q", d.speed)
	}
	mustClick(t, tt, text("callStoryResume"))
	if d.paused {
		t.Fatal("Resume button did not unpause playback")
	}
	tt.Advance(200 * time.Millisecond)
	if d.elapsed-frozenAt < 700 {
		t.Fatalf("4x speed did not accelerate timeline: delta=%dms", d.elapsed-frozenAt)
	}

	// Mid-playback locale switch zh-Hans -> en preserves progress and updates rendered copy + name width.
	zhNameWidth := d.nameWidth.width
	elapsedBeforeLocale := d.elapsed
	tt.SetLocale("en")
	tt.Frame()
	if d.elapsed < elapsedBeforeLocale {
		t.Fatalf("locale switch reset elapsed time: before=%d after=%d", elapsedBeforeLocale, d.elapsed)
	}
	if d.nameWidth.locale != "en" || d.nameWidth.width == 0 || d.nameWidth.width == zhNameWidth {
		t.Fatalf("locale switch did not recalculate name width: locale=%q zh=%.1f en=%.1f", d.nameWidth.locale, zhNameWidth, d.nameWidth.width)
	}
	if !tt.HasText(galleryText("en", "callQuestionStoryUserTurn1")) {
		t.Fatal("locale switch to en did not update Turn 1 user bubble")
	}

	// Finish playback and replay from start via Replay live button.
	mustClick(t, tt, galleryText("en", "callStorySkipToEnd"))
	if d.playing || !tt.HasText(galleryText("en", "callStoryReplayLive")) {
		t.Fatal("skip to end did not reveal Replay live button")
	}
	mustClick(t, tt, galleryText("en", "callStoryReplayLive"))
	if !d.playing || d.elapsed != 0 || d.receiptDispatched || d.speed != qStorySpeed4x {
		t.Fatalf("Replay live did not cleanly restart while preserving speed: playing=%v elapsed=%d dispatched=%v speed=%q",
			d.playing, d.elapsed, d.receiptDispatched, d.speed)
	}
}

func TestToolCallQuestionStoryCatalogPreview(t *testing.T) {
	s := New()
	defer s.Close()
	entry, ok := LookupCatalogCode("ToolCall-05")
	if !ok || entry.ID != "tool-call-question-story" || entry.Index != 756 {
		t.Fatalf("unexpected ToolCall-05 catalog entry: ok=%v entry=%+v", ok, entry)
	}
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() {
			s.browserPreview(entry)
		})
	}, 420, 180)
	tt.SetLocale("zh-Hans")
	if !tt.HasText(galleryText("zh-Hans", "callHeadAskName")) || !tt.HasText(galleryText("zh-Hans", "callAskReceiptName")) {
		t.Fatalf("ToolCall-05 catalog preview missing question or receipt card: %v", tt.Texts())
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("ToolCall-05 catalog preview scheduled frames at rest")
	}
}

func TestToolCallQuestionStoryBlockingGuardOptionalStatusAndDeferNoDeadlock(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			var d toolCallQuestionStoryDemo
			var prefs toolCallIconSettings
			tt := newQuestionStoryTester(t, &d, &prefs, locale, 780, 3200, true, false)
			text := func(k string) string { return galleryText(locale, k) }

			// Switch to interactive mode and 4x speed to exercise blocking overshoot protection.
			mustClick(t, tt, text("callQuestionStoryInteractive"))
			mustClick(t, tt, "4×")
			tt.Advance(2 * time.Second) // 8000ms story time at 4x — must clamp strictly at qStoryBlockingAtMs.

			if d.playing || d.elapsed != qStoryBlockingAtMs || d.qBlocking.phase != questionPending {
				t.Fatalf("blocking gate did not clamp and halt playback: playing=%v elapsed=%d want=%d phase=%v",
					d.playing, d.elapsed, qStoryBlockingAtMs, d.qBlocking.phase)
			}
			// Global status bar shows amber "Awaiting decision" exclusively while blocked.
			if !tt.HasText(text("callStoryAwaitingInput")) {
				t.Fatalf("missing blocking %q pill in status bar", text("callStoryAwaitingInput"))
			}
			// No streaming assistant text or typing caret may appear below the blocking question.
			for _, s := range tt.Texts() {
				if strings.HasSuffix(s, "|") {
					t.Fatalf("live typing caret rendered while blocked on blocking question: %q", s)
				}
			}
			if tt.HasText(text("callQuestionStoryInTurnPrompt")) || d.qInTurn.phase != questionHistory {
				t.Fatal("downstream content leaked below unanswered blocking question")
			}
			// Blocking question card must not repeat redundant waiting copy in the footer.
			if tt.HasText(text("callAskNativeHint")) {
				t.Fatal("blocking question card repeated redundant waiting copy in footer")
			}

			// Answer blocking question -> playback resumes, prose-2 renders, and deferrable questions arrive.
			mustClick(t, tt, text("callAskSeriesCustomers"))
			mustClick(t, tt, text("callAskSend"))
			if !d.playing || d.qBlocking.phase != questionDelivered {
				t.Fatalf("answering blocking question did not resume playback: playing=%v phase=%v", d.playing, d.qBlocking.phase)
			}
			if tt.HasText(text("callStoryAwaitingInput")) {
				t.Fatal("Awaiting decision pill stayed visible after blocking question was answered")
			}

			// Advance to Scenario 2 (deferrable): work continues, status bar reports 1 optional question (not Awaiting decision).
			advanceQuestionStory(t, tt, &d, qStoryInTurnAtMs+200)
			if !d.playing || d.qInTurn.phase != questionPending {
				t.Fatalf("deferrable question unexpectedly paused playback: playing=%v phase=%v", d.playing, d.qInTurn.phase)
			}
			if tt.HasText(text("callStoryAwaitingInput")) {
				t.Fatal("status bar showed amber Awaiting decision for a deferrable question")
			}
			if !tt.HasText(text("callQuestionStoryRunningOptionalOne")) {
				t.Fatalf("missing %q running-optional status pill: texts=%v", text("callQuestionStoryRunningOptionalOne"), tt.Texts())
			}

			// Advance to Scenario 3 while Scenario 2 is still unanswered -> 2 optional questions.
			advanceQuestionStory(t, tt, &d, qStorySkipAtMs+200)
			wantTwo := galleryText(locale, "callQuestionStoryRunningOptionalMany", map[string]any{"count": 2})
			if !d.playing || !tt.HasText(wantTwo) || tt.HasText(text("callStoryAwaitingInput")) {
				t.Fatalf("expected running status %q with 2 optional questions: playing=%v texts=%v", wantTwo, d.playing, tt.Texts())
			}

			// Answer one deferrable question (qInTurn) and click "Answer later" on the remaining deferrable questions.
			mustClick(t, tt, text("callQuestionStoryInTurnOpt1"))
			mustClick(t, tt, text("callAskSend"))
			if d.qInTurn.phase != questionDelivered || !d.playing {
				t.Fatalf("answering deferrable question failed: phase=%v playing=%v", d.qInTurn.phase, d.playing)
			}
			mustClick(t, tt, text("callAskLater"))
			if d.qParkSkip.phase != questionParked || !d.playing {
				t.Fatalf("clicking Answer later stalled playback: phase=%v playing=%v", d.qParkSkip.phase, d.playing)
			}

			advanceQuestionStory(t, tt, &d, qStoryQueueAtMs+200)
			if d.qQueued.phase != questionPending || !d.playing {
				t.Fatalf("Scenario 4 did not arrive while continuing: phase=%v playing=%v", d.qQueued.phase, d.playing)
			}
			mustClick(t, tt, text("callAskLater"))
			if d.qQueued.phase != questionParked || !d.playing {
				t.Fatalf("deferring Scenario 4 stalled playback: phase=%v playing=%v", d.qQueued.phase, d.playing)
			}

			// With zero pending interactive actions remaining, playback must complete cleanly without deadlocking.
			advanceQuestionStory(t, tt, &d, qStoryEndMs)
			tt.Advance(900 * time.Millisecond)
			if d.playing {
				t.Fatalf("interactive playback deadlocked after deferring remaining questions: elapsed=%d", d.elapsed)
			}
			if tt.HasText(text("callStoryAwaitingInput")) {
				t.Fatal("completed playback still showed Awaiting decision")
			}
			if !tt.HasText(text("callStoryReplayLive")) {
				t.Fatal("completed playback did not settle to Replay live")
			}
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatal("completed deferred flow kept scheduling frames")
			}
		})
	}
}

func TestToolCallQuestionStoryQueueCard2Card3AndMultipleCards(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	const locale = "en"
	text := func(k string) string { return galleryText(locale, k) }
	turnReceipt := galleryText(locale, "callAskTurnReceipt", map[string]any{"asked": 1, "answered": 2})

	for _, tc := range []struct {
		name     string
		queue2   bool
		queue3   bool
		queue4   bool
		wantMask [3]bool
	}{
		{"card2-alone", true, false, false, [3]bool{true, false, false}},
		{"card3-alone", false, true, false, [3]bool{false, true, false}},
		{"multiple-queued", true, true, true, [3]bool{true, true, true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d toolCallQuestionStoryDemo
			var prefs toolCallIconSettings
			tt := newQuestionStoryTester(t, &d, &prefs, locale, 780, 3600, true, false)

			mustClick(t, tt, text("callQuestionStoryInteractive"))
			advanceQuestionStory(t, tt, &d, qStoryBlockingAtMs+100)
			mustClick(t, tt, text("callAskSeriesCustomers"))
			mustClick(t, tt, text("callAskSend"))

			// Card 2 (qInTurn)
			advanceQuestionStory(t, tt, &d, qStoryInTurnAtMs+100)
			if tc.queue2 {
				mustClick(t, tt, text("callQuestionStoryInTurnOpt2"))
				mustClick(t, tt, text("callAskQueue"))
				if d.qInTurn.phase != questionQueued || !d.hasTurn2() {
					t.Fatalf("card 2 queue failed: phase=%v hasTurn2=%v", d.qInTurn.phase, d.hasTurn2())
				}
			} else {
				mustClick(t, tt, text("callQuestionStoryInTurnOpt1"))
				mustClick(t, tt, text("callAskSend"))
			}

			// Card 3 (qParkSkip)
			advanceQuestionStory(t, tt, &d, qStorySkipAtMs+100)
			if tc.queue3 {
				mustClick(t, tt, text("callQuestionStorySkipOpt2"))
				mustClick(t, tt, text("callAskQueue"))
				if d.qParkSkip.phase != questionQueued || !d.hasTurn2() {
					t.Fatalf("card 3 queue failed: phase=%v hasTurn2=%v", d.qParkSkip.phase, d.hasTurn2())
				}
			} else {
				mustClick(t, tt, text("callAskSkip"))
			}

			// Card 4 (qQueued)
			advanceQuestionStory(t, tt, &d, qStoryQueueAtMs+100)
			if tc.queue4 {
				mustClick(t, tt, text("callQuestionStoryQueueOpt2"))
				mustClick(t, tt, text("callAskQueue"))
				if d.qQueued.phase != questionQueued || !d.hasTurn2() {
					t.Fatalf("card 4 queue failed: phase=%v hasTurn2=%v", d.qQueued.phase, d.hasTurn2())
				}
			} else {
				mustClick(t, tt, text("callAskLater"))
			}

			// Advance through Turn 2 dispatch and completion, then let handoffs settle.
			advanceQuestionStory(t, tt, &d, qStoryEndMs+50)
			tt.Advance(900 * time.Millisecond)

			if d.playing {
				t.Fatalf("story did not finish cleanly: elapsed=%d", d.elapsed)
			}
			if !d.receiptDispatched || d.dispatchedMask != tc.wantMask {
				t.Fatalf("unexpected Turn 2 dispatch: dispatched=%v mask=%v want=%v", d.receiptDispatched, d.dispatchedMask, tc.wantMask)
			}
			if tc.queue2 {
				if d.qInTurn.phase != questionDelivered || d.qInTurn.receipt != "callAskNext" {
					t.Fatalf("card 2 did not settle from queued: phase=%v receipt=%q", d.qInTurn.phase, d.qInTurn.receipt)
				}
				wantHead := text("callAskReceiptName") + " " + text("callQuestionStoryInTurnOpt2") + " · " + text("callQuestionStoryInTurnTopic") + " " + turnReceipt
				if _, ok := tt.AccessByRole(ui.RoleDisclosure, wantHead); !ok {
					t.Fatalf("missing card 2 Turn 2 receipt %q: texts=%v", wantHead, tt.Texts())
				}
			}
			if tc.queue3 {
				if d.qParkSkip.phase != questionDelivered || d.qParkSkip.receipt != "callAskNext" {
					t.Fatalf("card 3 did not settle from queued: phase=%v receipt=%q", d.qParkSkip.phase, d.qParkSkip.receipt)
				}
				wantHead := text("callAskReceiptName") + " " + text("callQuestionStorySkipOpt2") + " · " + text("callQuestionStorySkipTopic") + " " + turnReceipt
				if _, ok := tt.AccessByRole(ui.RoleDisclosure, wantHead); !ok {
					t.Fatalf("missing card 3 Turn 2 receipt %q: texts=%v", wantHead, tt.Texts())
				}
			}
			if tc.queue4 {
				if d.qQueued.phase != questionDelivered || d.qQueued.receipt != "callAskNext" {
					t.Fatalf("card 4 did not settle from queued: phase=%v receipt=%q", d.qQueued.phase, d.qQueued.receipt)
				}
				wantHead := text("callAskReceiptName") + " " + text("callQuestionStoryQueueOpt2") + " · " + text("callQuestionStoryQueueTopic") + " " + turnReceipt
				if _, ok := tt.AccessByRole(ui.RoleDisclosure, wantHead); !ok {
					t.Fatalf("missing card 4 Turn 2 receipt %q: texts=%v", wantHead, tt.Texts())
				}
			}
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatal("completed Turn 2 flow kept scheduling frames")
			}
		})
	}
}

func TestToolCallQuestionStoryInteractiveUnansweredProse4(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale+"/pending_then_queue", func(t *testing.T) {
			var d toolCallQuestionStoryDemo
			var prefs toolCallIconSettings
			tt := newQuestionStoryTester(t, &d, &prefs, locale, 780, 3600, true, false)
			text := func(k string) string { return galleryText(locale, k) }

			mustClick(t, tt, text("callQuestionStoryInteractive"))
			advanceQuestionStory(t, tt, &d, qStoryBlockingAtMs+100)
			mustClick(t, tt, text("callAskSeriesCustomers"))
			mustClick(t, tt, text("callAskSend"))

			// Settle earlier optional cards so Preview width is the sole active card.
			advanceQuestionStory(t, tt, &d, qStoryInTurnAtMs+100)
			mustClick(t, tt, text("callQuestionStoryInTurnOpt1"))
			mustClick(t, tt, text("callAskSend"))
			advanceQuestionStory(t, tt, &d, qStorySkipAtMs+100)
			mustClick(t, tt, text("callAskSkip"))

			// Let Turn 1 finish with the optional Preview width card still unanswered.
			advanceQuestionStory(t, tt, &d, qStoryTurn1EndMs+100)
			tt.Advance(900 * time.Millisecond)

			if d.qQueued.phase != questionPending {
				t.Fatalf("expected Preview width card still pending, got %v", d.qQueued.phase)
			}
			if tt.HasText(text("callQuestionStoryProse4Direct")) {
				t.Fatalf("unanswered Preview width card falsely claimed viewport choice was saved: texts=%v", tt.Texts())
			}
			if tt.HasText(text("callQuestionStoryProse4")) {
				t.Fatalf("unanswered Preview width card falsely claimed viewport choice was queued: texts=%v", tt.Texts())
			}
			if !tt.HasText(text("callQuestionStoryProse4Pending")) {
				t.Fatalf("missing pending Turn 1 closing prose %q: texts=%v", text("callQuestionStoryProse4Pending"), tt.Texts())
			}

			// Now answer Preview width with "Send next turn" -> prose-4 updates to queued copy.
			mustClick(t, tt, text("callQuestionStoryQueueOpt2"))
			mustClick(t, tt, text("callAskQueue"))
			tt.Frame()
			if d.qQueued.phase != questionQueued {
				t.Fatalf("expected Preview width to enter queued state, got %v", d.qQueued.phase)
			}
			if !tt.HasText(text("callQuestionStoryProse4")) {
				t.Fatalf("queued Preview width did not switch to queued Turn 1 prose %q: texts=%v", text("callQuestionStoryProse4"), tt.Texts())
			}
		})

		t.Run(locale+"/direct_reply_claims_saved", func(t *testing.T) {
			var d toolCallQuestionStoryDemo
			var prefs toolCallIconSettings
			tt := newQuestionStoryTester(t, &d, &prefs, locale, 780, 3600, false, false)
			text := func(k string) string { return galleryText(locale, k) }

			mustClick(t, tt, text("callQuestionStoryInteractive"))
			advanceQuestionStory(t, tt, &d, qStoryBlockingAtMs+100)
			mustClick(t, tt, text("callAskSeriesCustomers"))
			mustClick(t, tt, text("callAskSend"))

			advanceQuestionStory(t, tt, &d, qStoryInTurnAtMs+100)
			mustClick(t, tt, text("callQuestionStoryInTurnOpt1"))
			mustClick(t, tt, text("callAskSend"))
			advanceQuestionStory(t, tt, &d, qStorySkipAtMs+100)
			mustClick(t, tt, text("callAskSkip"))

			advanceQuestionStory(t, tt, &d, qStoryQueueAtMs+100)
			mustClick(t, tt, text("callQuestionStoryQueueOpt1"))
			mustClick(t, tt, text("callAskSend"))

			advanceQuestionStory(t, tt, &d, qStoryTurn1EndMs+100)
			tt.Advance(900 * time.Millisecond)

			if !tt.HasText(text("callQuestionStoryProse4Direct")) {
				t.Fatalf("answered Preview width did not render saved prose %q: texts=%v", text("callQuestionStoryProse4Direct"), tt.Texts())
			}
		})
	}
}

func TestToolCallQuestionStoryFinishedElapsedStopsReadingClock(t *testing.T) {
	pos := ui.NewSignalFunc(&storyProgress{elapsed: 300}, func(a, b *storyProgress) bool { return *a == *b })
	reads := 0
	tt := newGalleryTester(t, func() {
		row := questionStoryRow{nameKey: "callTraceRead", catID: "read", icon: icons.FileText(), summary: "example.go", startMs: 100, endMs: 1600}
		o := row.options(ui.Current().Locale(), 84, nil, pos)
		read := o.ElapsedFunc
		o.ElapsedFunc = func() string {
			reads++
			return read()
		}
		card.ToolCall(ui.NewSignal(false), o)
	}, 460, 160, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if !tt.HasText("0.2 s") {
		t.Fatal("missing initial elapsed time")
	}
	pos.Set(&storyProgress{elapsed: 900})
	tt.Frame()
	if !tt.HasText("0.8 s") {
		t.Fatal("running row stopped tracking elapsed time")
	}
	pos.Set(&storyProgress{elapsed: 1630})
	tt.Frame()
	finished := reads
	for i := int64(1); i <= 100; i++ {
		pos.Set(&storyProgress{elapsed: 1630 + i*100})
		tt.Frame()
	}
	t.Logf("elapsed label reads over 100 beats after completion: %d", reads-finished)
	if !tt.HasText("1.5 s") || reads != finished {
		t.Fatalf("finished row recalculated its elapsed label %d times", reads-finished)
	}
}
