package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestNarrowDialogKeyboardExit(t *testing.T) {
	for _, width := range []float32{276, 200} {
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			st := pathpicker.NewState("/work")
			t.Cleanup(st.Close)
			open := ui.NewSignal(false)
			h := newEnTester(t, func() {
				ui.Button("before").AutoFocus().OnClick(func() { open.Set(true) })
				pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{Options: pathpicker.Options{
					Width:             width,
					HomePath:          func() string { return "/home" },
					OnCreateDirectory: func(pathpicker.CreateRequest) {},
					OnLoadDirectory: func(r pathpicker.LoadRequest) {
						st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: r.RequestID, Status: pathpicker.LoadReady})
					},
				}})
			}, 800, 600)
			h.SetDirection(dir)
			h.Key(0, ui.KeyEnter)
			h.Frame()
			h.Type("z")
			if !open.Peek() {
				t.Fatal("dialog did not open")
			}
			ed, _ := h.AccessByRole(ui.RoleComboBox, "")
			h.Key(0, ui.KeyTab)
			h.Key(ui.Shift, ui.KeyTab)
			h.Key(0, ui.KeyBackspace)
			h.Key(0, ui.KeyEscape)
			if open.Peek() || width == 276 && ed.Bounds.W <= 0 {
				t.Errorf("direction=%v dialog=%v editor=%v open=%v", dir, width, ed.Bounds.W, open.Peek())
			}
		}
	}
}
