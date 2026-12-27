package composer_test

import (
	"bytes"
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestComposerSymmetricQueueSteerShortcutsAndGuide(t *testing.T) {
	cases := []struct {
		name        string
		shortcut    composer.SubmitShortcut
		defaultMode composer.SendMode
		primaryMods ui.Modifiers
		primaryKey  ui.Key
		overrideMod ui.Modifiers
		overrideKey ui.Key
		wantPrimary composer.SendMode
		wantOver    composer.SendMode
	}{
		{
			name:        "enter_default_queue",
			shortcut:    composer.SubmitEnter,
			defaultMode: composer.SendModeQueue,
			primaryKey:  ui.KeyEnter,
			overrideMod: ui.Ctrl,
			overrideKey: ui.KeyEnter,
			wantPrimary: composer.SendModeQueue,
			wantOver:    composer.SendModeSteer,
		},
		{
			name:        "enter_default_steer_reverses_to_queue",
			shortcut:    composer.SubmitEnter,
			defaultMode: composer.SendModeSteer,
			primaryKey:  ui.KeyEnter,
			overrideMod: ui.Ctrl,
			overrideKey: ui.KeyEnter,
			wantPrimary: composer.SendModeSteer,
			wantOver:    composer.SendModeQueue,
		},
		{
			name:        "mod_enter_default_queue_alt_enter_steers",
			shortcut:    composer.SubmitModEnter,
			defaultMode: composer.SendModeQueue,
			primaryMods: ui.Ctrl,
			primaryKey:  ui.KeyEnter,
			overrideMod: ui.Alt,
			overrideKey: ui.KeyEnter,
			wantPrimary: composer.SendModeQueue,
			wantOver:    composer.SendModeSteer,
		},
		{
			name:        "mod_enter_default_steer_alt_enter_queues",
			shortcut:    composer.SubmitModEnter,
			defaultMode: composer.SendModeSteer,
			primaryMods: ui.Ctrl,
			primaryKey:  ui.KeyEnter,
			overrideMod: ui.Alt,
			overrideKey: ui.KeyEnter,
			wantPrimary: composer.SendModeSteer,
			wantOver:    composer.SendModeQueue,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(func() { st.Close() })
			st.SendMode = tc.defaultMode
			st.Text = "follow-up"
			var gotModes []composer.SendMode
			var guide []composer.ShortcutRow

			tt := testkit.NewDeferred(t, func() {
				guide = composer.ShortcutGuide(tc.shortcut, st.SendMode, true, composer.EscapeStopDouble)
				composer.Composer(st, composer.Options{
					Status:         statusVal(composer.StatusStreaming),
					SubmitShortcut: tc.shortcut,
					Orchestration:  composer.OrchestrationOptions{Enabled: true},
					OnSubmit: func(ev composer.SubmitEvent) {
						gotModes = append(gotModes, ev.Mode)
					},
				})
			}, 720, 320)
			tt.SetLocale("en")
			tt.Frame()

			if len(guide) < 5 {
				t.Fatalf("expected ShortcutGuide rows, got %d", len(guide))
			}

			if err := tt.Click("Message composer"); err != nil {
				t.Fatalf("click editor: %v", err)
			}
			tt.Key(tc.primaryMods, tc.primaryKey)
			tt.Frame()
			tt.Key(tc.overrideMod, tc.overrideKey)
			tt.Frame()

			if len(gotModes) != 2 {
				t.Fatalf("got %d submits (%v), want 2", len(gotModes), gotModes)
			}
			if gotModes[0] != tc.wantPrimary {
				t.Fatalf("primary submit mode = %v, want %v", gotModes[0], tc.wantPrimary)
			}
			if gotModes[1] != tc.wantOver {
				t.Fatalf("override submit mode = %v, want %v", gotModes[1], tc.wantOver)
			}
		})
	}
}

