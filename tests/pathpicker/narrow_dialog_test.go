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
			if next, _ := h.AccessByRole(ui.RoleComboBox, ""); next.Focused {
				t.Errorf("Tab stuck at %v %v", width, dir)
			}
			h.Key(ui.Shift, ui.KeyTab)
			if next, _ := h.AccessByRole(ui.RoleComboBox, ""); !next.Focused {
				t.Errorf("Shift+Tab missed editor at %v %v", width, dir)
			}
			// Traversing back selects all text in the native field.
			h.Key(0, ui.KeyBackspace)
			if next, _ := h.AccessByRole(ui.RoleComboBox, ""); width == 276 && (ed.Value != "/work/z" || next.Value != "") {
				t.Errorf("Backspace %q -> %q", ed.Value, next.Value)
			}
			h.Key(0, ui.KeyEscape)
			if open.Peek() || width == 276 && ed.Bounds.W <= 0 {
				t.Errorf("direction=%v dialog=%v editor=%v open=%v", dir, width, ed.Bounds.W, open.Peek())
			}
		}
	}
}

func TestCollapsedBrowserTab(t *testing.T) {
	st := loadedWork(t)
	h := newEnTester(t, func() {
		ui.Column().Children(func() {
			ui.Button("Before").AutoFocus()
			pathpicker.Browser(st, pathpicker.Options{Width: 200, HomePath: func() string { return "/home" }, OnCreateDirectory: func(pathpicker.CreateRequest) {}})
			ui.Button("After")
		})
	}, 800, 600)
	for i := 0; i < 5; i++ {
		h.Key(0, ui.KeyTab)
		if ed, _ := h.AccessByRole(ui.RoleComboBox, ""); ed.Focused && ed.Bounds.W == 0 {
			h.Key(0, ui.KeyTab)
			if next, _ := h.AccessByRole(ui.RoleComboBox, ""); next.Focused {
				t.Fatal("Tab stuck in collapsed browser")
			}
			return
		}
	}
	t.Fatal("collapsed editor did not receive focus")
}
