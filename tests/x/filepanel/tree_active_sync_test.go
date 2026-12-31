package filepanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFilesPanelRestoresActiveTreeSelectionAfterSearchClear(t *testing.T) {
	var state filepanel.State
	defer state.Reset()
	docs := map[string]*filepanel.Document{
		"README.md":     {Path: "README.md", Revision: "r1", Content: "# Read\n"},
		"docs/guide.md": {Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
		"docs/notes.md": {Path: "docs/notes.md", Revision: "r1", Content: "# Notes\n"},
	}
	data := filepanel.Data{
		Tree:      sampleFilesTree(),
		RootPath:  "/workspace/atlas",
		OpenFiles: []string{"README.md", "docs/guide.md"},
		Document:  docs["docs/guide.md"],
	}
	var selects []string
	opts := filepanel.Options{
		Width: 760,
		OnSelectFile: func(p string) {
			selects = append(selects, p)
			data.Document = docs[p]
			state.Refresh()
		},
	}
	tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceDark, 760, 560, "en")

	guideRow, ok := tt.AccessByRole(ui.RoleTreeItem, "guide.md · M · Unsaved changes")
	if !ok || !guideRow.Selected {
		t.Fatalf("expected guide.md selected initially, ok=%v selected=%v", ok, guideRow.Selected)
	}

	// 1. Search with no results, then press Escape: restores active guide.md selection,
	// keeps focus in search input, and does not trigger OnSelectFile.
	clickNamed(t, tt, "Search files")
	tt.Type("zzz")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()

	guideRow, ok = tt.AccessByRole(ui.RoleTreeItem, "guide.md · M · Unsaved changes")
	if !ok || !guideRow.Selected || state.Tree.Selected != "guide" {
		t.Fatalf("after clearing empty search, guide.md not selected: ok=%v selected=%v treeSelected=%q", ok, guideRow.Selected, state.Tree.Selected)
	}
	searchAcc, ok := tt.AccessByRole(ui.RoleTextField, "Search files")
	if !ok || !searchAcc.Focused {
		t.Fatalf("clearing search stole search input focus: ok=%v focused=%v", ok, searchAcc.Focused)
	}
	if len(selects) != 0 {
		t.Fatalf("clearing search unexpectedly fired OnSelectFile: %v", selects)
	}

	// 2. Search matching a different file, move cursor with Down without opening,
	// return to search and clear: active guide.md selection restores cleanly.
	tt.Type("README")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	clickNamed(t, tt, "Search files")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()

	guideRow, ok = tt.AccessByRole(ui.RoleTreeItem, "guide.md · M · Unsaved changes")
	if !ok || !guideRow.Selected || state.Tree.Selected != "guide" {
		t.Fatalf("after clearing non-empty search, guide.md not selected: ok=%v selected=%v treeSelected=%q", ok, guideRow.Selected, state.Tree.Selected)
	}
	if len(selects) != 0 {
		t.Fatalf("clearing search fired OnSelectFile: %v", selects)
	}

	// 3. Positive control: normal search -> Down -> Enter opens notes.md on first press.
	tt.Type("notes")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(selects) != 1 || selects[0] != "docs/notes.md" {
		t.Fatalf("search Down+Enter failed: selects=%v", selects)
	}
}

func TestFilesPanelNarrowTreeReopenClosesOnClickOrEnter(t *testing.T) {
	var state filepanel.State
	defer state.Reset()
	docs := map[string]*filepanel.Document{
		"README.md":     {Path: "README.md", Revision: "r1", Content: "# Read\n"},
		"docs/guide.md": {Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
	}
	data := filepanel.Data{
		Tree:      sampleFilesTree(),
		RootPath:  "/workspace/atlas",
		OpenFiles: []string{"README.md", "docs/guide.md"},
		Document:  docs["README.md"],
	}
	var selects []string
	opts := filepanel.Options{
		Width: 380,
		OnSelectFile: func(p string) {
			selects = append(selects, p)
			data.Document = docs[p]
			state.Refresh()
		},
	}
	tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceDark, 380, 560, "en")

	// Open narrow tree: search keeps focus and no open is triggered.
	clickNamed(t, tt, "Show or hide file tree")
	tt.Frame()

	readmeRow, ok := tt.AccessByRole(ui.RoleTreeItem, "README.md")
	if !ok {
		t.Fatal("missing README.md row in narrow tree")
	}
	searchAcc, ok := tt.AccessByRole(ui.RoleTextField, "Search files")
	if !ok || !searchAcc.Focused {
		t.Fatalf("narrow tree open did not focus Search files: ok=%v focused=%v", ok, searchAcc.Focused)
	}
	if len(selects) != 0 {
		t.Fatalf("narrow tree open unexpectedly fired OnSelectFile: %v", selects)
	}

	// Real single-click on the current file closes the narrow tree.
	tt.ClickAt(readmeRow.Bounds.Center())
	tt.Frame()
	if _, treeOpen := tt.AccessByRole(ui.RoleTree, "File tree"); treeOpen {
		t.Fatal("single-clicking current file did not close narrow tree")
	}

	// Reopen narrow tree, focus File tree, step to README.md via Down, and press Enter: closes narrow tree.
	clickNamed(t, tt, "Show or hide file tree")
	tt.Frame()
	if err := tt.Focus("File tree"); err != nil {
		t.Fatalf("focus narrow File tree: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if _, treeOpen := tt.AccessByRole(ui.RoleTree, "File tree"); treeOpen {
		t.Fatal("Enter on current file did not close narrow tree")
	}

	// Positive control: reopen narrow tree and single-click another file opens it and closes narrow tree.
	clickNamed(t, tt, "Show or hide file tree")
	tt.Frame()
	guideRow, ok := tt.AccessByRole(ui.RoleTreeItem, "guide.md · M · Unsaved changes")
	if !ok {
		t.Fatal("missing guide.md row in narrow tree")
	}
	tt.ClickAt(guideRow.Bounds.Center())
	tt.Frame()
	if _, treeOpen := tt.AccessByRole(ui.RoleTree, "File tree"); treeOpen || data.Document.Path != "docs/guide.md" {
		t.Fatalf("single-clicking guide.md failed: treeOpen=%v active=%q", treeOpen, data.Document.Path)
	}
}

func TestExpandActiveFolder(t *testing.T) {
	var state filepanel.State
	defer state.Reset()
	data := filepanel.Data{Tree: sampleFilesTree(), RootPath: "/workspace/atlas", OpenFiles: []string{"README.md", "docs/guide.md"}, Document: &filepanel.Document{Path: "README.md"}}
	opts := filepanel.Options{Width: 760}
	tt := newFilesTester(t, &state, &data, &opts, theme.AppearanceDark, 760, 560, "en")
	toggle := func() {
		row, ok := tt.AccessByRole(ui.RoleTreeItem, "docs · Contains changed files")
		if !ok {
			t.Fatal("missing docs row")
		}
		tt.ClickAt(ui.Point{X: row.Bounds.X + 15, Y: row.Bounds.Center().Y})
		tt.Frame()
	}
	toggle()
	data.Document = &filepanel.Document{Path: "docs/guide.md"}
	state.Refresh()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "guide.md · M · Unsaved changes"); ok {
		t.Fatal("folder should stay collapsed")
	}
	toggle()
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleTreeItem, "guide.md · M · Unsaved changes"); !ok || !row.Selected {
		t.Fatalf("active file visible=%t selected=%q", ok, state.Tree.Selected)
	}
}
