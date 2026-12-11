package theme_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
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
			if got := tok.TintTone(tok.Accent.Blue, theme.TintPercent(float32(i))).Surface; got != s.RGB(0, 0, 0) {
				t.Fatalf("tint %d yielded %v", i, got)
			}
		}
	}
}

func TestTintFollowsAppearanceScope(t *testing.T) {
	root := theme.NewAppearance(theme.AppearanceOptions{Tint: theme.TintPercent(100)})
	child := theme.NewAppearance(theme.AppearanceOptions{Tint: theme.TintPercent(0)})
	var rootBefore, innerTint, rootAfter float32
	h := testkit.New(t, func() {
		theme.AdoptAppearance(root)
		rootTok := theme.TokensOf()
		ui.Box().Style(s.Size(10)).Draw(func(_ *ui.Painter, _ ui.Rect) {
			rootBefore = rootTok.Peek().DefaultTint.Amount(-1)
		})
		theme.WithAppearance(child, func() {
			childTok := theme.TokensOf()
			ui.Box().Style(s.Size(10)).Draw(func(_ *ui.Painter, _ ui.Rect) {
				innerTint = childTok.Peek().DefaultTint.Amount(-1)
			})
		})
		afterTok := theme.TokensOf()
		ui.Box().Style(s.Size(10)).Draw(func(_ *ui.Painter, _ ui.Rect) {
			rootAfter = afterTok.Peek().DefaultTint.Amount(-1)
		})
	}, testkit.WithSize(100, 100), testkit.WithoutTheme())
	h.Frame()
	if rootBefore != 1 || innerTint != 0 || rootAfter != 1 {
		t.Fatalf("scoped tints = (%g, %g, %g), want (1, 0, 1)", rootBefore, innerTint, rootAfter)
	}
}
