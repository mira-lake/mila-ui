package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestComposerToolbarCompactionPreservesModelAndRejectsStaleRequest(t *testing.T) {
	t.Run("preserves_model_update_during_compaction", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Composer-04")
		d := &s.Composers.ToolbarForm
		start := ui.NewSignal(false)
		tt := newGalleryTester(t, func() {
			s.View()
			ui.Watch(start.Get, func(active, _ bool) {
				if active {
					d.startCompaction("en")
				}
			})
		}, 1280, 620, reducedMotionTesterOptions)
		tt.SetLocale("en")
		start.Set(true)
		tt.Frame()
		if d.Compaction.Phase != contextmeter.ContextCompactionRunning {
			t.Fatalf("compaction did not start: phase=%v", d.Compaction.Phase)
		}

		// Publish newer Model/ModelIcon on the same Ref while compaction is in flight.
		wantIcon := &ui.SVG{}
		mid := d.Context.Snapshot()
		mid.Model = "Claude Opus 5.5"
		mid.ModelIcon = wantIcon
		if !d.Context.Update(mid.Ref, mid) {
			t.Fatal("failed to publish mid-compaction model update")
		}

		tt.Advance(contextPercentCompactDelay + 200*time.Millisecond)
		tt.Frame()
		after := d.Context.Snapshot()
		if after.Compaction.Phase != contextmeter.ContextCompactionDone {
			t.Fatalf("compaction did not finish: phase=%v", after.Compaction.Phase)
		}
		if after.Model != "Claude Opus 5.5" || after.ModelIcon != wantIcon {
			t.Fatalf("compaction completion clobbered newer model: got (%q,%p) want (%q,%p)", after.Model, after.ModelIcon, "Claude Opus 5.5", wantIcon)
		}
	})

	t.Run("newer_ref_or_request_blocks_stale_completion", func(t *testing.T) {
		for _, mode := range []string{"newer-ref", "newer-request-id"} {
			t.Run(mode, func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/Composer-04")
				d := &s.Composers.ToolbarForm
				start := ui.NewSignal(false)
				tt := newGalleryTester(t, func() {
					s.View()
					ui.Watch(start.Get, func(active, _ bool) {
						if active {
							d.startCompaction("en")
						}
					})
				}, 1280, 620, reducedMotionTesterOptions)
				tt.SetLocale("en")
				start.Set(true)
				tt.Frame()
				if d.Compaction.Phase != contextmeter.ContextCompactionRunning {
					t.Fatalf("compaction did not start: phase=%v", d.Compaction.Phase)
				}

				updated := d.Context.Snapshot()
				origRef := updated.Ref
				origUsed := updated.Used.Amount
				if mode == "newer-ref" {
					updated.Ref.Snapshot = "snap-19"
					updated.Compaction = contextmeter.ContextCompaction{}
				} else {
					updated.Compaction = contextmeter.ContextCompaction{
						ID:     "composer-compact-override",
						Phase:  contextmeter.ContextCompactionRunning,
						Detail: "override",
					}
				}
				if !d.Context.Update(origRef, updated) {
					t.Fatal("failed to publish superseding snapshot")
				}

				tt.Advance(contextPercentCompactDelay + 200*time.Millisecond)
				tt.Frame()
				after := d.Context.Snapshot()
				if after.Ref != updated.Ref || after.Used.Amount != origUsed || after.Compaction.ID != updated.Compaction.ID || after.Compaction.Phase != updated.Compaction.Phase {
					t.Fatalf("%s: stale completion overwrote superseding snapshot: got ref=%+v used=%v comp=%+v", mode, after.Ref, after.Used.Amount, after.Compaction)
				}
			})
		}
	})
}

