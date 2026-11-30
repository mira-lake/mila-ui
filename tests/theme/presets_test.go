package theme_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var _ = map[theme.AppearanceOptions]struct{}{}

func TestPresetFamilies(t *testing.T) {
	if theme.PresetsFor(theme.AppearanceBlack) != nil {
		t.Fatal("black has no selectable palettes")
	}
	light := theme.PresetsFor(theme.AppearanceLight)
	for _, mode := range []theme.AppearanceMode{"", "unknown"} {
		if got := theme.PresetsFor(mode); !slices.Equal(got, light) {
			t.Errorf("PresetsFor(%q) = %v, want %v", mode, got, light)
		}
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		seen := map[[2]ui.Color]bool{}
		presets := theme.PresetsFor(mode)
		if len(presets) != 4 || presets[0].ID != theme.PresetMoon {
			t.Fatalf("unexpected %s palettes: %v", mode, presets)
		}
		for _, p := range presets {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, LightPreset: p.ID, DarkPreset: p.ID})
			tok := app.Tokens()
			fingerprint := [2]ui.Color{tok.Surface.Canvas, tok.Surface.Base}
			if seen[fingerprint] || tok.Preset != p.ID || theme.TokensFor(app.Theme).Preset != p.ID {
				t.Fatalf("ambiguous palette %q", p.ID)
			}
			seen[fingerprint] = true
			if len(app.Catalog()) != 223 {
				t.Fatalf("%q catalog length %d", p.ID, len(app.Catalog()))
			}
		}
	}
	noir := theme.TokensForOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetQuietNoir})
	if noir.Selection.Border != ui.RGB(255, 255, 255).Alpha(.36) || noir.Disabled.Text != ui.Hex("#6C6C76") || noir.Brand.Primary != ui.Hex("#C4C4CC") {
		t.Fatal("neutral palette anchors changed")
	}
	ember := theme.TokensForOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetGraphiteEmber})
	green := ember.Accent.Green
	if green.Text != ui.Hex("#74C385") || green.FillHover != ui.Hex("#30633C") || theme.ContrastRatio(green.Text, theme.Composite(green.SurfacePressed, ember.Surface.Overlay)) < 4.54 {
		t.Fatal("green ink on floating surface")
	}
}

func TestBareThemeSelectionMatchesAppearance(t *testing.T) {
	for _, opts := range allPresetCombos() {
		if opts.HighContrastDiff {
			continue
		}
		presetAccent := theme.NewAppearance(opts).Theme.Accent
		for _, accent := range []ui.Color{{}, ui.RGB(153, 59, 122), presetAccent} {
			opts.Accent = accent
			app := theme.NewAppearance(opts)
			want, got := app.Tokens(), theme.TokensFor(app.Theme)
			if got.Selection != want.Selection {
				t.Errorf("%s/%q high contrast %v accent %v: bare selection %+v, want %+v", got.Mode, got.Preset, opts.HighContrast, accent, got.Selection, want.Selection)
			}
		}
	}
}

func TestAccentStatesAcrossPalettes(t *testing.T) {
	seeds := []ui.Color{ui.Hex("#000000"), ui.Hex("#FFFFFF"), ui.Hex("#FF0000"), ui.Hex("#00FF00"), ui.Hex("#0000FF"), ui.Hex("#00FFFF"), ui.Hex("#FFFF00"), ui.Hex("#FF00FF"), ui.Hex("#777777"), ui.Hex("#727475"), ui.RGBA(103, 4, 83, .01)}
	for r := 0; r <= 255; r += 17 {
		for g := 0; g <= 255; g += 17 {
			for b := 0; b <= 255; b += 17 {
				seeds = append(seeds, ui.RGB(uint8(r), uint8(g), uint8(b)))
			}
		}
	}
	for _, o := range allPresetCombos() {
		if o.HighContrastDiff {
			continue
		}
		base := theme.TokensForOptions(o)
		for _, seed := range seeds {
			o.Accent = seed
			app := theme.NewAppearance(o)
			tok := app.Tokens()
			a := tok.Action
			s := tok.Surface
			if base.Brand != tok.Brand || base.Status != tok.Status || base.Accent != tok.Accent {
				t.Fatalf("%v changed identity or semantic roles", seed)
			}
			if a.Primary == a.PrimaryHover || a.Primary == a.PrimaryPressed || a.PrimaryHover == a.PrimaryPressed || a.Primary != app.Theme.InactiveAccent {
				t.Fatalf("%s %q seed %v has undifferentiated states", tok.Mode, tok.Preset, seed)
			}
			floor := 3.0
			if o.HighContrast {
				floor = 4.5
			}
			for _, fill := range []ui.Color{a.Primary, a.PrimaryHover, a.PrimaryPressed} {
				if theme.ContrastRatio(a.OnPrimary, fill) < 4.5 {
					t.Fatalf("%s %q seed %v ink on %v", tok.Mode, tok.Preset, seed, fill)
				}
				for _, bg := range []ui.Color{s.Canvas, s.Subtle, s.Base, s.Inset, s.Raised, theme.Composite(s.Overlay, s.Canvas)} {
					if theme.ContrastRatio(fill, bg) < floor {
						t.Fatalf("%s %q seed %v fill %v against %v", tok.Mode, tok.Preset, seed, fill, bg)
					}
				}
			}
			if tok.Mode == theme.AppearanceBlack && (tok.Focus != base.Focus || tok.Selection.Surface != base.Selection.Surface || tok.Selection.Border != base.Selection.Border || tok.Selection.Mark != base.Selection.Mark) {
				t.Fatal("accent colored black chrome")
			}
		}
	}
}

