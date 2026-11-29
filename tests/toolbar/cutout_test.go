package toolbar_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestHoveredBadgeCutoutMatchesCompositedSurface(t *testing.T) {
	host := theme.Theme(false)
	host.SurfaceHover = ui.RGBA(20, 90, 160, .35)
	bo := badge.Options{Dot: true, ReduceMotion: true}
	var state toolbar.State
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(host)
		toolbar.Toolbar(c, &state, []toolbar.Group{{ID: "tools", Items: []toolbar.Item{{ID: "action", Label: "Action", Icon: icons.Pin(), IconBadge: &bo}}}}, toolbar.Options{ReduceMotion: true})
	}, 360, 240)

	r, ok := tt.Find("Action")
	if !ok {
		t.Fatal("missing action")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	pixels := append([]byte(nil), tt.Image().Pix...)
	tok := theme.TokensFor(host)
	bo.CutoutColor = theme.Composite(tok.Surface.Hover, tok.Surface.Canvas)
	tt.Frame()
	if !bytes.Equal(pixels, tt.Image().Pix) {
		t.Error("automatic ring differs from explicit composited color")
	}
}
