package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestAppearanceWindowRoles(t *testing.T) {
	black := NewAppearance(AppearanceOptions{Mode: AppearanceBlack, HighContrast: true, OverlayOpacity: .5, HighContrastDiff: true})
	light := NewAppearance(AppearanceOptions{Mode: AppearanceLight})
	if black.Theme.Background != ui.Hex("#000000") || !black.Theme.Dark || black.Theme.Text.A != 255 || black.Overlay.A < 127 || black.Overlay.A > 128 {
		t.Fatal("black/overlay/foreground role mismatch")
	}
	if light.Overlay.A != 255 || light.Theme.Dark {
		t.Fatal("window appearances leaked")
	}
	regular := NewAppearance(AppearanceOptions{Mode: AppearanceBlack})
	if black.Editor.Added == regular.Editor.Added || black.Editor.Background != black.Theme.Background {
		t.Fatal("native diff theme not coherent")
	}
	if NewAppearance(AppearanceOptions{OverlayOpacity: 2}).Overlay.A != 255 || NewAppearance(AppearanceOptions{OverlayOpacity: .1}).Overlay.A < 127 {
		t.Fatal("opacity range")
	}
}
