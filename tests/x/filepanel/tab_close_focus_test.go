package filepanel_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFilesPanelCloseActiveTabFocusesNewActiveTab(t *testing.T) {
	var state filepanel.State
	defer state.Reset()
	docs := map[string]*filepanel.Document{
		"README.md":          {Path: "README.md", Revision: "r1", Content: "# Read\n"},
		"docs/guide.md":      {Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
		"src/main.go":        {Path: "src/main.go", Revision: "r1", Content: "package main\n"},
		"assets/diagram.svg": {Path: "assets/diagram.svg", Revision: "r1", Content: testSampleSVG},
	}
	openFiles := []string{"README.md", "docs/guide.md", "src/main.go", "assets/diagram.svg"}
	active := "README.md"
	data := filepanel.Data{
		Tree:      sampleFilesTree(),
		RootPath:  "/workspace/atlas",
		OpenFiles: append([]string(nil), openFiles...),
		Document:  docs[active],
	}
	syncData := func() {
		data.OpenFiles = append([]string(nil), openFiles...)
		data.Document = docs[active]
		state.Refresh()
	}
	closeOne := func(p string) {
		idx := slices.Index(openFiles, p)
		if idx < 0 {
			return
		}
		openFiles = slices.Delete(openFiles, idx, idx+1)
		if active == p {
			switch {
			case len(openFiles) == 0:
				active = ""
			case idx < len(openFiles):
				active = openFiles[idx]
			default:
				active = openFiles[len(openFiles)-1]
			}
		}
		syncData()
	}
	opts := filepanel.Options{
		Width: 760,
		OnSelectFile: func(p string) {
			active = p
			syncData()
		},
		OnCloseFile: closeOne,
	}
	tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceDark, 760, 560, "en")

	// 1. Clicking X on the active leftmost tab activates its right neighbor and focuses that tab.
	clickNamed(t, tt, "Close: README.md")
	tt.Frame()
	if active != "docs/guide.md" {
		t.Fatalf("active = %q, want docs/guide.md", active)
	}
	if tab, ok := tt.AccessByRole(ui.RoleTab, "guide.md"); !ok || !tab.Focused {
		t.Fatalf("new active tab guide.md not focused after click close: ok=%v focused=%v", ok, tab.Focused)
	}

	// 2. Keyboard Enter on close button of active middle tab focuses right neighbor (main.go).
	closeGuide, ok := tt.AccessByRole(ui.RoleButton, "Close: guide.md")
	if !ok {
		t.Fatal("missing Close: guide.md")
	}
	if err := tt.Focus(closeGuide.Name); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if active != "src/main.go" {
		t.Fatalf("active = %q, want src/main.go", active)
	}
	if tab, ok := tt.AccessByRole(ui.RoleTab, "main.go"); !ok || !tab.Focused {
		t.Fatalf("new active tab main.go not focused after keyboard close: ok=%v focused=%v", ok, tab.Focused)
	}

	// 3. Cmd+W while focused inside the Code editor body focuses the right neighbor tab.
	clickEditorBody(t, tt, "src/main.go")
	tt.Frame()
	if !state.Code.Focused() {
		t.Fatal("expected code editor focused before Cmd+W")
	}
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	tt.Frame()
	if active != "assets/diagram.svg" {
		t.Fatalf("active = %q, want assets/diagram.svg", active)
	}
	if tab, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg"); !ok || !tab.Focused {
		t.Fatalf("right neighbor diagram.svg not focused after body Cmd+W: ok=%v focused=%v", ok, tab.Focused)
	}

	// 4. Middle-clicking the active tab while the Markdown editor body holds focus
	// activates the right neighbor and hands focus to that tab.
	openFiles = []string{"README.md", "src/main.go", "docs/guide.md"}
	active = "README.md"
	syncData()
	tt.Frame()
	clickEditorBody(t, tt, "README.md")
	tt.Frame()
	readmeTab, ok := tt.AccessByRole(ui.RoleTab, "README.md")
	if !ok {
		t.Fatal("missing active README.md tab")
	}
	tt.PressButton(readmeTab.Bounds.Center(), 2, 1)
	tt.ReleaseButton(readmeTab.Bounds.Center(), 2)
	tt.Frame()
	tt.Frame()
	if active != "src/main.go" {
		t.Fatalf("active = %q, want src/main.go after middle-closing active markdown tab", active)
	}
	if tab, ok := tt.AccessByRole(ui.RoleTab, "main.go"); !ok || !tab.Focused {
		t.Fatalf("main.go tab not focused after middle-closing focused markdown body: ok=%v focused=%v", ok, tab.Focused)
	}

	// 5. Middle-clicking the active tab while the Code editor body holds focus
	// also hands focus to the new active tab.
	clickEditorBody(t, tt, "src/main.go")
	tt.Frame()
	if !state.Code.Focused() {
		t.Fatal("expected code editor focused before active middle-click close")
	}
	mainTab, ok := tt.AccessByRole(ui.RoleTab, "main.go")
	if !ok {
		t.Fatal("missing active main.go tab")
	}
	tt.PressButton(mainTab.Bounds.Center(), 2, 1)
	tt.ReleaseButton(mainTab.Bounds.Center(), 2)
	tt.Frame()
	tt.Frame()
	if active != "docs/guide.md" {
		t.Fatalf("active = %q, want docs/guide.md after middle-closing active code tab", active)
	}
	if tab, ok := tt.AccessByRole(ui.RoleTab, "guide.md"); !ok || !tab.Focused {
		t.Fatalf("guide.md tab not focused after middle-closing focused code body: ok=%v focused=%v", ok, tab.Focused)
	}

	// 5b. Cmd+W while focused inside the Markdown editor body also focuses the new active tab.
	openFiles = []string{"README.md", "src/main.go"}
	active = "README.md"
	syncData()
	tt.Frame()
	clickEditorBody(t, tt, "README.md")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	tt.Frame()
	if active != "src/main.go" {
		t.Fatalf("active = %q, want src/main.go after markdown body Cmd+W", active)
	}
	if tab, ok := tt.AccessByRole(ui.RoleTab, "main.go"); !ok || !tab.Focused {
		t.Fatalf("main.go tab not focused after markdown body Cmd+W: ok=%v focused=%v", ok, tab.Focused)
	}

	// 6. Positive control: switching tabs programmatically without closing the active file
	// must not steal focus onto the newly active tab.
	openFiles = []string{"README.md", "src/main.go"}
	active = "src/main.go"
	syncData()
	tt.Frame()
	clickEditorBody(t, tt, "src/main.go")
	tt.Frame()
	active = "README.md"
	syncData()
	tt.Frame()
	tt.Frame()
	if tab, ok := tt.AccessByRole(ui.RoleTab, "README.md"); ok && tab.Focused {
		t.Fatal("programmatic tab switch stole focus onto README.md tab")
	}

	// 7. Positive control: middle-closing an inactive tab while editing active tab keeps editor focused.
	active = "src/main.go"
	syncData()
	tt.Frame()
	clickEditorBody(t, tt, "src/main.go")
	tt.Frame()
	readmeTab, ok = tt.AccessByRole(ui.RoleTab, "README.md")
	if !ok {
		t.Fatal("missing inactive README.md tab")
	}
	tt.PressButton(readmeTab.Bounds.Center(), 2, 1)
	tt.ReleaseButton(readmeTab.Bounds.Center(), 2)
	tt.Frame()
	tt.Frame()
	if active != "src/main.go" || !state.Code.Focused() {
		t.Fatalf("middle-closing inactive tab disrupted active editor: active=%q codeFocused=%v", active, state.Code.Focused())
	}

	// 8. Positive control: closing the last tab still focuses Search files.
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	tt.Frame()
	if active != "" {
		t.Fatalf("last tab did not close: active=%q", active)
	}
	if search, ok := tt.AccessByRole(ui.RoleTextField, "Search files"); !ok || !search.Focused {
		t.Fatalf("closing last tab did not focus Search files: ok=%v focused=%v", ok, search.Focused)
	}
}
