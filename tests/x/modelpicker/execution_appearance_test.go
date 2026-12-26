package modelpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestBlackExecutionChoices(t *testing.T) {
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	state := &modelpicker.State{}
	tt := testkit.NewDeferred(t, func() {
		theme.AdoptAppearance(a)
		modelpicker.Panel(state, modelpicker.Options{
			Providers:    testkit.Fixed([]modelpicker.Provider{{ID: "local", Label: "Local"}}),
			Models:       testkit.Fixed([]modelpicker.Model{{ID: "model", Label: "Standard", ProviderID: "local"}}),
			ProviderID:   prop.Str("local"),
			ModelID:      prop.Str("model"),
			Permissions:  testkit.Fixed(append(sampleExecutionPermissions(), modelpicker.Permission{ID: "custom", Label: "Custom"})),
			PermissionID: prop.Str("ask"),
		}, 560)
	}, 640, 480)
	for _, item := range []struct {
		role  ui.AccessRole
		label string
	}{
		{ui.RoleButton, "Local"}, {ui.RoleListItem, "Standard"}, {ui.RoleRadio, "Ask before edits"},
	} {
		node, ok := tt.AccessByRole(item.role, item.label)
		if !ok {
			t.Fatalf("missing %q", item.label)
		}
		r := node.Bounds
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		p := tt.Image().RGBAAt(int(r.X+4), int(r.Y+r.H/2))
		if p.R != 0 || p.G != 0 || p.B != 0 || p.A != 255 {
			t.Errorf("%q hover face = %v", item.label, p)
		}
	}
}
