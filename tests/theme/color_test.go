package theme_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
		if got := theme.RelativeLuminance(s.Hex(tc.hex)); math.IsNaN(got) || math.Abs(got-tc.want) > 1e-10 {
			t.Errorf("RelativeLuminance(%s) = %.12f, want %.12f", tc.hex, got, tc.want)
		}
	}
}

func TestDestructiveFillTextContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		p := theme.TokensFor(theme.Theme(dark))
		if p.Action.OnDangerFill.A != 255 || p.Action.DangerFill.A != 255 {
			t.Errorf("destructive text and fill must be opaque (dark=%t)", dark)
		}
		if got := contrastRatio(p.Action.OnDangerFill, p.Action.DangerFill); got < 4.5 {
			t.Errorf("destructive text contrast = %.2f, want at least 4.5 (dark=%t)", got, dark)
		}
	}
}
