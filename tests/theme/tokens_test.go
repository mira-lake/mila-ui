package theme_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"reflect"
	"sort"
	"testing"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func allAppearanceCombos() []theme.AppearanceOptions {
	modes := []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	}
	var out []theme.AppearanceOptions
	for _, mode := range modes {
		for _, hc := range []bool{false, true} {
			for _, hcd := range []bool{false, true} {
				out = append(out, theme.AppearanceOptions{
					Mode:             mode,
					HighContrast:     hc,
					HighContrastDiff: hcd,
				})
			}
		}
	}
	return out
}

func allPresetCombos() []theme.AppearanceOptions {
	var out []theme.AppearanceOptions
	for _, o := range allAppearanceCombos() {
		if o.Mode == theme.AppearanceBlack {
			out = append(out, o)
			continue
		}
		for _, p := range theme.PresetsFor(o.Mode) {
			if o.Mode == theme.AppearanceDark {
				o.DarkPreset = p.ID
			} else {
				o.LightPreset = p.ID
			}
			out = append(out, o)
		}
	}
	return out
}

var contrastAccents = []s.Color{
	s.Hex("#ffffff"), s.Hex("#000000"), s.Hex("#ffff00"), s.Hex("#808080"), s.Hex("#ff7200"),
	s.Hex("#00ff00"), s.Hex("#000099"), s.Hex("#ff0000"), s.Hex("#00ffff"), s.Hex("#cab2ff"),
}

func accentCombos() []theme.AppearanceOptions {
	var combos []theme.AppearanceOptions
	for _, o := range allPresetCombos() {
		combos = append(combos, o)
		for _, ink := range contrastAccents {
			o.Accent = ink
			combos = append(combos, o)
		}
	}
	return combos
}

func comboName(o theme.AppearanceOptions) string {
	return fmt.Sprintf("%s/%s%s/hc=%t/hcd=%t", o.Mode, o.LightPreset, o.DarkPreset, o.HighContrast, o.HighContrastDiff)
}

// collectTokenColorPaths recursively walks theme.Tokens via reflection,
// collecting every s.Color field path (excluding Shadow, which is an elevation
// struct rather than a flat color catalog group).
func collectTokenColorPaths(t reflect.Type, prefix string, out *[]string) {
	colorType := reflect.TypeOf(s.Color{})
	shadowType := reflect.TypeOf(theme.ShadowTokens{})
	if t == shadowType {
		return
	}
	if t == colorType {
		*out = append(*out, prefix)
		return
	}
	switch t.Kind() {
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			next := f.Name
			if prefix != "" {
				next = prefix + "." + f.Name
			}
			collectTokenColorPaths(f.Type, next, out)
		}
	case reflect.Array:
		for i := 0; i < t.Len(); i++ {
			collectTokenColorPaths(t.Elem(), fmt.Sprintf("%s[%d]", prefix, i), out)
		}
	}
}

func TestCatalogCoversEveryTokensColorField(t *testing.T) {
	var want []string
	collectTokenColorPaths(reflect.TypeOf(theme.Tokens{}), "", &want)
	sort.Strings(want)

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	specs := app.Catalog()
	got := make([]string, 0, len(specs))
	seen := make(map[string]bool, len(specs))
	for _, spec := range specs {
		if seen[spec.Name] {
			t.Fatalf("duplicate catalog entry: %s", spec.Name)
		}
		seen[spec.Name] = true
		got = append(got, spec.Name)
	}
	sort.Strings(got)

	wantSet := make(map[string]bool, len(want))
	for _, w := range want {
		wantSet[w] = true
		if !seen[w] {
			t.Errorf("Tokens field %q is missing from theme.Catalog", w)
		}
	}
	for _, g := range got {
		if !wantSet[g] {
			t.Errorf("theme.Catalog contains %q which is not a s.Color field on theme.Tokens", g)
		}
	}
	if len(want) != 243 {
		t.Fatalf("expected full semantic color token inventory (243 fields), got %d", len(want))
	}
}

func TestCatalogPassesWCAGAcrossAllAppearances(t *testing.T) {
	for _, opts := range accentCombos() {
		t.Run(fmt.Sprintf("%s/accent=%v", comboName(opts), opts.Accent), func(t *testing.T) {
			app := theme.NewAppearance(opts)
			specs := app.Catalog()
			seen := make(map[string]bool, len(specs))
			for _, spec := range specs {
				if spec.Name == "" || spec.GoExpr == "" {
					t.Fatalf("incomplete token spec: %+v", spec)
				}
				if seen[spec.Name] {
					t.Errorf("duplicate token name in catalog: %s", spec.Name)
				}
				seen[spec.Name] = true
				floor := spec.Contrast.MinRatio()
				if floor == 0 {
					continue
				}
				ratio := theme.ContrastRatio(spec.Color, spec.Against)
				if ratio < floor {
					t.Errorf("%s (%s) on %s (%s): contrast %.3f:1 below WCAG floor %.1f:1",
						spec.Name, theme.FormatHex(spec.Color),
						spec.AgainstName, theme.FormatHex(spec.Against),
						ratio, floor)
				}
			}
		})
	}
}

// TestIndependentWCAGMatrixAcrossAllAppearances enforces a test-owned WCAG 2.1
// contrast matrix across Canvas, Base, Inset, Hover, Pressed, and solid states,
// independent of production Catalog.Contrast annotations.
func TestIndependentWCAGMatrixAcrossAllAppearances(t *testing.T) {
	check := func(t *testing.T, label string, fg, bg s.Color, floor float64) {
		t.Helper()
		ratio := theme.ContrastRatio(fg, bg)
		if ratio < floor {
			t.Errorf("%s: fg=%s on bg=%s contrast %.3f:1 < %.1f:1",
				label, theme.FormatHex(fg), theme.FormatHex(bg), ratio, floor)
		}
	}

	combos := accentCombos()
	for _, opts := range combos {
		opts.PanelMaterial = theme.PanelTranslucent
		combos = append(combos, opts)
	}
	for _, opts := range combos {
		t.Run(fmt.Sprintf("%s/material=%d/accent=%v", comboName(opts), opts.PanelMaterial, opts.Accent), func(t *testing.T) {
			app := theme.NewAppearance(opts)
			tok := app.Tokens()

			backdrops := []struct {
				name string
				col  s.Color
			}{
				{"Canvas", tok.Surface.Canvas},
				{"Base", tok.Surface.Base},
				{"Inset", tok.Surface.Inset},
				{"Subtle", tok.Surface.Subtle}, {"Raised", tok.Surface.Raised}, {"Overlay", theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)},
			}

			// Neutral text ladder (Primary..Muted >= 4.5:1; Faint >= 3:1 normal / >= 4.5:1 high contrast).
			faintFloor := theme.ContrastNonText
			if opts.HighContrast {
				faintFloor = theme.ContrastNormalText
			}
			for _, bd := range backdrops {
				check(t, "Text.Primary/"+bd.name, tok.Text.Primary, bd.col, theme.ContrastNormalText)
				check(t, "Text.Secondary/"+bd.name, tok.Text.Secondary, bd.col, theme.ContrastNormalText)
				check(t, "Text.Tertiary/"+bd.name, tok.Text.Tertiary, bd.col, theme.ContrastNormalText)
				check(t, "Text.Muted/"+bd.name, tok.Text.Muted, bd.col, theme.ContrastNormalText)
				check(t, "Text.Faint/"+bd.name, tok.Text.Faint, bd.col, faintFloor)
				check(t, "Border.Control/"+bd.name, tok.Border.Control, bd.col, theme.ContrastNonText)
				check(t, "Border.Strong/"+bd.name, tok.Border.Strong, bd.col, theme.ContrastNonText)
				check(t, "Focus.Ring/"+bd.name, tok.Focus.Ring, bd.col, theme.ContrastNonText)
				check(t, "Focus.InvalidRing/"+bd.name, tok.Focus.InvalidRing, bd.col, theme.ContrastNonText)
				check(t, "Action.InlineText/"+bd.name, tok.Action.InlineText, bd.col, theme.ContrastNormalText)
				check(t, "Action.InlineHover/"+bd.name, tok.Action.InlineHover, bd.col, theme.ContrastNormalText)
				check(t, "Brand.Text/Brand.Surface/"+bd.name, tok.Brand.Text, theme.Composite(tok.Brand.Surface, bd.col), theme.ContrastNormalText)
			}
			if !opts.HighContrast && tok.Preset == theme.PresetMoon {
				if theme.ContrastRatio(tok.Text.Muted, tok.Surface.Canvas) <= theme.ContrastRatio(tok.Text.Faint, tok.Surface.Canvas) {
					t.Errorf("expected Text.Muted stronger than Text.Faint on Canvas: muted=%.2f faint=%.2f",
						theme.ContrastRatio(tok.Text.Muted, tok.Surface.Canvas),
						theme.ContrastRatio(tok.Text.Faint, tok.Surface.Canvas))
				}
			}
			// Tertiary must even remain readable on interactive Hover & Pressed rows.
			check(t, "Text.Tertiary/Hover", tok.Text.Tertiary, tok.Surface.Hover, theme.ContrastNormalText)
			check(t, "Text.Tertiary/Pressed", tok.Text.Tertiary, tok.Surface.Pressed, theme.ContrastNormalText)

			// Guaranteed on-solid text inks.
			check(t, "Text.OnAccent/Primary", tok.Text.OnAccent, tok.Action.Primary, theme.ContrastNormalText)
			check(t, "Text.OnAccent/PrimaryHover", tok.Text.OnAccent, tok.Action.PrimaryHover, theme.ContrastNormalText)
			check(t, "Text.OnAccent/PrimaryPressed", tok.Text.OnAccent, tok.Action.PrimaryPressed, theme.ContrastNormalText)
			check(t, "Text.OnInverse/Inverse", tok.Text.OnInverse, tok.Surface.Inverse, theme.ContrastNormalText)
			check(t, "Text.OnDestructive/DangerFill", tok.Text.OnDestructive, tok.Action.DangerFill, theme.ContrastNormalText)

			// Actions across rest, hover, and pressed.
			check(t, "Action.Primary/Canvas", tok.Action.Primary, tok.Surface.Canvas, theme.ContrastNonText)
			check(t, "Action.Primary/Base", tok.Action.Primary, tok.Surface.Base, theme.ContrastNonText)
			check(t, "Action.OnPrimary/Primary", tok.Action.OnPrimary, tok.Action.Primary, theme.ContrastNormalText)
			check(t, "Action.OnPrimary/PrimaryHover", tok.Action.OnPrimary, tok.Action.PrimaryHover, theme.ContrastNormalText)
			check(t, "Action.OnPrimary/PrimaryPressed", tok.Action.OnPrimary, tok.Action.PrimaryPressed, theme.ContrastNormalText)
			check(t, "Action.OnSecondary/Secondary", tok.Action.OnSecondary, tok.Action.Secondary, theme.ContrastNormalText)
			check(t, "Action.OnSecondary/SecondaryHover", tok.Action.OnSecondary, tok.Action.SecondaryHover, theme.ContrastNormalText)
			check(t, "Action.OnSecondary/SecondaryPressed", tok.Action.OnSecondary, tok.Action.SecondaryPressed, theme.ContrastNormalText)
			check(t, "Action.OnGhost/Canvas", tok.Action.OnGhost, tok.Surface.Canvas, theme.ContrastNormalText)
			check(t, "Action.OnGhost/Base", tok.Action.OnGhost, tok.Surface.Base, theme.ContrastNormalText)
			check(t, "Action.OnGhost/GhostHover", tok.Action.OnGhost, tok.Action.GhostHover, theme.ContrastNormalText)
			check(t, "Action.OnGhost/GhostPressed", tok.Action.OnGhost, tok.Action.GhostPressed, theme.ContrastNormalText)
			check(t, "Action.OnDangerFill/DangerFill", tok.Action.OnDangerFill, tok.Action.DangerFill, theme.ContrastNormalText)
			for _, bd := range backdrops {
				check(t, "Action.DangerText/DangerSurface/"+bd.name, tok.Action.DangerText, theme.Composite(tok.Action.DangerSurface, bd.col), theme.ContrastNormalText)
				check(t, "Action.DangerText/DangerSurfaceHover/"+bd.name, tok.Action.DangerText, theme.Composite(tok.Action.DangerSurfaceHover, bd.col), theme.ContrastNormalText)
				check(t, "Action.DangerText/DangerSurfacePressed/"+bd.name, tok.Action.DangerText, theme.Composite(tok.Action.DangerSurfacePressed, bd.col), theme.ContrastNormalText)
			}

			// All 13 Tone families (5 Status + 8 Accent) across rest/hover/pressed quiet & solid.
			tones := []struct {
				name string
				tone theme.Tone
			}{
				{"Status.Neutral", tok.Status.Neutral},
				{"Status.Info", tok.Status.Info},
				{"Status.Success", tok.Status.Success},
				{"Status.Warning", tok.Status.Warning},
				{"Status.Danger", tok.Status.Danger},
				{"Accent.Brand", tok.Accent.Brand},
				{"Accent.Blue", tok.Accent.Blue},
				{"Accent.Indigo", tok.Accent.Indigo},
				{"Accent.Purple", tok.Accent.Purple},
				{"Accent.Teal", tok.Accent.Teal},
				{"Accent.Green", tok.Accent.Green},
				{"Accent.Amber", tok.Accent.Amber},
				{"Accent.Rose", tok.Accent.Rose},
			}
			for _, entry := range tones {
				for _, bd := range backdrops {
					check(t, entry.name+".Text/Surface/"+bd.name, entry.tone.Text, theme.Composite(entry.tone.Surface, bd.col), theme.ContrastNormalText)
					check(t, entry.name+".Text/SurfaceHover/"+bd.name, entry.tone.Text, theme.Composite(entry.tone.SurfaceHover, bd.col), theme.ContrastNormalText)
					check(t, entry.name+".Text/SurfacePressed/"+bd.name, entry.tone.Text, theme.Composite(entry.tone.SurfacePressed, bd.col), theme.ContrastNormalText)
					check(t, entry.name+".Mark/"+bd.name, entry.tone.Mark, bd.col, theme.ContrastNonText)
				}
				check(t, entry.name+".OnFill/Fill", entry.tone.OnFill, entry.tone.Fill, theme.ContrastNormalText)
				check(t, entry.name+".OnFill/FillHover", entry.tone.OnFill, entry.tone.FillHover, theme.ContrastNormalText)
				check(t, entry.name+".OnFill/FillPressed", entry.tone.OnFill, entry.tone.FillPressed, theme.ContrastNormalText)
			}

			// Selection roles on Canvas & Base.
			for _, bd := range backdrops {
				check(t, "Selection.Border/"+bd.name, tok.Selection.Border, bd.col, theme.ContrastNonText)
				check(t, "Selection.Mark/"+bd.name, tok.Selection.Mark, bd.col, theme.ContrastNonText)
				check(t, "Selection.Track/"+bd.name, tok.Selection.Track, bd.col, theme.ContrastNonText)
				check(t, "Selection.Text/Surface/"+bd.name, tok.Selection.Text, theme.Composite(tok.Selection.Surface, bd.col), theme.ContrastNormalText)
				check(t, "Selection.Text/SurfaceHover/"+bd.name, tok.Selection.Text, theme.Composite(tok.Selection.SurfaceHover, bd.col), theme.ContrastNormalText)
				check(t, "Selection.Text/SurfacePressed/"+bd.name, tok.Selection.Text, theme.Composite(tok.Selection.SurfacePressed, bd.col), theme.ContrastNormalText)
			}

			// Chart roles on Canvas & Base.
			for _, bd := range backdrops {
				check(t, "Chart.Axis/"+bd.name, tok.Chart.Axis, bd.col, theme.ContrastNormalText)
				check(t, "Chart.Cursor/"+bd.name, tok.Chart.Cursor, bd.col, theme.ContrastNonText)
				check(t, "Chart.Live/"+bd.name, tok.Chart.Live, bd.col, theme.ContrastNonText)
				check(t, "Chart.Threshold/"+bd.name, tok.Chart.Threshold, bd.col, theme.ContrastNonText)
				for i, col := range tok.Chart.Series {
					check(t, fmt.Sprintf("Chart.Series[%d]/%s", i, bd.name), col, bd.col, theme.ContrastNonText)
				}
			}

			// Diff roles on Canvas & Base.
			for _, bd := range backdrops {
				check(t, "Diff.AddedText/"+bd.name, tok.Diff.AddedText, theme.Composite(tok.Diff.AddedSurface, bd.col), theme.ContrastNormalText)
				check(t, "Diff.DeletedText/"+bd.name, tok.Diff.DeletedText, theme.Composite(tok.Diff.DeletedSurface, bd.col), theme.ContrastNormalText)
				check(t, "Diff.ModifiedText/"+bd.name, tok.Diff.ModifiedText, theme.Composite(tok.Diff.ModifiedSurface, bd.col), theme.ContrastNormalText)
			}
		})
	}
}

