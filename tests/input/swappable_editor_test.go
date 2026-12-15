package input_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDynamicOnRemountIsolatesSelectionUndoAndComposition(t *testing.T) {
	for _, kind := range []string{"input", "search"} {
		t.Run(kind, func(t *testing.T) {
			a := ui.NewSignal("第一行")
			active := ui.NewSignal(a)
			var ed *ui.TextInputElement
			h := testkit.New(t, func() {
				ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
					switch kind {
					case "search":
						ed = input.SearchInput(sig, input.SearchOptions{Label: prop.Str("Name")})
					default:
						ed = input.Input(sig, input.Options{Label: prop.Str("Name")})
					}
				})
			}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))

			h.MustFocus("Name")
			h.Key(ui.Ctrl, ui.KeyA)
			h.Type("Hello")
			ed.SetTextSelection(1, 4)

			// Remount to a different signal holding identical text "Hello".
			b := ui.NewSignal("Hello")
			active.Set(b)
			h.Frame()
			if start, end := ed.TextSelection(); start != end || ed.Composing() {
				t.Fatalf("remount leaked selection (%d,%d) or composing=%t", start, end, ed.Composing())
			}
			ed.Focus()
			h.Key(ui.Ctrl, ui.KeyZ)
			if b.Peek() != "Hello" {
				t.Fatalf("remount inherited undo from prior owner: %q", b.Peek())
			}

			// Same-owner external Set preserves selection, and IME preedit does
			// not leak across a remount back to a.
			ed.SetTextSelection(1, 4)
			b.Set("World")
			if start, end := ed.TextSelection(); start != 1 || end != 4 {
				t.Fatalf("same owner lost selection (%d,%d)", start, end)
			}
			ed.SetTextSelection(1, 1)
			h.Compose("ni", 2)
			if !ed.Composing() {
				t.Fatal("composition did not start")
			}
			active.Set(a)
			h.Frame()
			if ed.Composing() || a.Peek() != "Hello" || b.Peek() != "World" {
				t.Fatalf("composition crossed remount: a=%q b=%q composing=%t", a.Peek(), b.Peek(), ed.Composing())
			}
			ed.Focus()
			h.Type("!")
			if a.Peek() != "!Hello" && a.Peek() != "Hello!" {
				t.Fatalf("new input replaced a stale range: %q", a.Peek())
			}
		})
	}
}

func TestInputDirectSignalTextKeyOrder(t *testing.T) {
	a := ui.NewSignal("alpha")
	var changes int
	h := testkit.New(t, func() {
		ed := input.Input(a, input.Options{Label: prop.Str("Name")})
		ed.OnChange(func() { changes++ })
		ed.OnTextKey(func(k ui.TextKey) bool {
			switch k.Key {
			case ui.KeyUp:
				k.SetText("history")
				a.Set("accepted")
			case ui.KeyDown:
				a.Set("next")
				k.SetText("history")
			default:
				return false
			}
			return true
		})
	}, testkit.WithSize(320, 100))
	h.MustFocus("Name")
	h.Key(0, ui.KeyUp)
	if a.Peek() != "accepted" || changes != 0 {
		t.Fatalf("direct signal: text=%q changes=%d", a.Peek(), changes)
	}
	h.Key(0, ui.KeyDown)
	if a.Peek() != "history" || changes != 0 {
		t.Fatalf("direct key: text=%q changes=%d", a.Peek(), changes)
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("fresh")
	if a.Peek() != "fresh" || changes != 1 {
		t.Fatalf("typing: text=%q changes=%d", a.Peek(), changes)
	}
}
