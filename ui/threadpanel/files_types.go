package threadpanel

import (
	"path"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	filesHeaderRowHeight   float32 = 34
	filesDockedTreeWidth   float32 = 220
	filesTreeMinWidth      float32 = 168
	filesTreeMaxWidth      float32 = 360
	filesViewerMinWidth    float32 = 240
	filesTabMinWidth       float32 = 64
	filesTabMaxWidth       float32 = 168
	filesTabGap            float32 = 2
	filesTabOverflowBtnW   float32 = 26
	filesCompactSwitchW    float32 = 420
	filesDefaultViewerH    float32 = 420
	filesMinViewerH        float32 = 120
	filesAutoSaveDelay             = 3 * theme.DurationSlow
	filesFilterModeAll             = "all"
	filesFilterModeChanged         = "changed"
)

// FilesTreePosition selects which side of FilesPanel (or ChangesPanel) hosts
// the docked directory tree or file index. The zero value is FilesTreeRight.
type FilesTreePosition uint8

const (
	// FilesTreeRight places the directory tree on the right side of the viewer.
	FilesTreeRight FilesTreePosition = 0
	// FilesTreeLeft places the directory tree on the left side of the viewer.
	FilesTreeLeft FilesTreePosition = 1
)

// FilesEditorPrefs stores live presentation preferences shared by the embedded
// CodeEditor and MarkdownEditor source view inside FilesPanel. On first build
// of a zero-value FilesState, defaults initialize to SoftWrap: true,
// LineNumbers: true, IndentGuides: true, ShowWhitespace: false, and TabSize: 0
// (automatic language default).
type FilesEditorPrefs struct {
	// SoftWrap wraps long lines at the viewport width.
	SoftWrap bool
	// LineNumbers toggles gutter line numbers.
	LineNumbers bool
	// IndentGuides toggles vertical indentation guide hairlines.
	IndentGuides bool
	// ShowWhitespace renders spaces and tabs across the entire buffer instead of
	// only inside selections.
	ShowWhitespace bool
	// TabSize overrides tab/indentation width (0 selects language default;
	// supported explicit values are 2, 4, and 8).
	TabSize int

	inited bool
}

// FileKind classifies how FilesPanel presents a FileDocument inside its viewer
// or editor pane. The zero value (FileKindAuto) infers the kind from the file
// path extension.
type FileKind uint8

const (
	// FileKindAuto infers the document presentation kind from the path extension.
	FileKindAuto FileKind = iota
	// FileKindMarkdown renders the document in ui/markdowneditor.
	FileKindMarkdown
	// FileKindCode renders the document in ui/codeeditor.
	FileKindCode
	// FileKindImage renders a decoded image preview with an optional source toggle.
	FileKindImage
	// FileKindHTML renders an optional host HTML preview slot with a source toggle.
	FileKindHTML
	// FileKindBinary renders a non-editable binary file notice card.
	FileKindBinary
)

// ResolveFileKind resolves kind for path, returning explicit non-auto kinds
// unchanged and otherwise inferring FileKind from the lowercase file extension.
func ResolveFileKind(filePath string, kind FileKind) FileKind {
	switch kind {
	case FileKindMarkdown, FileKindCode, FileKindImage, FileKindHTML, FileKindBinary:
		return kind
	}
	base := pathcore.LiteralBase(filePath)
	ext := strings.ToLower(path.Ext(base))
	switch ext {
	case ".md", ".markdown", ".mdx":
		return FileKindMarkdown
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg":
		return FileKindImage
	case ".html", ".htm":
		return FileKindHTML
	default:
		return FileKindCode
	}
}

func resolveDocumentKind(doc *FileDocument) FileKind {
	if doc == nil {
		return FileKindAuto
	}
	if doc.Binary {
		return FileKindBinary
	}
	return ResolveFileKind(doc.Path, doc.Kind)
}

func supportsDualPreviewSource(doc *FileDocument, kind FileKind) bool {
	if doc == nil || doc.Loading || doc.Error != "" || doc.TooLarge || doc.Binary {
		return false
	}
	switch kind {
	case FileKindHTML:
		return doc.Content != ""
	case FileKindImage:
		return doc.Content != ""
	default:
		return false
	}
}

func isPreviewableKind(kind FileKind) bool {
	return kind == FileKindImage || kind == FileKindHTML
}

