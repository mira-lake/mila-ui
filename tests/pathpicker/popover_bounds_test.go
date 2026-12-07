package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPathPickerPopoverClampsAndFlipsNearBottomEdge(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	value := "~/workspaces/"
	load := newFakeFS().load(state)

	const winW, winH = 560, 320
	tt := newEnTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Justify(ui.End).Children(func() {
			pathpicker.PathInput(c, &value, state, pathpicker.InputOptions{
				Options: pathpicker.Options{
					OnLoadDirectory: load,
					ReduceMotion:    true,
				},
			})
		})
	}, winW, winH)

	focusOmnibar(t, tt)
	tt.Frame()

	var field ui.AccessInfo
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleComboBox || info.Role == ui.RoleTextField {
			field = info
			break
		}
	}
	if field.Bounds.W <= 0 {
		t.Fatal("missing PathInput text field")
	}

	foundOption := false
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleOption {
			foundOption = true
			if info.Bounds.Y < 0 || info.Bounds.Y+info.Bounds.H > winH {
				t.Fatalf("popover option %q overflowed viewport [0, %d]: bounds=%+v", info.Name, winH, info.Bounds)
			}
			if info.Bounds.Y+info.Bounds.H > field.Bounds.Y+1 {
				t.Fatalf("popover option %q did not flip above bottom-anchored field: option=%+v field=%+v", info.Name, info.Bounds, field.Bounds)
			}
		}
	}
	if !foundOption {
		t.Fatal("completion popover did not open with options")
	}
}
