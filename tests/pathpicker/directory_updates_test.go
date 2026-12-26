package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestCreateDraftTracksOpeningAndDirectoryStatus(t *testing.T) {
	for _, action := range []string{"replace", "reopen", "denied", "hidden"} {
		t.Run(action, func(t *testing.T) {
			st := loadedWork(t, pathpicker.Entry{Name: ".other", IsDir: true})
			var name string
			tt := newEnTester(t, func() {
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
				st.CancelCreateFolder()
				st.BeginCreateFolder("new")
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
	if _, ok := tt.AccessByRole(ui.RoleComboBox, ""); !open.Peek() || ok {
		t.Fatal("expected a deferred open request")
	}
	disabled.Set(false)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleComboBox, ""); !ok {
		t.Fatal("dialog did not open after enable")
	}
}
