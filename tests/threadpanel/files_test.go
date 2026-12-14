package threadpanel_test

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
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

func newFilesTester(t testing.TB, state *threadpanel.FilesState, data *threadpanel.FilesData, opts *threadpanel.FilesOptions, mode theme.AppearanceMode, w, h int, locale string) *ui.Tester {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	tt := panelTester(t, func() {
		c := ui.Current()
		c.SetTheme(app.Theme)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			threadpanel.FilesPanel(state, *data, threadpanel.FilesOptions{Snapshot: func() (threadpanel.FilesData, threadpanel.FilesOptions) { return *data, *opts }}).Key("files-panel")
		})
	}, float32(w), float32(h))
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
	tt := panelTester(t, func() {
		threadpanel.FilesPanel(nil, threadpanel.FilesData{}, threadpanel.FilesOptions{})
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

	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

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
		if _, accOK := tt.AccessNamed("Unsaved changes"); !accOK {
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

	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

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
	tt.ClickAt(ui.Point{X: saveBtn.Bounds.X + saveBtn.Bounds.W/2, Y: saveBtn.Bounds.Y + saveBtn.Bounds.H/2})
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
	prefs := &threadpanel.FilesPrefs{}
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
	opts := threadpanel.FilesOptions{Width: 760, Prefs: prefs}

	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	if !prefs.PreviewMode() {
		t.Fatal("expected PreviewMode to default true for SVG image file")
	}
	if !tt.HasText("Architecture flow") || !tt.HasText("120 × 80 · SVG · 0.3 KB") {
		t.Fatalf("missing image caption/metadata in preview mode: %v", tt.Texts())
	}

	// Toggle to source view via Row 2 [Preview|Source] segmented switch.
	if err := tt.Click("Source"); err != nil {
		t.Fatalf("click Source: %v", err)
	}
	tt.Frame()
	if prefs.PreviewMode() || !prefs.DisablePreview {
		t.Fatal("expected DisablePreview true after clicking Source")
	}
	if state.Code.Buffer == nil || !strings.Contains(state.Code.Buffer.String(), "<svg") {
		t.Fatal("expected SVG XML loaded into CodeEditor buffer")
	}

	// Toggle back to preview.
	if err := tt.Click("Preview"); err != nil {
		t.Fatalf("click Preview: %v", err)
	}
	tt.Frame()
	if !prefs.PreviewMode() || !tt.HasText("Architecture flow") {
		t.Fatal("expected return to image preview stage")
	}
}

func TestFilesPanelHTMLPreviewSlotAndFallbackToggle(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()
	prefs := &threadpanel.FilesPrefs{}
	doc := &threadpanel.FileDocument{
		Path:     "preview/report.html",
		Revision: "r1",
		Content:  "<h1>Hello</h1>\n",
	}
	data := threadpanel.FilesData{Tree: sampleFilesTree(), Document: doc}
	opts := threadpanel.FilesOptions{Width: 760, Prefs: prefs}

	tt := panelTester(t, func() {
		doc.RenderPreview = func() {
			ui.Text("Custom HTML Stage")
		}
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.FilesPanel(state, threadpanel.FilesData{}, threadpanel.FilesOptions{Snapshot: func() (threadpanel.FilesData, threadpanel.FilesOptions) { return data, opts }})
	}, 760, 640, ui.TesterOptions{})
	tt.SetLocale("en")
	tt.Frame()
	if !prefs.PreviewMode() || !tt.HasText("Custom HTML Stage") {
		t.Fatal("expected host HTML preview slot on initial open")
	}

	if err := tt.Click("Source"); err != nil {
		t.Fatalf("click Source: %v", err)
	}
	tt.Frame()
	if prefs.PreviewMode() || tt.HasText("Custom HTML Stage") {
		t.Fatal("expected HTML source view after toggling")
	}
	if state.Code.Buffer == nil || !strings.Contains(state.Code.Buffer.String(), "<h1>Hello</h1>") {
		t.Fatal("expected HTML markup in CodeEditor")
	}

	// Persistent DisablePreview survives switching to another HTML path.
	data.Document = &threadpanel.FileDocument{
		Path:     "preview/raw.html",
		Revision: "r1",
		Content:  "<p>Raw page</p>\n",
	}
	tt.Frame()
	if prefs.PreviewMode() {
		t.Fatal("switching HTML path must preserve persistent DisablePreview=true")
	}
	// Re-enabling preview shows the fallback HTML notice card with 1-click View source.
	if err := tt.Click("Preview"); err != nil {
		t.Fatalf("click Preview: %v", err)
	}
	tt.Frame()
	if !prefs.PreviewMode() {
		t.Fatal("expected PreviewMode true after clicking Preview")
	}
	if !tt.HasText("HTML preview unavailable") {
		t.Fatalf("expected fallback HTML notice card, got texts=%v", tt.Texts())
	}
	// Click the fallback notice View source button (role button inside notice card).
	if err := tt.Click("View source"); err != nil {
		t.Fatalf("click fallback View source: %v", err)
	}
	tt.Frame()
	if prefs.PreviewMode() || !prefs.DisablePreview {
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
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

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
	state.Refresh()
	tt.Frame()
	if !tt.HasText("File too large for inline view") {
		t.Fatal("expected TooLarge guardrail")
	}

	// Error state.
	data.Document = &threadpanel.FileDocument{Path: "secret.txt", Error: "permission denied"}
	state.Refresh()
	tt.Frame()
	if !tt.HasText("Unable to open file") || !tt.HasText("permission denied") {
		t.Fatal("expected inline error state")
	}

	// Loading state.
	data.Document = &threadpanel.FileDocument{Path: "remote.go", Loading: true}
	state.Refresh()
	tt.Frame()
	if !tt.HasText("Loading file…") {
		t.Fatal("expected inline loading state")
	}

	// Empty state in wide mode vs inline tree in narrow mode.
	data.Document = nil
	state.Refresh()
	tt.Frame()
	if !tt.HasText("Open files appear here") {
		t.Fatal("expected calm centered empty state when Document is nil in wide mode")
	}

	narrowState := &threadpanel.FilesState{}
	defer narrowState.Close()
	narrowOpts := threadpanel.FilesOptions{Width: 360}
	narrowTT := newFilesTester(t, narrowState, &data, &narrowOpts, theme.AppearanceLight, 360, 520, "en")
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
	cTT := panelTester(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			threadpanel.ChangesPanel(cs, threadpanel.ChangesData{}, threadpanel.ChangesOptions{Snapshot: func() (threadpanel.ChangesData, threadpanel.ChangesOptions) {
				return cData, threadpanel.ChangesOptions{
					Width:           760,
					OnOpenFileInTab: func(p string) { promotedDiff = p },
				}
			}}).Key("changes")
		})
	}, 760, 480)
	cTT.SetLocale("en")
	cTT.Frame()
	rowBtn, ok := cTT.AccessByRole(ui.RoleButton, "src/main.go")
	if !ok {
		t.Fatal("missing ChangesPanel row src/main.go")
	}
	cTT.MoveTo(ui.Point{X: rowBtn.Bounds.X + rowBtn.Bounds.W/2, Y: rowBtn.Bounds.Y + rowBtn.Bounds.H/2})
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
	prefs := &threadpanel.FilesPrefs{}
	data := threadpanel.FilesData{
		Tree:     origTree,
		Document: &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Hi\n"},
	}
	var selected string
	opts := threadpanel.FilesOptions{
		Prefs:        prefs,
		Width:        760,
		OnSelectFile: func(p string) { selected = p },
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	if !tt.HasText("Changed (2)") {
		t.Fatalf("expected auto-counted Changed (2) filter option, texts=%v", tt.Texts())
	}
	if err := tt.Click("Changed (2)"); err != nil {
		t.Fatalf("click Changed (2): %v", err)
	}
	tt.Frame()
	if !prefs.FilterChangedOnly {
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
	if prefs.FilterChangedOnly || !tt.HasText("notes.md") {
		t.Fatal("expected unmodified entries restored under All filter")
	}
}

func TestFilesPanelWideDockedAndNarrowDrawerEscapeFocus(t *testing.T) {
	// Wide docked toggle.
	wideState := &threadpanel.FilesState{}
	defer wideState.Close()
	widePrefs := &threadpanel.FilesPrefs{}
	data := threadpanel.FilesData{
		Tree:     sampleFilesTree(),
		Document: &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Title\n"},
	}
	wideOpts := threadpanel.FilesOptions{Width: 760, Prefs: widePrefs}
	wideTT := newFilesTester(t, wideState, &data, &wideOpts, theme.AppearanceLight, 760, 520, "en")

	if !widePrefs.TreeOpen() {
		t.Fatal("expected zero-value FilesPrefs TreeOpen() == true")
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
	if !widePrefs.TreeClosed {
		t.Fatal("expected TreeClosed true after toggling off in wide mode")
	}
	if _, ok := wideTT.AccessByRole(ui.RoleTree, "File tree"); ok {
		t.Fatal("docked tree should hide after toggling off")
	}

	// Narrow overlay drawer + Escape restores focus to toggle button.
	narrowState := &threadpanel.FilesState{}
	defer narrowState.Close()
	narrowPrefs := &threadpanel.FilesPrefs{}
	var picked string
	narrowOpts := threadpanel.FilesOptions{
		Prefs:        narrowPrefs,
		Width:        360,
		OnSelectFile: func(p string) { picked = p },
	}
	narrowTT := newFilesTester(t, narrowState, &data, &narrowOpts, theme.AppearanceLight, 360, 520, "en")

	if _, ok := narrowTT.AccessByRole(ui.RoleTree, "File tree"); ok {
		t.Fatal("narrow overlay drawer should be closed by default")
	}
	if err := narrowTT.Click("Show or hide file tree"); err != nil {
		t.Fatalf("open narrow drawer: %v", err)
	}
	narrowTT.Frame()
	if _, ok := narrowTT.AccessByRole(ui.RoleTree, "File tree"); !ok {
		t.Fatal("expected file tree inside narrow overlay drawer")
	}

	// Escape closes drawer and restores focus to toggle button.
	narrowTT.Key(0, ui.KeyEscape)
	narrowTT.Frame()
	narrowTT.Frame()
	if _, ok := narrowTT.AccessByRole(ui.RoleTree, "File tree"); ok {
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
	if _, ok := narrowTT.AccessByRole(ui.RoleTree, "File tree"); ok {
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
				tt := newFilesTester(t, state, &data, &opts, mode, w, 520, "en")

				for _, doc := range docs {
					data.Document = doc
					state.Refresh()
					for range 6 {
						tt.Frame()
					}
					if tt.FrameRequested() {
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
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	// Code A edited -> same (Path, Revision) repaint preserves draft.
	state.Code.Buffer.Set(codeOrig + "// stale code edit\n")
	tt.Frame()
	if !strings.Contains(state.Code.Buffer.String(), "// stale code edit") {
		t.Fatalf("same-doc repaint lost code edit: %q", state.Code.Buffer.String())
	}

	// Code A (edited) -> Markdown B -> Code A (same rev) must reload fresh host content.
	data.Document = mdB
	state.Refresh()
	tt.Frame()
	data.Document = codeA
	state.Refresh()
	tt.Frame()
	if state.Code.Buffer.String() != codeOrig || state.Code.Buffer.Modified() {
		t.Fatalf("cross-kind switch resurrected stale code buffer: content=%q modified=%v",
			state.Code.Buffer.String(), state.Code.Buffer.Modified())
	}

	// Markdown A edited -> same (Path, Revision) repaint preserves draft.
	data.Document = mdA
	state.Refresh()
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
	state.Refresh()
	tt.Frame()
	data.Document = mdA
	state.Refresh()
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
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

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
	state.Refresh()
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
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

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
	state := &threadpanel.FilesState{}
	defer state.Close()

	data := threadpanel.FilesData{
		RootPath: "/workspace/demo",
		Tree:     sampleFilesTree(),
		Document: &threadpanel.FileDocument{Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
	}
	opts := threadpanel.FilesOptions{Width: 360, ReduceMotion: true}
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

func TestFilesPanelTopBarOpenInTabCompactSaveAndNarrowNoClip(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()
	doc := &threadpanel.FileDocument{
		Path:     "internal/very/deep/nested/directory/extremely_long_filename_for_narrow_header.go",
		Revision: "r1",
		Content:  "package demo\n",
	}
	data := threadpanel.FilesData{Tree: sampleFilesTree(), Document: doc}
	var opened []string
	opts := threadpanel.FilesOptions{
		Width:       760,
		OnOpenInTab: func(p string) { opened = append(opened, p) },
		OnSave:      func(string, string) {},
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
	if !strings.Contains(saveBtn.Description, "S)") {
		t.Fatalf("expected shortcut hint in Save description, got %q", saveBtn.Description)
	}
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
	mdDoc := &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Hi\n"}
	mdData := threadpanel.FilesData{Tree: sampleFilesTree(), Document: mdDoc}
	mdState := &threadpanel.FilesState{}
	defer mdState.Close()
	mdOpts := threadpanel.FilesOptions{Width: 340, OnOpenInTab: func(string) {}, OnSave: func(string, string) {}}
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
	state := &threadpanel.FilesState{}
	defer state.Close()
	data := threadpanel.FilesData{
		Tree:     sampleFilesTree(),
		Document: &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Hi\n"},
	}
	var selected []string
	var opened []string
	opts := threadpanel.FilesOptions{
		Width:        760,
		ReduceMotion: true,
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
	state := &threadpanel.FilesState{}
	defer state.Close()
	doc := &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Hi\n"}
	data := threadpanel.FilesData{Tree: sampleFilesTree(), Document: doc}
	opts := threadpanel.FilesOptions{
		Width:           760,
		RevealHighlight: true,
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 760, 520, "en")
	if tt.HasText("main.go") {
		t.Fatal("expected src directory collapsed initially")
	}

	// Active search query filtering out main.go must NEVER be cleared by RevealSeq.
	state.Tree.Query = "notes"
	data.Document = &threadpanel.FileDocument{Path: "src/main.go", Revision: "r1", Content: "package main\n"}
	opts.RevealSeq = 1
	state.Refresh()
	tt.Frame()
	if state.Tree.Query != "notes" {
		t.Fatalf("RevealSeq cleared user search query: got %q", state.Tree.Query)
	}
	// Let the replacement editor report its first committed geometry.
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("filtered-out RevealSeq scheduled animation frames")
	}

	// Clearing query and advancing RevealSeq expands collapsed src, sweeps main.go, and settles to zero idle frames.
	state.Tree.Query = ""
	state.Refresh()
	tt.Frame()
	opts.RevealSeq = 2
	state.Refresh()
	tt.Frame()
	if !tt.HasText("main.go") {
		t.Fatal("RevealSeq did not expand collapsed src ancestor for main.go")
	}
	if !tt.FrameRequested() && tt.Timers() == 0 {
		t.Fatal("expected pending frame for active FilesPanel reveal sweep")
	}
	tt.Advance(600 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("FilesPanel reveal sweep left pending idle frames after expiry")
	}

	// 2. Narrow closed drawer: bumping RevealSeq while closed neither opens drawer nor replays stale sweep on open.
	narrowState := &threadpanel.FilesState{}
	defer narrowState.Close()
	narrowData := threadpanel.FilesData{
		Tree:     sampleFilesTree(),
		Document: &threadpanel.FileDocument{Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
	}
	narrowOpts := threadpanel.FilesOptions{
		Width:           360,
		RevealHighlight: true,
	}
	narrowTT := newFilesTester(t, narrowState, &narrowData, &narrowOpts, theme.AppearanceDark, 360, 520, "en")
	narrowTT.Advance(600 * time.Millisecond)
	narrowOpts.RevealSeq = 1
	narrowState.Refresh()
	narrowTT.Frame()
	narrowTT.Frame()
	if _, ok := narrowTT.AccessByRole(ui.RoleTree, "File tree"); ok {
		t.Fatal("RevealSeq must never force open a closed narrow overlay drawer")
	}
	if narrowTT.FrameRequested() {
		t.Fatal("closed drawer RevealSeq scheduled animation frames")
	}
	if err := narrowTT.Click("Show or hide file tree"); err != nil {
		t.Fatalf("open narrow drawer: %v", err)
	}
	narrowTT.Frame()
	narrowTT.Frame()
	// Opening drawer focuses drawer search field (caret blink may schedule timer), so verify
	// the tree itself has no reveal sweep by checking non-caret frames after blurring search.
	narrowTT.ClickAt(ui.Point{X: 4, Y: 4})
	narrowTT.Frame()
	narrowTT.Advance(100 * time.Millisecond)
	if _, ok := narrowTT.AccessByRole(ui.RoleTree, "File tree"); !ok {
		t.Fatal("expected clicking top bar padding to keep narrow drawer open")
	}
	if narrowTT.FrameRequested() {
		t.Fatal("opening narrow drawer replayed a stale RevealSeq sweep from while it was closed")
	}
}

func TestFilesPanelFullHeightSplitResizeAndPosition(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()
	prefs := &threadpanel.FilesPrefs{}
	data := threadpanel.FilesData{
		Tree:     sampleFilesTree(),
		Document: &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "---\ntitle: Doc\n---\n\n# Hi\n"},
	}
	opts := threadpanel.FilesOptions{
		Prefs:        prefs,
		Width:        760,
		ReduceMotion: true,
		OnOpenInTab:  func(string) {},
		OnSave:       func(string, string) {},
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

	// Switching to FilesTreeLeft places tree at X=0 while keeping full-width Row 1 options on right edge.
	prefs.TreePosition = threadpanel.FilesTreeLeft
	state.Refresh()
	tt.Frame()
	treeAcc, ok := tt.AccessByRole(ui.RoleTree, "File tree")
	if !ok {
		t.Fatal("missing File tree after switching to FilesTreeLeft")
	}
	if treeAcc.Bounds.X > 1 {
		t.Fatalf("expected tree docked at left edge under FilesTreeLeft, got %+v", treeAcc.Bounds)
	}
	optsBtn, ok = tt.AccessByRole(ui.RoleMenuButton, "File view options")
	if !ok || math.Abs(float64(optsBtn.Bounds.X+optsBtn.Bounds.W-(760-theme.SpaceTight))) > 0.5 {
		t.Fatalf("expected options menu anchored to outer right edge under FilesTreeLeft, got ok=%v bounds=%+v", ok, optsBtn.Bounds)
	}
}

func TestFilesPanelOptionsMenuCodeUndoRedoAndSearchShortcut(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()
	prefs := &threadpanel.FilesPrefs{}
	data := threadpanel.FilesData{
		Tree:     sampleFilesTree(),
		Document: &threadpanel.FileDocument{Path: "src/main.go", Revision: "r1", Content: "package main\n"},
	}
	opts := threadpanel.FilesOptions{
		Prefs:        prefs,
		Width:        760,
		ReduceMotion: true,
		OnSave:       func(string, string) {},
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
	state := &threadpanel.FilesState{}
	defer state.Close()
	prefs := &threadpanel.FilesPrefs{AutoSave: true}
	docA := &threadpanel.FileDocument{Path: "src/a.go", Revision: "r1", Content: "package a\n"}
	docB := &threadpanel.FileDocument{Path: "src/b.go", Revision: "r1", Content: "package b\n"}
	data := threadpanel.FilesData{Tree: sampleFilesTree(), Document: docA}

	type saveEvent struct{ path, content string }
	var saves []saveEvent
	opts := threadpanel.FilesOptions{
		Prefs:        prefs,
		Width:        760,
		ReduceMotion: true,
		OnSave: func(p, content string) {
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
	state := &threadpanel.FilesState{}
	defer state.Close()
	prefs := &threadpanel.FilesPrefs{}
	data := threadpanel.FilesData{
		Tree:     sampleFilesTree(),
		RootPath: "/workspace/atlas",
		Document: &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Title\n"},
	}
	opts := threadpanel.FilesOptions{Prefs: prefs, Width: 760, ReduceMotion: true}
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
	opts.Width = 360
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
	opts.Width = 760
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
	opts.Width = 360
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
	opts.Width = 760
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
	state := &threadpanel.FilesState{}
	defer state.Close()
	data := threadpanel.FilesData{
		Tree:      sampleFilesTree(),
		RootPath:  "/workspace/atlas",
		OpenFiles: []string{"README.md"},
		Document:  &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Title\n"},
	}
	var picked string
	opts := threadpanel.FilesOptions{
		Width:        360,
		ReduceMotion: true,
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

func TestFilesPanelMultiFileTabsCloseOverflowAndEmptyAutoTree(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()
	docs := map[string]*threadpanel.FileDocument{
		"README.md":          {Path: "README.md", Revision: "r1", Content: "# Read\n"},
		"docs/guide.md":      {Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
		"src/main.go":        {Path: "src/main.go", Revision: "r1", Content: "package main\n"},
		"src/handler_one.go": {Path: "src/handler_one.go", Revision: "r1", Content: "package main\n"},
		"src/handler_two.go": {Path: "src/handler_two.go", Revision: "r1", Content: "package main\n"},
	}
	openFiles := []string{"README.md", "docs/guide.md", "src/main.go"}
	active := "README.md"
	data := threadpanel.FilesData{
		Tree:      sampleFilesTree(),
		RootPath:  "/workspace/atlas",
		OpenFiles: openFiles,
		Document:  docs[active],
	}
	syncData := func() {
		data.OpenFiles = append([]string(nil), openFiles...)
		data.Document = docs[active]
	}
	closeOne := func(p string) {
		var next []string
		idx := -1
		for i, cur := range openFiles {
			if cur == p {
				idx = i
				continue
			}
			next = append(next, cur)
		}
		openFiles = next
		if active == p {
			if len(openFiles) == 0 {
				active = ""
			} else if idx >= len(openFiles) {
				active = openFiles[len(openFiles)-1]
			} else {
				active = openFiles[idx]
			}
		}
		syncData()
	}
	var promoted []string
	var copied []string
	prefs := &threadpanel.FilesPrefs{}
	opts := threadpanel.FilesOptions{
		Prefs:        prefs,
		Width:        760,
		ReduceMotion: true,
		OnSelectFile: func(p string) {
			active = p
			syncData()
		},
		OnCloseFile: closeOne,
		OnOpenInTab: func(p string) { promoted = append(promoted, p) },
		OnCopyPath:  func(v string) { copied = append(copied, v) },
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	guideTab, ok := tt.AccessByRole(ui.RoleTab, "guide.md")
	if !ok {
		t.Fatal("missing guide.md tab in Row 1")
	}
	tt.ClickAt(ui.Point{X: guideTab.Bounds.X + guideTab.Bounds.W/2, Y: guideTab.Bounds.Y + guideTab.Bounds.H/2})
	tt.Frame()
	if active != "docs/guide.md" || !tt.HasText("docs/guide.md") {
		t.Fatalf("expected docs/guide.md active with full path in Row 2, active=%q", active)
	}

	// Middle-click (button 2) closes main.go tab.
	mainTab, ok := tt.AccessByRole(ui.RoleTab, "main.go")
	if !ok {
		t.Fatal("missing main.go tab")
	}
	mx, my := mainTab.Bounds.X+mainTab.Bounds.W/2, mainTab.Bounds.Y+mainTab.Bounds.H/2
	tt.PressButton(ui.Point{X: mx, Y: my}, 2, 1)
	tt.ReleaseButton(ui.Point{X: mx, Y: my}, 2)
	tt.Frame()
	if len(openFiles) != 2 {
		t.Fatalf("expected middle-click to close main.go, openFiles=%v", openFiles)
	}

	// Tab right-click context menu: Copy > File Name + Close to Right.
	openFiles = []string{"README.md", "docs/guide.md", "src/main.go"}
	syncData()
	state.Refresh()
	tt.Frame()
	guideTab, _ = tt.AccessByRole(ui.RoleTab, "guide.md")
	tt.RightClickAt(ui.Point{X: guideTab.Bounds.X + guideTab.Bounds.W/2, Y: guideTab.Bounds.Y + guideTab.Bounds.H/2})
	tt.Frame()
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("open tab Copy submenu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("File Name"); err != nil {
		t.Fatalf("click File Name: %v", err)
	}
	tt.Frame()
	if tt.Clipboard() != "guide.md" || len(copied) == 0 || copied[len(copied)-1] != "guide.md" {
		t.Fatalf("clipboard=%q copied=%v, want guide.md", tt.Clipboard(), copied)
	}

	readmeTab, _ := tt.AccessByRole(ui.RoleTab, "README.md")
	tt.RightClickAt(ui.Point{X: readmeTab.Bounds.X + readmeTab.Bounds.W/2, Y: readmeTab.Bounds.Y + readmeTab.Bounds.H/2})
	tt.Frame()
	if err := tt.Click("Close to Right"); err != nil {
		t.Fatalf("click Close to Right: %v", err)
	}
	tt.Frame()
	if len(openFiles) != 1 || openFiles[0] != "README.md" {
		t.Fatalf("Close to Right left openFiles=%v, want [README.md]", openFiles)
	}

	// Tab overflow dropdown when tabs exceed available width.
	openFiles = []string{"README.md", "docs/guide.md", "src/main.go", "src/handler_one.go", "src/handler_two.go"}
	active = "README.md"
	syncData()
	state.Refresh()
	opts.Width = 380
	tt.Resize(380, 520)
	tt.Frame()
	tt.Frame()
	ovBtn, ok := tt.AccessByRole(ui.RoleButton, "All open files")
	if !ok {
		t.Fatal("expected overflow dropdown button when tabs exceed strip width")
	}
	tt.ClickAt(ui.Point{X: ovBtn.Bounds.X + ovBtn.Bounds.W/2, Y: ovBtn.Bounds.Y + ovBtn.Bounds.H/2})
	tt.Frame()
	if err := tt.Click("src/handler_two.go"); err != nil {
		t.Fatalf("pick hidden tab from overflow popover: %v", err)
	}
	tt.Frame()
	if active != "src/handler_two.go" {
		t.Fatalf("overflow selection did not activate handler_two.go, active=%q", active)
	}

	// Switch wide, close tree, then close last tab via Cmd+W -> auto-opens docked tree, notifies OnPrefsChange once, & focuses search.
	var emptyEvents []threadpanel.FilesPrefs
	opts.OnPrefsChange = func(next threadpanel.FilesPrefs) {
		emptyEvents = append(emptyEvents, next)
	}
	opts.Width = 760
	tt.Resize(760, 520)
	openFiles = []string{"README.md"}
	active = "README.md"
	syncData()
	state.Refresh()
	tt.Frame()
	if err := tt.Click("Show or hide file tree"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !prefs.TreeClosed {
		t.Fatal("expected wide tree closed before closing last tab")
	}
	emptyEvents = nil
	openBtn, _ := tt.AccessByRole(ui.RoleButton, "Open in Tab")
	tt.ClickAt(ui.Point{X: openBtn.Bounds.X + openBtn.Bounds.W/2, Y: openBtn.Bounds.Y + openBtn.Bounds.H/2})
	tt.Frame()
	if len(promoted) != 1 || promoted[0] != "README.md" {
		t.Fatalf("expected Open in Tab callback, got %v", promoted)
	}
	readmeTab, _ = tt.AccessByRole(ui.RoleTab, "README.md")
	tt.ClickAt(ui.Point{X: readmeTab.Bounds.X + readmeTab.Bounds.W/2, Y: readmeTab.Bounds.Y + readmeTab.Bounds.H/2})
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	tt.Frame()
	if active != "" || data.Document != nil {
		t.Fatalf("Cmd+W did not close last open tab: active=%q", active)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Open in Tab"); ok {
		t.Fatal("Row 2 must be hidden (0 px) in empty state")
	}
	if !tt.HasText("Open files appear here") {
		t.Fatal("missing empty state title after closing last tab")
	}
	if prefs.TreeClosed {
		t.Fatal("entering empty state must auto-open docked tree in wide mode")
	}
	if len(emptyEvents) != 1 || emptyEvents[0].TreeClosed {
		t.Fatalf("empty-state auto-open OnPrefsChange events = %+v, want 1 event with TreeClosed=false", emptyEvents)
	}
	if search, ok := tt.AccessByRole(ui.RoleTextField, "Search files"); !ok || !search.Focused {
		t.Fatalf("entering empty state must focus search input, got ok=%v focused=%v", ok, search.Focused)
	}

	// Reopen a tab while the tree is ALREADY open, then close it -> zero OnPrefsChange events.
	emptyEvents = nil
	openFiles = []string{"README.md"}
	active = "README.md"
	syncData()
	state.Refresh()
	tt.Frame()
	readmeTab, _ = tt.AccessByRole(ui.RoleTab, "README.md")
	tt.ClickAt(ui.Point{X: readmeTab.Bounds.X + readmeTab.Bounds.W/2, Y: readmeTab.Bounds.Y + readmeTab.Bounds.H/2})
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	tt.Frame()
	if active != "" || data.Document != nil {
		t.Fatalf("second Cmd+W did not close last open tab: active=%q", active)
	}
	if len(emptyEvents) != 0 {
		t.Fatalf("closing last tab with tree already open must emit 0 OnPrefsChange events, got %+v", emptyEvents)
	}
}

func TestFilesPanelPreviewTabOffByDefaultAndPinning(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()
	if state.PreviewTab {
		t.Fatal("PreviewTab must default to false (OFF)")
	}
	docs := map[string]*threadpanel.FileDocument{
		"README.md":     {Path: "README.md", Revision: "r1", Content: "# Read\n"},
		"docs/guide.md": {Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
		"docs/notes.md": {Path: "docs/notes.md", Revision: "r1", Content: "# Notes\n"},
	}
	openFiles := []string{"README.md"}
	active := "README.md"
	data := threadpanel.FilesData{
		Tree:      sampleFilesTree(),
		RootPath:  "/workspace/atlas",
		OpenFiles: openFiles,
		Document:  docs[active],
	}
	syncData := func() {
		data.OpenFiles = append([]string(nil), openFiles...)
		data.Document = docs[active]
	}
	opts := threadpanel.FilesOptions{
		Width:        760,
		ReduceMotion: true,
		OnSelectFile: func(p string) {
			found := false
			for _, cur := range openFiles {
				if cur == p {
					found = true
					break
				}
			}
			if !found {
				openFiles = append(openFiles, p)
			}
			active = p
			syncData()
		},
		OnCloseFile: func(p string) {
			var next []string
			for _, cur := range openFiles {
				if cur != p {
					next = append(next, cur)
				}
			}
			openFiles = next
			syncData()
		},
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	// Default (PreviewTab OFF): clicking guide.md then notes.md keeps all 3 normal tabs open.
	if err := tt.Click("guide.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("notes.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(openFiles) != 3 || state.PreviewPath != "" {
		t.Fatalf("with PreviewTab OFF expected 3 pinned tabs and empty PreviewPath, got open=%v preview=%q", openFiles, state.PreviewPath)
	}

	// Reset to [README.md], enable PreviewTab via options menu.
	openFiles = []string{"README.md"}
	active = "README.md"
	syncData()
	tt.Frame()
	if err := tt.Click("File view options"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Preview tab"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !state.PreviewTab {
		t.Fatal("expected PreviewTab toggled ON via options menu")
	}

	// Single-clicking guide.md opens preview slot; single-clicking notes.md replaces guide.md.
	if err := tt.Click("guide.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if state.PreviewPath != "docs/guide.md" || len(openFiles) != 2 {
		t.Fatalf("expected docs/guide.md in preview slot, got open=%v preview=%q", openFiles, state.PreviewPath)
	}
	if err := tt.Click("notes.md"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if state.PreviewPath != "docs/notes.md" || len(openFiles) != 2 || openFiles[1] != "docs/notes.md" {
		t.Fatalf("expected notes.md to replace guide.md preview slot, got open=%v preview=%q", openFiles, state.PreviewPath)
	}

	// Editing the preview document pins it automatically.
	state.Markdown.Document().InsertText("pinned ")
	tt.Frame()
	if state.PreviewPath != "" {
		t.Fatalf("editing preview document should pin it, got PreviewPath=%q", state.PreviewPath)
	}
}

func TestFilesPanelCopyPathSubmenuAndShortcuts(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()
	data := threadpanel.FilesData{
		Tree:     sampleFilesTree(),
		RootPath: "/workspace/atlas",
		Document: &threadpanel.FileDocument{Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
	}
	var copied []string
	opts := threadpanel.FilesOptions{
		Width:        760,
		ReduceMotion: true,
		OnCopyPath:   func(v string) { copied = append(copied, v) },
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	tab, _ := tt.AccessByRole(ui.RoleTab, "guide.md")
	tt.ClickAt(ui.Point{X: tab.Bounds.X + tab.Bounds.W/2, Y: tab.Bounds.Y + tab.Bounds.H/2})
	tt.Frame()

	tt.Key(ui.Cmd|ui.Alt, ui.KeyC)
	tt.Frame()
	if tt.Clipboard() != "/workspace/atlas/docs/guide.md" {
		t.Fatalf("Cmd+Alt+C clipboard = %q, want /workspace/atlas/docs/guide.md", tt.Clipboard())
	}
	tt.Key(ui.Cmd|ui.Shift|ui.Alt, ui.KeyC)
	tt.Frame()
	if tt.Clipboard() != "docs/guide.md" {
		t.Fatalf("Cmd+Shift+Alt+C clipboard = %q, want docs/guide.md", tt.Clipboard())
	}

	// Row 2 displays the full absolute path and copies it on single left-click.
	if !tt.HasText("/workspace/atlas/docs/guide.md") {
		t.Fatalf("expected Row 2 to display full absolute path, got texts=%v", tt.Texts())
	}
	if err := tt.Click("/workspace/atlas/docs/guide.md"); err != nil {
		t.Fatalf("single-click Row 2 absolute path: %v", err)
	}
	tt.Frame()
	if tt.Clipboard() != "/workspace/atlas/docs/guide.md" {
		t.Fatalf("Row 2 click-to-copy = %q, want /workspace/atlas/docs/guide.md", tt.Clipboard())
	}

	// Row 2 full path right-click context menu: Copy > Absolute Path.
	if err := tt.RightClick("/workspace/atlas/docs/guide.md"); err != nil {
		t.Fatalf("right-click Row 2 path: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("open Row 2 Copy submenu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Absolute Path"); err != nil {
		t.Fatalf("click Row 2 Absolute Path: %v", err)
	}
	tt.Frame()
	if tt.Clipboard() != "/workspace/atlas/docs/guide.md" {
		t.Fatalf("Row 2 Copy > Absolute Path = %q", tt.Clipboard())
	}

	// Options menu Copy > File Name.
	if err := tt.Click("File view options"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("open options Copy submenu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("File Name"); err != nil {
		t.Fatalf("click options File Name: %v", err)
	}
	tt.Frame()
	if tt.Clipboard() != "guide.md" {
		t.Fatalf("options Copy > File Name = %q", tt.Clipboard())
	}

	// Empty RootPath falls back cleanly to relative path.
	data.RootPath = ""
	state.Refresh()
	tt.Frame()
	tt.ClickAt(ui.Point{X: tab.Bounds.X + tab.Bounds.W/2, Y: tab.Bounds.Y + tab.Bounds.H/2})
	tt.Frame()
	tt.Key(ui.Cmd|ui.Alt, ui.KeyC)
	tt.Frame()
	if tt.Clipboard() != "docs/guide.md" {
		t.Fatalf("empty RootPath fallback = %q, want docs/guide.md", tt.Clipboard())
	}
	if len(copied) != 6 {
		t.Fatalf("expected 6 OnCopyPath callbacks, got %d (%v)", len(copied), copied)
	}
}

func TestFilesPanelCmdWWithBatchCloseOnly(t *testing.T) {
	state := &threadpanel.FilesState{
		PreviewTab:  true,
		PreviewPath: "docs/guide.md",
	}
	defer state.Close()

	openFiles := []string{"README.md", "docs/guide.md"}
	data := threadpanel.FilesData{
		Tree:      sampleFilesTree(),
		OpenFiles: openFiles,
		Document:  &threadpanel.FileDocument{Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
	}
	var closed []string
	opts := threadpanel.FilesOptions{
		Width:        760,
		ReduceMotion: true,
		// Only OnCloseFiles (batch) is wired; OnCloseFile is intentionally nil.
		OnCloseFiles: func(paths []string) {
			closed = append([]string(nil), paths...)
		},
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")

	tab, ok := tt.AccessByRole(ui.RoleTab, "guide.md")
	if !ok {
		t.Fatal("missing guide.md tab")
	}
	tt.ClickAt(ui.Point{X: tab.Bounds.X + tab.Bounds.W/2, Y: tab.Bounds.Y + tab.Bounds.H/2})
	tt.Frame()

	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()

	if len(closed) != 1 || closed[0] != "docs/guide.md" {
		t.Fatalf("Cmd+W with OnCloseFiles-only closed = %v, want [docs/guide.md]", closed)
	}
	if state.PreviewPath != "" {
		t.Fatalf("Cmd+W did not clear PreviewPath, got %q", state.PreviewPath)
	}
}

func TestFilesPanelRTLSplitterStaysPhysicallyAligned(t *testing.T) {
	const panelW = float32(760)
	for _, tc := range []struct {
		name     string
		pos      threadpanel.FilesTreePosition
		wantSeam float32
		dragDX   float32 // physical drag delta that should widen the docked tree
		widenKey ui.Key
	}{
		{name: "left-docked", pos: threadpanel.FilesTreeLeft, wantSeam: 220, dragDX: 30, widenKey: ui.KeyRight},
		{name: "right-docked", pos: threadpanel.FilesTreeRight, wantSeam: panelW - 220, dragDX: -30, widenKey: ui.KeyLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &threadpanel.FilesState{}
			defer state.Close()
			prefs := threadpanel.FilesPrefs{
				TreePosition: tc.pos,
				TreeWidth:    220,
			}
			data := threadpanel.FilesData{
				Tree:      sampleFilesTree(),
				OpenFiles: []string{"README.md"},
				Document:  &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Hello\n"},
			}
			opts := threadpanel.FilesOptions{
				Width:        panelW,
				Prefs:        &prefs,
				ReduceMotion: true,
			}
			tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, int(panelW), 600, "en")
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()
			tt.Frame()

			splitter, ok := tt.AccessByRole(ui.RoleSplitter, "")
			if !ok {
				t.Fatal("missing docked files splitter in RTL")
			}
			cx := splitter.Bounds.X + splitter.Bounds.W/2
			cy := splitter.Bounds.Y + splitter.Bounds.H/2
			if math.Abs(float64(cx-tc.wantSeam)) > 1.5 {
				t.Fatalf("RTL %s splitter center=%.1f, want %.1f (bounds=%+v)", tc.name, cx, tc.wantSeam, splitter.Bounds)
			}

			// Dragging in the physical widening direction increases TreeWidth.
			tt.Press(ui.Point{X: cx, Y: cy}, 0)
			tt.MoveTo(ui.Point{X: cx + tc.dragDX, Y: cy})
			tt.Release(ui.Point{X: cx + tc.dragDX, Y: cy})
			tt.Frame()
			if math.Abs(float64(prefs.TreeWidth-250)) > 1 {
				t.Fatalf("RTL %s drag width=%.1f, want 250", tc.name, prefs.TreeWidth)
			}

			// Keyboard arrow in the physical widening direction increases TreeWidth further.
			splitter, _ = tt.AccessByRole(ui.RoleSplitter, "")
			beforeKey := prefs.TreeWidth
			tt.ClickAt(ui.Point{X: splitter.Bounds.X + splitter.Bounds.W/2, Y: splitter.Bounds.Y + splitter.Bounds.H/2})
			tt.Frame()
			tt.Key(0, tc.widenKey)
			tt.Frame()
			if prefs.TreeWidth <= beforeKey {
				t.Fatalf("RTL %s widen key did not increase TreeWidth: before=%.1f after=%.1f", tc.name, beforeKey, prefs.TreeWidth)
			}
		})
	}
}

func TestFilesPanelExplicitReduceMotionStopsLoadingTreeSpinner(t *testing.T) {
	makeTree := func() []*filetree.FileNode {
		return []*filetree.FileNode{
			{
				ID:        "dir-loading",
				Name:      "loading-dir",
				Path:      "loading-dir",
				Directory: true,
				Loading:   true,
			},
			{
				ID:   "readme",
				Name: "README.md",
				Path: "README.md",
			},
		}
	}

	// Control case: system ReduceMotion=false and host ReduceMotion=false spins.
	t.Run("animated-when-allowed", func(t *testing.T) {
		state := &threadpanel.FilesState{}
		defer state.Close()
		data := threadpanel.FilesData{
			RootPath: "/workspace/repo",
			Tree:     makeTree(),
			Document: &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Hello\n"},
		}
		opts := threadpanel.FilesOptions{
			Width:        760,
			ReduceMotion: false,
		}
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.FilesPanel(state, data, opts)
		}, 760, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		if !tt.FrameRequested() && tt.Timers() == 0 {
			t.Fatal("expected the loading directory spinner to schedule a repaint")
		}
		before := slices.Clone(tt.Image().Pix)
		tt.Advance(250 * time.Millisecond)
		if slices.Equal(before, tt.Image().Pix) {
			t.Fatal("loading indicator did not animate")
		}
	})

	// Explicit override: system ReduceMotion=false, host ReduceMotion=true must not spin.
	t.Run("static-when-host-reduces-motion", func(t *testing.T) {
		state := &threadpanel.FilesState{}
		defer state.Close()
		data := threadpanel.FilesData{
			RootPath: "/workspace/repo",
			Tree:     makeTree(),
			Document: &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Hello\n"},
		}
		opts := threadpanel.FilesOptions{
			Width:        760,
			ReduceMotion: true,
		}
		builds := 0
		tt := panelTester(t, func() {
			builds++
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.FilesPanel(state, data, opts)
		}, 760, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		if tt.FrameRequested() {
			t.Fatal("expected zero pending animation frames when FilesOptions.ReduceMotion is true")
		}
		before := builds
		tt.Advance(250 * time.Millisecond)
		if builds != before {
			t.Fatalf("unexpected animation rebuilds under explicit ReduceMotion: %d", builds-before)
		}
	})
}

func makeLargeFilesTree(dirCount, filesPerDir int) ([]*filetree.FileNode, *filetree.FileNode) {
	dirs := make([]*filetree.FileNode, 0, dirCount)
	var deepLeaf *filetree.FileNode
	for d := range dirCount {
		dirPath := fmt.Sprintf("pkg/mod_%03d", d)
		children := make([]*filetree.FileNode, 0, filesPerDir)
		for f := range filesPerDir {
			filePath := fmt.Sprintf("%s/file_%03d.go", dirPath, f)
			node := &filetree.FileNode{
				ID:     filePath,
				Name:   fmt.Sprintf("file_%03d.go", f),
				Path:   filePath,
				Loaded: true,
			}
			children = append(children, node)
			if d == dirCount-1 && f == filesPerDir-1 {
				deepLeaf = node
			}
		}
		dirs = append(dirs, &filetree.FileNode{
			ID:        dirPath,
			Name:      fmt.Sprintf("mod_%03d", d),
			Path:      dirPath,
			Directory: true,
			Loaded:    true,
			Expanded:  d == 0,
			Children:  children,
		})
	}
	root := &filetree.FileNode{
		ID:        "pkg",
		Name:      "pkg",
		Path:      "pkg",
		Directory: true,
		Loaded:    true,
		Expanded:  true,
		Children:  dirs,
	}
	return []*filetree.FileNode{root}, deepLeaf
}

func TestFilesPanelLargeTreeInPlaceMutationDetected(t *testing.T) {
	// 1 root + 99 directories + 9,900 files = 10,000 nodes.
	tree, deepLeaf := makeLargeFilesTree(99, 100)
	state := &threadpanel.FilesState{}
	defer state.Close()
	prefs := threadpanel.FilesPrefs{}
	data := threadpanel.FilesData{
		RootPath: "/workspace/large",
		Tree:     tree,
		Document: &threadpanel.FileDocument{Path: "pkg/mod_000/file_000.go", Revision: "r1", Content: "package mod000\n"},
	}
	opts := threadpanel.FilesOptions{
		Prefs:        &prefs,
		Width:        760,
		ReduceMotion: true,
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 760, 600, "en")
	// Warm hit frame.
	tt.Frame()

	// Mutate the deepest leaf in place without changing slice headers or pointers.
	deepLeaf.Modified = true
	deepLeaf.Status = "M"
	deepLeaf.Name = "mutated_leaf.go"
	state.Refresh()
	tt.Frame()

	// Assert the synced public tree updated immediately before toggling any filter.
	var findNode func([]*filetree.FileNode, string) *filetree.FileNode
	findNode = func(nodes []*filetree.FileNode, id string) *filetree.FileNode {
		for _, n := range nodes {
			if n == nil {
				continue
			}
			if n.ID == id {
				return n
			}
			if found := findNode(n.Children, id); found != nil {
				return found
			}
		}
		return nil
	}
	synced := findNode(state.Tree.Nodes, deepLeaf.ID)
	if synced == nil {
		t.Fatalf("missing mutated leaf %q in state.Tree.Nodes", deepLeaf.ID)
	}
	if synced.Name != "mutated_leaf.go" || !synced.Modified || synced.Status != "M" {
		t.Fatalf("in-place mutation not reflected after Frame(): name=%q modified=%v status=%q",
			synced.Name, synced.Modified, synced.Status)
	}

	// Separately verify the changed-only filter surfaces the updated leaf.
	prefs.FilterChangedOnly = true
	state.Refresh()
	tt.Frame()
	if !tt.HasText("mutated_leaf.go") {
		t.Fatal("changed-only filter did not display mutated leaf")
	}
}

func TestFilesPanelTreeSigDetectsEffectiveParentChange(t *testing.T) {
	cases := []struct {
		name         string
		initialChild func(a, b *filetree.FileNode) *filetree.FileNode
	}{
		{
			name:         "self-cycle-to-child",
			initialChild: func(a, _ *filetree.FileNode) *filetree.FileNode { return a },
		},
		{
			name:         "nil-child-to-child",
			initialChild: func(_, _ *filetree.FileNode) *filetree.FileNode { return nil },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			nodeA := &filetree.FileNode{
				ID:        "dir-a",
				Name:      "dir-a",
				Path:      "dir-a",
				Directory: true,
				Loaded:    true,
				Expanded:  true,
			}
			nodeB := &filetree.FileNode{
				ID:     "leaf-b",
				Name:   "leaf.go",
				Path:   "leaf.go",
				Loaded: true,
			}
			nodeA.Children = []*filetree.FileNode{tc.initialChild(nodeA, nodeB)}

			state := &threadpanel.FilesState{}
			defer state.Close()
			prefs := threadpanel.FilesPrefs{}
			data := threadpanel.FilesData{
				RootPath: "/workspace/repo",
				Tree:     []*filetree.FileNode{nodeA, nodeB},
				Document: &threadpanel.FileDocument{Path: "leaf.go", Revision: "r1", Content: "package main\n"},
			}
			opts := threadpanel.FilesOptions{
				Prefs:        &prefs,
				Width:        760,
				ReduceMotion: true,
			}
			tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 760, 560, "en")

			// Initial projection: nodeB is at root alongside nodeA (nodeA has 0 cloned children).
			if len(state.Tree.Nodes) != 2 || len(state.Tree.Nodes[0].Children) != 0 {
				t.Fatalf("unexpected initial projection: roots=%d dirA.children=%d",
					len(state.Tree.Nodes), len(state.Tree.Nodes[0].Children))
			}

			// Reparent nodeB under nodeA while keeping root slice [nodeA, nodeB]
			// and childCount [1, 0] unchanged.
			nodeA.Children[0] = nodeB
			state.Refresh()
			tt.Frame()

			if len(state.Tree.Nodes) != 1 || len(state.Tree.Nodes[0].Children) != 1 || state.Tree.Nodes[0].Children[0].ID != "leaf-b" {
				t.Fatalf("effective parent change was missed by warm-hit signature: roots=%d dirA.children=%d",
					len(state.Tree.Nodes), len(state.Tree.Nodes[0].Children))
			}
		})
	}
}

func TestFilesPanelHeaderPathMenuClosesOnSourceAndRootSwap(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()

	data := threadpanel.FilesData{
		RootPath: "/workspace/root-a",
		Tree:     sampleFilesTree(),
		Document: &threadpanel.FileDocument{Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
	}
	var copied []string
	opts := threadpanel.FilesOptions{
		Width:        760,
		ReduceMotion: true,
		OnCopyPath:   func(v string) { copied = append(copied, v) },
		OnOpenInTab:  func(string) {},
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 760, 560, "en")

	// 1. Open right-click path menu on doc A, then switch to doc B: menu must close cleanly.
	if err := tt.RightClick("/workspace/root-a/docs/guide.md"); err != nil {
		t.Fatalf("right-click doc A path: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Open in Tab"); !ok {
		t.Fatal("expected path context menu open for doc A")
	}
	data.Document = &threadpanel.FileDocument{Path: "README.md", Revision: "r1", Content: "# Readme\n"}
	state.Refresh()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Open in Tab"); ok {
		t.Fatal("switching document must dismiss open path context menu")
	}

	// 2. Open right-click path menu on README.md under root-a, then swap RootPath to root-b
	// while keeping identical relative Document.Path: menu must close cleanly.
	if err := tt.RightClick("/workspace/root-a/README.md"); err != nil {
		t.Fatalf("right-click README.md path: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Open in Tab"); !ok {
		t.Fatal("expected path context menu open for root-a README.md")
	}
	data.RootPath = "/workspace/root-b"
	state.Refresh()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Open in Tab"); ok {
		t.Fatal("swapping workspace RootPath with identical relative Document.Path must dismiss open path context menu")
	}
	if len(copied) != 0 {
		t.Fatalf("unexpected OnCopyPath calls: %v", copied)
	}
}

func TestFilesPanelHeaderPathClickCopyNotifiesOnlyOnSuccess(t *testing.T) {
	state := &threadpanel.FilesState{}
	defer state.Close()

	data := threadpanel.FilesData{
		RootPath: "/workspace/demo",
		Tree:     sampleFilesTree(),
		Document: &threadpanel.FileDocument{Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
	}
	var copied []string
	opts := threadpanel.FilesOptions{
		Width:        760,
		ReduceMotion: true,
		OnCopyPath:   func(v string) { copied = append(copied, v) },
	}
	tt := newFilesTester(t, state, &data, &opts, theme.AppearanceDark, 760, 560, "en")

	// Refused clipboard write must not fire OnCopyPath.
	tt.FailClipboard(errors.New("clipboard refused"))
	if err := tt.Click("/workspace/demo/docs/guide.md"); err != nil {
		t.Fatalf("click header path with failing clipboard: %v", err)
	}
	tt.Frame()
	if len(copied) != 0 {
		t.Fatalf("OnCopyPath fired on refused clipboard write: %v", copied)
	}

	// Retry once clipboard succeeds fires OnCopyPath once with resolved absolute path.
	tt.FailClipboard(nil)
	if err := tt.Click("/workspace/demo/docs/guide.md"); err != nil {
		t.Fatalf("retry header path copy: %v", err)
	}
	tt.Frame()
	if len(copied) != 1 || copied[0] != "/workspace/demo/docs/guide.md" {
		t.Fatalf("OnCopyPath after retry = %v, want [/workspace/demo/docs/guide.md]", copied)
	}
	if got := tt.Clipboard(); got != "/workspace/demo/docs/guide.md" {
		t.Fatalf("clipboard = %q, want /workspace/demo/docs/guide.md", got)
	}
}
