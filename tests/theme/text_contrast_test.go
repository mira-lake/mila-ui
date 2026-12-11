package theme_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNeutralInkFollowsLiveBackdrops(t *testing.T) {
	for _, tc := range []struct {
		name       string
		mode       theme.AppearanceMode
		background s.Color
		base       s.Color
		hover      s.Color
		pressed    s.Color
	}{
		{name: "light canvas", mode: theme.AppearanceLight, background: s.Hex("#d6d6d6")},
		{name: "dark canvas", mode: theme.AppearanceDark, background: s.Hex("#404040")},
		{
			name: "light tinted surfaces", mode: theme.AppearanceLight, background: s.Hex("#b9cbd5"),
			base: s.Hex("#bccab3").Alpha(.75), hover: s.Hex("#b3c2a9"), pressed: s.Hex("#a4b49a"),
		},
		{
			name: "dark tinted surfaces", mode: theme.AppearanceDark, background: s.Hex("#38464e"),
			base: s.Hex("#526150").Alpha(.75), hover: s.Hex("#46564a"), pressed: s.Hex("#4b5c50"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, hc := range []bool{false, true} {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode, HighContrast: hc})
				app.Theme.Background = tc.background
				if tc.base.A != 0 {
					app.Theme.Surface = tc.base
					app.Theme.SurfaceHover = tc.hover
					app.Theme.SurfacePressed = tc.pressed
				}
				for _, tok := range []theme.Tokens{theme.TokensFor(app.Theme), app.Tokens()} {
					if tok.HighContrast != hc || tok.Surface.Canvas != tc.background || tok.Surface.Base != app.Theme.Surface {
						t.Fatalf("resolved theme does not reflect the host: HighContrast=%t Canvas=%v Base=%v", tok.HighContrast, tok.Surface.Canvas, tok.Surface.Base)
					}
					checkNeutralContrast(t, tok)
					secondary := theme.ContrastRatio(tok.Text.Secondary, tok.Surface.Canvas)
					tertiary := theme.ContrastRatio(tok.Text.Tertiary, tok.Surface.Canvas)
					muted := theme.ContrastRatio(tok.Text.Muted, tok.Surface.Canvas)
					if !(secondary > tertiary && tertiary > muted) {
						t.Errorf("supporting text hierarchy changed: secondary %.2f, tertiary %.2f, muted %.2f", secondary, tertiary, muted)
					}
				}
			}
		})
	}
}

func checkNeutralContrast(t *testing.T, tok theme.Tokens) {
	t.Helper()
	check := func(role string, ink, bg s.Color) {
		t.Helper()
		ratio := theme.ContrastRatio(ink, bg)
		if ratio < theme.ContrastNormalText {
			t.Errorf("%s: %s on %s = %.3f:1, want at least 4.5:1", role, theme.FormatHex(ink), theme.FormatHex(bg), ratio)
		}
	}
	surf := tok.Surface
	check("Text.OnInverse", tok.Text.OnInverse, theme.Composite(surf.Inverse, surf.Canvas))
	for _, bg := range []s.Color{surf.Canvas, surf.Base, surf.Inset, surf.Subtle, surf.Raised, surf.Overlay} {
		bg = theme.Composite(bg, surf.Canvas)
		check("Text.Primary", tok.Text.Primary, bg)
		check("Text.Secondary", tok.Text.Secondary, bg)
		check("Text.Tertiary", tok.Text.Tertiary, bg)
		check("Text.Muted", tok.Text.Muted, bg)
		check("Chart.Axis", tok.Chart.Axis, bg)
		check("Action.OnGhost", tok.Action.OnGhost, bg)
	}
	for _, bg := range []s.Color{surf.Hover, surf.Pressed} {
		check("Text.Tertiary", tok.Text.Tertiary, theme.Composite(bg, surf.Canvas))
		check("Action.OnGhost", tok.Action.OnGhost, theme.Composite(bg, surf.Canvas))
	}
	for _, bg := range []s.Color{tok.Action.Secondary, tok.Action.SecondaryHover, tok.Action.SecondaryPressed} {
		check("Action.OnSecondary", tok.Action.OnSecondary, theme.Composite(bg, surf.Canvas))
	}
	for _, bg := range []s.Color{surf.Canvas, surf.Base, surf.Inset} {
		bg = theme.Composite(bg, surf.Canvas)
		for _, wash := range []s.Color{tok.Selection.Surface, tok.Selection.SurfaceHover, tok.Selection.SurfacePressed} {
			check("Selection.Text", tok.Selection.Text, theme.Composite(wash, bg))
		}
		for _, wash := range []s.Color{tok.Status.Neutral.Surface, tok.Status.Neutral.SurfaceHover, tok.Status.Neutral.SurfacePressed} {
			check("Status.Neutral.Text", tok.Status.Neutral.Text, theme.Composite(wash, bg))
		}
	}
}

