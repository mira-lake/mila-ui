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
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestComposerConversationOrderAndPayload(t *testing.T) {
	module, ok := lookupBrowserModule("composer")
	if !ok {
		t.Fatal("missing AI Composer module")
	}
	var codes []string
	for _, entry := range browserModuleEntries(module) {
		codes = append(codes, entry.Code)
	}
	want := strings.Fields("Composer-01 Composer-02 Composer-03 Composer-04 Composer-05 Composer-06 Composer-07 Composer-08")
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
	clickOriginalSize(t, tt, "Ctrl+Enter")
	if d.preferences.submitShortcut() != composer.SubmitModEnter {
		t.Fatal("could not choose modified Enter to submit")
	}
	clickOriginalSize(t, tt, "Keyboard shortcuts")
	if !tt.HasText("Alt+Enter") {
		t.Fatal("Keyboard shortcuts popover did not dynamically show Alt+Enter override in Ctrl+Enter mode")
	}
	tt.Key(0, ui.KeyEscape)
	clickOriginalSize(t, tt, "Enter")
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
	tt.Type("@tests")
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
			composer.Composer(state, composer.Options{OptionsFunc: func() composer.Options { return composer.Options{ReduceMotion: true, Voice: voice.options(state)} }})
		})
	}, 640, 360)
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

					composer.Composer(&d.toolbar.Composer, composer.Options{OptionsFunc: func() composer.Options {
						opts := d.options("en", false, nil)
						opts.ReduceMotion = true
						return opts
					}}).Key("composer-08")
				})
			}, float32(width), 340)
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
			if d.Compaction.Phase != meter.ContextCompactionRunning {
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
			if d.Compaction.Phase != meter.ContextCompactionRunning {
				t.Fatalf("hidden compaction advanced off-stage: phase=%v", d.Compaction.Phase)
			}
			// An unrelated rebuild while still hidden must keep compaction frozen.
			tt.Frame()
			if d.Compaction.Phase != meter.ContextCompactionRunning {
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
			if d.Compaction.Phase != meter.ContextCompactionRunning {
				t.Fatalf("compaction caught up across hidden interval: phase=%v", d.Compaction.Phase)
			}
			tt.Advance(contextPercentCompactDelay)
			tt.Frame()
			if d.Compaction.Phase != meter.ContextCompactionDone {
				t.Fatalf("compaction did not finish after returning visible: phase=%v", d.Compaction.Phase)
			}
		})
	}
}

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
		if d.Compaction.Phase != meter.ContextCompactionRunning {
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
		if after.Compaction.Phase != meter.ContextCompactionDone {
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
				if d.Compaction.Phase != meter.ContextCompactionRunning {
					t.Fatalf("compaction did not start: phase=%v", d.Compaction.Phase)
				}

				updated := d.Context.Snapshot()
				origRef := updated.Ref
				origUsed := updated.Used.Amount
				if mode == "newer-ref" {
					updated.Ref.Snapshot = "snap-19"
					updated.Compaction = meter.ContextCompaction{}
				} else {
					updated.Compaction = meter.ContextCompaction{
						ID:     "composer-compact-override",
						Phase:  meter.ContextCompactionRunning,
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
			if d.toolbar.Compaction.Phase != meter.ContextCompactionRunning || len(d.messages) != 0 || state.OrchestrationTurnCount() != 1 {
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
			if d.toolbar.Compaction.Phase != meter.ContextCompactionRunning || len(d.messages) != 0 || state.OrchestrationTurnCount() != 1 {
				t.Fatalf("hidden Composer-07 completed compaction or dispatched queued turn: phase=%v msgs=%+v turns=%d", d.toolbar.Compaction.Phase, d.messages, state.OrchestrationTurnCount())
			}
			tt.Frame()
			if len(d.messages) != 0 || d.toolbar.Compaction.Phase != meter.ContextCompactionRunning {
				t.Fatalf("unrelated hidden rebuild dispatched queued turn: phase=%v msgs=%+v", d.toolbar.Compaction.Phase, d.messages)
			}

			if mode == "route-away" {
				s.RestoreBrowserLocation("#components/Composer-07")
			} else {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			if d.toolbar.Compaction.Phase != meter.ContextCompactionRunning || len(d.messages) != 0 {
				t.Fatalf("return immediately dispatched across hidden interval: phase=%v msgs=%+v", d.toolbar.Compaction.Phase, d.messages)
			}
			tt.Advance(contextPercentCompactDelay)
			tt.Frame()
			if d.toolbar.Compaction.Phase != meter.ContextCompactionDone || len(d.messages) != 1 || d.messages[0].text != "Send after hidden" || state.OrchestrationTurnCount() != 0 {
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
	doc.jump(composerConversationID)
	tt.Frame()
	if doc.Pending != "" {
		t.Fatalf("document jump not consumed: %q", doc.Pending)
	}
	tt.Frame()
	if !s.moduleSectionActive(modKey, composerConversationID) {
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
	if s.moduleSectionActive(modKey, composerConversationID) {
		t.Fatal("Composer-07 section stayed active after scrolling module to top")
	}

	// Advance clock by 3 seconds while Composer-07 is offscreen: TurnTick must not advance.
	tt.Advance(3 * time.Second)
	tt.Frame()
	if convTray.TurnTick != 0 {
		t.Fatalf("offscreen module Composer-07 turn clock advanced to %d, want 0", convTray.TurnTick)
	}

	// Bring Composer-06 into view and confirm its live clock advances while Composer-07 stays paused.
	doc.jump(composerOrchestrationID)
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
	if !s.moduleSectionActive(modKey, composerConversationID) && convTray.TurnTick != 0 {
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
	doc.jump(composerConversationID)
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
	// Isolate the Todos ring (keeping its TodoInProgress item active while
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
			wantQueuedPart:  "1 turns",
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
	if d.toolbar.Compaction.Phase != meter.ContextCompactionRunning {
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
	if d.toolbar.Compaction.Phase != meter.ContextCompactionRunning || len(d.messages) != 1 {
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
