package button_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCopyBusyTabTraversal(t *testing.T) {
	busy := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Row().Children(func() {
			ui.Button("Before")
			button.CopyButton("Copy", "text", button.CopyButtonOptions{Style: button.Style{Busy: busy.Get}})
			ui.Button("After")
		})
	})
	h.MustFocus("Before")
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("Tab stopped at busy copy")
	}
	busy.Set(false)
	h.Frame()
	h.MustFocus("Before")
	h.Key(0, ui.KeyTab)
	if !h.Focused("Copy") {
		t.Fatal("Tab skipped available copy")
	}
}

func TestBindClickFocusRoundTrip(t *testing.T) {
	for _, capture := range []func() func() bool{nil, func() func() bool { return func() bool { return true } }} {
		calls := 0
		h := testkit.New(t, func() {
			ui.Row().Children(func() {
				button.BindClick(button.Button("Action", button.Options{}), capture, func() { calls++ })
				ui.Button("Other")
			})
		})
		p := h.MustFind("Action").Center()
		h.Press(p, 0)
		h.Key(0, ui.KeyTab)
		if !h.Focused("Other") {
			t.Fatal("focus did not leave")
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused("Action") {
			t.Fatal("focus did not return")
		}
		h.Release(p)
		if calls != 0 {
			t.Error("release revived canceled action")
		}
		h.ClickAt(p)
		if calls != 1 {
			t.Errorf("after fresh click got %d calls", calls)
		}
	}
}

func TestButtonReenabledBeforeLayout(t *testing.T) {
	for _, kind := range []string{"toggle", "mode", "copy", "menu"} {
		t.Run(kind, func(t *testing.T) {
			disabled, on := ui.NewSignal(true), ui.NewSignal(false)
			var b ui.Element
			h := testkit.New(t, func() {
				ui.Row().Disabled(disabled).Children(func() {
					switch kind {
					case "toggle":
						b = button.ToggleButton(on, "Toggle", button.Options{})
					case "mode":
						b = button.ModeButton(on, [2]button.ButtonMode{{Label: prop.Str("One")}, {Label: prop.Str("Two")}}, button.Style{})
					case "copy":
						b = button.CopyButton("Copy", "text", button.CopyButtonOptions{})
					case "menu":
						m := button.MenuButton(on, "Menu", button.Options{})
						b = m.Trigger
						m.Popup(func(ui.Element) { m.Item().Children(func() { ui.Text("Item") }) })
					}
				})
			})
			p := b.LayoutBounds().Center()
			disabled.Set(false)
			ui.Flush()
			h.ClickAt(p)
			if !on.Peek() && h.Clipboard() != "text" {
				t.Fatal("first click lost")
			}
		})
	}
}

func TestToggleGroupReboundDuringPress(t *testing.T) {
	for _, key := range []bool{false, true} {
		old, next := ui.NewSignal(false), ui.NewSignal(false)
		row := func(on *ui.Signal[bool]) []button.ToggleItem {
			return []button.ToggleItem{{ID: "flag", Label: "Flag", On: on}}
		}
		items := ui.NewSignalFunc(row(old), nil)
		calls := 0
		h := testkit.New(t, func() { button.ToggleGroup(items, button.ToggleGroupOptions{OnChange: func(string, bool) { calls++ }}) })
		p := h.MustFind("Flag").Center()
		if key {
			h.MustFocus("Flag")
			h.KeyPress(0, ui.KeySpace)
		} else {
			h.Press(p, 0)
		}
		items.Set(row(next))
		h.Frame()
		if key {
			h.KeyRelease(0, ui.KeySpace)
		} else {
			h.Release(p)
		}
		if old.Peek() || next.Peek() || calls != 0 {
			t.Errorf("changed replacement on key=%v", key)
		}
		h.ClickAt(p)
		if !next.Peek() || calls != 1 {
			t.Errorf("fresh activation failed on key=%v", key)
		}
	}
}

func TestButtonReservedWidthRespectsLimit(t *testing.T) {
	var mode, copyBtn ui.Element
	long := "An unusually long alternate label that cannot fit into one button"
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			mode = button.ModeButton(ui.NewSignal(false), [2]button.ButtonMode{{Label: prop.Str("A")}, {Label: prop.Str(long)}}, button.Style{}).Style(s.Width(120), s.MaxWidth(120))
			copyBtn = button.CopyButton(long, "content", button.CopyButtonOptions{}).Style(s.Width(120), s.MaxWidth(120))
		})
	})
	for _, el := range []ui.Element{mode, copyBtn} {
		if w := el.LayoutBounds().W; w != 120 {
			t.Errorf("width %v", w)
		}
	}
	h.AssertClean()
}

func TestButtonRepeatedGetters(t *testing.T) {
	var lists, copies int
	on := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			button.ToggleGroup(func() []button.ToggleItem { lists++; return []button.ToggleItem{{Label: "Test", ID: "test", On: on}} }, button.ToggleGroupOptions{})
			button.CopyButton("Copy", func() string { copies++; return "test" }, button.CopyButtonOptions{})
		})
	})
	if lists != 1 || copies != 1 {
		t.Errorf("mount reads lists=%d copies=%d", lists, copies)
	}
	h.Frame()
}

func TestChoiceActivationDuringHostUpdates(t *testing.T) {
	for _, name := range []string{"Toggle", "Mode"} {
		t.Run(name, func(t *testing.T) {
			on, busy, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
			changes := 0
			h := testkit.New(t, func() {
				style := button.Style{Busy: busy.Get}
				var b ui.Element
				if name == "Toggle" {
					b = button.ToggleButton(on, "Fast", button.Options{Style: style})
				} else {
					b = button.ModeButton(on, [2]button.ButtonMode{{Label: prop.Str("Plan")}, {Label: prop.Str("Build")}}, style)
				}
				b.Disabled(disabled).OnChange(func() { changes++ })
			}, testkit.WithReduceMotion(true))
			pt := h.MustAccessByRole(ui.RoleToggleButton, "").Bounds.Center()
			for i := 1; i <= 3; i++ {
				h.ClickAt(pt)
				if changes != i {
					t.Fatalf("click %d: changes=%d", i, changes)
				}
			}
			h.Key(0, ui.KeySpace)
			if changes != 4 {
				t.Fatalf("Space: changes=%d", changes)
			}
			h.Key(0, ui.KeyEnter)
			if changes != 5 || !on.Peek() {
				t.Fatalf("Enter: changes=%d on=%t", changes, on.Peek())
			}
			before := changes
			for _, stop := range []*ui.Signal[bool]{disabled, busy} {
				stop.Set(true)
				h.Frame()
				h.ClickAt(pt)
				h.Key(0, ui.KeySpace)
				h.Key(0, ui.KeyEnter)
				stop.Set(false)
				h.Frame()
				if changes != before {
					t.Fatal("unavailable button changed")
				}
			}
			h.Press(pt, 0)
			on.Set(!on.Peek())
			h.Frame()
			h.Release(pt)
			if changes != before || on.Peek() {
				t.Fatal("pointer reversed host update")
			}
			h.KeyPress(0, ui.KeySpace)
			on.Set(!on.Peek())
			h.Frame()
			h.KeyRelease(0, ui.KeySpace)
			if changes != before || !on.Peek() {
				t.Fatal("Space reversed host update")
			}
			h.ClickAt(pt)
			if changes != before+1 {
				t.Fatal("fresh click did not toggle once")
			}
		})
	}
}