func TestComposerConversationCompactionNeverDispatchesWhileHidden(t *testing.T) {
	for _, mode := range []string{"route-away", "window-hidden", "original-size-window-hidden"} {
		t.Run(mode, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Composer-07")
			builds := 0
			tt := newGalleryTester(t, func() {
				builds++
				s.View()
			}, 1280, 900, reducedMotionTesterOptions)
			tt.SetLocale("en")
			tt.Frame()
			if mode == "original-size-window-hidden" {
				clickOriginalSize(t, tt, "Original-size preview")
			}

			d := &s.Composers.ConversationForm
			state := &d.toolbar.Composer
			clickTarget := func(label string) {
				t.Helper()
				if mode == "original-size-window-hidden" {
					clickOriginalSize(t, tt, label)
				} else {
					mustClick(t, tt, label)
				}
			}
			clickTarget("Message composer")
			tt.Type("/compact")
			tt.Key(ui.Ctrl, ui.KeyEnter)
			tt.Frame()
			tt.Type("Send after hidden")
			tt.Key(0, ui.KeyEnter)
			clickTarget("Complete Turn")
			if d.toolbar.Compaction.Phase != contextmeter.ContextCompactionRunning || len(d.messages) != 0 || state.OrchestrationTurnCount() != 1 {
				t.Fatalf("barrier compaction did not start cleanly: phase=%v msgs=%d turns=%d", d.toolbar.Compaction.Phase, len(d.messages), state.OrchestrationTurnCount())
			}

			if mode == "route-away" {
				s.RestoreBrowserLocation("#components?q=unmatched-component")
			} else {
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			tt.Advance(200 * time.Millisecond) // Drain click and route-transition frames well before compaction due.
			before := builds
			tt.Advance(contextPercentCompactDelay + 500*time.Millisecond)
			if builds != before || tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("hidden Composer-07 woke gallery: %d -> %d pending=%v", before, builds, tt.FrameRequested())
			}
			if d.toolbar.Compaction.Phase != contextmeter.ContextCompactionRunning || len(d.messages) != 0 || state.OrchestrationTurnCount() != 1 {
				t.Fatalf("hidden Composer-07 completed compaction or dispatched queued turn: phase=%v msgs=%+v turns=%d", d.toolbar.Compaction.Phase, d.messages, state.OrchestrationTurnCount())
			}
			tt.Frame()
			if len(d.messages) != 0 || d.toolbar.Compaction.Phase != contextmeter.ContextCompactionRunning {
				t.Fatalf("unrelated hidden rebuild dispatched queued turn: phase=%v msgs=%+v", d.toolbar.Compaction.Phase, d.messages)
			}

			if mode == "route-away" {
				s.RestoreBrowserLocation("#components/Composer-07")
			} else {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			if d.toolbar.Compaction.Phase != contextmeter.ContextCompactionRunning || len(d.messages) != 0 {
				t.Fatalf("return immediately dispatched across hidden interval: phase=%v msgs=%+v", d.toolbar.Compaction.Phase, d.messages)
			}
			tt.Advance(contextPercentCompactDelay)
			tt.Frame()
			if d.toolbar.Compaction.Phase != contextmeter.ContextCompactionDone || len(d.messages) != 1 || d.messages[0].text != "Send after hidden" || state.OrchestrationTurnCount() != 0 {
				t.Fatalf("visible return did not complete compaction and dispatch queued turn: phase=%v msgs=%+v turns=%d", d.toolbar.Compaction.Phase, d.messages, state.OrchestrationTurnCount())
			}
		})
	}
}

func TestComposerMinimalModeAndQueuedFallback(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-07")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	tt.Frame()
	clickOriginalSize(t, tt, "Original-size preview")

	d := &s.Composers.ConversationForm
	// Switch WorkingBar to Minimal mode without activity mark and disable orchestration queue.
	d.tray.WorkingSettings.mode = "minimal"
	d.tray.WorkingSettings.showActivity = false
	d.tray.changed.Notify()
	d.preferences.FollowUpMode.Set("steer") // Disabled FollowUpMode must not bypass minimal fallback when queue is off.
	d.preferences.QueueEnabled.Set(false)
	tt.Frame()

	if !tt.HasText("Working") {
		t.Fatal("minimal WorkingBar did not render status line in Composer-07")
	}
	if tt.HasText("Details") {
		t.Fatal("minimal WorkingBar should omit Details button")
	}

	// Sending while running with QueueEnabled=false queues into B-zone dashed speechbubble fallback.
	clickOriginalSize(t, tt, "Message composer")
	tt.Type("Queued A in minimal mode")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	if d.toolbar.Composer.OrchestrationTurnCount() != 1 || len(d.messages) != 0 {
		t.Fatalf("expected unified queue turn with minimal fallback display: rail=%d sent=%+v", d.toolbar.Composer.OrchestrationTurnCount(), d.messages)
	}
	if !tt.HasText("Queued A in minimal mode") || !tt.HasText("Queued") {
		t.Fatal("B-zone minimal queued bubble did not render text and Queued caption")
	}

	// Re-enabling queue and sending B must preserve FIFO order: A dispatches before B.
	d.preferences.QueueEnabled.Set(true)
	d.preferences.FollowUpMode.Set("queue")
	tt.Frame()
	clickOriginalSize(t, tt, "Message composer")
	tt.Type("Queued B after re-enable")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	clickOriginalSize(t, tt, "Complete Turn")
	if len(d.messages) != 1 || d.messages[0].text != "Queued A in minimal mode" {
		t.Fatalf("Complete Turn did not preserve FIFO order (A before B): sent=%+v", d.messages)
	}
	clickOriginalSize(t, tt, "Complete Turn")
	if len(d.messages) != 2 || d.messages[1].text != "Queued B after re-enable" {
		t.Fatalf("second Complete Turn did not dispatch B: sent=%+v", d.messages)
	}
}

