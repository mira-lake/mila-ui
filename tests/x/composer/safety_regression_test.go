package composer_test

import (
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestClearAllDraftSlotsReentrantUploadCancel(t *testing.T) {
	for _, mode := range []string{"close", "clear_all", "replace"} {
		t.Run(mode, func(t *testing.T) {
			state := composer.NewState()
			files := dropzone.NewState()
			t.Cleanup(func() {
				state.Close()
				files.Close()
			})
			reentered := false
			tt := testkit.NewDeferred(t, func() {
				composer.Composer(state, composer.Options{
					Label: prop.Str("Prompt"),
					Attachments: composer.AttachmentOptions{
						Enabled: prop.True,
						Files:   files,
						Dropzone: dropzone.Options{
							OnUpload: func(_ dropzone.Item, _ dropzone.UploadAttempt) func() {
								return func() {
									if reentered {
										return
									}
									reentered = true
									switch mode {
									case "close":
										state.Close()
									case "clear_all":
										state.ClearAllDraftSlots()
									case "replace":
										state.ReplaceDraft("kept")
									}
								}
							},
						},
					},
				})
			}, 640, 360)
			tt.SetLocale("en")
			tt.Frame()

			files.AddCandidates([]dropzone.Candidate{{Name: "up.bin", Size: 16, MIMEType: "application/octet-stream"}})
			if !state.SelectDraftSlot(1) {
				t.Fatal("SelectDraftSlot(1) failed")
			}
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("ClearAllDraftSlots panicked during reentrant upload cancel: %v", r)
					}
				}()
				state.ClearAllDraftSlots()
			}()
			if !reentered {
				t.Fatal("upload cancel callback did not run")
			}
			if mode == "replace" && state.Text != "kept" {
				t.Fatalf("reentrant replacement overwritten: got %q, want %q", state.Text, "kept")
			}
		})
	}
}

func TestSameSlotDraftMutationBeforeNextFrameDoesNotResurrectOldText(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mutate   func(*composer.State)
		keyMods  ui.Modifiers
		key      ui.Key
		wantSend []string
		wantSlot string
	}{
		{
			name:    "clear_then_submit",
			mutate:  (*composer.State).ClearDraft,
			keyMods: ui.Cmd,
			key:     ui.KeyEnter,
		},
		{
			name:     "replace_then_submit",
			mutate:   func(st *composer.State) { st.ReplaceDraft("new") },
			keyMods:  ui.Cmd,
			key:      ui.KeyEnter,
			wantSend: []string{"new"},
		},
		{
			name:     "clear_then_switch_slot",
			mutate:   (*composer.State).ClearDraft,
			keyMods:  ui.Alt,
			key:      ui.KeyDown,
			wantSlot: "",
		},
		{
			name:     "replace_then_switch_slot",
			mutate:   func(st *composer.State) { st.ReplaceDraft("new") },
			keyMods:  ui.Alt,
			key:      ui.KeyDown,
			wantSlot: "new",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCompletionInputTest(t)
			var sent []string
			f.onSubmit = func(ev composer.SubmitEvent) { sent = append(sent, ev.Text) }
			f.publish()
			click(t, f.Harness, "Message composer")
			f.Type("old")
			f.Frame()

			f.batch(
				func() { tc.mutate(&f.state) },
				func() { f.Key(tc.keyMods, tc.key) },
			)
			if tc.key == ui.KeyEnter {
				if !slices.Equal(sent, tc.wantSend) {
					t.Fatalf("submitted = %q, want %q (draft=%q)", sent, tc.wantSend, f.state.Text)
				}
				if len(tc.wantSend) == 0 && f.state.Text != "" {
					t.Fatalf("cleared draft resurrected: %q", f.state.Text)
				}
				return
			}
			if f.state.DraftSlotIndex() != 1 {
				t.Fatalf("active slot = %d, want 1", f.state.DraftSlotIndex())
			}
			summaries := f.state.DraftSlotSummaries(2)
			if summaries[0].Preview != tc.wantSlot {
				t.Fatalf("slot 0 preview = %q, want %q", summaries[0].Preview, tc.wantSlot)
			}
		})
	}
}

func TestCompletionKeysRequireCaretAtActiveTrigger(t *testing.T) {
	t.Run("backspace_after_moving_caret_to_start", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.items = []composer.CompletionItem{
			{ID: "dir", Trigger: composer.TriggerMention, Category: "folder", Label: "dir/", ShortToken: "dir/"},
			{ID: "sub", Trigger: composer.TriggerMention, Category: "folder", Label: "dir/sub/", ShortToken: "dir/sub/"},
		}
		f.publish()
		click(t, f.Harness, "Message composer")
		f.Type("@dir/")
		if _, ok := f.AccessNamed("Completion suggestions"); !ok {
			t.Fatal("completion popup did not open")
		}
		f.batch(
			func() { f.editor.SetTextSelection(0, 0) },
			func() { f.Key(0, ui.KeyBackspace) },
		)
		if f.state.Text != "@dir/" {
			t.Fatalf("text = %q, want %q", f.state.Text, "@dir/")
		}
	})

	t.Run("enter_after_selecting_instant_command", func(t *testing.T) {
		f := newCompletionInputTest(t)
		executed := 0
		f.opts.Completion.OnCommand = func(composer.CompletionItem, string) { executed++ }
		f.items = []composer.CompletionItem{
			{ID: "run", Trigger: composer.TriggerCommand, Label: "/run", ShortToken: "/run", ExecuteOnSelect: true},
		}
		f.remount()
		click(t, f.Harness, "Message composer")
		f.Type("/run")
		if _, ok := f.AccessNamed("Completion suggestions"); !ok {
			t.Fatal("command completion popup did not open")
		}
		f.batch(
			func() { f.editor.SetTextSelection(0, 4) },
			func() { f.Key(0, ui.KeyEnter) },
		)
		if executed != 0 {
			t.Fatalf("instant command executed %d times with range selection", executed)
		}
	})

	t.Run("delayed_tab_after_moving_caret", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.items = []composer.CompletionItem{
			{ID: "sub", Trigger: composer.TriggerMention, Category: "folder", Label: "dir/sub/", ShortToken: "dir/sub/"},
		}
		f.publish()
		click(t, f.Harness, "Message composer")
		f.Type("@dir/")
		if _, ok := f.AccessNamed("Completion suggestions"); !ok {
			t.Fatal("folder completion popup did not open")
		}
		moved := false
		f.editor.ObserveInput(func(ev ui.InputEvent) {
			if !moved && ev.Kind == ui.InputKeyUp && ev.Key == ui.KeyTab {
				moved = true
				f.editor.SetTextSelection(0, 0)
			}
		})
		f.Key(0, ui.KeyTab)
		f.Frame()
		if !moved {
			t.Fatal("expected InputKeyUp observer to move caret before posted applyTab")
		}
		if f.state.Text != "@dir/" {
			t.Fatalf("delayed tab drilled down after caret moved: %q", f.state.Text)
		}
	})
}