func TestEditedDraftSlotSubmissionSynchronizesBothShortcuts(t *testing.T) {
	for _, tc := range []struct {
		name string
		mods ui.Modifiers
		want composer.SendMode
	}{{"normal", 0, composer.SendModeQueue}, {"override", ui.Ctrl, composer.SendModeSteer}} {
		t.Run(tc.name, func(t *testing.T) {
			state := composer.NewState()
			t.Cleanup(state.Close)
			state.ReplaceDraft("slot zero draft")
			state.SelectDraftSlot(1)
			state.ReplaceDraft("slot one draft")
			state.SelectDraftSlot(0)
			state.SendMode = composer.SendModeQueue
			var submitted composer.SubmitEvent
			tt := testkit.NewDeferred(t, func() {
				composer.Composer(state, composer.Options{
					Label: prop.Str("Prompt"), Status: statusVal(composer.StatusStreaming), SubmitShortcut: composer.SubmitEnter,
					Orchestration: composer.OrchestrationOptions{Enabled: true},
					OnSubmit:      func(e composer.SubmitEvent) { submitted = e; state.ClearDraft() },
				})
			}, 680, 480)
			if err := tt.Click("Prompt"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Alt, ui.KeyDown)
			if state.Text != "slot one draft" {
				t.Fatalf("switched slot text = %q", state.Text)
			}
			tt.Type(" changed")
			draft := state.Text
			tt.Key(tc.mods, ui.KeyEnter)
			tt.Frame()
			editor, ok := tt.AccessNamed("Prompt")
			if draft == "slot one draft" || submitted.Text != draft || submitted.Mode != tc.want || state.Text != "" || !ok || editor.Value != "" {
				t.Fatalf("edited draft=%q sent=%q mode=%v; state=%q editor=%q", draft, submitted.Text, submitted.Mode, state.Text, editor.Value)
			}
			// Slot 0 stays untouched after submitting slot 1.
			tt.Key(ui.Alt, ui.KeyUp)
			if state.Text != "slot zero draft" {
				t.Fatalf("slot 0 text = %q, want %q", state.Text, "slot zero draft")
			}
		})
	}
}

func TestComposerCollapseOnSubmit(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(func() { st.Close() })
	st.Expanded = true
	st.Text = "Long draft to send"
	var expandedEvents []bool

	tt := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{
			SubmitShortcut:   composer.SubmitEnter,
			CollapseOnSubmit: true,
			OnExpandedChange: func(exp bool) {
				expandedEvents = append(expandedEvents, exp)
			},
			OnSubmit: func(composer.SubmitEvent) {
				st.ClearDraft()
			},
		})
	}, 720, 420)
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("click editor: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	if st.Expanded {
		t.Fatal("expected expanded composer to collapse after submit when CollapseOnSubmit is true")
	}
	if len(expandedEvents) != 1 || expandedEvents[0] {
		t.Fatalf("OnExpandedChange events = %v, want [false]", expandedEvents)
	}
}

func TestComposerDisableLongPasteCollapse(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(func() { st.Close() })
	tt := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{
			Attachments: composer.AttachmentOptions{
				Enabled:                  prop.True,
				DisableLongPasteCollapse: prop.True,
			},
		})
	}, 720, 320)
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("click editor: %v", err)
	}
	longText := strings.Repeat("line of text\n", 12)
	tt.SetClipboard(longText)
	tt.Key(ui.Ctrl, ui.KeyV)
	tt.Frame()

	if len(st.PastedSnippets()) != 0 {
		t.Fatalf("expected 0 collapsed snippets when DisableLongPasteCollapse is true, got %d", len(st.PastedSnippets()))
	}
	if !strings.Contains(st.Text, "line of text") {
		t.Fatalf("expected pasted text directly in editor, got %q", st.Text)
	}
}

