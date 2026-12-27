package gallery

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/contextmeter"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestComposerConversationMergedQueueFeedback(t *testing.T) {
	var d composerConversationDemo
	d.seed("en")
	t.Cleanup(d.close)
	state := &d.toolbar.Composer
	a := state.EnqueueBlock("Compare p95", nil, nil)
	b := state.EnqueueBlock("Include retry counts", nil, nil)
	if !state.MergeBlocks(b.ID, a.ID) {
		t.Fatal("could not merge the two messages")
	}
	for locale, counts := range map[string]string{"en": "1 turn (2 messages)", "zh-Hans": "1 轮（共 2 条消息）"} {
		if got := d.queueFeedback(locale); !strings.Contains(got, "1t · 2m") || !strings.Contains(got, counts) {
			t.Errorf("%s merged queue feedback = %q, want 1t · 2m and %q", locale, got, counts)
		}
	}
	d.preferences.QueueEnabled.Set(false)
	if got := d.queueFeedback("en"); !strings.Contains(got, "2 messages") {
		t.Fatalf("expected one bubble per message, got %q", got)
	}
}

func TestComposerConversationQueueReceipts(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-07")
	tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
	d := &s.Composers.ConversationForm
	check := func(want string) {
		t.Helper()
		tt.Frame()
		if got := d.tray.LastDetail; got != want || (want != "" && !tt.HasText(want)) {
			t.Fatalf("conversation receipt = %q, want %q visible", got, want)
		}
	}
	tt.SetLocale("en")
	tt.Frame()
	mustClick(t, tt, "Message composer")
	tt.Type("Compare")
	tt.Key(0, ui.KeyEnter)
	check(d.queueFeedback("en"))
	d.preferences.QueueEnabled.Set(false)
	check("1 message waiting in the conversation.")
	tt.SetLocale("zh-Hans")
	check("对话区有 1 条待发消息。")
	d.preferences.QueueEnabled.Set(true)
	check(d.queueFeedback("zh-Hans"))
	mustClick(t, tt, "管理编排与勾选范围合并")
	mustClick(t, tt, "清空编排")
	check("")

	mustClick(t, tt, "消息输入框")
	tt.Type("/compact")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	check("/compact 等待执行。")
	tt.Type("Retry")
	tt.Key(0, ui.KeyEnter)
	check(d.queueFeedback("zh-Hans"))
	tt.SetLocale("en")
	check(d.queueFeedback("en"))
	mustClick(t, tt, "Manage queue and batch merge")
	mustClick(t, tt, "Remove #1 Retry")
	check("/compact is waiting to run.")
	mustClick(t, tt, "Remove /compact · Hard barrier")
	check("")

	mustClick(t, tt, "Message composer")
	tt.Type("Next")
	tt.Key(0, ui.KeyEnter)
	mustClick(t, tt, "Pause automatic queue dispatch")
	check(composerOrchCopy("en", "FeedbackQueuePaused"))
	d.preferences.QueueEnabled.Set(false)
	check("1 message waiting in the conversation.")
	d.preferences.QueueEnabled.Set(true)
	check(composerOrchCopy("en", "FeedbackQueuePaused"))
	mustClick(t, tt, "Stop")
	d.preferences.QueueEnabled.Set(false)
	check("Current turn stopped.")
}

