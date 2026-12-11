package input_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
)

func TestSwappableEditorRejectsEditsToPreviousBuffer(t *testing.T) {
	for _, mode := range []string{"replace", "key-before", "key-after"} {
		t.Run(mode, func(t *testing.T) {
			a, b := ui.NewSignal("alpha"), ui.NewSignal("beta")
			active := ui.NewSignal(a)
			var ed *ui.TextInputElement
			var observed []string
			h := testkit.New(t, func() {
				ed = input.SearchInput(nil, input.SearchOptions{Label: "Query", ValueFunc: active.Get})
				ed.OnChange(func() { observed = append(observed, active.Peek().Peek()) })
				ed.OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyUp {
						return false
					}
					switch mode {
					case "replace":
						active.Set(b)
						ed.ReplaceText(0, 5, "stale")
					case "key-before":
						k.SetText("stale")
						active.Set(b)
					case "key-after":
						active.Set(b)
						k.SetText("stale")
					}
					return true
				})
			}, testkit.WithSize(320, 100))
			h.MustFocus("Query")
			h.Key(0, ui.KeyUp)
			if active.Peek() != b || a.Peek() != "alpha" || b.Peek() != "beta" || ed.Focused() {
				t.Fatalf("swap: a=%q b=%q focused=%t", a.Peek(), b.Peek(), ed.Focused())
			}
			for _, value := range observed {
				if value != "beta" {
					t.Fatalf("callback saw %q on replacement", value)
				}
			}
			observed = nil
			ed.Focus()
			h.Key(ui.Ctrl, ui.KeyA)
			h.Type("fresh")
			if a.Peek() != "alpha" || b.Peek() != "fresh" || len(observed) != 1 || observed[0] != "fresh" {
				t.Fatalf("fresh edit: a=%q b=%q changes=%v", a.Peek(), b.Peek(), observed)
			}
		})
	}
}

func TestSwappableEditorRetiresSelectionAndComposition(t *testing.T) {
	for _, kind := range []string{"input", "float"} {
		t.Run(kind, func(t *testing.T) {
			a := ui.NewSignal("第一行")
			active := ui.NewSignal(a)
			var ed *ui.TextInputElement
			h := testkit.New(t, func() {
				if kind == "float" {
					ed = input.FloatInput(nil, input.FloatOptions{Label: "Name", ValueFunc: active.Get})
				} else {
					ed = input.Input(nil, input.Options{Label: "Name", ValueFunc: active.Get})
				}
			}, testkit.WithSize(320, 100))
			h.MustFocus("Name")
			h.Key(ui.Ctrl, ui.KeyA)
			h.Type("Hello")
			ed.SetTextSelection(1, 4)
			b := ui.NewSignal("Hello")
			active.Set(b)
			if start, end := ed.TextSelection(); start != end || ed.Focused() {
				t.Fatalf("retained selection (%d,%d) or focus=%t", start, end, ed.Focused())
			}
			ed.Focus()
			h.Key(ui.Ctrl, ui.KeyZ)
			if b.Peek() != "Hello" {
				t.Fatalf("inherited undo: %q", b.Peek())
			}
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
			if ed.Composing() || ed.Focused() || a.Peek() != "Hello" || b.Peek() != "World" {
				t.Fatalf("composition crossed owners: a=%q b=%q composing=%t focused=%t", a.Peek(), b.Peek(), ed.Composing(), ed.Focused())
			}
			ed.Focus()
			h.Type("!")
			if a.Peek() != "!Hello" && a.Peek() != "Hello!" {
				t.Fatalf("new input replaced a stale range: %q", a.Peek())
			}
		})
	}
}

func TestSwappableEditorRejectsStaleEditAfterReentrantReturn(t *testing.T) {
	a, b := ui.NewSignal("alpha"), ui.NewSignal("beta")
	active := ui.NewSignal(a)
	var ed *ui.TextInputElement
	h := testkit.New(t, func() {
		ed = input.Input(nil, input.Options{Label: "Name", ValueFunc: active.Get})
		ed.OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyUp {
				return false
			}
			active.Set(b)
			ed.ReplaceText(0, 5, "stale")
			active.Set(a)
			return true
		})
	}, testkit.WithSize(320, 100))
	h.MustFocus("Name")
	h.Key(0, ui.KeyUp)
	if a.Peek() != "alpha" || b.Peek() != "beta" || h.MustAccessByRole(ui.RoleTextField, "Name").Value != "alpha" {
		t.Fatalf("a rejected edit returned with its buffer: a=%q b=%q", a.Peek(), b.Peek())
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("new")
	if a.Peek() != "new" || b.Peek() != "beta" {
		t.Fatalf("next edit: a=%q b=%q", a.Peek(), b.Peek())
	}
}

