package input_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
)

func TestQueryEditorRejectsAndResumes(t *testing.T) {
	for _, kind := range []string{"typing", "composition", "rewrite"} {
		t.Run(kind, func(t *testing.T) {
			value := ui.NewSignal("base")
			var edits []string
			h := testkit.New(t, func() {
				_, ed := input.QueryEditor(value, input.QueryOptions{
					OnEdit: func(text string) {
						edits = append(edits, text)
						if text == "base!" {
							value.Set("base")
						}
					},
				})
				input.StyleInput(ed).Label("Query")
				ed.OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyUp {
						return false
					}
					k.SetText("base!")
					return true
				})
			}, testkit.WithSize(320, 100))
			h.MustFocus("Query")
			h.Key(0, ui.KeyEnd)
			switch kind {
			case "typing":
				h.Type("!")
			case "composition":
				h.Compose("!", 1)
				h.Type("!")
			case "rewrite":
				h.Key(0, ui.KeyUp)
			}
			check := func(want string, changes ...string) {
				t.Helper()
				field := h.MustAccessByRole(ui.RoleTextField, "Query")
				if !field.Focused || field.Value != want || value.Peek() != want || !slices.Equal(edits, changes) {
					t.Fatalf("focused=%t editor=%q signal=%q edits=%q, want %q and %q", field.Focused, field.Value, value.Peek(), edits, want, changes)
				}
			}
			check("base", "base!")
			h.Type("?")
			check("base?", "base!", "base?")
			h.Command("undo")
			check("base", "base!", "base?", "base")
		})
	}
}

func TestQueryEditorEqualOwnerReplacement(t *testing.T) {
	a, b := ui.NewSignal(""), ui.NewSignal("初稿")
	active := ui.NewSignal(a)
	readOnly := ui.NewSignal(false)
	show := ui.NewSignal(true)
	var ed *ui.TextInputElement
	h := testkit.New(t, func() {
		ui.Show(show, func() {
			_, ed = input.QueryEditor(nil, input.QueryOptions{ValueFunc: active.Get})
			input.StyleInput(ed).ReadOnly(readOnly).Label("Query")
		})
	}, testkit.WithSize(320, 100))
	h.MustFocus("Query")
	h.Type("初稿")
	ed.SetTextSelection(1, 1)
	h.Compose("ni", 2)
	if !ed.Composing() || a.Peek() != b.Peek() {
		t.Fatal("expected matching drafts and an active composition before the swap")
	}
	active.Set(b)
	if start, end := ed.TextSelection(); start != 2 || end != 2 || ed.Focused() || ed.Composing() {
		t.Fatalf("selection=(%d,%d) focused=%t composing=%t", start, end, ed.Focused(), ed.Composing())
	}
	ed.Focus()
	h.Command("undo")
	if b.Peek() != "初稿" || a.Peek() != "初稿" {
		t.Fatal("history crossed query owners")
	}
	readOnly.Set(true)
	h.Type("!")
	if b.Peek() != "初稿" || h.Timers() != 0 {
		t.Fatal("read-only binding was lost")
	}
	active.Set(a)
	ed.Focus()
	h.Type("!")
	if a.Peek() != "初稿" || h.Timers() != 0 {
		t.Fatal("source replacement made a read-only editor writable")
	}
	readOnly.Set(false)
	h.Type("!")
	if a.Peek() != "初稿!" || b.Peek() != "初稿" || h.Timers() != 1 {
		t.Fatalf("after re-enabling: first=%q second=%q", a.Peek(), b.Peek())
	}
	active.Set(b)
	show.Set(false)
	if ed.Valid() || h.Timers() != 0 {
		t.Fatalf("editor valid=%t timers after removal=%d", ed.Valid(), h.Timers())
	}
}

func TestQueryEditorRetainsReadOnlyFromBlur(t *testing.T) {
	active := ui.NewSignal(ui.NewSignal("base"))
	next := ui.NewSignal("next")
	var ed *ui.TextInputElement
	h := testkit.New(t, func() {
		_, ed = input.QueryEditor(nil, input.QueryOptions{ValueFunc: active.Get})
		input.StyleInput(ed).Label("Query").OnFocus(func(on bool) {
			if !on {
				ed.ReadOnly(true)
			}
		})
	}, testkit.WithSize(320, 100))
	h.MustFocus("Query")
	active.Set(next)
	if ed.Focused() || h.Timers() != 0 {
		t.Fatalf("focused=%t timers=%d", ed.Focused(), h.Timers())
	}
	ed.Focus()
	h.Type("!")
	if !ed.Focused() || next.Peek() != "next" || h.Timers() != 0 {
		t.Fatal("the editor lost the read-only state set by its focus handler")
	}
}
