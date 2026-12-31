package composer_test

import (
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestAnchorDeliveryOwnership(t *testing.T) {
	for _, mode := range []string{"source", "selection", "prefix", "overlap"} {
		t.Run(mode, func(t *testing.T) {
			files, other := dropzone.NewState(), dropzone.NewState()
			t.Cleanup(files.Close)
			t.Cleanup(other.Close)
			other.AddCandidates([]dropzone.Candidate{{Name: "other.txt", Size: 1}})
			f := newCompletionInputTest(t)
			f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files, InlineAnchors: prop.True}
			f.remount()
			click(t, f.Harness, "Message composer")
			f.Type("abcdef")
			if mode == "prefix" || mode == "overlap" {
				f.editor.SetTextSelection(1, 3)
			} else {
				f.editor.SetTextSelection(1, 1)
			}
			f.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, tinyTestPNG(t)))))
			f.batch(func() { f.Key(ui.Cmd, ui.KeyV) }, func() {
				switch mode {
				case "prefix":
					f.editor.SetTextSelection(0, 0)
					f.Type("一")
				case "overlap":
					f.Type("Z")
					f.editor.SetTextSelection(2, 4)
				case "selection":
					f.editor.SetTextSelection(6, 6)
					f.Type("Z")
					f.editor.SetTextSelection(3, 5)
				}
				files.FlushAsync()
				if mode == "source" {
					f.opts.Attachments.Files = other
					f.structID.Set(f.structID.Peek() + 1)
				}
			})
			f.Frame()
			f.Frame()
			if files.Len() != 1 {
				t.Fatal("missing delivery")
			}
			if mode == "source" {
				if f.state.Text != "abcdef" || len(f.state.References()) != 0 {
					t.Fatalf("foreign anchor %q", f.state.Text)
				}
				return
			}
			refs := f.state.References()
			if len(refs) != 1 {
				t.Fatalf("expected one anchor in %q", f.state.Text)
			}
			token := refs[0].Token
			want := "a" + token + "bcdefZ"
			switch mode {
			case "prefix":
				want = "一a" + token + "def"
			case "overlap":
				want = "aZde" + token + "f"
			}
			if f.state.Text != want {
				t.Fatalf("late placement %q, want %q", f.state.Text, want)
			}
		})
	}
}

func TestAnchorRemoveActivation(t *testing.T) {
	for _, mode := range []string{"readonly", "replace", "refresh"} {
		t.Run(mode, func(t *testing.T) {
			files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "x.txt"}})
			t.Cleanup(files.Close)
			f := newCompletionInputTest(t)
			st := &f.state
			ro := ui.NewSignal(false)
			edits := 0
			opts := composer.Options{ReadOnly: ro.Get, Attachments: composer.AttachmentOptions{Files: files}, OnTextChange: func(string) { edits++ }}
			if mode == "refresh" {
				st.InsertAttachmentAnchor("x", "file", "", "[x]", "", 0, 0)
				opts.Attachments.Dropzone.OnRemove = func(dropzone.Item) { files.Replace(nil) }
			}
			opts.Attachments.Enabled, opts.Attachments.InlineAnchors = prop.True, prop.True
			f.opts = opts
			f.remount()
			f.MustFocus("Remove x.txt")
			f.batch(func() {
				switch mode {
				case "replace":
					files.Replace([]dropzone.Item{{ID: "x", Name: "new.txt"}})
				case "readonly":
					ro.Set(true)
				}
			}, func() { f.Key(0, ui.KeyEnter) })
			if mode == "refresh" {
				if st.Text != "" || edits != 1 {
					t.Fatalf("draft %q edits %d", st.Text, edits)
				}
			} else if !files.HasItem("x") {
				t.Fatal("stale activation removed file")
			}
		})
	}
}