func TestSwappableEditorTextKeyOwner(t *testing.T) {
	for _, mode := range []string{
		"same", "same-owner-refresh", "ordinary-equal", "settled-refresh", "late-refresh",
		"flushed-swap", "equal-memo", "publishing-memo", "unrelated", "external-value",
	} {
		t.Run(mode, func(t *testing.T) {
			a, b := ui.NewSignal("alpha"), ui.NewSignal("beta")
			active := ui.NewSignalFunc(a, nil)
			if mode == "ordinary-equal" {
				active = ui.NewSignal(a)
			}
			unrelated := ui.NewSignal(false)
			var ed *ui.TextInputElement
			h := testkit.New(t, func() {
				read := active.Get
				switch mode {
				case "equal-memo":
					read = ui.NewMemo(active.Get).Get
				case "publishing-memo":
					read = ui.NewMemoFunc(active.Get, nil).Get
				}
				ed = input.Input(nil, input.Options{Label: "Name", ValueFunc: read, InvalidFunc: unrelated.Get})
				ed.OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyUp {
						return false
					}
					switch mode {
					case "flushed-swap":
						active.Set(b)
						k.SetText("stale")
						ui.Flush()
						active.Set(a)
					case "publishing-memo", "equal-memo":
						active.Set(b)
						k.SetText("history")
						active.Set(a)
					case "late-refresh":
						k.SetText("history")
						active.Set(a)
					case "external-value":
						active.Set(b)
						k.SetText("stale")
						a.Set("accepted")
						active.Set(a)
					default:
						if mode == "same-owner-refresh" || mode == "ordinary-equal" {
							active.Set(a)
						}
						if mode == "unrelated" {
							unrelated.Set(true)
						}
						k.SetText("history")
					}
					return true
				})
			}, testkit.WithSize(320, 100))
			h.MustFocus("Name")
			if mode == "settled-refresh" {
				active.Set(a)
			}
			h.Key(0, ui.KeyUp)
			want := "history"
			// Forced publication and a return to the same source each
			// deliver one invalidation. An equal memo publishes neither.
			switch mode {
			case "flushed-swap", "same-owner-refresh", "late-refresh", "publishing-memo":
				want = "alpha"
			case "external-value":
				want = "accepted"
			}
			if a.Peek() != want || b.Peek() != "beta" || h.MustAccessByRole(ui.RoleTextField, "Name").Value != want {
				t.Fatalf("key rewrite: a=%q b=%q", a.Peek(), b.Peek())
			}
			if ed.Focused() != (mode != "flushed-swap") {
				t.Fatalf("focus after key = %t", ed.Focused())
			}
			ed.Focus()
			h.Key(ui.Ctrl, ui.KeyA)
			h.Type("new")
			if a.Peek() != "new" || b.Peek() != "beta" {
				t.Fatalf("next edit: a=%q b=%q", a.Peek(), b.Peek())
			}
			h.Key(ui.Ctrl, ui.KeyZ)
			if a.Peek() != want || b.Peek() != "beta" {
				t.Fatalf("undo: a=%q b=%q", a.Peek(), b.Peek())
			}
			ed.SetTextSelection(1, 1)
			h.Compose("ni", 2)
			if !ed.Composing() {
				t.Fatal("composition did not start")
			}
			active.Set(b)
			if ed.Composing() || ed.Focused() || a.Peek() != want || b.Peek() != "beta" {
				t.Fatalf("composition after swap: a=%q b=%q", a.Peek(), b.Peek())
			}
		})
	}
}

