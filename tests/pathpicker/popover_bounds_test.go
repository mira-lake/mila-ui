package pathpicker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPathPickerPopoverClampsAndFlipsNearBottomEdge(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	value := ui.NewSignal("~/workspaces/")
	load := newFakeFS().load(state)

	const winW, winH = 560, 320
	tt := newEnTester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		theme.WithReducedMotion(ui.NewSignal(true), func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Justify(s.End)).Children(func() {
				pathpicker.PathInput(value, state, pathpicker.InputOptions{
					Options: pathpicker.Options{
						OnLoadDirectory: load,
					},
				})
			})
		}).Style(s.Size(s.Fill))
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
		if info.Role == ui.RoleListItem {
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
