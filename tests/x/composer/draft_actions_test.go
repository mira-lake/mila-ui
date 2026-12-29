package composer_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestSlotSwitchAndSubmitBetweenBuilds(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		undo, replace, enter bool
	}{
		{name: "submit"},
		{name: "undo before submit", undo: true},
		{name: "callback replaces draft", undo: true, replace: true, enter: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCompletionInputTest(t)
			s := &f.state
			s.SelectDraftSlot(1)
			s.ReplaceDraftWithReferences("@next 正文", []composer.Reference{{ID: "next", Trigger: composer.TriggerMention, Token: "@next", RuneEnd: 5}})
			s.AddPastedSnippet("incoming attachment")
			s.SelectDraftSlot(0)
			want, wantID := "@next 正文", "next"
			if tc.replace {
				want, wantID = "@host 改稿", "host"
				f.opts.DraftBox.OnSlotChange = func(index int) {
					if index != 1 {
						t.Fatalf("changed to %d", index)
					}
					s.ReplaceDraftWithReferences(want, []composer.Reference{{ID: wantID, Trigger: composer.TriggerMention, Token: "@host", RuneEnd: 5}})
				}
			}
			mod := ui.Cmd
			if tc.enter {
				f.opts.SubmitShortcut = composer.SubmitEnter
				mod = 0
			}
			var sent []composer.SubmitEvent
			f.opts.OnSubmit = func(e composer.SubmitEvent) { sent = append(sent, e) }
			f.remount()
			click(t, f.Harness, "Message composer")
			f.Type("outgoing")
			f.Key(0, ui.KeyHome)
			f.Type("edited ")
			events := []func(){func() { f.Key(ui.Alt, ui.KeyDown) }}
			if tc.undo {
				events = append(events, func() { f.Key(ui.Cmd, ui.KeyZ) })
			}
			events = append(events, func() { f.Key(mod, ui.KeyEnter) })
			f.batch(events...)
			if s.DraftSlotIndex() != 1 || s.Text != want || len(sent) != 1 {
				t.Fatalf("slot %d, text %q, sent %+v", s.DraftSlotIndex(), s.Text, sent)
			}
			ev := sent[0]
			if ev.Text != want || len(ev.References) != 1 || ev.References[0].ID != wantID || len(ev.PastedSnippets) != 1 || ev.PastedSnippets[0].Text != "incoming attachment" {
				t.Fatalf("incoming submission = %+v", ev)
			}
			if !s.SelectDraftSlot(0) || s.Text != "edited outgoing" || len(s.PastedSnippets()) != 0 {
				t.Fatalf("outgoing slot changed: %q", s.Text)
			}
		})
	}
}

func TestRepeatedSlotSwitchInOneBatch(t *testing.T) {
	f := newCompletionInputTest(t)
	var sent []string
	var slots []int
	f.opts.OnSubmit = func(ev composer.SubmitEvent) { sent = append(sent, ev.Text) }
	f.opts.DraftBox.OnSlotChange = func(i int) { slots = append(slots, i) }
	f.state.SelectDraftSlot(1)
	f.state.ReplaceDraft("other")
	f.state.SelectDraftSlot(0)
	f.remount()
	click(t, f.Harness, "Message composer")
	f.Type("home")
	f.batch(func() { f.Key(ui.Alt, ui.KeyDown) }, func() { f.Key(ui.Alt, ui.KeyDown) }, func() { f.Key(ui.Cmd, ui.KeyZ) }, func() { f.Key(ui.Cmd, ui.KeyEnter) })
	if !slices.Equal(slots, []int{1, 0}) || !slices.Equal(sent, []string{"home"}) || f.state.Text != "home" {
		t.Fatalf("switches %v, sent %q, draft %q", slots, sent, f.state.Text)
	}
}

func mountAttachmentFiles(t *testing.T, f *completionInputTest) *dropzone.State {
	t.Helper()
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files, InlineAnchors: prop.True}
	f.remount()
	return files
}

func populateFileAndPaste(t *testing.T, f *completionInputTest, files *dropzone.State) {
	t.Helper()
	files.Replace([]dropzone.Item{{ID: "file", Name: "notes.txt", Data: []byte("file contents")}})
	sn := f.state.AddPastedSnippet("paste contents")
	if !f.state.InsertAttachmentAnchor("file", "file", "notes.txt", "[File]", "File", -1, -1) ||
		!f.state.InsertAttachmentAnchor(sn.ID, "paste", "notes", "[Paste]", "Paste", -1, -1) {
		t.Fatal("could not insert both anchors")
	}
}

