package menu_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTrailingIconModesAtRestAndHighlight(t *testing.T) {
	countTrailInk := func(mode menu.TrailingIconMode, highlight bool) int {
		open := ui.NewSignal(true)
		h := testkit.New(t, func() {
			tokens := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Padding(20),
				s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
			).Children(func() {
				menu.DropdownMenu(open, []menu.MenuGroup{{
					ID: "g",
					Items: []menu.Entry{{
						ID:           "export",
						Prefix:       "/export",
						Label:        "Export",
						TrailingIcon: icons.AppWindow(),
					}},
				}}, menu.Options{
					Label:            prop.Str("Actions"),
					Width:            240,
					TrailingIconMode: mode,
					OnAction:         func(string) {},
				})
			})
		}, testkit.WithSize(320, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt := h.Tester
		tt.Frame()
		tt.Frame()
		item, ok := tt.AccessByRole(ui.RoleMenuItem, "Export")
		if !ok {
			t.Fatalf("missing Export menu item for mode %v", mode)
		}
		if highlight {
			tt.MoveTo(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2})
			tt.Frame()
		}
		img := tt.Image()
		bg := img.RGBAAt(int(item.Bounds.X+4), int(item.Bounds.Y+4))
		ink := 0
		for y := int(item.Bounds.Y + 4); y < int(item.Bounds.Y+item.Bounds.H-4); y++ {
			for x := int(item.Bounds.X + item.Bounds.W - 28); x < int(item.Bounds.X+item.Bounds.W-6); x++ {
				if img.RGBAAt(x, y) != bg && img.RGBAAt(x, y) != (color.RGBA{}) {
					ink++
				}
			}
		}
		return ink
	}

	if rest := countTrailInk(menu.TrailingIconWatermark, false); rest == 0 {
		t.Fatal("TrailingIconWatermark rendered no icon ink at rest")
	}
	if rest := countTrailInk(menu.TrailingIconHoverOnly, false); rest != 0 {
		t.Fatalf("TrailingIconHoverOnly should be hidden at rest, got %d ink pixels", rest)
	}
	if hov := countTrailInk(menu.TrailingIconHoverOnly, true); hov == 0 {
		t.Fatal("TrailingIconHoverOnly did not appear when highlighted")
	}
	if offRest := countTrailInk(menu.TrailingIconOff, false); offRest != 0 {
		t.Fatalf("TrailingIconOff rendered %d ink pixels at rest", offRest)
	}
	if offHov := countTrailInk(menu.TrailingIconOff, true); offHov != 0 {
		t.Fatalf("TrailingIconOff rendered %d ink pixels when highlighted", offHov)
	}
}
