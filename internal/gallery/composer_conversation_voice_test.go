package gallery

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestComposerHandoffTurnClockAndLocalizedReceipts(t *testing.T) {
	for _, tc := range []struct {
		locale          string
		completeBtn     string
		wantHandoffPart string
		wantDoneReceipt string
		wantQueuedPart  string
		wantPausedPart  string
		wantResumedPart string
		wantStoppedText string
	}{
		{
			locale:          "en",
			completeBtn:     "Complete Turn",
			wantHandoffPart: "started round 2",
			wantDoneReceipt: "Current turn completed.",
			wantQueuedPart:  "1 turn (1 message)",
			wantPausedPart:  "Queue paused",
			wantResumedPart: "Queue dispatch resumed.",
			wantStoppedText: "Current turn stopped.",
		},
		{
			locale:          "zh-Hans",
			completeBtn:     "完成当前 Turn",
			wantHandoffPart: "已启动 Turn #2",
			wantDoneReceipt: "当前 Turn 已完成。",
			wantQueuedPart:  "1 轮",
			wantPausedPart:  "队列已暂停",
			wantResumedPart: "队列已恢复派发。",
			wantStoppedText: "当前 Turn 已停止。",
		},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Composer-07")

			builds := 0
			tt := newGalleryTester(t, func() {
				builds++
				s.View()
			}, 1280, 900, reducedMotionTesterOptions)
			tt.SetLocale(tc.locale)
			tt.Frame()
			openLabel := galleryText(tc.locale, "composerOriginalSizeOpen")
			clickOriginalSize(t, tt, openLabel)

			d := &s.Composers.ConversationForm
			if !tt.HasText("1m 24s") {
				t.Fatalf("%s: expected initial round 1 elapsed 1m 24s", tc.locale)
			}
			d.toolbar.Composer.EnqueueBlock("Verify handoff metrics", nil, nil)
			tt.Frame()

			clickOriginalSize(t, tt, tc.completeBtn)
			tt.Frame()
			if d.tray.Round != 2 || !d.tray.TurnFresh {
				t.Fatalf("%s: expected round 2 fresh turn after handoff, got round=%d fresh=%v", tc.locale, d.tray.Round, d.tray.TurnFresh)
			}
			if !tt.HasText("0s") || !tt.HasText("1.9k") {
				t.Fatalf("%s: handoff did not reset elapsed/tokens visibly; texts=%q", tc.locale, tt.Texts())
			}
			if !strings.Contains(d.tray.LastDetail, tc.wantHandoffPart) {
				t.Fatalf("%s: handoff receipt = %q, want substring %q", tc.locale, d.tray.LastDetail, tc.wantHandoffPart)
			}

			// Fresh turn Details metrics stay internally consistent (read <= input, no stale 19,200 cache-read).
			freshMetrics := d.tray.WorkingSettings.metricsForTurn(tc.locale, d.tray.WorkingSettings.snapshot(tc.locale).Ref, false, "", false, d.tray.TurnFresh, d.tray.TurnTick)
			var freshInput, freshRead, freshHit string
			for _, m := range freshMetrics.Snapshot.Metrics {
				switch m.ID {
				case "input":
					freshInput = m.Value
				case "read":
					freshRead = m.Value
				case "hit":
					freshHit = m.Value
				}
			}
			if freshInput != "1,800" || freshRead != "1,200" || freshHit != "66.7" {
				t.Fatalf("%s: fresh turn details inconsistent: input=%q read=%q hit=%q", tc.locale, freshInput, freshRead, freshHit)
			}

			// Visible fresh turn ticks forward cleanly every second.
			tt.Advance(2100 * time.Millisecond)
			tt.Frame()
			if !tt.HasText("2s") {
				t.Fatalf("%s: fresh turn elapsed did not tick to 2s; tick=%d", tc.locale, d.tray.TurnTick)
			}

			// Inactive visible window freezes turn clock with zero wakeups.
			tt.SetWindowActive(false)
			tt.Frame()
			beforeInactive := builds
			tickInactive := d.tray.TurnTick
			tt.Advance(3 * time.Second)
			if builds != beforeInactive || tt.FrameRequested() || tt.Timers() != 0 || d.tray.TurnTick != tickInactive {
				t.Fatalf("%s: inactive window turn clock kept waking: builds %d->%d pending=%v tick %d->%d",
					tc.locale, beforeInactive, builds, tt.FrameRequested(), tickInactive, d.tray.TurnTick)
			}
			tt.SetWindowActive(true)
			tt.Frame()
			if d.tray.TurnTick != tickInactive {
				t.Fatalf("%s: reactivation counted time spent inactive: tick %d -> %d", tc.locale, tickInactive, d.tray.TurnTick)
			}

			// Hidden window freezes turn clock with zero wakeups.
			tt.SetWindowHidden(true)
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			beforeHidden := builds
			tickBefore := d.tray.TurnTick
			tt.Advance(3 * time.Second)
			if builds != beforeHidden || tt.FrameRequested() || tt.Timers() != 0 || d.tray.TurnTick != tickBefore {
				t.Fatalf("%s: hidden turn clock kept waking: builds %d->%d pending=%v tick %d->%d",
					tc.locale, beforeHidden, builds, tt.FrameRequested(), tickBefore, d.tray.TurnTick)
			}
			tt.SetWindowHidden(false)
			tt.Frame()

			// Route leave & return freezes clock while away and does not count time spent off-route.
			s.closeOriginalSize()
			s.RestoreBrowserLocation("#components?q=unmatched-component")
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			beforeAway := builds
			tickAway := d.tray.TurnTick
			tt.Advance(5 * time.Second)
			if builds != beforeAway || tt.FrameRequested() || tt.Timers() != 0 || d.tray.TurnTick != tickAway {
				t.Fatalf("%s: off-route turn clock kept waking: builds %d->%d pending=%v tick %d->%d",
					tc.locale, beforeAway, builds, tt.FrameRequested(), tickAway, d.tray.TurnTick)
			}
			s.RestoreBrowserLocation("#components/Composer-07")
			tt.Frame()
			clickOriginalSize(t, tt, openLabel)
			if d.tray.TurnTick != tickAway {
				t.Fatalf("%s: returning to route jumped elapsed across time away: tick %d -> %d", tc.locale, tickAway, d.tray.TurnTick)
			}

			// Clicking inline Steer on a queued pill preserves the localized steer receipt (not overwritten by OnChange).
			d.toolbar.Composer.EnqueueBlock("Urgent steer follow-up", nil, nil)
			tt.Frame()
			pill, ok := tt.AccessByRole(ui.RoleGroup, "#1 Urgent steer follow-up")
			if !ok {
				t.Fatalf("%s: missing queued pill for steer receipt test", tc.locale)
			}
			tt.MoveTo(ui.Point{X: pill.Bounds.X + pill.Bounds.W/2, Y: pill.Bounds.Y + pill.Bounds.H/2})
			tt.Frame()
			steerLabel := "Send immediately"
			wantSteerPart := "Steered immediately"
			if tc.locale == "zh-Hans" {
				steerLabel = "立即补充发送"
				wantSteerPart = "已立即补充发送"
			}
			steerBtn, ok := tt.AccessByRole(ui.RoleButton, steerLabel)
			if !ok {
				t.Fatalf("%s: missing inline steer button %q", tc.locale, steerLabel)
			}
			tt.ClickAt(ui.Point{X: steerBtn.Bounds.X + steerBtn.Bounds.W/2, Y: steerBtn.Bounds.Y + steerBtn.Bounds.H/2})
			tt.Frame()
			if !strings.Contains(d.tray.LastDetail, wantSteerPart) {
				t.Fatalf("%s: steer receipt overwritten: got %q, want substring %q", tc.locale, d.tray.LastDetail, wantSteerPart)
			}

			// Completing with empty queue settles cleanly with localized completed receipt.
			clickOriginalSize(t, tt, tc.completeBtn)
			tt.Frame()
			if d.tray.WorkingExecKey != "completed" || d.tray.LastDetail != tc.wantDoneReceipt {
				t.Fatalf("%s: empty completion got exec=%q detail=%q, want %q", tc.locale, d.tray.WorkingExecKey, d.tray.LastDetail, tc.wantDoneReceipt)
			}

			// Composer-08 queue/pause/resume/stop receipts stay properly localized in both locales.
			s.closeOriginalSize()
			s.RestoreBrowserLocation("#components/Composer-08")
			tt.Frame()
			mustClick(t, tt, composerSettingsCopy(tc.locale, "PreviewStreaming"))
			tt.Frame()
			sd := &s.Composers.SettingsForm
			sd.Composer.ReplaceDraft("queued settings turn")
			tt.Frame()
			msgLabel := "Message composer"
			if tc.locale == "zh-Hans" {
				msgLabel = "消息输入框"
			}
			mustClick(t, tt, msgLabel)
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if !tt.HasText(tc.wantQueuedPart) {
				t.Fatalf("%s: Composer-08 streaming enqueue did not show localized queue receipt containing %q", tc.locale, tc.wantQueuedPart)
			}
			pauseTip := "Pause automatic queue dispatch"
			resumeTip := "Resume queue dispatch"
			if tc.locale == "zh-Hans" {
				pauseTip = "暂停队列自动派发"
				resumeTip = "恢复队列派发"
			}
			mustClick(t, tt, pauseTip)
			tt.Frame()
			if !tt.HasText(tc.wantPausedPart) {
				t.Fatalf("%s: Composer-08 pause did not show localized receipt containing %q", tc.locale, tc.wantPausedPart)
			}
			mustClick(t, tt, resumeTip)
			tt.Frame()
			if !tt.HasText(tc.wantResumedPart) {
				t.Fatalf("%s: Composer-08 resume did not show localized receipt %q", tc.locale, tc.wantResumedPart)
			}
			stopLabel := "Stop"
			if tc.locale == "zh-Hans" {
				stopLabel = "停止"
			}
			mustClick(t, tt, stopLabel)
			tt.Frame()
			if !tt.HasText(tc.wantStoppedText) {
				t.Fatalf("%s: Composer-08 stop did not show localized receipt %q", tc.locale, tc.wantStoppedText)
			}
		})
	}
}

