package composer_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestUndoDraftBoundary(t *testing.T) {
	f := newCompletionInputTest(t)
	f.opts.Attachments.Enabled = prop.True
	f.opts.Attachments.InlineAnchors = prop.True

	var edits []string
	f.opts.OnTextChange = func(v string) {
		edits = append(edits, v)
	}

	f.state.ReplaceDraft("earlier")
	f.remount()
	f.MustFocus("Message composer")

	f.batch(func() {
		f.state.ReplaceDraft("public")
		sn := f.state.AddPastedSnippet("log")
		f.state.InsertAttachmentAnchor(
			sn.ID, "paste", "log", "[Log]", "", -1, -1,
		)
	})

	if f.state.Text != "public[Log]" {
		t.Fatal(f.state.Text)
	}

	edits = nil
	f.Key(ui.Cmd, ui.KeyZ)
	f.Frame()

	for _, v := range append(edits, f.state.Text) {
		if v != "public" {
			t.Fatalf("draft=%q changes=%q", f.state.Text, edits)
		}
	}
}

func TestVisualSelectionAcrossMounts(t *testing.T) {
	for _, mode := range []string{"slot", "remount"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.state.ReplaceDraft("abc אבג def")
			f.Frame()
			f.MustFocus("Message composer")

			f.editor.SetTextSelection(6, 6)
			for range 3 {
				f.Key(ui.Shift, ui.KeyRight)
			}

			f.Key(ui.Cmd, ui.KeyC)
			if f.Clipboard() != "אב " {
				t.Fatalf("copy=%q", f.Clipboard())
			}

			if mode == "slot" {
				if !f.state.SelectDraftSlot(1) {
					t.Fatal("leave")
				}
				f.Frame()

				if !f.state.SelectDraftSlot(0) {
					t.Fatal("return")
				}
				f.Frame()
			} else {
				f.remount()
			}

			f.MustFocus("Message composer")
			f.Type("Z")

			if !strings.Contains(f.state.Text, "ג") ||
				!strings.Contains(f.state.Text, "Z") {
				t.Fatalf("text=%q", f.state.Text)
			}
		})
	}
}

func TestVisualSelectionAcrossCheckout(t *testing.T) {
	s := composer.NewState()
	t.Cleanup(s.Close)
	s.ReplaceDraft("abc אבג def")

	var ed *ui.TextAreaElement
	h := testkit.NewToolbar(t, 720, 440, false, func() {
		composer.Composer(s, composer.Options{
			OnEditor: func(e *ui.TextAreaElement) {
				ed = e
			},
		})
	})

	h.MustFocus("Message composer")
	ed.SetTextSelection(6, 6)
	h.Frame()

	for range 3 {
		h.Key(ui.Shift, ui.KeyRight)
	}

	h.Command("copy")
	start, end := s.TextSelection()
	if h.Clipboard() != "אב " {
		t.Fatalf("before %q range %d..%d", h.Clipboard(), start, end)
	}

	if !s.CheckoutBlock(s.EnqueueBlock("queued", nil, nil).ID) {
		t.Fatal("checkout")
	}
	h.Frame()

	if !s.CancelCheckout() {
		t.Fatal("cancel")
	}
	h.Frame()

	a, z := s.TextSelection()
	h.SetClipboard("")
	h.Command("copy")

	h.Type("Z")
	h.Frame()

	if !strings.Contains(s.Text, "ג") ||
		(a != z && h.Clipboard() != "אב ") {
		t.Errorf("range %d..%d => %d..%d copied=%q text=%q",
			start, end, a, z, h.Clipboard(), s.Text)
	}
}
