package filepanel_test

import (
	"math"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFilesPanelChangedFilterSavedExpandedResetsAcrossRoots(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()

	rootATree := []*filetree.FileNode{
		{
			ID: "dir-src", Name: "src", Path: "src", Directory: true, Loaded: true, Expanded: false,
			ContainsChanges: true,
			Children: []*filetree.FileNode{
				{ID: "a-go", Name: "a.go", Path: "src/a.go", Modified: true},
				{ID: "b-go", Name: "b.go", Path: "src/b.go"},
			},
		},
	}
	rootBTree := []*filetree.FileNode{
		{
			ID: "dir-src", Name: "src", Path: "src", Directory: true, Loaded: true, Expanded: true,
			ContainsChanges: true,
			Children: []*filetree.FileNode{
				{ID: "c-go", Name: "c.go", Path: "src/c.go", Modified: true},
				{ID: "d-go", Name: "d.go", Path: "src/d.go"},
			},
		},
	}

	data := filepanel.Data{
		RootPath: "/workspace/root-a",
		Tree:     rootATree,
		Document: &filepanel.Document{Path: "src/a.go", Revision: "r1", Content: "package a\n"},
	}
	opts := filepanel.Options{Width: 760}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	if tt.HasText("b.go") {
		t.Fatal("expected Root A src directory collapsed initially")
	}

	// The Changed filter must keep collapsed directories separate across roots.
	if err := tt.Click("Changed (1)"); err != nil {
		t.Fatalf("click Changed (1): %v", err)
	}
	tt.Frame()
	if !tt.HasText("a.go") {
		t.Fatal("expected changed file a.go visible under Changed filter")
	}

	// Switch workspace root to Root B where src defaults to Expanded: true.
	data.RootPath = "/workspace/root-b"
	data.Tree = rootBTree
	data.Document = &filepanel.Document{Path: "src/c.go", Revision: "r1", Content: "package b\n"}
	state.Refresh()
	tt.Frame()

	// Toggle back to All: Root B's src must stay expanded instead of inheriting Root A's collapsed state.
	if err := tt.Click("All"); err != nil {
		t.Fatalf("click All: %v", err)
	}
	tt.Frame()
	if !tt.HasText("d.go") || len(state.Tree.Nodes) == 0 || !state.Tree.Nodes[0].Expanded {
		t.Fatalf("Root B src should remain expanded after switching from Root A (has d.go=%v expanded=%v)",
			tt.HasText("d.go"), len(state.Tree.Nodes) > 0 && state.Tree.Nodes[0].Expanded)
	}
}

func TestFilesPanelClosedTreeSkipsSyncUntilOpened(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()

	data := filepanel.Data{
		RootPath: "/workspace/demo",
		Tree:     sampleFilesTree(),
		Document: &filepanel.Document{Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
	}
	opts := filepanel.Options{Width: 360}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 360, 520, "en")

	// In narrow mode with a document open, the tree drawer is closed so tree sync is deferred.
	if len(state.Tree.Nodes) != 0 {
		t.Fatalf("expected deferred tree sync while drawer is closed, got %d nodes", len(state.Tree.Nodes))
	}
	if err := tt.Click("Show or hide file tree"); err != nil {
		t.Fatalf("open tree drawer: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Changed (2)") || len(state.Tree.Nodes) == 0 {
		t.Fatalf("expected tree synced with Changed (2) once drawer opens (nodes=%d)", len(state.Tree.Nodes))
	}
}

func checkEditDescriptions(t *testing.T, tt *ui.Tester, undo, redo, save string) {
	t.Helper()
	hints := []string{"Ctrl+Z", "Ctrl+Shift+Z", "Ctrl+S"}
	if runtime.GOOS == "darwin" {
		hints = []string{"⌘Z", "⇧⌘Z", "⌘S"}
	}
	for i, name := range []string{undo, redo, save} {
		want := name + " (" + hints[i] + ")"
		if info, ok := tt.AccessByRole(ui.RoleButton, name); !ok || info.Description != want {
			t.Errorf("%q button found=%v description=%q, want %q", name, ok, info.Description, want)
		}
	}
}

func TestFilesPanelTopBarOpenInTabCompactSaveAndNarrowNoClip(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()
	doc := &filepanel.Document{
		Path:     "internal/very/deep/nested/directory/extremely_long_filename_for_narrow_header.go",
		Revision: "r1",
		Content:  "package demo\n",
	}
	data := filepanel.Data{Tree: sampleFilesTree(), Document: doc}
	var opened []string
	opts := filepanel.Options{
		Width:       760,
		OnOpenInTab: func(p string) { opened = append(opened, p) },
		OnSave:      func(req filepanel.SaveRequest, complete func(string, error)) {},
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	// Wide header renders pure-icon Open in Tab inside the leading identity cluster, left of Undo/Redo and Save.
	wideOpen, ok := tt.AccessByRole(ui.RoleButton, "Open in Tab")
	if !ok {
		t.Fatal("missing Open in Tab icon button in wide header")
	}
	wideTree, ok := tt.AccessByRole(ui.RoleButton, "Show or hide file tree")
	if !ok {
		t.Fatal("missing tree toggle button in wide docked tree header")
	}
	if wideOpen.Bounds.W > 30 || wideOpen.Bounds.H > 30 {
		t.Fatalf("expected compact pure-icon Open in Tab button (<=30 DIP), got %+v", wideOpen.Bounds)
	}
	if wideOpen.Bounds.X+wideOpen.Bounds.W > wideTree.Bounds.X+0.5 {
		t.Fatalf("expected Open in Tab left of tree toggle: open=%+v toggle=%+v", wideOpen.Bounds, wideTree.Bounds)
	}
	tt.ClickAt(ui.Point{X: wideOpen.Bounds.X + wideOpen.Bounds.W/2, Y: wideOpen.Bounds.Y + wideOpen.Bounds.H/2})
	tt.Frame()
	if len(opened) != 1 || opened[0] != doc.Path {
		t.Fatalf("OnOpenInTab = %v, want [%s]", opened, doc.Path)
	}

	// Dirty code file renders compact icon-only Save button right of the leading Open in Tab button.
	state.Code.Buffer.Set("package demo\n// edited\n")
	tt.Frame()
	saveBtn, ok := tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		t.Fatal("missing compact icon-only Save button for dirty code file")
	}
	if saveBtn.Bounds.W > 30 {
		t.Fatalf("expected compact icon-only Save button (<=30 DIP), got %.1f", saveBtn.Bounds.W)
	}
	checkEditDescriptions(t, tt, "Undo", "Redo", "Save")
	wideOpen, _ = tt.AccessByRole(ui.RoleButton, "Open in Tab")
	if wideOpen.Bounds.X+wideOpen.Bounds.W > saveBtn.Bounds.X+0.5 {
		t.Fatalf("expected leading Open in Tab left of trailing Save: open=%+v save=%+v", wideOpen.Bounds, saveBtn.Bounds)
	}

	// Narrow 280-DIP header keeps pure-icon Open in Tab, Save, FolderTree, and Options inside bounds without clipping.
	opts.Width = 280
	narrowTT := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 280, 520, "zh-Hans")
	zhOpen, ok := narrowTT.AccessByRole(ui.RoleButton, "标签页打开")
	if !ok || zhOpen.Bounds.W > 30 {
		t.Fatalf("missing compact zh-Hans 标签页打开 icon button at 280 DIP: ok=%v bounds=%+v", ok, zhOpen.Bounds)
	}
	zhOpts, ok := narrowTT.AccessByRole(ui.RoleMenuButton, "文件视图选项")
	if !ok {
		t.Fatal("missing zh-Hans options menu trigger at 280 DIP")
	}
	if zhOpts.Bounds.X+zhOpts.Bounds.W > 280.5 {
		t.Fatalf("right action bar clipped past 280 DIP: opts=%+v", zhOpts.Bounds)
	}
	zhTree, ok := narrowTT.AccessByRole(ui.RoleButton, "显示或隐藏文件树")
	if !ok || zhTree.Bounds.X+zhTree.Bounds.W > zhOpts.Bounds.X+0.5 {
		t.Fatalf("tree toggle misordered or clipped at 280 DIP: ok=%v tree=%+v opts=%+v", ok, zhTree.Bounds, zhOpts.Bounds)
	}
	zhSave, ok := narrowTT.AccessByRole(ui.RoleButton, "保存")
	if !ok || zhSave.Bounds.X < 0 || zhSave.Bounds.X+zhSave.Bounds.W > 280.5 {
		t.Fatalf("compact Save clipped at 280 DIP: ok=%v save=%+v", ok, zhSave.Bounds)
	}
	if zhOpen.Bounds.Y < 34-0.5 || zhSave.Bounds.Y < 34-0.5 {
		t.Fatalf("expected Open in Tab and Save on Row 2 (Y>=34): open=%+v save=%+v", zhOpen.Bounds, zhSave.Bounds)
	}
	if zhTree.Bounds.Y >= 34 || zhOpts.Bounds.Y >= 34 {
		t.Fatalf("expected tree toggle and options menu on Row 1 (Y<34): tree=%+v opts=%+v", zhTree.Bounds, zhOpts.Bounds)
	}
	// Default 340-DIP clean Markdown file uses pure-icon 标签页打开 and omits disabled Save until dirty.
	mdDoc := &filepanel.Document{Path: "README.md", Revision: "r1", Content: "# Hi\n"}
	mdData := filepanel.Data{Tree: sampleFilesTree(), Document: mdDoc}
	mdState := &filepanel.State{}
	defer mdState.Reset()
	mdOpts := filepanel.Options{Width: 340, OnOpenInTab: func(string) {}, OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {}}
	mdTT := newFilesTester(t, mdState, &mdData, &mdOpts, theme.AppearanceLight, 340, 520, "zh-Hans")
	mdOpen, ok := mdTT.AccessByRole(ui.RoleButton, "标签页打开")
	if !ok || mdOpen.Bounds.W > 30 {
		t.Fatalf("expected compact pure-icon 标签页打开 at 340 DIP for Markdown, got ok=%v w=%.1f", ok, mdOpen.Bounds.W)
	}
	if _, ok := mdTT.AccessByRole(ui.RoleButton, "保存"); ok {
		t.Fatal("expected clean Markdown Save button hidden via HideSaveWhenClean")
	}
	mdState.Markdown.Document().InsertText("edited ")
	mdTT.Frame()
	checkEditDescriptions(t, mdTT, "撤销", "重做", "保存")
	saveCount := 0
	for _, a := range mdTT.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == "保存" {
			saveCount++
		}
	}
	if saveCount != 1 {
		t.Fatalf("expected exactly 1 Save button when Markdown is dirty, got %d", saveCount)
	}
}

