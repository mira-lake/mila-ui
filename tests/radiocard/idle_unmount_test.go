package radiocard_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRadioCardZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	selectedPlan := ui.NewSignal("standard")
	selectedMode := ui.NewSignal(theme.AppearanceLight)

	options := []radiocard.Option{
		{ID: "standard", Label: "Standard", Description: "Balanced throughput", Meta: "Default", Icon: icons.Sparkles()},
		{ID: "compact", Label: "Compact", Description: "Lower memory footprint", Meta: "Lightweight", Icon: icons.Terminal()},
		{ID: "locked", Label: "Dedicated", Description: "Reserved nodes", Disabled: true, DisabledReason: "Unavailable"},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(16), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
					radiocard.RadioCards(selectedPlan, options, radiocard.Options{
						Label:        prop.Str("Runtime profile"),
						Layout:       radiocard.Grid,
						MinCardWidth: 180,
						OnChange:     selectedPlan.Set,
					}).Key("radiocard-idle")
					radiocard.AppearanceCards(selectedMode, radiocard.AppearanceCardsOptions{
						Label:    prop.Str("Appearance"),
						OnChange: selectedMode.Set,
					}).Key("appearance-cards-idle")
				})
			})
		})
	}, testkit.WithSize(640, 480))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Switch both RadioCards and AppearanceCards selections and verify zero idle repaints after settling.
	h.MustClick("Compact")
	selectedMode.Set(theme.AppearanceDark)
	h.Frame()
	testkit.Settle(t, h, 120)
	if selectedPlan.Peek() != "compact" {
		t.Fatalf("RadioCard selection did not update: got %q", selectedPlan.Peek())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
