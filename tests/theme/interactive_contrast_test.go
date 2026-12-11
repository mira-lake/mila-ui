package theme_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var interactiveSeeds = []s.Color{
	s.Hex("#EDEDEF"), s.Hex("#71C1F7"), s.Hex("#242F3D"),
	s.Hex("#000000"), s.Hex("#FFFFFF"), s.Hex("#010101"),
	s.Hex("#FEFEFE"), s.Hex("#767676"), s.Hex("#808080"),
}

func TestInteractiveContrastAcrossPresets(t *testing.T) {
	for _, opts := range allPresetCombos() {
		if opts.HighContrastDiff {
			continue
		}
		for _, material := range []theme.PanelMaterial{theme.PanelSolid, theme.PanelTranslucent} {
			opts.PanelMaterial = material
			for _, accent := range append([]s.Color{{}, theme.NewAppearance(opts).Theme.Accent}, interactiveSeeds...) {
				opts.Accent = accent
				t.Run(fmt.Sprintf("%s/material=%d/accent=%s", comboName(opts), material, theme.FormatHex(accent)), func(t *testing.T) {
					app := theme.NewAppearance(opts)
					tok := app.Tokens()
					surf := tok.Surface
					bases := []s.Color{surf.Canvas, surf.Subtle, surf.Base, surf.Inset, surf.Raised, theme.Composite(surf.Overlay, surf.Canvas)}
					floor := theme.ContrastNonText
					if opts.HighContrast {
						floor = theme.ContrastNormalText
					}

					a := tok.Action
					action := [3]s.Color{a.Primary, a.PrimaryHover, a.PrimaryPressed}
					direction := checkStateGroup(t, action, a.OnPrimary)
					if (theme.RelativeLuminance(a.Primary) >= .4 && direction >= 0) ||
						(theme.RelativeLuminance(a.Primary) < .04 && direction <= 0) {
						t.Fatalf("unexpected primary state direction: %v", action)
					}
					if action != [3]s.Color{app.Theme.Accent, app.Theme.AccentHover, app.Theme.AccentPressed} || a.OnPrimary != app.Theme.AccentText {
						t.Fatalf("native and token primary states differ: %v, ink %v", action, a.OnPrimary)
					}
					boundaryFills := action[:]
					boundaryFloor := floor
					if accent.A == 0 && nativeWhiteCobalt(tok) {
						if a.OnPrimary != s.Hex("#FFFFFF") || direction >= 0 {
							t.Fatalf("native cobalt must use white ink and darker shades, got %v with %v", action, a.OnPrimary)
						}
						// Native cobalt buttons use a painted perimeter wherever
						// their authored fill is too close to the surround.
						boundaryFloor = theme.ContrastNonText
						if tok.Mode != theme.AppearanceBlack || opts.HighContrast {
							boundaryFills = action[:1]
						}
					}
					for _, fill := range boundaryFills {
						for _, bg := range bases {
							checkInk(t, "primary boundary", fill, bg, boundaryFloor)
						}
					}

					floatingTextFloor := theme.ContrastNormalText
					if material == theme.PanelTranslucent {
						if (surf.Overlay.A == 255) != (tok.Mode == theme.AppearanceBlack) {
							t.Fatalf("unexpected %s panel opacity %d", tok.Mode, surf.Overlay.A)
						}
						if opts.HighContrast && tok.Mode == theme.AppearanceDark {
							floatingTextFloor = theme.ContrastAAA
						}
					}
					for _, host := range []s.Color{s.Hex("#000000"), s.Hex("#FFFFFF")} {
						bg := theme.Composite(surf.Overlay, host)
						bases = append(bases, bg)
						for _, ink := range []s.Color{tok.Text.Primary, tok.Text.Secondary, tok.Text.Tertiary, tok.Text.Muted} {
							checkInk(t, "floating text", ink, bg, floatingTextFloor)
						}
						checkInk(t, "floating faint ink", tok.Text.Faint, bg, floor)
						checkInk(t, "floating selection text", tok.Selection.Text, theme.Composite(tok.Selection.SurfacePressed, bg), floatingTextFloor)
						for _, tone := range []theme.Tone{tok.Status.Neutral, tok.Status.Danger, tok.Status.Info, tok.Accent.Brand, tok.Accent.Green} {
							checkInk(t, "floating quiet text", tone.Text, theme.Composite(tone.SurfacePressed, bg), theme.ContrastNormalText)
						}
					}
					sel := tok.Selection
					for _, bg := range bases {
						for _, face := range []s.Color{sel.Surface, sel.SurfaceHover, sel.SurfacePressed} {
							wash := theme.Composite(face, bg)
							checkInk(t, "selection border", sel.Border, wash, floor)
							checkInk(t, "selection mark", sel.Mark, wash, floor)
							checkInk(t, "selection text", sel.Text, wash, theme.ContrastNormalText)
						}
					}

					for _, seed := range interactiveSeeds {
						tone := tok.ToneFromSeed(seed)
						fills := [3]s.Color{tone.Fill, tone.FillHover, tone.FillPressed}
						direction := checkStateGroup(t, fills, tone.OnFill)
						if tone.Fill != seed ||
							(theme.RelativeLuminance(seed) >= .4 && direction >= 0) ||
							(theme.RelativeLuminance(seed) < .04 && direction <= 0) {
							t.Fatalf("unexpected solid ramp for %s: %v", theme.FormatHex(seed), fills)
						}
						for _, bg := range bases {
							for _, face := range []s.Color{tone.Surface, tone.SurfaceHover, tone.SurfacePressed} {
								wash := theme.Composite(face, bg)
								checkInk(t, "seeded quiet mark", tone.Mark, wash, theme.ContrastNonText)
								checkInk(t, "seeded quiet text", tone.Text, wash, theme.ContrastNormalText)
							}
						}
						brightOverlay := theme.Composite(surf.Overlay, s.Hex("#FFFFFF"))
						checkInk(t, "floating seeded text", tone.Text, theme.Composite(tone.SurfacePressed, brightOverlay), floatingTextFloor)
						for percent := 0; percent <= 100; percent++ {
							got := tok.TintTone(tone, theme.TintPercent(float32(percent)))
							checkStateGroup(t, [3]s.Color{got.Fill, got.FillHover, got.FillPressed}, got.OnFill)
							if percent == 0 && got != tok.Status.Neutral || percent == 100 && got != tone {
								t.Fatalf("tint endpoint %d changed for %s", percent, theme.FormatHex(seed))
							}
						}
					}
				})
			}
		}
	}
}

