package contextmeter_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestContextUsagePixelEdgesAndTinySpans(t *testing.T) {
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("scale-%g-dark-%t", scale, dark), func(t *testing.T) {
				mode := theme.AppearanceLight
				if dark {
					mode = theme.AppearanceDark
				}
				values := []float64{43900, 15600, 54000, 3500, 400}
				buffer := contextmeter.ContextAmount{Known: true, Amount: 33000}
				v := contextmeter.ContextSnapshot{
					Used:                 contextmeter.ContextAmount{Known: true, Amount: 117400},
					Window:               contextmeter.ContextAmount{Known: true, Amount: 786400},
					Remaining:            contextmeter.ContextAmount{Known: true, Amount: 636000},
					Buffer:               &buffer,
					CategoriesComparable: true,
				}
				for i, value := range values {
					v.Categories = append(v.Categories, contextmeter.ContextCategory{ID: fmt.Sprint(i), Name: fmt.Sprint("Category ", i), Value: contextmeter.ContextAmount{Known: true, Amount: value}, Color: meterui.UsageColor(nil, i)})
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(360), s.Padding(0.375), s.Background(s.Palette.Surface)).Children(func() {
						contextmeter.ContextUsage(snapConst(v), nil)
					})
				}, testkit.WithSize(500, 400), testkit.WithMode(mode))
				tt := h.Tester
				tt.SetScale(scale)
				tt.Advance(time.Second)
				mNode, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 14.9% · 117.4k / 786.4k")
				if !ok {
					t.Fatal("missing context track")
				}
				b := mNode.Bounds
				img := tt.Image()
				y := int((b.Y + b.H/2) * scale)
				// Gutters reveal the summary band, not the outer card surface.
				background := img.RGBAAt(int((b.X+4)*scale), int((b.Y-2)*scale))
				reservedStart := int(math.Round(float64((b.X + b.W*float32(1-buffer.Amount/v.Window.Amount)) * scale)))
				gap, gaps := 0, 0
				for x := int((b.X + 4) * scale); x < int((b.X+b.W-4)*scale); x++ {
					r, g, bl, _ := img.At(x, y).RGBA()
					blank := uint8(r>>8) == background.R && uint8(g>>8) == background.G && uint8(bl>>8) == background.B
					if !blank {
						for yy := int(math.Round(float64(b.Y * scale))); yy < int(math.Round(float64((b.Y+b.H)*scale))); yy++ {
							rr, gg, bb, _ := img.At(x, yy).RGBA()
							if x >= reservedStart {
								// A reserve is intentionally textured. Its entire
								// vertical footprint still shares the rail edges.
								if uint8(rr>>8) == background.R && uint8(gg>>8) == background.G && uint8(bb>>8) == background.B {
									t.Fatalf("reserved span lost height at pixel (%d, %d)", x, yy)
								}
							} else if rr != r || gg != g || bb != bl {
								t.Fatalf("span edge changes height at pixel (%d, %d)", x, yy)
							}
						}
					}
					if blank {
						gap++
					} else if gap > 0 {
						want := int(math.Round(float64(scale)))
						if gap != want {
							t.Fatalf("gutter is %d device pixels, want %d; tiny spans must not add empty gutters", gap, want)
						}
						gaps++
						gap = 0
					}
				}
				if gaps < 3 {
					t.Fatal("visible categories lost their separating gutters")
				}
				testkit.UsageEvidence(t, fmt.Sprintf("context-edge-%g-%t", scale, dark), img)
			})
		}
	}
}