func TestHighContrastDiffPaletteMatchesGroundTruth(t *testing.T) {
	lightStd := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens()
	lightHCD := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrastDiff: true}).Tokens()
	if lightHCD.Diff.AddedText != s.Hex("#125a2b") || lightHCD.Diff.DeletedText != s.Hex("#92232f") || lightHCD.Diff.ModifiedText != s.Hex("#064c8e") {
		t.Fatalf("Light HighContrastDiff ink mismatch: got %+v", lightHCD.Diff)
	}
	if lightHCD.Diff.AddedText == lightStd.Diff.AddedText {
		t.Fatalf("Light HighContrastDiff must strengthen diff contrast over standard")
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack} {
		hcd := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrastDiff: true}).Tokens()
		if hcd.Diff.AddedText != s.Hex("#8ee6a1") || hcd.Diff.DeletedText != s.Hex("#ffaaaa") || hcd.Diff.ModifiedText != s.Hex("#a5cfff") {
			t.Fatalf("%s HighContrastDiff ink mismatch: got %+v", mode, hcd.Diff)
		}
	}
}

func TestSubtleScrimPreservesMoreBackdrop(t *testing.T) {
	for _, opts := range allAppearanceCombos() {
		t.Run(comboName(opts), func(t *testing.T) {
			surface := theme.NewAppearance(opts).Tokens().Surface
			if surface.ScrimSubtle.A == 0 || surface.ScrimSubtle.A >= surface.Scrim.A {
				t.Errorf("ScrimSubtle alpha = %d, want between 0 and modal scrim alpha %d", surface.ScrimSubtle.A, surface.Scrim.A)
			}
		})
	}
}

func TestProgressContrastAcrossAllAppearances(t *testing.T) {
	for _, opts := range accentCombos() {
		t.Run(fmt.Sprintf("%s/accent=%v", comboName(opts), opts.Accent), func(t *testing.T) {
			tok := theme.NewAppearance(opts).Tokens()
			arcs := []struct {
				name  string
				color s.Color
			}{
				{"Active", tok.Progress.Active},
				{"ActiveDim", tok.Progress.ActiveDim},
				{"Complete", tok.Progress.Complete},
			}
			if opts.HighContrast {
				for _, arc := range arcs {
					if ratio := theme.ContrastRatio(arc.color, tok.Progress.Track); ratio < 3.0 {
						t.Errorf("Progress.%s against Track has contrast %.2f:1, want >= 3:1", arc.name, ratio)
					}
				}
			}
			for _, bg := range []struct {
				name  string
				color s.Color
			}{
				{"Canvas", tok.Surface.Canvas},
				{"Base", tok.Surface.Base},
				{"Raised", tok.Surface.Raised},
				{"Inset", tok.Surface.Inset},
			} {
				track := theme.ContrastRatio(tok.Progress.Track, bg.color)
				if opts.HighContrast && bg.name != "Raised" && track < 2.0 {
					t.Errorf("Progress.Track on %s has contrast %.2f:1, want >= 2:1", bg.name, track)
				}
				activeCR := theme.ContrastRatio(tok.Progress.Active, bg.color)
				activeDimCR := theme.ContrastRatio(tok.Progress.ActiveDim, bg.color)
				completeCR := theme.ContrastRatio(tok.Progress.Complete, bg.color)
				if !(activeCR > activeDimCR && activeDimCR > completeCR) {
					t.Errorf("Progress prominence order inverted on %s: Active=%.2f ActiveDim=%.2f Complete=%.2f", bg.name, activeCR, activeDimCR, completeCR)
				}
				for _, arc := range arcs {
					ratio := theme.ContrastRatio(arc.color, bg.color)
					if ratio < 3.0 {
						t.Errorf("Progress.%s on %s has contrast %.2f:1, want >= 3:1", arc.name, bg.name, ratio)
					}
					if opts.HighContrast && ratio <= track {
						t.Errorf("Progress.%s on %s has contrast %.2f:1, want stronger than Track (%.2f:1)", arc.name, bg.name, ratio, track)
					}
				}
			}
		})
	}
}

func TestHighContrastFloatingBorder(t *testing.T) {
	for _, opts := range allAppearanceCombos() {
		if !opts.HighContrast {
			continue
		}
		t.Run(comboName(opts), func(t *testing.T) {
			tok := theme.NewAppearance(opts).Tokens()
			opts.HighContrast = false
			standard := theme.NewAppearance(opts).Tokens()
			for _, bg := range []struct {
				name     string
				high     s.Color
				standard s.Color
			}{
				{"Canvas", tok.Surface.Canvas, standard.Surface.Canvas},
				{"Base", tok.Surface.Base, standard.Surface.Base},
			} {
				high := theme.ContrastRatio(tok.Border.Floating, bg.high)
				low := theme.ContrastRatio(standard.Border.Floating, bg.standard)
				if high < 3.0 || high < low+1 {
					t.Errorf("Border.Floating on %s has contrast %.2f:1 in High Contrast and %.2f:1 in standard, want >= 3:1 and at least one point stronger", bg.name, high, low)
				}
			}
		})
	}
}

