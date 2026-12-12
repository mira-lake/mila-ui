package input_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
)

func TestQueryEditorPublications(t *testing.T) {
	a, b := ui.NewSignal("one"), ui.NewSignal("第二个查询")
	active := ui.NewSignal(a)
	var edits []string
	var swaps int
	var ed *ui.TextInputElement
	h := testkit.New(t, func() {
		_, ed = input.QueryEditor(nil, input.QueryOptions{
			ValueFunc: active.Get,
			OnEdit:    func(text string) { edits = append(edits, text) },
			OnSwap: func(previous, next *ui.Signal[string]) {
				swaps++
				if previous != a || next != b {
					t.Fatal("unexpected query owners")
				}
			},
		})
		input.StyleInput(ed).Label("Query")
		ed.OnTextKey(func(key ui.TextKey) bool {
			if key.Key != ui.KeyUp {
				return false
			}
			key.SetText("history")
			return true
		})
	}, testkit.WithSize(320, 100))
	h.MustFocus("Query")
	a.Set("host")
	h.Key(0, ui.KeyUp)
	if !slices.Equal(edits, []string{"history"}) || a.Peek() != "history" {
		t.Fatalf("query edits=%v value=%q", edits, a.Peek())
	}
	ed.SetTextSelection(0, 2)
	h.Compose("ni", 2)
	// Native preedit removes the selected runes before marking the candidate.
	if !ed.Composing() || a.Peek() != "story" || !slices.Equal(edits, []string{"history", "story"}) {
		t.Fatalf("preedit: text=%q edits=%v", a.Peek(), edits)
	}
	active.Set(b)
	h.Frame()
	start, end := ed.TextSelection()
	if start != 5 || end != 5 || swaps != 1 || ed.Focused() || ed.Composing() || len(edits) != 2 {
		t.Fatalf("swap: selection=(%d,%d) focus=%t composition=%t swaps=%d edits=%v", start, end, ed.Focused(), ed.Composing(), swaps, edits)
	}
	ed.Focus()
	h.Command("undo")
	h.Type("!")
	if a.Peek() != "story" || b.Peek() != "第二个查询!" || !slices.Equal(edits, []string{"history", "story", "第二个查询!"}) {
		t.Fatalf("a=%q b=%q edits=%v", a.Peek(), b.Peek(), edits)
	}
}

func TestQueryEditorRejectsStaleEdits(t *testing.T) {
	for _, mode := range []string{"replace", "rewrite", "return"} {
		t.Run(mode, func(t *testing.T) {
			a, b := ui.NewSignal("one"), ui.NewSignal("two")
			active := ui.NewSignal(a)
			var ed *ui.TextInputElement
			edits := 0
			h := testkit.New(t, func() {
				_, ed = input.QueryEditor(nil, input.QueryOptions{
					ValueFunc: active.Get, OnEdit: func(string) { edits++ },
				})
				input.StyleInput(ed).Label("Query")
				ed.OnTextKey(func(key ui.TextKey) bool {
					if key.Key != ui.KeyUp {
						return false
					}
					active.Set(b)
					if mode == "rewrite" {
						key.SetText("stale")
					} else {
						ed.ReplaceText(0, 3, "stale")
					}
					if mode == "return" {
						active.Set(a)
					}
					return true
				})
			}, testkit.WithSize(320, 100))
			h.MustFocus("Query")
			h.Key(0, ui.KeyUp)
			text := h.MustAccessByRole(ui.RoleTextField, "Query").Value
			if text != active.Peek().Peek() || edits != 0 || a.Peek() != "one" || b.Peek() != "two" {
				t.Fatalf("stale edit: text=%q a=%q b=%q edits=%d", text, a.Peek(), b.Peek(), edits)
			}
		})
	}
}
