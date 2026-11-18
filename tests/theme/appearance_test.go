package theme_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
		{"black", theme.AppearanceBlack, true, "#000000", "#2a2a27"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			if a.Theme.Dark != tc.dark || a.Theme.Background != ui.Hex(tc.background) {
				t.Errorf("window dark/background = %t/%v, want %t/%s", a.Theme.Dark, a.Theme.Background, tc.dark, tc.background)
			}
			if want := ui.Hex(tc.overlay); a.Overlay != want {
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
				regular, high, regularBg, highBg ui.Color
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
			first.Theme.Surface = ui.RGB(51, 101, 151)
			first.Editor.Added = ui.RGB(52, 102, 152)
			first.Overlay = ui.Transparent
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
		custom.Surface = ui.RGB(51, 101, 151)
		if got := theme.Theme(dark); *got != want {
			t.Errorf("customizing Theme(%t) changed the next instance", dark)
		}
	}
}

func contrastRatio(foreground, background ui.Color) float64 {
	fg := theme.RelativeLuminance(foreground)
	bg := theme.RelativeLuminance(background)
	return (max(fg, bg) + .05) / (min(fg, bg) + .05)
}
