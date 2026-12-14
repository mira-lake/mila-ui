package segmented_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSegmentedDisabledFaceAndSizeProportions(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			selected := ui.NewSignal("a")
			disabled := ui.NewSignal(false)
			size := ui.NewSignal(button.Small)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
					ui.DynamicOn(size.Get, func(sz button.Size) {
						segmented.Segmented(selected, []segmented.SegmentOption{
							{ID: "a", Label: "Day"},
							{ID: "b", Label: "Week"},
						}, segmented.Options{
							Label: prop.Str("Range"),
							Size:  sz,
						}).Disabled(disabled)
					})
				})
			}, testkit.WithSize(400, 100), testkit.WithMode(mode), testkit.WithReduceMotion(true))

			small := radioMotionBounds(t, tt, "Day")
			size.Set(button.Large)
			tt.Frame()
			large := radioMotionBounds(t, tt, "Day")
			if large.H-small.H < 15 || large.W-small.W < 15 {
				t.Fatalf("size changed only one axis: small=%+v large=%+v", small, large)
			}
			img := tt.Image()
			before := img.RGBAAt(int(large.X+large.W/2), int(large.Y)+5)
			disabled.Set(true)
			tt.Frame()
			after := tt.Image().RGBAAt(int(large.X+large.W/2), int(large.Y)+5)
			if before == after {
				t.Fatal("selected face stayed fully active when disabled")
			}
			info := tt.MustAccessByRole(ui.RoleRadio, "Day")
			if !info.Checked || !info.Disabled {
				t.Fatal("dimmed face lost checked or disabled semantics")
			}
			tt.Click("Week")
			if selected.Peek() != "a" {
				t.Fatal("disabled group accepted input")
			}
		})
	}
}
