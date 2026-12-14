package theme_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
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
		seen := map[[2]s.Color]bool{}
		presets := theme.PresetsFor(mode)
		if len(presets) != 4 || presets[0].ID != theme.PresetMoon {
			t.Fatalf("unexpected %s palettes: %v", mode, presets)
		}
		for _, p := range presets {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, LightPreset: p.ID, DarkPreset: p.ID})
			tok := app.Tokens()
			fingerprint := [2]s.Color{tok.Surface.Canvas, tok.Surface.Base}
			if seen[fingerprint] || tok.Preset != p.ID || theme.TokensFor(app.Theme).Preset != p.ID {
				t.Fatalf("ambiguous palette %q", p.ID)
			}
			seen[fingerprint] = true
			if len(app.Catalog()) != 227 {
				t.Fatalf("%q catalog length %d", p.ID, len(app.Catalog()))
			}
		}
	}
	noir := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetQuietNoir}).Tokens()
	border := noir.Selection.Border
	border.A = 255
	if border != s.RGB(255, 255, 255) || noir.Selection.Border.A <= s.RGB(255, 255, 255).Alpha(.36).A ||
		noir.Disabled.Text != s.Hex("#6C6C76") || noir.Brand.Primary != s.Hex("#C4C4CC") {
		t.Fatal("neutral palette anchors changed")
	}
	ember := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetGraphiteEmber}).Tokens()
	green := ember.Accent.Green
	if green.Text != s.Hex("#74C385") || green.FillHover != s.Hex("#30633C") || theme.ContrastRatio(green.Text, theme.Composite(green.SurfacePressed, ember.Surface.Overlay)) < 4.54 {
		t.Fatal("green ink on floating surface")
	}
}

