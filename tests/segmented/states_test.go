package segmented_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSegmentedDisabledFaceAndSizeProportions(t *testing.T) {
	for _, dark := range []bool{false, true} {
		selected, disabled, size := "a", false, button.Small
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Fill().Padding(16).Children(func() {
				segmented.Segmented(c, &selected, []segmented.SegmentOption{{ID: "a", Label: "Day"}, {ID: "b", Label: "Week"}}, segmented.SegmentedOptions{Label: "Range", Disabled: disabled, Size: size, ReduceMotion: true})
			})
		}, 400, 100)
		small := radioMotionBounds(t, tt, "Day")
		size = button.Large
		tt.Frame()
		large := radioMotionBounds(t, tt, "Day")
		if large.H-small.H < 15 || large.W-small.W < 15 {
			t.Fatalf("size changed only one axis: small=%+v large=%+v", small, large)
		}
		img := tt.Image()
		before := img.RGBAAt(int(large.X+large.W/2), int(large.Y)+5)
		disabled = true
		tt.Frame()
		after := tt.Image().RGBAAt(int(large.X+large.W/2), int(large.Y)+5)
		if before == after {
			t.Fatal("selected face stayed fully active when disabled")
		}
		info, _ := tt.AccessByRole(ui.RoleRadio, "Day")
		if !info.Checked || !info.Disabled {
			t.Fatal("dimmed face lost checked or disabled semantics")
		}
		if err := tt.Click("Week"); err != nil {
			t.Fatal(err)
		}
		if selected != "a" {
			t.Fatal("disabled group accepted input")
		}
	}
}
