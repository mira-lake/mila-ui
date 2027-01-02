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

func TestPathInputPopoverSelectRespectsHostFocus(t *testing.T) {
	cases := []string{"dest-focus", "dialog-open", "normal-no-redirect", "mode-file-drill-redirect"}
	for _, tc := range cases {
		t.Run(tc, func(t *testing.T) {
			st := loadedWork(t, pathpicker.Entry{Name: "backend-api", IsDir: true})
			value := ui.NewSignal("/work/")
			dlgOpen := ui.NewSignal(false)
			var dest, dlgBtn ui.Element
			var confirmed string

			mode := pathpicker.ModeDirectory
			if tc == "mode-file-drill-redirect" {
				mode = pathpicker.ModeFile
			}
			opts := pathpicker.InputOptions{
				Options: pathpicker.Options{
					Mode: mode,
					OnConfirm: func(ev pathpicker.ConfirmEvent) {
						confirmed = ev.Path
						switch tc {
						case "dest-focus":
							dest.Focus()
						case "dialog-open":
							dlgOpen.Set(true)
							ui.Flush()
							dlgBtn.Focus()
						}
					},
				},
			}
			if tc == "mode-file-drill-redirect" {
				opts.OnLoadDirectory = func(req pathpicker.LoadRequest) {
					st.ApplyDirectoryResult(pathpicker.DirectoryResult{
						RequestID: req.RequestID,
						Status:    pathpicker.LoadReady,
					})
					if req.Path == "/work/backend-api" {
						dest.Focus()
					}
				}
			}

			h := newEnTester(t, func() {
				ui.Column().Children(func() {
					pathpicker.PathInput(value, st, opts)
					dest = ui.Button("NextField")
					ui.DialogBase(dlgOpen, func(_, panel ui.Element) {
						panel.Children(func() {
							dlgBtn = ui.Button("ConfirmDialogBtn")
						})
					})
				})
			}, 800, 600)

			focusOmnibar(t, h)
			if err := h.Click("backend-api"); err != nil {
				t.Fatalf("click completion item: %v", err)
			}
			h.Frame()

			ed, _ := h.AccessByRole(ui.RoleComboBox, "")
			switch tc {
			case "dest-focus":
				if confirmed != "/work/backend-api" {
					t.Fatalf("expected confirm /work/backend-api, got %q", confirmed)
				}
				if !dest.Focused() || ed.Focused {
					t.Fatalf("popover select stole focus from OnConfirm dest.Focus(): destFocused=%v editorFocused=%v", dest.Focused(), ed.Focused)
				}
			case "dialog-open":
				if confirmed != "/work/backend-api" {
					t.Fatalf("expected confirm /work/backend-api, got %q", confirmed)
				}
				if !dlgBtn.Focused() || ed.Focused {
					t.Fatalf("popover select stole focus from OnConfirm dialog: dlgFocused=%v editorFocused=%v", dlgBtn.Focused(), ed.Focused)
				}
			case "normal-no-redirect":
				if confirmed != "/work/backend-api" {
					t.Fatalf("expected confirm /work/backend-api, got %q", confirmed)
				}
				if !ed.Focused {
					t.Fatal("normal popover select without redirect lost editor focus")
				}
			case "mode-file-drill-redirect":
				if !dest.Focused() || ed.Focused {
					t.Fatalf("popover folder drill stole focus from OnLoadDirectory dest.Focus(): destFocused=%v editorFocused=%v", dest.Focused(), ed.Focused)
				}
			}
		})
	}
}