func TestComposerOrchestrationTurnClockAndExactLabelBoundary(t *testing.T) {
	// Verify exact 36-rune truncation boundary for both ASCII and CJK labels.
	ascii35 := strings.Repeat("a", 35)
	ascii36 := strings.Repeat("b", 36)
	ascii37 := strings.Repeat("c", 37)
	cjk36 := strings.Repeat("测", 36)
	cjk37 := strings.Repeat("试", 37)
	for _, tc := range []struct {
		in, want string
	}{
		{ascii35, ascii35},
		{ascii36, ascii36},
		{ascii37, strings.Repeat("c", 35) + "…"},
		{cjk36, cjk36},
		{cjk37, strings.Repeat("试", 35) + "…"},
	} {
		got := composerTurnBlockLabel(composer.TurnBlock{Label: tc.in}, 36)
		if got != tc.want {
			t.Fatalf("composerTurnBlockLabel(%d runes) = %q, want %q", len([]rune(tc.in)), got, tc.want)
		}
	}

	// Verify Composer-06 dispatch advances its live fresh-turn clock instead of freezing at 0s.
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-06")
	tt := newGalleryTester(t, s.View, 1280, 900, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()

	d := &s.Composers.OrchestrationForm
	mustClick(t, tt, composerOrchCopy("en", "BtnDispatch"))
	tt.Frame()
	if !d.TurnFresh || d.Round != 2 || !tt.HasText("0s") {
		t.Fatalf("Composer-06 dispatch did not start fresh turn 2: fresh=%v round=%d", d.TurnFresh, d.Round)
	}
	tt.Advance(2100 * time.Millisecond)
	tt.Frame()
	if d.TurnTick < 2 || !tt.HasText("2s") {
		t.Fatalf("Composer-06 fresh turn clock froze at %ds (tick=%d)", d.TurnTick, d.TurnTick)
	}
}

func TestComposerConversationNarrow390ViewportClipStatusAndLatestButton(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-07")
	tt := newGalleryTester(t, s.View, 390, 844, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()

	d := &s.Composers.ConversationForm
	tok := s.Appearance.Tokens()

	// Open original-size 390x844 stage, enqueue a message so the bottom status
	// receipt line is active, and verify English receipts never contain CJK text.
	clickOriginalSize(t, tt, "Original-size preview")
	clickOriginalSize(t, tt, "Message composer")
	tt.Type("Verify narrow viewport bounds")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if d.tray.LastDetail == "" {
		t.Fatal("expected non-empty status receipt after enqueuing a message")
	}
	for _, r := range d.tray.LastDetail {
		if r >= 0x4E00 && r <= 0x9FFF {
			t.Fatalf("English Composer-07 status receipt contained CJK text: %q", d.tray.LastDetail)
		}
	}

	// Scroll up into history so conversation messages extend downward past the
	// top of the composer dock and reveal the Return-to-latest button.
	d.transcriptScroll.ScrollTo(0, 0)
	tt.Frame()
	if !d.readingHistory.Peek() {
		t.Fatal("expected readingHistory after scrolling to top of conversation")
	}

	// 1. Return-to-latest button must sit docked right above the composer's top
	// edge (directly above the orchestration rail / top tray), not detached near
	// the top controls bar.
	controlsBottom := float32(0)
	for _, label := range []string{"Composer settings", "Complete Turn"} {
		r := originalSizeBounds(t, tt, label)
		controlsBottom = max(controlsBottom, r.Y+r.H)
	}
	pauseBtn, ok := tt.AccessByRole(ui.RoleButton, "Pause automatic queue dispatch")
	if !ok {
		t.Fatal("missing orchestration rail above composer")
	}
	latestBtn, ok := tt.AccessByRole(ui.RoleButton, "Return to latest")
	if !ok {
		t.Fatal("missing Return to latest button while reading history")
	}
	gapToComposer := pauseBtn.Bounds.Y - (latestBtn.Bounds.Y + latestBtn.Bounds.H)
	if latestBtn.Bounds.Y <= controlsBottom+100 || gapToComposer < 0 || gapToComposer > 28 {
		t.Fatalf("Return to latest button is detached from composer top edge: latest=%+v rail=%+v controlsBottom=%.1f gap=%.1f",
			latestBtn.Bounds, pauseBtn.Bounds, controlsBottom, gapToComposer)
	}

	// 2. Status receipt row sits below the composer stop button and strictly inside
	// the 844px stage without overlapping any visible message text.
	stop := originalSizeBounds(t, tt, "Stop")
	status, ok := tt.AccessByRole(ui.RoleStatus, d.tray.LastDetail)
	if !ok {
		t.Fatalf("missing status receipt %q", d.tray.LastDetail)
	}
	if status.Bounds.Y < stop.Y+stop.H || status.Bounds.Y+status.Bounds.H > 844 {
		t.Fatalf("status receipt overlaps composer or escapes viewport: stop=%+v status=%+v", stop, status.Bounds)
	}

	// 3. Pixels in the bottom margin below the status line (between status bottom
	// and stage bottom) and to the right of the truncated/short status line must
	// remain clean canvas background — no scrolled transcript text may bleed under
	// the composer dock or behind the status row.
	img := tt.Image()
	bottomY := int(status.Bounds.Y + status.Bounds.H + 3)
	if bottomY < 844 {
		for x := 16; x < 374; x += 6 {
			if px := img.RGBAAt(x, bottomY); !composerPixelNear(px, tok.Surface.Canvas) {
				t.Fatalf("transcript bled below composer status row at (%d,%d): got %v, want canvas %+v",
					x, bottomY, px, tok.Surface.Canvas)
			}
		}
	}
	// Also sample the gap directly between the composer bottom and the status row.
	gapY := int(status.Bounds.Y) - 2
	if gapY > int(stop.Y+stop.H) {
		for x := 16; x < 374; x += 6 {
			if px := img.RGBAAt(x, gapY); !composerPixelNear(px, tok.Surface.Canvas) {
				t.Fatalf("transcript bled between composer and status row at (%d,%d): got %v, want canvas %+v",
					x, gapY, px, tok.Surface.Canvas)
			}
		}
	}

	// Clicking Return to latest jumps back to the tail cleanly.
	tt.ClickAt(ui.Point{X: latestBtn.Bounds.X + latestBtn.Bounds.W/2, Y: latestBtn.Bounds.Y + latestBtn.Bounds.H/2})
	tt.Frame()
	if d.readingHistory.Peek() || d.transcriptScroll.Y() != d.transcriptScroll.MaxY() {
		t.Fatalf("Return to latest did not jump back to tail: reading=%v scroll=%v/%v",
			d.readingHistory.Peek(), d.transcriptScroll.Y(), d.transcriptScroll.MaxY())
	}
}

func TestComposerTurnClockBelongsToVisibleTray(t *testing.T) {
	var tray composerTopTray
	tray.reset("en")
	t.Cleanup(tray.close)
	mounted := ui.NewSignal(true)
	scroll := ui.NewScrollState()
	tt := newGalleryTester(t, func() {
		ui.ScrollView().Style(style.Size(style.Fill)).TrackScroll(scroll).Children(func() {
			ui.Show(mounted, func() {
				stage := ui.Column().Style(style.Width(style.Fill), style.Height(240))
				tray.bindTurnClock(stage)
				stage.Children(func() {
					ui.Text(func() string { tray.tick.Get(); tray.changed.Get(); return formatTurnElapsed(tray.TurnTick) })
				})
			})
			ui.Text("Next section").Style(style.Height(280))
		})
	}, 640, 240, reducedMotionTesterOptions)
	check := func(seconds, timers int) {
		t.Helper()
		if tray.TurnTick != seconds || tt.Timers() != timers || tt.FrameRequested() {
			t.Fatalf("turn after %d seconds has tick %d and %d timers, want %d timers and an idle frame", seconds, tray.TurnTick, tt.Timers(), timers)
		}
		if mounted.Peek() && scroll.Y() == 0 && !tt.HasText(formatTurnElapsed(seconds)) {
			t.Fatalf("missing elapsed reading at %d", seconds)
		}
	}
	tt.Frame()
	check(0, 0)
	tray.startTurn()
	tt.Advance(time.Second)
	check(1, 1)
	for _, suspend := range []func(bool){
		tt.SetWindowHidden,
		func(away bool) { tt.SetWindowActive(!away) },
		func(away bool) {
			if away {
				scroll.ScrollTo(0, 260)
			} else {
				scroll.ScrollTo(0, 0)
			}
			tt.Frame()
		},
		func(away bool) { mounted.Set(!away); tt.Frame() },
	} {
		tick := tray.TurnTick
		suspend(true)
		tt.Advance(4 * time.Second)
		check(tick, 0)
		suspend(false)
		tt.Advance(1100 * time.Millisecond)
		check(tick+1, 1)
	}
	tt.Advance(500 * time.Millisecond)
	tray.startTurn()
	tt.Advance(600 * time.Millisecond)
	check(0, 1)
	tray.WorkingExecKey = "stopped"
	tray.changed.Notify()
	tt.Advance(time.Second)
	check(0, 0)
	tray.startTurn()
	tt.Frame()
	check(0, 1)
	tray.close()
	tt.Advance(time.Second)
	check(0, 0)
}

func TestComposerVoicePausesWithItsEditor(t *testing.T) {
	var d composerDemo
	t.Cleanup(d.Composer.Close)
	mounted := ui.NewSignal(true)
	tt := newGalleryTester(t, func() { ui.Show(mounted, func() { renderComposer(&d, false) }) }, 720, 400, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()
	for _, label := range []string{"Start recording", "Finish recording"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	tt.Advance(100 * time.Millisecond)
	mounted.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if d.Composer.Text != "" || d.VoicePhase != recorder.Processing || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatal("detached voice processor kept running")
	}
	mounted.Set(true)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if d.Composer.Text != "" {
		t.Fatal("processing counted hidden time")
	}
	tt.Advance(350 * time.Millisecond)
	if d.Composer.Text != composerCopy("en", "VoiceTranscript") || d.VoicePhase != recorder.Idle {
		t.Fatalf("resumed transcript = %q, phase = %v, timers = %d", d.Composer.Text, d.VoicePhase, tt.Timers())
	}
	tt.Advance(3 * time.Second)
	if tt.Timers() != 0 {
		remaining, _ := tt.NextTimer()
		t.Fatalf("voice did not settle, next timer in %v", remaining)
	}
}

func TestComposerConversationEditorSurvivesLiveSettingsAndQueueHandoff(t *testing.T) {
	var d composerConversationDemo
	d.seed("en")
	t.Cleanup(d.close)
	width := ui.NewSignal("regular")
	mounted := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(mounted, func() {
			stage := ui.Column().Style(style.Size(style.Fill))
			d.bindPlayback(stage, false)
			stage.Children(func() {
				d.renderTurnAction("en")
				ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
					d.transcript().Children(func() {
						ui.Column().Style(style.Width(style.Fill)).Children(func() {
							d.renderMessages(width.Get)
							d.renderDraft(func() float32 { return 680 }, false, width.Get, nil)
						})
					})
				})
			})
		})
	}, 1100, 760, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Message composer")
	editor := d.editor
	tt.Type("draft ")
	tt.Compose("ni", 2)
	width.Set("expanded")
	d.preferences.PlanCardTint.Set(true)
	tt.Frame()
	if !d.composing() || !tt.Focused("Message composer") || editor != d.editor {
		t.Fatal("live preferences interrupted the active input method")
	}
	tt.Type("你")
	tt.Key(0, ui.KeyEnter)
	if d.toolbar.Composer.OrchestrationTurnCount() != 1 {
		t.Fatal("the active turn did not queue the draft")
	}
	click("Complete Turn")
	tt.Frame()
	if len(d.messages) != 1 || d.messages[0].text != "draft 你" || d.tray.TurnTick != 0 || !tt.HasText("0s") {
		t.Fatalf("bad handoff, messages=%+v tick=%d", d.messages, d.tray.TurnTick)
	}
	click("Message composer")
	tt.Type("/compact")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Type("after compaction")
	tt.Key(0, ui.KeyEnter)
	click("Complete Turn")
	tt.Advance(time.Second)
	if d.toolbar.Compaction.Phase != contextmeter.ContextCompactionRunning {
		t.Fatal("compaction did not start")
	}
	mounted.Set(false)
	tt.Frame()
	tt.Advance(contextPercentCompactDelay)
	if tt.Timers() != 0 || tt.FrameRequested() || len(d.messages) != 1 {
		t.Fatalf("detached conversation advanced, timers=%d messages=%d", tt.Timers(), len(d.messages))
	}
	mounted.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	if d.toolbar.Compaction.Phase != contextmeter.ContextCompactionRunning || len(d.messages) != 1 {
		t.Fatal("compaction counted detached time")
	}
	tt.Advance(contextPercentCompactDelay - time.Second*2)
	tt.Frame()
	if len(d.messages) != 2 || d.messages[1].text != "after compaction" || d.toolbar.Composer.OrchestrationTurnCount() != 0 {
		t.Fatalf("did not finish exactly once, messages=%+v", d.messages)
	}
	if d.transcriptScroll.MaxY() <= 0 || d.transcriptScroll.Y() != d.transcriptScroll.MaxY() {
		t.Fatalf("lost tail at %f/%f", d.transcriptScroll.Y(), d.transcriptScroll.MaxY())
	}
	d.transcriptScroll.ScrollTo(0, 50)
	tt.Frame()
	tt.Frame()
	y := d.transcriptScroll.Y()
	d.appendMessage(composerConversationMessage{text: "New reply"})
	tt.Frame()
	tt.Frame()
	if !d.readingHistory.Peek() || y != 50 || d.transcriptScroll.Y() != y {
		t.Fatalf("moved reader from %f to %f", y, d.transcriptScroll.Y())
	}
}