func TestUndoArchivePrunesAttachmentsAndRedoRestoresReferences(t *testing.T) {
	t.Run("undo_to_archive_prunes_pasted_attachment", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)
		attChanges := 0
		tt := testkit.NewDeferred(t, func() {
			composer.Composer(st, composer.Options{
				Completion: composer.CompletionOptions{
					Items: itemsVal([]composer.CompletionItem{
						{ID: "foo", Trigger: composer.TriggerMention, Category: "file", Label: "foo.go", ShortToken: "src/foo.go"},
					}),
				},
				Attachments: composer.AttachmentOptions{
					Enabled:             prop.True,
					InlineAnchors:       prop.True,
					LongPasteThreshold:  10,
					OnAttachmentsChange: func() { attChanges++ },
				},
			})
		}, 680, 420)
		tt.SetLocale("en")
		tt.Frame()
		click(t, tt, "Message composer")

		tt.Type("@foo")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if st.Text != "@foo.go " || len(st.References()) != 1 {
			t.Fatalf("after insert: text=%q refs=%+v", st.Text, st.References())
		}

		// Delete the reference via select-all + Backspace so it enters refArchive and native undo stack.
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
		if st.Text != "" {
			t.Fatalf("expected empty draft after delete, got %q", st.Text)
		}

		// Paste long text to create a collapsed snippet + inline anchor.
		tt.SetClipboard("0123456789abcdef")
		tt.Key(ui.Cmd, ui.KeyV)
		tt.Frame()
		tt.Frame()
		snips := st.PastedSnippets()
		if len(snips) != 1 || st.AnchorToken(snips[0].ID) == "" {
			t.Fatalf("expected anchored pasted snippet, text=%q snips=%+v", st.Text, snips)
		}
		pasteID := snips[0].ID
		beforeChanges := attChanges

		// Undo restores the archived @foo.go snapshot and must prune the pasted snippet.
		tt.Key(ui.Cmd, ui.KeyZ)
		tt.Frame()
		if st.Text != "@foo.go " {
			t.Fatalf("undo text = %q, want %q", st.Text, "@foo.go ")
		}
		if len(st.PastedSnippets()) != 0 {
			t.Fatalf("orphan pasted snippet survived undo to archive: %+v", st.PastedSnippets())
		}
		if tok := st.AnchorToken(pasteID); tok != "" {
			t.Fatalf("orphan anchor metadata survived undo to archive: %q", tok)
		}
		if attChanges <= beforeChanges {
			t.Fatalf("OnAttachmentsChange did not fire on archive undo: before=%d after=%d", beforeChanges, attChanges)
		}
	})

	t.Run("undo_to_archive_then_redo_keeps_reference_metadata", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)
		tt := testkit.NewDeferred(t, func() {
			composer.Composer(st, composer.Options{
				Completion: composer.CompletionOptions{
					Items: itemsVal([]composer.CompletionItem{
						{ID: "foo", Trigger: composer.TriggerMention, Category: "file", Label: "foo.go", ShortToken: "src/foo.go"},
						{ID: "bar", Trigger: composer.TriggerEntity, Category: "model", Label: "bar", ShortToken: "bar", Variants: []string{"fast", "deep"}, DefaultVariant: "fast", Meta: map[string]string{"owner": "core"}},
					}),
				},
			})
		}, 680, 420)
		tt.SetLocale("en")
		tt.Frame()
		click(t, tt, "Message composer")

		tt.Type("@foo")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		// Replace @foo.go directly by typing #bar so @foo.go is archived and sits
		// at the top of the native undo stack, then accept #bar via completion.
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type("#bar")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		refsBefore := st.References()
		if len(refsBefore) != 1 || refsBefore[0].ID != "bar" || refsBefore[0].Variant != "fast" || refsBefore[0].Meta["owner"] != "core" {
			t.Fatalf("inserted bar ref = %+v", refsBefore)
		}

		// Undo back to archived @foo.go, then immediately Redo back to #bar.
		tt.Key(ui.Cmd, ui.KeyZ)
		tt.Frame()
		if refs := st.References(); len(refs) != 1 || refs[0].ID != "foo" {
			t.Fatalf("after undo refs = %+v, want foo", refs)
		}
		tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		tt.Frame()
		refsAfter := st.References()
		if len(refsAfter) != 1 || refsAfter[0].ID != "bar" || refsAfter[0].Variant != "fast" || refsAfter[0].Meta["owner"] != "core" {
			t.Fatalf("after redo refs = %+v, want full bar metadata", refsAfter)
		}
	})
}

func TestInlinePillHoverClearsOnKeyDownWithoutLeavingTooltipStuck(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	const token = "@main.go"
	st.ReplaceDraftWithReferences(token, []composer.Reference{{
		ID: "main", Trigger: composer.TriggerMention, Category: "file",
		Label: "main.go", Token: token, FullToken: "@src/app/main.go", RuneEnd: len(token),
	}})
	tt := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{ReadOnly: prop.True})
	}, 640, 320, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	ed := tt.MustFind("Message composer")
	click(t, tt, "Message composer")
	hoverPill(t, tt, ed, ed.Y+12, "src/app/main.go", ui.LeftToRight)

	// Press a key that triggers InputKeyDown without OnTextKey/OnChange.
	tt.Key(0, ui.KeyA)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "src/app/main.go"); ok {
		t.Fatal("inline pill tooltip stayed visible after keydown")
	}

	// Moving the pointer completely away must not leave a stuck tooltip.
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "src/app/main.go"); ok {
		t.Fatal("inline pill tooltip remained stuck after pointer left editor")
	}
}

