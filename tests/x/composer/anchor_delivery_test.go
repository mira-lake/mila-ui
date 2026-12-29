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
