package menubar_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoveredBadgeCutoutMatchesCompositedSurface(t *testing.T) {
	host := theme.Theme(false)
	host.SurfaceHover = ui.RGBA(20, 90, 160, .35)
	bo := badge.Options{Dot: true, ReduceMotion: true}
	open := ""
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(host)
		menubar.MenuBar(c, &open, []menubar.MenuBarMenu{{ID: "action", Label: "Action", Icon: icons.Pin(), IconBadge: &bo}}, menubar.Options{})
	}, 360, 240)

	r, ok := tt.Find("Action")
	if !ok {
		t.Fatal("missing action")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	pixels := append([]byte(nil), tt.Image().Pix...)
	tok := theme.TokensFor(host)
	bo.CutoutColor = theme.Composite(tok.Surface.Hover, host.Background)
	tt.Frame()
	if !bytes.Equal(pixels, tt.Image().Pix) {
		t.Error("automatic ring differs from explicit composited color")
	}
}