func nativeWhiteCobalt(tok theme.Tokens) bool {
	return tok.Mode == theme.AppearanceBlack ||
		tok.Mode == theme.AppearanceDark && (tok.Preset == theme.PresetMoon || tok.Preset == theme.PresetGraphiteEmber)
}

func TestNativePrimaryPalette(t *testing.T) {
	for _, opts := range allPresetCombos() {
		if opts.HighContrastDiff {
			continue
		}
		t.Run(comboName(opts), func(t *testing.T) {
			tok := theme.NewAppearance(opts).Tokens()
			a := tok.Action
			t.Logf("%s → %s → %s, ink %s", theme.FormatHex(a.Primary), theme.FormatHex(a.PrimaryHover),
				theme.FormatHex(a.PrimaryPressed), theme.FormatHex(a.OnPrimary))
			if nativeWhiteCobalt(tok) {
				want := [3]s.Color{s.Hex("#3875B8"), s.Hex("#326CAA"), s.Hex("#2C639D")}
				if tok.Preset == theme.PresetGraphiteEmber {
					want = [3]s.Color{s.Hex("#3D76BC"), s.Hex("#376AA9"), s.Hex("#32619A")}
				}
				if got := [3]s.Color{a.Primary, a.PrimaryHover, a.PrimaryPressed}; got != want {
					t.Fatalf("native cobalt ramp = %v, want %v", got, want)
				}
			}
		})
	}
}

func checkStateGroup(t *testing.T, fills [3]s.Color, ink s.Color) float64 {
	t.Helper()
	rest, hover, pressed := theme.RelativeLuminance(fills[0]), theme.RelativeLuminance(fills[1]), theme.RelativeLuminance(fills[2])
	if !((rest < hover && hover < pressed) || (rest > hover && hover > pressed)) {
		t.Fatalf("solid state ramp collapsed or reversed: %v", fills)
	}
	for _, fill := range fills {
		checkInk(t, "solid state ink", ink, fill, theme.ContrastNormalText)
	}
	return pressed - rest
}

func checkInk(t *testing.T, role string, ink, backdrop s.Color, floor float64) {
	t.Helper()
	if ratio := theme.ContrastRatio(ink, backdrop); ratio < floor {
		t.Fatalf("%s %s on %s has %.3f:1 contrast, want %.1f:1", role, theme.FormatHex(ink), theme.FormatHex(backdrop), ratio, floor)
	}
}