func TestComposerStageWidthToggleRegularAndExpanded(t *testing.T) {
	// Verify Composer-08 live preview stage toggles Regular (680) <-> Expanded (960)
	// while keeping draft intact and settings cards bounded below.
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-08")
	tt := newGalleryTester(t, s.View, 1680, 960)
	tt.SetLocale("en")
	tt.Frame()

	edReg, ok := tt.Find("Message composer")
	if !ok {
		t.Fatal("Composer-08 live editor not found")
	}
	clickOriginalSize(t, tt, "Message composer")
	tt.Type("Preserve across width toggle")
	tt.Frame()
	regW := edReg.W

	clickOriginalSize(t, tt, "Expanded")
	tt.Frame()
	tt.Frame()

	edExp, ok := tt.Find("Message composer")
	if !ok {
		t.Fatal("Composer-08 live editor missing after switching to Expanded")
	}
	if edExp.W <= regW+200 {
		t.Fatalf("Composer-08 editor did not widen in Expanded mode: regular=%.1f expanded=%.1f", regW, edExp.W)
	}
	if s.Composers.SettingsForm.Composer.Text != "Preserve across width toggle" {
		t.Fatalf("Composer-08 draft lost across width switch: %q", s.Composers.SettingsForm.Composer.Text)
	}

	regular := originalSizeBounds(t, tt, "Regular").Center()
	tt.ClickAt(regular)
	tt.Frame()
	if !originalSizeBounds(t, tt, "Regular").Contains(regular) {
		t.Fatal("changing the preview width moved Regular away from the pointer")
	}

	// Verify Composer-07 original-size conversation stage switches Regular <-> Expanded.
	s.RestoreBrowserLocation("#components/Composer-07")
	tt.Frame()
	clickOriginalSize(t, tt, "Original-size preview")
	convReg := originalSizeBounds(t, tt, "Message composer")
	clickOriginalSize(t, tt, "Expanded")
	tt.Frame()
	convExp := originalSizeBounds(t, tt, "Message composer")
	if convExp.W <= convReg.W+200 {
		t.Fatalf("Composer-07 editor did not widen in Expanded mode: regular=%.1f expanded=%.1f", convReg.W, convExp.W)
	}
	clickOriginalSize(t, tt, "Regular")
	tt.Frame()
	convBack := originalSizeBounds(t, tt, "Message composer")
	if convBack.W >= convExp.W-200 {
		t.Fatalf("Composer-07 editor did not return to Regular width: expanded=%.1f back=%.1f", convExp.W, convBack.W)
	}
}

