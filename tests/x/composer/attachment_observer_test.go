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
	for _, mode := range []string{"paste", "queue", "tree"} {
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
	var calls []string
	h := testkit.NewToolbar(t, 720, 360, false, func() {
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(200)).Children(func() {
				filetree.FileTree(&tree, filetree.Options{Height: 180, ReadOnly: prop.True, AllowExternalDrag: prop.True})
			})
			ui.Column().Style(s.Grow(1)).Children(func() {
				ui.DynamicOn(gen.Get, func(i int) {
					composer.Composer(st, composer.Options{
						Attachments: composer.AttachmentOptions{Enabled: prop.True, InlineAnchors: prop.True, OnAttachmentsChange: func() {
							calls = append(calls, "attachments")
							if len(st.PastedSnippets()) <= 1 {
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
	case "tree":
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
	want := []string{"attachments", "new:" + st.Text}
	if mode == "paste" {
		want = append([]string{"attachments"}, want...)
	}
	if st.Text == "[Paste]" || !slices.Equal(calls, want) {
		t.Fatalf("calls=%q text=%q", calls, st.Text)
	}
}
