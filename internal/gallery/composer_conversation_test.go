package gallery

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/recorder"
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
	s.RestoreBrowserLocation("#components/Composer-08")
	tt := ui.NewTester(s.View, 1280, 900)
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
	clickOriginalSize(t, tt, "WorkingBar settings")
	clickComposerSelect(t, tt, "Activity mark")
	clickOriginalSize(t, tt, "Fluid Orb")
	clickOriginalSize(t, tt, "On the bar · Output speed")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	settings := d.tray.WorkingSettings
	metrics := settings.metrics("en", settings.snapshot("en").Ref, false, "", false)
	if settings.data.Activity != workingIDs[7] || !slices.Contains(metrics.IDs, "speed") ||
		!slices.Equal(metrics.DetailIDs, workingMetricIDs) ||
		d.traySettingsOpen || !s.Browser.OriginalSizeOpen {
		t.Fatal("the complete Composer did not adopt the shared WorkingBar settings")
	}
	clickOriginalSize(t, tt, "Composer Preferences")
	clickOriginalSize(t, tt, "Ctrl+Enter")
	if d.preferences.submitShortcut() != composer.SubmitModEnter {
		t.Fatal("could not choose modified Enter to submit")
	}
	clickOriginalSize(t, tt, "Enter")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if d.preferences.submitShortcut() != composer.SubmitEnter || !s.Browser.OriginalSizeOpen {
		t.Fatal("preferences did not configure the mounted composer or closed the conversation")
	}
	clickOriginalSize(t, tt, "More actions")
	clickOriginalSize(t, tt, "Commands")
	if !tt.HasText("/compact") || !tt.HasText("/goal") || state.Text != "" {
		t.Fatal("complete Composer did not open its actual commands while preserving the draft")
	}
	tt.Key(0, ui.KeyEscape)

	clickOriginalSize(t, tt, "Message composer")
	tt.Type("@docs")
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
	if len(message.References) != 1 || len(message.Attachments) != 2 {
		t.Fatalf("queued reference, image, and long paste were not carried: %+v", message)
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
		len(pastes) != 1 || pastes[0].Text != paste || len(state.References()) != 1 {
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
	s.RestoreBrowserLocation("#components/Composer-08")
	tt := ui.NewTester(s.View, 390, 844)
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
	voice := composerVoice{VoicePhase: recorder.Recording}
	state := composer.NewState()
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		voice.advance(c, state)
		stage := ui.Column(c).FillWidth().FillHeight()
		stage.Children(func() {
			composer.Composer(c, state, composer.Options{ReduceMotion: true, Voice: voice.options(c)})
		})
		voice.schedule(c, stage)
	}, 640, 360)
	tt.SetLocale("en")
	tt.Frame()
	before := builds
	tt.Advance(990 * time.Millisecond)
	if got := builds - before; got != 0 {
		t.Fatalf("recording clock rebuilt %d times before the displayed second changed", got)
	}
	tt.Advance(10 * time.Millisecond)
	if item, ok := tt.Access("Finish recording"); !ok || item.Value != "0:01" {
		t.Fatalf("recording readout after one second = %q", item.Value)
	}
	if err := tt.Click("Finish recording"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(449 * time.Millisecond)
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
	s.RestoreBrowserLocation("#components/Composer-08")
	tt := ui.NewTester(s.View, 430, 780)
	tt.SetLocale("en")
	tt.Frame()
	clickOriginalSize(t, tt, "Original-size preview")
	clickOriginalSize(t, tt, "Start recording")
	clickOriginalSize(t, tt, "Message composer")
	tt.Key(0, ui.KeyEscape)
	if s.Composers.ConversationForm.voice.VoicePhase != recorder.Idle || !s.Browser.OriginalSizeOpen {
		t.Fatal("Escape must cancel recording and leave the composer open")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Browser.OriginalSizeOpen {
		t.Fatal("Escape did not leave the composer after recording ended")
	}
}
