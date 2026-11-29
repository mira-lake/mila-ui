package menu_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoveredBadgeCutoutMatchesCompositedSurface(t *testing.T) {
	host := theme.Theme(false)
	host.SurfaceHover = ui.RGBA(20, 90, 160, .35)
	bo := badge.Options{Dot: true, ReduceMotion: true}
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(host)
		menu.DropdownMenu(c, &open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "action", Label: "Action", Icon: icons.Pin(), IconBadge: &bo}}}}, menu.Options{Label: "Menu", OnAction: func(string) {}})
	}, 360, 240)
	menuClick(t, tt, "Menu")
	r, ok := tt.Find("Action")
	if !ok {
		t.Fatal("missing action")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	pixels := append([]byte(nil), tt.Image().Pix...)
	tok := theme.TokensFor(host)
	bo.CutoutColor = theme.Composite(tok.Surface.Hover, tok.Surface.Overlay)
	tt.Frame()
	if !bytes.Equal(pixels, tt.Image().Pix) {
		t.Error("automatic ring differs from explicit composited color")
	}
}
