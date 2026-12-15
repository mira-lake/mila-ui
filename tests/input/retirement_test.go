package input_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestEditorRetirementStopsCaret(t *testing.T) {
	for _, kind := range []string{"input", "search", "float"} {
		t.Run(kind, func(t *testing.T) {
			show := ui.NewSignal(true)
			value := ui.NewSignal("")
			readOnly := ui.NewSignal(false)
			var ed *ui.TextInputElement
			h := testkit.New(t, func() {
				ui.Show(show, func() {
					switch kind {
					case "input":
						ed = input.Input(value, input.Options{})
					case "search":
						ed = input.SearchInput(value, input.SearchOptions{})
					case "float":
						ed = input.FloatInput(value, input.FloatOptions{})
					}
					ed.ReadOnly(readOnly).Label("Draft")
				})
			}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
			h.MustFocus("Draft")
			h.Type("text")
			h.Compose("ni", 2)
			if !ed.Composing() || h.Timers() != 1 {
				t.Fatalf("before removal: composing=%t timers=%d", ed.Composing(), h.Timers())
			}
			show.Set(false)
			if ed.Valid() || h.Timers() != 0 || value.Peek() != "text" || readOnly.Peek() {
				t.Fatalf("after removal: valid=%t timers=%d draft=%q readOnly=%t", ed.Valid(), h.Timers(), value.Peek(), readOnly.Peek())
			}

			readOnly.Set(true)
			show.Set(true)
			h.MustFocus("Draft")
			h.Type("blocked")
			if value.Peek() != "text" || ed.Composing() || h.Timers() != 0 {
				t.Fatalf("read-only remount: draft=%q composing=%t timers=%d", value.Peek(), ed.Composing(), h.Timers())
			}
			readOnly.Set(false)
			h.Key(ui.Ctrl, ui.KeyA)
			h.Type("new")
			if value.Peek() != "new" || h.Timers() != 1 {
				t.Fatalf("editable remount: draft=%q timers=%d", value.Peek(), h.Timers())
			}
			h.Close()
			if h.Timers() != 0 {
				t.Fatalf("pending timers after close: %d", h.Timers())
			}
		})
	}
}

func TestEditorRetirementKeepsFocusedSibling(t *testing.T) {
	rows := ui.NewSignalFunc([]string{"First", "Second"}, nil)
	value := ui.NewSignal("")
	readOnly := ui.NewSignal(false)
	var second *ui.TextInputElement
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.For(rows, func(name string) string { return name }, func(name string) {
				if name == "First" {
					input.Input(nil, input.Options{Label: prop.Str(name)})
					return
				}
				second = input.Input(value, input.Options{Label: prop.Str(name), ReadOnly: readOnly.Get})
			})
		})
	}, testkit.WithSize(320, 140))
	h.MustFocus("First")
	h.Type("one")
	h.MustFocus("Second")
	h.Type("two")
	h.Compose("ni", 2)
	next, ok := h.NextTimer()
	rows.Set([]string{"Second"})
	if after, _ := h.NextTimer(); !ok || h.Timers() != 1 || next != after || !second.Focused() || !second.Composing() {
		t.Fatalf("surviving editor: focused=%t composing=%t timers=%d next=%v, was %v", second.Focused(), second.Composing(), h.Timers(), after, next)
	}
	h.Type("你")
	if value.Peek() != "two你" {
		t.Fatalf("composition committed %q", value.Peek())
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if value.Peek() != "two" {
		t.Fatalf("undo restored %q", value.Peek())
	}
	readOnly.Set(true)
	h.Type("blocked")
	if value.Peek() != "two" || !second.Focused() || h.Timers() != 0 {
		t.Fatal("surviving editor lost its read-only binding or focus")
	}
	readOnly.Set(false)
	if h.Timers() != 1 {
		t.Fatal("surviving editor did not resume blinking")
	}
	rows.Set(nil)
	if second.Valid() || second.Focused() {
		t.Fatalf("removed editor remained valid or focused: valid=%t focused=%t", second.Valid(), second.Focused())
	}
	// A retired ui.For row drops focus immediately; if its blink timer was
	// still queued, the next blink tick observes removal and exits cleanly.
	h.Advance(600 * time.Millisecond)
	if h.Timers() != 0 {
		t.Fatalf("pending timers after last row left: %d", h.Timers())
	}
}

func TestEditorRetirementAfterExplicitRemoval(t *testing.T) {
	owner, replace := ui.NewSignal(true), ui.NewSignal(false)
	var old, current *ui.TextInputElement
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Next")
			ui.Show(owner, func() { old = input.Input(nil, input.Options{}) })
			ui.Show(replace, func() {
				current = ui.TextInput(ui.NewSignal(""))
				current.Label("Current")
			})
		})
	}, testkit.WithSize(320, 140))

	// The window may reuse the removed node before its owner goes away.
	old.Remove()
	h.MustFocus("Next")
	replace.Set(true)
	h.MustFocus("Current")
	h.Compose("ni", 2)
	owner.Set(false)
	if h.Timers() != 1 || !current.Focused() || !current.Composing() {
		t.Fatalf("replacement: timers=%d focused=%t composing=%t", h.Timers(), current.Focused(), current.Composing())
	}
}