func TestComposerConversationOrderAndPayload(t *testing.T) {
	module, ok := lookupBrowserModule("composer")
	if !ok {
		t.Fatal("missing AI Composer module")
	}
	var codes []string
	for _, entry := range browserModuleEntries(module) {
		codes = append(codes, entry.Code)
	}
	want := strings.Fields("Composer-01 Composer-02 Composer-03 Composer-04 Composer-05 Composer-06 Composer-07 Composer-08 Composer-09")
	if !slices.Equal(codes, want) {
		t.Fatalf("Composer navigation order = %v, want %v", codes, want)
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-07")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	tt.Frame()
	clickOriginalSize(t, tt, "Original-size preview")
	if _, ok := tt.Find("Goal"); !ok || !tt.HasText("Working") {
		t.Fatal("the assembled conversation must use Composer-06's working tray")
	}
	d := &s.Composers.ConversationForm
	state := &d.toolbar.Composer

	if _, ok := tt.Find("Queue"); ok || d.preferences.submitShortcut() != composer.SubmitEnter {
		t.Fatal("the working composer must hide the delivery menu and default to Enter")
	}
	// Open unified Settings dialog mounting Card 1 (Input) + Card 2 (Completion) + Card 3 (WorkingBar).
	clickOriginalSize(t, tt, "Composer settings")
	editor := d.editor
	clickOriginalSize(t, tt, composerModifiedEnterLabel())
	if editor == nil || editor != d.editor {
		t.Fatal("changing the send key replaced the editor")
	}
	if d.preferences.submitShortcut() != composer.SubmitModEnter {
		t.Fatal("could not choose modified Enter to submit")
	}
	clickOriginalSize(t, tt, "Keyboard shortcuts")
	if !tt.HasText("Alt+Enter") {
		t.Fatal("Keyboard shortcuts popover did not dynamically show Alt+Enter override in Ctrl+Enter mode")
	}
	tt.Key(0, ui.KeyEscape)
	clickOriginalSize(t, tt, "Enter")
	if editor != d.editor {
		t.Fatal("restoring Enter replaced the editor")
	}
	clickOriginalSize(t, tt, "Keyboard shortcuts")
	if !tt.HasText("Ctrl+Enter") && !tt.HasText("⌘+Enter") {
		t.Fatal("Keyboard shortcuts popover did not dynamically switch override to Ctrl/⌘+Enter in Enter mode")
	}
	tt.Key(0, ui.KeyEscape)
	// Scroll down inside the unified 6-card dialog to Card 5 (WorkingBar) and toggle shared WorkingBar settings.
	d.settingsScroll.ScrollTo(0, 1900)
	tt.Frame()
	clickComposerSelect(t, tt, "Activity mark")
	clickOriginalSize(t, tt, "Fluid Orb")
	clickOriginalSize(t, tt, "On the bar · Output speed")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	settings := d.tray.WorkingSettings
	metrics := settings.metrics("en", settings.snapshot("en").Ref, false, "", false)
	if settings.data.Activity != workingIDs[7] || !slices.Contains(metrics.IDs, "speed") ||
		!slices.Equal(metrics.DetailIDs, workingMetricIDs) ||
		d.settingsOpen.Peek() || d.preferences.submitShortcut() != composer.SubmitEnter || !s.Browser.OriginalSizeOpen {
		t.Fatal("the complete Composer unified settings dialog did not apply all shared cards cleanly")
	}
	clickOriginalSize(t, tt, "More actions")
	clickOriginalSize(t, tt, "Commands")
	if !tt.HasText("/compact") || !tt.HasText("/goal") || state.Text != "" {
		t.Fatal("complete Composer did not open its actual commands while preserving the draft")
	}
	tt.Key(0, ui.KeyEscape)

	clickOriginalSize(t, tt, "Message composer")
	mic := originalSizeBounds(t, tt, "Start recording")
	stop := originalSizeBounds(t, tt, "Stop")
	tt.Type("@tests")
	if got := originalSizeBounds(t, tt, "Start recording"); got != mic {
		t.Fatalf("typing moved the microphone from %v to %v", mic, got)
	}
	if got := originalSizeBounds(t, tt, "Queue message"); got != stop {
		t.Fatalf("typing moved the submit target from %v to %v", stop, got)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Type("Confirm the interval")
	if len(state.References()) != 1 {
		t.Fatalf("structured references = %+v", state.References())
	}
	paste := strings.Repeat("request latency sample\n", 12)
	tt.SetClipboard(paste)
	tt.Key(ui.Ctrl, ui.KeyV)
	png := composerAttachmentsChartPNG()
	if _, ok := d.toolbar.Files.AddPNGBytes("queue.png", png); !ok {
		t.Fatal("failed to attach PNG")
	}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	blocks := state.OrchestrationBlocks()
	if len(blocks) != 1 || state.Text != "" || d.toolbar.Files.Len() != 0 {
		t.Fatalf("Enter did not enqueue and clear the sent draft: blocks=%+v, text=%q", blocks, state.Text)
	}
	if feedback := d.queueFeedback("en"); !strings.Contains(feedback, "1 turn (1 message)") {
		t.Fatalf("unexpected single queued turn feedback: %q", feedback)
	}
	message := blocks[0].Messages[0]
	if len(message.References) != 2 || len(message.Attachments) != 2 {
		t.Fatalf("queued reference, inline paste anchor, image, and long paste were not carried: %+v", message)
	}
	file, ok := message.Attachments[0].File()
	if !ok || !bytes.Equal(file.Data, png) {
		t.Fatal("queued image bytes unavailable after draft cleared")
	}
	file.Data[0] = 0
	restoreFile, _ := message.Attachments[0].File()
	if !bytes.Equal(restoreFile.Data, png) {
		t.Fatal("public file read mutated the queued attachment")
	}
	if snippet, ok := message.Attachments[1].PastedSnippet(); !ok || snippet.Text != paste {
		t.Fatalf("queued paste = %+v", snippet)
	}

	state.ReplaceDraft("keep unsent draft")
	state.AddPastedSnippet("unsent pasted text")
	excluded := state.AddDraftAttachment(composer.QueuedAttachment{Kind: "file", Name: "excluded.md"})
	state.ToggleDraftAttachmentIncluded(excluded.ID)
	if _, ok := d.toolbar.Files.AddPNGBytes("unsent.png", png); !ok {
		t.Fatal("failed to attach unsent image")
	}
	if !state.CheckoutBlock(blocks[0].ID) {
		t.Fatal("failed to check out queued message")
	}
	tt.Frame()
	if items, pastes := d.toolbar.Files.Summaries(), state.PastedSnippets(); len(items) != 1 || items[0].Name != "queue.png" ||
		len(pastes) != 1 || pastes[0].Text != paste || len(state.References()) != 2 {
		t.Fatalf("checkout did not restore the selected payload: files=%+v, pastes=%+v", items, pastes)
	}

	clickOriginalSize(t, tt, "Complete Turn")
	if state.OrchestrationTurnCount() != 1 || !state.HasActiveCheckout() {
		t.Fatal("dispatch consumed a checked-out head turn")
	}
	if !state.CancelCheckout() {
		t.Fatal("cancel checkout failed")
	}
	tt.Frame()
	if items, pastes := d.toolbar.Files.Summaries(), state.PastedSnippets(); state.Text != "keep unsent draft" ||
		len(items) != 1 || items[0].Name != "unsent.png" || len(pastes) != 1 || pastes[0].Text != "unsent pasted text" ||
		len(state.DraftAttachments()) != 1 || state.IsDraftAttachmentIncluded(excluded.ID) {
		t.Fatal("cancel lost part of the stashed draft")
	}

	if !state.CheckoutBlock(blocks[0].ID) || !state.CommitCheckout() {
		t.Fatal("commit checkout failed")
	}
	tt.Frame()
	clickOriginalSize(t, tt, "Run next turn")
	if state.OrchestrationTurnCount() != 0 || d.tray.WorkingExecKey != "working" ||
		len(d.messages) != 1 || !slices.Equal(d.messages[0].attachments, []string{"queue.png", message.Attachments[1].Name}) {
		t.Fatalf("dispatch did not adopt the edited turn: %+v", d.messages)
	}
	clickOriginalSize(t, tt, "Message composer")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if state.OrchestrationTurnCount() != 0 || len(d.messages) != 2 || d.messages[1].text != "keep unsent draft" {
		t.Fatal("modified Enter did not supplement the current turn directly")
	}
	if s.Composers.ConversationModule.toolbar.Files != nil || s.Composers.ConversationPreview.toolbar.Files != nil {
		t.Fatal("full-window conversation affected another placement")
	}
}

func TestComposerConversationNarrowAndBarrier(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-07")
	tt := newGalleryTester(t, s.View, 390, 844)
	tt.SetLocale("en")
	tt.Frame()
	clickOriginalSize(t, tt, "Original-size preview")
	editor := originalSizeBounds(t, tt, "Message composer")
	stop := originalSizeBounds(t, tt, "Stop")
	goal := originalSizeBounds(t, tt, "Goal")
	if stop.X+stop.W > 390 || goal.X+goal.W > 390 || goal.Y >= editor.Y || stop.Y+stop.H > 844 {
		t.Fatalf("narrow conversation controls do not fit: editor=%+v stop=%+v goal=%+v", editor, stop, goal)
	}

	d := &s.Composers.ConversationForm
	state := &d.toolbar.Composer
	clickOriginalSize(t, tt, "Message composer")
	tt.Type("/compact")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Frame()
	blocks := state.OrchestrationBlocks()
	if len(blocks) != 1 || blocks[0].Kind != composer.TurnBlockBarrier {
		t.Fatalf("typed compact should queue one barrier: %+v", blocks)
	}
	tt.Type("Send after compact")
	tt.Key(0, ui.KeyEnter)
	clickOriginalSize(t, tt, "Complete Turn")
	if len(d.messages) != 0 || state.OrchestrationTurnCount() != 1 {
		t.Fatal("follow-up crossed a running compaction barrier")
	}
	tt.Advance(contextPercentCompactDelay)
	tt.Frame()
	if len(d.messages) != 1 || d.messages[0].text != "Send after compact" || state.OrchestrationTurnCount() != 0 {
		t.Fatalf("compaction did not resume the queue: %+v", d.messages)
	}
}

func TestComposerVoiceRebuildsAtElapsedSeconds(t *testing.T) {
	var voice composerVoice
	var clock func() time.Time
	state := composer.NewState()
	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		clock = ui.Current().Now
		stage := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill))
		voice.schedule(stage, state)
		stage.Children(func() {
			composer.Composer(state, composer.Options{Voice: voice.options(state)})
		})
	}, 640, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	started := clock()
	mustClick(t, tt, "Start recording")
	if voice.VoiceStarted != started {
		t.Fatalf("recording began at %v, want %v", voice.VoiceStarted, started)
	}
	before := builds
	beforeDeadline := func(deadline time.Time) {
		t.Helper()
		remaining, ok := tt.NextTimer()
		if !ok || remaining <= 17*time.Millisecond {
			t.Fatalf("expected a pending voice timer, got %v, %t", remaining, ok)
		}
		if want := deadline.Sub(clock()); remaining != want {
			t.Fatalf("voice timer due in %v, want %v", remaining, want)
		}
		// Advance ends with a 16 ms frame. Stop one millisecond before the timer.
		tt.Advance(remaining - 17*time.Millisecond)
	}
	beforeDeadline(voice.VoiceStarted.Add(time.Second))
	if got := builds - before; got != 0 {
		t.Fatalf("recording clock rebuilt %d times before the displayed second changed", got)
	}
	if voice.VoiceElapsed >= time.Second {
		t.Fatal("elapsed advanced early")
	}
	tt.Advance(time.Millisecond)
	if item, ok := tt.AccessNamed("Finish recording"); !ok || item.Value != "0:01" {
		t.Fatalf("recording readout after one second = %q", item.Value)
	}
	confirmed := clock()
	if err := tt.Click("Finish recording"); err != nil {
		t.Fatal(err)
	}
	beforeDeadline(confirmed.Add(450 * time.Millisecond))
	if state.Text != "" {
		t.Fatal("transcript committed early")
	}
	tt.Advance(time.Millisecond)
	if state.Text == "" || voice.VoicePhase != recorder.Idle {
		t.Fatal("transcript did not complete")
	}
}