func TestComposerInlineAttachmentAnchorsBidirectionalLifecycle(t *testing.T) {
	st := composer.NewState()
	files := dropzone.NewState()
	t.Cleanup(func() {
		st.Close()
		files.Close()
	})
	st.Text = "点击这里报错，切暗色白边"
	var submitted composer.SubmitEvent

	tt := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{
			SubmitShortcut: composer.SubmitEnter,
			Attachments: composer.AttachmentOptions{
				Enabled:       prop.True,
				Files:         files,
				InlineAnchors: prop.True,
			},
			OnSubmit: func(ev composer.SubmitEvent) {
				submitted = ev
			},
		})
	}, 760, 340)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Paste screenshot #1 at the end of the draft via Ctrl+V.
	if err := tt.Click("消息输入框"); err != nil {
		t.Fatalf("click editor: %v", err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()

	png1 := makeTestPNG(t, 16, 16, color.RGBA{R: 220, G: 60, B: 60, A: 255})
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, png1))))
	tt.Key(ui.Ctrl, ui.KeyV)
	files.FlushAsync()
	tt.Frame()
	tt.Frame()
	if files.Len() != 1 {
		t.Fatalf("expected 1 pasted image in dropzone, got %d", files.Len())
	}
	if !strings.Contains(st.Text, "[截图1]") {
		t.Fatalf("expected inline anchor [截图1] in draft text, got %q", st.Text)
	}

	// Paste screenshot #2 -> [截图2].
	png2 := makeTestPNG(t, 16, 16, color.RGBA{R: 60, G: 180, B: 90, A: 255})
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, png2))))
	tt.Key(ui.Ctrl, ui.KeyV)
	files.FlushAsync()
	tt.Frame()
	tt.Frame()
	if !strings.Contains(st.Text, "[截图2]") {
		t.Fatalf("expected inline anchor [截图2] in draft text, got %q", st.Text)
	}

	// Submit once to verify SubmitEvent carries exact TriggerAttachment refs with attachment IDs.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(submitted.References) != 2 {
		t.Fatalf("expected 2 inline attachment references in SubmitEvent, got %+v", submitted.References)
	}
	if submitted.References[0].Trigger != composer.TriggerAttachment || submitted.References[0].Token != "[截图1]" {
		t.Fatalf("ref[0] = %+v, want TriggerAttachment [截图1]", submitted.References[0])
	}
	if submitted.References[0].Meta["attachment_id"] == "" {
		t.Fatalf("expected attachment_id in ref[0].Meta, got %+v", submitted.References[0].Meta)
	}

	// Remove screenshot #1 from the Dock -> [截图1] removed from text, [截图2] stays numbered 2!
	firstID := files.Summaries()[0].ID
	firstName := files.Summaries()[0].Name
	if err := tt.Click("移除 " + firstName); err != nil {
		t.Fatalf("click dock remove %q: %v", firstName, err)
	}
	tt.Frame()
	if strings.Contains(st.Text, "[截图1]") {
		t.Fatalf("removing attachment %s from dock did not remove [截图1] from text: %q", firstID, st.Text)
	}
	if !strings.Contains(st.Text, "[截图2]") {
		t.Fatalf("[截图2] must retain its stable number after deleting [截图1], got %q", st.Text)
	}

	// Now delete [截图2] from editor via two-step atomic Backspace -> removes backing file #2!
	if err := tt.Click("消息输入框"); err != nil {
		t.Fatalf("click editor: %v", err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	tt.Key(0, ui.KeyBackspace) // 1st Backspace arms [截图2]
	tt.Frame()
	if !strings.Contains(st.Text, "[截图2]") {
		t.Fatalf("first Backspace should arm [截图2], not delete it immediately: %q", st.Text)
	}
	tt.Key(0, ui.KeyBackspace) // 2nd Backspace deletes [截图2] and backing file
	tt.Frame()
	if strings.Contains(st.Text, "[截图2]") {
		t.Fatalf("second Backspace did not delete [截图2]: %q", st.Text)
	}
	if files.Len() != 0 {
		t.Fatalf("deleting last inline anchor [截图2] should remove backing file, got files.Len()=%d", files.Len())
	}

	// Long text paste -> inserts [粘贴1] and RestorePastedSnippet expands it in place!
	st.Text = "报错如下："
	tt.Frame()
	if err := tt.Click("消息输入框"); err != nil {
		t.Fatalf("click editor: %v", err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	longLog := "ERR line 1\nERR line 2\nERR line 3\nERR line 4\nERR line 5\nERR line 6\nERR line 7\nERR line 8\nERR line 9\nERR line 10\nERR line 11"
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.Text, []byte(longLog)))))
	tt.SetClipboard(longLog)
	tt.Key(ui.Ctrl, ui.KeyV)
	tt.Frame()
	if len(st.PastedSnippets()) != 1 {
		t.Fatalf("expected 1 pasted snippet, got %d; text=%q refs=%+v files=%d", len(st.PastedSnippets()), st.Text, st.References(), files.Len())
	}
	if !strings.Contains(st.Text, "[粘贴1]") {
		t.Fatalf("expected inline paste anchor [粘贴1] in text, got %q", st.Text)
	}
	snipID := st.PastedSnippets()[0].ID
	if !st.RestorePastedSnippet(snipID) {
		t.Fatal("RestorePastedSnippet returned false")
	}
	if strings.Contains(st.Text, "[粘贴1]") || !strings.HasPrefix(st.Text, "报错如下：ERR line 1") {
		t.Fatalf("RestorePastedSnippet should replace [粘贴1] in place, got %q", st.Text)
	}
}