func TestVerbatimAutoPairSkipsHistoryUndo(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.ReplaceDraft("[[")
	tt := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{VerbatimWrap: prop.True})
	}, 640, 320)
	tt.SetLocale("en")
	tt.Frame()

	click(t, tt, "Message composer")
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if st.Text != "[" {
		t.Fatalf("after backspace = %q, want %q", st.Text, "[")
	}

	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if st.Text != "[[" {
		t.Fatalf("after undo = %q, want %q", st.Text, "[[")
	}

	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tt.Frame()
	if st.Text != "[" {
		t.Fatalf("after redo = %q, want %q (redo stack lost)", st.Text, "[")
	}
}

func TestCheckoutWithoutFileSourceProtectsLaterExternalFiles(t *testing.T) {
	for _, end := range []string{"cancel", "commit", "remove", "clear", "clear_user"} {
		t.Run(end, func(t *testing.T) {
			st := composer.NewState()
			hostFiles := dropzone.NewStateWithItems([]dropzone.Item{{ID: "ext", Name: "external.txt", Data: []byte("keep")}})
			t.Cleanup(func() {
				st.Close()
				hostFiles.Close()
			})

			id := st.EnqueueBlock("queued", nil, nil).ID
			if !st.CheckoutBlock(id) {
				t.Fatal("CheckoutBlock before mount failed")
			}

			mounted := ui.NewSignal(true)
			tt := testkit.NewDeferred(t, func() {
				ui.Show(mounted.Get, func() {
					composer.Composer(st, composer.Options{
						Orchestration: composer.OrchestrationOptions{Enabled: true},
						Attachments:   composer.AttachmentOptions{Enabled: prop.True, Files: hostFiles},
					})
				})
			}, 640, 360)
			tt.Frame()

			finish := func() {
				switch end {
				case "cancel":
					st.CancelCheckout()
				case "commit":
					st.CommitCheckout()
				case "remove":
					st.RemoveBlock(id)
				case "clear":
					st.ClearOrchestration()
				case "clear_user":
					st.ClearUserOrchestration()
				}
			}
			finish()
			if !hostFiles.HasItem("ext") || hostFiles.Len() != 1 {
				t.Fatalf("checkout touched later external files: len=%d items=%+v", hostFiles.Len(), hostFiles.Summaries())
			}
			if !st.HasActiveCheckout() {
				t.Fatal("checkout ended while bound to foreign external files")
			}
			for _, blk := range st.OrchestrationBlocks() {
				for _, msg := range blk.Messages {
					if len(msg.Attachments) != 0 {
						t.Fatalf("queued block absorbed external file: %+v", msg.Attachments)
					}
				}
			}

			mounted.Set(false)
			tt.Frame()
			finish()
			if st.HasActiveCheckout() {
				t.Fatal("checkout did not end after detaching external files")
			}
			if !hostFiles.HasItem("ext") || hostFiles.Len() != 1 {
				t.Fatalf("external files damaged after detach: len=%d", hostFiles.Len())
			}
		})
	}
}

func TestDisabledExternalAttachmentsUntouchedByCheckoutAndDraftSlots(t *testing.T) {
	st := composer.NewState()
	hostFiles := dropzone.NewStateWithItems([]dropzone.Item{{ID: "ext", Name: "other.txt", Data: []byte("keep")}})
	t.Cleanup(func() {
		st.Close()
		hostFiles.Close()
	})
	tt := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{
			Orchestration: composer.OrchestrationOptions{Enabled: true},
			Attachments:   composer.AttachmentOptions{Enabled: prop.False, Files: hostFiles},
		})
	}, 640, 360)
	tt.Frame()

	summaries := st.DraftSlotSummaries(2)
	if summaries[0].AttachmentCount != 0 || summaries[0].HasContent {
		t.Fatalf("disabled external files counted in slot summary: %+v", summaries[0])
	}
	if !st.SelectDraftSlot(1) {
		t.Fatal("SelectDraftSlot(1) failed")
	}
	if !hostFiles.HasItem("ext") || hostFiles.Len() != 1 {
		t.Fatalf("SelectDraftSlot mutated disabled external files: len=%d", hostFiles.Len())
	}
	if !st.SelectDraftSlot(0) {
		t.Fatal("SelectDraftSlot(0) failed")
	}

	id := st.EnqueueSubmission(composer.SubmitEvent{
		Text:        "queued",
		Attachments: []dropzone.ItemSummary{{ID: "qfile", Name: "queued.txt"}},
	}).ID
	if !st.CheckoutBlock(id) {
		t.Fatal("CheckoutBlock failed")
	}
	if !hostFiles.HasItem("ext") || hostFiles.Len() != 1 || hostFiles.HasItem("qfile") {
		t.Fatalf("CheckoutBlock mutated disabled external files: %+v", hostFiles.Summaries())
	}
	if st.HasStashedDraft() {
		t.Fatal("HasStashedDraft reported true for empty draft with disabled external files")
	}
	st.CancelCheckout()
	st.ClearAllDraftSlots()
	if !hostFiles.HasItem("ext") || hostFiles.Len() != 1 {
		t.Fatalf("ClearAllDraftSlots cleared disabled external files: %+v", hostFiles.Summaries())
	}
}

