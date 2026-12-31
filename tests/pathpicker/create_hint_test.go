package pathpicker_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestExplicitCreateFromPath(t *testing.T) {
	for _, tc := range []struct {
		surface, parent, path string
		mods                  ui.Modifiers
	}{
		{"browser", "~/workspaces", "~/workspaces/demo-a", 0},
		{"dialog", "C:\\work", "C:\\work\\demo-a", 0},
		{"browser", "~/workspaces", "~/workspaces/demo-a", ui.Shift},
		{"dialog", "C:\\work", "C:\\work\\demo-a", ui.Shift},
	} {
		name := tc.surface + "/Enter"
		if tc.mods == ui.Shift {
			name = tc.surface + "/Shift+Enter"
		}
		t.Run(name, func(t *testing.T) {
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
			create, ok := h.AccessByRole(ui.RoleButton, `Create folder "demo-a"`)
			if !ok {
				t.Fatal("missing named create action")
			}
			// The path field also has a Clear filter icon.
			var clear ui.Rect
			for _, node := range h.AccessAll() {
				if node.Role == ui.RoleButton && node.Name == "Clear filter" && node.Bounds.Y == create.Bounds.Y {
					clear = node.Bounds
				}
			}
			testkit.AssertButtonOrder(t, ui.LeftToRight, clear, create.Bounds)
			if ed, ok := h.AccessByRole(ui.RoleComboBox, ""); !ok || ed.Invalid {
				t.Error("valid folder marked invalid")
			}
			h.KeyPress(tc.mods, ui.KeyEnter)
			h.KeyRepeat(tc.mods, ui.KeyEnter)
			h.KeyRelease(tc.mods, ui.KeyEnter)
			if len(requests) != 0 {
				t.Fatal("held Enter created a folder")
			}
			checkStatus := func() {
				t.Helper()
				status, ok := h.AccessByRole(ui.RoleStatus, "")
				if !ok || status.Name != "You can create this folder "+tc.path {
					t.Errorf("unexpected status while editing: %q", status.Name)
				}
			}
			checkDraft := func() {
				t.Helper()
				ed, ok := h.AccessByRole(ui.RoleTextField, "New Folder")
				if !ok || !ed.Focused || ed.Value != "demo-a" || !open.Peek() {
					t.Fatalf("draft focused=%t value=%q open=%t", ed.Focused, ed.Value, open.Peek())
				}
			}
			checkDraft()
			checkStatus()
			h.Key(tc.mods, ui.KeyEnter)
			checkStatus()
			if len(requests) != 1 || requests[0].FullPath != tc.path {
				t.Fatalf("requests=%+v", requests)
			}
			st.ApplyCreateResult(pathpicker.CreateResult{RequestID: requests[0].RequestID, ErrorMessage: "Rejected"})
			h.Frame()
			checkDraft()
			if !h.HasText("Rejected") {
				t.Fatal("missing error")
			}
			checkStatus()
			h.Type("edited")
			if status, ok := h.AccessByRole(ui.RoleStatus, ""); !ok || status.Name != "You can create this folder "+tc.path[:len(tc.path)-len("demo-a")]+"edited" || !h.HasText(`Select "edited"`) {
				t.Errorf("stale creation preview %q: %v", status.Name, h.Texts())
			}
			h.Key(0, ui.KeyEscape)
			if !h.HasText("Press Enter to review") || !h.HasText(`Create folder "demo-a"`) || !h.HasText("Clear filter") || h.HasText("Rejected") {
				t.Fatalf("unexpected status after cancel: %v", h.Texts())
			}
			h.Key(0, ui.KeyEnter)
			checkDraft()
			if h.HasText("Rejected") {
				t.Fatal("reopened draft retained error")
			}
		})
	}
}