func TestSurfaceElevationMonotonicity(t *testing.T) {
	// Moon Light: Inset <= Base < Subtle < Canvas < Raised < Overlay
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens()
	lInset := theme.RelativeLuminance(light.Surface.Inset)
	lBase := theme.RelativeLuminance(light.Surface.Base)
	lSubtle := theme.RelativeLuminance(light.Surface.Subtle)
	lCanvas := theme.RelativeLuminance(light.Surface.Canvas)
	lRaised := theme.RelativeLuminance(light.Surface.Raised)
	lOverlay := theme.RelativeLuminance(light.Surface.Overlay)
	if !(lInset <= lBase && lBase < lSubtle && lSubtle < lCanvas && lCanvas < lRaised && lRaised < lOverlay) {
		t.Errorf("Moon Light ladder violated Inset<=Base<Subtle<Canvas<Raised<Overlay: %.4f, %.4f, %.4f, %.4f, %.4f, %.4f",
			lInset, lBase, lSubtle, lCanvas, lRaised, lOverlay)
	}

	// Moon Dark: Inset < Canvas < Subtle < Base < Raised <= Overlay
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
	dInset := theme.RelativeLuminance(dark.Surface.Inset)
	dCanvas := theme.RelativeLuminance(dark.Surface.Canvas)
	dSubtle := theme.RelativeLuminance(dark.Surface.Subtle)
	dBase := theme.RelativeLuminance(dark.Surface.Base)
	dRaised := theme.RelativeLuminance(dark.Surface.Raised)
	dOverlay := theme.RelativeLuminance(dark.Surface.Overlay)
	if !(dInset < dCanvas && dCanvas < dSubtle && dSubtle < dBase && dBase < dRaised && dRaised <= dOverlay) {
		t.Errorf("Moon Dark ladder violated Inset<Canvas<Subtle<Base<Raised<=Overlay: %.4f, %.4f, %.4f, %.4f, %.4f, %.4f",
			dInset, dCanvas, dSubtle, dBase, dRaised, dOverlay)
	}
}

func TestTokensOLEDBlackSurfaceContract(t *testing.T) {
	black := s.RGB(0, 0, 0)
	for _, hc := range []bool{false, true} {
		tok := theme.NewAppearance(theme.AppearanceOptions{
			Mode:         theme.AppearanceBlack,
			HighContrast: hc,
		}).Tokens()
		checkBlackFaces(t, tok, black)
		if theme.ContrastRatio(tok.Border.Base, black) < theme.ContrastNonText {
			t.Errorf("OLED Black resting border contrast below 3.0:1")
		}
		if theme.ContrastRatio(tok.Focus.Ring, tok.Border.Base) < theme.ContrastNonText {
			t.Errorf("OLED Black focus ring must stand out >= 3.0:1 from resting border")
		}
		// OLED interactive surfaces use a neutral grayscale ladder over #000000:
		// Rest < Surface.Hover < Selection.Surface < Selection.SurfaceHover < Selection.SurfacePressed,
		// and Surface.Hover < Surface.Pressed, keeping every state clearly
		// separated without borders or tinting while preserving text contrast.
		surfHover := tok.Surface.Hover
		surfPressed := tok.Surface.Pressed
		selRest := tok.Selection.Surface
		selHover := tok.Selection.SurfaceHover
		selPressed := tok.Selection.SurfacePressed
		for label, col := range map[string]s.Color{
			"Surface.Hover":            surfHover,
			"Surface.Pressed":          surfPressed,
			"Selection.Surface":        selRest,
			"Selection.SurfaceHover":   selHover,
			"Selection.SurfacePressed": selPressed,
		} {
			if col.R != col.G || col.G != col.B || col.A != 255 {
				t.Errorf("OLED Black (hc=%t) %s = %v, want opaque neutral gray", hc, label, col)
			}
		}
		if surfHover != s.Hex("#242424") || surfPressed != s.Hex("#3c3c3c") {
			t.Errorf("OLED Black (hc=%t) hover/pressed = %s/%s, want #242424/#3c3c3c",
				hc, theme.FormatHex(surfHover), theme.FormatHex(surfPressed))
		}
		if selRest != s.Hex("#383838") || selHover != s.Hex("#464646") || selPressed != s.Hex("#525252") {
			t.Errorf("OLED Black (hc=%t) selection ladder = %s/%s/%s, want #383838/#464646/#525252",
				hc, theme.FormatHex(selRest), theme.FormatHex(selHover), theme.FormatHex(selPressed))
		}
		lCanvas := theme.RelativeLuminance(black)
		lSurfHover := theme.RelativeLuminance(surfHover)
		lSurfPressed := theme.RelativeLuminance(surfPressed)
		lRest := theme.RelativeLuminance(selRest)
		lHover := theme.RelativeLuminance(selHover)
		lPressed := theme.RelativeLuminance(selPressed)
		if !(lCanvas < lSurfHover && lSurfHover < lSurfPressed) {
			t.Errorf("OLED Black (hc=%t) hover/press ladder not strictly increasing: %.4f < %.4f < %.4f",
				hc, lCanvas, lSurfHover, lSurfPressed)
		}
		if !(lSurfHover < lRest && lRest < lHover && lHover < lPressed) {
			t.Errorf("OLED Black (hc=%t) selection surface must outrank hover and increase monotonically: %.4f < %.4f < %.4f < %.4f",
				hc, lSurfHover, lRest, lHover, lPressed)
		}
		if ratio := theme.ContrastRatio(surfHover, black); ratio < 1.30 {
			t.Errorf("OLED Black (hc=%t) Surface.Hover vs canvas contrast %.2f:1 < 1.30:1", hc, ratio)
		}
		if ratio := theme.ContrastRatio(surfPressed, surfHover); ratio < 1.35 {
			t.Errorf("OLED Black (hc=%t) Surface.Pressed vs Surface.Hover contrast %.2f:1 < 1.35:1", hc, ratio)
		}
		if ratio := theme.ContrastRatio(selRest, surfHover); ratio < 1.30 {
			t.Errorf("OLED Black (hc=%t) Selection.Surface vs Surface.Hover contrast %.2f:1 < 1.30:1", hc, ratio)
		}
		if lRest >= 0.05 {
			t.Errorf("OLED Black (hc=%t) Selection.Surface luminance %.4f too bright for restrained OLED surface", hc, lRest)
		}
		if ratio := theme.ContrastRatio(tok.Selection.Border, selRest); ratio < theme.ContrastNonText {
			t.Errorf("OLED Black (hc=%t) Selection.Border on Selection.Surface contrast %.2f:1 < 3.0:1", hc, ratio)
		}
		for _, bg := range []s.Color{surfHover, surfPressed} {
			if ratio := theme.ContrastRatio(tok.Action.DangerText, bg); ratio < theme.ContrastNormalText {
				t.Errorf("OLED Black (hc=%t) Action.DangerText on %s contrast %.2f:1 < 4.5:1", hc, theme.FormatHex(bg), ratio)
			}
		}
	}

	// Dark (Moon) neutral and quiet buttons maintain clear grayscale step separation
	// across Rest < Hover < Pressed without altering Light appearance.
	darkTok := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
	if darkTok.Action.SecondaryHover != s.Hex("#3c3c38") || darkTok.Action.SecondaryPressed != s.Hex("#4c4c47") {
		t.Errorf("Dark Moon neutral button hover/pressed = %s/%s, want #3c3c38/#4c4c47",
			theme.FormatHex(darkTok.Action.SecondaryHover), theme.FormatHex(darkTok.Action.SecondaryPressed))
	}
	if ratio := theme.ContrastRatio(darkTok.Action.SecondaryHover, darkTok.Action.Secondary); ratio < 1.30 {
		t.Errorf("Dark Moon SecondaryHover vs Secondary contrast %.2f:1 < 1.30:1", ratio)
	}
	if ratio := theme.ContrastRatio(darkTok.Action.SecondaryPressed, darkTok.Action.SecondaryHover); ratio < 1.25 {
		t.Errorf("Dark Moon SecondaryPressed vs SecondaryHover contrast %.2f:1 < 1.25:1", ratio)
	}
	if darkTok.Action.GhostHover != s.Hex("#363632") || darkTok.Action.GhostPressed != s.Hex("#464641") {
		t.Errorf("Dark Moon quiet button hover/pressed = %s/%s, want #363632/#464641",
			theme.FormatHex(darkTok.Action.GhostHover), theme.FormatHex(darkTok.Action.GhostPressed))
	}

	// Custom dark theme with Background == #000000 must still collapse all resting
	// surfaces to #000000 (not leak dark gray Surface/SurfaceSubtle).
	customOLED := theme.Theme(true)
	customOLED.Background = black
	customTok := theme.TokensFor(customOLED)
	if customTok.Mode != theme.AppearanceBlack {
		t.Fatalf("custom #000000 dark theme mode = %v, want black", customTok.Mode)
	}
	if customTok.Surface.Base != black || customTok.Surface.Subtle != black || customTok.Surface.Inset != black || customTok.Surface.Raised != black {
		t.Errorf("custom #000000 OLED surfaces leaked non-black: %+v", customTok.Surface)
	}
}

func TestTokensForDoesNotGuessHighContrastFromFocusRingWidth(t *testing.T) {
	// Widening FocusRingWidth on a standard theme must NOT silently flip HighContrast.
	std := theme.Theme(false)
	std.FocusRingWidth = 3
	if tok := theme.TokensFor(std); tok.HighContrast {
		t.Errorf("TokensFor guessed HighContrast=true from FocusRingWidth=3")
	}

	// Explicit HighContrast appearance stays HighContrast even if FocusRingWidth is customized to 2.
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true})
	app.Theme.FocusRingWidth = 2
	if tok := app.Tokens(); !tok.HighContrast {
		t.Errorf("Appearance.Tokens lost HighContrast=true when FocusRingWidth was customized")
	}

	// HighContrast must visibly strengthen borders compared to standard.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		lo := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: false}).Tokens()
		hi := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true}).Tokens()
		if theme.ContrastRatio(hi.Border.Base, hi.Surface.Canvas) <= theme.ContrastRatio(lo.Border.Base, lo.Surface.Canvas) {
			t.Errorf("%s HighContrast Border.Base did not strengthen over standard", mode)
		}
	}
}

func TestTokensOfZeroAlloc(t *testing.T) {
	apps := [20]*theme.Appearance{}
	for i := range apps {
		apps[i] = theme.NewAppearance(theme.AppearanceOptions{})
	}
	bare := theme.Theme(true)
	var bareMode theme.AppearanceMode
	tt := testkit.New(t, func() {
		check := func() {
			t.Helper()
			tok := theme.TokensOf()
			if n := testing.AllocsPerRun(100, func() { _ = theme.TokensOf() }); n != 0 {
				t.Fatalf("TokensOf allocated %v", n)
			}
			if n := testing.AllocsPerRun(100, func() { _ = tok.Peek() }); n != 0 {
				t.Fatalf("TokensOf().Peek allocated %v", n)
			}
		}
		theme.AdoptAppearance(apps[0])
		check()
		var nested func(int)
		nested = func(i int) {
			theme.WithAppearance(apps[i], func() {
				if i == 4 || i == len(apps)-1 {
					check()
				}
				if i+1 < len(apps) {
					nested(i + 1)
				}
			})
		}
		nested(1)
		ui.Themed(apps[len(apps)-1].Theme).Children(func() {
			tok := theme.TokensOf()
			if n := testing.AllocsPerRun(100, func() { _ = tok.Peek() }); n != 0 {
				t.Fatalf("raw Themed(app) Peek allocated %v", n)
			}
		})
		ui.Themed(bare).Children(func() {
			tok := theme.TokensOf()
			bareMode = tok.Peek().Mode
			if n := testing.AllocsPerRun(100, func() { _ = tok.Peek() }); n != 0 {
				t.Fatalf("raw Themed(bare) Peek allocated %v", n)
			}
		})
	}, testkit.WithSize(100, 100), testkit.WithoutTheme())
	defer tt.Close()
	tt.Frame()
	if bareMode != theme.AppearanceDark {
		t.Fatalf("raw ui.Themed(bare) resolved mode %v, want dark", bareMode)
	}
	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("unexpected untracked reads: %v", got)
	}
}