func TestClosedComposerDisablesToolbarExecutionAndContextControls(t *testing.T) {
	st := composer.NewState()
	ctxState := sampleComposerContextState()
	modelChanges := 0
	compacts := 0
	modelID := ui.NewSignal("m1")
	models := []modelpicker.Model{
		{ID: "m1", Label: "Alpha", ProviderID: "p1"},
		{ID: "m2", Label: "Beta", ProviderID: "p1"},
	}
	providers := []modelpicker.Provider{{ID: "p1", Label: "Prov"}}

	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		composer.Composer(st, composer.Options{
			Toolbar: composer.ToolbarOptions{
				Execution: modelpicker.Options{
					Providers:     testkit.Fixed(providers),
					Models:        testkit.Fixed(models),
					ProviderID:    func() string { return "p1" },
					ModelID:       modelID.Get,
					OnModelChange: func(id string) { modelChanges++; modelID.Set(id) },
				},
				Context: composer.ContextOptions{
					State:     ctxState,
					OnCompact: func() { compacts++ },
				},
			},
			OnSubmit: func(composer.SubmitEvent) {},
		})
	})

	st.Close()
	tt.Frame()

	ctxBtn, ok := tt.AccessByRole(ui.RoleButton, "Context capacity 64%")
	if !ok {
		t.Fatal("missing context capacity button")
	}
	if !ctxBtn.Disabled {
		t.Fatal("context capacity button stayed enabled after State.Close")
	}
	tt.ClickAt(ctxBtn.Bounds.Center())
	tt.Frame()
	if tt.HasText("Compact") || compacts != 0 {
		t.Fatalf("closed composer opened context popover or compacted: compacts=%d", compacts)
	}

	modelBtn, ok := tt.AccessByRole(ui.RoleButton, "Alpha")
	if !ok {
		t.Fatal("missing model picker trigger")
	}
	if !modelBtn.Disabled {
		t.Fatal("model picker trigger stayed enabled after State.Close")
	}
	tt.ClickAt(modelBtn.Bounds.Center())
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleButton, "Beta"); open || modelChanges != 0 {
		t.Fatalf("closed composer opened model picker or changed model: changes=%d", modelChanges)
	}

	expandBtn, ok := tt.AccessByRole(ui.RoleButton, "Expand composer")
	if !ok {
		t.Fatal("missing expand button")
	}
	if !expandBtn.Disabled {
		t.Fatal("expand button stayed enabled after State.Close")
	}
}

func TestOuterPadDeleteRespectsPillBoundaryAndAttachmentCleanup(t *testing.T) {
	t.Run("verbatim_combining_mark_delete", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)
		st.ReplaceDraft("[[foo]]\u0301")
		var ed *ui.TextAreaElement
		tt := testkit.NewDeferred(t, func() {
			composer.Composer(st, composer.Options{
				VerbatimWrap: prop.True,
				OnEditor:     func(e *ui.TextAreaElement) { ed = e },
			})
		}, 640, 320)
		tt.SetLocale("en")
		tt.Frame()
		click(t, tt, "Message composer")
		// Display is "\u00A0[[foo]]\u00A0 \u0301": outer pad is at index 9.
		ed.SetTextSelection(9, 9)
		tt.Frame()
		tt.Key(0, ui.KeyDelete)
		tt.Frame()
		if st.Text != "[[foo]]" {
			t.Fatalf("Delete after verbatim pill corrupted pill: got %q, want %q", st.Text, "[[foo]]")
		}
	})

	t.Run("anchor_combining_mark_delete", func(t *testing.T) {
		files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "f1", Name: "pic.png", MIMEType: "image/png"}})
		t.Cleanup(files.Close)
		st := composer.NewState()
		t.Cleanup(st.Close)
		st.InsertAttachmentAnchor("f1", "image", "pic.png", "[Image 1]", "Image 1", 0, 0)
		st.Text = "[Image 1]\u0301"
		var ed *ui.TextAreaElement
		tt := testkit.NewDeferred(t, func() {
			composer.Composer(st, composer.Options{
				Attachments: composer.AttachmentOptions{Enabled: prop.True, InlineAnchors: prop.True, Files: files},
				OnEditor:    func(e *ui.TextAreaElement) { ed = e },
			})
		}, 640, 320)
		tt.SetLocale("en")
		tt.Frame()
		click(t, tt, "Message composer")
		// Display is "\u00A0[Image 1]\u00A0 \u0301": outer pad is at index 11.
		ed.SetTextSelection(11, 11)
		tt.Frame()
		tt.Key(0, ui.KeyDelete)
		tt.Frame()
		if st.Text != "[Image 1]" || !files.HasItem("f1") || st.AnchorToken("f1") != "[Image 1]" {
			t.Fatalf("Delete corrupted anchor: text=%q hasFile=%v token=%q", st.Text, files.HasItem("f1"), st.AnchorToken("f1"))
		}
	})

	t.Run("combining_mark_between_pills_backspace", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)
		st.ReplaceDraft("[[foo]]\u0301[[bar]]")
		var ed *ui.TextAreaElement
		tt := testkit.NewDeferred(t, func() {
			composer.Composer(st, composer.Options{
				VerbatimWrap: prop.True,
				OnEditor:     func(e *ui.TextAreaElement) { ed = e },
			})
		}, 640, 320)
		tt.SetLocale("en")
		tt.Frame()
		click(t, tt, "Message composer")
		// Display is "\u00A0[[foo]]\u00A0 \u0301 \u00A0[[bar]]\u00A0":
		// 0:NBSP 1..7:[[foo]] 8:NBSP 9:' ' 10:\u0301 11:' ' 12:NBSP
		ed.SetTextSelection(12, 12)
		tt.Frame()
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
		if st.Text != "[[foo]][[bar]]" {
			t.Fatalf("Backspace before second pill corrupted first pill: got %q, want %q", st.Text, "[[foo]][[bar]]")
		}
	})

	t.Run("outer_pad_delete_shrinks_surviving_short_ref", func(t *testing.T) {
		st := composer.NewState()
		t.Cleanup(st.Close)
		const text = "(@src/main.go)x @lib/main.go"
		st.ReplaceDraftWithReferences(text, []composer.Reference{
			{ID: "a", Trigger: composer.TriggerMention, Category: "file", Token: "@src/main.go", FullToken: "@src/main.go", RuneStart: 1, RuneEnd: 13},
			{ID: "b", Trigger: composer.TriggerMention, Category: "file", Token: "@lib/main.go", FullToken: "@lib/main.go", RuneStart: 16, RuneEnd: 28},
		})
		var ed *ui.TextAreaElement
		tt := testkit.NewDeferred(t, func() {
			composer.Composer(st, composer.Options{
				OnEditor: func(e *ui.TextAreaElement) { ed = e },
			})
		}, 640, 320)
		tt.SetLocale("en")
		tt.Frame()
		click(t, tt, "Message composer")
		// Display starts with "( \u00A0@src/main.go\u00A0 )x ...":
		// 0:'(' 1:' ' 2:NBSP 3..14:@src/main.go 15:NBSP 16:' ' 17:')'
		ed.SetTextSelection(16, 16)
		tt.Frame()
		tt.Key(0, ui.KeyDelete)
		tt.Frame()
		if st.Text != "(@src/main.gox @main.go" {
			t.Fatalf("surviving short ref did not shrink: got %q, want %q", st.Text, "(@src/main.gox @main.go")
		}
	})
}