// FileDocument holds the caller-supplied snapshot for the currently open file
// inside FilesPanel. All fields are host facts; FilesPanel performs no I/O.
type FileDocument struct {
	// Path is the literal workspace path displayed in the header and reported in callbacks.
	Path string
	// Revision identifies the current content version. Updating Revision (or Path)
	// reloads the internal Markdown or Code editor buffers; leaving both unchanged
	// preserves in-progress edits and undo history across repaints.
	Revision string
	// Content holds the UTF-8 document text for Markdown, Code, HTML, or text-backed
	// image files (such as SVG).
	Content string
	// Language optionally names the syntax language for CodeEditor; when empty,
	// language is inferred from Path.
	Language string
	// SizeLabel optionally supplies a formatted file size string (for example "48 KB").
	SizeLabel string
	// ImageCaption optionally supplies a caption beneath image previews.
	ImageCaption string
	// ImageMetadata optionally supplies dimensions or format details beneath image previews.
	ImageMetadata string
	// Error displays an inline error state when non-empty.
	Error string
	// Kind selects or overrides the presentation mode; FileKindAuto infers from Path.
	Kind FileKind
	// Image supplies decoded image content (*ui.Bitmap or *ui.SVG) for FileKindImage.
	Image ui.ImageSource
	// ReadOnly prevents editing this document even when FilesOptions.ReadOnly is false.
	ReadOnly bool
	// Binary marks the document as non-text binary data (resolved as FileKindBinary).
	Binary bool
	// TooLarge renders a calm guardrail card instead of mounting an inline editor.
	TooLarge bool
	// Loading displays an inline loading indicator while the host fetches content.
	Loading bool
	// RenderPreview optionally renders a host-owned preview inside the viewer body
	// when preview mode is active for FileKindHTML.
	RenderPreview func(*ui.Context)
}

// FilesData supplies the immutable directory tree snapshot and active file
// document rendered by FilesPanel.
type FilesData struct {
	// Tree holds the caller-owned root directory and file nodes. FilesPanel never
	// mutates caller nodes when projecting search or changed-only filters.
	Tree []*filetree.FileNode
	// RootPath optionally records the literal workspace root path for Tree.CWD and Ref.Root.
	RootPath string
	// ChangedCount optionally overrides the changed-file count displayed in the
	// directory tree filter. When <= 0, FilesPanel counts unique changed file leaves in Tree.
	ChangedCount int
	// OpenFiles optionally lists open workspace-relative file paths displayed as
	// Row 1 tabs. When empty and Document is non-nil, [Document.Path] is treated
	// as the single open tab so existing callers keep working seamlessly.
	OpenFiles []string
	// Document holds the active file snapshot, or nil when no file is open.
	Document *FileDocument
}

