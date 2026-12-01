package theme_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTintResolution(t *testing.T) {
	nan := theme.TintAmount(float32(math.NaN()))
	if !nan.IsSet() || nan.Amount(1) != 0 {
		t.Fatal("NaN must be explicit monochrome")
	}
	for _, global := range []theme.Tint{{}, theme.TintPercent(0), theme.TintPercent(100)} {
		for _, local := range []theme.Tint{{}, nan, theme.TintPercent(0), theme.TintPercent(100)} {
			tok := theme.NewAppearance(theme.AppearanceOptions{Tint: global}).Tokens()
			want := local.Amount(global.Amount(.4))
			base := tok.Accent.Purple
			if got := tok.TintColor(base.Mark, tok.Text.Muted, local); got != tok.Text.Muted.MixOklab(base.Mark, want) {
				t.Errorf("global %v local %v color %v", global, local, got)
			}
			if got := tok.TintTone(base, local); got != tok.TintTone(base, theme.TintAmount(want)) {
				t.Errorf("global %v local %v tone %v", global, local, got)
			}
		}
	}
	for _, hc := range []bool{false, true} {
		tok := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: hc}).Tokens()
		for i := 0; i <= 100; i++ {
			if got := tok.TintTone(tok.Accent.Blue, theme.TintPercent(float32(i))).Surface; got != ui.RGB(0, 0, 0) {
				t.Fatalf("tint %d yielded %v", i, got)
			}
		}
	}
}

func TestTintFollowsAppearanceScope(t *testing.T) {
	root := theme.NewAppearance(theme.AppearanceOptions{Tint: theme.TintPercent(100)})
	child := theme.NewAppearance(theme.AppearanceOptions{Tint: theme.TintPercent(0)})
	ui.NewTester(func(c *ui.Context) {
		check := func(want float32) {
			t.Helper()
			if got := theme.TokensOf(c).DefaultTint.Amount(-1); got != want {
				t.Fatalf("scoped tint %g, want %g", got, want)
			}
		}
		theme.Adopt(c, root)
		check(1)
		theme.WithAppearance(c, child, func() { check(0) })
		check(1)
	}, 100, 100)
}