func TestNewFolderFilter(t *testing.T) {
	for _, tc := range []struct{ query, want string }{
		{"data", "data"}, {"資料", "資料"}, {"DATA-pipeline", ""}, {"report.txt", ""}, {"NUL", ""}, {"demo ", ""}, {"", ""},
		{" demo", ""}, {"demo\t", ""}, {"demo\u00a0", ""},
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
			if tc.want == "" && h.HasText("You can create this folder") {
				t.Errorf("unexpected hint for %q", tc.query)
			}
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
		{"disabled", "~/workspaces/demo", "Path does not exist", "", pathpicker.CreateExplicit},
		{"file mode", "~/workspaces/report.go", "Path does not exist", "", pathpicker.CreateExplicit},
		{"file match", "~/workspaces/READ", "README.md", "", pathpicker.CreateExplicit},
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
			if tc.name == "file mode" {
				o.Mode = pathpicker.ModeFile
			}
			o.ShowFilesInDirectoryMode = tc.name == "file match"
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
			if tc.title != "" && tc.policy != pathpicker.CreateAuto && h.HasText("You can create this folder") {
				t.Error("unexpected creation hint")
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
			if tc.name == "file mode" {
				if err := h.Click("New Folder"); err != nil {
					t.Fatal(err)
				}
				if ed, ok := h.AccessByRole(ui.RoleTextField, "New Folder"); !ok || ed.Value != "" {
					t.Fatalf("file filter became folder name %q", ed.Value)
				}
			}
		})
	}
}

func TestCompactCreateHint(t *testing.T) {
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	value := ui.NewSignal("~/workspaces/demo")
	readOnly, invalid := ui.NewSignal(false), ui.NewSignal(false)
	h := newEnTester(t, func() {
		pathpicker.PathInput(value, st, pathpicker.InputOptions{ReadOnly: readOnly.Get, Invalid: invalid.Get, Options: pathpicker.Options{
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
	for _, tc := range []struct{ ro, invalid bool }{{}, {false, true}, {true, false}} {
		readOnly.Set(tc.ro)
		invalid.Set(tc.invalid)
		h.Frame()
		h.Key(0, ui.KeyEnter)
		if ed, ok := h.AccessByRole(ui.RoleComboBox, ""); !ok || ed.Invalid != (tc.ro || tc.invalid) {
			t.Fatalf("options=%+v invalid=%t", tc, ed.Invalid)
		}
		if h.HasText("You can create this folder") == (tc.ro || tc.invalid) {
			t.Fatalf("options=%+v texts=%v", tc, h.Texts())
		}
	}
	// An unsubmitted draft would block a host-created folder from appearing.
	readOnly.Set(false)
	h.Frame()
	if !st.ApplyCreateResult(pathpicker.CreateResult{CreatedPath: value.Peek()}) {
		t.Fatal("host update rejected after Enter")
	}
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleListItem, "demo"); !ok {
		t.Fatalf("new folder missing: %v", h.Texts())
	}
}

func TestCreateHintWaitsForListing(t *testing.T) {
	fs := newFakeFS()
	fs.deferL = true
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	load := fs.load(st)
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: load, OnCreateDirectory: func(pathpicker.CreateRequest) { t.Fatal("unexpected creation") }})
	}, 840, 620)
	focusOmnibar(t, h)
	h.Key(0, ui.KeyEnd)
	h.Type("demo")
	for _, phase := range []string{"initial", "refresh", "hidden"} {
		switch phase {
		case "refresh":
			st.Refresh(load)
		case "hidden":
			h.Key(ui.Cmd, ui.KeyA)
			h.Type("~/workspaces/.demo")
		}
		h.Frame()
		h.Key(0, ui.KeyEnter)
		if b, ok := h.AccessByRole(ui.RoleButton, "New Folder"); !ok || !b.Disabled || h.HasText("You can create this folder") {
			t.Fatalf("%s allowed creation: %v", phase, h.Texts())
		}
		if _, ok := h.AccessByRole(ui.RoleTextField, "New Folder"); ok {
			t.Fatalf("%s opened a draft", phase)
		}
		req := fs.reqs[len(fs.reqs)-1]
		if (phase == "hidden" && !req.IncludeHidden) || !fs.deliver(st, req) {
			t.Fatalf("%s: %+v", phase, req)
		}
		h.Frame()
		if !h.HasText("You can create this folder") {
			t.Fatalf("%s did not restore hint", phase)
		}
	}
}