func TestPathPickerBlurSourceSwapBlocksStaleJump(t *testing.T) {
	cases := []string{"setpath-without-flush", "replace-place-and-flush", "no-redirect-focuses-editor"}
	for _, tc := range cases {
		t.Run(tc, func(t *testing.T) {
			st := loadedWork(t)
			placesSig := ui.NewSignalFunc([]pathpicker.Place{{Label: "JumpPlace", Path: "/old"}}, nil)
			var reqs []string
			var outside ui.Element

			h := newEnTester(t, func() {
				ui.Column().Children(func() {
					outside = ui.Button("Outside")
					outside.OnFocus(func(on bool) {
						if on {
							return
						}
						switch tc {
						case "setpath-without-flush":
							st.SetPath("/host")
						case "replace-place-and-flush":
							placesSig.Set([]pathpicker.Place{{Label: "JumpPlace", Path: "/replacement"}})
							st.SetPath("/host")
							ui.Flush()
						}
					})
					pathpicker.Browser(st, pathpicker.Options{
						Shortcuts: placesSig.Get,
						OnLoadDirectory: func(req pathpicker.LoadRequest) {
							reqs = append(reqs, req.Path)
							st.ApplyDirectoryResult(pathpicker.DirectoryResult{
								RequestID: req.RequestID,
								Status:    pathpicker.LoadReady,
							})
						},
					})
				})
			}, 900, 700)

			outside.Focus()
			h.Frame()
			if !outside.Focused() {
				t.Fatal("failed to focus Outside button")
			}

			if err := h.Click("JumpPlace"); err != nil {
				t.Fatalf("click JumpPlace: %v", err)
			}
			h.Frame()

			ed, _ := h.AccessByRole(ui.RoleComboBox, "")
			switch tc {
			case "setpath-without-flush", "replace-place-and-flush":
				if st.CurrentPath() != "/host" {
					t.Fatalf("stale jump overwrote host path: current=%q reqs=%v", st.CurrentPath(), reqs)
				}
				for _, r := range reqs {
					if r == "/old" {
						t.Fatalf("stale /old directory load fired after blur source swap: reqs=%v", reqs)
					}
				}
			case "no-redirect-focuses-editor":
				if st.CurrentPath() != "/old" || !ed.Focused {
					t.Fatalf("expected navigation to /old and editor focused: current=%q focused=%v reqs=%v", st.CurrentPath(), ed.Focused, reqs)
				}
			}
		})
	}
}