// FilesState retains caller-owned interactive state for one mounted FilesPanel.
// Its zero value is ready to use; keep one instance per mounted panel and
// window, and call Close when discarding it. Do not copy after first use.
type FilesState struct {
	// Tree retains virtualized outline state, search query, expansion, and reads.
	Tree filetree.State
	// SelectedPath records the literal path of the most recently selected file.
	SelectedPath string
	// TreeOpen reflects whether the directory tree (docked when wide, full-pane
	// inline swap when narrow) is currently visible. When nil, wide layouts
	// default to true and narrow layouts default to false; dragging wide ->
	// narrow -> wide preserves the user's wide docked preference.
	TreeOpen *bool
	// TreeWidth stores the preferred docked directory tree width in DIPs. Zero
	// defaults to 220 DIPs, clamped to [168, min(360, panelWidth-240)].
	TreeWidth float32
	// TreePosition places the docked directory tree on FilesTreeRight (default)
	// or FilesTreeLeft.
	TreePosition FilesTreePosition
	// PreviewTab enables single-slot preview tab reuse when true. The zero value
	// is false (single-clicking a file in the tree opens a normal persistent tab).
	// When true, single-clicking a tree file replaces the single italic preview
	// slot until pinned by double-clicking, pressing Enter, or editing the file.
	PreviewTab bool
	// PreviewPath identifies the currently unpinned preview tab path when
	// PreviewTab is true. Cleared automatically when pinned, closed, or when
	// PreviewTab is turned off.
	PreviewPath string
	// AutoSave schedules a debounced OnSave callback after edits when true, the
	// active document is writable, and FilesOptions.OnSave is non-nil.
	AutoSave bool
	// EditorPrefs retains live source/code editor view preferences applied to
	// both Code and Markdown.SourceState() on every build.
	EditorPrefs FilesEditorPrefs
	// FilterChangedOnly limits the projected directory tree to nodes carrying
	// Modified or ContainsChanges without mutating FilesData.Tree.
	FilterChangedOnly bool
	// PreviewMode toggles between visual preview (true) and raw source editing
	// (false) for previewable documents (FileKindHTML and text-backed FileKindImage).
	// It resets to true automatically when switching to a different previewable path.
	PreviewMode bool
	// Markdown retains the embedded MarkdownEditor state for FileKindMarkdown documents.
	Markdown markdowneditor.State
	// Code retains the embedded native editor state for FileKindCode and source views.
	Code editor.State
	// ImageViewer retains modal lightbox state for FileKindImage previews.
	ImageViewer imageviewer.State
	// Scroll retains scroll position for non-editor preview surfaces.
	Scroll ui.ScrollState

	rootHandle        ui.Handle
	viewerHandle      ui.Handle
	dockedTreeHandle  ui.Handle
	treeToggleHandle  ui.Handle
	treeDividerHandle ui.Handle
	searchHandle      ui.Handle
	tabStripHandle    ui.Handle
	lastPanelW        float32
	lastViewerH       float32
	lastViewerW       float32
	lastTabStripW     float32

	lastWide             bool
	hasLastWide          bool
	userWantsTree        bool
	hasUserWantsTree     bool
	narrowTreeView       bool
	lastSyncedTreeOpen   bool
	narrowTreeJustOpened bool
	wasEmptyDoc          bool
	hasWasEmptyDoc       bool
	treeFocusPending     bool
	focusSearchPending   bool
	optionsMenuOpen      bool
	overflowMenuOpen     bool
	pathMenuOpen         bool
	tabMenuOpen          map[string]*bool
	treeMenuChecked      bool
	mdModeSel            string
	dualModeSel          string

	autoSavePending     bool
	autoSavePath        string
	autoSaveKind        FileKind
	autoSaveReadOnly    bool
	autoSaveDue         time.Time
	lastAutoSaveEnabled bool

	treeFilterMode     string
	syncedRootPath     string
	syncedTreeFilter   bool
	syncedTreeSig      []filesTreeSig
	syncedChangedCount int
	syncedPathIndex    map[string]*filetree.FileNode
	savedExpanded      map[string]bool
	hasSyncedTree      bool

	lastDocPath      string
	hasLastDocPath   bool
	mdSyncedKey      filesDocSyncKey
	hasMDSynced      bool
	codeSyncedKey    filesDocSyncKey
	hasCodeSynced    bool
	lastCodeBuf      *editor.Buffer
	lastCodeVer      uint64
	lastImagePath    string
	hasLastImageRev  bool
	seenRevealSeq    uint64
	appliedRevealSeq uint64
}

// FilesOptions configures layout width, read-only behavior, syntax styling,
// motion reduction, and host callbacks for FilesPanel.
type FilesOptions struct {
	// Width overrides the measured panel width in DIPs when finite and positive.
	// Widths >= WideSplitThreshold render a wide 2-column split (viewer + docked
	// 220-DIP tree) below the 2-row header; narrower widths show the viewer and
	// swap the body to a full-width inline tree when toggled.
	Width float32
	// Label overrides the accessible group label; defaults to the localized Files title.
	Label string
	// ReadOnly disables editing across Markdown, Code, and file tree structural actions.
	ReadOnly bool
	// ReduceMotion disables optional animations in addition to system reduced motion.
	ReduceMotion bool
	// RevealHighlight optionally plays a one-shot soft reveal sweep across the
	// active file row in the embedded FileTree whenever RevealSeq advances while
	// the tree pane is visible. The zero value is false.
	RevealHighlight bool
	// RevealSeq advances to expand loaded collapsed ancestors and scroll the
	// active file row into view inside the embedded FileTree when the tree pane
	// is visible. It never opens a closed overlay drawer, clears user filters, or
	// steals keyboard focus.
	RevealSeq uint64
	// CodeStyle selects the syntax palette shared by embedded MarkdownEditor and CodeEditor.
	CodeStyle codeblock.CodeStyle
	// ColorMode pins light or dark syntax styling when non-zero.
	ColorMode codeblock.CodeColorMode
	// OnSelectFile reports when the user activates a non-directory file in the
	// tree or selects an open file tab.
	OnSelectFile func(path string)
	// OnCloseFile reports when the user closes a single open file tab (via its
	// close button, middle-click, Ctrl/Cmd+W, tab context menu, or preview-slot
	// replacement).
	OnCloseFile func(path string)
	// OnCloseFiles optionally handles batch tab close actions (Close Others,
	// Close to Right, Close All). When nil, FilesPanel falls back to looping
	// OnCloseFile.
	OnCloseFiles func(paths []string)
	// OnCopyPath optionally runs after FilesPanel copies a path or file name to
	// the clipboard via menu action or keyboard shortcut.
	OnCopyPath func(value string)
	// OnOpenInTab renders the compact header promote button when non-nil and reports
	// a user request to open path in a main workspace tab.
	OnOpenInTab func(path string)
	// OnChange reports user edits to Markdown or Code documents with the current text.
	OnChange func(path, content string)
	// OnSave reports a save intent for editable Markdown or Code documents.
	OnSave func(path, content string)
	// OnReadDir forwards lazy directory expansion requests from the embedded FileTree.
	OnReadDir func(filetree.FileTreeRead)
	// OnRefresh forwards refresh requests from the embedded FileTree.
	OnRefresh func(filetree.FileRef)
	// OnTreeAction forwards create, rename, delete, or move intents from the embedded FileTree.
	OnTreeAction func(filetree.FileTreeActionRequest)
}