func TestAutoPrefilledDraftSelection(t *testing.T) {
	st := loadedWork(t)
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{CreatePolicy: pathpicker.CreateAuto, OnCreateDirectory: func(pathpicker.CreateRequest) {}})
	}, 840, 620)
	st.BeginCreateFolder("old")
	h.Frame()
	h.Type("new")
	if ed, ok := h.AccessByRole(ui.RoleTextField, "New Folder"); !ok || ed.Value != "new" {
		t.Fatalf("name=%q", ed.Value)
	}
}

func TestLongFolderAction(t *testing.T) {
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	open := ui.NewSignal(true)
	h := newEnTester(t, func() {
		pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{Options: pathpicker.Options{
			OnLoadDirectory: newFakeFS().load(st), OnCreateDirectory: func(pathpicker.CreateRequest) {},
		}})
	}, 840, 620)
	focusOmnibar(t, h)
	name := strings.Repeat("long-folder-name-", 10) + "002"
	h.Type(name)
	card, _ := h.AccessByRole(ui.RoleStatus, "")
	btn, ok := h.AccessByRole(ui.RoleButton, `Create folder "`+name+`"`)
	if !ok || btn.Bounds.X+btn.Bounds.W > card.Bounds.X+card.Bounds.W {
		t.Fatalf("create action %v outside card %v", btn.Bounds, card.Bounds)
	}
}

func TestLongFolderBreadcrumb(t *testing.T) {
	name := strings.Repeat("long-folder-name-", 5) + "002"
	path := "~/workspaces/" + name
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	fs := newFakeFS()
	fs.dirs[path] = nil
	open := ui.NewSignal(true)
	h := testkit.New(t, func() {
		pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{Options: pathpicker.Options{Width: 720, OnLoadDirectory: fs.load(st)}})
	}, testkit.WithSize(840, 620))
	h.Key(ui.Cmd, ui.KeyA)
	h.Type(path + "/")
	h.SettleFrames(3)
	crumb, ok := h.Find(name)
	count, found := h.Find("0")
	if !ok || !found || crumb.X+crumb.W > count.X {
		t.Fatalf("current folder %v runs into count %v", crumb, count)
	}
}

func TestInvalidFolderDraftHidesPreview(t *testing.T) {
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{
			OnLoadDirectory:   newFakeFS().load(st),
			OnCreateDirectory: func(pathpicker.CreateRequest) { t.Fatal("unexpected create") },
		})
	}, 840, 620)
	focusOmnibar(t, h)
	h.Type("demo-a")
	h.Key(0, ui.KeyEnter)
	for _, draft := range []string{"", "..", "../escape", "bad/name", "mila-ui"} {
		h.Key(ui.Cmd, ui.KeyA)
		if draft == "" {
			h.Key(0, ui.KeyBackspace)
		} else {
			h.Type(draft)
		}
		create, ok := h.AccessByRole(ui.RoleButton, "Create")
		_, alert := h.AccessByRole(ui.RoleAlert, "")
		if !alert || !ok || !create.Disabled || h.HasText("You can create this folder") || h.HasText("~/escape") || h.HasText(`Select "`+draft+`"`) {
			t.Errorf("invalid draft %q: %v", draft, h.Texts())
		}
	}
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("corrected")
	if create, ok := h.AccessByRole(ui.RoleButton, "Create"); !ok || create.Disabled || !h.HasText("You can create this folder") || !h.HasText("~/workspaces/corrected") || !h.HasText(`Select "corrected"`) {
		t.Fatalf("preview did not recover: %v", h.Texts())
	}
}
