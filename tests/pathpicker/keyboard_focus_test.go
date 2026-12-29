package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func keyboardBrowser(t *testing.T, confirm func(pathpicker.ConfirmEvent)) (*ui.Tester, func(), *int) {
	t.Helper()
	st := pathpicker.NewState("/")
	t.Cleanup(st.Close)
	var req pathpicker.LoadRequest
	saves := 0
	h := newEnTester(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { saves++ })
		ui.Column().Children(func() {
			ui.Button("before").AutoFocus()
			pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: func(r pathpicker.LoadRequest) { req = r }, OnConfirm: confirm})
		})
	}, 800, 600)
	ready := func() {
		if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: req.RequestID, Status: pathpicker.LoadReady, Entries: []pathpicker.Entry{{Name: "work", IsDir: true}}}) {
			t.Fatal(req)
		}
		h.Frame()
	}
	ready()
	h.Key(0, ui.KeyTab)
	return h, ready, &saves
}

func TestHeldEnterConfirmsOnce(t *testing.T) {
	var got []string
	h, _, _ := keyboardBrowser(t, func(e pathpicker.ConfirmEvent) { got = append(got, e.Path) })
	h.Key(0, ui.KeyEnd)
	h.Type("w")
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if len(got) != 1 || got[0] != "/work" {
		t.Fatalf("confirmed %q", got)
	}
	h.Key(0, ui.KeyEnter)
	if len(got) != 2 || got[1] != "/" {
		t.Fatalf("fresh Enter confirmed %q", got)
	}
}

func TestRefreshKeepsKeyboardFocus(t *testing.T) {
	h, ready, saves := keyboardBrowser(t, nil)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	ready()
	ed, _ := h.AccessByRole(ui.RoleComboBox, "")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if !ed.Focused || *saves != 0 {
		t.Fatalf("editor focused=%t saves=%d", ed.Focused, *saves)
	}
}

func TestCreateKeepsKeyboardFocus(t *testing.T) {
	st := pathpicker.NewState("/")
	defer st.Close()
	var req pathpicker.CreateRequest
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{
			OnLoadDirectory: func(r pathpicker.LoadRequest) {
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: r.RequestID, Status: pathpicker.LoadReady})
			},
			OnCreateDirectory: func(r pathpicker.CreateRequest) { req = r },
		})
	}, 800, 600)
	if err := h.Click("New Folder"); err != nil {
		t.Fatal(err)
	}
	h.Type("new")
	h.Key(0, ui.KeyEnter)
	if req.RequestID == 0 || !st.ApplyCreateResult(pathpicker.CreateResult{RequestID: req.RequestID, CreatedPath: req.FullPath}) {
		t.Fatal(req)
	}
	h.Frame()
	if ed, _ := h.AccessByRole(ui.RoleComboBox, ""); !ed.Focused {
		t.Fatal("editor lost focus after creation")
	}
}

func TestRemovedFileReturnsFocusToEditor(t *testing.T) {
	st := pathpicker.NewState("/")
	defer st.Close()
	st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/", Status: pathpicker.LoadReady, Entries: []pathpicker.Entry{{Name: "file"}}})
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{Mode: pathpicker.ModeFile, ConfirmLabel: func() string { return "Choose" }})
	}, 800, 600)
	focusOmnibar(t, h)
	h.Key(0, ui.KeyDown)
	if err := h.Focus("Choose"); err != nil || !h.Focused("Choose") {
		t.Fatalf("focus confirmation: %v", err)
	}
	st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/", Status: pathpicker.LoadReady})
	h.Frame()
	if ed, _ := h.AccessByRole(ui.RoleComboBox, ""); !ed.Focused {
		t.Fatal("editor lost focus after file disappeared")
	}
}
