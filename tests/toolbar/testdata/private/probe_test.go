package toolbar

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func TestSideClampCoalescesReverseSampleAndCancelsOnUnmount(t *testing.T) {
	left := ui.NewSignal[float32](20)
	mounted := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Show(mounted, func() {
			ui.Row().Style(s.Size(s.Fill, s.Fill), s.Dynamic(func() s.Attr { return s.Padding(12, 12, 12, left.Get()) })).Children(func() {
				Toolbar(nil, []Group{{Items: []Item{{Label: "Tools", Children: []menu.MenuGroup{{Items: []menu.Entry{{Label: "Run"}}}}}}}}, Options{Width: 36, MenuWidth: 220, OnAction: func(string) {}})
			})
		})
	}, 520, 280)
	defer tt.Close()
	open := func() float32 {
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyRight)
		r, ok := tt.AccessByRole(ui.RoleMenuItem, "Run")
		if !ok {
			t.Fatal("missing submenu row")
		}
		return r.Bounds.X
	}
	x := open()
	left.Set(340)
	tt.Frame()
	mounted.Set(false)
	tt.Frame()
	left.Set(20)
	mounted.Set(true)
	tt.Frame()
	if got := open(); got != x {
		t.Fatalf("remounted submenu x=%g, want %g", got, x)
	}
}
