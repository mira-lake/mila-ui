package theme_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNeutralInkFollowsLiveBackdrops(t *testing.T) {
	for _, tc := range []struct {
		name       string
		mode       theme.AppearanceMode
		background ui.Color
		base       ui.Color
		hover      ui.Color
		pressed    ui.Color
	}{
		{name: "light canvas", mode: theme.AppearanceLight, background: ui.Hex("#d6d6d6")},
		{name: "dark canvas", mode: theme.AppearanceDark, background: ui.Hex("#404040")},
		{
			name: "light tinted surfaces", mode: theme.AppearanceLight, background: ui.Hex("#b9cbd5"),
			base: ui.Hex("#bccab3").Alpha(.75), hover: ui.Hex("#b3c2a9"), pressed: ui.Hex("#a4b49a"),
		},
		{
			name: "dark tinted surfaces", mode: theme.AppearanceDark, background: ui.Hex("#38464e"),
			base: ui.Hex("#526150").Alpha(.75), hover: ui.Hex("#46564a"), pressed: ui.Hex("#4b5c50"),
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
				for _, tok := range []theme.Tokens{theme.TokensFor(app.Theme), theme.TokensForAppearance(app)} {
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
	check := func(role string, ink, bg ui.Color) {
		t.Helper()
		ratio := theme.ContrastRatio(ink, bg)
		if ratio < theme.ContrastNormalText {
			t.Errorf("%s: %s on %s = %.3f:1, want at least 4.5:1", role, theme.FormatHex(ink), theme.FormatHex(bg), ratio)
		}
	}
	s := tok.Surface
	check("Text.OnInverse", tok.Text.OnInverse, theme.Composite(s.Inverse, s.Canvas))
	for _, bg := range []ui.Color{s.Canvas, s.Base, s.Inset, s.Subtle, s.Raised, s.Overlay} {
		bg = theme.Composite(bg, s.Canvas)
		check("Text.Primary", tok.Text.Primary, bg)
		check("Text.Secondary", tok.Text.Secondary, bg)
		check("Text.Tertiary", tok.Text.Tertiary, bg)
		check("Text.Muted", tok.Text.Muted, bg)
		check("Chart.Axis", tok.Chart.Axis, bg)
		check("Action.OnGhost", tok.Action.OnGhost, bg)
	}
	for _, bg := range []ui.Color{s.Hover, s.Pressed} {
		check("Text.Tertiary", tok.Text.Tertiary, theme.Composite(bg, s.Canvas))
		check("Action.OnGhost", tok.Action.OnGhost, theme.Composite(bg, s.Canvas))
	}
	for _, bg := range []ui.Color{tok.Action.Secondary, tok.Action.SecondaryHover, tok.Action.SecondaryPressed} {
		check("Action.OnSecondary", tok.Action.OnSecondary, theme.Composite(bg, s.Canvas))
	}
	for _, bg := range []ui.Color{s.Canvas, s.Base, s.Inset} {
		bg = theme.Composite(bg, s.Canvas)
		for _, wash := range []ui.Color{tok.Selection.Surface, tok.Selection.SurfaceHover, tok.Selection.SurfacePressed} {
			check("Selection.Text", tok.Selection.Text, theme.Composite(wash, bg))
		}
		for _, wash := range []ui.Color{tok.Status.Neutral.Surface, tok.Status.Neutral.SurfaceHover, tok.Status.Neutral.SurfacePressed} {
			check("Status.Neutral.Text", tok.Status.Neutral.Text, theme.Composite(wash, bg))
		}
	}
}

func TestNeutralInkPreservesPresetColors(t *testing.T) {
	for _, opts := range allAppearanceCombos() {
		t.Run(comboName(opts), func(t *testing.T) {
			opts.OverlayOpacity = .5
			app := theme.NewAppearance(opts)
			want := [4]ui.Color{
				app.Theme.Text, ui.Hex("#525049"), ui.Hex("#5e5b54"), ui.Hex("#69665e"),
			}
			switch opts.Mode {
			case theme.AppearanceDark:
				want = [4]ui.Color{app.Theme.Text, ui.Hex("#c2bfb6"), ui.Hex("#a8a59c"), ui.Hex("#9d9a91")}
			case theme.AppearanceBlack:
				want = [4]ui.Color{app.Theme.Text, ui.Hex("#c6c6c6"), ui.Hex("#a8a8a8"), ui.Hex("#949494")}
			}
			if opts.HighContrast {
				want = [4]ui.Color{app.Theme.Text, ui.Hex("#22211c"), ui.Hex("#3b3933"), ui.Hex("#4d4b44")}
				if opts.Mode != theme.AppearanceLight {
					want = [4]ui.Color{app.Theme.Text, ui.Hex("#e0e0e0"), ui.Hex("#cacaca"), ui.Hex("#b5b5b5")}
				}
			}
			for _, tok := range []theme.Tokens{theme.TokensForAppearance(app), theme.TokensFor(app.Theme), theme.TokensForOptions(opts)} {
				got := [4]ui.Color{tok.Text.Primary, tok.Text.Secondary, tok.Text.Tertiary, tok.Text.Muted}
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
	app.Theme.Text = ui.Hex("#29394a").Alpha(.85)
	original := *app.Theme
	if got := theme.TokensForAppearance(app).Text.Primary; got != original.Text {
		t.Fatalf("readable host Text changed from %v to %v", original.Text, got)
	}

	app.Theme.Text = ui.Hex("#aea9a4")
	original = *app.Theme
	tok := theme.TokensForAppearance(app)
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
	light.Surface = ui.Hex("#000000")
	light.SurfaceHover = ui.Hex("#ffffff")
	light.SurfacePressed = ui.Hex("#000000")
	tok := theme.TokensFor(light)
	for _, bg := range []ui.Color{light.Surface, light.SurfaceHover} {
		if got := theme.ContrastRatio(tok.Action.OnSecondary, bg); got < theme.ContrastNormalText {
			t.Errorf("mixed-polarity ink %v on %v = %.3f:1, want at least 4.5:1", tok.Action.OnSecondary, bg, got)
		}
	}

	// Black, white and #777 together admit no single AA foreground luminance.
	light.SurfacePressed = ui.Hex("#777777")
	tok = theme.TokensFor(light)
	worst := func(ink ui.Color) float64 {
		return min(theme.ContrastRatio(ink, light.Surface),
			theme.ContrastRatio(ink, light.SurfaceHover), theme.ContrastRatio(ink, light.SurfacePressed))
	}
	best := 0.0
	for gray := range 256 {
		v := uint8(gray)
		best = max(best, worst(ui.RGB(v, v, v)))
	}
	if got := worst(tok.Action.OnSecondary); got != best || got >= theme.ContrastNormalText {
		t.Errorf("mixed-polarity fallback %v reaches %.3f:1, want best available gray at %.3f:1", tok.Action.OnSecondary, got, best)
	}
}

func TestNeutralInkWithUnknownCanvasBackdrop(t *testing.T) {
	host := theme.Theme(false)
	host.Background = ui.Hex("#191919").Alpha(.5)
	host.Surface = ui.Hex("#d6d6d6")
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
	app.Theme.Background = ui.Hex("#404040")
	if allocs := testing.AllocsPerRun(100, func() {
		_ = theme.TokensFor(app.Theme)
		_ = theme.TokensForAppearance(app)
	}); allocs != 0 {
		t.Errorf("live custom token resolution allocated %.1f times, want zero", allocs)
	}
}

func BenchmarkTokens(b *testing.B) {
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true})
	custom := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	custom.Theme.Background = ui.Hex("#404040")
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
				_ = theme.TokensForAppearance(tc.app)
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
			_ = theme.TokensForOptions(light.Options)
		}
	})
}