func TestTokensForZeroAlloc(t *testing.T) {
	for _, opts := range allPresetCombos() {
		t.Run(comboName(opts), func(t *testing.T) {
			app := theme.NewAppearance(opts)
			if allocs := testing.AllocsPerRun(100, func() {
				_ = theme.TokensPtrFor(app.Theme)
			}); allocs != 0 {
				t.Errorf("TokensPtrFor allocated %.1f times per call, want 0", allocs)
			}
			if allocs := testing.AllocsPerRun(100, func() {
				_ = app.TokensPtr()
			}); allocs != 0 {
				t.Errorf("Appearance.TokensPtr allocated %.1f times per call, want 0", allocs)
			}
			// Value-copy APIs allocate at most once per call to deep-copy Native.
			if allocs := testing.AllocsPerRun(100, func() {
				_ = theme.TokensFor(app.Theme)
			}); allocs > 1 {
				t.Errorf("TokensFor allocated %.1f times per call, want <= 1", allocs)
			}
			if allocs := testing.AllocsPerRun(100, func() {
				_ = app.Tokens()
			}); allocs > 1 {
				t.Errorf("Appearance.Tokens allocated %.1f times per call, want <= 1", allocs)
			}
		})
	}
}

func BenchmarkHostAccentTokens(b *testing.B) {
	app := theme.NewAppearance(theme.AppearanceOptions{})
	app.Theme.Accent = s.RGB(248, 241, 190)
	b.Run("native", func(b *testing.B) {
		for b.Loop() {
			_ = theme.TokensFor(app.Theme)
		}
	})
	b.Run("appearance", func(b *testing.B) {
		for b.Loop() {
			_ = app.Tokens()
		}
	})
}

func TestHostAccentTokenParity(t *testing.T) {
	inputs := []struct {
		name string
		set  func(*ui.Theme)
	}{
		{"preset", func(*ui.Theme) {}},
		{"opaque", func(t *ui.Theme) { t.Accent = s.RGB(248, 241, 190) }},
		{"translucent", func(t *ui.Theme) { t.Accent = s.RGB(84, 194, 170).Alpha(.4) }},
		{"empty", func(t *ui.Theme) { t.Accent = s.Color{} }},
		{"focus", func(t *ui.Theme) { t.Focus = s.RGB(170, 65, 125) }},
		{"alpha", func(t *ui.Theme) { t.Accent.A = 80 }},
		{"near black", func(t *ui.Theme) { t.Accent = s.RGB(1, 2, 3) }},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			for _, input := range inputs {
				t.Run(fmt.Sprintf("%s/hc=%t/%s", mode, hc, input.name), func(t *testing.T) {
					app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
					input.set(app.Theme)
					if allocs := testing.AllocsPerRun(50, func() {
						_ = theme.TokensPtrFor(app.Theme)
						_ = app.TokensPtr()
					}); allocs != 0 {
						t.Errorf("snapshot resolution allocated %g times, want zero", allocs)
					}
					if allocs := testing.AllocsPerRun(50, func() {
						_ = theme.TokensFor(app.Theme)
						_ = app.Tokens()
					}); allocs > 2 {
						t.Errorf("value-copy resolution allocated %g times, want <= 2", allocs)
					}
					// TokensFor receives only the native theme, with no editor overrides.
					app.Editor = nil
					if got, want := app.Tokens(), theme.TokensFor(app.Theme); !got.EqualValues(want) {
						t.Errorf("appearance tokens %+v differ from native tokens %+v", got, want)
					}
				})
			}
		}
	}
}

func TestShadowAndDisabledContracts(t *testing.T) {
	blackTok := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
	for name, sh := range map[string]theme.ShadowSpec{
		"None":        blackTok.Shadow.None,
		"Subtle":      blackTok.Shadow.Subtle,
		"Card":        blackTok.Shadow.Card,
		"Floating":    blackTok.Shadow.Floating,
		"Modal":       blackTok.Shadow.Modal,
		"LightSubtle": blackTok.Shadow.LightSubtle,
	} {
		if sh.Color.A != 0 {
			t.Errorf("OLED Black Shadow.%s alpha = %d, want 0", name, sh.Color.A)
		}
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		tok := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Tokens()
		if mode == theme.AppearanceLight {
			if tok.Shadow.LightSubtle != tok.Shadow.Subtle || tok.Shadow.LightSubtle.Color.A == 0 {
				t.Errorf("Light Shadow.LightSubtle = %+v, want Subtle %+v", tok.Shadow.LightSubtle, tok.Shadow.Subtle)
			}
		} else if tok.Shadow.LightSubtle != (theme.ShadowSpec{}) {
			t.Errorf("Dark Shadow.LightSubtle = %+v, want zero", tok.Shadow.LightSubtle)
		}
		levels := []theme.ShadowSpec{tok.Shadow.Subtle, tok.Shadow.Card, tok.Shadow.Floating, tok.Shadow.Modal}
		for i := 1; i < len(levels); i++ {
			if levels[i].Blur <= levels[i-1].Blur || levels[i].Color.A <= levels[i-1].Color.A {
				t.Errorf("%s shadow level %d (%+v) did not strengthen above level %d (%+v)",
					mode, i, levels[i], i-1, levels[i-1])
			}
		}
	}

	// Disabled text & icon must remain distinct from Text.Muted and quieter than Primary.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			tok := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc}).Tokens()
			if tok.Disabled.Text == tok.Text.Muted {
				t.Errorf("%s/hc=%t Disabled.Text must not equal readable Text.Muted", mode, hc)
			}
			disRatio := theme.ContrastRatio(tok.Disabled.Text, tok.Disabled.Surface)
			iconRatio := theme.ContrastRatio(tok.Disabled.Icon, tok.Disabled.Surface)
			priRatio := theme.ContrastRatio(tok.Text.Primary, tok.Surface.Canvas)
			if disRatio >= priRatio {
				t.Errorf("%s/hc=%t Disabled.Text contrast %.2f must stay quieter than Primary %.2f", mode, hc, disRatio, priRatio)
			}
			if disRatio < 1.8 || iconRatio < 1.8 {
				t.Errorf("%s/hc=%t Disabled text/icon contrast %.2f/%.2f too faint to perceive", mode, hc, disRatio, iconRatio)
			}
		}
	}
}

func TestNestedRadiusConcentricFormula(t *testing.T) {
	if got := theme.NestedRadius(theme.TokensFor(nil).Radius.Panel, theme.SpaceMicro); got != theme.TokensFor(nil).Radius.Micro {
		t.Errorf("NestedRadius(6, 4) = %v, want 2", got)
	}
	if got := theme.NestedRadius(theme.TokensFor(nil).Radius.Card, theme.SpaceHairline); got != theme.TokensFor(nil).Radius.Small {
		t.Errorf("NestedRadius(5, 2) = %v, want 3", got)
	}
	if got := theme.NestedRadius(theme.TokensFor(nil).Radius.Small, theme.SpaceControl); got != 0 {
		t.Errorf("NestedRadius(3, 12) = %v, want 0 (strict concentric)", got)
	}
	if got := theme.NestedRadius(theme.TokensFor(nil).Radius.Card, theme.TokensFor(nil).Radius.Card); got != 0 {
		t.Errorf("NestedRadius(5, 5) = %v, want 0", got)
	}
	if got := theme.NestedRadius(theme.RadiusPill, theme.SpaceMicro); got != theme.RadiusPill {
		t.Errorf("NestedRadius(Pill, 4) = %v, want Pill", got)
	}
	for _, bad := range [][2]float32{
		{float32(math.NaN()), 4},
		{12, float32(math.NaN())},
		{float32(math.Inf(1)), 4},
		{12, float32(math.Inf(-1))},
		{-4, 2},
	} {
		if got := theme.NestedRadius(bad[0], bad[1]); got != 0 {
			t.Errorf("NestedRadius(%v, %v) = %v, want 0", bad[0], bad[1], got)
		}
	}
}

func TestTypographyPresetsTable(t *testing.T) {
	want := []struct {
		name   string
		got    theme.TextStyle
		size   float32
		lh     float32
		weight s.Weight
		mono   bool
	}{
		{"TextDisplay", theme.TokensFor(nil).Typography.Style(theme.TextDisplay), 32, 1.2, s.Semibold, false},
		{"TypeTitle", theme.TokensFor(nil).Typography.Style(theme.TextTitle), 28, 1.3, s.Semibold, false},
		{"TextHeading", theme.TokensFor(nil).Typography.Style(theme.TextHeading), 20, 1.3, s.Semibold, false},
		{"TypeSection", theme.TokensFor(nil).Typography.Style(theme.TextSection), 18, 1.3, s.Semibold, false},
		{"TypeSubheading", theme.TokensFor(nil).Typography.Style(theme.TextSubheading), 16, 1.4, s.Semibold, false},
		{"TypeReading", theme.TokensFor(nil).Typography.Style(theme.TextReading), 16, 1.7, s.Regular, false},
		{"TypeBody", theme.TokensFor(nil).Typography.Style(theme.TextBody), 14, 1.6, s.Regular, false},
		{"TypeLabel", theme.TokensFor(nil).Typography.Style(theme.TextLabel), 13, 1.5, s.Medium, false},
		{"TypeCaption", theme.TokensFor(nil).Typography.Style(theme.TextCaption), 12, 1.5, s.Regular, false},
		{"TypeCode", theme.TokensFor(nil).Typography.Style(theme.TextCode), 12, 1.4, s.Regular, true},
		{"TypeMono", theme.TokensFor(nil).Typography.Style(theme.TextMono), 11, 1.4, s.Regular, true},
	}
	for _, tc := range want {
		if tc.got.Size != tc.size || tc.got.LineHeight != tc.lh || tc.got.Weight != tc.weight || (tc.got.Font != "") != tc.mono {
			t.Errorf("%s = %+v, want {Size:%v LineHeight:%v Weight:%v Mono:%v}",
				tc.name, tc.got, tc.size, tc.lh, tc.weight, tc.mono)
		}
	}
}