func TestSiblingComposerDoesNotHijackWindowPasteShortcut(t *testing.T) {
	stA, stB := composer.NewState(), composer.NewState()
	filesA := dropzone.NewState()
	t.Cleanup(func() {
		stA.Close()
		stB.Close()
		filesA.Close()
	})
	hostPastes := 0
	tt := testkit.NewDeferred(t, func() {
		ui.Shortcut(ui.Cmd, ui.KeyV, func() { hostPastes++ })
		ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Padding(12)).Children(func() {
			ui.ButtonBase().Label("Outside").Style(s.Width(80), s.Height(28)).OnClick(func() {})
			composer.Composer(stA, composer.Options{
				Label: prop.Str("Composer A"),
				Toolbar: composer.ToolbarOptions{
					Actions: actionsVal([]composer.ToolbarAction{{ID: "a", Label: "Act A"}}),
				},
				Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: filesA},
			})
			composer.Composer(stB, composer.Options{
				Label:       prop.Str("Composer B"),
				Attachments: composer.AttachmentOptions{Enabled: prop.False},
			})
		})
	}, 720, 520)
	tt.SetLocale("en")
	tt.Frame()

	// 1. Focus outside, pointer outside: host Cmd+V must fire (not swallowed by Composer B).
	click(t, tt, "Outside")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.SetClipboard("plain text")
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	if hostPastes != 1 {
		t.Errorf("host paste shortcut swallowed by idle Composer: hostPastes=%d", hostPastes)
	}

	// 2. Focus outside, hover Composer A with PNG clipboard: Composer A must receive it (not swallowed by Composer B).
	hostPastes = 0
	edA := tt.MustFind("Composer A")
	tt.MoveTo(edA.Center())
	tt.Frame()
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.URIList, []byte("https://example.org/")), transfer.Bytes(transfer.Text, []byte("text")))))
	tt.Key(ui.Cmd, ui.KeyV)
	if hostPastes != 1 {
		t.Error("web link paste swallowed")
	}
	hostPastes = 0
	png := makeTestPNG(t, 16, 16, color.RGBA{R: 50, G: 120, B: 220, A: 255})
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, png))))
	tt.Key(ui.Cmd, ui.KeyV)
	filesA.FlushAsync()
	tt.Frame()
	if filesA.Len() != 1 || hostPastes != 0 {
		t.Fatalf("hovered Composer A missed paste: filesA=%d hostPastes=%d", filesA.Len(), hostPastes)
	}

	// 3. Focus a non-text button inside Composer A: PNG pastes into A; plain text falls through to host.
	filesA.Clear()
	tt.Frame()
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.MustFocus("More actions")
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, png))))
	tt.Key(ui.Cmd, ui.KeyV)
	filesA.FlushAsync()
	tt.Frame()
	if filesA.Len() != 1 || hostPastes != 0 {
		t.Fatalf("focused Composer A missed PNG paste: filesA=%d hostPastes=%d", filesA.Len(), hostPastes)
	}
	tt.SetClipboard("plain text")
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	if hostPastes != 1 {
		t.Fatalf("focused Composer A swallowed non-attachment paste: hostPastes=%d", hostPastes)
	}
}

func TestBrowsingDirCategorySwitchDoesNotCorruptPublishedMatches(t *testing.T) {
	f := newCompletionInputTest(t)
	f.items = []composer.CompletionItem{
		{ID: "sub", Trigger: composer.TriggerMention, Category: "folder", Label: "docs/sub/", ShortToken: "docs/sub/"},
		{ID: "b", Trigger: composer.TriggerMention, Category: "file", Label: "docs/b.go", ShortToken: "docs/b.go"},
		{ID: "c", Trigger: composer.TriggerMention, Category: "file", Label: "docs/c.go", ShortToken: "docs/c.go"},
	}
	var selected []composer.Reference
	f.onSelect = func(r composer.Reference) { selected = append(selected, r) }
	f.publish()

	click(t, f.Harness, "Message composer")
	f.Type("@docs/")
	rowB, ok := f.AccessByRole(ui.RoleButton, "docs/b.go")
	if !ok {
		t.Fatal("missing docs/b.go row")
	}
	// Ctrl+Tab twice switches activeCategory All -> folder -> file; KeyDown
	// triggers same-batch resolveCompletionSession in browsingDir before the
	// frame refreshes (wrapping activeIndex 0 -> 1 -> 0 across the two files).
	// Moving over the still-mounted docs/b.go row (index 1) must read
	// docs/b.go's key, not docs/c.go written into an aliased slice.
	f.batch(
		func() { f.Key(ui.Ctrl, ui.KeyTab) },
		func() { f.Key(ui.Ctrl, ui.KeyTab) },
		func() { f.Key(0, ui.KeyDown) },
		func() { f.Key(0, ui.KeyDown) },
		func() { f.MoveTo(rowB.Bounds.Center()) },
	)
	f.Key(0, ui.KeyEnter)
	if len(selected) != 1 || selected[0].ID != "b" || f.state.Text != "@b.go " {
		t.Fatalf("published match snapshot aliased in place: text=%q selected=%+v", f.state.Text, selected)
	}
}