type filesDocSyncKey struct {
	path     string
	revision string
	kind     FileKind
}

type filesTreeSig struct {
	id              string
	name            string
	path            string
	ref             filetree.FileRef
	icon            *ui.SVG
	directory       bool
	loaded          bool
	loading         bool
	partial         bool
	modified        bool
	containsChanges bool
	ignored         bool
	readOnly        bool
	status          string
	statusLabel     string
	statusTone      filetree.FileTreeStatusTone
	errText         string
	linkTarget      string
	childCount      int
}

// Close dismisses open overlays, cancels pending directory reads on Tree, and
// closes nested Markdown and ImageViewer state. It is idempotent and safe to
// call on a nil or zero-value FilesState.
func (s *FilesState) Close() {
	if s == nil {
		return
	}
	s.Tree.CancelReads()
	s.Markdown.Close()
	s.ImageViewer.Close()
	s.narrowTreeView = false
	s.narrowTreeJustOpened = false
	s.treeFocusPending = false
	s.focusSearchPending = false
	s.optionsMenuOpen = false
	s.overflowMenuOpen = false
	s.pathMenuOpen = false
	clear(s.tabMenuOpen)
	s.cancelAutoSave()
	if s.hasLastWide && !s.lastWide && s.TreeOpen != nil {
		*s.TreeOpen = false
		s.lastSyncedTreeOpen = false
	}
}

func (s *FilesState) tabMenuFlag(filePath string) *bool {
	if s.tabMenuOpen == nil {
		s.tabMenuOpen = make(map[string]*bool)
	}
	flag := s.tabMenuOpen[filePath]
	if flag == nil {
		b := false
		flag = &b
		s.tabMenuOpen[filePath] = flag
	}
	return flag
}

func (s *FilesState) pruneTabMenus(openFiles []string) {
	if len(s.tabMenuOpen) == 0 {
		return
	}
	if len(openFiles) == 0 {
		clear(s.tabMenuOpen)
		return
	}
	live := make(map[string]bool, len(openFiles))
	for _, p := range openFiles {
		live[p] = true
	}
	for p := range s.tabMenuOpen {
		if !live[p] {
			delete(s.tabMenuOpen, p)
		}
	}
}

func normalizeFilesTabSize(size int) int {
	switch size {
	case 2, 4, 8:
		return size
	default:
		return 0
	}
}

func (s *FilesState) ensureEditorPrefs() {
	if s.EditorPrefs.inited {
		return
	}
	if !s.EditorPrefs.SoftWrap && !s.EditorPrefs.LineNumbers && !s.EditorPrefs.IndentGuides {
		s.EditorPrefs.SoftWrap = true
		s.EditorPrefs.LineNumbers = true
		s.EditorPrefs.IndentGuides = true
	}
	s.EditorPrefs.TabSize = normalizeFilesTabSize(s.EditorPrefs.TabSize)
	s.EditorPrefs.inited = true
}

func (s *FilesState) applyEditorPrefs() {
	s.ensureEditorPrefs()
	applyEditorStatePrefs(&s.Code, s.EditorPrefs)
	applyEditorStatePrefs(s.Markdown.SourceState(), s.EditorPrefs)
}

