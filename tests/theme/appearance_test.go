package theme_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNativeTooltipAndToastOnBlack(t *testing.T) {
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	h := testkit.New(t, func() {
		c := ui.Current()
		ui.Column().Style(s.Size(s.Fill), s.Padding(40), s.Background(a.Theme.Background)).Children(func() {
			ui.Button("Save").Tooltip("Save the note").OnClick(func() {
				c.Toast("Saved")
			})
		})
	}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceBlack))
	check := func(label string, sampleDX int) {
		t.Helper()
		r, ok := h.Find(label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		img := h.Image()
		face := img.RGBAAt(int(r.X)+sampleDX, int(r.Y+r.H/2))
		if face != rgbaOf(a.Theme.Inverse) {
			t.Errorf("%q face = %v, want %v", label, face, a.Theme.Inverse)
		}
		ink := uint8(255)
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				ink = min(ink, img.RGBAAt(x, y).R)
			}
		}
		if ink > 60 {
			t.Errorf("%q has no legible dark text (minimum %d)", label, ink)
		}
	}
	r := h.MustFind("Save")
	h.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	h.Advance(time.Second)
	h.Advance(time.Second)
	check("Save the note", -3)
	h.MustClick("Save")
	h.Advance(time.Second)
	check("Saved", 4)
}

func TestAppearanceWindowRoles(t *testing.T) {
	for _, tc := range []struct {
		name       string
		mode       theme.AppearanceMode
		dark       bool
		background string
		overlay    string
	}{
		{"zero", "", false, "#f7f6f2", "#ffffff"},
		{"unknown", "unknown", false, "#f7f6f2", "#ffffff"},
		{"light", theme.AppearanceLight, false, "#f7f6f2", "#ffffff"},
		{"dark", theme.AppearanceDark, true, "#1e1e1c", "#2a2a27"},
		{"black", theme.AppearanceBlack, true, "#000000", "#000000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			if a.Theme.Dark != tc.dark || a.Theme.Background != s.Hex(tc.background) {
				t.Errorf("window dark/background = %t/%v, want %t/%s", a.Theme.Dark, a.Theme.Background, tc.dark, tc.background)
			}
			if want := s.Hex(tc.overlay); a.Overlay != want {
				t.Errorf("overlay = %v, want %v", a.Overlay, want)
			}
			if a.Editor.Background != a.Theme.Background || a.Editor.Text != a.Theme.Text || a.Editor.Selection != a.Theme.Selection {
				t.Error("editor background, text and selection must follow the window roles")
			}
		})
	}
}

func TestAppearanceContrastOptionsAreIndependent(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			base := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			window := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true})
			diff := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrastDiff: true})
			both := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true, HighContrastDiff: true})
			if *diff.Theme != *base.Theme || *both.Theme != *window.Theme {
				t.Error("diff contrast changed the window theme")
			}
			if window.Theme.FocusRingWidth <= base.Theme.FocusRingWidth || window.Theme.TextMuted != window.Theme.Scrollbar || window.Editor.Text != window.Theme.Text {
				t.Error("window contrast did not propagate to focus, scrollbar and editor roles")
			}
			for _, pair := range []struct {
				name                             string
				regular, high, regularBg, highBg s.Color
			}{
				{"body text", base.Theme.Text, window.Theme.Text, base.Theme.Background, window.Theme.Background},
				{"muted text", base.Theme.TextMuted, window.Theme.TextMuted, base.Theme.SurfacePressed, window.Theme.SurfacePressed},
				{"border", base.Theme.Border, window.Theme.Border, base.Theme.Surface, window.Theme.Surface},
				{"added", base.Editor.Added, diff.Editor.Added, base.Editor.Background, diff.Editor.Background},
				{"deleted", base.Editor.Deleted, diff.Editor.Deleted, base.Editor.Background, diff.Editor.Background},
				{"modified", base.Editor.Modified, diff.Editor.Modified, base.Editor.Background, diff.Editor.Background},
			} {
				regular := contrastRatio(pair.regular, pair.regularBg)
				if high := contrastRatio(pair.high, pair.highBg); high <= regular {
					t.Errorf("%s contrast = %.2f, want higher than %.2f", pair.name, high, regular)
				}
			}
			if window.Editor.Added != base.Editor.Added || window.Editor.Deleted != base.Editor.Deleted || window.Editor.Modified != base.Editor.Modified {
				t.Error("window contrast changed the editor's diff roles")
			}
			if both.Editor.Added != diff.Editor.Added || both.Editor.Deleted != diff.Editor.Deleted || both.Editor.Modified != diff.Editor.Modified {
				t.Error("combining contrast options lost the high-contrast diff roles")
			}
		})
	}
}