func TestFileSelectionEpochAdvanceNotifiesOnTextChange(t *testing.T) {
	for _, op := range []string{"clear", "replace_nil"} {
		t.Run(op, func(t *testing.T) {
			files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "f1", Name: "pic.png", MIMEType: "image/png"}})
			t.Cleanup(files.Close)
			st := composer.NewState()
			t.Cleanup(st.Close)
			st.ReplaceDraft("check ")
			st.InsertAttachmentAnchor("f1", "image", "pic.png", "[Image 1]", "Image 1", 6, 6)
			var edits []string
			tt := testkit.NewDeferred(t, func() {
				composer.Composer(st, composer.Options{
					Attachments: composer.AttachmentOptions{
						Enabled:       prop.True,
						InlineAnchors: prop.True,
						Files:         files,
					},
					OnTextChange: func(text string) { edits = append(edits, text) },
				})
			}, 640, 320)
			tt.Frame()
			edits = nil

			if op == "clear" {
				files.Clear()
			} else {
				files.Replace(nil)
			}
			tt.Frame()
			if st.Text != "check " {
				t.Fatalf("text after %s = %q, want %q", op, st.Text, "check ")
			}
			if !slices.Equal(edits, []string{"check "}) {
				t.Fatalf("OnTextChange edits after %s = %q, want [\"check \"]", op, edits)
			}
		})
	}
}

func TestToolbarPlanModeActionRespectsDisablePlanMode(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.PinAction("plan")
	planChanges := 0
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		composer.Composer(st, composer.Options{
			DisablePlanMode: true,
			OnPlanModeChange: func(bool) {
				planChanges++
			},
			Toolbar: composer.ToolbarOptions{
				Actions: actionsVal([]composer.ToolbarAction{
					{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Icon: icons.Compass(), Toggle: true, Pinnable: true, IsPlanMode: true},
				}),
			},
		})
	})

	pinned, ok := tt.AccessByRole(ui.RoleButton, "Plan mode")
	if !ok {
		t.Fatal("missing pinned Plan mode button")
	}
	if !pinned.Disabled {
		t.Fatal("pinned Plan mode button must be disabled when DisablePlanMode is true")
	}
	tt.ClickAt(pinned.Bounds.Center())
	tt.Frame()
	if st.PlanMode || planChanges != 0 {
		t.Fatalf("pinned Plan action mutated state while DisablePlanMode: plan=%v changes=%d", st.PlanMode, planChanges)
	}

	click(t, tt, "More actions")
	var menuBounds ui.Rect
	menuDisabled := false
	foundMenu := false
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleButton && n.Name == "Plan mode" && n.Bounds != pinned.Bounds {
			menuBounds = n.Bounds
			menuDisabled = n.Disabled
			foundMenu = true
			break
		}
	}
	if !foundMenu {
		t.Fatal("missing Plan mode row in + menu")
	}
	if !menuDisabled {
		t.Fatal("+ menu Plan mode row must be disabled when DisablePlanMode is true")
	}
	tt.ClickAt(menuBounds.Center())
	tt.Frame()
	if st.PlanMode || planChanges != 0 {
		t.Fatalf("+ menu Plan action mutated state while DisablePlanMode: plan=%v changes=%d", st.PlanMode, planChanges)
	}
}

func TestEditorReplaceProseAndWholePillStripsSyntheticOuterPad(t *testing.T) {
	for _, tc := range []struct {
		name      string
		selStart  int
		selEnd    int
		insert    string
		paste     bool
		wantText  string
		wantCaret int
	}{
		{"left_prose_and_pill", 0, 9, "Z", false, "Z乙", 1},
		{"pill_and_right_prose", 2, 11, "Z", false, "甲Z", 2},
		{"left_prose_and_pill_with_space", 0, 9, "Z ", false, "Z 乙", 2},
		{"pill_and_right_prose_with_space", 2, 11, " Z", false, "甲 Z", 3},
		{"replace_with_newline", 2, 11, "\n", false, "甲\n", 2},
		{"select_all_paste_with_space", 0, 11, "甲 Z", true, "甲 Z", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			st.ReplaceDraft("甲[[x]]乙")
			var ed *ui.TextAreaElement
			tt := testkit.NewDeferred(t, func() {
				composer.Composer(st, composer.Options{
					VerbatimWrap: prop.True,
					OnEditor:     func(e *ui.TextAreaElement) { ed = e },
				})
			}, 640, 320)
			tt.SetLocale("en")
			tt.Frame()

			click(t, tt, "Message composer")
			ed.SetTextSelection(tc.selStart, tc.selEnd)
			tt.Frame()
			if tc.insert == "\n" {
				tt.Key(0, ui.KeyEnter)
			} else if tc.paste {
				tt.SetClipboard(tc.insert)
				tt.Key(ui.Cmd, ui.KeyV)
			} else {
				tt.Type(tc.insert)
			}
			tt.Frame()
			a, b := st.TextSelection()
			if st.Text != tc.wantText || a != tc.wantCaret || b != tc.wantCaret {
				t.Fatalf("got text=%q sel=(%d,%d), want text=%q sel=(%d,%d)", st.Text, a, b, tc.wantText, tc.wantCaret, tc.wantCaret)
			}
		})
	}
}

func TestDirectTextBeforePillDelete(t *testing.T) {
	f := newCompletionInputTest(t)
	f.opts.VerbatimWrap = prop.True
	f.state.ReplaceDraft("[[foo]]x[[bar]]")
	f.remount()
	click(t, f.Harness, "Message composer")
	f.editor.SetTextSelection(12, 12)
	f.Frame()
	f.batch(func() { f.state.Text = "a"; f.state.Refresh() }, func() { f.Key(0, ui.KeyBackspace) })
	if f.state.Text != "a" {
		t.Fatalf("draft=%q", f.state.Text)
	}
}

