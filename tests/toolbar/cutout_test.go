package toolbar_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestHoveredBadgeCutoutMatchesCompositedSurface(t *testing.T) {
	host := theme.Theme(false)
	host.SurfaceHover = s.RGBA(20, 90, 160, .35)
	bo := ui.NewSignal(badge.Item{Dot: true})
	var state toolbar.State
	h := testkit.New(t, func() {
		ui.Current().SetTheme(host)
		toolbar.Toolbar(&state, func() []toolbar.Group {
			cur := bo.Get()
			return []toolbar.Group{{ID: "tools", Items: []toolbar.Item{{ID: "action", Label: "Action", Icon: icons.Pin(), IconBadge: &cur}}}}
		}, toolbar.Options{ReduceMotion: true})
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
	next.CutoutColor = theme.Composite(tok.Surface.Hover, tok.Surface.Canvas)
	bo.Set(next)
	tt.Frame()
	if !bytes.Equal(pixels, tt.Image().Pix) {
		t.Error("automatic ring differs from explicit composited color")
	}
}