func TestFilesPanelHoverTrailingAndDoubleClickPreviewOnly(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()
	data := filepanel.Data{
		Tree:     sampleFilesTree(),
		Document: &filepanel.Document{Path: "README.md", Revision: "r1", Content: "# Hi\n"},
	}
	var selected []string
	var opened []string
	opts := filepanel.Options{
		Width:        760,
		OnSelectFile: func(p string) { selected = append(selected, p) },
		OnOpenInTab:  func(p string) { opened = append(opened, p) },
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 760, 520, "en")

	// Hovering a directory row must NOT show a row open-in-tab action.
	dirRow, ok := tt.AccessByRole(ui.RoleTreeItem, "docs · Contains changed files")
	if !ok {
		t.Fatal("missing docs directory row")
	}
	tt.MoveTo(ui.Point{X: dirRow.Bounds.X + 40, Y: dirRow.Bounds.Y + dirRow.Bounds.H/2})
	tt.Frame()
	if _, found := tt.Find("Open in Tab: docs"); found {
		t.Fatal("directory row unexpectedly exposed HoverTrailing open-in-tab button")
	}

	// Hovering a file row reveals "Open in Tab: notes.md"; clicking it calls OnOpenInTab without changing panel preview.
	fileRow, ok := tt.AccessByRole(ui.RoleTreeItem, "notes.md")
	if !ok {
		t.Fatal("missing notes.md file row")
	}
	tt.MoveTo(ui.Point{X: fileRow.Bounds.X + 40, Y: fileRow.Bounds.Y + fileRow.Bounds.H/2})
	tt.Frame()
	rowBtn, ok := tt.Find("Open in Tab: notes.md")
	if !ok {
		t.Fatal("hovering notes.md did not reveal HoverTrailing Open in Tab button")
	}
	bx, by := rowBtn.X+rowBtn.W/2, rowBtn.Y+rowBtn.H/2
	tt.MoveTo(ui.Point{X: bx, Y: by})
	tt.Frame()
	tt.Press(ui.Point{X: bx, Y: by}, 0)
	tt.Frame()
	tt.Release(ui.Point{X: bx, Y: by})
	tt.Frame()
	if len(opened) != 1 || opened[0] != "docs/notes.md" {
		t.Fatalf("OnOpenInTab = %v, want [docs/notes.md]", opened)
	}
	if len(selected) != 0 || state.SelectedPath != "README.md" {
		t.Fatalf("hover Open in Tab altered panel preview: selected=%v SelectedPath=%q", selected, state.SelectedPath)
	}

	// Double-clicking a file row triggers panel preview only, NEVER OnOpenInTab.
	fx, fy := fileRow.Bounds.X+40, fileRow.Bounds.Y+fileRow.Bounds.H/2
	tt.ClickCount(ui.Point{X: fx, Y: fy}, 1)
	tt.ClickCount(ui.Point{X: fx, Y: fy}, 2)
	tt.Frame()
	if len(opened) != 1 {
		t.Fatalf("double-click triggered OnOpenInTab unexpectedly: opened=%v", opened)
	}
	if len(selected) == 0 || selected[len(selected)-1] != "docs/notes.md" {
		t.Fatalf("double-click did not invoke OnSelectFile preview for docs/notes.md: selected=%v", selected)
	}
}