func TestHiddenInternalSelection(t *testing.T) {
	for _, action := range []string{"slot", "checkout"} {
		t.Run(action, func(t *testing.T) {
			f := newCompletionInputTest(t)
			enabled := ui.NewSignal(true)
			f.opts.Attachments = composer.AttachmentOptions{Enabled: enabled.Get, InlineAnchors: prop.True}
			f.opts.Orchestration.Enabled = true
			f.remount()
			click(t, f.Harness, "Message composer")
			png := tinyTestPNG(t)
			f.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, png))))
			f.Key(ui.Cmd, ui.KeyV)
			f.state.FlushAttachments()
			f.Frame()
			refs := f.state.References()
			if len(refs) != 1 {
				t.Fatalf("paste refs=%+v", refs)
			}
			id := refs[0].ID
			data, ok := f.state.AttachmentData(id)
			if !ok || len(data) == 0 {
				t.Fatal("missing paste bytes")
			}
			if action == "checkout" && !f.state.CheckoutBlock(f.state.EnqueueBlock("queued", nil, nil).ID) {
				t.Fatal("checkout failed")
			}
			f.Frame()
			enabled.Set(false)
			f.Frame()
			if action == "slot" {
				if !f.state.SelectDraftSlot(1) || !f.state.SelectDraftSlot(0) {
					t.Error("slot switch failed")
				}
			} else {
				f.state.CancelCheckout()
			}
			enabled.Set(true)
			f.Frame()
			if got, _ := f.state.AttachmentData(id); !slices.Equal(got, data) || f.state.AnchorToken(id) == "" || f.state.HasActiveCheckout() {
				t.Fatalf("restored bytes=%d refs=%+v", len(got), f.state.References())
			}
		})
	}
}

func TestHiddenExternalSelection(t *testing.T) {
	for _, action := range []string{"slot", "cancel", "commit", "commit_before_refresh", "clear_all"} {
		t.Run(action, func(t *testing.T) {
			files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "a", Name: "a.txt", Data: []byte("a")}})
			t.Cleanup(files.Close)
			f := newCompletionInputTest(t)
			enabled := ui.NewSignal(true)
			f.opts.Attachments = composer.AttachmentOptions{Enabled: enabled.Get, Files: files}
			f.opts.Orchestration.Enabled = true
			f.remount()
			if action == "slot" {
				if !f.state.SelectDraftSlot(1) {
					t.Fatal("slot switch failed")
				}
			} else if !f.state.CheckoutBlock(f.state.EnqueueBlock("queued", nil, nil).ID) {
				t.Fatal("checkout failed")
			}
			f.Frame()
			replace := func() { files.Replace([]dropzone.Item{{ID: "b", Name: "b.txt", Data: []byte("host")}}) }
			if action == "commit_before_refresh" {
				f.batch(func() { enabled.Set(false); replace(); f.state.CommitCheckout() })
			} else {
				enabled.Set(false)
				f.Frame()
				if action == "clear_all" {
					f.state.ClearAllDraftSlots()
					f.Frame()
					if !f.state.CancelCheckout() || files.Len() != 0 {
						t.Fatal("clear lost checkout owner")
					}
					return
				}
				if action == "slot" {
					if !f.state.SelectDraftSlot(0) || !files.HasItem("a") {
						t.Fatal("missing restored file")
					}
					f.Frame()
					if !f.state.SelectDraftSlot(1) || files.Len() != 0 {
						t.Fatal("file followed empty slot")
					}
					return
				}
				replace()
				f.state.Refresh()
				f.Frame()
				if action == "cancel" {
					f.state.CancelCheckout()
				} else {
					f.state.CommitCheckout()
				}
			}
			if data, _ := files.ItemData("b"); string(data) != "host" || !f.state.HasActiveCheckout() || len(f.state.OrchestrationBlocks()[0].Messages[0].Attachments) != 0 {
				t.Fatalf("checkout=%t files=%+v", f.state.HasActiveCheckout(), files.Summaries())
			}
		})
	}
}

func TestHistoryRepeatedDisplay(t *testing.T) {
	f := newCompletionInputTest(t)
	click(t, f.Harness, "Message composer")
	for _, item := range []composer.CompletionItem{
		{ID: "a", Trigger: composer.TriggerMention, Label: "foo.go", Category: "file", ShortToken: "src/foo.go"},
		{ID: "bar", Trigger: composer.TriggerEntity, Label: "bar", Category: "model", ShortToken: "bar"},
		{ID: "c", Trigger: composer.TriggerMention, Label: "foo.go", Category: "file", ShortToken: "lib/foo.go"},
	} {
		item.Meta = map[string]string{"key": item.ID}
		f.items = []composer.CompletionItem{item}
		f.publish()
		f.Key(ui.Cmd, ui.KeyA)
		if item.ID == "bar" {
			f.Type("#bar")
		} else {
			f.Type("@foo")
		}
		f.Key(0, ui.KeyEnter)
		f.Frame()
		if r := f.state.References(); len(r) != 1 || r[0].ID != item.ID {
			t.Fatalf("insert %s: %+v", item.ID, r)
		}
	}
	for i, id := range []string{"bar", "a", "bar", "c"} {
		mods := ui.Cmd
		if i >= 2 {
			mods |= ui.Shift
		}
		f.Key(mods, ui.KeyZ)
		f.Frame()
		refs := f.state.References()
		if len(refs) != 1 || refs[0].ID != id || refs[0].Meta["key"] != id || id == "a" && refs[0].FullToken != "@src/foo.go" || id == "c" && refs[0].FullToken != "@lib/foo.go" {
			t.Errorf("step %d want %s got %+v", i, id, refs)
		}
	}
}

func TestStaleAnchorCannotRemoveHostFile(t *testing.T) {
	for _, action := range []string{"undo", "submit"} {
		t.Run(action, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			f := newCompletionInputTest(t)
			id := "a"
			replace := func() { files.Replace([]dropzone.Item{{ID: id, Name: "new.txt", Data: []byte("host")}}) }
			changes := 0
			f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files, InlineAnchors: prop.True, OnAttachmentsChange: func() { changes++ }}
			f.opts.Orchestration.Enabled = true
			if action == "submit" {
				block := f.state.EnqueueSubmission(composer.SubmitEvent{Text: "[A]", References: []composer.Reference{{ID: id, Trigger: composer.TriggerAttachment, Category: "file", Token: "[A]", RuneEnd: 3}}, Attachments: []dropzone.ItemSummary{{ID: id, Name: "old.txt"}}})
				if !f.state.CheckoutBlock(block.ID) {
					t.Fatal("checkout failed")
				}
				replace()
			}
			f.remount()
			click(t, f.Harness, "Message composer")
			if action == "undo" {
				f.Type("@alpha")
				f.Key(0, ui.KeyEnter)
				f.Frame()
				if len(f.state.References()) != 1 {
					t.Fatal("missing reference")
				}
				f.Key(ui.Cmd, ui.KeyA)
				f.Key(0, ui.KeyBackspace)
				f.Frame()
				id = files.AddCandidates([]dropzone.Candidate{{Name: "old.txt", Data: []byte("old")}})[0].ID
				f.state.InsertAttachmentAnchor(id, "file", "old.txt", "[File]", "File", -1, -1)
				f.Frame()
			}
			changes = 0
			f.batch(func() {
				if action == "undo" {
					replace()
					changes = 0 // Count only changes after the host replacement.
					f.Key(ui.Cmd, ui.KeyZ)
				} else {
					f.state.Text = "replacement"
					f.state.Refresh()
					f.Key(ui.Cmd, ui.KeyEnter)
				}
			})
			if data, _ := files.ItemData(id); string(data) != "host" || files.Len() != 1 || changes != 0 {
				t.Fatalf("files=%+v changes=%d", files.Summaries(), changes)
			}
		})
	}
}