func applyEditorStatePrefs(ed *editor.State, p FilesEditorPrefs) {
	if ed == nil {
		return
	}
	ed.SoftWrap = p.SoftWrap
	if p.LineNumbers {
		ed.LineNumbers = editor.LineNumbersOn
	} else {
		ed.LineNumbers = editor.LineNumbersOff
	}
	ed.NoIndentGuides = !p.IndentGuides
	if p.ShowWhitespace {
		ed.Whitespace = editor.WhitespaceAll
	} else {
		ed.Whitespace = editor.WhitespaceSelection
	}
	ed.TabSize = normalizeFilesTabSize(p.TabSize)
}

func (s *FilesState) cancelAutoSave() {
	s.autoSavePending = false
	s.autoSavePath = ""
	s.autoSaveKind = FileKindAuto
	s.autoSaveReadOnly = false
	s.autoSaveDue = time.Time{}
}

func (s *FilesState) scheduleAutoSave(c *ui.Context, docPath string, kind FileKind, dirty, readOnly bool) {
	if !s.AutoSave || readOnly || docPath == "" || !dirty {
		s.cancelAutoSave()
		return
	}
	s.autoSavePending = true
	s.autoSavePath = docPath
	s.autoSaveKind = kind
	s.autoSaveReadOnly = false
	s.autoSaveDue = c.Now().Add(filesAutoSaveDelay)
	c.After(filesAutoSaveDelay)
}

func (s *FilesState) pendingAutoSaveContent() (string, bool) {
	if !s.autoSavePending || s.autoSavePath == "" || s.autoSaveReadOnly {
		return "", false
	}
	if s.autoSaveKind == FileKindMarkdown {
		if s.hasMDSynced && s.mdSyncedKey.path == s.autoSavePath && s.Markdown.Dirty() {
			return s.Markdown.Markdown(), true
		}
		return "", false
	}
	if s.hasCodeSynced && s.codeSyncedKey.path == s.autoSavePath && s.Code.Buffer != nil && s.Code.Buffer.Modified() {
		return s.Code.Buffer.String(), true
	}
	return "", false
}

func resolveDockedTreeWidth(state *FilesState, panelWidth float32) (shown, minW, maxW float32) {
	minW = filesTreeMinWidth
	maxW = min(filesTreeMaxWidth, panelWidth-filesViewerMinWidth)
	if maxW < minW {
		maxW = minW
	}
	pref := state.TreeWidth
	if !isFinitePositive(pref) {
		pref = filesDockedTreeWidth
	}
	shown = min(maxW, max(minW, pref))
	return shown, minW, maxW
}

func (s *FilesState) effectiveTreeOpen(wide bool) bool {
	if wide {
		if !s.hasUserWantsTree {
			return true
		}
		return s.userWantsTree
	}
	return s.narrowTreeView
}

func (s *FilesState) syncTreeOpen(wide bool) bool {
	if s.TreeOpen == nil {
		if !s.hasUserWantsTree {
			s.userWantsTree = true
			s.hasUserWantsTree = true
		}
		if !wide {
			s.narrowTreeView = false
		}
		open := s.effectiveTreeOpen(wide)
		s.TreeOpen = &open
		s.lastSyncedTreeOpen = open
		s.lastWide = wide
		s.hasLastWide = true
		return open
	}
	if !s.hasLastWide {
		if wide {
			s.userWantsTree = *s.TreeOpen
			s.hasUserWantsTree = true
			s.narrowTreeView = false
		} else {
			if !s.hasUserWantsTree {
				s.userWantsTree = true
				s.hasUserWantsTree = true
			}
			s.narrowTreeView = *s.TreeOpen
		}
		s.lastSyncedTreeOpen = *s.TreeOpen
		s.lastWide = wide
		s.hasLastWide = true
		return *s.TreeOpen
	}
	if *s.TreeOpen != s.lastSyncedTreeOpen {
		if wide {
			s.userWantsTree = *s.TreeOpen
			s.hasUserWantsTree = true
			s.narrowTreeView = false
		} else {
			s.narrowTreeView = *s.TreeOpen
		}
		s.lastSyncedTreeOpen = *s.TreeOpen
		s.lastWide = wide
		return *s.TreeOpen
	}
	if s.lastWide != wide {
		s.lastWide = wide
		s.narrowTreeView = false
		s.narrowTreeJustOpened = false
		open := s.effectiveTreeOpen(wide)
		*s.TreeOpen = open
		s.lastSyncedTreeOpen = open
		return open
	}
	open := s.effectiveTreeOpen(wide)
	*s.TreeOpen = open
	s.lastSyncedTreeOpen = open
	return open
}