func TestComposerConversationEscapeCancelsRecordingBeforeLeaving(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Composer-07")
	tt := newGalleryTester(t, s.View, 430, 780)
	tt.SetLocale("en")
	tt.Frame()
	clickOriginalSize(t, tt, "Original-size preview")
	clickOriginalSize(t, tt, "Start recording")
	clickOriginalSize(t, tt, "Message composer")
	tt.Key(0, ui.KeyEscape)
	if s.Composers.ConversationForm.voice.VoicePhase != recorder.Idle || !s.Browser.OriginalSizeOpen {
		t.Fatal("Escape must cancel recording and leave the composer open")
	}
	// Streaming is active with double-Esc stop protection: first Esc arms, second stops, third leaves Original-size.
	tt.Key(0, ui.KeyEscape)
	if !tt.HasText("Press Esc again to stop") || !s.Browser.OriginalSizeOpen {
		t.Fatal("first idle Escape while streaming should arm double-Esc stop without leaving Original-size")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Composers.ConversationForm.tray.WorkingExecKey != "stopped" || !s.Browser.OriginalSizeOpen {
		t.Fatal("second Escape within window should stop streaming without leaving Original-size")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Browser.OriginalSizeOpen {
		t.Fatal("Escape did not leave the composer after streaming stopped")
	}
}

func TestComposerConversationInPlaceVoiceLifecycleAndMatrix(t *testing.T) {
	t.Run("desktop_full_lifecycle_expand_existing_draft_and_ime", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Composer-07")
		tt := newGalleryTester(t, s.View, 1280, 900)
		tt.SetLocale("en")
		tt.Frame()
		clickOriginalSize(t, tt, "Original-size preview")

		d := &s.Composers.ConversationForm
		state := &d.toolbar.Composer

		micIdle := originalSizeBounds(t, tt, "Start recording")
		stopIdle := originalSizeBounds(t, tt, "Stop")
		if micIdle.W != 28 || micIdle.H != 28 {
			t.Fatalf("voice button bounds = %+v, want 28x28", micIdle)
		}
		if micIdle.X+micIdle.W > stopIdle.X {
			t.Fatalf("voice button overlaps Send/Stop: voice=%+v stop=%+v", micIdle, stopIdle)
		}

		// Start -> Recording: exact same footprint and sibling positions.
		clickOriginalSize(t, tt, "Start recording")
		tt.Advance(1100 * time.Millisecond)
		micRec := originalSizeBounds(t, tt, "Finish recording")
		stopRec := originalSizeBounds(t, tt, "Stop")
		if micRec != micIdle || stopRec != stopIdle {
			t.Fatalf("recording shifted toolbar: mic %+v->%+v stop %+v->%+v", micIdle, micRec, stopIdle, stopRec)
		}
		if acc, ok := tt.AccessByRole(ui.RoleButton, "Finish recording"); !ok || acc.Value != "0:01" {
			t.Fatalf("recording elapsed value = %+v (ok=%v)", acc, ok)
		}

		// Confirm -> Processing -> Escape cancels processing without closing Original-size.
		clickOriginalSize(t, tt, "Finish recording")
		tt.Advance(150 * time.Millisecond)
		micBusy := originalSizeBounds(t, tt, "Processing")
		if micBusy != micIdle {
			t.Fatalf("processing shifted voice bounds: idle=%+v busy=%+v", micIdle, micBusy)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if d.voice.VoicePhase != recorder.Idle || state.Text != "" || !s.Browser.OriginalSizeOpen {
			t.Fatalf("Escape during Processing did not cancel cleanly: phase=%v text=%q open=%v", d.voice.VoicePhase, state.Text, s.Browser.OriginalSizeOpen)
		}

		// Complete voice capture -> backfill empty draft -> send message.
		clickOriginalSize(t, tt, "Start recording")
		clickOriginalSize(t, tt, "Finish recording")
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		if d.voice.VoicePhase != recorder.Idle || strings.TrimSpace(state.Text) == "" {
			t.Fatalf("transcript did not backfill empty draft: phase=%v text=%q", d.voice.VoicePhase, state.Text)
		}
		transcript := state.Text
		clickOriginalSize(t, tt, "Message composer")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if state.Text != "" || state.OrchestrationTurnCount() != 1 {
			t.Fatalf("sending backfilled transcript failed: text=%q turns=%d", state.Text, state.OrchestrationTurnCount())
		}
		if got := state.OrchestrationBlocks()[0].Messages[0].Text; got != transcript {
			t.Fatalf("sent message = %q, want %q", got, transcript)
		}

		// Expand editor, add existing draft + structured reference, verify IME preedit shields Escape,
		// then confirm transcription appends while preserving existing draft & reference.
		clickOriginalSize(t, tt, "Expand composer")
		if !state.Expanded {
			t.Fatal("composer did not expand")
		}
		clickOriginalSize(t, tt, "Message composer")
		tt.Type("@tests")
		tt.Key(0, ui.KeyEnter)
		tt.Type("Keep existing ")
		existing := state.Text
		if len(state.References()) != 1 {
			t.Fatalf("expected 1 structured reference before voice: %+v", state.References())
		}

		micExpanded := originalSizeBounds(t, tt, "Start recording")
		clickOriginalSize(t, tt, "Start recording")
		if got := originalSizeBounds(t, tt, "Finish recording"); got != micExpanded {
			t.Fatalf("expanded voice bounds shifted: %+v -> %+v", micExpanded, got)
		}
		clickOriginalSize(t, tt, "Message composer")
		tt.Compose("ni", 2)
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if d.voice.VoicePhase != recorder.Recording {
			t.Fatalf("Escape during IME preedit canceled recording: phase=%v", d.voice.VoicePhase)
		}
		tt.Compose("", 0)
		clickOriginalSize(t, tt, "Finish recording")
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		if d.voice.VoicePhase != recorder.Idle || !strings.HasPrefix(state.Text, existing) || !strings.Contains(state.Text, transcript) {
			t.Fatalf("voice did not append onto existing draft: got=%q existing=%q", state.Text, existing)
		}
		if len(state.References()) != 1 {
			t.Fatalf("voice backfill lost structured reference: %+v", state.References())
		}
		clickOriginalSize(t, tt, "Collapse composer")
		if state.Expanded {
			t.Fatal("composer did not collapse")
		}
	})

	t.Run("narrow_viewport_fits_and_escape_priority", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Composer-07")
		tt := newGalleryTester(t, s.View, 390, 844)
		tt.SetLocale("en")
		tt.Frame()
		clickOriginalSize(t, tt, "Original-size preview")

		micIdle := originalSizeBounds(t, tt, "Start recording")
		stopIdle := originalSizeBounds(t, tt, "Stop")
		if micIdle.X+micIdle.W > stopIdle.X || stopIdle.X+stopIdle.W > 390 {
			t.Fatalf("narrow toolbar overflow: mic=%+v stop=%+v", micIdle, stopIdle)
		}
		clickOriginalSize(t, tt, "Start recording")
		if got := originalSizeBounds(t, tt, "Finish recording"); got != micIdle {
			t.Fatalf("narrow recording bounds shifted: %+v -> %+v", micIdle, got)
		}
		// Escape on focused voice button cancels recording first without leaving Original-size.
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if s.Composers.ConversationForm.voice.VoicePhase != recorder.Idle || !s.Browser.OriginalSizeOpen {
			t.Fatal("narrow Escape did not prioritize cancelling recording")
		}
		// Complete full round-trip on narrow width.
		clickOriginalSize(t, tt, "Start recording")
		clickOriginalSize(t, tt, "Finish recording")
		if got := originalSizeBounds(t, tt, "Processing"); got != micIdle {
			t.Fatalf("narrow processing bounds shifted: %+v -> %+v", micIdle, got)
		}
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		if strings.TrimSpace(s.Composers.ConversationForm.toolbar.Composer.Text) == "" {
			t.Fatal("narrow transcript did not backfill")
		}
	})

	t.Run("composer_01_reuse_entrypoint", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Composer-01")
		tt := newGalleryTester(t, s.View, 1280, 900)
		tt.SetLocale("en")
		tt.Frame()

		micIdle, ok := tt.Find("Start recording")
		if !ok || micIdle.W != 28 || micIdle.H != 28 {
			t.Fatalf("Composer-01 voice button = %+v ok=%v", micIdle, ok)
		}
		mustClick(t, tt, "Start recording")
		micRec, ok := tt.Find("Finish recording")
		if !ok || micRec != micIdle {
			t.Fatalf("Composer-01 recording shifted: idle=%+v rec=%+v ok=%v", micIdle, micRec, ok)
		}
		mustClick(t, tt, "Finish recording")
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		if strings.TrimSpace(s.Composers.Form.Composer.Text) == "" {
			t.Fatal("Composer-01 transcript did not backfill")
		}
		if s.Composers.ConversationForm.voice.VoicePhase != recorder.Idle {
			t.Fatal("Composer-01 voice affected Composer-08")
		}
	})
}

