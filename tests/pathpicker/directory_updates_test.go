package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestCreateDraftTracksOpeningAndDirectoryStatus(t *testing.T) {
	for _, action := range []string{"replace", "reopen", "denied", "hidden"} {
		t.Run(action, func(t *testing.T) {
			st := loadedWork(t, pathpicker.Entry{Name: ".other", IsDir: true})
			var name string
			reopen := ui.NewSignal(false)
			tt := newEnTester(t, func() {
				ui.Watch(reopen.Get, func(now, _ bool) {
					if now {
						st.CancelCreateFolder()
						st.BeginCreateFolder("new")
					}
				})
				pathpicker.Browser(st, pathpicker.Options{OnCreateDirectory: func(req pathpicker.CreateRequest) {
					name = req.Name
					if !st.ApplyCreateResult(pathpicker.CreateResult{RequestID: req.RequestID, CreatedPath: req.FullPath}) {
						t.Error("creation rejected")
					}
				}})
			}, 780, 540)
			st.BeginCreateFolder("old")
			tt.Frame()
			want := "new"
			switch action {
			case "reopen":
				reopen.Set(true)
			case "replace":
				st.BeginCreateFolder("new")
			case "denied":
				st.Refresh(func(req pathpicker.LoadRequest) {
					st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: req.RequestID, Status: pathpicker.LoadPermissionDenied})
				})
				want = ""
			case "hidden":
				st.CancelCreateFolder()
				tt.Frame()
				want = ".archive"
				st.BeginCreateFolder(want)
			}
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if name != want {
				t.Fatalf("created %q, want %q", name, want)
			}
			if action == "hidden" && (!tt.HasText(name) || st.SelectedPath() != "/work/.archive" || tt.HasText(".other") || st.ShowHidden()) {
				t.Fatalf("selection %q texts %v", st.SelectedPath(), tt.Texts())
			}
		})
	}
}

func TestBrowseCreationUpdatesParentListing(t *testing.T) {
	for _, action := range []string{`Select "archive"`, "Cancel"} {
		t.Run(action, func(t *testing.T) {
			st := loadedWork(t)
			value := ui.NewSignal("/work/")
			tt := newEnTester(t, func() {
				pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: pathpicker.Options{OnCreateDirectory: func(req pathpicker.CreateRequest) {
					if !st.ApplyCreateResult(pathpicker.CreateResult{RequestID: req.RequestID, CreatedPath: req.FullPath}) {
						t.Error("creation rejected")
					}
				}}})
			}, 780, 540)
			st.OpenDialog()
			tt.Frame()
			if err := tt.Click("New Folder"); err != nil {
				t.Fatal(err)
			}
			tt.Type("archive")
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleListItem, "archive"); !ok {
				t.Fatal("draft did not show new directory")
			}
			if err := tt.Click(action); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			want := "/work/"
			if action == `Select "archive"` {
				want += "archive"
			}
			if value.Peek() != want {
				t.Fatalf("value %q", value.Peek())
			}
			st.OpenDialog()
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleListItem, "archive"); !ok {
				t.Fatalf("missing new directory: %v", tt.Texts())
			}
		})
	}
}

func TestPendingCreationGuardsInteractions(t *testing.T) {
	for _, action := range []string{"Enter", "Tab", "New Folder", "draft"} {
		t.Run(action, func(t *testing.T) {
			st := loadedWork(t, pathpicker.Entry{Name: "child", IsDir: true})
			var req pathpicker.CreateRequest
			confirms := 0
			tt := newEnTester(t, func() {
				opts := pathpicker.Options{OnCreateDirectory: func(r pathpicker.CreateRequest) { req = r }, OnConfirm: func(pathpicker.ConfirmEvent) { confirms++ }}
				if action == "draft" {
					pathpicker.PathInput(ui.NewSignal("/work/"), st, pathpicker.InputOptions{Options: opts})
				} else {
					pathpicker.Browser(st, opts)
				}
			}, 780, 540)
			if action == "draft" {
				st.OpenDialog()
				tt.Frame()
			}
			if err := tt.Click("New Folder"); err != nil {
				t.Fatal(err)
			}
			tt.Type("archive")
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if req.RequestID == 0 {
				t.Fatal("missing request")
			}
			switch action {
			case "draft":
				p := centerOf(t, tt, ui.RoleListItem, "child")
				browserPress(tt, p, 1)
				browserPress(tt, p, 2)
			case "New Folder":
				tt.Click("New Folder")
			default:
				focusOmnibar(t, tt)
				tt.Key(0, ui.KeyDown)
				if action == "Enter" {
					tt.Key(0, ui.KeyEnter)
				} else {
					tt.Key(0, ui.KeyTab)
				}
			}
			if confirms != 0 || !st.ApplyCreateResult(pathpicker.CreateResult{RequestID: req.RequestID, CreatedPath: req.FullPath}) {
				t.Fatalf("confirmed %d or lost creation", confirms)
			}
		})
	}
}