func TestComposerVoiceDraftIsolation(t *testing.T) {
	for _, phase := range []string{"recording", "processing", "round-trip"} {
		t.Run(phase, func(t *testing.T) {
			s, tt := openComposerConversation(t, 1280, 900, theme.AppearanceLight)
			d := &s.Composers.ConversationForm
			state := &d.toolbar.Composer
			clickOriginalSize(t, tt, "Message composer")
			tt.Type("first")
			tt.Key(ui.Alt, ui.KeyDown)
			tt.Type("@README")
			tt.Key(0, ui.KeyEnter)
			png := composerAttachmentsChartPNG()
			if _, ok := d.toolbar.Files.AddPNGBytes("second.png", png); !ok {
				t.Fatal("failed to add second draft attachment")
			}
			tt.Frame()
			second := state.Text
			refs := state.References()
			if state.DraftSlotIndex() != 1 || len(refs) != 1 {
				t.Fatalf("second draft = %q, references = %+v", second, refs)
			}
			tt.Key(ui.Alt, ui.KeyUp)
			if state.Text != "first" {
				t.Fatal("failed to restore the first draft")
			}
			clickOriginalSize(t, tt, "Start recording")
			if phase != "recording" {
				clickOriginalSize(t, tt, "Finish recording")
			}
			clickOriginalSize(t, tt, "Message composer")
			tt.Key(ui.Alt, ui.KeyDown)
			if d.voice.VoicePhase != recorder.Idle {
				t.Fatalf("switching drafts left the recorder active: %v", d.voice.VoicePhase)
			}
			if phase == "round-trip" {
				tt.Key(ui.Alt, ui.KeyUp)
			}
			tt.Advance(time.Second)
			if phase == "round-trip" {
				if state.Text != "first" {
					t.Fatalf("stale recording restored into first slot: %q", state.Text)
				}
				tt.Key(ui.Alt, ui.KeyDown)
			}
			if items := d.toolbar.Files.Items(); len(items) != 1 || items[0].Name != "second.png" || !bytes.Equal(items[0].Data, png) {
				t.Fatal("switching drafts lost the second attachment")
			}
			got := state.References()
			if d.voice.VoicePhase != recorder.Idle || state.DraftSlotIndex() != 1 || state.Text != second || len(got) != 1 || got[0].ID != refs[0].ID || got[0].Token != refs[0].Token {
				t.Fatalf("recording crossed slots, phase %v, draft %q, refs %+v", d.voice.VoicePhase, state.Text, got)
			}
		})
	}
}