func TestComposerConversationVoiceThemeScreenshots(t *testing.T) {
	dir := os.Getenv("MILA_COMPOSER_VOICE_SHOTS")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	presets := []struct {
		name string
		opts theme.AppearanceOptions
	}{
		{"light", theme.AppearanceOptions{Mode: theme.AppearanceLight}},
		{"dark", theme.AppearanceOptions{Mode: theme.AppearanceDark}},
		{"oled", theme.AppearanceOptions{Mode: theme.AppearanceBlack}},
	}
	for _, preset := range presets {
		for _, width := range []int{760, 390} {
			app := theme.NewAppearance(preset.opts)
			s := New()
			d := &s.Composers.ConversationForm
			d.seed("en")
			d.tray.WorkingExecKey = "completed"
			d.tray.changed.Notify()
			d.toolbar.Composer.ReplaceDraft("Review in-place voice")

			tt := newGalleryTester(t, func() {
				theme.AdoptAppearance(app)
				tok := app.Tokens()
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16), style.Background(tok.Surface.Canvas), style.Justify(style.End)).Children(func() {
					composer.Composer(&d.toolbar.Composer, d.options(func() string { return "en" }, false, ui.Untrack(d.readCfg), nil)).Key("composer-08")
				})
			}, float32(width), 340, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			save := func(suffix string) {
				t.Helper()
				d.voice.changed.Notify()
				tt.Frame()
				var buf bytes.Buffer
				if err := png.Encode(&buf, tt.Image()); err != nil {
					t.Fatal(err)
				}
				name := fmt.Sprintf("composer08-%s-%d-%s.png", preset.name, width, suffix)
				if err := os.WriteFile(filepath.Join(dir, name), buf.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			d.voice.VoicePhase = recorder.Idle
			save("idle")

			d.voice.VoicePhase = recorder.Recording
			d.voice.VoiceElapsed = 4 * time.Second
			save("recording")

			d.voice.VoicePhase = recorder.Processing
			save("processing")

			// Keyboard focus ring on voice button during Recording beside active SendButton
			d.voice.VoicePhase = recorder.Recording
			d.voice.changed.Notify()
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleButton, "Finish recording"); !ok {
				t.Fatalf("%s/%d: recording action missing before keyboard navigation", preset.name, width)
			}
			for i := 0; i < 20; i++ {
				if tt.Focused("Finish recording") {
					break
				}
				tt.Key(0, ui.KeyTab)
			}
			if !tt.Focused("Finish recording") {
				t.Fatalf("%s/%d: could not Tab to Finish recording", preset.name, width)
			}
			save("focus-recording")
			s.Close()
		}
	}
}

