package menu_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestContextMenuEnterReturnsToHost(t *testing.T) {
	for _, name := range []string{"ContextMenu", "ActionMenu", "RightClick"} {
		t.Run(name, func(t *testing.T) {
			ran, sent := 0, 0
			run := func(string) { ran++ }
			h := testkit.New(t, func() {
				send := func() { ui.Button("Send").OnClick(func() { sent++ }) }
				var row ui.Element
				ui.Column().Children(func() {
					if name == "RightClick" {
						send()
						row = ui.Button("Card")
					} else {
						row = ui.Row()
						row.Children(send)
					}
				})
				if name == "ActionMenu" {
					menu.ActionMenu(menu.NewActionMenuState(), menu.ActionMenuOptions{ContextOnly: true, ObjectID: prop.Str("message"), Actions: func() []menu.ActionItem {
						return []menu.ActionItem{{ID: "run", Label: "Run", OnInvoke: run}}
					}}, row)
				} else {
					menu.ContextMenu(row, ui.NewSignal(false), []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run"}}}}, menu.ContextMenuOptions{OnAction: run})
				}
			}, testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			if name == "RightClick" {
				h.RightClickAt(h.MustFind("Card").Center())
				h.Key(0, ui.KeyDown)
			} else {
				h.Key(ui.Shift, ui.KeyF10)
			}
			h.KeyPress(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
			if !h.Focused("Send") || ran != 1 || sent != 0 {
				t.Fatalf("after held Enter: menu=%d host=%d focused=%v", ran, sent, h.Focused("Send"))
			}
			h.KeyPress(0, ui.KeyEnter)
			if sent != 1 {
				t.Fatalf("fresh press: host=%d", sent)
			}
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
			if sent != 2 {
				t.Fatalf("host's own repeat: host=%d", sent)
			}
		})
	}
}

func TestContextMenuPointerDismissalPreservesTyping(t *testing.T) {
	text, open := ui.NewSignal(""), ui.NewSignal(false)
	h := testkit.New(t, func() {
		field := ui.TextArea(text)
		field.Label("Draft").Style(s.Width(280), s.Height(100))
		menu.ContextMenu(field.Element, open, menuChoices(), menu.ContextMenuOptions{OnAction: func(string) { t.Fatal("unexpected command") }})
	}, testkit.WithSize(600, 400))
	h.MustFocus("Draft")
	h.RightClickAt(h.MustFind("Draft").Center())
	if !open.Peek() {
		t.Fatal("missing context menu")
	}
	draft := h.MustFind("Draft")
	draft.W /= 2
	h.ClickAt(draft.Center())
	if open.Peek() {
		t.Fatal("menu still open")
	}
	h.MustFocus("Draft")
	h.Type("abc")
	h.Key(0, ui.KeyEnter)
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.Type("def")
	if text.Peek() != "abc\n\n\n\ndef" {
		t.Fatalf("draft=%q", text.Peek())
	}
}
