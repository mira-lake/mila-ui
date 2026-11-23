package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newQuestionStoryTester(t *testing.T, d *toolCallQuestionStoryDemo, prefs *toolCallIconSettings, locale string, width, height int, dark, reduceMotion bool) *ui.Tester {
	t.Helper()
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	opts := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduceMotion}}
	tt := ui.NewTesterWith(func(c *ui.Context) {
		p := theme.Theme(dark)
		p.Font = galleryfont.Family
		c.SetTheme(p)
		ui.Column(c).Fill().Background(p.Background).Padding(16).Children(func() {
			renderToolCallQuestionStory(c, d, prefs, true)
		})
	}, width, height, opts)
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
			if d.qBlocking.phase != questionPending || !d.qBlocking.open {
				t.Fatalf("scenario 1 did not open pending blocking question: phase=%v open=%v", d.qBlocking.phase, d.qBlocking.open)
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
			if d.qBlocking.phase != questionDelivered || d.qBlocking.open {
				t.Fatalf("scenario 1 did not settle and collapse in place: phase=%v open=%v", d.qBlocking.phase, d.qBlocking.open)
			}

			// 2. Scenario 2 (in-turn mid-flight reply) settles in place.
			advanceQuestionStory(t, tt, &d, qStoryInTurnSubmitMs+100)
			if d.qInTurn.phase != questionDelivered || d.qInTurn.open || d.qInTurn.receipt != "callAskCurrent" {
				t.Fatalf("scenario 2 did not settle in-turn: phase=%v open=%v delivery=%q", d.qInTurn.phase, d.qInTurn.open, d.qInTurn.receipt)
			}

			// 3. Scenario 3 (defer -> resume with draft -> skip in place).
			advanceQuestionStory(t, tt, &d, qStorySkipParkMs+100)
			if d.qParkSkip.phase != questionParked || d.qParkSkip.open {
				t.Fatalf("scenario 3 did not park/defer: phase=%v open=%v", d.qParkSkip.phase, d.qParkSkip.open)
			}
			advanceQuestionStory(t, tt, &d, qStorySkipResumeMs+100)
			if d.qParkSkip.phase != questionPending || !d.qParkSkip.open {
				t.Fatalf("scenario 3 did not resume from deferred state: phase=%v open=%v", d.qParkSkip.phase, d.qParkSkip.open)
			}
			advanceQuestionStory(t, tt, &d, qStorySkipFoldMs+100)
			if d.qParkSkip.phase != questionSkipped || d.qParkSkip.open {
				t.Fatalf("scenario 3 did not skip and fold in place: phase=%v open=%v", d.qParkSkip.phase, d.qParkSkip.open)
			}

			// 4. Scenario 4 (cross-turn "Send next turn"):
			// Immediately after clicking "Send next turn", original card collapses to single line and spins continuously.
			advanceQuestionStory(t, tt, &d, qStoryQueueSubmitMs+150)
			if d.qQueued.phase != questionQueued || d.qQueued.open || d.receiptDispatched {
				t.Fatalf("scenario 4 did not enter spinning queued state: phase=%v open=%v dispatched=%v", d.qQueued.phase, d.qQueued.open, d.receiptDispatched)
			}
			queuedHeader := text("callHeadAskName") + " " + text("callQuestionStoryQueueOpt1") + " · " + text("callQuestionStoryQueueTopic") + " " + text("callAskQueued")
			q4Spinning, okQ4 := tt.AccessByRole(ui.RoleDisclosure, queuedHeader)
			if !okQ4 || q4Spinning.Expanded {
				t.Fatalf("missing collapsed spinning queued question card %q: ok=%v exp=%v", queuedHeader, okQ4, q4Spinning.Expanded)
			}
			if q4Spinning.Bounds.X != prepGroup.Bounds.X {
				t.Fatalf("queued question card must stay top-level aligned: group=%+v q4=%+v", prepGroup.Bounds, q4Spinning.Bounds)
			}
			if !tt.FramePending() {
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

			// Finish auto-play and let Transition handoff settle completely with zero FramePending.
			advanceQuestionStory(t, tt, &d, qStoryEndMs+50)
			tt.Advance(900 * time.Millisecond)
			if d.playing {
				t.Fatal("auto-play did not stop at end")
			}
			if tt.FramePending() {
				t.Fatal("completed ToolCall-05 kept scheduling frames at rest")
			}
			if tt.HasText("Legacy provider") {
				t.Fatal("ToolCall-05 rendered stale Legacy provider text")
			}

			// Clicking the Turn 2 receipt card opens its question/answer detail in place.
			mustClick(t, tt, receiptHeader)
			if !d.receipt.open || !tt.HasText(text("callQuestionStoryQueuePrompt")) || !tt.HasText(text("callAskReceiptDeliveredHint")) {
				t.Fatal("expanding Turn 2 receipt card did not reveal prompt and delivery note")
			}
		})
	}
}

func TestToolCallQuestionStorySkipToEndAndInteractiveMode(t *testing.T) {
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
	if tt.FramePending() {
		t.Fatal("skip to end left FramePending active")
	}

	// Switch to interactive mode: timeline pauses at the first question gate with zero FramePending.
	mustClick(t, tt, text("callQuestionStoryInteractive"))
	if d.mode != qStoryModeInteractive {
		t.Fatalf("mode did not switch to interactive: %q", d.mode)
	}
	advanceQuestionStory(t, tt, &d, qStoryBlockingAtMs+200)
	tt.Advance(350 * time.Millisecond)
	if d.playing || d.qBlocking.phase != questionPending {
		t.Fatalf("interactive mode did not pause at blocking question: playing=%v phase=%v", d.playing, d.qBlocking.phase)
	}
	if tt.FramePending() {
		t.Fatal("interactive question gate kept FramePending spinning")
	}

	// Manually answer Scenario 1 -> timeline resumes.
	mustClick(t, tt, text("callAskSeriesCustomers"))
	mustClick(t, tt, text("callAskSend"))
	if !d.playing || d.qBlocking.phase != questionDelivered {
		t.Fatalf("manual blocking reply did not resume story: playing=%v phase=%v", d.playing, d.qBlocking.phase)
	}
}

func TestToolCallQuestionStoryCatalogPreview(t *testing.T) {
	s := New()
	defer s.Close()
	entry, ok := LookupCatalogCode("ToolCall-05")
	if !ok || entry.ID != "tool-call-question-story" || entry.Index != 756 {
		t.Fatalf("unexpected ToolCall-05 catalog entry: ok=%v entry=%+v", ok, entry)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(12).Children(func() {
			s.browserPreview(c, entry)
		})
	}, 420, 180)
	tt.SetLocale("zh-Hans")
	if !tt.HasText(galleryText("zh-Hans", "callHeadAskName")) || !tt.HasText(galleryText("zh-Hans", "callAskReceiptName")) {
		t.Fatalf("ToolCall-05 catalog preview missing question or receipt card: %v", tt.Texts())
	}
	if tt.FramePending() {
		t.Fatal("ToolCall-05 catalog preview scheduled frames at rest")
	}
}