func TestPanelMaterialsAndTint(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, reduce := range []bool{false, true} {
			for _, material := range []theme.PanelMaterial{theme.PanelSolid, theme.PanelTranslucent} {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: material, Tint: theme.TintPercent(0)})
				ui.NewTesterWith(func(c *ui.Context) {
					theme.Adopt(c, app)
					tok := theme.TokensOf(c)
					opaque := reduce || material == theme.PanelSolid || mode == theme.AppearanceBlack
					if (tok.Surface.Overlay.A == 255) != opaque || tok.ReduceTransparency != reduce || tok.PanelMaterial != material || tok.DefaultTint.Percent(1) != 0 {
						t.Fatalf("material/tint mismatch for %s, %v, %v", mode, material, reduce)
					}
				}, 100, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceTransparency: reduce}})
			}
		}
	}
	if got := theme.TokensFor(nil).DefaultTint.Percent(0); got != 40 {
		t.Fatalf("default tint = %v", got)
	}
}

func TestTintedInkOnRestingSurfaces(t *testing.T) {
	for _, o := range allPresetCombos() {
		if o.HighContrastDiff {
			continue
		}
		tok := theme.TokensForOptions(o)
		a := tok.Accent
		for index, tone := range [...]theme.Tone{a.Brand, a.Blue, a.Indigo, a.Purple, a.Teal, a.Green, a.Amber, a.Rose} {
			for percent := 0; percent <= 100; percent++ {
				tinted := tok.TintTone(tone, theme.TintPercent(float32(percent)), 0)
				for _, base := range [...]ui.Color{tok.Surface.Canvas, tok.Surface.Base, tok.Surface.Subtle, tok.Surface.Inset, tok.Surface.Raised, theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)} {
					for _, wash := range [...]ui.Color{tinted.Surface, tinted.SurfaceHover, tinted.SurfacePressed} {
						if ratio := theme.ContrastRatio(tinted.Text, theme.Composite(wash, base)); ratio < 4.5 {
							t.Fatalf("%s %q family %d tint %d%% text contrast %.3f", tok.Mode, tok.Preset, index, percent, ratio)
						}
					}
					if ratio := theme.ContrastRatio(tinted.Mark, base); ratio < 3 {
						t.Fatalf("%s %q family %d tint %d%% mark contrast %.3f", tok.Mode, tok.Preset, index, percent, ratio)
					}
				}
				for _, fill := range [...]ui.Color{tinted.Fill, tinted.FillHover, tinted.FillPressed} {
					if ratio := theme.ContrastRatio(tinted.OnFill, fill); ratio < 4.5 {
						t.Fatalf("%s %q family %d tint %d%% fill contrast %.3f", tok.Mode, tok.Preset, index, percent, ratio)
					}
				}
			}
		}
	}
}

func TestToneFromSeedUsesResolvedBackdrops(t *testing.T) {
	for _, o := range allPresetCombos() {
		if o.HighContrastDiff {
			continue
		}
		tok := theme.TokensForOptions(o)
		for _, seed := range []ui.Color{ui.RGB(0, 0, 0), ui.RGB(255, 255, 255), ui.RGB(72, 98, 44)} {
			tone := tok.ToneFromSeed(seed)
			for _, base := range [...]ui.Color{tok.Surface.Canvas, tok.Surface.Subtle, tok.Surface.Inset, tok.Surface.Base, tok.Surface.Raised, tok.Surface.Overlay} {
				if theme.ContrastRatio(tone.Mark, base) < 3 || theme.ContrastRatio(tone.Text, theme.Composite(tone.SurfacePressed, base)) < 4.5 {
					t.Fatalf("%s %q seed %v on %v", tok.Mode, tok.Preset, seed, base)
				}
			}
		}
	}
}