func TestEscapeStopProtectsUnanchoredPaste(t *testing.T) {
	for _, kind := range []string{"image", "long text"} {
		t.Run(kind, func(t *testing.T) {
			st := composer.NewState()
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			t.Cleanup(st.Close)
			stops := 0
			tt := testkit.NewToolbar(t, 760, 480, false, func() {
				composer.Composer(st, composer.Options{
					Status: statusVal(composer.StatusStreaming), EscapeStop: composer.EscapeStopDouble,
					OnStop:      func() { stops++ },
					Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files},
				})
			})
			click(t, tt, "Message composer")
			check := func(wantArmed bool, wantStops int) {
				t.Helper()
				tt.Frame()
				_, hint := tt.AccessByRole(ui.RoleStatus, "Press Esc again to stop generating")
				if armed := st.EscapeStopArmed(tt.Now()); armed != wantArmed || hint != wantArmed || stops != wantStops {
					t.Errorf("armed=%v hint=%v stops=%d, want armed and hint=%v stops=%d", armed, hint, stops, wantArmed, wantStops)
				}
			}

			var png []byte
			longText := strings.Repeat("line\n", 12)
			if kind == "image" {
				png = makeTestPNG(t, 16, 16, color.RGBA{R: 220, A: 255})
				tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, png))))
			} else {
				tt.SetClipboard(longText)
			}
			tt.Key(ui.Ctrl, ui.KeyV)
			files.FlushAsync()
			tt.Frame()
			for range 2 {
				tt.Key(0, ui.KeyEscape)
				check(false, 0)
			}
			if st.Text != "" {
				t.Fatalf("unexpected editor text %q", st.Text)
			}
			if kind == "image" {
				if files.Len() != 1 {
					t.Fatalf("got %d images, want 1", files.Len())
				}
				id := files.Summaries()[0].ID
				if data, ok := files.ItemData(id); !ok || !bytes.Equal(data, png) {
					t.Fatal("lost pasted image data")
				}
				files.Remove(id)
			} else {
				cards := st.PastedSnippets()
				if len(cards) != 1 || cards[0].Text != longText {
					t.Fatalf("unexpected pasted snippets: %+v", cards)
				}
				st.RemovePastedSnippet(cards[0].ID)
			}
			tt.Frame()
			tt.Key(0, ui.KeyEscape)
			check(true, 0)
			tt.Key(0, ui.KeyEscape)
			check(false, 1)
		})
	}
}

func TestEscapeStopWaitsForFilePreparation(t *testing.T) {
	st := composer.NewState()
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	t.Cleanup(st.Close)
	stops := 0
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		composer.Composer(st, composer.Options{
			Status: statusVal(composer.StatusStreaming), EscapeStop: composer.EscapeStopDouble,
			OnStop:      func() { stops++ },
			Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files},
		})
	})
	click(t, tt, "Message composer")
	tt.Key(0, ui.KeyEscape)
	if !st.EscapeStopArmed(tt.Now()) {
		t.Fatal("expected first Escape to arm")
	}
	// Leave the batch for the composer to drain after key dispatch.
	png := makeTestPNG(t, 64, 64, color.RGBA{A: 255})
	if !files.EnqueuePNGBytes(nil, "plot.png", png, dropzone.BatchOptions{}) || !files.PendingAsync() || files.Len() != 0 {
		t.Fatal("expected a pending image")
	}
	tt.Key(0, ui.KeyEscape)
	if stops != 0 || st.EscapeStopArmed(tt.Now()) {
		t.Fatalf("Escape during preparation: stops=%d armed=%v", stops, st.EscapeStopArmed(tt.Now()))
	}
	files.FlushAsync()
	tt.Frame()
	if files.Len() != 1 {
		t.Fatal("pending image lost")
	}
	files.Clear()
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if stops != 0 || !st.EscapeStopArmed(tt.Now()) {
		t.Fatal("expected a new confirmation after clearing the file")
	}
}