func TestSwappableEditorBatchedTextKeyRoundTrip(t *testing.T) {
	for _, kind := range []string{"input", "search", "float"} {
		t.Run(kind, func(t *testing.T) {
			a, b := ui.NewSignal("alpha"), ui.NewSignal("beta")
			active := ui.NewSignal(a)
			var ed *ui.TextInputElement
			var rewrites, changes int
			h := testkit.New(t, func() {
				switch kind {
				case "input":
					ed = input.Input(nil, input.Options{Label: "Name", ValueFunc: active.Get})
				case "search":
					ed = input.SearchInput(nil, input.SearchOptions{Label: "Name", ValueFunc: active.Get})
				case "float":
					ed = input.FloatInput(nil, input.FloatOptions{Label: "Name", ValueFunc: active.Get})
				}
				ed.OnChange(func() { changes++ })
				ed.OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyUp {
						return false
					}
					rewrites++
					if rewrites == 1 {
						active.Set(b)
						k.SetText("stale")
						active.Set(a)
					} else {
						k.SetText("history")
					}
					return true
				})
			}, testkit.WithSize(320, 100))
			check := func(want string, wantChanges int) {
				t.Helper()
				field := h.MustAccessByRole(ui.RoleTextField, "Name")
				if active.Peek() != a || a.Peek() != want || b.Peek() != "beta" || field.Value != want || !ed.Focused() || changes != wantChanges {
					t.Errorf("want %q with %d changes, got a=%q b=%q text=%q focused=%t changes=%d", want, wantChanges, a.Peek(), b.Peek(), field.Value, ed.Focused(), changes)
				}
			}
			h.MustFocus("Name")
			ed.SetTextSelection(1, 4)
			h.Key(0, ui.KeyUp)
			check("alpha", 0)
			if start, end := ed.TextSelection(); start != 1 || end != 4 {
				t.Fatalf("selection after rejected rewrite = (%d,%d)", start, end)
			}
			h.Key(0, ui.KeyUp)
			check("history", 0)
			if rewrites != 2 {
				t.Fatalf("key callbacks = %d", rewrites)
			}
			h.Key(ui.Ctrl, ui.KeyA)
			h.Type("fresh")
			check("fresh", 1)
			h.Key(ui.Ctrl, ui.KeyZ)
			check("history", 2)
			ed.SetTextSelection(1, 1)
			h.Compose("ni", 2)
			if !ed.Composing() {
				t.Fatal("composition did not start")
			}
			active.Set(b)
			if ed.Composing() || ed.Focused() || a.Peek() != "history" || b.Peek() != "beta" || h.MustAccessByRole(ui.RoleTextField, "Name").Value != "beta" {
				t.Fatalf("composition after switch: a=%q b=%q focused=%t composing=%t", a.Peek(), b.Peek(), ed.Focused(), ed.Composing())
			}
		})
	}
}

func TestSwappableEditorNativeEditDuringRefresh(t *testing.T) {
	a := ui.NewSignal("alpha")
	active := ui.NewSignalFunc(a, nil)
	var ed *ui.TextInputElement
	var observed string
	h := testkit.New(t, func() {
		ed = input.Input(nil, input.Options{Label: "Name", ValueFunc: active.Get})
		ed.OnChange(func() {
			observed = a.Peek()
			active.Set(a)
		})
		ed.OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyUp {
				return false
			}
			active.Set(a)
			ed.ReplaceText(0, 5, "bravo")
			return true
		})
	}, testkit.WithSize(320, 100))
	h.MustFocus("Name")
	h.Key(0, ui.KeyUp)
	if a.Peek() != "bravo" || observed != "bravo" || !ed.Focused() {
		t.Fatalf("native change: a=%q callback=%q focused=%t", a.Peek(), observed, ed.Focused())
	}
	ed.SetTextSelection(1, 4)
	active.Set(a)
	if start, end := ed.TextSelection(); start != 1 || end != 4 || !ed.Focused() {
		t.Fatalf("same source: selection=(%d,%d) focused=%t", start, end, ed.Focused())
	}
	h.Type("X")
	if a.Peek() != "bXo" || observed != "bXo" {
		t.Fatalf("typed edit: a=%q callback=%q", a.Peek(), observed)
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if a.Peek() != "bravo" || observed != "bravo" {
		t.Fatalf("undo: a=%q callback=%q", a.Peek(), observed)
	}
	ed.SetTextSelection(1, 1)
	h.Compose("ni", 2)
	active.Set(a)
	if !ed.Focused() || !ed.Composing() || a.Peek() != "bravo" {
		t.Fatalf("refresh interrupted IME: a=%q composing=%t focused=%t", a.Peek(), ed.Composing(), ed.Focused())
	}
	h.Type("你")
	if a.Peek() != "b你ravo" || observed != "b你ravo" || ed.Composing() {
		t.Fatalf("IME commit: a=%q callback=%q composing=%t", a.Peek(), observed, ed.Composing())
	}
}

func TestSwappableEditorLocalDraftRefresh(t *testing.T) {
	active := ui.NewSignalFunc[*ui.Signal[string]](nil, nil)
	remote := ui.NewSignal("other")
	var ed *ui.TextInputElement
	h := testkit.New(t, func() {
		ed = input.FloatInput(nil, input.FloatOptions{Label: "Name", ValueFunc: active.Get})
	}, testkit.WithSize(320, 100))
	h.MustFocus("Name")
	h.Type("draft")
	active.Set(nil)
	if got := h.MustAccessByRole(ui.RoleTextField, "Name").Value; got != "draft" || !ed.Focused() {
		t.Fatalf("local refresh: value=%q focused=%t", got, ed.Focused())
	}
	active.Set(remote)
	if got := h.MustAccessByRole(ui.RoleTextField, "Name").Value; got != "other" || ed.Focused() {
		t.Fatalf("remote selection: value=%q focused=%t", got, ed.Focused())
	}
	active.Set(nil)
	if got := h.MustAccessByRole(ui.RoleTextField, "Name").Value; got != "" || remote.Peek() != "other" {
		t.Fatalf("new local draft: value=%q remote=%q", got, remote.Peek())
	}
}