func insertFileAndPaste(t *testing.T, f *completionInputTest) *dropzone.State {
	t.Helper()
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files, InlineAnchors: prop.True}
	populateFileAndPaste(t, f, files)
	return files
}

func TestActionSnapshotsPruneDroppedAnchors(t *testing.T) {
	for _, action := range []string{"send", "empty send", "checkout", "switch"} {
		t.Run(action, func(t *testing.T) {
			f := newCompletionInputTest(t)
			s := &f.state
			var files *dropzone.State
			var block composer.TurnBlock
			if action == "checkout" {
				files = mountAttachmentFiles(t, f)
				s.ReplaceDraft("stashed draft")
				block = s.EnqueueBlock("queued", nil, nil)
				if !s.CheckoutBlock(block.ID) {
					t.Fatal("checkout failed")
				}
				populateFileAndPaste(t, f, files)
			} else {
				files = insertFileAndPaste(t, f)
			}
			var sent []composer.SubmitEvent
			f.opts.OnSubmit = func(ev composer.SubmitEvent) {
				sent = append(sent, ev)
				if _, ok := ev.AttachmentData("file"); ok {
					t.Fatal("removed file data still readable")
				}
			}
			changes := 0
			f.opts.Attachments.OnAttachmentsChange = func() { changes++ }
			f.remount()
			click(t, f.Harness, "Message composer")
			f.Key(ui.Cmd, ui.KeyA)
			changes = 0
			edit := func() { f.Type("替代") }
			next := func() { f.Key(ui.Cmd, ui.KeyEnter) }
			if action == "empty send" {
				edit = func() { f.Key(0, ui.KeyBackspace) }
			}
			if action == "switch" {
				next = func() { f.Key(ui.Alt, ui.KeyDown) }
			}
			f.batch(edit, next)
			if changes != 1 {
				t.Fatalf("removing file and paste notified %d times", changes)
			}
			switch action {
			case "send":
				if len(sent) != 1 || sent[0].Text != "替代" || len(sent[0].Attachments)+len(sent[0].PastedSnippets)+len(sent[0].References) != 0 {
					t.Fatalf("submission = %+v", sent)
				}
			case "empty send":
				if len(sent) != 0 || s.Text != "" {
					t.Fatalf("empty edit sent %+v, draft %q", sent, s.Text)
				}
			case "checkout":
				if s.HasActiveCheckout() || !s.CheckoutBlock(block.ID) || s.Text != "替代" {
					t.Fatalf("committed text = %q", s.Text)
				}
			case "switch":
				if s.DraftSlotIndex() != 1 || !s.SelectDraftSlot(0) || s.Text != "替代" {
					t.Fatalf("restored text = %q", s.Text)
				}
			}
			if files.Len() != 0 || len(s.PastedSnippets()) != 0 || len(s.References()) != 0 {
				t.Fatalf("backing or references survived %s", action)
			}
		})
	}
}

func TestPruneObserverTakesOverDraftAction(t *testing.T) {
	for _, action := range []string{"replace", "replace same text", "checkout", "switch"} {
		t.Run(action, func(t *testing.T) {
			f := newCompletionInputTest(t)
			s := &f.state
			files := insertFileAndPaste(t, f)
			files.Replace([]dropzone.Item{{ID: "file", Name: "old.txt"}, {ID: "second", Name: "also-old.txt"}})
			s.InsertAttachmentAnchor("second", "file", "old", "[Second]", "Second", -1, -1)
			original := s.EnqueueBlock("original", nil, nil)
			other := s.EnqueueBlock("incoming", nil, nil)
			if action == "checkout" {
				f.remount()
				// Keep both old anchors and their backing on the active checkout.
				if !s.CheckoutBlock(original.ID) {
					t.Fatal("checkout failed")
				}
				files.Replace([]dropzone.Item{{ID: "file", Name: "old.txt"}, {ID: "second", Name: "also-old.txt"}})
				s.InsertAttachmentAnchor("file", "file", "old", "[File]", "File", -1, -1)
				s.InsertAttachmentAnchor("second", "file", "old", "[Second]", "Second", -1, -1)
			}
			var sent []string
			f.opts.OnSubmit = func(ev composer.SubmitEvent) { sent = append(sent, ev.Text) }
			taken := false
			armed := false
			want := "incoming"
			if action == "replace same text" {
				want = "replacement"
			}
			f.opts.Attachments.OnAttachmentsChange = func() {
				if !armed || taken {
					return
				}
				taken = true
				if action == "checkout" {
					if !s.CheckoutBlock(other.ID) {
						t.Fatal("observer could not switch checkout")
					}
				} else {
					s.ReplaceDraft(want)
				}
				files.Replace([]dropzone.Item{{ID: "second", Name: "new.txt"}})
			}
			f.remount()
			click(t, f.Harness, "Message composer")
			f.Key(ui.Cmd, ui.KeyA)
			armed = true
			key := func() { f.Key(ui.Cmd, ui.KeyEnter) }
			if action == "switch" {
				key = func() { f.Key(ui.Alt, ui.KeyDown) }
			}
			f.batch(func() { f.Type("replacement") }, key)
			n, ok := f.AccessNamed("Message composer")
			items := files.Summaries()
			if !taken || len(sent) != 0 || s.DraftSlotIndex() != 0 || s.Text != want || !ok || n.Value != want ||
				len(items) != 1 || items[0].Name != "new.txt" {
				t.Fatalf("taken=%v, sent=%v, slot=%d, draft=%q, editor=%q, files=%v", taken, sent, s.DraftSlotIndex(), s.Text, n.Value, items)
			}
			if action == "checkout" && s.CheckedOutBlockID() != other.ID {
				t.Fatalf("observer checkout %q was committed", other.ID)
			}
		})
	}
}

