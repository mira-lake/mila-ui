package pathpicker_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDialogAnchorAndLiveCorners(t *testing.T) {
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	open := ui.NewSignal(true)
	var anchor ui.Element
	opts := theme.AppearanceOptions{Radius: theme.RadiusSharp, PanelMaterial: theme.PanelSolid}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			anchor = pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{Options: pathpicker.Options{
				OnLoadDirectory: newFakeFS().load(st),
			}})
		})
	}, testkit.WithSize(820, 620), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		h.SetDirection(dir)
		var sharp color.RGBA
		for i, radius := range []theme.RadiusStyle{theme.RadiusSharp, theme.RadiusSoft, theme.RadiusSharp} {
			opts.Radius = radius
			h.SetAppearanceOptions(opts)
			h.Frame()
			a := anchor.LayoutBounds()
			panel, ok := h.AccessByRole(ui.RoleDialog, "")
			b := panel.Bounds
			if !ok || b.W <= 0 || b.H <= 0 || !open.Peek() || (dir == ui.LeftToRight && a.X != 0) || (dir == ui.RightToLeft && a.X+a.W != 820) {
				t.Fatalf("%v: dialog %v, anchor %v", dir, b, a)
			}
			corner := h.Image().RGBAAt(int(b.X)+1, int(b.Y)+1)
			if i == 0 {
				sharp = corner
			} else if (sharp == corner) != (radius == theme.RadiusSharp) {
				t.Fatalf("%v: %v panel corner %v, sharp %v", dir, radius, corner, sharp)
			}
		}
	}
}