func TestFilesPanelRevealSeqHighlightAndHiddenDrawerNoStaleSweep(t *testing.T) {
	// 1. Wide docked tree: RevealSeq expands collapsed ancestor, preserves Query filter, sweeps, and settles.
	state := &filepanel.State{}
	defer state.Reset()
	doc := &filepanel.Document{Path: "README.md", Revision: "r1", Content: "# Hi\n"}
	data := filepanel.Data{Tree: sampleFilesTree(), Document: doc}
	opts := filepanel.Options{
		Width: 760,
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 760, 520, "en")
	if tt.HasText("main.go") {
		t.Fatal("expected src directory collapsed initially")
	}

	// Active search query filtering out main.go must NEVER be cleared by RevealActive.
	state.Tree.Query = "notes"
	data.Document = &filepanel.Document{Path: "src/main.go", Revision: "r1", Content: "package main\n"}
	state.Refresh()
	state.RevealActive(true)
	tt.Frame()
	if state.Tree.Query != "notes" {
		t.Fatalf("RevealActive cleared user search query: got %q", state.Tree.Query)
	}
	// Let the replacement editor report its first committed geometry.
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("filtered-out RevealActive scheduled animation frames")
	}

	// Clearing query and calling RevealActive expands collapsed src, sweeps main.go, and settles to zero idle frames.
	state.Tree.Query = ""
	state.Refresh()
	tt.Frame()
	state.RevealActive(true)
	tt.Frame()
	if !tt.HasText("main.go") {
		t.Fatal("RevealActive did not expand collapsed src ancestor for main.go")
	}
	if !tt.FrameRequested() && tt.Timers() == 0 {
		t.Fatal("expected pending frame for active Panel reveal sweep")
	}
	tt.Advance(600 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("Panel reveal sweep left pending idle frames after expiry")
	}

	// 2. Narrow closed drawer: calling RevealActive while closed neither opens drawer nor replays stale sweep on open.
	narrowState := &filepanel.State{}
	defer narrowState.Reset()
	narrowData := filepanel.Data{
		Tree:     sampleFilesTree(),
		Document: &filepanel.Document{Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
	}
	narrowOpts := filepanel.Options{
		Width: 360,
	}
	narrowTT := newFilesTester(t, narrowState, &narrowData, &narrowOpts, theme.AppearanceDark, 360, 520, "en")
	narrowTT.Advance(600 * time.Millisecond)
	narrowState.RevealActive(true)
	narrowState.Refresh()
	narrowTT.Frame()
	narrowTT.Frame()
	if _, ok := narrowTT.AccessByRole(ui.RoleTree, "File tree"); ok {
		t.Fatal("RevealActive must never force open a closed narrow overlay drawer")
	}
	if narrowTT.FrameRequested() {
		t.Fatal("closed drawer RevealActive scheduled animation frames")
	}
	if err := narrowTT.Click("Show or hide file tree"); err != nil {
		t.Fatalf("open narrow drawer: %v", err)
	}
	narrowTT.Frame()
	narrowTT.Frame()
	// Opening drawer focuses drawer search field (caret blink may schedule timer), so verify
	// the tree itself has no reveal sweep by checking non-caret frames after blurring search.
	toggleBtn, ok := narrowTT.AccessByRole(ui.RoleButton, "Show or hide file tree")
	if !ok {
		t.Fatal("missing narrow drawer toggle button")
	}
	narrowTT.ClickAt(ui.Point{X: max(float32(2), toggleBtn.Bounds.X/2), Y: max(float32(2), toggleBtn.Bounds.Y/2)})
	narrowTT.Frame()
	narrowTT.Advance(100 * time.Millisecond)
	if _, ok := narrowTT.AccessByRole(ui.RoleTree, "File tree"); !ok {
		t.Fatal("expected clicking top bar padding to keep narrow drawer open")
	}
	if narrowTT.FrameRequested() {
		t.Fatal("opening narrow drawer replayed a stale RevealActive sweep from while it was closed")
	}
}

