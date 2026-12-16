package segmented_test

import (
	"fmt"
	"image/color"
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

func TestSegmentedDisabledSelectedThumbContrastAcrossModes(t *testing.T) {
	rgbaToStyle := func(c color.RGBA) s.Color { return s.RGB(c.R, c.G, c.B) }
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				selected := ui.NewSignal("a")
				disabled := ui.NewSignal(false)
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
						segmented.Segmented(selected, []segmented.SegmentOption{
							{ID: "a", Label: "Day"},
							{ID: "b", Label: "Week"},
						}, segmented.Options{
							Label: prop.Str("Range"),
						}).Disabled(disabled)
					})
				}, testkit.WithSize(320, 100), testkit.WithMode(mode), testkit.WithHighContrast(hc), testkit.WithReduceMotion(true))

				a := radioMotionBounds(t, tt, "Day")
				b := radioMotionBounds(t, tt, "Week")
				activeSnap := tt.SnapshotRGBA()

				disabled.Set(true)
				tt.Frame()
				disImg := tt.Image()

				// Disabled selected thumb must visually soften relative to enabled.
				if testkit.ImagesEqual(activeSnap, disImg) {
					t.Fatal("disabled segmented control looks identical to enabled")
				}

				// Sample the track background (from unselected slot interior), disabled thumb
				// interior, and the rendered 1-DIP thumb border along the top edge of slot "Day".
				trackCol := rgbaToStyle(disImg.RGBAAt(int(b.X+b.W/2), int(b.Y)+4))
				thumbFillCol := rgbaToStyle(disImg.RGBAAt(int(a.X+a.W/2), int(a.Y)+4))

				bestMinRatio := 0.0
				var bestBorder s.Color
				bx := int(a.X + a.W/2)
				for dy := -1; dy <= 2; dy++ {
					py := int(a.Y) + dy
					if py < 0 || py >= disImg.Bounds().Dy() {
						continue
					}
					c := rgbaToStyle(disImg.RGBAAt(bx, py))
					rTrack := theme.ContrastRatio(c, trackCol)
					rFill := theme.ContrastRatio(c, thumbFillCol)
					m := min(rTrack, rFill)
					if m > bestMinRatio {
						bestMinRatio = m
						bestBorder = c
					}
				}
				if bestMinRatio < theme.ContrastNonText {
					t.Fatalf("disabled selected thumb border %v contrast against track %v / fill %v = %.2f, want >= %.2f",
						bestBorder, trackCol, thumbFillCol, bestMinRatio, theme.ContrastNonText)
				}
			})
		}
	}
}