func TestDirectEditBeforeDraftSnapshot(t *testing.T) {
	for _, action := range []string{"select slot", "start checkout", "commit checkout"} {
		t.Run(action, func(t *testing.T) {
			f := newCompletionInputTest(t)
			s := &f.state
			block := s.EnqueueBlock("queued", nil, nil)
			var files *dropzone.State
			if action == "commit checkout" {
				files = mountAttachmentFiles(t, f)
				if !s.CheckoutBlock(block.ID) {
					t.Fatal("checkout failed")
				}
				populateFileAndPaste(t, f, files)
			} else {
				files = insertFileAndPaste(t, f)
			}
			f.remount()
			s.Text = "replacement"
			switch action {
			case "select slot":
				if !s.SelectDraftSlot(1) || !s.SelectDraftSlot(0) {
					t.Fatal("slot switch failed")
				}
			case "start checkout":
				if !s.CheckoutBlock(block.ID) || !s.CancelCheckout() {
					t.Fatal("checkout or cancel failed")
				}
			case "commit checkout":
				if !s.CommitCheckout() || !s.CheckoutBlock(block.ID) {
					t.Fatal("commit or checkout failed")
				}
			}
			if s.Text != "replacement" || len(s.References())+len(s.PastedSnippets())+files.Len() != 0 {
				t.Fatalf("restored draft %q with removed payload", s.Text)
			}
		})
	}
}

func TestSurvivingAndUnanchoredAttachmentsRemainSendable(t *testing.T) {
	f := newCompletionInputTest(t)
	files := insertFileAndPaste(t, f)
	s := &f.state
	s.InsertAttachmentAnchor("file", "file", "copy", "[Again]", "Again", -1, -1)
	s.AddPastedSnippet("plain card")
	f.remount()
	var sent []composer.SubmitEvent
	f.opts.OnSubmit = func(ev composer.SubmitEvent) { sent = append(sent, ev) }
	// Only the last file occurrence and the card without an anchor survive.
	s.Text = " [Again]"
	f.remount()
	click(t, f.Harness, "Message composer")
	f.Key(ui.Cmd, ui.KeyEnter)
	if files.Len() != 1 || len(sent) != 1 || len(sent[0].References) != 1 || len(sent[0].Attachments) != 1 || len(sent[0].PastedSnippets) != 1 || sent[0].PastedSnippets[0].Text != "plain card" {
		t.Fatalf("submission = %+v", sent)
	}
}

func TestSlotReferenceMetadataOwnership(t *testing.T) {
	s := composer.NewState()
	t.Cleanup(s.Close)
	meta := map[string]string{"slot": "first"}
	ref := composer.Reference{ID: "same", Trigger: composer.TriggerMention, Token: "@x", RuneEnd: 2, Meta: meta}
	s.ReplaceDraftWithReferences("@x", []composer.Reference{ref})
	s.SelectDraftSlot(1)
	meta["slot"] = "second"
	s.ReplaceDraftWithReferences("@x", []composer.Reference{ref})
	meta["slot"] = "external"
	for _, tc := range []struct {
		slot int
		want string
	}{{0, "first"}, {1, "second"}, {0, "first"}} {
		if !s.SelectDraftSlot(tc.slot) {
			t.Fatal("could not switch slots")
		}
		got := s.References()
		if len(got) != 1 || got[0].Meta["slot"] != tc.want {
			t.Fatalf("slot %d references %+v", tc.slot, got)
		}
		got[0].Meta["slot"] = "modified snapshot"
	}
}

