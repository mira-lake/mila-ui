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
	var got string
	h, ready, saves := keyboardBrowser(t, func(e pathpicker.ConfirmEvent) { got = e.Path })
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	ready()
	ed, _ := h.AccessByRole(ui.RoleComboBox, "")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if !ed.Focused || *saves != 0 || got != "/work" {
		t.Fatalf("editor focused=%t saves=%d confirmed=%q", ed.Focused, *saves, got)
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

func TestRetryCreateFromNameField(t *testing.T) {
	for _, mode := range []string{"sync", "async", "host focus"} {
		t.Run(mode, func(t *testing.T) {
			st := loadedWork(t)
			var request pathpicker.CreateRequest
			var other ui.Element
			reject := func() {
				if !st.ApplyCreateResult(pathpicker.CreateResult{RequestID: request.RequestID, ErrorMessage: "try again"}) {
					t.Fatal(request)
				}
			}
			h := newEnTester(t, func() {
				ui.Column().Children(func() {
					other = ui.Button("Other")
					pathpicker.Browser(st, pathpicker.Options{OnCreateDirectory: func(r pathpicker.CreateRequest) {
						request = r
						if r.Name == "new" {
							if mode == "sync" {
								reject()
							}
							if mode == "host focus" {
								other.Focus()
							}
						} else {
							st.ApplyCreateResult(pathpicker.CreateResult{RequestID: r.RequestID, CreatedPath: r.FullPath})
						}
					}})
				})
			}, 800, 600)
			if err := h.Click("New Folder"); err != nil {
				t.Fatal(err)
			}
			h.Type("new")
			h.Key(0, ui.KeyEnter)
			if mode != "sync" {
				reject()
			}
			h.Frame()
			if !h.HasText("try again") {
				t.Fatal("missing creation error")
			}
			if mode == "host focus" {
				if !h.Focused("Other") {
					t.Fatal("host lost focus")
				}
				return
			}
			if ed, _ := h.AccessByRole(ui.RoleTextField, "New Folder"); !ed.Focused {
				t.Error("name field lost focus")
			}
			h.Type("er")
			h.Key(0, ui.KeyEnter)
			if ed, _ := h.AccessByRole(ui.RoleComboBox, ""); !ed.Focused || request.Name != "newer" {
				t.Fatalf("retry=%q editor focused=%v", request.Name, ed.Focused)
			}
		})
	}
}

func TestModifiedEnterRepeatReachesHost(t *testing.T) {
	st := loadedWork(t)
	hits := 0
	h := newEnTester(t, func() {
		ui.Shortcut(ui.Cmd, ui.KeyEnter, func() { hits++ })
		pathpicker.Browser(st, pathpicker.Options{})
	}, 800, 600)
	focusOmnibar(t, h)
	h.KeyPress(ui.Cmd, ui.KeyEnter)
	h.KeyRepeat(ui.Cmd, ui.KeyEnter)
	h.KeyRelease(ui.Cmd, ui.KeyEnter)
	if hits != 2 {
		t.Fatalf("host activations=%d", hits)
	}
}

func TestEscapeFromCreateButton(t *testing.T) {
	st := loadedWork(t)
	open := ui.NewSignal(true)
	cancels := 0
	h := newEnTester(t, func() {
		pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{Options: pathpicker.Options{
			OnCreateDirectory: func(pathpicker.CreateRequest) {},
			OnCancel:          func() { cancels++ },
		}})
	}, 840, 620)
	if err := h.Click("New Folder"); err != nil {
		t.Fatal(err)
	}
	h.Type("docs")
	h.Key(0, ui.KeyTab)
	if !h.Focused("Create") {
		t.Fatal("expected focus on Create")
	}
	h.KeyPress(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if _, draft := h.AccessByRole(ui.RoleTextField, "New Folder"); draft || !open.Peek() || cancels != 0 {
		t.Fatalf("draft=%t open=%t cancels=%d", draft, open.Peek(), cancels)
	}
	h.Key(0, ui.KeyEscape)
	if open.Peek() || cancels != 1 {
		t.Fatalf("fresh Escape: open=%t cancels=%d", open.Peek(), cancels)
	}
}
