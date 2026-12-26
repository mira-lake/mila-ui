package modelpicker_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestModelPickerNudgeLaneAndSearchNameWidth(t *testing.T) {
	var providers []modelpicker.Provider
	for i := range 12 {
		id := fmt.Sprintf("p-%02d", i)
		providers = append(providers, modelpicker.Provider{ID: id, Label: fmt.Sprintf("Provider %d", i)})
	}
	models := []modelpicker.Model{
		{ID: "p-00/flash", Label: "Sample 3.8 Flash", ProviderID: "p-00", Provider: "Provider 0", Meta: "1M"},
		{ID: "p-01/flash", Label: "Sample 3.8 Flash", ProviderID: "p-01", Provider: "Provider 1", Meta: "1M"},
	}
	state := &modelpicker.State{}
	selectedProvider := ui.NewSignal("p-00")
	tt := testkit.NewToolbar(t, 720, 500, false, func() {
		testkit.WithReducedMotion(func() {
			modelpicker.Panel(state, modelpicker.Options{
				Providers:        testkit.Fixed(providers),
				ProviderID:       selectedProvider.Get,
				OnProviderChange: selectedProvider.Set,
				Models:           testkit.Fixed(models),
				ModelID:          prop.Str("p-00/flash"),
			}, 608)
		})
	})

	// Hover the first provider so the bottom scroll nudge chevron renders.
	firstProv, ok := tt.AccessByRole(ui.RoleButton, "Provider 0")
	if !ok {
		t.Fatal("missing Provider 0 button")
	}
	tt.MoveTo(ui.Point{X: firstProv.Bounds.X + firstProv.Bounds.W/2, Y: firstProv.Bounds.Y + firstProv.Bounds.H/2})
	tt.Frame()

	downBtn, ok := tt.AccessByRole(ui.RoleButton, "Scroll providers down")
	if !ok {
		t.Fatal("expected scroll-down nudge button on overflowing provider rail")
	}
	// Clicking the scroll-down chevron must scroll the provider rail without
	// selecting any provider icon.
	prevY := firstProv.Bounds.Y
	tt.ClickAt(ui.Point{X: downBtn.Bounds.X + downBtn.Bounds.W/2, Y: downBtn.Bounds.Y + downBtn.Bounds.H/2})
	tt.Frame()
	if selectedProvider.Peek() != "p-00" {
		t.Fatalf("clicking scroll-down chevron accidentally changed provider to %q", selectedProvider.Peek())
	}
	afterProv, ok := tt.AccessByRole(ui.RoleButton, "Provider 0")
	if !ok {
		t.Fatal("missing Provider 0 after scroll nudge")
	}
	if afterProv.Bounds.Y >= prevY {
		t.Fatalf("clicking scroll-down chevron did not scroll provider rail: before=%v after=%v", prevY, afterProv.Bounds.Y)
	}

	// Cross-provider search keeps model rows wide enough without collapsing names.
	state.Query = "flash"
	state.Refresh()
	tt.Frame()
	if !tt.HasText("Sample 3.8 Flash") {
		t.Fatal("expected full model name in search results")
	}
	if !tt.HasText("Provider 0 · 1M") {
		t.Fatal("expected disambiguated provider meta in cross-provider search")
	}
}