func TestBareThemeSelectionMatchesAppearance(t *testing.T) {
	for _, opts := range allPresetCombos() {
		if opts.HighContrastDiff {
			continue
		}
		presetAccent := theme.NewAppearance(opts).Theme.Accent
		for _, accent := range []s.Color{{}, s.RGB(153, 59, 122), presetAccent} {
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
	seeds := []s.Color{s.Hex("#000000"), s.Hex("#FFFFFF"), s.Hex("#FF0000"), s.Hex("#00FF00"), s.Hex("#0000FF"), s.Hex("#00FFFF"), s.Hex("#FFFF00"), s.Hex("#FF00FF"), s.Hex("#777777"), s.Hex("#727475"), s.RGBA(103, 4, 83, .01)}
	for r := 0; r <= 255; r += 17 {
		for g := 0; g <= 255; g += 17 {
			for b := 0; b <= 255; b += 17 {
				seeds = append(seeds, s.RGB(uint8(r), uint8(g), uint8(b)))
			}
		}
	}
	for _, o := range allPresetCombos() {
		if o.HighContrastDiff {
			continue
		}
		base := theme.NewAppearance(o).Tokens()
		for _, seed := range seeds {
			o.Accent = seed
			app := theme.NewAppearance(o)
			tok := app.Tokens()
			a := tok.Action
			surf := tok.Surface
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
			for _, fill := range []s.Color{a.Primary, a.PrimaryHover, a.PrimaryPressed} {
				if theme.ContrastRatio(a.OnPrimary, fill) < 4.5 {
					t.Fatalf("%s %q seed %v ink on %v", tok.Mode, tok.Preset, seed, fill)
				}
				for _, bg := range []s.Color{surf.Canvas, surf.Subtle, surf.Base, surf.Inset, surf.Raised, theme.Composite(surf.Overlay, surf.Canvas)} {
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
				var got *theme.Tokens
				tt := testkit.New(t, func() {
					theme.AdoptAppearance(app)
					tok := theme.TokensOf()
					ui.Box().Style(s.Size(10)).Draw(func(_ *ui.Painter, _ ui.Rect) {
						got = tok.Peek()
					})
				}, testkit.WithSize(100, 100), testkit.WithoutTheme(), testkit.WithPreferences(ui.Preferences{ReduceTransparency: reduce}))
				tt.Frame()
				tt.Close()
				opaque := reduce || material == theme.PanelSolid || mode == theme.AppearanceBlack
				if (got.Surface.Overlay.A == 255) != opaque || got.PanelMaterial != material || got.DefaultTint.Percent(1) != 0 {
					t.Fatalf("material/tint mismatch for %s, %v, %v", mode, material, reduce)
				}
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
		tok := theme.NewAppearance(o).Tokens()
		a := tok.Accent
		for index, tone := range [...]theme.Tone{a.Brand, a.Blue, a.Indigo, a.Purple, a.Teal, a.Green, a.Amber, a.Rose} {
			for percent := 0; percent <= 100; percent++ {
				tinted := tok.TintTone(tone, theme.TintPercent(float32(percent)))
				for _, base := range [...]s.Color{tok.Surface.Canvas, tok.Surface.Base, tok.Surface.Subtle, tok.Surface.Inset, tok.Surface.Raised, theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)} {
					for _, wash := range [...]s.Color{tinted.Surface, tinted.SurfaceHover, tinted.SurfacePressed} {
						if ratio := theme.ContrastRatio(tinted.Text, theme.Composite(wash, base)); ratio < 4.5 {
							t.Fatalf("%s %q family %d tint %d%% text contrast %.3f", tok.Mode, tok.Preset, index, percent, ratio)
						}
					}
					if ratio := theme.ContrastRatio(tinted.Mark, base); ratio < 3 {
						t.Fatalf("%s %q family %d tint %d%% mark contrast %.3f", tok.Mode, tok.Preset, index, percent, ratio)
					}
				}
				for _, fill := range [...]s.Color{tinted.Fill, tinted.FillHover, tinted.FillPressed} {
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
		tok := theme.NewAppearance(o).Tokens()
		for _, seed := range []s.Color{s.RGB(0, 0, 0), s.RGB(255, 255, 255), s.RGB(72, 98, 44)} {
			tone := tok.ToneFromSeed(seed)
			for _, base := range [...]s.Color{tok.Surface.Canvas, tok.Surface.Subtle, tok.Surface.Inset, tok.Surface.Base, tok.Surface.Raised, tok.Surface.Overlay} {
				if theme.ContrastRatio(tone.Mark, base) < 3 || theme.ContrastRatio(tone.Text, theme.Composite(tone.SurfacePressed, base)) < 4.5 {
					t.Fatalf("%s %q seed %v on %v", tok.Mode, tok.Preset, seed, base)
				}
			}
		}
	}
}

func TestPresetPrimaryActionStatesDistinctAndReadable(t *testing.T) {
	maxChannelDelta := func(a, b s.Color) int {
		dr := int(a.R) - int(b.R)
		if dr < 0 {
			dr = -dr
		}
		dg := int(a.G) - int(b.G)
		if dg < 0 {
			dg = -dg
		}
		db := int(a.B) - int(b.B)
		if db < 0 {
			db = -db
		}
		return max(dr, max(dg, db))
	}
	for _, o := range allPresetCombos() {
		if o.HighContrastDiff {
			continue
		}
		tok := theme.NewAppearance(o).Tokens()
		a := tok.Action
		if a.Primary == a.PrimaryHover || a.Primary == a.PrimaryPressed || a.PrimaryHover == a.PrimaryPressed {
			t.Fatalf("%s %q highContrast=%v: primary action states collapsed: %+v", tok.Mode, tok.Preset, o.HighContrast, a)
		}
		if delta := maxChannelDelta(a.Primary, a.PrimaryPressed); delta < 18 {
			t.Fatalf("%s %q highContrast=%v: Primary→PrimaryPressed delta=%d (< 18): %v -> %v", tok.Mode, tok.Preset, o.HighContrast, delta, a.Primary, a.PrimaryPressed)
		}
		for _, fill := range [...]s.Color{a.Primary, a.PrimaryHover, a.PrimaryPressed} {
			if ratio := theme.ContrastRatio(a.OnPrimary, fill); ratio < theme.ContrastNormalText {
				t.Fatalf("%s %q highContrast=%v: OnPrimary contrast %.3f on %v", tok.Mode, tok.Preset, o.HighContrast, ratio, fill)
			}
		}
	}
	noir := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetQuietNoir}).Tokens()
	got := [3]s.Color{noir.Action.Primary, noir.Action.PrimaryHover, noir.Action.PrimaryPressed}
	want := [3]s.Color{s.Hex("#EDEDEF"), s.Hex("#D5D5D7"), s.Hex("#C2C2C4")}
	if got != want {
		t.Fatalf("Quiet Noir action ramp = %v, want %v", got, want)
	}
}
