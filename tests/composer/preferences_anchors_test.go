package composer_test

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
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

			tt := ui.NewTester(func(c *ui.Context) {
				guide = composer.ShortcutGuide(c, tc.shortcut, st.SendMode, true, composer.EscapeStopDouble)
				composer.Composer(c, st, composer.Options{
					Status:         composer.StatusStreaming,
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

func TestComposerCollapseOnSubmit(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(func() { st.Close() })
	st.Expanded = true
	st.Text = "Long draft to send"
	var expandedEvents []bool

	tt := ui.NewTester(func(c *ui.Context) {
		composer.Composer(c, st, composer.Options{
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
	tt := ui.NewTester(func(c *ui.Context) {
		composer.Composer(c, st, composer.Options{
			Attachments: composer.AttachmentOptions{
				Enabled:                  true,
				DisableLongPasteCollapse: true,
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

	tt := ui.NewTester(func(c *ui.Context) {
		composer.Composer(c, st, composer.Options{
			SubmitShortcut: composer.SubmitEnter,
			Attachments: composer.AttachmentOptions{
				Enabled:       true,
				Files:         files,
				InlineAnchors: true,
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

func TestComposerEscapeStopDoubleProtection(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(func() { st.Close() })
	stops := 0
	tt := ui.NewTester(func(c *ui.Context) {
		composer.Composer(c, st, composer.Options{
			Status:     composer.StatusStreaming,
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
	if !st.EscapeStopArmed(time.Now()) {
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
