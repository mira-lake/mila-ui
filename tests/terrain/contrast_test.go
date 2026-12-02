package terrain_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/terrain"
	"github.com/mira-lake/mila-ui/ui/theme"
	"image"
)

func TestTerrainInteractionUsesSelectionWashAndInverseEdges(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []ui.Color{ui.Transparent, ui.Hex("#d928bc")} {
				o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast, Accent: accent}
				a := theme.NewAppearance(o)
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					tok := a.Tokens()
					s := terrainFixture(t)
					s.TopView = true
					tt := ui.NewTester(func(c *ui.Context) {
						theme.Adopt(c, a)
						ui.Column(c).Fill().Background(tok.Surface.Canvas).Children(func() {
							terrain.ActivityTerrain(c, s, terrain.ActivityTerrainOptions{Label: "Activity", Unit: "sessions", Height: 280, ReduceMotion: true})
						})
					}, 640, 370)
					stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
					if !ok {
						t.Fatal("missing terrain stage")
					}
					wash := theme.Composite(tok.Selection.SurfaceHover, tok.Surface.Subtle)
					countWash := func(img *image.RGBA) int {
						count := 0
						b := stage.Bounds
						for y := int(b.Y) + 16; y < int(b.Y+b.H)-16; y++ {
							for x := int(b.X) + 16; x < int(b.X+b.W)-16; x++ {
								p := img.RGBAAt(x, y)
								if p.R == wash.R && p.G == wash.G && p.B == wash.B {
									count++
								}
							}
						}
						return count
					}
					before := countWash(tt.Image())
					b := stage.Bounds
					fit := min((b.W-72)/24, (b.H-54)/7)
					tt.Move(b.X+b.W/2-11.5*fit, b.Y+b.H/2-3*fit)
					if after := countWash(tt.Image()); after <= before {
						t.Errorf("pointer hover did not paint the selection wash: %d -> %d pixels", before, after)
					}
					tt.Move(2, 355)
					for attempts := 0; attempts < 8 && !tt.Focused("活动地形舞台"); attempts++ {
						tt.Key(0, ui.KeyTab)
					}
					tt.Key(0, ui.KeyHome)
					img := tt.Image()
					if after := countWash(img); after <= before {
						t.Errorf("active row/column did not paint the selection wash: %d -> %d pixels", before, after)
					}
					for _, label := range []string{s.Days[0], "00:00"} {
						a, ok := tt.AccessByRole(ui.RoleText, label)
						if !ok {
							t.Fatalf("missing terrain annotation %q", label)
						}
						b := a.Bounds
						x, y := int(b.X+b.W/2), int(b.Y)
						want := tok.Border.Floating
						hasEdge := false
						for py := y - 2; py <= y+2; py++ {
							px := img.RGBAAt(x, py)
							hasEdge = hasEdge || (px.R == want.R && px.G == want.G && px.B == want.B)
						}
						if hasEdge != (tok.Mode == theme.AppearanceBlack) {
							t.Errorf("annotation %q at %v: floating border visible = %t", label, b, hasEdge)
						}
					}
				})
			}
		}
	}
}