func TestEscapeStopResetsBetweenDraftEdits(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	var ctx *ui.Context
	stops := 0
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		ctx = ui.Current()
		composer.Composer(st, composer.Options{
			Status: statusVal(composer.StatusStreaming), EscapeStop: composer.EscapeStopDouble,
			OnStop: func() { stops++ },
		})
	})
	click(t, tt, "Message composer")
	tt.Key(0, ui.KeyEscape)
	for _, edit := range []func(){
		func() { st.ReplaceDraft("draft"); st.ReplaceDraft("") },
		func() { st.RemovePastedSnippet(st.AddPastedSnippet("log").ID) },
		func() {
			st.RemoveDraftAttachment(st.AddDraftAttachment(composer.QueuedAttachment{Name: "note.txt"}).ID)
		},
	} {
		if !st.EscapeStopArmed(tt.Now()) {
			t.Fatal("expected first Escape to arm")
		}
		ctx.Post(edit)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		if stops != 0 || !st.EscapeStopArmed(tt.Now()) {
			t.Fatal("a transient draft retained the old confirmation")
		}
	}
}

func TestEscapeStopDisarmsWhenDraftBecomesNonempty(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	has := ui.NewSignal(false)
	stops := 0
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		composer.Composer(st, composer.Options{
			Status: statusVal(composer.StatusStreaming), EscapeStop: composer.EscapeStopDouble,
			HasAttachments: has.Get, OnStop: func() { stops++ },
		})
	})
	click(t, tt, "Message composer")
	tt.Key(0, ui.KeyEscape)
	if !st.EscapeStopArmed(tt.Now()) {
		t.Fatal("first Escape did not arm")
	}
	has.Set(true)
	tt.Frame()
	if st.EscapeStopArmed(tt.Now()) {
		t.Error("adding an attachment retained the previous confirmation")
	}
	has.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if stops != 0 || !st.EscapeStopArmed(tt.Now()) {
		t.Fatalf("expected a fresh confirmation after removal, stops=%d", stops)
	}
}

func TestSingleEscapeRespectsIncludedAttachments(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.ReplaceDraft("  ")
	has := ui.NewSignal(true)
	stops := 0
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		composer.Composer(st, composer.Options{
			Status: statusVal(composer.StatusStreaming), EscapeStop: composer.EscapeStopSingle,
			HasAttachments: has.Get, OnStop: func() { stops++ },
		})
	})
	click(t, tt, "Message composer")
	tt.Key(0, ui.KeyEscape)
	if stops != 0 {
		t.Error("stopped with host attachments")
	}
	has.Set(false)
	card := st.AddDraftAttachment(composer.QueuedAttachment{Name: "notes.md"})
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if stops != 0 || len(st.IncludedDraftAttachments()) != 1 {
		t.Fatalf("included attachment: stops=%d cards=%v", stops, st.IncludedDraftAttachments())
	}
	st.ToggleDraftAttachmentIncluded(card.ID)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if stops != 1 || st.Text != "  " || len(st.DraftAttachments()) != 1 {
		t.Fatalf("excluded attachment: stops=%d text=%q cards=%v", stops, st.Text, st.DraftAttachments())
	}
}