func TestComposerToolbarCompactionSuspendsOffRouteModuleAndWindowHidden(t *testing.T) {
	for _, mode := range []string{"route-away", "window-hidden", "module-offscreen"} {
		t.Run(mode, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			var d *composerToolbarDemo
			if mode == "module-offscreen" {
				s.RestoreBrowserLocation("#components/module/composer")
				d = &s.Composers.ToolbarModule
			} else {
				s.RestoreBrowserLocation("#components/Composer-04")
				d = &s.Composers.ToolbarForm
			}
			start := ui.NewSignal(false)
			builds := 0
			tt := newGalleryTester(t, func() {
				builds++
				s.View()
				ui.Watch(start.Get, func(active, _ bool) {
					if active {
						d.startCompaction("en")
					}
				})
			}, 1280, 620, reducedMotionTesterOptions)
			tt.SetLocale("en")
			if mode == "module-offscreen" {
				s.activeContentsState().jump(composerToolbarID)
				tt.Frame()
			}
			start.Set(true)
			tt.Frame()
			if d.Compaction.Phase != contextmeter.ContextCompactionRunning {
				t.Fatalf("compaction did not start: phase=%v", d.Compaction.Phase)
			}
			tt.Advance(time.Second)

			switch mode {
			case "route-away":
				s.RestoreBrowserLocation("#components?q=unmatched-component")
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "module-offscreen":
				doc := s.activeContentsState()
				doc.Scroll.ScrollTo(0, doc.Scroll.MaxY())
				tt.Frame()
				// Confirm Composer-04 left the visible module viewport.
				if tt.HasText("Composer-04") {
					doc.Scroll.ScrollTo(0, 0)
					tt.Frame()
				}
				if tt.HasText("Composer-04") {
					t.Fatal("failed to scroll Composer-04 out of module viewport")
				}
			}
			tt.Frame()
			tt.Advance(100 * time.Millisecond)
			before := builds
			tt.Advance(contextPercentCompactDelay + 500*time.Millisecond)
			if mode != "module-offscreen" && (builds != before || tt.FrameRequested() || tt.Timers() != 0) {
				t.Fatalf("hidden compaction woke gallery: %d -> %d pending=%v", before, builds, tt.FrameRequested())
			}
			if d.Compaction.Phase != contextmeter.ContextCompactionRunning {
				t.Fatalf("hidden compaction advanced off-stage: phase=%v", d.Compaction.Phase)
			}
			// An unrelated rebuild while still hidden must keep compaction frozen.
			tt.Frame()
			if d.Compaction.Phase != contextmeter.ContextCompactionRunning {
				t.Fatalf("unrelated hidden frame advanced compaction: phase=%v", d.Compaction.Phase)
			}

			switch mode {
			case "route-away":
				s.RestoreBrowserLocation("#components/Composer-04")
			case "window-hidden":
				tt.SetWindowHidden(false)
			case "module-offscreen":
				s.activeContentsState().jump(composerToolbarID)
			}
			tt.Frame()
			if d.Compaction.Phase != contextmeter.ContextCompactionRunning {
				t.Fatalf("compaction caught up across hidden interval: phase=%v", d.Compaction.Phase)
			}
			tt.Advance(contextPercentCompactDelay)
			tt.Frame()
			if d.Compaction.Phase != contextmeter.ContextCompactionDone {
				t.Fatalf("compaction did not finish after returning visible: phase=%v", d.Compaction.Phase)
			}
		})
	}
}