func TestCompletionSwitchToIdenticalDraft(t *testing.T) {
	f := newCompletionInputTest(t)
	f.opts.SubmitShortcut = composer.SubmitEnter
	f.opts.Attachments.Enabled = prop.True
	f.state.SelectDraftSlot(1)
	f.state.ReplaceDraft("@foo")
	f.state.AddPastedSnippet("keep")
	f.state.SelectDraftSlot(0)
	switchSlot := false
	f.query = func(composer.TriggerKind, string) []composer.CompletionItem {
		if switchSlot {
			switchSlot = false
			f.state.SelectDraftSlot(1)
		}
		return []composer.CompletionItem{{ID: "a", Trigger: composer.TriggerMention, Category: "file", Label: "foo.go"}, {ID: "b", Trigger: composer.TriggerMention, Category: "folder", Label: "foo/"}}
	}
	f.onSubmit = func(composer.SubmitEvent) { t.Error("submitted another slot") }
	f.remount()
	click(t, f.Harness, "Message composer")
	f.Type("@foo")
	f.batch(func() { f.Key(ui.Ctrl, ui.KeyTab); switchSlot = true }, func() { f.Key(0, ui.KeyEnter) })
	if f.state.DraftSlotIndex() != 1 || len(f.state.PastedSnippets()) != 1 {
		t.Fatalf("slot=%d snippets=%v", f.state.DraftSlotIndex(), f.state.PastedSnippets())
	}
}

func TestSameBatchEditorInput(t *testing.T) {
	for _, tc := range []struct {
		name       string
		controlled bool
		want       string
	}{
		{"type", true, "ab"},
		{"compose", true, "a好"},
		{"paste", true, "ab"},
		{"png", false, ""},
		{"file", false, ""},
		{"undo", false, "hi"},
		{"undo_after_frame", false, "hi"},
		{"backspace", false, ""},
		{"newline", false, "\n"},
		{"plan", false, ""},
		{"multiline", false, "a\nb\nc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			f := newCompletionInputTest(t)
			f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files}
			var sent []string
			if tc.controlled {
				f.opts.OnTextChange = f.state.ReplaceDraft
			} else {
				f.onSubmit = func(e composer.SubmitEvent) { sent = append(sent, e.Text); f.state.ClearDraft() }
			}
			f.remount()
			click(t, f.Harness, "Message composer")
			if !tc.controlled {
				f.Type("sent")
				f.Frame()
			}
			switch tc.name {
			case "paste":
				f.SetClipboard("b")
			case "multiline":
				f.SetClipboard("a\r\nb\rc")
			case "png":
				f.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, tinyTestPNG(t)))))
			case "file":
				path := filepath.Join(t.TempDir(), "notes.txt")
				if err := os.WriteFile(path, []byte("notes"), 0600); err != nil {
					t.Fatal(err)
				}
				clip, err := transfer.FileData(path)
				if err != nil {
					t.Fatal(err)
				}
				f.SetClipboardData(clip)
			}
			start := func() {
				if tc.controlled {
					f.Type("a")
				} else {
					f.Key(ui.Cmd, ui.KeyEnter)
				}
			}
			input := func() {
				switch tc.name {
				case "type":
					f.Type("b")
				case "compose":
					f.Compose("hao", 3)
					f.Type("好")
				case "paste", "multiline", "png", "file":
					f.Key(ui.Cmd, ui.KeyV)
				case "undo", "undo_after_frame":
					f.Type("h")
					f.Type("i")
				case "backspace":
					f.Key(0, ui.KeyBackspace)
				case "newline":
					f.Key(0, ui.KeyEnter)
				case "plan":
					f.Key(ui.Shift, ui.KeyTab)
				}
			}
			if tc.name == "undo_after_frame" {
				f.batch(start)
				f.batch(input)
			} else {
				f.batch(start, input)
			}
			files.FlushAsync()
			f.Frame()
			if !tc.controlled && !slices.Equal(sent, []string{"sent"}) {
				t.Fatalf("submitted %q", sent)
			}
			// Within the submit batch the native buffer may still contain the
			// previous draft. Check the edit independently of that prefix.
			draft := f.state.Text
			match := draft == tc.want
			switch tc.name {
			case "newline", "multiline":
				match = strings.HasSuffix(draft, tc.want)
			case "undo":
				match = strings.Contains(draft, "h") && strings.Contains(draft, "i")
			case "backspace":
				match = len(draft) < len(sent[0])
			}
			if !match || f.state.PlanMode != (tc.name == "plan") {
				t.Errorf("draft=%q plan=%t", draft, f.state.PlanMode)
			}
			if (tc.name == "png" || tc.name == "file") && files.Len() != 1 {
				t.Errorf("attachments=%d, want 1", files.Len())
			}
			if tc.name == "undo" || tc.name == "undo_after_frame" {
				f.Key(ui.Cmd, ui.KeyZ)
				f.Frame()
				if strings.ContainsAny(f.state.Text, "hi") || tc.name == "undo_after_frame" && f.state.Text != "" {
					t.Errorf("undo restored %q", f.state.Text)
				}
			}
		})
	}
}