func TestFilesPanelFullHeightSplitResizeAndPosition(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()
	prefs := &filepanel.Prefs{}
	data := filepanel.Data{
		Tree:     sampleFilesTree(),
		Document: &filepanel.Document{Path: "README.md", Revision: "r1", Content: "---\ntitle: Doc\n---\n\n# Hi\n"},
	}
	opts := filepanel.Options{
		Prefs:       prefs,
		Width:       760,
		OnOpenInTab: func(string) {},
		OnSave:      func(req filepanel.SaveRequest, complete func(string, error)) {},
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 760, 520, "en")

	// 2-row 34-DIP full-width header: Row 1 has Collapse all / Tree toggle / Options (Y=0..34),
	// Row 2 has leading Open in Tab + full path + YAML HoverCard + editor controls (Y=34..68),
	// and splitter runs the full height of the split body below Row 2 (Y=68, H=452).
	openBtn, ok := tt.AccessByRole(ui.RoleButton, "Open in Tab")
	if !ok {
		t.Fatal("missing Open in Tab button in Row 2 header")
	}
	collapseBtn, ok := tt.AccessByRole(ui.RoleButton, "Collapse all")
	if !ok {
		t.Fatal("missing Collapse all button in Row 1 header")
	}
	if collapseBtn.Bounds.Y >= 34 {
		t.Fatalf("expected Collapse all in Row 1 (Y<34), got %+v", collapseBtn.Bounds)
	}
	if openBtn.Bounds.Y < 34 || openBtn.Bounds.Y >= 68 {
		t.Fatalf("expected Open in Tab in Row 2 (34<=Y<68), got %+v", openBtn.Bounds)
	}
	if openBtn.Bounds.X > 16 {
		t.Fatalf("expected Open in Tab placed FIRST in Row 2 leading slot, got X=%.1f", openBtn.Bounds.X)
	}
	// Duplicate "Files" header row above docked tree is removed: tree search starts directly below Row 2 (Y=68).
	searchField, ok := tt.AccessByRole(ui.RoleTextField, "Search files")
	if !ok || searchField.Bounds.Y >= 80 {
		t.Fatalf("expected docked tree search input directly below Row 2 (Y<80, no duplicate Files header), got ok=%v bounds=%+v", ok, searchField.Bounds)
	}
	splitter, ok := tt.AccessByRole(ui.RoleSplitter, "File tree divider")
	if !ok {
		t.Fatal("missing File tree divider splitter")
	}
	if math.Abs(float64(splitter.Bounds.Y-68)) > 0.5 || math.Abs(float64(splitter.Bounds.H-452)) > 0.5 {
		t.Fatalf("expected body splitter Y=68 H=452 below 2x34 headers, got %+v", splitter.Bounds)
	}
	optsBtn, ok := tt.AccessByRole(ui.RoleMenuButton, "File view options")
	if !ok || math.Abs(float64(optsBtn.Bounds.X+optsBtn.Bounds.W-(760-theme.SpaceTight))) > 0.5 {
		t.Fatalf("expected options menu anchored to outer right edge (752), got ok=%v bounds=%+v", ok, optsBtn.Bounds)
	}

	// Verify Markdown Row 2 YAML frontmatter HoverCard trigger and floating format pill trigger work with HideToolbar.
	if _, ok := tt.AccessByRole(ui.RoleButton, "YAML frontmatter · 3 lines"); !ok {
		t.Fatal("missing YAML frontmatter {} HoverCard trigger in Row 2")
	}
	if err := tt.Click("Format"); err != nil {
		t.Fatalf("click Row 2 Format trigger: %v", err)
	}
	tt.Frame()
	if !state.Markdown.FormattingOpen() {
		t.Fatal("expected floating format pill open after clicking Row 2 Format button")
	}
	if _, ok := tt.AccessNamed("Bold"); !ok {
		t.Fatal("expected Bold control mounted inside floating format bar with HideToolbar=true")
	}
	if err := tt.Click("Close formatting controls"); err != nil {
		t.Fatalf("close floating format bar: %v", err)
	}
	tt.Frame()
	if state.Markdown.FormattingOpen() {
		t.Fatal("expected Close formatting controls to dismiss floating format bar")
	}

	// Drag splitter left by 60 DIP to widen right-docked tree from 220 -> 280.
	sx := splitter.Bounds.X + splitter.Bounds.W/2
	sy := splitter.Bounds.Y + 200
	tt.Press(ui.Point{X: sx, Y: sy}, 0)
	tt.MoveTo(ui.Point{X: sx - 60, Y: sy})
	tt.Frame()
	tt.Release(ui.Point{X: sx - 60, Y: sy})
	tt.Frame()
	if math.Abs(float64(prefs.TreeWidth-280)) > 2 {
		t.Fatalf("TreeWidth after drag = %.1f, want ~280", prefs.TreeWidth)
	}

	// Double-click splitter resets width to 220 DIP.
	splitter, _ = tt.AccessByRole(ui.RoleSplitter, "File tree divider")
	sx = splitter.Bounds.X + splitter.Bounds.W/2
	tt.ClickCount(ui.Point{X: sx, Y: sy}, 1)
	tt.ClickCount(ui.Point{X: sx, Y: sy}, 2)
	tt.Frame()
	if math.Abs(float64(prefs.TreeWidth-220)) > 0.5 {
		t.Fatalf("TreeWidth after double-click reset = %.1f, want 220", prefs.TreeWidth)
	}

	// Switching to TreeLeft places tree at X=0 while keeping full-width Row 1 options on right edge.
	prefs.TreePosition = filepanel.TreeLeft
	state.Refresh()
	tt.Frame()
	treeAcc, ok := tt.AccessByRole(ui.RoleTree, "File tree")
	if !ok {
		t.Fatal("missing File tree after switching to TreeLeft")
	}
	if treeAcc.Bounds.X > 1 {
		t.Fatalf("expected tree docked at left edge under TreeLeft, got %+v", treeAcc.Bounds)
	}
	optsBtn, ok = tt.AccessByRole(ui.RoleMenuButton, "File view options")
	if !ok || math.Abs(float64(optsBtn.Bounds.X+optsBtn.Bounds.W-(760-theme.SpaceTight))) > 0.5 {
		t.Fatalf("expected options menu anchored to outer right edge under TreeLeft, got ok=%v bounds=%+v", ok, optsBtn.Bounds)
	}
}

