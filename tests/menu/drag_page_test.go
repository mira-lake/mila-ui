package menu_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMenuDragPageInput(t *testing.T) {
	for _, mode := range []string{"drag", "same-frame"} {
		t.Run(mode, func(t *testing.T) {
			var inside, outside, down, up, rootUp, scrolls, actions int
			h := testkit.New(t, func() {
				target := ui.Box().Style(s.Position(s.Absolute), s.Left(450), s.Top(200), s.Size(100, 80))
				target.OnPressInside(func() { inside++ }).OnPressOutside(func() { outside++ })
				target.OnScroll(func(ui.ScrollEvent) bool { scrolls++; return true })
				target.ObserveInput(func(ev ui.InputEvent) {
					switch ev.Kind {
					case ui.InputPointerDown:
						down++
					case ui.InputPointerUp:
						up++
					}
				})
				ui.Current().Root().ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerUp {
						rootUp++
					}
				})
				menu.ContextMenu(target, ui.NewSignal(false), []menu.MenuGroup{{Items: []menu.Entry{{ID: "copy", Label: "Copy"}}}}, menu.ContextMenuOptions{OnAction: func(string) { actions++ }})
				menu.DropdownMenu(ui.NewSignal(false), []menu.MenuGroup{{Items: []menu.Entry{{ID: "new", Label: "New"}}}}, menu.Options{Label: prop.Str("File")})
			}, testkit.WithSize(850, 450), testkit.WithReduceMotion(true))
			file, page := h.MustFind("File").Center(), ui.Point{X: 500, Y: 240}
			if mode == "drag" {
				h.Press(file, 0)
				h.Scroll(page, 0, 12)
				h.Release(page)
			} else {
				h.Drag(file, page)
				h.Scroll(page, 0, 12)
			}
			if !h.HasText("New") || up != 1 || rootUp != 1 || scrolls != 1 {
				t.Errorf("open=%v, page releases=%d, root releases=%d, scrolls=%d", h.HasText("New"), up, rootUp, scrolls)
			}
			inside, outside = 0, 0
			h.PressButton(page, 1, 1)
			if down != 1 || inside != 1 || outside != 0 {
				t.Errorf("page press: down=%d, inside=%d, outside=%d", down, inside, outside)
			}
			pt := h.MustFind("Copy").Center()
			h.MoveTo(pt)
			h.ReleaseButton(pt, 1)
			if actions != 1 {
				t.Fatalf("context drag invoked %d actions", actions)
			}
		})
	}
}

func TestMenuBarDragReleasedBeforeSwitch(t *testing.T) {
	for _, mode := range []string{"same-frame", "raised", "scrolled", "dialog", "overlay"} {
		t.Run(mode, func(t *testing.T) {
			var root, surface ui.Element
			var calls, clicks, scrolls int
			h := testkit.New(t, func() {
				root = ui.Current().Root()
				content := func() {
					next := []menu.MenuGroup{{Items: []menu.Entry{{ID: "next", Label: "Find next"}}}}
					menubar.MenuBar(ui.NewSignal(""), []menubar.MenuBarMenu{
						{ID: "file", Label: "File", Groups: []menu.MenuGroup{{Items: []menu.Entry{{ID: "new", Label: "New"}}}}},
						{ID: "edit", Label: "Edit", Groups: []menu.MenuGroup{{Items: []menu.Entry{{ID: "find", Label: "Find", Children: next}}}}},
					}, menubar.Options{OnAction: func(string) { calls++ }})
					surface = ui.ButtonBase().Style(s.Width(s.Fill), s.Height(300), s.NoShrink(true)).OnClick(func() { clicks++ })
				}
				switch mode {
				case "dialog":
					ui.Dialog(ui.NewSignal(true), func(panel ui.Element) {
						panel.Style(s.Size(650, 400))
						content()
					})
				case "overlay":
					ui.Box().Style(s.Size(s.Fill)).OnScroll(func(ui.ScrollEvent) bool { scrolls++; return true })
					ui.Overlay(func() {
						ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(650, 400)).Children(content)
					})
				case "scrolled":
					root.Style(s.Overflow(s.Scroll))
					ui.Box().Style(s.Height(230), s.NoShrink(true))
					content()
					ui.Box().Style(s.Height(300), s.NoShrink(true))
				default:
					content()
					if mode == "raised" {
						surface.Style(s.ZIndex(2))
					}
				}
			}, testkit.WithSize(850, 450), testkit.WithReduceMotion(true))
			h.Advance(time.Second)
			if mode == "scrolled" {
				root.ScrollTo(0, 220)
				h.Frame()
			}
			file := h.MustFind("File").Center()
			r := surface.Bounds()
			page := ui.Point{X: r.X + r.W - 40, Y: r.Y + r.H - 40}
			if mode == "same-frame" {
				h.Drag(file, page)
			} else {
				h.Press(file, 0)
				h.MoveTo(page)
				h.Release(page)
			}
			if !h.HasText("New") || clicks != 0 {
				t.Fatalf("drag out: open=%v clicks=%d", h.HasText("New"), clicks)
			}
			if mode == "overlay" {
				h.Scroll(ui.Point{X: 800, Y: 430}, 0, 12)
				if scrolls != 1 {
					t.Errorf("page scrolls=%d", scrolls)
				}
			}
			h.MoveTo(h.MustFind("Edit").Center())
			h.Advance(time.Second)
			h.MoveTo(h.MustFind("Find").Center())
			h.Advance(time.Second)
			next := h.MustFind("Find next").Center()
			h.MoveTo(next)
			// An unmatched release must not reuse the press that ended on the page.
			h.Release(next)
			if calls != 0 || !h.HasText("Find next") || clicks != 0 {
				t.Fatalf("stale release: actions=%d open=%v clicks=%d", calls, h.HasText("Find next"), clicks)
			}
			h.ClickAt(next)
			if calls != 1 || h.HasText("Find next") {
				t.Fatalf("fresh click: actions=%d open=%v", calls, h.HasText("Find next"))
			}
		})
	}
}