func TestRefreshKeepsValidSelection(t *testing.T) {
	for _, action := range []string{"nil", "same", "removed"} {
		t.Run(action, func(t *testing.T) {
			entry := pathpicker.Entry{Name: "child", IsDir: true}
			st := loadedWork(t, entry)
			tt := newEnTester(t, func() { pathpicker.Browser(st, pathpicker.Options{}) }, 780, 540)
			browserPress(tt, centerOf(t, tt, ui.RoleListItem, "child"), 1)
			want := "/work/child"
			if action == "nil" {
				st.Refresh(nil)
			} else {
				var req pathpicker.LoadRequest
				st.Refresh(func(r pathpicker.LoadRequest) { req = r })
				tt.Frame()
				res := pathpicker.DirectoryResult{RequestID: req.RequestID, Entries: []pathpicker.Entry{entry}}
				if action == "removed" {
					res.Entries = nil
					want = "/work"
				}
				if !st.ApplyDirectoryResult(res) {
					t.Fatal("refresh rejected")
				}
			}
			tt.Frame()
			if st.SelectedPath() != want || tt.HasText("child") != (action != "removed") {
				t.Fatalf("selected %q texts %v", st.SelectedPath(), tt.Texts())
			}
		})
	}
}

func TestEmptyInputDoesNotValidateDefaultDirectory(t *testing.T) {
	st := pathpicker.NewState("/missing")
	defer st.Close()
	st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/missing", Status: pathpicker.LoadNotFound})
	invalid := ui.NewSignal(false)
	tt := newEnTester(t, func() { pathpicker.PathInput(ui.NewSignal(""), st, pathpicker.InputOptions{Invalid: invalid.Get}) }, 780, 540)
	for _, want := range []bool{false, true} {
		invalid.Set(want)
		tt.Frame()
		if ed, ok := tt.AccessByRole(ui.RoleComboBox, ""); !ok || ed.Invalid != want {
			t.Fatalf("invalid=%t want %t", ed.Invalid, want)
		}
	}
}

func TestAttachedDialogMeasuresPanelWidth(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "child", IsDir: true})
	tt := newEnTester(t, func() {
		pathpicker.PathInput(ui.NewSignal("/work/"), st, pathpicker.InputOptions{Options: pathpicker.Options{Favorites: placesOf(pathpicker.Place{Label: "place", Path: "/other"})}})
	}, 560, 590)
	st.OpenDialog()
	tt.Frame()
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleListItem, "child"); !ok || row.Bounds.W < 400 {
		t.Fatalf("row width %v", row.Bounds.W)
	}
}

func TestDialogOpenRequestWhileDisabled(t *testing.T) {
	st := loadedWork(t)
	disabled, open := ui.NewSignal(true), ui.NewSignal(false)
	tt := newEnTester(t, func() { pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{}).Disabled(disabled) }, 780, 540)
	open.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComboBox, ""); open.Peek() || ok {
		t.Fatal("disabled dialog retained an open request")
	}
	disabled.Set(false)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComboBox, ""); ok || open.Peek() {
		t.Fatal("dialog unexpectedly opened after enable")
	}
	open.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComboBox, ""); !ok {
		t.Fatal("fresh open request was rejected")
	}
}

