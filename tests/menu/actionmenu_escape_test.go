package menu_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestActionMenuEscapePress(t *testing.T) {
	parent := ui.NewSignal(true)
	st := menu.NewActionMenuState()
	h := testkit.New(t, func() {
		surface.Dialog(parent, surface.DialogOptions{Title: prop.Str("Dialog")}, func() {
			ui.Button("Top").AutoFocus()
			menu.ActionMenu(st, menu.ActionMenuOptions{
				ObjectID:     prop.Str("obj"),
				TriggerLabel: prop.Str("Tools"),
				Actions: func() []menu.ActionItem {
					return []menu.ActionItem{
						{ID: "run", Label: "Run", Section: 0, OnInvoke: func(string) {}},
					}
				},
			}, ui.Element{})
		}, nil, nil)
	}, testkit.WithSize(540, 440), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDown)
	if !st.IsOpen() {
		t.Fatal("expected ActionMenu open")
	}

	h.KeyPress(0, ui.KeyEscape)
	if !parent.Peek() || st.IsOpen() {
		t.Fatal("first Escape should close only the menu")
	}
	h.Advance(650 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)

	if !parent.Peek() {
		t.Fatal("held Escape repeat closed parent dialog")
	}
	h.Key(0, ui.KeyDown)
	if !st.IsOpen() {
		t.Fatal("did not reopen")
	}
	h.Key(0, ui.KeyEscape)
	if st.IsOpen() || !parent.Peek() {
		t.Fatal("single Escape should dismiss child")
	}
	h.Key(0, ui.KeyEscape)
	if parent.Peek() {
		t.Fatal("fresh Escape did not reach dialog")
	}
}

func bindTestContext(target ui.Element, st *menu.ActionMenuState, action bool) {
	if action {
		menu.ActionMenu(st, menu.ActionMenuOptions{ObjectID: prop.Str("obj"), ContextOnly: true, Actions: func() []menu.ActionItem {
			return []menu.ActionItem{{ID: "run", Label: "Run", OnInvoke: func(string) {}}}
		}}, target)
	} else {
		menu.ContextMenu(target, st.ContextOpen, []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run"}}}}, menu.ContextMenuOptions{})
	}
}

func TestContextEscapePress(t *testing.T) {
	for _, action := range []bool{false, true} {
		parent := ui.NewSignal(true)
		st := menu.NewActionMenuState()
		h := testkit.New(t, func() {
			surface.Drawer(parent, surface.DrawerOptions{Title: prop.Str("Tools")}, func() {
				target := ui.Button("Target").AutoFocus()
				bindTestContext(target, st, action)
			}, nil, nil)
		}, testkit.WithReduceMotion(true))
		for range 2 {
			h.Key(ui.Shift, ui.KeyF10)
			if !st.IsContextOpen() {
				t.Fatalf("context did not open (action=%v)", action)
			}
			h.KeyPress(0, ui.KeyEscape)
			if st.IsContextOpen() || !parent.Peek() {
				t.Fatal("first Escape should close context only")
			}
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			if !parent.Peek() {
				t.Errorf("held Escape closed drawer (action=%v)", action)
				break
			}
		}
		h.Key(0, ui.KeyEscape)
		if parent.Peek() {
			t.Fatal("fresh Escape did not reach drawer")
		}
	}
}

func TestContextEscapeAfterReopen(t *testing.T) {
	for _, action := range []bool{false, true} {
		st := menu.NewActionMenuState()
		repeats := 0
		h := testkit.New(t, func() {
			ui.Column().OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyEscape && k.Repeat {
					repeats++
				}
				return false
			}).Children(func() {
				target := ui.Column().Children(func() {
					ui.Button("Child").AutoFocus().OnKey(func(k ui.KeyEvent) bool {
						return k.Key == ui.KeyEscape && !k.Repeat
					})
				})
				bindTestContext(target, st, action)
			})
		}, testkit.WithReduceMotion(true))
		h.Key(ui.Shift, ui.KeyF10)
		if !st.IsContextOpen() {
			t.Fatal("context did not open")
		}
		h.Key(0, ui.KeyEscape)
		if st.IsContextOpen() {
			t.Fatal("Escape did not close the context menu")
		}
		h.Key(ui.Shift, ui.KeyF10)
		if !st.IsContextOpen() {
			t.Fatal("context did not reopen")
		}
		st.ContextOpen.Set(false)
		h.Frame()
		if !h.Focused("Child") {
			t.Fatal("expected focus back on the child")
		}
		h.KeyPress(0, ui.KeyEscape)
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		if repeats != 2 {
			t.Errorf("host received %d repeats, want 2 (action=%v)", repeats, action)
		}
	}
}