func TestTokensFollowLiveThemeOverrides(t *testing.T) {
	custom := theme.Theme(false)
	custom.Accent = s.Hex("#184f7c")
	custom.Background = s.Hex("#faf9f5")
	custom.Danger = s.Hex("#c42040")
	custom.Success = s.Hex("#167a44")
	custom.Warning = s.Hex("#b87000")
	tok := theme.TokensFor(custom)
	if tok.Action.Primary != custom.Accent {
		t.Errorf("Action.Primary = %v, want live override %v", tok.Action.Primary, custom.Accent)
	}
	if tok.Surface.Canvas != custom.Background {
		t.Errorf("Surface.Canvas = %v, want live override %v", tok.Surface.Canvas, custom.Background)
	}
	if tok.Mode != theme.AppearanceLight {
		t.Errorf("Mode = %v, want light", tok.Mode)
	}
	// Extreme pale Accent override must still produce WCAG-passing OnPrimary & InlineText.
	pale := theme.Theme(false)
	pale.Accent = s.Hex("#f5d742")
	paleTok := theme.TokensFor(pale)
	if r := theme.ContrastRatio(paleTok.Action.OnPrimary, paleTok.Action.Primary); r < theme.ContrastNormalText {
		t.Errorf("pale Accent OnPrimary contrast %.2f < 4.5", r)
	}
	if r := theme.ContrastRatio(paleTok.Action.InlineText, paleTok.Surface.Base); r < theme.ContrastNormalText {
		t.Errorf("pale Accent InlineText contrast %.2f < 4.5", r)
	}
	// ToneFromSeed across all 3 appearances must clear WCAG for extreme seeds.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		base := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Tokens().Surface.Base
		for _, seed := range []s.Color{s.Hex("#ffee33"), s.Hex("#123456"), s.Hex("#ff3399"), s.Hex("#00cc88")} {
			tone := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: false}).Tokens().ToneFromSeed(seed)
			for label, bg := range map[string]s.Color{
				"Surface":        theme.Composite(tone.Surface, base),
				"SurfaceHover":   theme.Composite(tone.SurfaceHover, base),
				"SurfacePressed": theme.Composite(tone.SurfacePressed, base),
			} {
				if r := theme.ContrastRatio(tone.Text, bg); r < theme.ContrastNormalText {
					t.Errorf("ToneFromSeed(%s, %s) Text on %s contrast %.2f < 4.5", theme.FormatHex(seed), mode, label, r)
				}
			}
			for label, bg := range map[string]s.Color{
				"Fill":        tone.Fill,
				"FillHover":   tone.FillHover,
				"FillPressed": tone.FillPressed,
			} {
				if r := theme.ContrastRatio(tone.OnFill, bg); r < theme.ContrastNormalText {
					t.Errorf("ToneFromSeed(%s, %s) OnFill on %s contrast %.2f < 4.5", theme.FormatHex(seed), mode, label, r)
				}
			}
			if r := theme.ContrastRatio(tone.Mark, base); r < theme.ContrastNonText {
				t.Errorf("ToneFromSeed(%s, %s) Mark on Base contrast %.2f < 3.0", theme.FormatHex(seed), mode, r)
			}
		}
	}
	if fallback := theme.TokensFor(nil); fallback.Mode != theme.AppearanceLight {
		t.Errorf("TokensFor(nil) mode = %v, want light", fallback.Mode)
	}
}

func TestLivePrimaryActionContrast(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			for _, name := range []string{"ink", "hover", "pressed"} {
				t.Run(name, func(t *testing.T) {
					app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
					native := app.Theme
					raised := app.Tokens().Surface.Raised
					nativeRampClearsBoundary := theme.ContrastRatio(native.AccentPressed, raised) >= theme.ContrastNonText
					switch name {
					case "ink":
						native.AccentText = native.Accent
					case "hover":
						native.AccentHover = native.AccentText
					case "pressed":
						native.AccentPressed = native.AccentText
					}
					before := *native
					original := [3]s.Color{native.Accent, native.AccentHover, native.AccentPressed}
					for _, tok := range []theme.Tokens{app.Tokens(), theme.TokensFor(native)} {
						action := tok.Action
						fills := [3]s.Color{action.Primary, action.PrimaryHover, action.PrimaryPressed}
						checkStateGroup(t, fills, action.OnPrimary)
						for i, fill := range fills {
							checkInk(t, "primary boundary", fill, tok.Surface.Base, theme.ContrastNonText)
							if nativeRampClearsBoundary && name == "ink" && action.Primary != original[0] {
								t.Errorf("resting fill changed from %v to %v while repairing the ink", original[0], action.Primary)
							}
							if nativeRampClearsBoundary && name != "ink" && theme.ContrastRatio(native.AccentText, original[i]) >= theme.ContrastNormalText && fill != original[i] {
								t.Errorf("passing fill %d changed from %v to %v", i, original[i], fill)
							}
						}
					}
					if *native != before {
						t.Error("resolving tokens mutated the host theme")
					}
				})
			}
		})
	}
}

func TestLiveAccentAloneDerivesPrimaryActionStates(t *testing.T) {
	for _, tc := range []struct {
		name string
		fill s.Color
		fit  bool
	}{
		{"red", s.Hex("#c42040"), false},
		{"pale yellow", s.Hex("#f5d742"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{})
			app.Theme.Accent = tc.fill
			for _, tok := range []theme.Tokens{app.Tokens(), theme.TokensFor(app.Theme)} {
				action := tok.Action
				if (action.Primary != tc.fill) != tc.fit {
					t.Errorf("primary fill %v has unexpected change from %v", action.Primary, tc.fill)
				}
				fills := [3]s.Color{action.Primary, action.PrimaryHover, action.PrimaryPressed}
				if checkStateGroup(t, fills, action.OnPrimary) >= 0 {
					t.Errorf("expected darker hover and pressed fills, got %v", fills)
				}
				for _, fill := range fills {
					checkInk(t, "primary boundary", fill, tok.Surface.Inset, theme.ContrastNonText)
				}
			}
		})
	}
}

func TestLivePassingPrimaryActionGroupIsPreserved(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{})
	native := app.Theme
	native.Accent = s.RGB(75, 20, 12)
	native.AccentHover = s.RGB(89, 25, 15)
	native.AccentPressed = s.RGB(104, 30, 18)
	want := [3]s.Color{native.Accent, native.AccentHover, native.AccentPressed}
	for _, tok := range []theme.Tokens{app.Tokens(), theme.TokensFor(native)} {
		action := tok.Action
		if got := [3]s.Color{action.Primary, action.PrimaryHover, action.PrimaryPressed}; got != want {
			t.Errorf("passing fills changed from %v to %v", want, got)
		}
	}
}

func TestDiffTokensForPartialCustomEditorTheme(t *testing.T) {
	partial := &editor.Theme{Added: s.Hex("#116633")}
	tok := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens()
	diff := theme.DiffTokensFor(tok.Surface.Base, theme.AppearanceLight, partial)
	if diff.AddedText != s.Hex("#116633") {
		t.Errorf("DiffTokensFor did not honor custom Added: got %s", theme.FormatHex(diff.AddedText))
	}
	for name, col := range map[string]s.Color{
		"AddedSurface":    diff.AddedSurface,
		"DeletedText":     diff.DeletedText,
		"DeletedSurface":  diff.DeletedSurface,
		"ModifiedText":    diff.ModifiedText,
		"ModifiedSurface": diff.ModifiedSurface,
	} {
		if col.A == 0 {
			t.Errorf("partial custom editor.Theme left Diff.%s transparent (A=0)", name)
		}
	}
	if r := theme.ContrastRatio(diff.DeletedText, theme.Composite(diff.DeletedSurface, tok.Surface.Base)); r < theme.ContrastNormalText {
		t.Errorf("partial custom Diff.DeletedText contrast %.2f < 4.5", r)
	}
}

func TestOLEDFloatingOpaqueAndStripsStaleShadow(t *testing.T) {
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		// Bright white backdrop to catch any alpha bleed from a translucent panel.
		ui.Box().Style(s.Size(s.Fill), s.Background(s.Hex("#ffffff")), s.Padding(32)).Children(func() {
			ui.Box().Style(
				s.Width(120),
				s.Height(80),
				s.Shadow(s.BoxShadow{Blur: 14, Spread: 8, Color: s.Hex("#ff0000")}), // pre-attached stale red shadow
				theme.Style(func(tk *theme.Tokens) s.Attr { return tk.Recipes.Floating }),
			).MaterialFunc(func() ui.Material {
				return tok.Get().FloatingMaterial()
			})
		})
	}, testkit.WithSize(200, 160), testkit.WithAppearanceOptions(theme.AppearanceOptions{
		Mode:          theme.AppearanceBlack,
		PanelMaterial: theme.PanelTranslucent,
	}))
	img := h.Image()
	// Interior of panel (around x=90, y=70) MUST be pure #000000, not #7f7f7f.
	center := img.RGBAAt(90, 70)
	if center.R != 0 || center.G != 0 || center.B != 0 {
		t.Fatalf("OLED FloatingStyle interior pixel = #%02x%02x%02x, want #000000 (no gray bleed)", center.R, center.G, center.B)
	}
	// Pixels outside the panel (e.g. x=24, y=70, 8 DIP outside left edge at x=32) must remain pure white (no red shadow).
	outside := img.RGBAAt(24, 70)
	if outside.R != 255 || outside.G != 255 || outside.B != 255 {
		t.Fatalf("OLED FloatingStyle leaked stale shadow outside panel: pixel(24,70) = #%02x%02x%02x, want #ffffff", outside.R, outside.G, outside.B)
	}

	// Translucent Light floating panel must become opaque when ReduceTransparency is enabled.
	renderLight := func(reduceTransparency bool) image.RGBA {
		lh := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Box().Style(s.Size(s.Fill), s.Background(s.Hex("#ff0000")), s.Padding(24)).Children(func() {
				ui.Box().Style(
					s.Width(100),
					s.Height(60),
					theme.Style(func(tk *theme.Tokens) s.Attr { return tk.Recipes.Floating }),
				).MaterialFunc(func() ui.Material {
					return tok.Get().FloatingMaterial()
				})
			})
		}, testkit.WithSize(160, 120), testkit.WithAppearanceOptions(theme.AppearanceOptions{
			Mode:          theme.AppearanceLight,
			PanelMaterial: theme.PanelTranslucent,
		}))
		lh.SetPreferences(ui.Preferences{ReduceTransparency: reduceTransparency})
		lh.Frame()
		src := lh.Image()
		cp := image.NewRGBA(src.Rect)
		copy(cp.Pix, src.Pix)
		return *cp
	}
	translucent := renderLight(false)
	reduced := renderLight(true)
	tPx := translucent.RGBAAt(70, 50)
	rPx := reduced.RGBAAt(70, 50)
	if rPx.G < 245 || rPx.B < 245 {
		t.Errorf("Light FloatingStyle with ReduceTransparency=true leaked red backdrop: #%02x%02x%02x", rPx.R, rPx.G, rPx.B)
	}
	if tPx == rPx {
		t.Errorf("Light FloatingStyle translucent pixel (%v) unexpectedly identical to ReduceTransparency pixel (%v)", tPx, rPx)
	}
}

func TestFloatingMaterialPreservesCallerChrome(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, PanelMaterial: theme.PanelTranslucent})
	tok := app.Tokens()
	render := func(apply func(ui.Element)) []byte {
		tt := testkit.New(t, func() {
			theme.AdoptAppearance(app)
			ui.Box().Style(s.Size(s.Fill), s.Background(s.Hex("#ffffff")), s.Padding(24)).Children(func() {
				el := ui.Box().Style(
					s.Width(100),
					s.Height(60),
					s.BorderWidth(3),
					s.BorderColor(s.Hex("#00ff00")),
					s.Radius(22),
				)
				apply(el)
			})
		}, testkit.WithSize(148, 108), testkit.WithoutTheme())
		defer tt.Close()
		tt.Frame()
		img := tt.Image()
		out := make([]byte, len(img.Pix))
		copy(out, img.Pix)
		return out
	}
	want := render(func(el ui.Element) {
		el.Style(s.Background(s.Hex("#000000")))
	})
	got := render(func(el ui.Element) {
		el.Style(
			s.Background(tok.Surface.Overlay),
			s.Shadow(s.BoxShadow{Blur: 14, Spread: 8, Color: s.Hex("#ff0000")}),
			tok.FloatingElevationStyle(),
		).Material(glass.Blur{Radius: 12}).Material(tok.FloatingMaterial())
	})
	if !bytes.Equal(got, want) {
		t.Error("OLED floating material differs from the opaque black reference with caller border and corners")
	}
}