func TestFilesPanelOptionsMenuCodeUndoRedoAndSearchShortcut(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()
	prefs := &filepanel.Prefs{}
	data := filepanel.Data{
		Tree:     sampleFilesTree(),
		Document: &filepanel.Document{Path: "src/main.go", Revision: "r1", Content: "package main\n"},
	}
	opts := filepanel.Options{
		Prefs:  prefs,
		Width:  760,
		OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {},
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	// Default zero-value EditorPrefs initialize cleanly to SoftWrap/LineNumbers/IndentGuides enabled.
	if !state.Code.SoftWrap || state.Code.LineNumbers != editor.LineNumbersOn || state.Code.NoIndentGuides || state.Code.Whitespace != editor.WhitespaceSelection || state.Code.TabSize != 0 {
		t.Fatalf("unexpected default Code editor prefs: %+v", state.Code)
	}
	mdSrc := state.Markdown.SourceState()
	if !mdSrc.SoftWrap || mdSrc.LineNumbers != editor.LineNumbersOn || mdSrc.NoIndentGuides {
		t.Fatalf("unexpected default Markdown source prefs: %+v", mdSrc)
	}

	// Open options menu and toggle Auto save, Word wrap, Line numbers, Indent guides, Show whitespace, Tab size, Collapse all.
	openMenu := func() {
		if err := tt.Click("File view options"); err != nil {
			t.Fatalf("open options menu: %v", err)
		}
		tt.Frame()
	}
	clickMenu := func(label string) {
		if _, ok := tt.AccessByRole(ui.RoleMenu, "File view options"); !ok {
			openMenu()
		}
		if err := tt.Click(label); err != nil {
			t.Fatalf("click menu item %q: %v", label, err)
		}
		tt.Frame()
	}

	openMenu()
	clickMenu("Auto save")
	clickMenu("Word wrap")
	clickMenu("Line numbers")
	clickMenu("Indent guides")
	clickMenu("Show whitespace")
	if !prefs.AutoSave {
		t.Fatal("expected AutoSave enabled via options menu")
	}
	if state.Code.SoftWrap || state.Code.LineNumbers != editor.LineNumbersOff || !state.Code.NoIndentGuides || state.Code.Whitespace != editor.WhitespaceAll {
		t.Fatalf("Code editor prefs did not update from options menu: wrap=%v ln=%v noGuides=%v ws=%v",
			state.Code.SoftWrap, state.Code.LineNumbers, state.Code.NoIndentGuides, state.Code.Whitespace)
	}
	mdSrc = state.Markdown.SourceState()
	if mdSrc.SoftWrap || mdSrc.LineNumbers != editor.LineNumbersOff || !mdSrc.NoIndentGuides || mdSrc.Whitespace != editor.WhitespaceAll {
		t.Fatalf("Markdown source prefs did not sync from options menu: wrap=%v ln=%v noGuides=%v ws=%v",
			mdSrc.SoftWrap, mdSrc.LineNumbers, mdSrc.NoIndentGuides, mdSrc.Whitespace)
	}

	// Collapse all folders via menu collapses expanded docs directory.
	if !tt.HasText("guide.md") {
		t.Fatal("expected guide.md initially visible inside expanded docs directory")
	}
	clickMenu("Collapse all folders")
	if tt.HasText("guide.md") {
		t.Fatal("expected Collapse all folders to hide guide.md")
	}

	// Tab size submenu updates both Code and Markdown.SourceState().
	openMenu()
	if err := tt.Click("Tab size"); err != nil {
		t.Fatalf("open Tab size submenu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("2"); err != nil {
		t.Fatalf("select Tab size 2: %v", err)
	}
	tt.Frame()
	if prefs.Editor.TabSize != 2 || state.Code.TabSize != 2 || state.Markdown.SourceState().TabSize != 2 {
		t.Fatalf("expected TabSize=2 across prefs/Code/Markdown, got pref=%d code=%d md=%d",
			prefs.Editor.TabSize, state.Code.TabSize, state.Markdown.SourceState().TabSize)
	}

	// Paired Undo / Redo buttons in Code viewer header.
	state.Code.Buffer.Set("package main\nfunc f() {}\n")
	tt.Frame()
	if err := tt.Click("Undo"); err != nil {
		t.Fatalf("click Code Undo: %v", err)
	}
	tt.Frame()
	if got := state.Code.Buffer.String(); got != "package main\n" {
		t.Fatalf("after Code Undo got %q, want %q", got, "package main\n")
	}
	if err := tt.Click("Redo"); err != nil {
		t.Fatalf("click Code Redo: %v", err)
	}
	tt.Frame()
	if got := state.Code.Buffer.String(); !strings.Contains(got, "func f()") {
		t.Fatalf("after Code Redo got %q, want func f()", got)
	}

	// Ctrl+Shift+Y toggles docked tree closed; Ctrl+P reopens it and focuses Search files input.
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyY)
	tt.Frame()
	if !prefs.TreeClosed {
		t.Fatal("expected Ctrl+Shift+Y to close docked file tree")
	}
	tt.Key(ui.Ctrl, ui.KeyP)
	tt.Frame()
	tt.Frame()
	if prefs.TreeClosed {
		t.Fatal("expected Ctrl+P to reopen closed file tree")
	}
	searchAcc, ok := tt.AccessNamed("Search files")
	if !ok || !searchAcc.Focused {
		t.Fatalf("expected Ctrl+P to focus Search files input, got ok=%v focused=%v", ok, searchAcc.Focused)
	}
}

func TestFilesPanelDebouncedAutoSaveFlushAndCancel(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()
	prefs := &filepanel.Prefs{AutoSave: true}
	docA := &filepanel.Document{Path: "src/a.go", Revision: "r1", Content: "package a\n"}
	docB := &filepanel.Document{Path: "src/b.go", Revision: "r1", Content: "package b\n"}
	data := filepanel.Data{Tree: sampleFilesTree(), Document: docA}

	type saveEvent struct{ path, content string }
	var saves []saveEvent
	opts := filepanel.Options{
		Prefs: prefs,
		Width: 760,
		OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
			p, content := req.Path, req.Content
			saves = append(saves, saveEvent{p, content})
		},
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 760, 520, "en")

	// Edit a.go: should not save before 3 * theme.DurationSlow, then save once due.
	state.Code.Buffer.Set("package a\n// v1\n")
	tt.Frame()
	tt.Advance(2 * theme.DurationSlow)
	if len(saves) != 0 {
		t.Fatalf("auto-save fired too early: %+v", saves)
	}
	tt.Advance(theme.DurationSlow)
	if len(saves) != 1 || saves[0].path != "src/a.go" || !strings.Contains(saves[0].content, "// v1") {
		t.Fatalf("unexpected debounced auto-save events: %+v", saves)
	}
	state.Code.Buffer.MarkSaved()
	tt.Frame()

	// Edit a.go again and switch to b.go before debounce deadline -> flushes a.go first.
	state.Code.Buffer.Set("package a\n// v1\n// v2\n")
	tt.Frame()
	data.Document = docB
	state.Refresh()
	tt.Frame()
	if len(saves) != 2 || saves[1].path != "src/a.go" || !strings.Contains(saves[1].content, "// v2") {
		t.Fatalf("switching document did not flush pending auto-save: %+v", saves)
	}

	// Edit b.go and disable AutoSave before deadline -> cancels timer with zero extra saves.
	state.Code.Buffer.Set("package b\n// draft\n")
	tt.Frame()
	prefs.AutoSave = false
	state.Refresh()
	tt.Frame()
	tt.Advance(4 * theme.DurationSlow)
	if len(saves) != 2 {
		t.Fatalf("disabling AutoSave did not cancel pending save: %+v", saves)
	}
}

