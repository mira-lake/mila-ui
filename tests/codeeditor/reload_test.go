package codeeditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
)

func TestCompositionAcrossBufferSwap(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("A")}
	rev := ui.NewSignal(uint64(0))
	var input ui.Element
	h := testkit.New(t, func() {
		input = codeeditor.CodeEditor(&st, codeeditor.Options{Revision: rev.Get})
	})
	input.Focus()
	h.Frame()
	client := h.TextInputState().Client
	client.SetMarkedText(nil, "n", ui.TextInputRange{Start: 1, End: 1})
	h.Frame()
	if !st.Composing() {
		t.Fatal("missing preedit")
	}

	st.Buffer = editor.NewBuffer("fresh")
	rev.Set(1)
	h.Frame()
	client.SetMarkedText(nil, "ni", ui.TextInputRange{Start: 2, End: 2})
	h.Frame()
	if got := st.Buffer.String(); got != "fresh" {
		t.Fatalf("stale composition changed buffer to %q", got)
	}
}

func TestDiscardAfterComposingUnmount(t *testing.T) {
	t.Run("owner", func(t *testing.T) { checkDiscardAfterComposingUnmount(t, false) })
	t.Run("peer", func(t *testing.T) { checkDiscardAfterComposingUnmount(t, true) })
}

func checkDiscardAfterComposingUnmount(t *testing.T, peer bool) {
	t.Helper()
	d := fileTestDocument("full content")
	defer d.Close()
	st := &d.Editor
	if peer {
		st = &editor.State{Buffer: d.Editor.Buffer}
	}
	show := ui.NewSignal(true)
	var e ui.Element
	h := testkit.New(t, func() {
		ui.Show(show, func() {
			e = codeeditor.CodeEditor(st, codeeditor.Options{Revision: d.Revision})
		})
	})

	e.Focus()
	h.Compose("n", 1)
	if !st.Composing() {
		t.Fatal("missing preedit")
	}
	show.Set(false)
	h.Frame()

	if !d.Discard() {
		t.Fatal("discard failed")
	}
	if !peer && st.Composing() {
		t.Error("discard retained the detached editor mark")
	}
	show.Set(true)
	h.Frame()
	e.Focus()
	h.Frame()

	c := h.TextInputState().Client
	if c == nil || !st.Selection().Empty() {
		t.Fatal("unexpected client or selection")
	}
	at := st.Selection().Head
	want := d.Disk.Text[:at] + "x" + d.Disk.Text[at:]
	c.ReplaceText(nil, "x")
	h.Frame()
	if got := d.Editor.Buffer.String(); got != want {
		t.Fatalf("input after discard = %q, want %q", got, want)
	}
}

func TestFileReadCancelsQueuedPeerCompletion(t *testing.T) {
	for i, name := range []string{"owner", "peer", "another peer"} {
		for _, text := range []string{"te", "other file"} {
			t.Run(name+"/"+text, func(t *testing.T) {
				d := fileTestDocument("te")
				defer d.Close()
				states := []*editor.State{&d.Editor, {Buffer: d.Editor.Buffer}, {Buffer: d.Editor.Buffer}}
				var inputs []ui.Element
				var c *ui.Context
				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Children(func() {
						for _, st := range states {
							inputs = append(inputs, codeeditor.CodeEditor(st, codeeditor.Options{Height: 120, Revision: d.Revision}))
						}
					})
				}, testkit.WithSize(900, 720))
				inputs[i].Focus()
				h.Key(0, ui.KeyEnd)
				read, s := d.BeginRead(), d.Disk
				s.Text = text
				c.Post(func() { states[i].ShowCompletions(0, []editor.Completion{{Label: "testOutput"}}) })
				c.Post(func() {
					if !d.ApplyRead(read, s) {
						t.Error("read rejected")
					}
				})
				h.Frame()
				h.Frame()
				h.Key(0, ui.KeyTab)
				if got := d.Editor.Buffer.String(); (got == "testOutput") != (text == "te") {
					t.Fatalf("unexpected completion after reading %q: %q", text, got)
				}
			})
		}
	}
}
