package contextmeter_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestContextColorsTrackThemeSwitchWithExplicitTokens(t *testing.T) {
	optsSig := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	snap := contextmeter.ContextSnapshot{
		Used:      contextmeter.ContextAmount{Known: true, Amount: 40000, Text: "40k"},
		Window:    contextmeter.ContextAmount{Known: true, Amount: 100000, Text: "100k"},
		Remaining: contextmeter.ContextAmount{Known: true, Amount: 60000, Text: "60k"},
	}

	var gotPercent, gotCategory style.Color
	h := testkit.New(t, func() {
		theme.WithOptions(optsSig, func() {
			tokens := theme.TokensOf()
			pctMemo := ui.NewMemo(func() style.Color {
				return contextmeter.ContextPercentColor(tokens.Get(), snap)
			})
			catMemo := ui.NewMemo(func() style.Color {
				return meter.UsageColor(tokens.Get(), 0)
			})
			ui.Effect(func() {
				gotPercent = pctMemo.Get()
				gotCategory = catMemo.Get()
			})
			ui.Box().Style(style.Width(10), style.Height(10))
		})
	}, testkit.WithSize(100, 100), testkit.WithReduceMotion(true))
	h.Frame()

	lightPct, lightCat := gotPercent, gotCategory
	optsSig.Set(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	h.Frame()
	darkPct, darkCat := gotPercent, gotCategory
	optsSig.Set(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	h.Frame()
	blackPct, blackCat := gotPercent, gotCategory

	if lightPct == darkPct {
		t.Fatalf("ContextPercentColor did not update across Light->Dark switch: %+v", lightPct)
	}
	if lightCat == darkCat {
		t.Fatalf("UsageColor did not update across Light->Dark switch: %+v", lightCat)
	}
	if blackPct == (style.Color{}) || blackCat == (style.Color{}) {
		t.Fatalf("OLED theme produced zero colors: pct=%+v cat=%+v", blackPct, blackCat)
	}
}