func TestFloatingMaterialReduceTransparency(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelTranslucent})
			render := func(reduceTransparency bool) color.RGBA {
				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					ui.Box().Style(s.Size(s.Fill), s.Background(s.Hex("#ff0000")), s.Padding(24)).Children(func() {
						ui.Box().Style(
							s.Width(100),
							s.Height(60),
							theme.Style(func(tk *theme.Tokens) s.Attr { return s.Background(tk.Surface.Overlay) }),
						).MaterialFunc(func() ui.Material {
							return tok.Get().FloatingMaterial()
						})
					})
				}, testkit.WithSize(148, 108), testkit.WithAppearanceOptions(theme.AppearanceOptions{
					Mode:          mode,
					PanelMaterial: theme.PanelTranslucent,
				}))
				h.SetPreferences(ui.Preferences{ReduceTransparency: reduceTransparency})
				h.Frame()
				return h.Image().RGBAAt(74, 54)
			}
			tint := app.Overlay
			want := color.RGBA{R: tint.R, G: tint.G, B: tint.B, A: 255}
			if got := render(true); got != want {
				t.Errorf("reduced-transparency fill = %v, want opaque tint %v", got, want)
			}
			if got := render(false); got == want {
				t.Errorf("translucent fill = %v, want backdrop visible through tint", got)
			}
		})
	}
}

func TestFloatingFillReplacesTranslucentMaterialOnSameElement(t *testing.T) {
	tok := theme.ResolveOptions(theme.AppearanceOptions{
		Mode:          theme.AppearanceLight,
		PanelMaterial: theme.PanelTranslucent,
	}, false)
	translucent := s.Hex("#fc8414").Alpha(.5)
	if tok.FloatingMaterialFor(translucent) == nil {
		t.Fatal("PanelTranslucent FloatingMaterialFor(translucent) = nil, want blur material")
	}
	solid := s.Hex("#236ca3")
	var fill *ui.Signal[s.Color]
	h := testkit.New(t, func() {
		fill = ui.NewSignal(translucent)
		ui.Box().Style(s.Size(s.Fill), s.Background(s.Hex("#cc4800")), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Box().Style(
				s.Width(80),
				s.Height(80),
				s.Background(func() s.Color { return tok.FloatingFillFor(fill.Get()) }),
			).MaterialFunc(func() ui.Material {
				return tok.FloatingMaterialFor(fill.Get())
			})
		})
	}, testkit.WithSize(120, 120))
	want := color.RGBA{R: solid.R, G: solid.G, B: solid.B, A: 255}
	if before := h.Image().RGBAAt(60, 60); before == want {
		t.Fatalf("translucent initial fill unexpectedly matched solid %v", want)
	}
	fill.Set(solid)
	h.Frame()
	if got := h.Image().RGBAAt(60, 60); got != want {
		t.Errorf("floating fill = %v, want opaque caller color %v", got, want)
	}
}

func TestFloatingMaterialAndFillPolicyOnCustomTranslucentBackground(t *testing.T) {
	custom := s.Hex("#fc8414").Alpha(.5)
	opaqueCustom := color.RGBA{R: 0xfc, G: 0x84, B: 0x14, A: 0xff}
	blackPx := color.RGBA{R: 0, G: 0, B: 0, A: 255}

	for _, tc := range []struct {
		name      string
		opts      theme.AppearanceOptions
		rt        bool
		wantMat   bool
		wantPixel color.RGBA
		exactPx   bool
	}{
		{
			name:    "light-translucent",
			opts:    theme.AppearanceOptions{Mode: theme.AppearanceLight, PanelMaterial: theme.PanelTranslucent},
			rt:      false,
			wantMat: true,
		},
		{
			name:      "light-translucent-reduce-transparency",
			opts:      theme.AppearanceOptions{Mode: theme.AppearanceLight, PanelMaterial: theme.PanelTranslucent},
			rt:        true,
			wantMat:   false,
			wantPixel: opaqueCustom,
			exactPx:   true,
		},
		{
			name:      "dark-translucent-reduce-transparency",
			opts:      theme.AppearanceOptions{Mode: theme.AppearanceDark, PanelMaterial: theme.PanelTranslucent},
			rt:        true,
			wantMat:   false,
			wantPixel: opaqueCustom,
			exactPx:   true,
		},
		{
			name:      "light-solid",
			opts:      theme.AppearanceOptions{Mode: theme.AppearanceLight, PanelMaterial: theme.PanelSolid},
			rt:        false,
			wantMat:   false,
			wantPixel: opaqueCustom,
			exactPx:   true,
		},
		{
			name:      "dark-solid",
			opts:      theme.AppearanceOptions{Mode: theme.AppearanceDark, PanelMaterial: theme.PanelSolid},
			rt:        false,
			wantMat:   false,
			wantPixel: opaqueCustom,
			exactPx:   true,
		},
		{
			name:      "oled-translucent",
			opts:      theme.AppearanceOptions{Mode: theme.AppearanceBlack, PanelMaterial: theme.PanelTranslucent},
			rt:        false,
			wantMat:   false,
			wantPixel: blackPx,
			exactPx:   true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resolved := theme.ResolveOptions(tc.opts, tc.rt)
			if resolved.OpaqueFloating() == tc.wantMat {
				t.Fatalf("OpaqueFloating() = %t, want %t", resolved.OpaqueFloating(), !tc.wantMat)
			}
			if gotMat := resolved.FloatingMaterialFor(custom) != nil; gotMat != tc.wantMat {
				t.Fatalf("FloatingMaterialFor(custom) non-nil = %t, want %t", gotMat, tc.wantMat)
			}
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Box().Style(s.Size(s.Fill), s.Background(s.Hex("#0044ff")), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Box().Style(
						s.Size(80, 60),
						s.Background(func() s.Color { return tok.Get().FloatingFillFor(custom) }),
					).MaterialFunc(func() ui.Material {
						return tok.Get().FloatingMaterialFor(custom)
					})
				})
			}, testkit.WithSize(120, 100), testkit.WithAppearanceOptions(tc.opts), testkit.WithPreferences(ui.Preferences{ReduceTransparency: tc.rt}))
			px := h.Image().RGBAAt(60, 50)
			if tc.exactPx {
				if px != tc.wantPixel {
					t.Fatalf("pixel = %v, want exact opaque %v (no backdrop bleed)", px, tc.wantPixel)
				}
			} else if px == opaqueCustom {
				t.Fatalf("translucent pixel = %v unexpectedly opaque without backdrop bleed", px)
			}
		})
	}
}

func TestDefaultFocusHalo(t *testing.T) {
	for _, opts := range allAppearanceCombos() {
		focus := theme.NewAppearance(opts).Tokens().Focus
		halo, invalid := s.Color{}, s.Color{}
		if opts.HighContrast && opts.Mode != theme.AppearanceBlack {
			halo, invalid = focus.Ring.Alpha(.22), focus.InvalidRing.Alpha(.22)
		}
		if focus.Halo != halo || focus.InvalidHalo != invalid {
			t.Errorf("%s: focus and invalid halos = %v, %v, want %v, %v", comboName(opts), focus.Halo, focus.InvalidHalo, halo, invalid)
		}
	}
}

func TestPaintFocusRingGeometryAndHalo(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceBlack} {
		for _, invalid := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/invalid=%t", mode, invalid), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				tok := app.Tokens()
				tok.Focus.Width = 4
				tok.Focus.Offset = 7
				// Use a visible halo on both appearances to exercise OLED suppression.
				tok.Focus.Halo = s.Hex("#0080ff").Alpha(.5)
				tok.Focus.InvalidHalo = s.Hex("#ff0000").Alpha(.5)
				render := func(apply func(ui.Element)) []byte {
					tt := testkit.New(t, func() {
						theme.AdoptAppearance(app)
						ui.Box().Style(s.Size(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(24)).Children(func() {
							apply(ui.Box().Style(s.Width(64), s.Height(32), s.Radius(16)))
						})
					}, testkit.WithSize(112, 80), testkit.WithoutTheme())
					defer tt.Close()
					tt.Frame()
					img := tt.Image()
					out := make([]byte, len(img.Pix))
					copy(out, img.Pix)
					return out
				}
				want := render(func(el ui.Element) {
					el.DrawOver(func(p *ui.Painter, _ ui.Rect) {
						ring, halo := tok.Focus.Ring, tok.Focus.Halo
						if invalid {
							ring, halo = tok.Focus.InvalidRing, tok.Focus.InvalidHalo
						}
						// The element begins at (24, 24). The ring's inner edge
						// sits 7 DIP away and its outer edge sits 11 DIP away.
						if mode != theme.AppearanceBlack {
							p.Border(ui.Rect{X: 11, Y: 11, W: 90, H: 58}, halo, 2, 29)
						}
						p.Border(ui.Rect{X: 13, Y: 13, W: 86, H: 54}, ring, 4, 27)
					})
				})
				if got := render(func(el ui.Element) {
					el.DrawOver(func(p *ui.Painter, r ui.Rect) {
						tok.PaintFocusRing(p, r, 16, invalid)
					})
				}); !bytes.Equal(got, want) {
					t.Error("PaintFocusRing pixels differ from the expected radius, offset, width, or halo")
				}
			})
		}
	}
}

func TestInteractiveAndFocusRingCoexistence(t *testing.T) {
	renderRow := func(mode theme.AppearanceMode, selected, hovered, pressed, focused bool, ringOffset float32) []byte {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		tok := app.Tokens()
		if ringOffset >= 0 {
			tok.Focus.Offset = ringOffset
		}
		tt := testkit.New(t, func() {
			theme.AdoptAppearance(app)
			ui.Box().Style(s.Size(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(20)).Children(func() {
				row := ui.Box().Style(
					s.Width(160),
					s.Height(36),
					tok.InteractiveStyle(selected, hovered, pressed),
				)
				if selected {
					row.Draw(func(p *ui.Painter, r ui.Rect) {
						tok.PaintSelectionMark(p, r, ui.LeftToRight)
					})
				}
				if focused {
					row.DrawOver(func(p *ui.Painter, r ui.Rect) {
						tok.PaintFocusRing(p, r, tok.Radius.Control, false)
					})
				}
			})
		}, testkit.WithSize(200, 80), testkit.WithoutTheme())
		defer tt.Close()
		tt.Frame()
		img := tt.Image()
		out := make([]byte, len(img.Pix))
		copy(out, img.Pix)
		return out
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		states := []struct {
			name string
			pix  []byte
		}{
			{"focusedOnly", renderRow(mode, false, false, false, true, -1)},
			{"selectedOnly", renderRow(mode, true, false, false, false, -1)},
			{"focusedAndSelected", renderRow(mode, true, false, false, true, -1)},
			{"selectedHovered", renderRow(mode, true, true, false, false, -1)},
			{"selectedPressed", renderRow(mode, true, false, true, false, -1)},
		}
		for i := 0; i < len(states); i++ {
			for j := i + 1; j < len(states); j++ {
				if bytes.Equal(states[i].pix, states[j].pix) {
					t.Errorf("%s: states %q and %q rendered pixel-identical", mode, states[i].name, states[j].name)
				}
			}
		}

		// Changing Focus.Offset from 2 to 8 must visibly move the painted focus ring.
		off2 := renderRow(mode, false, false, false, true, 2)
		off8 := renderRow(mode, false, false, false, true, 8)
		if bytes.Equal(off2, off8) {
			t.Errorf("%s: PaintFocusRing ignored Focus.Offset change (2 vs 8 rendered identical)", mode)
		}
	}
}

func TestInteractiveSurfacePriority(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tok := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Tokens()
		idle := s.Transparent
		if mode == theme.AppearanceBlack {
			idle = tok.Surface.Canvas
		}
		for _, tc := range []struct {
			selected, highlighted, pressed bool
			want                           s.Color
		}{
			{false, false, false, idle},
			{false, true, false, tok.Surface.Hover},
			{false, false, true, tok.Surface.Pressed},
			{false, true, true, tok.Surface.Pressed},
			{true, false, false, tok.Selection.Surface},
			{true, true, false, tok.Selection.SurfaceHover},
			{true, false, true, tok.Selection.SurfacePressed},
			{true, true, true, tok.Selection.SurfacePressed},
		} {
			if got := tok.InteractiveSurface(tc.selected, tc.highlighted, tc.pressed); got != tc.want {
				t.Errorf("%s selected=%t highlighted=%t pressed=%t: got %v, want %v", mode, tc.selected, tc.highlighted, tc.pressed, got, tc.want)
			}
		}
	}
}