func TestComposerConversationReservesFeedbackHeight(t *testing.T) {
	for _, originalSize := range []bool{false, true} {
		name := "inline"
		if originalSize {
			name = "original-size"
		}
		t.Run(name, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Composer-07")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale("en")
			tt.Frame()
			if originalSize {
				clickOriginalSize(t, tt, "Original-size preview")
			}

			d := &s.Composers.ConversationForm
			if d.tray.LastDetail != "" {
				t.Fatalf("precondition: expected empty initial feedback, got %q", d.tray.LastDetail)
			}
			editorBefore := originalSizeBounds(t, tt, "Message composer")
			stopBefore := originalSizeBounds(t, tt, "Stop")

			clickOriginalSize(t, tt, "Message composer")
			tt.Type("Check-p99")
			tt.Key(0, ui.KeyEnter)
			tt.Frame()

			if d.tray.LastDetail == "" || !tt.HasText(d.tray.LastDetail) {
				t.Fatalf("expected visible enqueue feedback, LastDetail=%q", d.tray.LastDetail)
			}
			editorAfter := originalSizeBounds(t, tt, "Message composer")
			stopAfter := originalSizeBounds(t, tt, "Stop")
			if editorAfter.Y != editorBefore.Y || stopAfter.Y != stopBefore.Y {
				t.Fatalf("enqueue feedback shifted composer vertically: editor Y %.1f->%.1f, stop Y %.1f->%.1f",
					editorBefore.Y, editorAfter.Y, stopBefore.Y, stopAfter.Y)
			}
		})
	}
}

func (d *composerWorkingSettings) metrics(locale string, ref working.MetricsRef, terminal bool, outcome string, compact bool) composerWorkingMetrics {
	return d.metricsForTurn(locale, ref, terminal, outcome, compact, false, 0)
}