func TestRestoredAnchorReplacesDifferentIDAtSameReferenceCount(t *testing.T) {
	for _, otherRefs := range []int{0, 24} {
		t.Run(fmt.Sprint(otherRefs), func(t *testing.T) {
			f := newCompletionInputTest(t)
			s := &f.state
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files}
			prefix := strings.Repeat("@x ", otherRefs)
			initial := prefix + "[A]"
			refs := make([]composer.Reference, 0, otherRefs+1)
			for i := range otherRefs {
				refs = append(refs, composer.Reference{ID: fmt.Sprint(i), Trigger: composer.TriggerMention,
					Token: "@x", RuneStart: 3 * i, RuneEnd: 3*i + 2})
			}
			refs = append(refs, composer.Reference{ID: "a", Trigger: composer.TriggerAttachment,
				Category: "file", Token: "[A]", RuneStart: len(prefix), RuneEnd: len(initial)})
			s.ReplaceDraftWithReferences(initial, refs)
			f.remount()
			s.Text = prefix
			f.publish()
			// Reattach A, then bind the same position to B. Restoring the original
			// text will recover A's archived reference while dropping B's backing.
			files.Replace([]dropzone.Item{{ID: "a", Name: "a.txt"}, {ID: "b", Name: "b.txt"}})
			s.InsertAttachmentAnchor("a", "file", "a.txt", "[A]", "A", -1, -1)
			s.InsertAttachmentAnchor("b", "file", "b.txt", "[B]", "B", len(prefix), len(s.Text))
			if got := s.References(); len(got) != len(refs) || got[len(got)-1].ID != "b" {
				t.Fatalf("before restoration: %+v", got)
			}
			s.Text = initial
			f.publish()
			got := s.References()
			items := files.Summaries()
			if len(got) != len(refs) || got[len(got)-1].ID != "a" || len(items) != 1 || items[0].ID != "a" {
				t.Fatalf("restored references %+v, files %+v", got, items)
			}
		})
	}
}

func TestPruneObserverProjectsReplacementBeforeNextSubmitKey(t *testing.T) {
	f := newCompletionInputTest(t)
	f.opts.Attachments.Enabled = prop.True
	sn := f.state.AddPastedSnippet("removed paste")
	f.state.InsertAttachmentAnchor(sn.ID, "paste", "old", "[Paste]", "Paste", -1, -1)
	calls := 0
	f.opts.Attachments.OnAttachmentsChange = func() {
		calls++
		f.state.ReplaceDraft("host replacement")
	}
	var sent []string
	f.opts.OnSubmit = func(e composer.SubmitEvent) { sent = append(sent, e.Text) }
	f.remount()
	click(t, f.Harness, "Message composer")
	f.Key(ui.Cmd, ui.KeyA)
	submit := func() { f.Key(ui.Cmd, ui.KeyEnter) }
	f.batch(func() { f.Type("typed replacement") }, submit, submit)
	if calls != 1 || !slices.Equal(sent, []string{"host replacement"}) {
		t.Fatalf("prune callbacks %d, submitted %q", calls, sent)
	}
}

func TestSubmitDisabledDuringPrune(t *testing.T) {
	f := newCompletionInputTest(t)
	disabled := ui.NewSignal(false)
	f.opts.SubmitDisabled = disabled.Get
	f.opts.Attachments.Enabled = prop.True
	sn := f.state.AddPastedSnippet("payload")
	f.state.InsertAttachmentAnchor(sn.ID, "paste", "", "[P]", "", 0, 0)
	f.opts.Attachments.OnAttachmentsChange = func() { disabled.Set(true) }
	f.onSubmit = func(composer.SubmitEvent) { t.Error("submitted after validation disabled send") }
	f.remount()
	click(t, f.Harness, "Message composer")
	f.batch(func() { f.state.Text = "changed" }, func() { f.Key(ui.Cmd, ui.KeyEnter) })
	if !disabled.Peek() {
		t.Fatal("missing attachment callback")
	}
}