func TestInteractiveMarkFollowsRowDirection(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
			for _, window := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
				opposite := ui.RightToLeft
				if window == ui.RightToLeft {
					opposite = ui.LeftToRight
				}
				for _, tc := range []struct {
					scope string
					dir   ui.Direction
				}{{"window", window}, {"container", opposite}, {"row", opposite}} {
					t.Run(fmt.Sprintf("%s/hc=%t/%s/%s", mode, highContrast, window, tc.scope), func(t *testing.T) {
						checkInteractiveMark(t, app, window, tc.dir, tc.scope)
					})
				}
			}
		}
	}
}

func checkInteractiveMark(t *testing.T, app *theme.Appearance, window, dir ui.Direction, scope string) {
	t.Helper()
	tok := app.Tokens()
	var markDir ui.Direction
	var rowEl ui.Element
	tt := testkit.New(t, func() {
		c := ui.Current()
		theme.AdoptAppearance(app)
		host := ui.Column().Style(s.Size(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(20))
		if scope == "container" {
			host.Direction(dir)
		}
		host.Children(func() {
			row := ui.Row().Label("Row").Style(
				s.Width(s.Fill),
				s.Height(36),
				s.Padding(0, 12),
				tok.InteractiveStyle(true, false, false),
			)
			if scope == "row" {
				row.Direction(dir)
			}
			row.Draw(func(p *ui.Painter, r ui.Rect) {
				tok.PaintSelectionMark(p, r, markDir)
			}).DrawOver(func(p *ui.Painter, r ui.Rect) {
				tok.PaintFocusRing(p, r, tok.Radius.Control, false)
			})
			rowEl = row
			row.Children(func() {
				if scope == "window" {
					markDir = ui.Untrack(c.Direction)
					ui.Watch(c.Direction, func(d, _ ui.Direction) {
						markDir = d
						row.Repaint()
					})
				} else {
					markDir = ui.Untrack(c.Direction)
				}
				ui.Text("Content")
			})
		})
	}, testkit.WithSize(200, 80), testkit.WithoutTheme())
	defer tt.Close()
	tt.SetDirection(window)
	row, okRow := tt.Find("Row")
	content, okContent := tt.Find("Content")
	if !okRow || !okContent {
		t.Fatal("missing row or content")
	}
	if markDir != dir {
		t.Fatalf("resolved direction = %v, want %v", markDir, dir)
	}
	left, right, y := int(row.X)+4, int(row.X+row.W)-5, int(row.Y+row.H/2)
	start, end := left, right
	if dir == ui.RightToLeft {
		start, end = right, left
	}
	img := tt.Image()
	mark, face := img.RGBAAt(start, y), img.RGBAAt(end, y)
	if edge := img.RGBAAt(int(row.X+row.W/2), int(row.Y)); edge != face {
		t.Fatalf("selected row perimeter = %v, want row face %v", edge, face)
	}
	if mark != rgbaOf(tok.Selection.Mark) || mark == face {
		t.Fatalf("logical start/end = %v and %v, want mark %v", mark, face, rgbaOf(tok.Selection.Mark))
	}
	// Repainting the selection mark must not move row or content layout bounds.
	rowEl.Repaint()
	tt.Frame()
	if got, _ := tt.Find("Row"); got != row {
		t.Fatalf("row bounds changed from %v to %v", row, got)
	}
	if got, _ := tt.Find("Content"); got != content {
		t.Fatalf("content moved from %v to %v", content, got)
	}
	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("unexpected untracked reads: %v", got)
	}
}

func TestContrastHelpersAndFormatting(t *testing.T) {
	bg := s.Hex("#ffffff")
	halfBlack := s.Hex("#000000").Alpha(.5)
	comp := theme.Composite(halfBlack, bg)
	if comp.A != 255 || comp.R < 126 || comp.R > 129 {
		t.Errorf("Composite(50%% black on white) = %v, want opaque mid-gray", comp)
	}
	if got := theme.ContrastGrade(8.0); got != "AAA" {
		t.Errorf("grade(8.0) = %q, want AAA", got)
	}
	if got := theme.ContrastGrade(5.0); got != "AA" {
		t.Errorf("grade(5.0) = %q, want AA", got)
	}
	if got := theme.ContrastGrade(3.2); got != "AA Large" {
		t.Errorf("grade(3.2) = %q, want AA Large", got)
	}
	if got := theme.ContrastGrade(2.0); got != "Fail" {
		t.Errorf("grade(2.0) = %q, want Fail", got)
	}
	if got := theme.ContrastGradeFor(3.2, theme.ContrastRequireNonText); got != "AA UI" {
		t.Errorf("ContrastGradeFor(3.2, NonText) = %q, want AA UI", got)
	}
	if got := theme.ContrastGradeFor(3.2, theme.ContrastRequireText); got != "Fail" {
		t.Errorf("ContrastGradeFor(3.2, Text) = %q, want Fail", got)
	}
	ink := theme.ContrastInk(s.Hex("#1e1e1c"), s.Hex("#ffffff"), s.Hex("#111110"))
	if ink != s.Hex("#ffffff") {
		t.Errorf("ContrastInk on dark = %v, want white", ink)
	}
	if got := theme.FormatHex(s.Hex("#2867a8")); got != "#2867a8" {
		t.Errorf("FormatHex opaque = %q, want #2867a8", got)
	}
	if got := theme.FormatHex(s.Hex("#000000").Alpha(.5)); got != "#000000 · 50%" {
		t.Errorf("FormatHex translucent = %q, want #000000 · 50%%", got)
	}
}

func TestScaleAndRecipesRenderCleanly(t *testing.T) {
	if theme.ControlHeightSmall != 28 || theme.ControlHeightMedium != 36 || theme.ControlHeightLarge != 44 {
		t.Fatalf("control height ladder mismatch: %v/%v/%v",
			theme.ControlHeightSmall, theme.ControlHeightMedium, theme.ControlHeightLarge)
	}
	if theme.DurationPress >= theme.DurationFast || theme.DurationRelease <= theme.DurationSlow {
		t.Fatalf("tactile motion duration ordering mismatch: press=%v release=%v",
			theme.DurationPress, theme.DurationRelease)
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Column().Style(s.Size(s.Fill), s.Gap(theme.SpaceTight), s.Padding(theme.SpaceGroup)).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Padding(theme.SpaceControl),
					theme.Style(func(tk *theme.Tokens) s.Attr { return tk.Recipes.Panel }),
				).Children(func() {
					ui.Text("Panel").Style(theme.TextRoleStyle(theme.TextSection))
					ui.Text("Body copy").Style(theme.TextRoleStyle(theme.TextBody))
					ui.Text("tok.Surface.Base").Style(theme.TextRoleStyle(theme.TextMono))
				})
				ui.Box().Style(s.Width(s.Fill), s.Height(theme.ControlHeightMedium), theme.Style(func(tk *theme.Tokens) s.Attr { return tk.Recipes.Inset }))
				ui.Box().Style(s.Width(s.Fill), s.Height(theme.ControlHeightMedium), theme.Style(func(tk *theme.Tokens) s.Attr { return tk.Recipes.Control }))
				ui.Box().Style(s.Width(s.Fill), s.Height(theme.ControlHeightSmall), theme.Style(func(tk *theme.Tokens) s.Attr { return tk.Recipes.Floating })).
					MaterialFunc(func() ui.Material { return tok.Get().FloatingMaterial() })
				ui.Box().Style(s.Width(s.Fill), s.Height(theme.ControlHeightCompact), theme.Style(func(tk *theme.Tokens) s.Attr {
					return tk.ToneSurfaceStyle(tk.Status.Success, false)
				}))
				ui.Box().Style(s.Width(s.Fill), s.Height(theme.ControlHeightCompact), theme.Style(func(tk *theme.Tokens) s.Attr {
					return tk.ToneInteractiveStateStyle(tk.Accent.Purple, true, true, false)
				}))
				ui.ButtonBase().Label("Primary").Style(s.Height(theme.ControlHeightSmall), theme.Style(func(tk *theme.Tokens) s.Attr {
					return tk.Recipes.ButtonPrimary
				}))
				ui.ButtonBase().Label("Neutral").Style(s.Height(theme.ControlHeightSmall), theme.Style(func(tk *theme.Tokens) s.Attr {
					return tk.Recipes.ButtonNeutral
				}))
				ui.ButtonBase().Label("Quiet").Style(s.Height(theme.ControlHeightSmall), theme.Style(func(tk *theme.Tokens) s.Attr {
					return tk.Recipes.ButtonQuiet
				}))
				ui.ButtonBase().Label("Danger").Style(s.Height(theme.ControlHeightSmall), theme.Style(func(tk *theme.Tokens) s.Attr {
					return tk.Recipes.ButtonDanger
				}))
				ui.ButtonBase().Label("Selected").Style(s.Height(theme.ControlHeightSmall), theme.Style(func(tk *theme.Tokens) s.Attr {
					return tk.Recipes.ButtonSelected
				}))
				ui.Box().Style(s.Width(s.Fill), s.Height(theme.ControlHeightSmall), theme.Style(func(tk *theme.Tokens) s.Attr {
					return tk.Recipes.InputSurface
				}))
				ui.Box().Style(s.Width(s.Fill), s.Height(theme.ControlHeightSmall), theme.Style(func(tk *theme.Tokens) s.Attr {
					return tk.Recipes.MenuItem
				}))
				ui.Box().Style(s.Width(s.Fill), s.Height(theme.ControlHeightSmall), theme.Style(func(tk *theme.Tokens) s.Attr {
					return tk.Recipes.TreeRow
				}))
				tk := tok.Peek()
				tk.ConfigureFocusRing(ui.Box().Focusable().Style(s.Width(s.Fill), s.Height(theme.ControlHeightSmall)), false)
				ui.Box().Style(s.Width(s.Fill), s.Height(theme.ControlHeightSmall), theme.Style(func(tk *theme.Tokens) s.Attr {
					return tk.InteractiveStyle(true, false, false)
				}))
				ui.Box().Style(s.Width(s.Fill), s.Height(theme.ControlHeightSmall), theme.Style(func(tk *theme.Tokens) s.Attr {
					return tk.Recipes.Disabled
				}))
			})
		}, testkit.WithSize(400, 760), testkit.WithMode(mode))
		if !h.HasText("Panel") || !h.HasText("tok.Surface.Base") {
			t.Fatalf("mode %s failed to render recipe elements", mode)
		}
	}
}

