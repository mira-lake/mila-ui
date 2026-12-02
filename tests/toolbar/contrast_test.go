package toolbar_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
	"math"
	"time"
)

func TestToolbarThumbContrastDuringTravel(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []ui.Color{ui.Transparent, ui.Hex("#d928bc")} {
				o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast, Accent: accent}
				a := theme.NewAppearance(o)
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					tok := a.Tokens()
					on := false
					const label = "Setting"
					const thumbDiameter = 16
					tt := ui.NewTester(func(c *ui.Context) {
						theme.Adopt(c, a)
						ui.Column(c).Fill().Padding(10).Background(tok.Surface.Canvas).Children(func() {
							toolbar.Toolbar(c, nil, []toolbar.Group{{Items: []toolbar.Item{{ID: "setting", Label: label, Checked: &on, Switch: true}}}}, toolbar.Options{Width: 160})
						})
					}, 200, 90)
					row := mustAccess(t, tt, ui.RoleSwitch, label).Bounds
					const trackWidth, trackHeight = 36, 20
					padding := a.Theme.Space(3)
					r := ui.Rect{X: row.X + row.W - padding - trackWidth, Y: row.Y + (row.H-trackHeight)/2, W: trackWidth, H: trackHeight}
					y := int(r.Y + r.H/2)
					check := func(pos float32) {
						t.Helper()
						img := tt.Image()
						x := r.X + 2 + thumbDiameter/2 + pos*(r.W-thumbDiameter-4)
						trackX := r.X + r.W - 5
						if pos >= .5 {
							trackX = r.X + 4
						}
						under, thumb := img.RGBAAt(int(trackX), y), img.RGBAAt(int(x), y)
						want := theme.Composite(tok.Surface.Inset.Mix(tok.Selection.Track, pos), tok.Surface.Canvas)
						delta := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
						if delta(under.R, want.R)+delta(under.G, want.G)+delta(under.B, want.B) > 5 {
							t.Errorf("travel %.2f: sampled track %v, want %v", pos, under, want)
						}
						ratio := theme.ContrastRatio(ui.RGB(thumb.R, thumb.G, thumb.B), ui.RGB(under.R, under.G, under.B))
						if ratio < theme.ContrastNonText-.04 {
							t.Errorf("travel %.2f: thumb contrast %.2f (thumb %v, track %v)", pos, ratio, thumb, under)
						}
					}
					check(0)
					on = true
					tt.Frame()
					duration := 140 * time.Millisecond
					var elapsed time.Duration
					for _, pos := range []float32{.1, .2, .25, .3, .4, .5, .55, .6, .7, .75, .8, .9, 1} {
						// Invert the ease-out curve to sample a specific spatial position.
						at := time.Duration(float64(duration) * (1 - math.Cbrt(1-float64(pos))))
						tt.Advance(at - elapsed)
						tt.Frame()
						check(pos)
						elapsed = at
					}
				})
			}
		}
	}
}