func TestComposerSettingsIdleAndStreamingState(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-08")
	tt := newGalleryTester(t, s.View, 1440, 960)
	tt.SetLocale("en")
	tt.Frame()

	// Default Idle state: WorkingBar is hidden, no empty orchestration rail, no Stop button.
	if tt.HasText("1m 24s") {
		t.Fatal("Composer-08 Idle state must not render WorkingBar")
	}
	if _, ok := tt.Find("Stop"); ok {
		t.Fatal("Composer-08 Idle state must not show Stop button")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Pause automatic queue dispatch"); ok {
		t.Fatal("Composer-08 Idle state with empty queue must not render empty orchestration rail")
	}

	// Switch to Streaming: WorkingBar appears, Stop button appears, still no empty orchestration rail,
	// and fallback status copy matches Streaming mode instead of instructing to switch to Streaming.
	clickOriginalSize(t, tt, "Streaming")
	tt.Frame()
	if !tt.HasText("1m 24s") {
		t.Fatal("Composer-08 Streaming state did not render WorkingBar")
	}
	if _, ok := tt.Find("Stop"); !ok {
		t.Fatal("Composer-08 Streaming state with empty draft must show Stop button")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Pause automatic queue dispatch"); ok {
		t.Fatal("Composer-08 Streaming state with empty queue should not show empty orchestration rail")
	}
	if tt.HasText("switch to Streaming") {
		t.Fatal("Composer-08 Streaming fallback hint still directs the reader to switch to Streaming")
	}

	// Clicking Stop returns to Idle and hides WorkingBar again.
	clickOriginalSize(t, tt, "Stop")
	tt.Frame()
	if tt.HasText("1m 24s") || !tt.HasText("Current turn stopped.") {
		t.Fatal("Composer-08 Stop did not return to Idle and report stopped status")
	}

	// Switching back to Streaming clears the stale stopped status and lets Enter enqueue a message,
	// after which the real orchestration pause button becomes reachable.
	clickOriginalSize(t, tt, "Streaming")
	tt.Frame()
	if tt.HasText("Current turn stopped.") || !tt.HasText("1m 24s") {
		t.Fatal("switching back to Streaming did not clear stale stopped status or show WorkingBar")
	}
	clickOriginalSize(t, tt, "Message composer")
	tt.Type("Queued from settings preview")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if s.Composers.SettingsForm.Composer.OrchestrationTurnCount() != 1 {
		t.Fatalf("Composer-08 Streaming submit did not enqueue turn: count=%d",
			s.Composers.SettingsForm.Composer.OrchestrationTurnCount())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Pause automatic queue dispatch"); !ok {
		t.Fatal("Composer-08 orchestration pause button was not rendered after enqueueing a turn")
	}
}

func TestComposerSettingsSingleHeadingAndWrappingHint(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Composer-08")
			tt := newGalleryTester(t, s.View, 1440, 960)
			tt.SetLocale(lang)
			tt.Frame()

			entry, ok := LookupCatalogCode("Composer-08")
			if !ok {
				t.Fatal("Composer-08 not registered")
			}
			pageTitle := displayName(lang, entry)
			settingsTitle := composerSettingsCopy(lang, "Title")
			pageTitleCount := 0
			dupSettingsTitleCount := 0
			for _, node := range tt.AccessAll() {
				if node.Bounds.X < navigationWidth {
					continue
				}
				if node.Name == pageTitle {
					pageTitleCount++
				} else if node.Name == settingsTitle {
					dupSettingsTitleCount++
				}
			}
			if _, heading := tt.AccessByRole(ui.RoleHeading, pageTitle); !heading || pageTitleCount != 1 || dupSettingsTitleCount != 0 {
				t.Fatalf("Composer-08 body heading counts: pageTitle(%q)=%d want 1, extra(%q)=%d want 0",
					pageTitle, pageTitleCount, settingsTitle, dupSettingsTitleCount)
			}

			hintText := composerSettingsCopy(lang, "StatusIdle")
			hint, ok := tt.AccessByRole(ui.RoleStatus, hintText)
			if !ok {
				t.Fatalf("Composer-08 Idle status hint %q missing", hintText)
			}
			editor := originalSizeBounds(t, tt, i18n.TextFor(lang, "composerLabel", nil))
			if lang == "en" {
				// At 680 DIP (Regular), the English Idle hint must wrap onto multiple lines rather than ellipsizing on one line.
				if hint.Bounds.H <= 22 {
					t.Fatalf("Composer-08 English Idle hint remained single-line/truncated: bounds=%+v editor=%+v", hint.Bounds, editor)
				}
			}
			if hint.Bounds.Y < editor.Y+editor.H || hint.Bounds.W <= 0 || hint.Bounds.W > 685 {
				t.Fatalf("Composer-08 Idle hint out of stage geometry: hint=%+v editor=%+v", hint.Bounds, editor)
			}
			d := &s.Composers.SettingsForm
			d.LastAction = "submitted"
			d.LastEvent.Text = strings.Repeat("a long message\n", 100)
			d.receipt.Notify()
			tt.Frame()
			receipt := galleryText(lang, "composerCompletionFeedbackSubmitted", map[string]any{"count": "0", "text": d.LastEvent.Text})
			status, ok := tt.AccessByRole(ui.RoleStatus, receipt)
			if !ok || status.Bounds.H <= 0 || status.Bounds.H > 72 {
				t.Fatalf("submitted receipt height = %+v, mounted=%v", status.Bounds, ok)
			}

		})
	}
}

