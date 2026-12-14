package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestBrowserDisabledContract(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	fs := newFakeFS()
	confirmLabel := ui.NewSignal("Choose")
	title := ui.NewSignal("Projects")
	confirms := 0

	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return pathpicker.Browser(state, pathpicker.Options{
				Height:          148,
				Title:           title.Get,
				ConfirmLabel:    confirmLabel.Get,
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(state),
				OnConfirm:       func(pathpicker.ConfirmEvent) { confirms++ },
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			confirmLabel.Set("Apply")
			confirmLabel.Set("Choose")
			title.Set("Workspaces")
			title.Set("Projects")
			state.SetShowHidden(true)
			state.SetShowHidden(false)
		},
		Trigger: func(h *testkit.Harness) {
			if btn, ok := h.AccessByRole(ui.RoleButton, confirmLabel.Peek()); ok && btn.Bounds.W > 0 && btn.Bounds.H > 0 {
				h.ClickAt(testkit.AccessCenter(btn))
			}
		},
		Fires: func() int { return confirms },
	})
}

func TestPathInputDisabledContract(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	fs := newFakeFS()
	value := ui.NewSignal("~/workspaces/")
	label := ui.NewSignal("Workspace")
	invalid := ui.NewSignal(false)
	readOnly := ui.NewSignal(false)
	confirms := 0

	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return pathpicker.PathInput(value, state, pathpicker.InputOptions{
				Label:    label.Get,
				Invalid:  invalid.Get,
				ReadOnly: readOnly.Get,
				Options: pathpicker.Options{
					HomePath:        prop.Str("~"),
					OnLoadDirectory: fs.load(state),
					OnConfirm:       func(pathpicker.ConfirmEvent) { confirms++ },
				},
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			label.Set("Target Path")
			label.Set("Workspace")
			invalid.Set(true)
			invalid.Set(false)
			readOnly.Set(true)
			readOnly.Set(false)
		},
		Trigger: func(h *testkit.Harness) {
			if cb, ok := h.AccessByRole(ui.RoleComboBox, "Workspace"); ok && cb.Bounds.W > 0 && cb.Bounds.H > 0 {
				h.ClickAt(testkit.AccessCenter(cb))
				h.Key(0, ui.KeyEnter)
			}
		},
		Fires: func() int { return confirms },
	})
}