func TestComposerShellVoiceStaysInStartingSlot(t *testing.T) {
	var d composerDemo
	d.seed("en")
	t.Cleanup(d.Composer.Close)
	tt := newGalleryTester(t, func() { renderComposer(&d, false) }, 720, 400, reducedMotionTesterOptions)
	tt.SetLocale("en")
	mustClick(t, tt, "Message composer")
	tt.Type("first")
	mustClick(t, tt, "Start recording")
	editor := d.editor
	d.ShortcutKey.Set("enter")
	tt.Frame()
	if editor == nil || d.editor != editor || d.VoicePhase != recorder.Recording {
		t.Fatal("changing the send key interrupted the recording")
	}
	mustClick(t, tt, "Finish recording")
	mustClick(t, tt, "Message composer")
	tt.Key(ui.Alt, ui.KeyDown)
	tt.Advance(time.Second)
	if d.VoicePhase != recorder.Idle || d.Composer.Text != composerCopy("en", "History2") {
		t.Fatalf("unexpected second draft %q", d.Composer.Text)
	}
	tt.Key(ui.Alt, ui.KeyUp)
	if d.Composer.Text != "first" {
		t.Fatalf("unexpected first draft %q", d.Composer.Text)
	}
}

func TestComposerVoiceCheckoutRoundTrip(t *testing.T) {
	s, tt := openComposerConversation(t, 1280, 900, theme.AppearanceDark)
	d := &s.Composers.ConversationForm
	state := &d.toolbar.Composer
	mustClick(t, tt, "Message composer")
	tt.Type("queued")
	tt.Key(0, ui.KeyEnter)
	blocks := state.OrchestrationBlocks()
	if len(blocks) != 1 {
		t.Fatalf("expected one queued message, got %d", len(blocks))
	}
	tt.Type("draft")
	mustClick(t, tt, "Start recording")
	mustClick(t, tt, "Finish recording")
	if !state.CheckoutBlock(blocks[0].ID) || !state.CancelCheckout() {
		t.Fatal("failed to enter and cancel checkout")
	}
	tt.Frame()
	tt.Advance(time.Second)
	if d.voice.VoicePhase != recorder.Idle || state.Text != "draft" || state.OrchestrationMessageCount() != 1 {
		t.Fatalf("a previous recording reached the restored draft %q", state.Text)
	}
}