func TestDisabledJumpDoesNotValidateAgainstChild(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "sub", IsDir: true})
	value := ui.NewSignal("/work/sub")
	var root ui.Element
	var loads int
	tt := newEnTester(t, func() {
		root = pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: pathpicker.Options{Mode: pathpicker.ModeFile, OnLoadDirectory: func(req pathpicker.LoadRequest) {
			loads++
			if req.Path != "/work/sub" {
				t.Errorf("unexpected load %q", req.Path)
				return
			}
			root.Disabled(true)
			if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: req.RequestID, Status: pathpicker.LoadNotFound}) {
				t.Error("child result rejected")
			}
		}}})
	}, 780, 540)
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	ed, ok := tt.AccessByRole(ui.RoleComboBox, "")
	if loads != 1 || !ok || !ed.Disabled || ed.Invalid || st.CurrentPath() != "/work" || ed.Value != value.Peek() {
		t.Fatalf("loads=%d directory=%q value=%q disabled=%t invalid=%t", loads, st.CurrentPath(), ed.Value, ed.Disabled, ed.Invalid)
	}
}

func TestMissingDirectoryCreationUpdatesOwner(t *testing.T) {
	for _, source := range []string{"missing", "parent"} {
		t.Run(source, func(t *testing.T) {
			st := pathpicker.NewState("/work/archive")
			defer st.Close()
			value := ui.NewSignal("/work/archive/")
			var req pathpicker.CreateRequest
			tt := newEnTester(t, func() {
				pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: pathpicker.Options{
					OnLoadDirectory: func(r pathpicker.LoadRequest) {
						status := pathpicker.LoadNotFound
						if r.Path == "/work" {
							status = pathpicker.LoadReady
						}
						st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: r.RequestID, Status: status})
					},
					OnCreateDirectory: func(r pathpicker.CreateRequest) { req = r },
				}})
			}, 780, 540)
			st.OpenDialog()
			tt.Frame()
			back, _ := tt.AccessByRole(ui.RoleButton, "Go to parent")
			create, _ := tt.AccessByRole(ui.RoleButton, `Create folder "archive"`)
			testkit.AssertButtonOrder(t, ui.LeftToRight, back.Bounds, create.Bounds)
			if source == "parent" {
				if err := tt.Click("Go to parent"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				if err := tt.Click("New Folder"); err != nil {
					t.Fatal(err)
				}
				tt.Type("archive")
				tt.Key(0, ui.KeyEnter)
			} else if err := tt.Click(`Create folder "archive"`); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if btn, ok := tt.AccessByRole(ui.RoleButton, "Go to parent"); source == "missing" && (!ok || !btn.Disabled) {
				t.Error("pending creation must disable parent action")
			}
			if req.RequestID == 0 || !st.ApplyCreateResult(pathpicker.CreateResult{RequestID: req.RequestID, CreatedPath: req.FullPath}) {
				t.Fatal("creation not delivered")
			}
			tt.Frame()
			st.CloseDialog()
			tt.Frame()
			if ed, ok := tt.AccessByRole(ui.RoleComboBox, ""); !ok || ed.Invalid || ed.Value != "/work/archive/" {
				t.Fatalf("owner value %q invalid=%t", ed.Value, ed.Invalid)
			}
		})
	}
}

func TestAbsoluteInputPreservesDirectorySnapshot(t *testing.T) {
	for _, method := range []string{"SetPath", "Navigate"} {
		t.Run(method, func(t *testing.T) {
			st := loadedWork(t, pathpicker.Entry{Name: "child", IsDir: true})
			value := ui.NewSignal("/work/")
			tt := newEnTester(t, func() { pathpicker.PathInput(value, st, pathpicker.InputOptions{}) }, 780, 540)
			if method == "SetPath" {
				st.SetPath("/other")
			} else {
				st.Navigate("/other", func(r pathpicker.LoadRequest) { t.Errorf("unneeded request %q", r.Path) })
			}
			tt.Frame()
			focusOmnibar(t, tt)
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleListItem, "child"); !ok || st.CurrentPath() != "/work" {
				t.Fatalf("lost listing of %q", st.CurrentPath())
			}
		})
	}
}
