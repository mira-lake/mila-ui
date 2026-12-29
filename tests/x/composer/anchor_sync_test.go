package composer_test

import (
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestExternalEditAroundPaste(t *testing.T) {
	for _, next := range []string{"A [P] B", "longer [P] 終"} {
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		st := &f.state
		st.ReplaceDraft("a  b")
		sn := st.AddPastedSnippet("important")
		st.InsertAttachmentAnchor(sn.ID, "paste", "", "[P]", "", 2, 2)
		f.remount()
		st.Text = next
		st.Refresh()
		f.Frame()
		if len(st.PastedSnippets()) != 1 || len(st.References()) != 1 {
			t.Errorf("lost paste in %q", st.Text)
		}
	}
}

func TestInsertOverPaste(t *testing.T) {
	st := composer.NewState()
	defer st.Close()
	old := st.AddPastedSnippet("old")
	st.InsertAttachmentAnchor(old.ID, "paste", "", "[P]", "", 0, 0)
	next := st.AddPastedSnippet("new")
	st.InsertAttachmentAnchor(next.ID, "paste", "", "[N]", "", 0, 3)
	if got := st.PastedSnippets(); len(got) != 1 || got[0].ID != next.ID {
		t.Fatalf("remaining snippets %v", got)
	}
}

func TestDisabledInlineFileSubmission(t *testing.T) {
	f := newCompletionInputTest(t)
	enabled := ui.NewSignal(true)
	files := dropzone.NewState()
	defer files.Close()
	f.opts.Attachments = composer.AttachmentOptions{Files: files, Enabled: enabled.Get, InlineAnchors: prop.True}
	var sent []composer.SubmitEvent
	f.onSubmit = func(ev composer.SubmitEvent) { sent = append(sent, ev) }
	f.remount()
	click(t, f.Harness, "Message composer")
	files.Replace([]dropzone.Item{{ID: "x", Name: "x.txt"}})
	f.Frame()
	f.state.InsertAttachmentAnchor("x", "file", "", "[X]", "", 0, 0)
	f.Frame()
	enabled.Set(false)
	f.Frame()
	if !f.MustAccessByRole(ui.RoleButton, "Send").Disabled {
		t.Error("send enabled with a hidden inline file")
	}
	f.Key(ui.Cmd, ui.KeyEnter)
	if len(sent) != 0 {
		t.Error("sent an anchor without its file")
		sent = nil
	}
	enabled.Set(true)
	f.Frame()
	f.Key(ui.Cmd, ui.KeyEnter)
	if len(sent) != 1 || len(sent[0].Attachments) != 1 || len(sent[0].References) != 1 {
		t.Fatal("file not restored")
	}
	enabled.Set(false)
	f.Frame()
	f.Key(ui.Cmd, ui.KeyA)
	f.Type("text only")
	f.Frame()
	if files.Len() != 0 || f.MustAccessByRole(ui.RoleButton, "Send").Disabled {
		t.Errorf("removed anchor left %d files or blocked send", files.Len())
	}
	f.Key(ui.Cmd, ui.KeyEnter)
	if len(sent) != 2 || sent[1].Text != "text only" {
		t.Fatal("could not send after removing anchor")
	}
}

func TestCloseDuringSourceChange(t *testing.T) {
	f := newCompletionInputTest(t)
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "x.txt"}})
	defer files.Close()
	f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files, InlineAnchors: prop.True}
	f.state.InsertAttachmentAnchor("x", "file", "", "[X]", "", 0, 0)
	f.remount()
	other := dropzone.NewState()
	defer other.Close()
	f.opts.Attachments.Files = other
	closed := false
	f.opts.OnTextChange = func(string) { closed = true; f.state.Close() }
	f.remount()
	if !closed {
		t.Fatal("missing change notification")
	}
}

func TestDisabledPastedImage(t *testing.T) {
	f := newCompletionInputTest(t)
	enabled := ui.NewSignal(true)
	f.opts.Attachments = composer.AttachmentOptions{Enabled: enabled.Get, InlineAnchors: prop.True}
	var sent []composer.SubmitEvent
	f.onSubmit = func(ev composer.SubmitEvent) { sent = append(sent, ev); f.state.ClearDraft() }
	f.remount()
	click(t, f.Harness, "Message composer")
	f.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, tinyTestPNG(t)))))
	f.Key(ui.Cmd, ui.KeyV)
	f.state.FlushAttachments()
	f.Frame()
	f.Frame()
	if len(f.state.References()) != 1 {
		t.Fatal("missing image anchor")
	}
	enabled.Set(false)
	f.Frame()
	if !f.MustAccessByRole(ui.RoleButton, "Send").Disabled {
		t.Error("send enabled")
	}
	f.Key(ui.Cmd, ui.KeyEnter)
	if len(sent) != 0 || len(f.state.References()) != 1 {
		t.Fatal("lost draft with hidden image")
	}
	enabled.Set(true)
	f.Frame()
	f.Key(ui.Cmd, ui.KeyEnter)
	if len(sent) != 1 || len(sent[0].Attachments) != 1 || !sent[0].Attachments[0].HasData {
		t.Fatal("missing submitted image data")
	}
}

