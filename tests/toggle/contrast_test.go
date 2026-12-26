package toggle_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchThumbContrastDuringTravel(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []s.Color{s.Transparent, s.Hex("#d928bc")} {
				o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast, Accent: accent}
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					on := ui.NewSignal(false)
					const label = "Setting"
					const thumbDiameter = 20
					h := testkit.New(t, func() {
						tokens := theme.TokensOf()
						ui.Box().Style(
							s.Width(s.Fill),
							s.Height(s.Fill),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
						).Children(func() {
							toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str(label)})
						})
					}, testkit.WithSize(120, 80), testkit.WithAppearanceOptions(o), testkit.WithHighContrast(highContrast))
					tok := h.Tokens().Peek()
					r := switchAccess(t, h, label).Bounds
					y := int(r.Y + r.H/2)
					check := func(pos, colorPos float32) {
						t.Helper()
						img := h.Image()
						colorPos = max(float32(0), min(float32(1), colorPos))
						visualPos := max(float32(-0.14), min(float32(1.14), pos))
						x := r.X + 2 + thumbDiameter/2 + visualPos*(r.W-thumbDiameter-4)
						trackX := r.X + r.W - 5
						if visualPos >= .5 {
							trackX = r.X + 4
						}
						under, thumb := img.RGBAAt(int(trackX), y), img.RGBAAt(int(x), y)
						offTrack, onTrack := tok.Surface.Inset, tok.Action.Primary
						if tok.Mode == theme.AppearanceBlack {
							offTrack, onTrack = tok.Selection.Surface, tok.Text.Primary
						}
						want := theme.Composite(offTrack.Mix(onTrack, colorPos), tok.Surface.Canvas)
						delta := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
						if delta(under.R, want.R)+delta(under.G, want.G)+delta(under.B, want.B) > 5 {
							t.Errorf("travel %.2f (color %.2f): sampled track %v, want %v", pos, colorPos, under, want)
						}
						ratio := theme.ContrastRatio(s.RGB(thumb.R, thumb.G, thumb.B), s.RGB(under.R, under.G, under.B))
						if ratio < theme.ContrastNonText-.04 {
							t.Errorf("travel %.2f (color %.2f): thumb contrast %.2f (thumb %v, track %v)", pos, colorPos, ratio, thumb, under)
						}
					}
					check(0, 0)
					start := h.Now()
					on.Set(true)
					thumbSpring := ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.44, Precision: 0.003}
					colorSpring := ui.SpringOptions{Duration: theme.DurationSlow, Bounce: 0, Precision: 0.003}
					var seenBelowMid, seenAboveMid bool
					for _, at := range []time.Duration{
						20 * time.Millisecond,
						40 * time.Millisecond,
						60 * time.Millisecond,
						75 * time.Millisecond,
						85 * time.Millisecond,
						95 * time.Millisecond,
						110 * time.Millisecond,
						140 * time.Millisecond,
						180 * time.Millisecond,
						260 * time.Millisecond,
						450 * time.Millisecond,
					} {
						if step := start.Add(at).Sub(h.Now()); step > 0 {
							h.Advance(step)
						}
						elapsed := h.Now().Sub(start)
						pos := float32(thumbSpring.Progress(elapsed))
						colorPos := float32(colorSpring.Progress(elapsed))
						if colorPos >= 0.35 && colorPos < 0.5 {
							seenBelowMid = true
						}
						if colorPos >= 0.5 && colorPos <= 0.65 {
							seenAboveMid = true
						}
						check(pos, colorPos)
					}
					if !seenBelowMid || !seenAboveMid {
						t.Fatalf("midpoint coverage incomplete: below=%v above=%v", seenBelowMid, seenAboveMid)
					}
				})
			}
		}
	}
}
