package picker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestPickerZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	selected := ui.NewSignal("alpha")
	multi := ui.NewSignalFunc([]string{"alpha", "beta"}, nil)
	query := ui.NewSignal("")
	choices := []picker.SelectOption{
		{ID: "alpha", Label: "Alpha", Description: "Primary option"},
		{ID: "beta", Label: "Beta", Description: "Secondary option"},
		{ID: "gamma", Label: "Gamma", Description: "Fallback option"},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					picker.Select(selected, choices, picker.SelectOptions{
						Label:       prop.Str("Single choice"),
						Placeholder: prop.Str("Choose one"),
						Clearable:   true,
					}).Key("select-idle")
					picker.MultiSelect(multi, choices, picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{
							Label:       prop.Str("Multiple choices"),
							Placeholder: prop.Str("Choose many"),
							Query:       query,
							Clearable:   true,
						},
						Removable: true,
					}).Key("multiselect-idle")
				})
			})
		})
	}, testkit.WithSize(480, 420))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the Select popup, verify it is visible and settles with zero idle repaints, then unmount while open.
	h.MustClick("Single choice")
	testkit.Settle(t, h, 120)
	if !h.HasText("Fallback option") {
		t.Fatal("Select popup did not open before idle/unmount check")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
