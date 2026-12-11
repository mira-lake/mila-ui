package toolbar_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarThumbContrastDuringTravel(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []s.Color{s.Transparent, s.Hex("#d928bc")} {
				o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast, Accent: accent}
				a := theme.NewAppearance(o)
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					on := ui.NewSignal(false)
					const label = "Setting"
					const thumbDiameter = 16
					h := testkit.New(t, func() {
						tokens := theme.TokensOf()
						ui.Column().Style(
							s.Size(s.Fill, s.Fill),
							s.Padding(10),
							s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
						).Children(func() {
							toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{{ID: "setting", Label: label, Checked: on, Switch: true}}}}, toolbar.Options{Width: 160})
						})
					}, testkit.WithSize(200, 90), testkit.WithAppearanceOptions(o), testkit.WithHighContrast(highContrast))
					tok := h.Tokens().Peek()
					tt := h.Tester
					row := mustAccess(t, tt, ui.RoleSwitch, label).Bounds
					const trackWidth, trackHeight = 36, 20
					padding := a.Theme.Space(3)
					r := ui.Rect{X: row.X + row.W - padding - trackWidth, Y: row.Y + (row.H-trackHeight)/2, W: trackWidth, H: trackHeight}
					y := int(r.Y + r.H/2)
					check := func(pos float32) {
						t.Helper()
						img := tt.Image()
						colorPos := max(float32(0), min(1, pos))
						visualPos := max(float32(-0.14), min(1.14, pos))
						x := r.X + 2 + thumbDiameter/2 + visualPos*(r.W-thumbDiameter-4)
						trackX := int(r.X + r.W - 5)
						if pos >= .5 {
							trackX = int(r.X + 4)
						}
						thumb := img.RGBAAt(int(x), y)
						offTrack, onTrack := tok.Surface.Inset, tok.Action.Primary
						if tok.Mode == theme.AppearanceBlack {
							offTrack, onTrack = tok.Surface.Canvas, tok.Text.Primary
						}
						want := theme.Composite(offTrack.Mix(onTrack, colorPos), tok.Surface.Canvas)
						delta := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
						// Sample the flat fill beside the thumb, clear of the rim and its moving shadow.
						var under color.RGBA
						best := 3 * 255
						for sampleY := y - 5; sampleY <= y+5; sampleY++ {
							pixel := img.RGBAAt(trackX, sampleY)
							distance := delta(pixel.R, want.R) + delta(pixel.G, want.G) + delta(pixel.B, want.B)
							if distance < best {
								under, best = pixel, distance
							}
						}
						if best > 5 {
							t.Errorf("travel %.2f: sampled track %v, want %v", pos, under, want)
						}
						ratio := theme.ContrastRatio(s.RGB(thumb.R, thumb.G, thumb.B), s.RGB(under.R, under.G, under.B))
						if ratio < theme.ContrastNonText-.04 {
							t.Errorf("travel %.2f: thumb contrast %.2f (thumb %v, track %v)", pos, ratio, thumb, under)
						}
					}
					check(0)
					start := h.Now()
					on.Set(true)
					spring := ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.44, Precision: 0.003}
					for _, ms := range []int{20, 40, 60, 75, 85, 95, 110, 140, 180, 260, 450} {
						target := start.Add(time.Duration(ms) * time.Millisecond)
						if dt := target.Sub(h.Now()); dt > 0 {
							tt.Advance(dt)
						}
						check(float32(spring.Progress(h.Now().Sub(start))))
					}
				})
			}
		}
	}
}
