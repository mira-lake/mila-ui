package radiocard_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
)

func TestRadioCardsInlineIconGivesDescriptionFullContentWidth(t *testing.T) {
	selected := ui.NewSignal("iconed")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			radiocard.RadioCards(selected, []radiocard.Option{
				{ID: "iconed", Label: "Starter", Description: "Shared compute for small personal workflows.", Icon: icons.Sun()},
				{ID: "plain", Label: "Team", Description: "Dedicated workers for collaborative workspaces."},
			}, radiocard.Options{
				Label:  prop.Str("Plan"),
				Layout: radiocard.List,
			})
		})
	}, testkit.WithSize(420, 300))

	iconDesc := h.MustFind("Shared compute for small personal workflows.")
	plainDesc := h.MustFind("Dedicated workers for collaborative workspaces.")

	if math.Abs(float64(iconDesc.X-plainDesc.X)) > 2 {
		t.Fatalf("iconed radio card indented description below icon: iconDesc.X=%.1f plainDesc.X=%.1f", iconDesc.X, plainDesc.X)
	}
	if math.Abs(float64(iconDesc.W-plainDesc.W)) > 2 {
		t.Fatalf("iconed radio card narrowed description width: iconDesc.W=%.1f plainDesc.W=%.1f", iconDesc.W, plainDesc.W)
	}
}
