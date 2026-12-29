package commandpalette_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPaletteMarkAncestorDirection(t *testing.T) {
	st := commandpalette.State{Open: ui.NewSignal(true)}
	var parent ui.Element
	h := testkit.New(t, func() {
		parent = ui.Column().Style(s.Size(s.Fill))
		parent.Children(func() {
			commandpalette.Palette(&st, []commandpalette.Item{{ID: "a", Label: "Alpha"}}, commandpalette.Options{})
		})
	}, testkit.WithSize(820, 510), testkit.WithReduceMotion(true), testkit.WithMode(theme.AppearanceBlack))
	h.SettleFrames(3)

	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
		parent.Direction(dir)
		h.SettleFrames(3)
		r := h.MustAccessByRole(ui.RoleListItem, "Alpha").Bounds

		want := testkit.ColorFromStyle(h.Tokens().Peek().Selection.Mark)
		x := int(r.X) + 4
		if dir == ui.RightToLeft {
			x = int(r.X+r.W) - 5
		}
		if got := h.Image().RGBAAt(x, int(r.Y+20)); got != want {
			t.Fatalf("%v leading mark at %d in %v = %v, want %v", dir, x, r, got, want)
		}

	}
}
