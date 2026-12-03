package radiocard_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRadioCardsInlineIconGivesDescriptionFullContentWidth(t *testing.T) {
	selected := "iconed"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			radiocard.RadioCards(c, &selected, []radiocard.RadioCardOption{
				{ID: "iconed", Label: "Starter", Description: "Shared compute for small personal workflows.", Icon: icons.Sun()},
				{ID: "plain", Label: "Team", Description: "Dedicated workers for collaborative workspaces."},
			}, radiocard.RadioCardsOptions{
				Label:  "Plan",
				Layout: radiocard.RadioCardsList,
			})
		})
	}, 420, 300)
	tt.Frame()

	iconDesc, ok := tt.Find("Shared compute for small personal workflows.")
	if !ok {
		t.Fatal("missing Starter description")
	}
	plainDesc, ok := tt.Find("Dedicated workers for collaborative workspaces.")
	if !ok {
		t.Fatal("missing Team description")
	}

	if math.Abs(float64(iconDesc.X-plainDesc.X)) > 2 {
		t.Fatalf("iconed radio card indented description below icon: iconDesc.X=%.1f plainDesc.X=%.1f", iconDesc.X, plainDesc.X)
	}
	if math.Abs(float64(iconDesc.W-plainDesc.W)) > 2 {
		t.Fatalf("iconed radio card narrowed description width: iconDesc.W=%.1f plainDesc.W=%.1f", iconDesc.W, plainDesc.W)
	}
}
