package overlay_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func TestContextMenuRootKeyLifetime(t *testing.T) {
	ui.TakeTurn(t)
	var c *ui.Context
	mounted, open := ui.NewSignal(true), ui.NewSignal(false)
	groups := []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run"}}}}
	opts := menu.ContextMenuOptions{OnAction: func(string) { t.Fatal("unexpected command") }}
	tt := ui.NewTester(func() {
		c = ui.Current()
		ui.Column().Style(s.Size(s.Fill), s.Overflow(s.Scroll)).Children(func() {
			ui.Show(mounted, func() {
				menu.ContextMenu(ui.Button("Target"), open, groups, opts)
			})
			for range 199 {
				menu.ContextMenu(ui.Button("Other"), ui.NewSignal(false), groups, opts)
			}
		})
	}, 480, 360)
	defer tt.Close()
	check := func(want int) {
		t.Helper()
		if got := overlay.ScopeKeyEntryCount(c, c.Root()); got != want {
			t.Fatalf("root key registrations = %d, want %d", got, want)
		}
	}
	cycle := func() {
		t.Helper()
		tt.Key(ui.Shift, ui.KeyF10)
		if !open.Peek() {
			t.Fatal("context menu did not open")
		}
		check(0)
		tt.Key(0, ui.KeyEscape)
		if open.Peek() || !tt.Focused("Target") {
			t.Fatal("dismissal did not return focus to the target")
		}
		check(1)
	}
	tt.Frame()
	check(0)
	if err := tt.Focus("Target"); err != nil {
		t.Fatal(err)
	}
	cycle()
	tt.Key(0, ui.KeyEnter)
	check(0)
	cycle()
	cycle()
	mounted.Set(false)
	tt.Frame()
	check(0)
}

func TestContextEscapePressLifetime(t *testing.T) {
	for _, hostFirst := range []bool{true, false} {
		ui.TakeTurn(t)
		var c *ui.Context
		var target ui.Element
		mounted, open := ui.NewSignal(true), ui.NewSignal(false)
		var host, repeats int
		tt := ui.NewTester(func() {
			c = ui.Current()
			target = ui.Button("Target").AutoFocus()
			bindHost := func() {
				target.OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEscape {
						if k.Repeat {
							repeats++
						} else {
							host++
						}
					}
					return false
				})
			}
			if hostFirst {
				bindHost()
			}
			ui.Show(mounted, func() {
				menu.ContextMenu(target, open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run"}}}}, menu.ContextMenuOptions{})
			})
			if !hostFirst {
				bindHost()
			}
		}, 480, 360)
		tt.Frame()
		for i := 1; i <= 8; i++ {
			mounted.Set(true)
			tt.Frame()
			if got := overlay.ScopeKeyEntryCount(c, target); got != 1 {
				t.Fatalf("mounted entries = %d", got)
			}
			tt.Key(0, ui.KeyEscape)
			if host != i {
				t.Fatal("closed menu intercepted Escape")
			}
			tt.Key(ui.Shift, ui.KeyF10)
			if !open.Peek() {
				t.Fatal("menu did not open")
			}
			tt.KeyPress(0, ui.KeyEscape)
			tt.KeyRepeat(0, ui.KeyEscape)
			tt.KeyRelease(0, ui.KeyEscape)
			if open.Peek() || host != i || hostFirst && repeats != 0 || !hostFirst && repeats != i {
				t.Fatalf("host first=%t, cycle=%d: host=%d repeats=%d", hostFirst, i, host, repeats)
			}
			mounted.Set(false)
			tt.Frame()
			if got := overlay.ScopeKeyEntryCount(c, target); got != 0 {
				t.Fatalf("unmounted entries = %d", got)
			}
		}
		tt.Close()
	}
}

func TestConcurrentMenuDragPageInput(t *testing.T) {
	ui.TakeTurn(t)
	open, context := ui.NewSignal(false), ui.NewSignal(false)
	var page ui.Element
	tt := ui.NewTester(func() {
		trigger := ui.MenuBase(open).Trigger
		trigger.Label("File").Style(s.Size(80, 32))
		// Two panels following the same press must leave the page target
		// available for the next context request.
		for range 2 {
			drag := overlay.BindMenuDrag(trigger, true)
			ui.Show(open, func() { drag.Panel(ui.Box().Style(s.Size(80, 32))) })
		}
		page = ui.Button("Target").Style(s.Position(s.Absolute), s.Left(280), s.Top(160))
		menu.ContextMenu(page, context, []menu.MenuGroup{{Items: []menu.Entry{{ID: "copy", Label: "Copy"}}}}, menu.ContextMenuOptions{})
	}, 480, 360)
	defer tt.Close()
	tt.Frame()
	pt := page.Bounds().Center()
	tt.Press(ui.Point{X: 40, Y: 16}, 0)
	if !open.Peek() {
		t.Fatal("menu did not open")
	}
	// Start the context press while both menus are still tracking the primary drag.
	tt.RightClickAt(pt)
	if !context.Peek() || !tt.HasText("Copy") {
		t.Fatal("context target missed the next press")
	}
}
