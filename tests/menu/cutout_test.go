package menu_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoveredBadgeCutoutMatchesCompositedSurface(t *testing.T) {
	host := theme.Theme(false)
	host.SurfaceHover = s.RGBA(20, 90, 160, .35)
	bo := ui.NewSignal(badge.Item{Dot: true})
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Current().SetTheme(host)
		menu.DropdownMenu(open, func() []menu.MenuGroup {
			opt := bo.Get()
			return []menu.MenuGroup{{Items: []menu.Entry{{ID: "action", Label: "Action", Icon: icons.Pin(), IconBadge: &opt}}}}
		}, menu.Options{Label: prop.Str("Menu"), OnAction: func(string) {}})
	}, testkit.WithSize(360, 240), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt := h.Tester
	menuClick(t, tt, "Menu")
	r, ok := tt.Find("Action")
	if !ok {
		t.Fatal("missing action")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	pixels := append([]byte(nil), tt.Image().Pix...)
	tok := theme.TokensFor(host)
	next := bo.Peek()
	next.CutoutColor = theme.Composite(tok.Surface.Hover, tok.Surface.Overlay)
	bo.Set(next)
	tt.Frame()
	if !bytes.Equal(pixels, tt.Image().Pix) {
		t.Error("automatic ring differs from explicit composited color")
	}
}

func TestMenuIdentityDetailAndCutout(t *testing.T) {
	cutout := ui.NewSignal(s.RGB(255, 0, 0))
	tt := testkit.New(t, func() {
		menu.DropdownMenu(ui.NewSignal(false), menuChoices(), menu.Options{Label: prop.Str("Account"), TriggerIdentity: func() *menu.MenuIdentity {
			return &menu.MenuIdentity{Detail: "Workspace", Avatar: badge.AvatarItem{Name: "Sam", Presence: badge.PresenceOnline, CutoutColor: cutout.Get()}}
		}})
	}, testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	if got := menuAccess(t, tt, ui.RoleMenuButton, "Account").Description; got != "Workspace" {
		t.Errorf("description %q", got)
	}
	pixels := bytes.Clone(tt.Image().Pix)
	cutout.Set(s.RGB(0, 255, 0))
	tt.Frame()
	if bytes.Equal(pixels, tt.Image().Pix) {
		t.Error("avatar ignored explicit cutout")
	}
}

func TestMenuBusyIdentityCutout(t *testing.T) {
	for _, selected := range []bool{false, true} {
		cutout := ui.NewSignal(s.Color{})
		host := theme.Theme(false)
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(host)
			menu.DropdownMenu(ui.NewSignal(false), menuChoices(), menu.Options{
				Label:   prop.Str("Account"),
				Trigger: button.Options{Style: button.Style{Busy: prop.True, Selected: func() bool { return selected }}},
				TriggerIdentity: func() *menu.MenuIdentity {
					return &menu.MenuIdentity{Name: "Team", Avatar: badge.AvatarItem{Presence: badge.PresenceOnline, CutoutColor: cutout.Get()}}
				},
			})
		}, testkit.WithoutTheme(), testkit.WithReduceMotion(true)).Tester
		tt.MoveTo(menuAccess(t, tt, ui.RoleMenuButton, "Account").Bounds.Center())
		tt.Frame()
		pixels := bytes.Clone(tt.Image().Pix)
		tok := theme.TokensFor(host)
		expected := tok.Action.Secondary
		if selected {
			expected = tok.Selection.Surface
		}
		cutout.Set(expected)
		tt.Frame()
		if !bytes.Equal(pixels, tt.Image().Pix) {
			t.Errorf("busy identity ring differs from resting face, selected=%t", selected)
		}
	}
}
