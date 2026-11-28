package settings_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRowsInheritDisabledAppearanceAndInput(t *testing.T) {
	for _, kind := range []string{"row", "stacked", "disclosure"} {
		t.Run(kind, func(t *testing.T) {
			local, open := true, true
			var beforeChildren, afterChildren bool
			hits := 0
			hit := func() { hits++ }
			look := *theme.Theme(false)
			// Compare the row's own ink and surfaces independently of host opacity.
			look.DisableAutoDimming = true
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(&look)
				parent := ui.Column(c).FillWidth().Disabled(beforeChildren)
				parent.Children(func() {
					control := func() { ui.ButtonBase(c).Size(32, 24).Label("Edit").OnClick(hit) }
					var row ui.Element
					switch kind {
					case "row":
						row = settings.Row(c, settings.RowOptions{
							Title: "Option", Description: "Description", Badge: "Custom", Notice: "Changed",
							Modified: true, OnReset: hit, ResetLabel: "Reset", Disabled: local,
						}, control)
					case "stacked":
						row = settings.StackedRow(c, settings.StackedRowOptions{
							Title: "Option", Description: "Description", Badge: "Custom", Value: "15", Notice: "Changed",
							Modified: true, OnReset: hit, ResetLabel: "Reset", Disabled: local,
						}, control)
					case "disclosure":
						row = settings.DisclosureRow(c, &open, settings.DisclosureRowOptions{
							Title: "Option", Description: "Description", Summary: "Custom",
							Modified: true, OnReset: hit, ResetLabel: "Reset", Disabled: local,
						}, control)
					}
					row.Draw(func(_ *ui.Painter, _ ui.Rect) {})
				})
				if afterChildren {
					parent.Disabled(true)
				}
				ui.Button(c, "Continue")
			}, 420, 240)
			reset, ok := tt.AccessByRole(ui.RoleButton, "Option · Reset")
			if !ok || !reset.Disabled {
				t.Fatal("missing explicitly disabled reset")
			}
			x, y := reset.Bounds.X+reset.Bounds.W/2, reset.Bounds.Y+reset.Bounds.H/2
			tt.Move(x, y)
			reference := bytes.Clone(tt.Image().Pix)
			local = false
			for _, late := range []bool{false, true} {
				beforeChildren, afterChildren = !late, late
				tt.Frame()
				tt.Move(x, y)
				if !bytes.Equal(tt.Image().Pix, reference) || tt.Cursor() == ui.CursorPointer {
					t.Errorf("disabled ancestor (after children=%t) did not match disabled row chrome or cursor", late)
				}
				for _, name := range []string{"Option · Reset", "Edit"} {
					node, ok := tt.AccessByRole(ui.RoleButton, name)
					if !ok || !node.Disabled {
						t.Fatalf("missing disabled action %q", name)
					}
					clickNode(t, tt, ui.RoleButton, name)
				}
				if kind == "disclosure" {
					clickNode(t, tt, ui.RoleDisclosure, "Option")
					if tt.Cursor() == ui.CursorPointer || !open {
						t.Error("disabled disclosure retained its action cursor or toggled")
					}
				}
				if hits != 0 {
					t.Fatalf("disabled row fired %d callbacks", hits)
				}
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Continue") {
				t.Fatal("Tab did not skip the disabled row")
			}
			beforeChildren, afterChildren = false, false
			tt.Frame()
			tt.Move(x, y)
			if bytes.Equal(tt.Image().Pix, reference) || tt.Cursor() != ui.CursorPointer {
				t.Error("row did not restore enabled chrome and cursor")
			}
			clickNode(t, tt, ui.RoleButton, "Option · Reset")
			if hits != 1 {
				t.Fatalf("enabled reset fired %d times", hits)
			}
		})
	}
}

func TestDisabledSubNavKeepsSelectionAndMutesTabs(t *testing.T) {
	items := []settings.SubNavItem{{ID: "one", Label: "General"}, {ID: "two", Label: "Appearance"}}
	active := items[0].ID
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	var disabled bool
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(appearance.Theme)
		ui.Column(c).Fill().Padding(12).DimDisabled(false).Children(func() {
			settings.SubNavLayout(c, &active, items, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, nil).
				Draw(func(_ *ui.Painter, _ ui.Rect) {})
		}).Disabled(disabled)
	}, 380, 180)
	disabled = true
	tt.Frame()
	clickNode(t, tt, ui.RoleTab, items[1].Label)
	tab, ok := tt.AccessByRole(ui.RoleTab, items[0].Label)
	if !ok || !tab.Disabled || !tab.Selected || active != items[0].ID || tt.Cursor() == ui.CursorPointer {
		t.Errorf("disabled tab strip: active=%q cursor=%v selected=%+v", active, tt.Cursor(), tab)
	}
	edge := theme.TokensForAppearance(appearance).Disabled.Border
	pixel := tt.Image().RGBAAt(int(tab.Bounds.X+tab.Bounds.W/2), int(tab.Bounds.Y))
	if pixel.R != edge.R || pixel.G != edge.G || pixel.B != edge.B {
		t.Errorf("disabled selection border=%v, want %v", pixel, edge)
	}
}