func (s *FilesState) setTreeOpen(open, wide bool) {
	if wide {
		s.userWantsTree = open
		s.hasUserWantsTree = true
		s.narrowTreeView = false
	} else {
		s.narrowTreeView = open
	}
	if s.TreeOpen == nil {
		v := open
		s.TreeOpen = &v
	} else {
		*s.TreeOpen = open
	}
	s.lastSyncedTreeOpen = open
}

func syncFilesDocument(state *FilesState, doc *FileDocument) FileKind {
	if doc == nil {
		if state.hasLastImageRev {
			state.ImageViewer.Close()
			state.hasLastImageRev = false
			state.lastImagePath = ""
		}
		state.hasLastDocPath = false
		state.lastDocPath = ""
		state.hasMDSynced = false
		state.mdSyncedKey = filesDocSyncKey{}
		state.hasCodeSynced = false
		state.codeSyncedKey = filesDocSyncKey{}
		return FileKindAuto
	}
	kind := resolveDocumentKind(doc)
	if !state.hasLastDocPath || state.lastDocPath != doc.Path {
		if state.hasLastImageRev && state.lastImagePath != doc.Path {
			state.ImageViewer.Close()
		}
		state.hasMDSynced = false
		state.mdSyncedKey = filesDocSyncKey{}
		state.hasCodeSynced = false
		state.codeSyncedKey = filesDocSyncKey{}
		state.lastDocPath = doc.Path
		state.hasLastDocPath = true
		if isPreviewableKind(kind) {
			state.PreviewMode = true
		} else {
			state.PreviewMode = false
		}
	}
	if kind != FileKindImage || !state.PreviewMode || doc.Loading || doc.Error != "" || doc.TooLarge {
		if state.hasLastImageRev {
			state.ImageViewer.Close()
			state.hasLastImageRev = false
		}
	} else {
		state.lastImagePath = doc.Path
		state.hasLastImageRev = true
	}
	if doc.Loading || doc.Error != "" || doc.TooLarge || kind == FileKindBinary {
		return kind
	}

	key := filesDocSyncKey{
		path:     doc.Path,
		revision: doc.Revision,
		kind:     kind,
	}
	if kind == FileKindMarkdown {
		if !state.hasMDSynced || state.mdSyncedKey != key {
			state.Markdown.SetMarkdown(doc.Content)
			state.mdSyncedKey = key
			state.hasMDSynced = true
		}
		return kind
	}
	if showsCodeEditor(doc, kind, state.PreviewMode) {
		ensureFilesCodeBuffer(state, doc, key)
	}
	return kind
}

func showsCodeEditor(doc *FileDocument, kind FileKind, previewMode bool) bool {
	if doc == nil || doc.Loading || doc.Error != "" || doc.TooLarge || doc.Binary {
		return false
	}
	if kind == FileKindCode {
		return true
	}
	return (kind == FileKindHTML || kind == FileKindImage) && !previewMode && doc.Content != ""
}

func ensureFilesCodeBuffer(state *FilesState, doc *FileDocument, key filesDocSyncKey) {
	if state.hasCodeSynced && state.codeSyncedKey == key && state.Code.Buffer != nil {
		return
	}
	buf := editor.NewBuffer(doc.Content)
	if lang := resolveCodeLanguage(doc.Path, doc.Language); lang != nil {
		buf.SetLanguage(lang)
	}
	buf.MarkSaved()
	state.Code.Buffer = buf
	state.codeSyncedKey = key
	state.hasCodeSynced = true
	state.lastCodeBuf = buf
	state.lastCodeVer = buf.Version()
}

func resolveCodeLanguage(filePath, explicit string) *editor.Language {
	if explicit != "" {
		if lang := editor.LanguageNamed(explicit); lang != nil {
			return lang
		}
	}
	if filePath != "" {
		if lang := editor.LanguageFor(filePath); lang != nil {
			return lang
		}
		if strings.EqualFold(path.Ext(pathcore.LiteralBase(filePath)), ".svg") {
			if lang := editor.LanguageNamed("xml"); lang != nil {
				return lang
			}
			return editor.LanguageNamed("html")
		}
	}
	return nil
}

func filesDocDirty(state *FilesState, doc *FileDocument, kind FileKind, readOnly bool) bool {
	if state == nil || doc == nil || readOnly || doc.Loading || doc.Error != "" || doc.TooLarge || doc.Binary {
		return false
	}
	if kind == FileKindMarkdown {
		return state.Markdown.Dirty()
	}
	if showsCodeEditor(doc, kind, state.PreviewMode) && state.Code.Buffer != nil {
		return state.Code.Buffer.Modified()
	}
	return false
}