func TestComposerEscapeStopDoubleProtection(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(func() { st.Close() })
	stops := 0
	tt := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{
			Status:     statusVal(composer.StatusStreaming),
			EscapeStop: composer.EscapeStopDouble,
			OnStop:     func() { stops++ },
		})
	}, 720, 320)
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("click editor: %v", err)
	}

	// 1st Esc arms without stopping.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if stops != 0 {
		t.Fatalf("single Esc should not stop in EscapeStopDouble mode, stops=%d", stops)
	}
	if !st.EscapeStopArmed(tt.Now()) {
		t.Fatal("expected EscapeStopArmed to be true after first Esc")
	}

	// 2nd Esc within 700ms stops generation.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if stops != 1 {
		t.Fatalf("second Esc should invoke OnStop once, stops=%d", stops)
	}

	// Non-empty draft: Esc must NOT stop generation.
	st.Text = "still typing"
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if stops != 1 {
		t.Fatalf("Esc with non-empty draft should not stop generation, stops=%d", stops)
	}
}

func TestComposerClearAttachmentsAndDirectRemovalStripInlineAnchors(t *testing.T) {
	st := composer.NewState()
	files := dropzone.NewState()
	t.Cleanup(func() {
		st.Close()
		files.Close()
	})
	st.Text = "请看 "

	tt := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{
			Attachments: composer.AttachmentOptions{
				Enabled:       prop.True,
				Files:         files,
				InlineAnchors: prop.True,
			},
		})
	}, 760, 340)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	png1 := makeTestPNG(t, 16, 16, color.RGBA{R: 220, G: 60, B: 60, A: 255})
	item1, ok := files.AddPNGBytes("capture-01.png", png1)
	if !ok {
		t.Fatal("AddPNGBytes capture-01.png failed")
	}
	st.QueueAttachmentAnchor(item1.ID, "image", item1.Name)
	tt.Frame()
	if !strings.Contains(st.Text, "[截图1]") {
		t.Fatalf("expected [截图1] after QueueAttachmentAnchor, got %q", st.Text)
	}

	// Dock × removal removes both file and [截图1] while keeping prose.
	if err := tt.Click("移除 capture-01.png"); err != nil {
		t.Fatalf("click dock remove capture-01.png: %v", err)
	}
	tt.Frame()
	if files.Len() != 0 || strings.Contains(st.Text, "[截图1]") {
		t.Fatalf("expected file and [截图1] removed together; files=%d text=%q", files.Len(), st.Text)
	}
	if !strings.Contains(st.Text, "请看") {
		t.Fatalf("expected user prose preserved, got %q", st.Text)
	}

	// Direct RemovePastedSnippet removes both snippet and [粘贴1].
	sn1 := st.AddPastedSnippet("line1\nline2\nline3")
	st.QueueAttachmentAnchor(sn1.ID, "paste", sn1.Preview)
	tt.Frame()
	if !strings.Contains(st.Text, "[粘贴1]") {
		t.Fatalf("expected [粘贴1], got %q", st.Text)
	}
	if !st.RemovePastedSnippet(sn1.ID) {
		t.Fatal("RemovePastedSnippet returned false")
	}
	tt.Frame()
	if strings.Contains(st.Text, "[粘贴1]") || len(st.PastedSnippets()) != 0 {
		t.Fatalf("expected [粘贴1] and snippet removed; text=%q snippets=%d", st.Text, len(st.PastedSnippets()))
	}

	// ClearAttachments strips all inline anchors while preserving prose.
	item2, _ := files.AddPNGBytes("capture-02.png", png1)
	st.QueueAttachmentAnchor(item2.ID, "image", item2.Name)
	sn2 := st.AddPastedSnippet("err1\nerr2\nerr3")
	st.QueueAttachmentAnchor(sn2.ID, "paste", sn2.Preview)
	tt.Frame()
	if !strings.Contains(st.Text, "[截图2]") || !strings.Contains(st.Text, "[粘贴2]") {
		t.Fatalf("expected [截图2] and [粘贴2], got %q", st.Text)
	}
	st.ClearAttachments(files)
	tt.Frame()
	if files.Len() != 0 || len(st.PastedSnippets()) != 0 {
		t.Fatalf("expected attachments cleared; files=%d snippets=%d", files.Len(), len(st.PastedSnippets()))
	}
	if strings.Contains(st.Text, "[截图2]") || strings.Contains(st.Text, "[粘贴2]") {
		t.Fatalf("ClearAttachments left orphan inline anchors in Text: %q", st.Text)
	}
	if !strings.Contains(st.Text, "请看") {
		t.Fatalf("ClearAttachments should preserve non-anchor prose, got %q", st.Text)
	}

	// Direct host files.Clear() without ClearAttachments also prunes orphan anchor on next build.
	item3, _ := files.AddPNGBytes("capture-03.png", png1)
	st.QueueAttachmentAnchor(item3.ID, "image", item3.Name)
	tt.Frame()
	if !strings.Contains(st.Text, "[截图1]") {
		t.Fatalf("expected reset sequence [截图1], got %q", st.Text)
	}
	files.Clear()
	tt.Frame()
	if strings.Contains(st.Text, "[截图1]") {
		t.Fatalf("direct files.Clear() left orphan [截图1] in Text: %q", st.Text)
	}
}

