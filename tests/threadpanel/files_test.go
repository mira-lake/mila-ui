package threadpanel_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

const testSampleSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="80" viewBox="0 0 120 80" fill="none" stroke="currentColor" stroke-width="2"><rect x="10" y="10" width="100" height="60" rx="8"/></svg>`

func sampleFilesTree() []*filetree.FileNode {
	return []*filetree.FileNode{
		{ID: "readme", Name: "README.md", Path: "README.md"},
		{
			ID: "dir-docs", Name: "docs", Path: "docs", Directory: true, Loaded: true, Expanded: true,
			ContainsChanges: true,
			Children: []*filetree.FileNode{
				{ID: "guide", Name: "guide.md", Path: "docs/guide.md", Modified: true, Status: "M", StatusTone: filetree.FileTreeStatusWarning},
				{ID: "notes", Name: "notes.md", Path: "docs/notes.md"},
			},
		},
		{
			ID: "dir-src", Name: "src", Path: "src", Directory: true, Loaded: true, Expanded: false,
			ContainsChanges: true,
			Children: []*filetree.FileNode{
				{ID: "main-go", Name: "main.go", Path: "src/main.go", Modified: true, Status: "M", StatusTone: filetree.FileTreeStatusWarning},
			},
		},
		{
			ID: "dir-assets", Name: "assets", Path: "assets", Directory: true, Loaded: true, Expanded: true,
			Children: []*filetree.FileNode{
				{ID: "diagram", Name: "diagram.svg", Path: "assets/diagram.svg"},
				{ID: "blob", Name: "snapshot.bin", Path: "assets/snapshot.bin", ReadOnly: true},
			},
		},
	}
}

func newFilesTester(state *threadpanel.FilesState, data *threadpanel.FilesData, opts *threadpanel.FilesOptions, mode theme.AppearanceMode, w, h int, locale string) *ui.Tester {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		ui.Column(c).Fill().Children(func() {
			threadpanel.FilesPanel(c.Key("files-panel"), state, *data, *opts)
		})
	}, w, h)
	tt.SetLocale(locale)
	tt.Frame()
	tt.Frame()
	return tt
}

func TestResolveFileKind(t *testing.T) {
	cases := []struct {
		path string
		in   threadpanel.FileKind
		want threadpanel.FileKind
	}{
		{"README.md", threadpanel.FileKindAuto, threadpanel.FileKindMarkdown},
		{"docs/SPEC.MARKDOWN", threadpanel.FileKindAuto, threadpanel.FileKindMarkdown},
		{"notes/page.mdx", threadpanel.FileKindAuto, threadpanel.FileKindMarkdown},
		{"img/photo.png", threadpanel.FileKindAuto, threadpanel.FileKindImage},
		{"img/a.jpg", threadpanel.FileKindAuto, threadpanel.FileKindImage},
		{"img/b.jpeg", threadpanel.FileKindAuto, threadpanel.FileKindImage},
		{"img/c.gif", threadpanel.FileKindAuto, threadpanel.FileKindImage},
		{"img/d.webp", threadpanel.FileKindAuto, threadpanel.FileKindImage},
		{"assets/diagram.svg", threadpanel.FileKindAuto, threadpanel.FileKindImage},
		{"preview/index.html", threadpanel.FileKindAuto, threadpanel.FileKindHTML},
		{"preview/legacy.HTM", threadpanel.FileKindAuto, threadpanel.FileKindHTML},
		{"internal/review/view.go", threadpanel.FileKindAuto, threadpanel.FileKindCode},
		{"Makefile", threadpanel.FileKindAuto, threadpanel.FileKindCode},
		{"README.md", threadpanel.FileKindCode, threadpanel.FileKindCode},
		{"data.dat", threadpanel.FileKindBinary, threadpanel.FileKindBinary},
	}
	for _, tc := range cases {
		if got := threadpanel.ResolveFileKind(tc.path, tc.in); got != tc.want {
			t.Errorf("ResolveFileKind(%q, %v) = %v, want %v", tc.path, tc.in, got, tc.want)
		}
	}
}

func TestFilesPanelNilStatePanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on nil FilesState")
		}
	}()
	tt := ui.NewTester(func(c *ui.Context) {
		threadpanel.FilesPanel(c, nil, threadpanel.FilesData{}, threadpanel.FilesOptions{})
	}, 600, 400)
	tt.Frame()
}

func TestFilesPanelMarkdownEditSaveAndNoDuplicateToggle(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()
	doc := &threadpanel.FileDocument{
		Path:     "docs/guide.md",
		Revision: "r1",
		Content:  "# Guide\n\nInitial line.\n",
	}
	data := threadpanel.FilesData{Tree: sampleFilesTree(), Document: doc}
	var savedPath, savedContent string
	opts := threadpanel.FilesOptions{
		Width: 760,
		OnSave: func(p, content string) {
			savedPath = p
			savedContent = content
			doc.Content = content
			doc.Revision = "r2"
		},
	}

	tt := newFilesTester(state, &data, &opts, theme.AppearanceLight, 760, 520, "en")

	// Markdown documents rely on ui/markdowneditor's native Rich | Source switch: no duplicate header toggle.
	if _, ok := tt.AccessByRole(ui.RoleButton, "View source"); ok {
		t.Fatal("unexpected duplicate View source toggle on Markdown file")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Preview"); ok {
		t.Fatal("unexpected duplicate Preview toggle on Markdown file")
	}

	// Mutate underlying rich document and repaint without changing (Path, Revision): edits must survive!
	richDoc := state.Markdown.Document()
	richDoc.SetSelection(0, 0)
	richDoc.InsertText("Added note. ")
	tt.Frame()
	if !state.Markdown.Dirty() {
		t.Fatal("expected Markdown state to report Dirty after edit")
	}
	if !strings.Contains(state.Markdown.Markdown(), "Added note.") {
		t.Fatalf("repaint clobbered unsaved Markdown edit: %q", state.Markdown.Markdown())
	}
	if _, ok := tt.Find("Unsaved changes"); !ok {
		if _, accOK := tt.Access("Unsaved changes"); !accOK {
			t.Fatal("expected unsaved indicator for dirty Markdown file")
		}
	}

	// Save via MarkdownEditor toolbar button.
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("click Save: %v", err)
	}
	tt.Frame()
	if savedPath != "docs/guide.md" || !strings.Contains(savedContent, "Added note.") {
		t.Fatalf("OnSave = (%q, %q), expected docs/guide.md with Added note.", savedPath, savedContent)
	}
	if state.Markdown.Dirty() {
		t.Fatal("expected Markdown state clean after revision bump on save")
	}
}

func TestFilesPanelCodeEditSaveAndRevisionSync(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()
	doc := &threadpanel.FileDocument{
		Path:     "src/main.go",
		Revision: "r1",
		Content:  "package main\n\nfunc main() {}\n",
	}
	data := threadpanel.FilesData{Tree: sampleFilesTree(), Document: doc}
	var changedCount int
	var savedPath, savedContent string
	opts := threadpanel.FilesOptions{
		Width: 760,
		OnChange: func(p, content string) {
			if p == "src/main.go" && strings.Contains(content, "hello") {
				changedCount++
			}
		},
		OnSave: func(p, content string) {
			savedPath = p
			savedContent = content
			doc.Content = content
			doc.Revision = "r2"
		},
	}

	tt := newFilesTester(state, &data, &opts, theme.AppearanceLight, 760, 520, "en")

	if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); ok {
		t.Fatal("Save button should stay hidden when code buffer is unmodified")
	}
	if state.Code.Buffer == nil {
		t.Fatal("expected code editor buffer to be initialized")
	}

	// Edit buffer via real user input and repaint without changing (Path, Revision).
	state.Code.Buffer.Set(state.Code.Buffer.String() + "// hello\n")
	tt.Frame()
	if !strings.Contains(state.Code.Buffer.String(), "// hello") {
		t.Fatalf("repaint clobbered unsaved code edit: %q", state.Code.Buffer.String())
	}
	if changedCount == 0 {
		t.Fatal("expected OnChange callback after code buffer edit")
	}

	// Compact header Save button should now be visible and trigger OnSave.
	saveBtn, ok := tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		t.Fatal("expected compact header Save button when code buffer is modified")
	}
	tt.ClickAt(saveBtn.Bounds.X+saveBtn.Bounds.W/2, saveBtn.Bounds.Y+saveBtn.Bounds.H/2)
	tt.Frame()
	if savedPath != "src/main.go" || !strings.Contains(savedContent, "// hello") {
		t.Fatalf("OnSave = (%q, %q)", savedPath, savedContent)
	}
	if state.Code.Buffer.Modified() {
		t.Fatal("expected clean code buffer after revision reload")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); ok {
		t.Fatal("Save button should hide after save completes")
	}
}

func TestFilesPanelImageSVGPreviewSourceToggle(t *testing.T) {
	svgImg, err := ui.ParseSVG([]byte(testSampleSVG))
	if err != nil {
		t.Fatalf("parse SVG: %v", err)
	}
	state := &threadpanel.FilesState{}
	defer state.Close()
	doc := &threadpanel.FileDocument{
		Path:          "assets/diagram.svg",
		Revision:      "r1",
		Content:       testSampleSVG,
		Image:         svgImg,
		ImageCaption:  "Architecture flow",
		ImageMetadata: "120 × 80 · SVG",
		SizeLabel:     "0.3 KB",
	}
	data := threadpanel.FilesData{Tree: sampleFilesTree(), Document: doc}
	opts := threadpanel.FilesOptions{Width: 760}

	tt := newFilesTester(state, &data, &opts, theme.AppearanceLight, 760, 520, "en")

	if !state.PreviewMode {
		t.Fatal("expected PreviewMode to default true for SVG image file")
	}
	if !tt.HasText("Architecture flow") || !tt.HasText("120 × 80 · SVG · 0.3 KB") {
		t.Fatalf("missing image caption/metadata in preview mode: %v", tt.Texts())
	}

	// Toggle to source view.
	if err := tt.Click("View source"); err != nil {
		t.Fatalf("click View source: %v", err)
	}
	tt.Frame()
	if state.PreviewMode {
		t.Fatal("expected PreviewMode false after clicking View source")
	}
	if state.Code.Buffer == nil || !strings.Contains(state.Code.Buffer.String(), "<svg") {
		t.Fatal("expected SVG XML loaded into CodeEditor buffer")
	}

	// Toggle back to preview.
	if err := tt.Click("Preview"); err != nil {
		t.Fatalf("click Preview: %v", err)
	}
	tt.Frame()
	if !state.PreviewMode || !tt.HasText("Architecture flow") {
		t.Fatal("expected return to image preview stage")
	}
}

func TestFilesPanelHTMLPreviewSlotAndFallbackToggle(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()
	doc := &threadpanel.FileDocument{
		Path:     "preview/report.html",
		Revision: "r1",
		Content:  "<h1>Hello</h1>\n",
		RenderPreview: func(c *ui.Context) {
			ui.Text(c, "Custom HTML Stage")
		},
	}
	data := threadpanel.FilesData{Tree: sampleFilesTree(), Document: doc}
	opts := threadpanel.FilesOptions{Width: 760}

	tt := newFilesTester(state, &data, &opts, theme.AppearanceLight, 760, 520, "en")
	if !state.PreviewMode || !tt.HasText("Custom HTML Stage") {
		t.Fatal("expected host HTML preview slot on initial open")
	}

	if err := tt.Click("View source"); err != nil {
		t.Fatalf("click View source: %v", err)
	}
	tt.Frame()
	if state.PreviewMode || tt.HasText("Custom HTML Stage") {
		t.Fatal("expected HTML source view after toggling")
	}
	if state.Code.Buffer == nil || !strings.Contains(state.Code.Buffer.String(), "<h1>Hello</h1>") {
		t.Fatal("expected HTML markup in CodeEditor")
	}

	// Switch to an HTML doc without RenderPreview: fallback card provides 1-click View source.
	data.Document = &threadpanel.FileDocument{
		Path:     "preview/raw.html",
		Revision: "r1",
		Content:  "<p>Raw page</p>\n",
	}
	tt.Frame()
	if !state.PreviewMode {
		t.Fatal("opening a new HTML path should reset PreviewMode to true")
	}
	if !tt.HasText("HTML preview unavailable") {
		t.Fatalf("expected fallback HTML notice card, got texts=%v", tt.Texts())
	}
	// Click the fallback notice View source button (role button inside notice card).
	if err := tt.Click("View source"); err != nil {
		t.Fatalf("click fallback View source: %v", err)
	}
	tt.Frame()
	if state.PreviewMode {
		t.Fatal("expected fallback View source action to open source mode")
	}
}

func TestFilesPanelGuardrailsOpenInTabAndChangesHook(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()
	data := threadpanel.FilesData{
		Tree: sampleFilesTree(),
		Document: &threadpanel.FileDocument{
			Path:      "assets/snapshot.bin",
			Revision:  "r1",
			Binary:    true,
			SizeLabel: "2.4 MB",
		},
	}
	var opened []string
	opts := threadpanel.FilesOptions{
		Width:       760,
		OnOpenInTab: func(p string) { opened = append(opened, p) },
	}
	tt := newFilesTester(state, &data, &opts, theme.AppearanceLight, 760, 520, "en")

	if !tt.HasText("Binary file") || !tt.HasText("snapshot.bin · 2.4 MB") {
		t.Fatalf("expected binary guardrail card, got texts=%v", tt.Texts())
	}
	if err := tt.Click("Open in main tab"); err != nil {
		t.Fatalf("click Open in main tab: %v", err)
	}
	tt.Frame()
	if len(opened) != 1 || opened[0] != "assets/snapshot.bin" {
		t.Fatalf("OnOpenInTab = %v, want [assets/snapshot.bin]", opened)
	}

	// TooLarge guardrail.
	data.Document = &threadpanel.FileDocument{Path: "logs/huge.log", TooLarge: true, SizeLabel: "18 MB"}
	tt.Frame()
	if !tt.HasText("File too large for inline view") {
		t.Fatal("expected TooLarge guardrail")
	}

	// Error state.
	data.Document = &threadpanel.FileDocument{Path: "secret.txt", Error: "permission denied"}
	tt.Frame()
	if !tt.HasText("Unable to open file") || !tt.HasText("permission denied") {
		t.Fatal("expected inline error state")
	}

	// Loading state.
	data.Document = &threadpanel.FileDocument{Path: "remote.go", Loading: true}
	tt.Frame()
	if !tt.HasText("Loading file…") {
		t.Fatal("expected inline loading state")
	}

	// Empty state in wide mode vs inline tree in narrow mode.
	data.Document = nil
	tt.Frame()
	if !tt.HasText("No file selected") {
		t.Fatal("expected calm centered empty state when Document is nil in wide mode")
	}

	narrowState := &threadpanel.FilesState{}
	defer narrowState.Close()
	narrowOpts := threadpanel.FilesOptions{Width: 360}
	narrowTT := newFilesTester(narrowState, &data, &narrowOpts, theme.AppearanceLight, 360, 520, "en")
	if _, ok := narrowTT.AccessByRole(ui.RoleTree, "File tree"); !ok {
		t.Fatal("expected narrow mode with nil Document to show inline file tree for 1-click selection")
	}

	// Verify ChangesPanel OnOpenFileInTab hook invokes sticky file header [↗].
	var promotedDiff string
	cs := &threadpanel.ChangesState{}
	cData := threadpanel.ChangesData{
		Scope: threadpanel.ChangeScopeUncommitted,
		Files: []threadpanel.ChangeFile{
			{Path: "src/main.go", Revision: "r1", Added: 2, Deleted: 1, OldText: "a\n", NewText: "b\nc\n"},
		},
	}
	cTT := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			threadpanel.ChangesPanel(c.Key("changes"), cs, cData, threadpanel.ChangesOptions{
				Width:           760,
				OnOpenFileInTab: func(p string) { promotedDiff = p },
			})
		})
	}, 760, 480)
	cTT.SetLocale("en")
	cTT.Frame()
	if err := cTT.Click("Open in main tab: src/main.go"); err != nil {
		t.Fatalf("click ChangesPanel OnOpenFileInTab button: %v", err)
	}
	cTT.Frame()
	if promotedDiff != "src/main.go" {
		t.Fatalf("ChangesPanel OnOpenFileInTab = %q, want src/main.go", promotedDiff)
	}
}

func TestFilesPanelTreeFilterNonMutating(t *testing.T) {
	origTree := sampleFilesTree()
	origRootLen := len(origTree)
	origDocsChildren := len(origTree[1].Children)
	origSrcExpanded := origTree[2].Expanded // false initially

	state := &threadpanel.FilesState{}
	defer state.Close()
	data := threadpanel.FilesData{
		Tree:     origTree,
		Document: &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Hi\n"},
	}
	var selected string
	opts := threadpanel.FilesOptions{
		Width:        760,
		OnSelectFile: func(p string) { selected = p },
	}
	tt := newFilesTester(state, &data, &opts, theme.AppearanceLight, 760, 520, "en")

	if !tt.HasText("Changed (2)") {
		t.Fatalf("expected auto-counted Changed (2) filter option, texts=%v", tt.Texts())
	}
	if err := tt.Click("Changed (2)"); err != nil {
		t.Fatalf("click Changed (2): %v", err)
	}
	tt.Frame()
	if !state.FilterChangedOnly {
		t.Fatal("expected FilterChangedOnly true after selecting Changed segment")
	}
	if !tt.HasText("guide.md") || !tt.HasText("main.go") {
		t.Fatalf("changed files missing after filtering: %v", tt.Texts())
	}
	if tt.HasText("notes.md") || tt.HasText("diagram.svg") {
		t.Fatalf("unmodified files should be hidden when FilterChangedOnly is true: %v", tt.Texts())
	}

	// Verify caller's original tree slice and nodes were NEVER mutated!
	if len(origTree) != origRootLen {
		t.Fatalf("caller root slice mutated: %d -> %d", origRootLen, len(origTree))
	}
	if len(origTree[1].Children) != origDocsChildren {
		t.Fatalf("caller docs children mutated: %d -> %d", origDocsChildren, len(origTree[1].Children))
	}
	if origTree[2].Expanded != origSrcExpanded {
		t.Fatalf("caller src.Expanded mutated: %v -> %v", origSrcExpanded, origTree[2].Expanded)
	}

	// Selecting a file in the filtered tree calls OnSelectFile.
	if err := tt.Click("main.go"); err != nil {
		t.Fatalf("click main.go: %v", err)
	}
	tt.Frame()
	if selected != "src/main.go" {
		t.Fatalf("OnSelectFile = %q, want src/main.go", selected)
	}

	// Switching back to All restores unmodified entries.
	if err := tt.Click("All"); err != nil {
		t.Fatalf("click All: %v", err)
	}
	tt.Frame()
	if state.FilterChangedOnly || !tt.HasText("notes.md") {
		t.Fatal("expected unmodified entries restored under All filter")
	}
}

func TestFilesPanelWideDockedAndNarrowDrawerEscapeFocus(t *testing.T) {
	// Wide docked toggle.
	wideState := &threadpanel.FilesState{}
	defer wideState.Close()
	data := threadpanel.FilesData{
		Tree:     sampleFilesTree(),
		Document: &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Title\n"},
	}
	wideOpts := threadpanel.FilesOptions{Width: 760}
	wideTT := newFilesTester(wideState, &data, &wideOpts, theme.AppearanceLight, 760, 520, "en")

	if wideState.TreeOpen == nil || !*wideState.TreeOpen {
		t.Fatal("expected wide mode TreeOpen lazily initialized to true")
	}
	treeAcc, ok := wideTT.AccessByRole(ui.RoleTree, "File tree")
	if !ok {
		t.Fatal("expected docked file tree visible in wide mode")
	}
	if treeAcc.Bounds.W < 216 || treeAcc.Bounds.W > 222 {
		t.Fatalf("docked tree width = %.1f, want ~220", treeAcc.Bounds.W)
	}
	if err := wideTT.Click("Show or hide file tree"); err != nil {
		t.Fatalf("toggle docked tree off: %v", err)
	}
	wideTT.Frame()
	if _, ok := wideTT.AccessByRole(ui.RoleTree, "File tree"); ok {
		t.Fatal("docked tree should hide after toggling off")
	}

	// Narrow overlay drawer + Escape restores focus to toggle button.
	narrowState := &threadpanel.FilesState{}
	defer narrowState.Close()
	var picked string
	narrowOpts := threadpanel.FilesOptions{
		Width:        360,
		OnSelectFile: func(p string) { picked = p },
	}
	narrowTT := newFilesTester(narrowState, &data, &narrowOpts, theme.AppearanceLight, 360, 520, "en")

	if narrowState.TreeOpen == nil || *narrowState.TreeOpen {
		t.Fatal("expected narrow mode TreeOpen lazily initialized to false")
	}
	if _, ok := narrowTT.AccessByRole(ui.RoleTree, "File tree"); ok {
		t.Fatal("narrow overlay drawer should be closed by default")
	}
	if err := narrowTT.Click("Show or hide file tree"); err != nil {
		t.Fatalf("open narrow drawer: %v", err)
	}
	narrowTT.Frame()
	if !*narrowState.TreeOpen {
		t.Fatal("expected narrow drawer open after clicking toggle")
	}
	if _, ok := narrowTT.AccessByRole(ui.RoleTree, "File tree"); !ok {
		t.Fatal("expected file tree inside narrow overlay drawer")
	}

	// Escape closes drawer and restores focus to toggle button.
	narrowTT.Key(0, ui.KeyEscape)
	narrowTT.Frame()
	narrowTT.Frame()
	if *narrowState.TreeOpen {
		t.Fatal("expected Escape to close narrow overlay drawer")
	}
	toggleBtn, ok := narrowTT.AccessByRole(ui.RoleButton, "Show or hide file tree")
	if !ok || !toggleBtn.Focused {
		t.Fatalf("expected focus returned to tree toggle button after Escape, got ok=%v focused=%v", ok, toggleBtn.Focused)
	}

	// Reopen drawer and activate a file: closes drawer cleanly and fires OnSelectFile.
	if err := narrowTT.Click("Show or hide file tree"); err != nil {
		t.Fatalf("reopen narrow drawer: %v", err)
	}
	narrowTT.Frame()
	if err := narrowTT.Click("guide.md"); err != nil {
		t.Fatalf("select guide.md in narrow drawer: %v", err)
	}
	narrowTT.Frame()
	if picked != "docs/guide.md" {
		t.Fatalf("OnSelectFile = %q, want docs/guide.md", picked)
	}
	if *narrowState.TreeOpen {
		t.Fatal("selecting a file in narrow overlay drawer should close the drawer")
	}
}

func TestFilesPanelThemesZeroIdleFramesAndClose(t *testing.T) {
	// Close on nil and zero-value state must be safe and idempotent.
	var nilState *threadpanel.FilesState
	nilState.Close()
	zero := &threadpanel.FilesState{}
	zero.Close()
	zero.Close()

	svgImg, _ := ui.ParseSVG([]byte(testSampleSVG))
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	widths := []int{760, 360}
	docs := []*threadpanel.FileDocument{
		{Path: "README.md", Revision: "r1", Content: "# Overview\n\nBody paragraph.\n"},
		{Path: "src/main.go", Revision: "r1", Content: "package main\n\nfunc main() {}\n"},
		{Path: "assets/diagram.svg", Revision: "r1", Content: testSampleSVG, Image: svgImg, ImageCaption: "Diagram"},
		{Path: "assets/snapshot.bin", Revision: "r1", Binary: true, SizeLabel: "1 MB"},
	}

	for _, mode := range modes {
		for _, w := range widths {
			t.Run(fmt.Sprintf("%v/%d", mode, w), func(t *testing.T) {
				state := &threadpanel.FilesState{}
				data := threadpanel.FilesData{Tree: sampleFilesTree(), Document: docs[0]}
				opts := threadpanel.FilesOptions{Width: float32(w), ReduceMotion: true, OnOpenInTab: func(string) {}}
				tt := newFilesTester(state, &data, &opts, mode, w, 520, "en")

				for _, doc := range docs {
					data.Document = doc
					for range 6 {
						tt.Frame()
					}
					if tt.FramePending() {
						t.Fatalf("unexpected pending idle frame for %s in %v/%d", doc.Path, mode, w)
					}
				}
				state.Close()
				state.Close()
			})
		}
	}
}

func TestFilesPanelCrossKindPathSwitchReloadsFreshContent(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()

	codeOrig := "package main\n\nfunc alpha() {}\n"
	mdOrig := "Original markdown body."
	codeA := &threadpanel.FileDocument{Path: "src/main.go", Revision: "r1", Content: codeOrig}
	mdB := &threadpanel.FileDocument{Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"}
	mdA := &threadpanel.FileDocument{Path: "docs/notes.md", Revision: "r1", Content: mdOrig}
	codeB := &threadpanel.FileDocument{Path: "src/other.go", Revision: "r1", Content: "package main\n"}

	data := threadpanel.FilesData{Tree: sampleFilesTree(), Document: codeA}
	opts := threadpanel.FilesOptions{Width: 760, ReduceMotion: true}
	tt := newFilesTester(state, &data, &opts, theme.AppearanceLight, 760, 520, "en")

	// Code A edited -> same (Path, Revision) repaint preserves draft.
	state.Code.Buffer.Set(codeOrig + "// stale code edit\n")
	tt.Frame()
	if !strings.Contains(state.Code.Buffer.String(), "// stale code edit") {
		t.Fatalf("same-doc repaint lost code edit: %q", state.Code.Buffer.String())
	}

	// Code A (edited) -> Markdown B -> Code A (same rev) must reload fresh host content.
	data.Document = mdB
	tt.Frame()
	data.Document = codeA
	tt.Frame()
	if state.Code.Buffer.String() != codeOrig || state.Code.Buffer.Modified() {
		t.Fatalf("cross-kind switch resurrected stale code buffer: content=%q modified=%v",
			state.Code.Buffer.String(), state.Code.Buffer.Modified())
	}

	// Markdown A edited -> same (Path, Revision) repaint preserves draft.
	data.Document = mdA
	tt.Frame()
	richDoc := state.Markdown.Document()
	richDoc.SetSelection(0, 0)
	richDoc.InsertText("Stale prefix. ")
	tt.Frame()
	if !strings.Contains(state.Markdown.Markdown(), "Stale prefix.") {
		t.Fatalf("same-doc repaint lost markdown edit: %q", state.Markdown.Markdown())
	}

	// Markdown A (edited) -> Code B -> Markdown A (same rev) must reload fresh host content.
	data.Document = codeB
	tt.Frame()
	data.Document = mdA
	tt.Frame()
	if strings.Contains(state.Markdown.Markdown(), "Stale prefix.") || !strings.Contains(state.Markdown.Markdown(), mdOrig) || state.Markdown.Dirty() {
		t.Fatalf("cross-kind switch resurrected stale markdown buffer: content=%q dirty=%v",
			state.Markdown.Markdown(), state.Markdown.Dirty())
	}
}

func TestFilesPanelTreeSignatureTracksRefAndIcon(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()

	iconA := icons.FileCode()
	iconB := icons.FileText()
	data := threadpanel.FilesData{
		RootPath: "/ws",
		Tree: []*filetree.FileNode{
			{
				ID:        "dir-mod",
				Name:      "mod",
				Path:      "mod",
				Directory: true,
				Loaded:    false,
				Ref:       filetree.FileRef{Source: "source-a", Root: "/root-a", Path: "mod"},
			},
			{
				ID:   "file-mod",
				Name: "mod.go",
				Path: "mod.go",
				Icon: iconA,
				Ref:  filetree.FileRef{Source: "source-a", Root: "/root-a", Path: "mod.go"},
			},
		},
		Document: &threadpanel.FileDocument{Path: "mod.go", Revision: "r1", Content: "package mod\n"},
	}
	var reads []filetree.FileTreeRead
	opts := threadpanel.FilesOptions{
		Width:        760,
		ReduceMotion: true,
		OnReadDir: func(r filetree.FileTreeRead) {
			reads = append(reads, r)
		},
	}
	tt := newFilesTester(state, &data, &opts, theme.AppearanceLight, 760, 520, "en")

	// Update ONLY FileNode.Ref and FileNode.Icon while preserving identical ID, Name, and Path.
	data.Tree = []*filetree.FileNode{
		{
			ID:        "dir-mod",
			Name:      "mod",
			Path:      "mod",
			Directory: true,
			Loaded:    false,
			Ref:       filetree.FileRef{Source: "source-b", Root: "/root-b", Path: "mod"},
		},
		{
			ID:   "file-mod",
			Name: "mod.go",
			Path: "mod.go",
			Icon: iconB,
			Ref:  filetree.FileRef{Source: "source-b", Root: "/root-b", Path: "mod.go"},
		},
	}
	tt.Frame()

	if len(state.Tree.Nodes) != 2 {
		t.Fatalf("len(Tree.Nodes) = %d, want 2", len(state.Tree.Nodes))
	}
	if got := state.Tree.Nodes[0].Ref; got.Source != "source-b" || got.Root != "/root-b" {
		t.Fatalf("dir Ref not updated after signature change: %+v", got)
	}
	if state.Tree.Nodes[1].Icon != iconB {
		t.Fatal("file Icon not updated after signature change")
	}

	// Expanding the directory emits OnReadDir carrying the updated FileRef.
	if err := tt.Click("mod"); err != nil {
		t.Fatalf("click mod directory: %v", err)
	}
	tt.Frame()
	if len(reads) != 1 || reads[0].Item.Ref.Source != "source-b" || reads[0].Item.Ref.Root != "/root-b" {
		t.Fatalf("expected OnReadDir with updated source-b/root-b, got %+v", reads)
	}
}

func TestFilesPanelChangedFilterSavedExpandedResetsAcrossRoots(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()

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

	data := threadpanel.FilesData{
		RootPath: "/workspace/root-a",
		Tree:     rootATree,
		Document: &threadpanel.FileDocument{Path: "src/a.go", Revision: "r1", Content: "package a\n"},
	}
	opts := threadpanel.FilesOptions{Width: 760, ReduceMotion: true}
	tt := newFilesTester(state, &data, &opts, theme.AppearanceLight, 760, 520, "en")

	if tt.HasText("b.go") {
		t.Fatal("expected Root A src directory collapsed initially")
	}

	// Toggle Changed filter under Root A (captures savedExpanded["src"] = false).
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
	data.Document = &threadpanel.FileDocument{Path: "src/c.go", Revision: "r1", Content: "package b\n"}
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
	state := &threadpanel.FilesState{}
	defer state.Close()

	data := threadpanel.FilesData{
		RootPath: "/workspace/demo",
		Tree:     sampleFilesTree(),
		Document: &threadpanel.FileDocument{Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
	}
	opts := threadpanel.FilesOptions{Width: 360, ReduceMotion: true}
	tt := newFilesTester(state, &data, &opts, theme.AppearanceLight, 360, 520, "en")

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
