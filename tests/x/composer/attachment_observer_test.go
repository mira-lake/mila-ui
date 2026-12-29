package composer_test

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestAttachmentEditFocus(t *testing.T) {
	for _, mode := range []string{"overlay", "outside", "flush", "hide", "chip", "restore"} {
		t.Run(mode, func(t *testing.T) { checkAttachmentFocus(t, mode) })
	}
}

func checkAttachmentFocus(t *testing.T, mode string) {
	f := newCompletionInputTest(t)
	insertFileAndPaste(t, f)
	modal, enabled := ui.NewSignal(false), ui.NewSignal(true)
	out := ui.NewSignal("")
	var target ui.Element
	f.opts.Attachments.Enabled = enabled.Get
	f.opts.Footer = func() {
		if mode == "outside" {
			target = ui.TextInput(out).Element
		}
		ui.Show(modal.Get, func() { ui.Overlay(func() { target = ui.TextInput(out).Element }) })
	}
	f.opts.Attachments.OnAttachmentsChange = func() {
		if mode == "hide" {
			enabled.Set(false)
		}
		if mode == "overlay" {
			modal.Set(true)
		}
		ui.Flush()
		if mode == "outside" || mode == "overlay" {
			target.Focus()
		}
	}
	f.remount()
	f.MustFocus("Message composer")
	if mode == "chip" {
		click(t, f.Harness, "Remove notes.txt")
	} else {
		click(t, f.Harness, "Preview pasted text (1 lines)")
		if mode == "outside" || mode == "restore" {
			click(t, f.Harness, "Restore to editor")
		} else {
			click(t, f.Harness, "Remove")
		}
	}
	f.Frame()
	f.Type("Z")
	if mode == "overlay" || mode == "outside" {
		if out.Peek() != "Z" {
			t.Fatalf("host %q, draft %q", out.Peek(), f.state.Text)
		}
	} else if !strings.Contains(f.state.Text, "Z") {
		t.Fatalf("focus lost, draft %q", f.state.Text)
	}
}

func TestAttachmentReplacementObserver(t *testing.T) {
	for _, mode := range []string{"paste", "queue", "tree", "tree overlay"} {
		t.Run(mode, func(t *testing.T) { checkReplacementObserver(t, mode) })
	}
}

func checkReplacementObserver(t *testing.T, mode string) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	sn := st.AddPastedSnippet("original")
	st.InsertAttachmentAnchor(sn.ID, "paste", "original", "[Paste]", "", 0, 0)
	tree := filetree.State{Nodes: []*filetree.FileNode{{ID: "file", Name: "main.go", Path: "main.go"}}}
	gen := ui.NewSignal(0)
	overlay := ui.NewSignal(false)
	input := ui.NewSignal("")
	var target ui.Element
	var calls []string
	h := testkit.NewToolbar(t, 720, 360, false, func() {
		ui.Show(overlay.Get, func() { ui.Overlay(func() { target = ui.TextInput(input).Element }) })
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(200)).Children(func() {
				filetree.FileTree(&tree, filetree.Options{Height: 180, ReadOnly: prop.True, AllowExternalDrag: prop.True})
			})
			ui.Column().Style(s.Grow(1)).Children(func() {
				ui.DynamicOn(gen.Get, func(i int) {
					composer.Composer(st, composer.Options{
						Attachments: composer.AttachmentOptions{Enabled: prop.True, InlineAnchors: prop.True, OnAttachmentsChange: func() {
							calls = append(calls, "attachments")
							if mode == "tree overlay" {
								overlay.Set(true)
								ui.Flush()
								target.Focus()
							} else if len(st.PastedSnippets()) <= 1 {
								gen.Set(1)
								ui.Flush()
							}
						}},
						OnTextChange: func(text string) { calls = append(calls, []string{"old:", "new:"}[i]+text) },
					})
				})
			})
		})
	})
	click(t, h, "Message composer")
	h.Key(ui.Cmd, ui.KeyA)
	switch mode {
	case "tree", "tree overlay":
		dragFileRow(h, h.MustFind("main.go"), h.MustFind("Message composer"))
	case "queue":
		next := st.AddPastedSnippet("second")
		st.QueueAttachmentAnchor(next.ID, "paste", "second")
	case "paste":
		h.SetClipboard(strings.Repeat("log\n", 12))
		h.Key(ui.Cmd, ui.KeyV)
	}
	h.Frame()
	h.Frame()
	if mode == "tree overlay" {
		h.Type("Z")
		if input.Peek() != "Z" || !slices.Equal(calls, []string{"attachments", "old:" + st.Text}) {
			t.Fatalf("input=%q text=%q calls=%v", input.Peek(), st.Text, calls)
		}
		return
	}
	want := []string{"attachments", "new:" + st.Text}
	if mode == "paste" {
		want = append([]string{"attachments"}, want...)
	}
	if st.Text == "[Paste]" || !slices.Equal(calls, want) {
		t.Fatalf("calls=%q text=%q", calls, st.Text)
	}
}

func TestRemoveUnlabeledAttachmentReturnsFocus(t *testing.T) {
	for _, op := range []string{"file", "paste", "preview", "card"} {
		t.Run(op, func(t *testing.T) {
			f, files := draftWithSelectedFile(t)
			f.opts.Attachments.InlineAnchors = prop.False
			if op != "file" {
				files.Clear()
				if op == "card" {
					f.state.AddDraftAttachment(composer.QueuedAttachment{ID: "card", Name: "x.txt", Kind: "file"})
				} else {
					f.state.AddPastedSnippet("body")
				}
			}
			f.remount()
			f.MustFocus("Message composer")
			switch op {
			case "preview":
				click(t, f.Harness, "Preview pasted text (1 lines)")
				click(t, f.Harness, "Remove")
			case "paste":
				click(t, f.Harness, "Remove pasted text (1 lines)")
			default:
				click(t, f.Harness, "Remove x.txt")
			}
			f.Frame()
			f.Type("Z")
			if !f.Focused("Message composer") || f.state.Text != "helloZ" || files.Len()+len(f.state.PastedSnippets())+len(f.state.DraftAttachments()) != 0 {
				t.Fatalf("focused=%t text=%q", f.Focused("Message composer"), f.state.Text)
			}
		})
	}
}

func TestAtomicDeleteFindsNewObserver(t *testing.T) {
	f := newCompletionInputTest(t)
	mountAttachmentFiles(t, f)
	sn := f.state.AddPastedSnippet("body")
	f.state.InsertAttachmentAnchor(sn.ID, "paste", "body", "[Paste]", "", -1, -1)
	var calls []string
	f.opts.Attachments.OnAttachmentsChange = func() {
		calls = append(calls, "attachments")
		f.opts.OnTextChange = func(text string) { calls = append(calls, "new:"+text) }
		f.structID.Set(f.structID.Peek() + 1)
		ui.Flush()
	}
	f.remount()
	f.MustFocus("Message composer")
	f.Key(ui.Cmd, ui.KeyEnd)
	f.Key(0, ui.KeyBackspace)
	f.Key(0, ui.KeyBackspace)
	f.Frame()
	if f.state.Text != "" || !slices.Equal(calls, []string{"attachments", "new:"}) {
		t.Fatalf("text=%q calls=%q", f.state.Text, calls)
	}
}
