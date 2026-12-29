package link_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/link"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestLinkOwnsUnderlineInk(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceBlack, false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.DecorationColor(tok.Border.FrameFocus)).Children(func() {
			link.Link("Visible", "docs", link.Options{Underline: true})
			link.Link("Hover", "docs", link.Options{})
			link.Link("Empty", "", link.Options{Underline: true})
			link.Link("Disabled", "docs", link.Options{Underline: true}).Disabled(true)
		})
	}, testkit.WithMode(theme.AppearanceBlack), testkit.WithSize(240, 180))
	h.Frame()
	check := func(name string, ink s.Color) {
		t.Helper()
		r := h.MustAccessByRole(ui.RoleLink, name).Bounds
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			if h.CountColorIn(ui.Rect{X: r.X, Y: float32(y), W: r.W, H: 1}, ink, 2) >= int(r.W)-2 {
				return
			}
		}
		t.Errorf("%q missing underline in %v", name, ink)
	}
	check("Visible", tok.Action.InlineText)
	check("Empty", tok.Disabled.Text)
	check("Disabled", tok.Disabled.Text)
	for _, name := range []string{"Visible", "Hover"} {
		h.MustHover(name)
		h.Frame()
		check(name, tok.Action.InlineHover)
	}
}