func TestComposerModuleOffscreenTurnClockPauses(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/composer")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	tt.Frame()

	modKey := browserModuleKey("AI 对话与执行", "AI 输入框")
	doc := s.moduleDocumentState(modKey)

	// Jump to Composer-07 inside the composer module so it enters the viewport.
	doc.jump("Composer-07")
	tt.Frame()
	if doc.Pending != "" {
		t.Fatalf("document jump not consumed: %q", doc.Pending)
	}
	tt.Frame()
	if !s.moduleSectionActive(modKey, "Composer-07") {
		t.Fatal("Composer-07 section did not become active after scrolling into view")
	}

	// Start fresh turns on both Composer-07 (visible) and Composer-06 (check visibility independently).
	convTray := &s.Composers.ConversationModule.tray
	convTray.startTurn()
	tt.Frame()

	// Scroll back to the top of the module so Composer-07 leaves the viewport.
	doc.Scroll.ScrollTo(0, 0)
	tt.Frame()
	tt.Frame()
	if s.moduleSectionActive(modKey, "Composer-07") {
		t.Fatal("Composer-07 section stayed active after scrolling module to top")
	}

	// Advance clock by 3 seconds while Composer-07 is offscreen: TurnTick must not advance.
	tt.Advance(3 * time.Second)
	tt.Frame()
	if convTray.TurnTick != 0 {
		t.Fatalf("offscreen module Composer-07 turn clock advanced to %d, want 0", convTray.TurnTick)
	}

	// Bring Composer-06 into view and confirm its live clock advances while Composer-07 stays paused.
	doc.jump("Composer-06")
	tt.Frame()
	if doc.Pending != "" {
		t.Fatalf("document jump not consumed: %q", doc.Pending)
	}
	tt.Frame()
	orchTray := &s.Composers.OrchestrationModule.composerTopTray
	orchTray.startTurn()
	tt.Frame()
	tt.Advance(2 * time.Second)
	tt.Frame()
	if orchTray.TurnTick < 2 {
		t.Fatalf("visible module Composer-06 turn clock = %d, want >= 2", orchTray.TurnTick)
	}
	if !s.moduleSectionActive(modKey, "Composer-07") && convTray.TurnTick != 0 {
		t.Fatalf("offscreen Composer-07 accrued ticks (%d) while Composer-06 was visible", convTray.TurnTick)
	}

	// Return to Composer-07: hidden seconds must not catch up immediately, then 1 visible second ticks to +1.
	doc.Scroll.ScrollTo(0, 0)
	tt.Frame()
	tt.Frame()
	ticksBeforeOffscreen := convTray.TurnTick
	tt.Advance(2 * time.Second)
	tt.Frame()
	if convTray.TurnTick != ticksBeforeOffscreen {
		t.Fatalf("offscreen Composer-07 advanced from %d to %d", ticksBeforeOffscreen, convTray.TurnTick)
	}
	doc.jump("Composer-07")
	tt.Frame()
	if doc.Pending != "" {
		t.Fatalf("document jump not consumed: %q", doc.Pending)
	}
	tt.Frame()
	if convTray.TurnTick != ticksBeforeOffscreen {
		t.Fatalf("returning to Composer-07 caught up hidden seconds: tick=%d want=%d", convTray.TurnTick, ticksBeforeOffscreen)
	}
	tt.Advance(1100 * time.Millisecond)
	tt.Frame()
	if convTray.TurnTick != ticksBeforeOffscreen+1 {
		t.Fatalf("visible Composer-07 turn clock after 1s = %d, want %d", convTray.TurnTick, ticksBeforeOffscreen+1)
	}
}