func TestSwappableEditorTextKeyValuePublication(t *testing.T) {
	for _, kind := range []string{"input", "search", "float"} {
		for _, order := range []string{"key-first", "signal-first"} {
			t.Run(kind+"/"+order, func(t *testing.T) {
				a := ui.NewSignal("alpha")
				active := ui.NewSignal(a)
				var ed *ui.TextInputElement
				var writes []string
				var changes, keys int
				h := testkit.New(t, func() {
					ui.WatchFunc(a.Get, func(value, _ string) { writes = append(writes, value) }, nil)
					switch kind {
					case "input":
						ed = input.Input(nil, input.Options{Label: "Name", ValueFunc: active.Get})
					case "search":
						ed = input.SearchInput(nil, input.SearchOptions{Label: "Name", ValueFunc: active.Get})
					case "float":
						ed = input.FloatInput(nil, input.FloatOptions{Label: "Name", ValueFunc: active.Get})
					}
					ed.OnChange(func() { changes++ })
					ed.OnTextKey(func(k ui.TextKey) bool {
						if k.Key != ui.KeyUp {
							return false
						}
						keys++
						if order == "key-first" {
							k.SetText("history")
							a.Set("accepted")
						} else {
							a.Set("accepted")
							k.SetText("history")
						}
						return true
					})
				}, testkit.WithSize(320, 100))
				h.MustFocus("Name")
				writes = nil
				h.Key(0, ui.KeyUp)
				h.Frame()
				if keys != 1 {
					t.Fatalf("key callbacks = %d", keys)
				}
				check := func(want string, wantChanges int) {
					t.Helper()
					text := h.MustAccessByRole(ui.RoleTextField, "Name").Value
					if len(writes) != 1 || writes[0] != want || changes != wantChanges || a.Peek() != want || text != want || !ed.Focused() {
						t.Fatalf("want %q with %d changes, got writes=%q changes=%d a=%q text=%q focus=%t", want, wantChanges, writes, changes, a.Peek(), text, ed.Focused())
					}
					writes = nil
				}
				check("accepted", 0)
				h.Key(ui.Ctrl, ui.KeyA)
				h.Type("fresh")
				check("fresh", 1)
				h.Key(ui.Ctrl, ui.KeyZ)
				check("accepted", 2)
				ed.SetTextSelection(1, 1)
				h.Compose("ni", 2)
				if !ed.Composing() || changes != 2 || len(writes) != 0 {
					t.Fatalf("preedit: composing=%t changes=%d writes=%q", ed.Composing(), changes, writes)
				}
				h.Type("你")
				check("a你ccepted", 3)
				h.Key(ui.Ctrl, ui.KeyZ)
				check("accepted", 4)
			})
		}
	}
}

func TestSwappableEditorTextKeyValueNotifications(t *testing.T) {
	for _, mode := range []string{"equal", "forced", "notify", "round-trip", "settled", "previous"} {
		t.Run(mode, func(t *testing.T) {
			a := ui.NewSignal("alpha")
			if mode == "forced" {
				a = ui.NewSignalFunc("alpha", nil)
			}
			old := ui.NewSignal("old")
			active := ui.NewSignal(old)
			var writes []string
			h := testkit.New(t, func() {
				ui.WatchFunc(a.Get, func(value, _ string) { writes = append(writes, value) }, nil)
				ed := input.Input(nil, input.Options{Label: "Name", ValueFunc: active.Get})
				ed.OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyUp {
						return false
					}
					k.SetText("history")
					switch mode {
					case "equal", "forced":
						a.Set("alpha")
					case "notify":
						a.Notify()
					case "round-trip":
						a.Set("intermediate")
						a.Set("alpha")
					case "previous":
						old.Set("retired")
					}
					return true
				})
			}, testkit.WithSize(320, 100))
			active.Set(a)
			h.MustFocus("Name")
			if mode == "settled" {
				a.Notify()
			}
			writes = nil
			h.Key(0, ui.KeyUp)
			want := "history"
			switch mode {
			case "forced", "notify", "round-trip":
				want = "alpha"
			}
			text := h.MustAccessByRole(ui.RoleTextField, "Name").Value
			if len(writes) != 1 || writes[0] != want || a.Peek() != want || text != want {
				t.Fatalf("want %q, got writes=%q a=%q text=%q", want, writes, a.Peek(), text)
			}
		})
	}
}

func TestInputDirectSignalTextKeyOrder(t *testing.T) {
	a := ui.NewSignal("alpha")
	var changes int
	h := testkit.New(t, func() {
		ed := input.Input(a, input.Options{Label: "Name"})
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
