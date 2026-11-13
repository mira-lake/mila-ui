package theme_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
)

func TestAppearanceWindowRoles(t *testing.T) {
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true, OverlayOpacity: .5, HighContrastDiff: true})
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	if black.Theme.Background != ui.Hex("#000000") || !black.Theme.Dark || black.Theme.Text.A != 255 || black.Overlay.A < 127 || black.Overlay.A > 128 {
		t.Fatal("black/overlay/foreground role mismatch")
	}
	if light.Overlay.A != 255 || light.Theme.Dark {
		t.Fatal("window appearances leaked")
	}
	regular := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	if black.Editor.Added == regular.Editor.Added || black.Editor.Background != black.Theme.Background {
		t.Fatal("native diff theme not coherent")
	}
	if theme.NewAppearance(theme.AppearanceOptions{OverlayOpacity: 2}).Overlay.A != 255 || theme.NewAppearance(theme.AppearanceOptions{OverlayOpacity: .1}).Overlay.A < 127 {
		t.Fatal("opacity range")
	}
}