func TestComposerTodosRingStillOutsideWorking(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-05")

	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		s.View()
	}, 1280, 900)
	tt.SetLocale("en")
	tt.Frame()

	d := &s.Composers.UtilityRailForm
	// Isolate the Todos ring (keeping its todo.InProgress item active while
	// clearing unrelated background taskmonitor rows and the bar activity mark).
	d.Tasks = nil
	d.WorkingSettings.showActivity = false
	d.WorkingExecKey = "working"
	d.changed.Notify()
	tt.Frame()
	if !tt.FrameRequested() && !tt.Animating() && tt.Timers() == 0 {
		t.Fatal("positive control: active Todos ring should animate while Working")
	}

	for _, phase := range []string{"completed", "stopped", "paused"} {
		d.WorkingExecKey = phase
		d.changed.Notify()
		tt.Frame()
		// Drain any one-shot phase crossfade/spring transitions before checking idle stillness.
		tt.Advance(1500 * time.Millisecond)
		tt.Frame()
		before := builds
		tt.Advance(2 * time.Second)
		if builds != before || tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("phase %q scheduled idle animation frames on Todos ring: builds %d -> %d pending=%v",
				phase, before, builds, tt.FrameRequested())
		}
	}

	// Clicking Stop in Composer-05 must emit a localized receipt, never a raw i18n key.
	d.WorkingExecKey = "working"
	d.changed.Notify()
	tt.Frame()
	mustClick(t, tt, "Stop")
	tt.Frame()
	if strings.Contains(d.LastDetail, "composerOrchFeedback") || (!strings.Contains(d.LastDetail, "stop") && !strings.Contains(d.LastDetail, "Stop")) {
		t.Fatalf("Composer-05 Stop receipt not localized: %q", d.LastDetail)
	}
}

func TestComposerInitialRunningElapsedTicksAndStops(t *testing.T) {
	for _, code := range []string{"Composer-05", "Composer-06", "Composer-07", "Composer-08"} {
		t.Run(code, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, 1440, 960, reducedMotionTesterOptions)
			tt.SetLocale("en")
			tt.Frame()
			if code == "Composer-08" {
				clickOriginalSize(t, tt, "Streaming")
			}
			if !tt.HasText("1m 24s") {
				t.Fatal("missing initial elapsed reading")
			}
			tt.Advance(3100 * time.Millisecond)
			if !tt.HasText("1m 27s") {
				t.Fatal("initial elapsed reading did not advance by three seconds")
			}
			if code == "Composer-07" || code == "Composer-08" {
				clickOriginalSize(t, tt, "Stop")
				tt.Advance(3 * time.Second)
				if tt.Timers() != 0 || tt.HasText("1m 27s") != (code == "Composer-07") {
					t.Fatalf("wrong stopped reading or deadline count: timers=%d", tt.Timers())
				}
			}
		})
	}
}

func TestComposerConversationQueueCopyMatchesPillSemantics(t *testing.T) {
	var d composerConversationDemo
	d.seed("en")
	t.Cleanup(d.close)
	d.toolbar.Composer.EnqueueBlock("First", nil, nil)
	d.toolbar.Composer.EnqueueBlock("Second", nil, nil)

	zh := d.queueFeedback("zh-Hans")
	if zh != "待发 2 轮（共 2 条消息）。" {
		t.Fatalf("zh-Hans queue description contradicts pill semantics: %q", zh)
	}
	en := d.queueFeedback("en")
	if en != "2 turns (2 messages) queued." {
		t.Fatalf("en queue description contradicts pill semantics: %q", en)
	}
}

func (s *State) moduleSectionActive(modKey, code string) bool {
	if s.Mode != "module" || s.Browser.OriginalSizeOpen || s.Browser.Module != modKey {
		return false
	}
	d := s.Browser.ModuleDocuments[modKey]
	if d == nil {
		return false
	}
	entries := browserModuleEntries(modKey)
	if len(entries) != len(d.moduleSections) {
		return false
	}
	for i, entry := range entries {
		if entry.Code == code {
			return d.moduleSections[i].active
		}
	}
	return false
}