func TestFilesPanelWideNarrowWidePreservesUserTreePreference(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()
	prefs := &filepanel.Prefs{}
	data := filepanel.Data{
		Tree:     sampleFilesTree(),
		RootPath: "/workspace/atlas",
		Document: &filepanel.Document{Path: "README.md", Revision: "r1", Content: "# Title\n"},
	}
	opts := filepanel.Options{Prefs: prefs}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	// Toggle docked tree OFF then ON while wide.
	if err := tt.Click("Show or hide file tree"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !prefs.TreeClosed {
		t.Fatal("expected wide tree closed after toggle off")
	}
	if err := tt.Click("Show or hide file tree"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if prefs.TreeClosed {
		t.Fatal("expected wide tree open after toggle on")
	}

	// Drag wide (ON) -> narrow: hides tree temporarily without losing wide preference.
	tt.Resize(360, 520)
	tt.Frame()
	if prefs.TreeClosed {
		t.Fatal("narrow resize must not overwrite wide TreeClosed=false")
	}
	if _, ok := tt.AccessByRole(ui.RoleTree, "File tree"); ok {
		t.Fatal("expected tree temporarily hidden when resized narrow")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Collapse all"); ok {
		t.Fatal("Collapse all must be hidden when tree is closed")
	}

	// Drag narrow -> wide: restores docked tree ON automatically.
	tt.Resize(760, 520)
	tt.Frame()
	if prefs.TreeClosed {
		t.Fatal("expected wide docked tree restored to ON after narrow -> wide resize")
	}
	if _, ok := tt.AccessByRole(ui.RoleTree, "File tree"); !ok {
		t.Fatal("expected docked File tree mounted after returning wide")
	}

	// Toggle wide OFF -> drag narrow -> toggle narrow tree swap ON -> drag back wide: must stay OFF.
	if err := tt.Click("Show or hide file tree"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Resize(360, 520)
	tt.Frame()
	if err := tt.Click("Show or hide file tree"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTree, "File tree"); !ok {
		t.Fatal("expected narrow full-pane tree swap active")
	}
	if !prefs.TreeClosed {
		t.Fatal("narrow tree swap must not clear wide TreeClosed=true")
	}
	tt.Resize(760, 520)
	tt.Frame()
	if !prefs.TreeClosed {
		t.Fatal("expected wide docked tree to remain OFF (user preference preserved despite narrow swap)")
	}
	if _, ok := tt.AccessByRole(ui.RoleTree, "File tree"); ok {
		t.Fatal("docked File tree should remain hidden when wide preference is OFF")
	}
}

func TestFilesPanelNarrowFullPaneSwapHidesRow2(t *testing.T) {
	state := &filepanel.State{}
	defer state.Reset()
	data := filepanel.Data{
		Tree:      sampleFilesTree(),
		RootPath:  "/workspace/atlas",
		OpenFiles: []string{"README.md"},
		Document:  &filepanel.Document{Path: "README.md", Revision: "r1", Content: "# Title\n"},
	}
	var picked string
	opts := filepanel.Options{
		Width:        360,
		OnOpenInTab:  func(string) {},
		OnSelectFile: func(p string) { picked = p },
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 360, 520, "en")

	if _, ok := tt.AccessByRole(ui.RoleButton, "Open in Tab"); !ok {
		t.Fatal("expected Row 2 Open in Tab visible before toggling narrow tree")
	}
	if err := tt.Click("Show or hide file tree"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Open in Tab"); ok {
		t.Fatal("expected Row 2 hidden while browsing full-pane narrow tree")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Collapse all"); !ok {
		t.Fatal("expected Collapse all visible in Row 1 while narrow tree swap is open")
	}
	treeAcc, ok := tt.AccessByRole(ui.RoleTree, "File tree")
	if !ok {
		t.Fatal("expected full-width File tree mounted in narrow swap mode")
	}
	if treeAcc.Bounds.X != 0 || math.Abs(float64(treeAcc.Bounds.W-360)) > 1 {
		t.Fatalf("expected full-width inline tree (X=0, W=360), got %+v", treeAcc.Bounds)
	}
	if err := tt.Click("guide.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTree, "File tree"); picked != "docs/guide.md" || ok {
		t.Fatalf("expected guide.md selected and narrow tree swap closed, got picked=%q treeMounted=%v", picked, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Open in Tab"); !ok {
		t.Fatal("expected Row 2 restored after selecting file from narrow tree")
	}
}
