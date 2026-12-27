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
		}, toolbar.Options{})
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

func TestToolbarActionBadgeSurfaces(t *testing.T) {
	for _, danger := range []bool{false, true} {
		host := theme.Theme(true)
		tok := theme.TokensFor(host)
		bo := ui.NewSignal(badge.Item{Dot: true})
		h := testkit.New(t, func() {
			ui.Current().SetTheme(host)
			toolbar.Toolbar(nil, func() []toolbar.Group {
				cur := bo.Get()
				return []toolbar.Group{{Items: []toolbar.Item{{Label: "Action", Icon: icons.Pin(), ShowLabel: true, Danger: danger, IconBadge: &cur}}}}
			}, toolbar.Options{})
		}, testkit.WithSize(360, 240), testkit.WithReduceMotion(true))
		tt := h.Tester
		r := mustAccess(t, tt, ui.RoleButton, "Action").Bounds.Center()
		colors := []s.Color{s.Transparent, tok.Action.GhostHover, tok.Action.GhostPressed}
		if danger {
			colors = []s.Color{tok.Action.DangerSurface, tok.Action.DangerSurfaceHover, tok.Action.DangerSurfacePressed}
		}
		for i, fill := range colors {
			if i == 1 {
				tt.MoveTo(r)
			} else if i == 2 {
				tt.Press(r, 0)
			}
			tt.Frame()
			before := bytes.Clone(tt.Image().Pix)
			bo.Set(badge.Item{Dot: true, CutoutColor: theme.Composite(fill, tok.Surface.Canvas)})
			tt.Frame()
			if !bytes.Equal(tt.Image().Pix, before) {
				t.Errorf("danger=%t state=%d wrong ring", danger, i)
			}
			bo.Set(badge.Item{Dot: true})
			tt.Frame()
		}
	}
}