func TestHiddenFileChangeNotification(t *testing.T) {
	for _, paste := range []bool{false, true} {
		f := newCompletionInputTest(t)
		files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "x.txt"}})
		t.Cleanup(files.Close)
		enabled := ui.NewSignal(true)
		changes := 0
		f.opts.Attachments = composer.AttachmentOptions{Files: files, Enabled: enabled.Get, InlineAnchors: prop.True, OnAttachmentsChange: func() { changes++ }}
		f.state.InsertAttachmentAnchor("x", "file", "", "[X]", "", 0, 0)
		if paste {
			sn := f.state.AddPastedSnippet("payload")
			f.state.InsertAttachmentAnchor(sn.ID, "paste", "", "[P]", "", -1, -1)
		}
		f.remount()
		enabled.Set(false)
		f.Frame()
		changes = 0
		click(t, f.Harness, "Message composer")
		f.Key(ui.Cmd, ui.KeyA)
		f.Type("body")
		f.Frame()
		if changes != 1 || files.Len() != 0 || len(f.state.PastedSnippets()) != 0 {
			t.Errorf("paste=%v: changes=%d, files=%d, snippets=%d", paste, changes, files.Len(), len(f.state.PastedSnippets()))
		}
	}
}

func TestHiddenFileSourceChanges(t *testing.T) {
	for _, mode := range []string{"remove", "clear", "omit", "batch"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "x.txt"}})
			defer files.Close()
			enabled := ui.NewSignal(true)
			f.opts.Attachments = composer.AttachmentOptions{Files: files, Enabled: enabled.Get, InlineAnchors: prop.True}
			f.state.ReplaceDraft("body")
			f.state.InsertAttachmentAnchor("x", "file", "", "[X]", "", 0, 0)
			var sent []composer.SubmitEvent
			f.onSubmit = func(ev composer.SubmitEvent) { sent = append(sent, ev) }
			f.remount()
			click(t, f.Harness, "Message composer")
			if mode == "batch" {
				f.batch(func() { enabled.Set(false); files.Clear() }, func() { f.Key(ui.Cmd, ui.KeyEnter) })
			} else {
				enabled.Set(false)
				f.Frame()
				switch mode {
				case "remove":
					files.Remove("x")
				case "clear":
					files.Clear()
				case "omit":
					f.opts.Attachments.Files = nil
					f.remount()
					click(t, f.Harness, "Message composer")
				}
				f.Frame()
				if mode != "omit" && f.MustAccessByRole(ui.RoleButton, "Send").Disabled {
					t.Error("send still disabled after file removal")
				}
				f.Key(ui.Cmd, ui.KeyEnter)
			}
			if mode == "omit" {
				if len(sent) != 0 || !files.HasItem("x") {
					t.Fatal("sent or lost temporarily unbound file")
				}
			} else if len(sent) != 1 || sent[0].Text != "body" || len(sent[0].References) != 0 {
				t.Fatalf("submission %+v", sent)
			}
		})
	}
}

func TestCloseDuringAnchorReconciliation(t *testing.T) {
	f := newCompletionInputTest(t)
	st := &f.state
	sn := st.AddPastedSnippet("payload")
	st.InsertAttachmentAnchor(sn.ID, "paste", "", "[P]", "", 0, 0)
	st.Text = "body"
	f.opts.DraftBox.Slots = 7
	f.opts.Attachments.Enabled = prop.True
	var closedSlots int
	f.opts.Attachments.OnAttachmentsChange = func() { st.Close(); closedSlots = len(st.DraftSlotSummaries(0)) }
	f.remount()
	if closedSlots == 0 || len(st.DraftSlotSummaries(0)) != closedSlots {
		t.Fatalf("slot count at close %d, after frame %d", closedSlots, len(st.DraftSlotSummaries(0)))
	}
}

func TestFileRemovalDisablesAttachments(t *testing.T) {
	f := newCompletionInputTest(t)
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "x.txt"}})
	t.Cleanup(files.Close)
	enabled := ui.NewSignal(true)
	changes := 0
	f.opts.Attachments = composer.AttachmentOptions{
		Files: files, Enabled: enabled.Get, InlineAnchors: prop.True,
		OnAttachmentsChange: func() { changes++; enabled.Set(false) },
	}
	f.state.InsertAttachmentAnchor("x", "file", "", "[X]", "", 0, 0)
	f.remount()
	click(t, f.Harness, "Message composer")
	f.Key(ui.Cmd, ui.KeyA)
	f.Type("body")
	f.Frame()
	if changes != 1 {
		t.Fatalf("got %d notifications for one change", changes)
	}
}