func TestNeutralInkPreservesPresetColors(t *testing.T) {
	for _, opts := range allAppearanceCombos() {
		t.Run(comboName(opts), func(t *testing.T) {
			app := theme.NewAppearance(opts)
			want := [4]s.Color{
				app.Theme.Text, s.Hex("#525049"), s.Hex("#5e5b54"), s.Hex("#69665e"),
			}
			switch opts.Mode {
			case theme.AppearanceDark:
				want = [4]s.Color{app.Theme.Text, s.Hex("#c2bfb6"), s.Hex("#a8a59c"), s.Hex("#9d9a91")}
			case theme.AppearanceBlack:
				want = [4]s.Color{app.Theme.Text, s.Hex("#c6c6c6"), s.Hex("#a8a8a8"), s.Hex("#949494")}
			}
			if opts.HighContrast {
				want = [4]s.Color{app.Theme.Text, s.Hex("#22211c"), s.Hex("#3b3933"), s.Hex("#4d4b44")}
				if opts.Mode != theme.AppearanceLight {
					want = [4]s.Color{app.Theme.Text, s.Hex("#e0e0e0"), s.Hex("#cacaca"), s.Hex("#b5b5b5")}
				}
			}
			for _, tok := range []theme.Tokens{app.Tokens(), theme.TokensFor(app.Theme), theme.NewAppearance(opts).Tokens()} {
				got := [4]s.Color{tok.Text.Primary, tok.Text.Secondary, tok.Text.Tertiary, tok.Text.Muted}
				if got != want || tok.Chart.Axis != want[2] {
					t.Errorf("preset text = %v, axis = %v, want text %v, axis %v", got, tok.Chart.Axis, want, want[2])
				}
				checkNeutralContrast(t, tok)
			}
		})
	}
}

func TestNeutralInkUsesExplicitReadableThemeText(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	app.Theme.Text = s.Hex("#29394a").Alpha(.85)
	original := *app.Theme
	if got := app.Tokens().Text.Primary; got != original.Text {
		t.Fatalf("readable host Text changed from %v to %v", original.Text, got)
	}

	app.Theme.Text = s.Hex("#aea9a4")
	original = *app.Theme
	tok := app.Tokens()
	if tok.Text.Primary == original.Text {
		t.Fatal("unreadable host Text was passed through as Text.Primary")
	}
	checkNeutralContrast(t, tok)
	if *app.Theme != original {
		t.Fatal("token resolution modified the host theme")
	}
}

func TestNeutralActionOnMixedPolaritySurfaces(t *testing.T) {
	light := theme.Theme(false)
	light.Surface = s.Hex("#000000")
	light.SurfaceHover = s.Hex("#ffffff")
	light.SurfacePressed = s.Hex("#000000")
	tok := theme.TokensFor(light)
	for _, bg := range []s.Color{light.Surface, light.SurfaceHover} {
		if got := theme.ContrastRatio(tok.Action.OnSecondary, bg); got < theme.ContrastNormalText {
			t.Errorf("mixed-polarity ink %v on %v = %.3f:1, want at least 4.5:1", tok.Action.OnSecondary, bg, got)
		}
	}

	// Black, white and #777 together admit no single AA foreground luminance.
	light.SurfacePressed = s.Hex("#777777")
	tok = theme.TokensFor(light)
	worst := func(ink s.Color) float64 {
		return min(theme.ContrastRatio(ink, light.Surface),
			theme.ContrastRatio(ink, light.SurfaceHover), theme.ContrastRatio(ink, light.SurfacePressed))
	}
	best := 0.0
	for gray := range 256 {
		v := uint8(gray)
		best = max(best, worst(s.RGB(v, v, v)))
	}
	if got := worst(tok.Action.OnSecondary); got != best || got >= theme.ContrastNormalText {
		t.Errorf("mixed-polarity fallback %v reaches %.3f:1, want best available gray at %.3f:1", tok.Action.OnSecondary, got, best)
	}
}

func TestNeutralInkWithUnknownCanvasBackdrop(t *testing.T) {
	host := theme.Theme(false)
	host.Background = s.Hex("#191919").Alpha(.5)
	host.Surface = s.Hex("#d6d6d6")
	tok := theme.TokensFor(host)
	if tok.Surface.Canvas != host.Background {
		t.Fatalf("resolved canvas = %v, want host canvas %v", tok.Surface.Canvas, host.Background)
	}
	if got := theme.ContrastRatio(tok.Text.Muted, tok.Surface.Base); got < theme.ContrastNormalText {
		t.Errorf("Muted on the known opaque base = %.3f:1, want at least 4.5:1", got)
	}
}

func TestCustomNeutralInkZeroAlloc(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	app.Theme.Background = s.Hex("#404040")
	if allocs := testing.AllocsPerRun(100, func() {
		_ = theme.TokensPtrFor(app.Theme)
		_ = app.TokensPtr()
	}); allocs != 0 {
		t.Errorf("live custom snapshot resolution allocated %.1f times, want zero", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() {
		_ = theme.TokensFor(app.Theme)
		_ = app.Tokens()
	}); allocs > 2 {
		t.Errorf("live custom value-copy resolution allocated %.1f times, want <= 2 (Native deep copies)", allocs)
	}
}

func BenchmarkTokens(b *testing.B) {
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true})
	custom := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	custom.Theme.Background = s.Hex("#404040")
	for _, tc := range []struct {
		name string
		app  *theme.Appearance
	}{
		{"light", light},
		{"dark", dark},
		{"black high contrast", black},
		{"custom dark", custom},
	} {
		b.Run(tc.name+"/appearance", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = tc.app.Tokens()
			}
		})
		b.Run(tc.name+"/theme", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = theme.TokensFor(tc.app.Theme)
			}
		})
	}
	b.Run("options", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = theme.NewAppearance(light.Options).Tokens()
		}
	})
}
