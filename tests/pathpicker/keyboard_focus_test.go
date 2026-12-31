package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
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
	h.Key(0, ui.KeyTab)
	if !h.Focused("Refresh directory") {
		t.Fatal("expected focus on refresh")
	}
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
	if !h.Focused("Cancel") {
		t.Fatal("expected Cancel before Create")
	}
	cancel, _ := h.AccessByRole(ui.RoleButton, "Cancel")
	create, _ := h.AccessByRole(ui.RoleButton, "Create")
	testkit.AssertButtonOrder(t, ui.LeftToRight, cancel.Bounds, create.Bounds)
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
	if ed, _ := h.AccessByRole(ui.RoleComboBox, ""); !ed.Focused {
		t.Fatal("canceling creation did not return focus to the path editor")
	}
	h.Key(0, ui.KeyEscape)
	if open.Peek() || cancels != 1 {
		t.Fatalf("fresh Escape: open=%t cancels=%d", open.Peek(), cancels)
	}
}

func TestPathInputHeldEscapeInDialog(t *testing.T) {
	for _, layer := range []string{"browse", "completion"} {
		t.Run(layer, func(t *testing.T) {
			st := loadedWork(t, pathpicker.Entry{Name: "docs", IsDir: true})
			outer := ui.NewSignal(true)
			value := ui.NewSignal("/work/")
			cancels := 0
			h := newEnTester(t, func() {
				ui.Dialog(outer, func(ui.Element) {
					ui.Button("Before").AutoFocus()
					pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: pathpicker.Options{
						OnCreateDirectory: func(pathpicker.CreateRequest) {},
						OnCancel:          func() { cancels++ },
					}})
				})
			}, 900, 680)
			holdEscape := func() {
				t.Helper()
				h.KeyPress(0, ui.KeyEscape)
				h.KeyRepeat(0, ui.KeyEscape)
				h.KeyRelease(0, ui.KeyEscape)
				if !outer.Peek() {
					t.Fatal("held Escape closed the outer dialog")
				}
			}
			if layer == "browse" {
				for _, name := range []string{"Browse", "New Folder"} {
					if err := h.Click(name); err != nil {
						t.Fatal(err)
					}
				}
				h.Type("archive")
				if err := h.Click("Navigation & Shortcuts"); err != nil || !h.HasText("Move selection") {
					t.Fatalf("open help: %v", err)
				}
				holdEscape()
				if draft, ok := h.AccessByRole(ui.RoleTextField, "New Folder"); !ok || draft.Value != "archive" || h.HasText("Move selection") {
					t.Fatal("expected help to close and the draft to remain")
				}
				holdEscape()
				if _, ok := h.AccessByRole(ui.RoleTextField, "New Folder"); ok || !h.HasText("Select Directory") || cancels != 0 {
					t.Fatal("expected only the draft to close")
				}
				holdEscape()
				if cancels != 1 || !h.Focused("Browse") {
					t.Fatalf("browse cancels=%d focused=%t", cancels, h.Focused("Browse"))
				}
			} else {
				focusOmnibar(t, h)
				if !h.HasText("docs") {
					t.Fatal("completion did not open")
				}
				h.Key(0, ui.KeyF1)
				if !h.HasText("Move selection") {
					t.Fatal("completion help did not open")
				}
				holdEscape()
				if h.HasText("Move selection") || !h.HasText("docs") {
					t.Fatal("expected only completion help to close")
				}
				holdEscape()
				if h.HasText("docs") {
					t.Fatal("completion stayed open")
				}
			}
			h.Key(0, ui.KeyEscape)
			if outer.Peek() {
				t.Fatal("fresh Escape did not close the outer dialog")
			}
		})
	}
}

func TestDirectoryToolsKeyboard(t *testing.T) {
	for _, form := range []string{"browser", "dialog"} {
		t.Run(form, func(t *testing.T) {
			st := loadedWork(t, pathpicker.Entry{Name: "file.txt"})
			open := ui.NewSignal(true)
			opts := pathpicker.Options{Mode: pathpicker.ModeFile, OnCreateDirectory: func(pathpicker.CreateRequest) {}}
			h := newEnTester(t, func() {
				if form == "dialog" {
					pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{Options: opts})
					return
				}
				pathpicker.Browser(st, opts)
			}, 800, 600)
			focusOmnibar(t, h)
			tab := func(mods ui.Modifiers, name string) {
				t.Helper()
				h.Key(mods, ui.KeyTab)
				if !h.Focused(name) {
					t.Fatalf("expected focus on %q", name)
				}
			}
			tab(0, "Show hidden items")
			tab(0, "New Folder")
			h.KeyPress(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
			h.Type("archive")
			if draft, ok := h.AccessByRole(ui.RoleTextField, "New Folder"); !ok || draft.Value != "archive" {
				t.Fatal("expected an editable folder name")
			}
			h.Key(0, ui.KeyEscape)
			if ed, _ := h.AccessByRole(ui.RoleComboBox, ""); !ed.Focused {
				t.Fatal("expected focus on path after cancel")
			}
			tab(0, "Show hidden items")
			tab(0, "New Folder")
			tab(ui.Shift, "Show hidden items")
			h.Key(0, ui.KeySpace)
			if !h.Focused("Hide dotfiles") {
				t.Fatal("expected focus to stay on the hidden files toggle")
			}
		})
	}
}

func TestHeldHiddenFilesToggle(t *testing.T) {
	st := loadedWork(t)
	confirms := 0
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{
			OnConfirm: func(pathpicker.ConfirmEvent) { confirms++ },
		})
	}, 800, 600)
	focusOmnibar(t, h)
	h.Key(0, ui.KeyTab)
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		h.KeyPress(0, key)
		h.KeyRepeat(0, key)
		h.KeyRelease(0, key)
		if !st.ShowHidden() || !h.Focused("Hide dotfiles") || confirms != 0 {
			t.Errorf("held %v: hidden=%v focused=%v confirms=%d", key, st.ShowHidden(), h.Focused("Hide dotfiles"), confirms)
		}
		h.Key(0, key)
		if st.ShowHidden() || !h.Focused("Show hidden items") || confirms != 0 {
			t.Errorf("fresh %v did not toggle back, confirms=%d", key, confirms)
		}
	}
}

func TestCompletionTabSkipsHiddenFilesToggle(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "file.txt"})
	value := ui.NewSignal("/work/")
	h := newEnTester(t, func() {
		pathpicker.PathInput(value, st, pathpicker.InputOptions{})
	}, 800, 600)
	focusOmnibar(t, h)
	if _, ok := h.AccessByRole(ui.RoleButton, "Show hidden items"); !ok {
		t.Fatal("expected the completion toggle")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Browse") {
		t.Fatal("Tab did not reach Browse")
	}
}