func TestComposerExternalTextEditPrunesDroppedAttachmentAndRestoreDedup(t *testing.T) {
	st := composer.NewState()
	files := dropzone.NewState()
	t.Cleanup(func() {
		st.Close()
		files.Close()
	})
	st.Text = "check "
	st.Refresh()
	status := composer.StatusStreaming
	stops := 0

	rev := ui.NewSignal(0)
	tt := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{
			Status:     func() composer.Status { rev.Get(); return status },
			EscapeStop: composer.EscapeStopDouble,
			OnStop:     func() { stops++ },
			Attachments: composer.AttachmentOptions{
				Enabled:       prop.True,
				Files:         files,
				InlineAnchors: prop.True,
			},
		})
	}, 760, 340)
	tt.SetLocale("en")
	tt.Frame()

	// 1. Direct external mutation removing [Image 1] before build must remove backing file.
	png1 := makeTestPNG(t, 16, 16, color.RGBA{R: 120, G: 180, B: 240, A: 255})
	item, ok := files.AddPNGBytes("shot.png", png1)
	if !ok {
		t.Fatal("AddPNGBytes shot.png failed")
	}
	st.QueueAttachmentAnchor(item.ID, "image", item.Name)
	tt.Frame()
	if !strings.Contains(st.Text, "[Image 1]") || files.Len() != 1 {
		t.Fatalf("expected [Image 1] and 1 file, got text=%q files=%d", st.Text, files.Len())
	}
	st.Text = "check "
	st.Refresh()
	tt.Frame()
	if files.Len() != 0 {
		t.Fatalf("external text edit removing [Image 1] left backing file behind: files=%d", files.Len())
	}

	// 2. RestorePastedSnippet after external prefix edit + duplicate anchor strips extra anchor cleanly.
	sn := st.AddPastedSnippet("first line\nsecond line")
	st.Text = "a "
	tt.Frame()
	st.InsertAttachmentAnchor(sn.ID, "paste", sn.Preview, "[Paste 1]", "Paste 1", -1, -1)
	st.Text += " and "
	st.InsertAttachmentAnchor(sn.ID, "paste", sn.Preview, "[Paste 1]", "Paste 1", -1, -1)
	st.Text = "prefix " + st.Text
	if !st.RestorePastedSnippet(sn.ID) {
		t.Fatal("RestorePastedSnippet returned false")
	}
	if strings.Contains(st.Text, "[Paste 1]") {
		t.Fatalf("RestorePastedSnippet left dangling [Paste 1]: %q", st.Text)
	}
	if !strings.Contains(st.Text, "first line\nsecond line") {
		t.Fatalf("RestorePastedSnippet did not restore content: %q", st.Text)
	}

	// 3. EscapeStopDouble armed state resets across StatusStreaming -> StatusIdle -> StatusStreaming.
	st.ClearDraft()
	tt.Frame()
	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("click editor: %v", err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !st.EscapeStopArmed(tt.Now()) {
		t.Fatal("expected EscapeStopArmed after first Esc")
	}
	status = composer.StatusIdle
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	if st.EscapeStopArmed(tt.Now()) {
		t.Fatal("expected EscapeStopArmed cleared once streaming stopped")
	}
	status = composer.StatusStreaming
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if stops != 0 {
		t.Fatalf("first Esc in new streaming turn should only arm, not stop; stops=%d", stops)
	}
}