func TestFloatingElevationStyleAndIconWell(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := app.Tokens()
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(24), s.Gap(12)).Children(func() {
						ui.Box().Style(
							s.Width(120),
							s.Height(60),
							s.Background(tok.Surface.Overlay),
							s.BorderWidth(theme.BorderWidthBase),
							s.BorderColor(tok.Border.Floating),
							s.Radius(theme.TokensFor(nil).Radius.Panel),
							s.Shadow(s.BoxShadow{Blur: 14, Spread: 8, Color: s.Hex("#ff0000")}),
							theme.Style(func(tk *theme.Tokens) s.Attr { return tk.FloatingElevationStyle() }),
						)
						ui.Box().Style(
							s.Width(36),
							s.Height(36),
							s.Radius(9),
							theme.Style(func(tk *theme.Tokens) s.Attr { return tk.IconWellStyle(tk.Brand.Primary) }),
						)
					})
				}, testkit.WithSize(200, 180), testkit.WithAppearanceOptions(theme.AppearanceOptions{
					Mode:         mode,
					HighContrast: hc,
				}))
				img := h.Image()
				below := img.RGBAAt(84, 90)
				canvasPx := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
				if mode == theme.AppearanceBlack {
					if below != canvasPx {
						t.Errorf("OLED FloatingElevationStyle leaked shadow: %v != %v", below, canvasPx)
					}
				} else if below == canvasPx {
					t.Errorf("%s FloatingElevationStyle did not cast shadow below panel", mode)
				}
				wellCenter := img.RGBAAt(24+18, 24+60+12+18)
				if wellCenter.R <= wellCenter.B {
					t.Errorf("%s/hc=%t IconWellStyle lost warm brand tint: %v", mode, hc, wellCenter)
				}

				// Verify IconWellGlyph meets WCAG icon contrast (>=3:1 normal, >=4.5:1 HC)
				// across brand, theme accent, secondary, zero-alpha, and translucent seeds.
				overlayRef := s.Hex("#ffffff")
				fillAlpha := float32(.10)
				if hc {
					fillAlpha = .08
				}
				switch mode {
				case theme.AppearanceDark:
					overlayRef = s.Hex("#2a2a27")
					fillAlpha = .16
					if hc {
						fillAlpha = .12
					}
				case theme.AppearanceBlack:
					overlayRef = s.Hex("#000000")
					fillAlpha = .16
					if hc {
						fillAlpha = .12
					}
				}
				minRatio := theme.ContrastNonText
				if hc {
					minRatio = theme.ContrastNormalText
				}
				seeds := []s.Color{
					tok.Brand.Primary,
					app.Theme.Accent,
					tok.Text.Secondary,
					s.Color{},
					tok.Brand.Primary.Alpha(.25),
				}
				for _, seed := range seeds {
					glyph := tok.IconWellGlyph(seed)
					if glyph.A != 255 {
						t.Fatalf("mode=%v hc=%v seed=%+v: IconWellGlyph must be opaque, got %+v", mode, hc, seed, glyph)
					}
					eff := seed
					if eff.A == 0 {
						eff = tok.Text.Secondary
					}
					opaque := s.RGB(eff.R, eff.G, eff.B)
					var wellBg s.Color
					if mode == theme.AppearanceBlack {
						wellBg = overlayRef.Mix(opaque, fillAlpha)
					} else {
						wellBg = theme.Composite(opaque.Alpha(fillAlpha), overlayRef)
					}
					if ratio := theme.ContrastRatio(tok.IconWellText(seed), wellBg); ratio < theme.ContrastNormalText {
						t.Fatalf("monogram contrast %.2f for seed %+v", ratio, seed)
					}
					if ratio := theme.ContrastRatio(glyph, wellBg); ratio < minRatio {
						t.Fatalf("mode=%v hc=%v seed=%+v: IconWellGlyph %+v on %+v contrast %.2f < %.1f", mode, hc, seed, glyph, wellBg, ratio, minRatio)
					}
				}
			})
		}
	}
}

func checkBlackFaces(t *testing.T, tok theme.Tokens, black s.Color) {
	t.Helper()
	for name, col := range map[string]s.Color{
		"Surface.Canvas":         tok.Surface.Canvas,
		"Surface.Subtle":         tok.Surface.Subtle,
		"Surface.Base":           tok.Surface.Base,
		"Surface.Inset":          tok.Surface.Inset,
		"Surface.Raised":         tok.Surface.Raised,
		"Surface.Overlay":        tok.Surface.Overlay,
		"Disabled.Surface":       tok.Disabled.Surface,
		"Brand.Surface":          tok.Brand.Surface,
		"Status.Neutral.Surface": tok.Status.Neutral.Surface,
		"Status.Info.Surface":    tok.Status.Info.Surface,
		"Status.Success.Surface": tok.Status.Success.Surface,
		"Status.Warning.Surface": tok.Status.Warning.Surface,
		"Status.Danger.Surface":  tok.Status.Danger.Surface,
		"Accent.Brand.Surface":   tok.Accent.Brand.Surface,
		"Accent.Blue.Surface":    tok.Accent.Blue.Surface,
		"Accent.Indigo.Surface":  tok.Accent.Indigo.Surface,
		"Accent.Purple.Surface":  tok.Accent.Purple.Surface,
		"Accent.Teal.Surface":    tok.Accent.Teal.Surface,
		"Accent.Green.Surface":   tok.Accent.Green.Surface,
		"Accent.Amber.Surface":   tok.Accent.Amber.Surface,
		"Accent.Rose.Surface":    tok.Accent.Rose.Surface,
	} {
		if col != black {
			t.Fatalf("OLED Black %s = %s, want #000000", name, theme.FormatHex(col))
		}
	}
}

func TestOLEDFullOrthogonalInvariants(t *testing.T) {
	// Start with each preset, accent and contrast combination; OLED overrides both preset slots.
	for _, o := range accentCombos() {
		if o.Mode == theme.AppearanceBlack {
			continue
		}
		o.Mode = theme.AppearanceBlack
		for _, o.Radius = range []theme.RadiusStyle{theme.RadiusCompact, theme.RadiusSharp, theme.RadiusSoft} {
			for _, o.PanelMaterial = range []theme.PanelMaterial{theme.PanelSolid, theme.PanelTranslucent} {
				for _, o.Tint = range []theme.Tint{{}, theme.TintPercent(0), theme.TintPercent(100)} {
					tok := theme.NewAppearance(o).Tokens()
					checkBlackFaces(t, tok, s.RGB(0, 0, 0))
					sh := tok.Shadow
					for _, level := range []theme.ShadowSpec{sh.None, sh.Subtle, sh.Card, sh.Floating, sh.Modal} {
						if level.Color.A != 0 {
							t.Fatalf("visible OLED shadow at %+v", o)
						}
					}
					if tok.Focus.Halo.A != 0 || tok.Focus.Halo != (s.Color{}) {
						t.Fatalf("visible OLED halo at %+v", o)
					}
				}
			}
		}
	}
}

func TestPresetElevationMonotonicity(t *testing.T) {
	for _, o := range allPresetCombos() {
		if o.Mode == theme.AppearanceBlack {
			continue
		}
		surf := theme.NewAppearance(o).Tokens().Surface
		levels := []s.Color{surf.Inset, surf.Base, surf.Subtle, surf.Canvas, surf.Raised, surf.Overlay}
		if o.LightPreset == theme.PresetPaperSlate {
			levels[0], levels[1] = surf.Base, surf.Inset
		}
		if o.Mode == theme.AppearanceDark {
			levels = []s.Color{surf.Inset, surf.Canvas, surf.Subtle, surf.Base, surf.Raised, surf.Overlay}
			if o.DarkPreset == theme.PresetQuietNoir {
				levels[0], levels[1] = surf.Canvas, surf.Inset
			}
		}
		for i := 1; i < len(levels); i++ {
			if theme.RelativeLuminance(levels[i]) < theme.RelativeLuminance(levels[i-1]) {
				t.Errorf("%s elevation step %d", comboName(o), i)
			}
		}
	}
}

func TestTokensAccentSeedPreservesRawLiveThemeAccent(t *testing.T) {
	rawSeed := s.Hex("#f5d742")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			app.Theme.Accent = rawSeed
			for _, tok := range []theme.Tokens{app.Tokens(), theme.TokensFor(app.Theme)} {
				if tok.AccentSeed() != rawSeed {
					t.Fatalf("mode=%s AccentSeed() = %v, want %v", mode, tok.AccentSeed(), rawSeed)
				}
				if mode == theme.AppearanceLight && tok.AccentSeed() == tok.Action.Primary {
					t.Fatalf("mode=%s expected AccentSeed() (%v) to differ from contrast-fitted Action.Primary (%v)", mode, tok.AccentSeed(), tok.Action.Primary)
				}
			}

			// Explicit zero native Accent stays zero instead of falling back to Action.Primary.
			app.Theme.Accent = s.Color{}
			for _, tok := range []theme.Tokens{app.Tokens(), theme.TokensFor(app.Theme)} {
				if tok.AccentSeed() != (s.Color{}) {
					t.Fatalf("mode=%s zero Theme.Accent yielded AccentSeed() = %v, want zero", mode, tok.AccentSeed())
				}
			}
		})
	}

	manual := theme.Tokens{Action: theme.ActionTokens{Primary: rawSeed}}
	if manual.AccentSeed() != rawSeed {
		t.Fatalf("manual Tokens AccentSeed() = %v, want Action.Primary %v", manual.AccentSeed(), rawSeed)
	}
}

func TestDarkStatusBorderContrastAndOLEDBorderHierarchy(t *testing.T) {
	for _, opts := range allPresetCombos() {
		if opts.Mode != theme.AppearanceDark {
			continue
		}
		tok := theme.NewAppearance(opts).Tokens()
		backdrops := []struct {
			name string
			col  s.Color
		}{
			{"Canvas", tok.Surface.Canvas},
			{"Base", tok.Surface.Base},
			{"Raised", tok.Surface.Raised},
			{"Overlay", theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)},
		}
		statusBorders := []struct {
			name string
			col  s.Color
		}{
			{"Action.DangerBorder", tok.Action.DangerBorder},
			{"Status.Danger.Border", tok.Status.Danger.Border},
			{"Status.Success.Border", tok.Status.Success.Border},
		}
		for _, sb := range statusBorders {
			for _, bd := range backdrops {
				if r := theme.ContrastRatio(sb.col, bd.col); r < theme.ContrastNonText {
					t.Errorf("%s %s on %s = %.2f:1, want >= %.1f:1", comboName(opts), sb.name, bd.name, r, theme.ContrastNonText)
				}
			}
		}
	}

	oled := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
	b := oled.Border
	ladder := []struct {
		name string
		col  s.Color
	}{
		{"Frame", b.Frame},
		{"Hairline", b.Hairline},
		{"Subtle", b.Subtle},
		{"Base", b.Base},
		{"Control", b.Control},
		{"Strong", b.Strong},
	}
	for i := 1; i < len(ladder); i++ {
		prevLum := theme.RelativeLuminance(ladder[i-1].col)
		curLum := theme.RelativeLuminance(ladder[i].col)
		if curLum <= prevLum {
			t.Errorf("OLED border ladder not strictly ascending: %s (%v) <= %s (%v)", ladder[i].name, ladder[i].col, ladder[i-1].name, ladder[i-1].col)
		}
	}
	if r := theme.ContrastRatio(oled.Focus.Ring, b.Control); r < theme.ContrastNonText {
		t.Errorf("OLED Focus.Ring on Border.Control = %.2f:1, want >= %.1f:1", r, theme.ContrastNonText)
	}
}
