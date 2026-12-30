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