func TestThemeInstancesAreIndependent(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			options := theme.AppearanceOptions{Mode: mode}
			first := theme.NewAppearance(options)
			wantUI, wantEditor, wantOverlay := *first.Theme, *first.Editor, first.Overlay
			second := theme.NewAppearance(options)
			first.Theme.Surface = s.RGB(51, 101, 151)
			first.Editor.Added = s.RGB(52, 102, 152)
			first.Overlay = s.Transparent
			third := theme.NewAppearance(options)
			for _, a := range []*theme.Appearance{second, third} {
				if *a.Theme != wantUI || *a.Editor != wantEditor || a.Overlay != wantOverlay {
					t.Error("customizing one appearance changed another appearance")
				}
			}
		})
	}

	for _, dark := range []bool{false, true} {
		custom := theme.Theme(dark)
		want := *custom
		custom.Surface = s.RGB(51, 101, 151)
		if got := theme.Theme(dark); *got != want {
			t.Errorf("customizing Theme(%t) changed the next instance", dark)
		}
	}
}

func contrastRatio(foreground, background s.Color) float64 {
	fg := theme.RelativeLuminance(foreground)
	bg := theme.RelativeLuminance(background)
	return (max(fg, bg) + .05) / (min(fg, bg) + .05)
}

func TestBlackAppearanceUsesOneCanvasWithVisibleEdges(t *testing.T) {
	dark := theme.Theme(true)
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	b := black.Theme
	if b.Danger != dark.Danger || b.Success != dark.Success || b.Warning != dark.Warning {
		t.Fatal("black appearance changed status colors")
	}
	for _, col := range []s.Color{b.Accent, b.AccentHover, b.AccentPressed, b.AccentText} {
		if col.R != col.G || col.G != col.B || col.A != 255 {
			t.Errorf("non-monochrome black appearance primary action role: %v", col)
		}
	}
	p := theme.TokensFor(b)
	for _, col := range []s.Color{b.Background, b.Surface, b.SurfaceHover, b.SurfacePressed, b.Text, b.TextMuted, b.Border, black.Overlay, p.Surface.Inset, p.Text.Secondary, p.Text.Tertiary, p.Text.Muted, p.Text.Faint} {
		if col.R != col.G || col.G != col.B || col.A != 255 {
			t.Errorf("non-neutral or transparent black appearance role: %v", col)
		}
	}
	for _, face := range []s.Color{b.Background, b.Surface, black.Overlay, p.Surface.Inset, black.Editor.Background} {
		if face != s.RGB(0, 0, 0) {
			t.Errorf("ordinary surface = %v, want opaque black", face)
		}
	}
	for _, highContrast := range []bool{false, true} {
		window := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: highContrast}).Theme
		if theme.ContrastRatio(window.Inverse, window.Background) < theme.ContrastNonText || theme.ContrastRatio(window.InverseText, window.Inverse) < theme.ContrastNormalText {
			t.Errorf("tooltip and toast colors are %v on %v in high contrast=%v", window.InverseText, window.Inverse, highContrast)
		}
	}
	if b.Focus.R != b.Focus.G || b.Focus.G != b.Focus.B || contrastRatio(b.Focus, b.Border) < 3 {
		t.Errorf("focus line %v is indistinct from the resting edge %v", b.Focus, b.Border)
	}
	for _, pair := range [][2]s.Color{{b.Border, b.Surface}, {black.Tokens().Border.Floating, black.Overlay}, {b.Focus, p.Surface.Inset}} {
		if contrastRatio(pair[0], pair[1]) < 3 {
			t.Errorf("control boundary contrast below 3:1: %v over %v", pair[0], pair[1])
		}
	}
	if contrastRatio(black.Tokens().Border.Strong, black.Overlay) < 3 {
		t.Error("highlighted menu boundary blends into the black panel")
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		dark := mode == theme.AppearanceDark
		legacy, adopted := theme.Theme(dark), theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Theme
		if *adopted != *legacy || theme.ModeOf(legacy) != mode {
			t.Errorf("legacy appearance changed for %s", mode)
		}
	}
}

func TestNilThemeUsesLightAppearance(t *testing.T) {
	light := theme.Theme(false)
	if theme.ModeOf(nil) != theme.AppearanceLight || !theme.TokensFor(nil).EqualValues(theme.TokensFor(light)) {
		t.Fatal("nil theme diverged from light appearance")
	}
}