func TestAnchorDeliveryAfterReplacement(t *testing.T) {
	for _, tc := range []struct {
		name, old, next  string
		lo, hi, from, to int
	}{
		{"first", "foo bar foo", "foo", 0, 3, 0, 8},
		{"last", "foo bar foo", "foo", 8, 11, 3, 11},
		{"lines", "item1\nitem2\nitem1\nitem2", "item1\nitem2", 12, 17, 11, 23},
		{"duplicate", "foo", "foo foo", 0, 3, 0, 0},
		{"replace", "hello", "brand new", 0, 0, 0, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			f := newCompletionInputTest(t)
			f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files, InlineAnchors: prop.True}
			f.remount()
			click(t, f.Harness, "Message composer")
			f.Type(tc.old)
			f.editor.SetTextSelection(tc.lo, tc.hi)
			f.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, tinyTestPNG(t)))))
			f.batch(func() { f.Key(ui.Cmd, ui.KeyV) }, func() {
				f.editor.SetTextSelection(tc.from, tc.to)
				if tc.name == "duplicate" {
					f.Type("foo ")
				} else if tc.name == "replace" {
					f.Type(tc.next)
				} else {
					f.Key(0, ui.KeyBackspace)
				}
				if f.state.Text != tc.next {
					t.Fatalf("before delivery: %q", f.state.Text)
				}
				f.editor.SetTextSelection(1, len(tc.next))
				files.FlushAsync()
			})
			f.Frame()
			f.Frame()
			refs := f.state.References()
			if len(refs) != 1 || f.state.Text != tc.next+refs[0].Token {
				t.Fatalf("delivery changed surviving text: %q", f.state.Text)
			}
		})
	}
}

func TestSubmitDuringImagePlacement(t *testing.T) {
	f := newCompletionInputTest(t)
	files := mountAttachmentFiles(t, f)
	var sent []composer.SubmitEvent
	f.onSubmit = func(ev composer.SubmitEvent) { sent = append(sent, ev) }
	click(t, f.Harness, "Message composer")
	f.Type("check")
	f.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, tinyTestPNG(t)))))
	f.batch(func() { f.Key(ui.Cmd, ui.KeyV) }, func() {
		files.FlushAsync()
		f.Key(ui.Cmd, ui.KeyEnter)
	})
	if len(sent) != 0 {
		t.Fatalf("submitted during placement: %q, %d files, %d references", sent[0].Text, len(sent[0].Attachments), len(sent[0].References))
	}
	f.Frame()
	f.Frame()
	f.Key(ui.Cmd, ui.KeyEnter)
	if len(sent) != 1 || len(sent[0].Attachments) != 1 || len(sent[0].References) != 1 || sent[0].References[0].ID != sent[0].Attachments[0].ID {
		t.Fatalf("submission after placement: %+v", sent)
	}
}

func TestCheckoutDuringImagePlacement(t *testing.T) {
	for _, action := range []string{"keyboard", "commit", "switch turn", "next message"} {
		t.Run(action, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.opts.Orchestration.Enabled = true
			files := mountAttachmentFiles(t, f)
			st := &f.state
			a := st.EnqueueBlock("first", nil, nil)
			b := st.EnqueueBlock("second", nil, nil)
			other := st.EnqueueBlock("other", nil, nil)
			if !st.MergeBlocks(b.ID, a.ID) || !st.CheckoutBlock(a.ID) {
				t.Fatal("cannot open merged turn")
			}
			f.Frame()
			f.MustFocus("Message composer")
			f.Key(ui.Cmd, ui.KeyEnd)
			next := f.MustAccessByRole(ui.RoleButton, "Next message").Bounds.Center()
			f.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, tinyTestPNG(t)))))
			f.batch(func() { f.Key(ui.Cmd, ui.KeyV) }, func() {
				files.FlushAsync()
				switch action {
				case "keyboard":
					f.Key(ui.Cmd, ui.KeyEnter)
				case "commit":
					st.CommitCheckout()
				case "switch turn":
					st.CheckoutBlock(other.ID)
				case "next message":
					f.ClickAt(next)
				}
			})
			if st.CheckedOutBlockID() != a.ID || st.Text == "second" {
				t.Fatalf("%s left first message during placement: %q", action, st.Text)
			}
			f.Frame()
			f.Frame()
			if action == "next message" {
				click(t, f.Harness, "Next message")
				if st.Text != "second" {
					t.Fatal("cannot switch after placement")
				}
			}
			if !st.CommitCheckout() {
				t.Fatal("cannot save after placement")
			}
			msg := st.OrchestrationBlocks()[0].Messages[0]
			if len(msg.Attachments) != 1 || len(msg.References) != 1 || msg.References[0].ID != msg.Attachments[0].ID {
				t.Fatalf("saved %q with %d files and %d references", msg.Text, len(msg.Attachments), len(msg.References))
			}
		})
	}
}
