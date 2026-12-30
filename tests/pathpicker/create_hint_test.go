package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestExplicitCreateFromPath(t *testing.T) {
	for _, tc := range []struct{ surface, parent, path string }{
		{"browser", "~/workspaces", "~/workspaces/demo-a"},
		{"dialog", "C:\\work", "C:\\work\\demo-a"},
	} {
		t.Run(tc.surface, func(t *testing.T) {
			fs := newFakeFS()
			fs.dirs[tc.parent] = nil
			st := pathpicker.NewState(tc.parent)
			defer st.Close()
			var requests []pathpicker.CreateRequest
			o := pathpicker.Options{
				OnLoadDirectory:   fs.load(st),
				OnCreateDirectory: func(r pathpicker.CreateRequest) { requests = append(requests, r) },
				OnConfirm:         func(pathpicker.ConfirmEvent) { t.Fatal("unexpected selection") },
			}
			open := ui.NewSignal(true)
			h := newEnTester(t, func() {
				if tc.surface == "dialog" {
					pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{Options: o})
				} else {
					pathpicker.Browser(st, o)
				}
			}, 840, 620)
			focusOmnibar(t, h)
			h.Key(ui.Cmd, ui.KeyA)
			h.Type(tc.path)
			if !h.HasText("You can create this folder") || !h.HasText("Press Enter to review the name, then Enter again to create the folder.") || h.HasText("Path does not exist") {
				t.Errorf("unexpected hint: %v", h.Texts())
			}
			if _, ok := h.AccessByRole(ui.RoleButton, `Create folder "demo-a"`); !ok {
				t.Fatal("missing named create action")
			}
			h.KeyPress(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
			checkDraft := func() {
				t.Helper()
				ed, ok := h.AccessByRole(ui.RoleTextField, "New Folder")
				if !ok || !ed.Focused || ed.Value != "demo-a" || !open.Peek() {
					t.Fatalf("draft focused=%t value=%q open=%t", ed.Focused, ed.Value, open.Peek())
				}
			}
			checkDraft()
			if len(requests) != 0 {
				t.Fatal("held Enter created a folder")
			}
			h.Key(0, ui.KeyEnter)
			if len(requests) != 1 || requests[0].FullPath != tc.path {
				t.Fatalf("requests=%+v", requests)
			}
			st.ApplyCreateResult(pathpicker.CreateResult{RequestID: requests[0].RequestID, ErrorMessage: "Rejected"})
			h.Frame()
			checkDraft()
			if !h.HasText("Rejected") {
				t.Fatal("missing error")
			}
		})
	}
}

func TestNewFolderFilter(t *testing.T) {
	for _, tc := range []struct{ query, want string }{
		{"data", "data"}, {"資料", "資料"}, {"DATA-pipeline", ""}, {"report.txt", ""}, {"NUL", ""}, {"demo ", ""}, {"", ""},
	} {
		t.Run(tc.query, func(t *testing.T) {
			const dir = "C:\\work"
			st := pathpicker.NewState(dir)
			defer st.Close()
			fs := newFakeFS()
			fs.dirs[dir] = []pathpicker.Entry{{Name: "data-pipeline", IsDir: true}, {Name: "report.txt"}}
			h := newEnTester(t, func() {
				pathpicker.Browser(st, pathpicker.Options{
					OnLoadDirectory:   fs.load(st),
					OnCreateDirectory: func(pathpicker.CreateRequest) { t.Fatal("unexpected create") },
				})
			}, 840, 620)
			focusOmnibar(t, h)
			h.Key(0, ui.KeyEnd)
			h.Type(tc.query)
			if err := h.Click("New Folder"); err != nil {
				t.Fatal(err)
			}
			ed, ok := h.AccessByRole(ui.RoleTextField, "New Folder")
			if !ok || !ed.Focused || ed.Value != tc.want {
				t.Fatalf("draft=%q want %q", ed.Value, tc.want)
			}
			h.Type("other")
			if ed, _ := h.AccessByRole(ui.RoleTextField, "New Folder"); ed.Value != "other" {
				t.Fatalf("replacement=%q", ed.Value)
			}
		})
	}
}

func TestCreateHintBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, path, title, confirm string
		policy                     pathpicker.CreatePolicy
	}{
		{"partial", "~/workspaces/back", "", "~/workspaces/backend-api", pathpicker.CreateExplicit},
		{"missing parent", "~/absent/demo", "Path does not exist", "", pathpicker.CreateExplicit},
		{"missing directory", "~/absent/", "Path does not exist", "", pathpicker.CreateExplicit},
		{"invalid", "C:\\work\\NUL", "Path does not exist", "", pathpicker.CreateExplicit},
		{"denied", "~/restricted/demo", "Permission denied", "", pathpicker.CreateExplicit},
		{"failed", "~/failure/demo", "Failed to load directory", "", pathpicker.CreateExplicit},
		{"no callback", "~/workspaces/demo", "Path does not exist", "", pathpicker.CreateExplicit},
		{"forbidden", "~/workspaces/demo", "Path does not exist", "", pathpicker.CreateForbidden},
		{"auto", "~/workspaces/demo", "You can create this folder", "~/workspaces/demo", pathpicker.CreateAuto},
		{"auto missing", "~/absent/", "You can create this folder", "~/absent", pathpicker.CreateAuto},
		{"disabled", "~/workspaces/demo", "", "", pathpicker.CreateExplicit},
		{"composition", "~/workspaces/demo", "", "", pathpicker.CreateExplicit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := newFakeFS()
			fs.errors["~/failure"] = pathpicker.LoadError
			fs.dirs["C:\\work"] = nil
			st := pathpicker.NewState("~/workspaces")
			defer st.Close()
			var confirmed pathpicker.ConfirmEvent
			o := pathpicker.Options{CreatePolicy: tc.policy, OnLoadDirectory: fs.load(st),
				OnCreateDirectory: func(pathpicker.CreateRequest) { t.Fatal("unexpected create") },
				OnConfirm:         func(e pathpicker.ConfirmEvent) { confirmed = e },
			}
			if tc.name == "no callback" {
				o.OnCreateDirectory = nil
			}
			disabled := ui.NewSignal(false)
			h := newEnTester(t, func() { pathpicker.Browser(st, o).Disabled(disabled) }, 840, 620)
			focusOmnibar(t, h)
			h.Key(ui.Cmd, ui.KeyA)
			h.Type(tc.path)
			if tc.name == "disabled" {
				disabled.Set(true)
				h.Frame()
			}
			if tc.name == "composition" {
				h.Compose("x", 1)
			}
			if tc.policy == pathpicker.CreateAuto && h.HasText("Path does not exist") {
				t.Error("automatic creation presented as missing")
			}
			if tc.title != "" && !h.HasText(tc.title) {
				t.Errorf("want %q in %v", tc.title, h.Texts())
			}
			if tc.name == "missing directory" && !h.HasText("Choose “Create folder” to make this directory, or select an existing one.") {
				t.Error("missing action hint")
			}
			if tc.name == "partial" && (h.HasText("You can create this folder") || !h.HasText("backend-api")) {
				t.Fatal(h.Texts())
			}
			h.Key(0, ui.KeyEnter)
			if _, ok := h.AccessByRole(ui.RoleTextField, "New Folder"); ok || confirmed.Path != tc.confirm || confirmed.WillCreate != (tc.policy == pathpicker.CreateAuto) {
				t.Fatalf("draft=%t confirmed=%+v", ok, confirmed)
			}
		})
	}
}

func TestCompactCreateHint(t *testing.T) {
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	value := ui.NewSignal("~/workspaces/demo")
	readOnly := ui.NewSignal(false)
	h := newEnTester(t, func() {
		pathpicker.PathInput(value, st, pathpicker.InputOptions{ReadOnly: readOnly.Get, Options: pathpicker.Options{
			OnLoadDirectory:   newFakeFS().load(st),
			OnCreateDirectory: func(pathpicker.CreateRequest) { t.Fatal("unexpected create") },
			OnConfirm:         func(pathpicker.ConfirmEvent) { t.Fatal("unexpected confirm") },
		}})
	}, 840, 620)
	focusOmnibar(t, h)
	if !h.HasText("You can create this folder") || h.HasText("Path does not exist") {
		t.Errorf("unexpected hint: %v", h.Texts())
	}
	if _, ok := h.AccessByRole(ui.RoleButton, `Create folder "demo"`); ok {
		t.Fatal("unexpected inline action")
	}
	for _, ro := range []bool{false, true} {
		readOnly.Set(ro)
		h.Frame()
		h.Key(0, ui.KeyEnter)
		if ro && h.HasText("You can create this folder") {
			t.Fatal("read-only input advertised creation")
		}
		if _, ok := h.AccessByRole(ui.RoleTextField, "New Folder"); ok {
			t.Fatal("unexpected draft")
		}
	}
}
