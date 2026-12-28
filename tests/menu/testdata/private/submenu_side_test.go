package menu

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Equal centers provide no physical hint. Clear the previous side so
// the chevron and path marker can follow the current reading direction.
func TestSubmenuAlignedCenters(t *testing.T) {
	ui.TakeTurn(t)
	side := ui.NewSignal(ui.SideRight)
	open := ui.NewSignal(true)
	var trigger, panel ui.Element
	tt := ui.NewTester(func() {
		m := ui.MenuBase(open)
		trigger = m.Trigger.Label("Menu").Style(s.Size(224, 32))
		m.Popup(func(p ui.Element) {
			panel = p.Style(s.Size(224, 60))
			trackSubmenuSide(trigger, panel, side)
		})
	}, 224, 320)
	defer tt.Close()
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if trigger.Bounds().Center().X != panel.Bounds().Center().X || trigger.Bounds().W == 0 {
		t.Fatalf("expected aligned centers: trigger=%v panel=%v", trigger.Bounds(), panel.Bounds())
	}
	if side.Peek() != 0 {
		t.Fatalf("alignment kept a physical side: %v", side.Peek())
	}
}

func TestSubmenuRetiredAnonymousBranch(t *testing.T) {
	ui.TakeTurn(t)
	open := ui.NewSignal(false)
	groups := []MenuGroup{{Items: []Entry{{Label: "More", Children: []MenuGroup{{ID: "sub"}}}}}}
	resolved := false
	tt := ui.NewTester(func() {
		parts := ui.MenuBase(open)
		parts.Trigger.Label("Menu").Style(s.Size(100, 32))
		source := func(int, int) ([]MenuGroup, overlay.SubmenuSource[MenuGroup]) {
			resolved = true
			return nil, nil
		}
		overlay.WithSubmenuSource(parts.Trigger, source, func() {
			BuildPopupNavigation(parts, groups, Options{Width: 224, Label: prop.Str("Menu")}, true, nil)
		})
	}, 900, 320)
	defer tt.Close()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if err := tt.Click("Menu"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleMenuItem, "More")
	if !resolved || !ok || row.Expanded || !tt.Focused("More") {
		t.Fatalf("retired branch: resolved=%t present=%t expanded=%t focused=%t", resolved, ok, row.Expanded, tt.Focused("More"))
	}
}
