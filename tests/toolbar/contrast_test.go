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
					check := func(pos, colorPos float32) {
						t.Helper()
						img := tt.Image()
						colorPos = max(float32(0), min(1, colorPos))
						visualPos := max(float32(-0.14), min(1.14, pos))
						x := r.X + 2 + thumbDiameter/2 + visualPos*(r.W-thumbDiameter-4)
						trackX := int(r.X + r.W - 5)
						if visualPos >= .5 {
							trackX = int(r.X + 4)
						}
						thumb := img.RGBAAt(int(x), y)
						offTrack, onTrack := tok.Surface.Inset, tok.Action.Primary
						if tok.Mode == theme.AppearanceBlack {
							offTrack, onTrack = tok.Selection.Surface, tok.Text.Primary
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
					for _, ms := range []int{20, 40, 60, 75, 85, 95, 110, 140, 180, 260, 450} {
						target := start.Add(time.Duration(ms) * time.Millisecond)
						if dt := target.Sub(h.Now()); dt > 0 {
							tt.Advance(dt)
						}
						elapsed := h.Now().Sub(start)
						check(float32(thumbSpring.Progress(elapsed)), float32(colorSpring.Progress(elapsed)))
					}
				})
			}
		}
	}
}

func TestToolbarInlineSwitchOLEDMatchesSharedPalette(t *testing.T) {
	for _, highContrast := range []bool{false, true} {
		t.Run(fmt.Sprintf("hc=%t", highContrast), func(t *testing.T) {
			onSig := ui.NewSignal(true)
			offSig := ui.NewSignal(false)
			disSig := ui.NewSignal(true)
			o := theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: highContrast}
			h := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill, s.Fill),
					s.Padding(12),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{
						{ID: "on", Label: "Active", Checked: onSig, Switch: true},
						{ID: "off", Label: "Idle", Checked: offSig, Switch: true},
						{ID: "dis", Label: "Locked", Checked: disSig, Switch: true, Disabled: true},
					}}}, toolbar.Options{Width: 420})
				})
			}, testkit.WithSize(460, 96), testkit.WithAppearanceOptions(o), testkit.WithHighContrast(highContrast), testkit.WithReduceMotion(true))
			tok := h.Tokens().Peek()
			img := h.Image()
			rgba := func(c s.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255} }

			const trackW, trackH = float32(36), float32(20)
			padding := tok.Native.Space(3)
			trackRect := func(label string) ui.Rect {
				row := mustAccess(t, h.Tester, ui.RoleSwitch, label).Bounds
				return ui.Rect{X: row.X + row.W - padding - trackW, Y: row.Y + (row.H-trackH)/2, W: trackW, H: trackH}
			}

			onR := trackRect("Active")
			offR := trackRect("Idle")
			disR := trackRect("Locked")

			if got := img.RGBAAt(int(onR.X+8), int(onR.Y+trackH/2)); got != rgba(tok.Selection.ControlFill) {
				t.Fatalf("OLED toolbar ON track = %v, want %v", got, rgba(tok.Selection.ControlFill))
			}
			if got := img.RGBAAt(int(onR.X+trackW-10), int(onR.Y+trackH/2)); got != rgba(tok.Border.Hairline) {
				t.Fatalf("OLED toolbar ON thumb = %v, want %v", got, rgba(tok.Border.Hairline))
			}
			if got := img.RGBAAt(int(offR.X+trackW-8), int(offR.Y+trackH/2)); got != rgba(tok.Selection.Surface) {
				t.Fatalf("OLED toolbar OFF track = %v, want %v", got, rgba(tok.Selection.Surface))
			}
			if got := img.RGBAAt(int(offR.X+10), int(offR.Y+trackH/2)); got != rgba(tok.Text.Muted) {
				t.Fatalf("OLED toolbar OFF thumb = %v, want %v", got, rgba(tok.Text.Muted))
			}
			if got := img.RGBAAt(int(disR.X+8), int(disR.Y+trackH/2)); got != rgba(tok.Disabled.Surface) {
				t.Fatalf("OLED toolbar disabled track = %v, want %v", got, rgba(tok.Disabled.Surface))
			}
			if got := img.RGBAAt(int(disR.X+trackW-10), int(disR.Y+trackH/2)); got != rgba(tok.Disabled.Icon) {
				t.Fatalf("OLED toolbar disabled thumb = %v, want %v", got, rgba(tok.Disabled.Icon))
			}
		})
	}
}