func TestPathPickerBlurListingUpdateBlocksStaleDrill(t *testing.T) {
	const baseDir = "/a/b/c/d/e/work"
	mounts := []string{"standalone", "dialog"}
	cases := []struct {
		name    string
		summary bool
		disable bool
		flush   bool
	}{
		{"summary-delete-no-flush", true, false, false},
		{"summary-disable-no-flush", true, true, false},
		{"row-disable-no-flush", false, true, false},
		{"row-disable-with-flush", false, true, true},
	}
	for _, mountMode := range mounts {
		for _, tc := range cases {
			t.Run(mountMode+"/"+tc.name, func(t *testing.T) {
				st := pathpicker.NewState(baseDir)
				t.Cleanup(st.Close)
				if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					Path:    baseDir,
					Status:  pathpicker.LoadReady,
					Entries: []pathpicker.Entry{{Name: "sub", IsDir: true}},
				}) {
					t.Fatal("failed to preload baseDir")
				}
				open := ui.NewSignal(true)
				var reqs []string
				var origin ui.Element
				armed := false
				blurCount := 0

				body := func() {
					ui.Column().Children(func() {
						origin = ui.Button("Origin")
						origin.OnFocus(func(on bool) {
							if on || !armed {
								return
							}
							blurCount++
							entries := []pathpicker.Entry{{Name: "other", IsDir: true}}
							if tc.disable {
								entries = []pathpicker.Entry{{Name: "sub", IsDir: true, Disabled: true}}
							}
							if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{
								Path:    baseDir,
								Status:  pathpicker.LoadReady,
								Entries: entries,
							}) {
								t.Error("ApplyDirectoryResult returned false in blur")
							}
							if tc.flush {
								ui.Flush()
							}
						})
						pathpicker.Browser(st, pathpicker.Options{
							OnLoadDirectory: func(req pathpicker.LoadRequest) {
								reqs = append(reqs, req.Path)
								st.ApplyDirectoryResult(pathpicker.DirectoryResult{
									RequestID: req.RequestID,
									Status:    pathpicker.LoadReady,
								})
							},
						})
					})
				}

				h := newEnTester(t, func() {
					if mountMode == "dialog" {
						ui.DialogBase(open, func(_, panel ui.Element) {
							panel.Children(body)
						})
						return
					}
					body()
				}, 900, 700)

				// Select "sub" so both summary and row "Open directory sub" buttons exist.
				if err := h.Click("sub"); err != nil {
					t.Fatalf("select sub row: %v", err)
				}
				h.Frame()

				var summaryBtn, rowBtn ui.Rect
				found := 0
				for _, n := range h.AccessAll() {
					if n.Role == ui.RoleButton && n.Name == "Open directory sub" && n.Bounds.W > 0 && n.Bounds.H > 0 {
						if found == 0 {
							summaryBtn = n.Bounds
						} else if found == 1 {
							rowBtn = n.Bounds
						}
						found++
					}
				}
				if found != 2 {
					t.Fatalf("expected 2 'Open directory sub' buttons (summary + row), got %d", found)
				}
				if summaryBtn.Y > rowBtn.Y {
					summaryBtn, rowBtn = rowBtn, summaryBtn
				}

				origin.Focus()
				h.Frame()
				if !origin.Focused() {
					t.Fatal("failed to focus Origin")
				}
				armed = true

				btn := rowBtn
				if tc.summary {
					btn = summaryBtn
				}
				h.ClickAt(btn.Center())
				h.Frame()

				if blurCount != 1 {
					t.Fatalf("expected 1 blur invocation, got %d", blurCount)
				}
				if st.CurrentPath() != baseDir || len(reqs) != 0 {
					t.Fatalf("stale drill entered deleted/disabled sub: current=%q reqs=%v", st.CurrentPath(), reqs)
				}
			})
		}
	}
}

func TestPathPickerBlurReplacingDefaultHomeBlocksStaleJump(t *testing.T) {
	st := loadedWork(t)
	placesSig := ui.NewSignalFunc([]pathpicker.Place(nil), nil)
	var reqs []string
	var outside ui.Element

	h := newEnTester(t, func() {
		ui.Column().Children(func() {
			outside = ui.Button("Outside")
			outside.OnFocus(func(on bool) {
				if !on {
					placesSig.Set([]pathpicker.Place{{Label: "JumpPlace", Path: "/replacement"}})
				}
			})
			pathpicker.Browser(st, pathpicker.Options{
				HomePath:  func() string { return "/old" },
				Shortcuts: placesSig.Get,
				OnLoadDirectory: func(req pathpicker.LoadRequest) {
					reqs = append(reqs, req.Path)
					st.ApplyDirectoryResult(pathpicker.DirectoryResult{
						RequestID: req.RequestID,
						Status:    pathpicker.LoadReady,
					})
				},
			})
		})
	}, 900, 700)

	var quickHome ui.Rect
	homeCount := 0
	for _, n := range h.AccessAll() {
		if n.Role == ui.RoleButton && n.Name == "Go to home directory" && n.Bounds.W > 0 && n.Bounds.H > 0 {
			if homeCount == 0 || n.Bounds.Y > quickHome.Y {
				quickHome = n.Bounds
			}
			homeCount++
		}
	}
	if homeCount < 2 {
		t.Fatalf("expected omnibar + quick-access home buttons, got %d", homeCount)
	}

	outside.Focus()
	h.Frame()
	if !outside.Focused() {
		t.Fatal("failed to focus Outside")
	}

	h.ClickAt(quickHome.Center())
	h.Frame()

	if st.CurrentPath() != "/work" || len(reqs) != 0 {
		t.Fatalf("replaced default home still jumped to stale target: current=%q reqs=%v", st.CurrentPath(), reqs)
	}
}
