package menubar_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoveredBadgeCutoutMatchesCompositedSurface(t *testing.T) {
	host := theme.Theme(false)
	host.SurfaceHover = s.RGBA(20, 90, 160, .35)
	bo := ui.NewSignal(badge.Item{Dot: true})
	open := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Current().SetTheme(host)
		menubar.MenuBar(open, func() []menubar.MenuBarMenu {
			cur := bo.Get()
			return []menubar.MenuBarMenu{{ID: "action", Label: "Action", Icon: icons.Pin(), IconBadge: &cur}}
		}, menubar.Options{})
	}, testkit.WithSize(360, 240), testkit.WithReduceMotion(true))
	tt := h.Tester

	r, ok := tt.Find("Action")
	if !ok {
		t.Fatal("missing action")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	pixels := append([]byte(nil), tt.Image().Pix...)
	tok := theme.TokensFor(host)
	next := bo.Peek()
	next.CutoutColor = theme.Composite(tok.Surface.Hover, host.Background)
	bo.Set(next)
	tt.Frame()
	if !bytes.Equal(pixels, tt.Image().Pix) {
		t.Error("automatic ring differs from explicit composited color")
	}
}
