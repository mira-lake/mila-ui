package theme_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestEmphasisColorUsesActiveCustomTheme(t *testing.T) {
	light, dark := theme.Theme(false), theme.Theme(true)
	light.Accent, light.Focus = ui.Hex("#122447"), ui.Hex("#135194")
	dark.Accent, dark.Focus = ui.Hex("#376844"), ui.Hex("#82bc90")
	explicit := ui.Hex("#637c9401")
	transparent := ui.Hex("#637c9400")
	var root, scoped, restored, override ui.Color
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(light)
		root = theme.EmphasisColor(c, ui.Transparent)
		ui.Themed(c, dark).Children(func() {
			scoped = theme.EmphasisColor(c, transparent)
			override = theme.EmphasisColor(c, explicit)
		})
		restored = theme.EmphasisColor(c, transparent)
	}, 160, 80)
	tt.Frame()
	if root != light.Accent || restored != light.Accent || scoped != dark.Focus || override != explicit {
		t.Errorf("emphasis root/scoped/restored/override = %v/%v/%v/%v, want %v/%v/%v/%v",
			root, scoped, restored, override, light.Accent, dark.Focus, light.Accent, explicit)
	}
}

func TestRelativeLuminanceUsesStraightSRGB(t *testing.T) {
	for _, tc := range []struct {
		hex  string
		want float64
	}{
		{"#000000", 0},
		{"#ffffff", 1},
		{"#ff0000", .2126},
		{"#00ff00", .7152},
		{"#0000ff", .0722},
		{"#0a0a0a", .003035269835},
		{"#0b0b0b", .003346535764},
		{"#80808000", .215860500114},
		{"#80808080", .215860500114},
	} {
		if got := theme.RelativeLuminance(ui.Hex(tc.hex)); math.IsNaN(got) || math.Abs(got-tc.want) > 1e-10 {
			t.Errorf("RelativeLuminance(%s) = %.12f, want %.12f", tc.hex, got, tc.want)
		}
	}
}

func TestDestructiveFillTextContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		p := theme.Colors(dark)
		if p.OnDestructive.A != 255 || p.DestructiveFill.A != 255 {
			t.Errorf("destructive text and fill must be opaque (dark=%t)", dark)
		}
		if got := contrastRatio(p.OnDestructive, p.DestructiveFill); got < 4.5 {
			t.Errorf("destructive text contrast = %.2f, want at least 4.5 (dark=%t)", got, dark)
		}
	}
}
