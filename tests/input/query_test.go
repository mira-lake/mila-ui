package input_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
)

func TestQueryEditorPublications(t *testing.T) {
	a, b := ui.NewSignal("one"), ui.NewSignal("第二个查询")
	active := ui.NewSignal(a)
	var edits []string
	var ed *ui.TextInputElement
	h := testkit.New(t, func() {
		ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
			_, ed = input.QueryEditor(sig, input.QueryOptions{
				OnEdit: func(text string) { edits = append(edits, text) },
			})
			input.StyleInput(ed).Label("Query")
			ed.OnTextKey(func(key ui.TextKey) bool {
				if key.Key != ui.KeyUp {
					return false
				}
				key.SetText("history")
				return true
			})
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
	if ed.Composing() || len(edits) != 2 {
		t.Fatalf("remount: composition=%t edits=%v", ed.Composing(), edits)
	}
	ed.Focus()
	h.Command("undo")
	h.Key(0, ui.KeyEnd)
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
			edits := 0
			h := testkit.New(t, func() {
				ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
					_, cur := input.QueryEditor(sig, input.QueryOptions{
						OnEdit: func(string) { edits++ },
					})
					input.StyleInput(cur).Label("Query")
					cur.OnTextKey(func(key ui.TextKey) bool {
						if key.Key != ui.KeyUp {
							return false
						}
						active.Set(b)
						ui.Flush()
						if mode == "rewrite" {
							key.SetText("stale")
						} else {
							cur.ReplaceText(0, 3, "stale")
						}
						if mode == "return" {
							active.Set(a)
							ui.Flush()
						}
						return true
					})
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

func TestQueryEditorInitialSelection(t *testing.T) {
	v := ui.NewSignal("abc")
	h := testkit.New(t, func() {
		_, ed := input.QueryEditor(v, input.QueryOptions{})
		input.StyleInput(ed).Label("Query")
		ed.SetTextSelection(1, 2)
	}, testkit.WithSize(320, 100))
	h.MustFocus("Query")
	h.Type("X")
	if v.Peek() != "aXc" {
		t.Fatalf("replacement: %q", v.Peek())
	}
}

func TestQueryEditorCustomEquality(t *testing.T) {
	q := ui.NewSignalFunc("cat", strings.EqualFold)
	var ed *ui.TextInputElement
	var edits []string
	h := testkit.New(t, func() {
		_, ed = input.QueryEditor(q, input.QueryOptions{
			OnEdit: func(s string) {
				edits = append(edits, s)
			},
		})
		input.StyleInput(ed).Label("Query")
	})
	h.MustFocus("Query")
	ed.SetTextSelection(0, 1)
	h.Type("C")
	h.SettleFrames(2)
	got := h.MustAccessByRole(ui.RoleTextField, "Query").Value
	if got != "cat" || q.Peek() != "cat" || len(edits) != 0 {
		t.Errorf("editor=%q signal=%q edits=%q", got, q.Peek(), edits)
	}
	h.Key(0, ui.KeyEnd)
	h.Type("!")
	if q.Peek() != "cat!" || !slices.Equal(edits, []string{"cat!"}) {
		t.Errorf("signal=%q edits=%q", q.Peek(), edits)
	}
}
