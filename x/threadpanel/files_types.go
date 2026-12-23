package threadpanel

import (
	"path"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	filesAutoSaveDelay             = 780 * time.Millisecond
	filesFilterModeAll             = "all"
	filesFilterModeChanged         = "changed"
)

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
	return FileKind(threadcore.ResolveFileKind(pathcore.LiteralBase(filePath), threadcore.FileKind(kind)))
}

func resolveDocumentKind(doc *FileDocument) FileKind {
	if doc == nil {
		return FileKindAuto
	}
	return FileKind(threadcore.ResolveDocumentKind(true, pathcore.LiteralBase(doc.Path), threadcore.FileKind(doc.Kind), doc.Binary))
}

func (doc *FileDocument) hasSource() bool {
	return doc != nil && (doc.HasSource || doc.Content != "" || doc.Draft != nil)
}

func (doc *FileDocument) display(kind FileKind) threadcore.FileDisplay {
	return threadcore.FileDisplay{
		Kind:      threadcore.FileKind(kind),
		Ready:     doc != nil && !doc.Loading && doc.Error == "" && !doc.TooLarge && !doc.Binary,
		HasSource: doc.hasSource(),
	}
}

// FileDocument holds the caller-supplied snapshot for the currently open file
// inside FilesPanel. All fields are host facts; FilesPanel performs no I/O.
type FileDocument struct {
	// Path is the literal workspace path displayed in the header and reported in callbacks.
	Path string
	// Revision identifies the current content version. Changing Path or Revision
	// reloads the document. In FilesPanel, a new revision matching a pending
	// OnSave on the same path and kind keeps the editor and undo history.
	// Publish saves in order. A match consumes the first matching request
	// and any earlier requests omitted by the host.
	Revision string
	// Content holds the UTF-8 document text for Markdown, Code, HTML, or text-backed
	// image files (such as SVG).
	Content string
	// HasSource keeps the source editor available for empty HTML and text-backed
	// images. Non-empty Content or an explicit Draft already implies a source.
	HasSource bool
	// Draft optionally restores unsaved editor text against Content, including
	// an empty draft. Supply an immutable value. It is read only when loading
	// a document, never to replace live edits or acknowledge a save.
	Draft *string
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
	RenderPreview func()
	// Reveal optionally requests a one-shot source jump and brief neutral line
	// highlight once this document has loaded. Supply a new immutable pointer
	// for each explicit jump, retain the same pointer across ordinary document
	// refreshes so manual scrolling and preview toggles are not interrupted,
	// and leave nil for ordinary opens.
	Reveal *FileLocation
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
// window, and call Reset to clear transient overlays, pending timers, and view
// handles while keeping the state reusable. Do not copy after first use.
type FilesState struct {
	panelUpdates
	documentRoot   string
	codeHandle     ui.Element
	focusCode      bool
	autoSaveTimer  saveTimer
	revealActiveFn func(highlight bool)
	// Tree retains virtualized outline state, search query, expansion, and reads.
	Tree filetree.State
	// SelectedPath records the literal path of the most recently selected file.
	SelectedPath string
	// PreviewTab enables single-slot preview tab reuse when true. The zero value
	// is false (single-clicking a file in the tree opens a normal persistent tab).
	// When true, single-clicking a tree file replaces the single italic preview
	// slot until pinned by double-clicking, pressing Enter, or editing the file.
	PreviewTab bool
	// PreviewPath identifies the currently unpinned preview tab path when
	// PreviewTab is true. Cleared automatically when pinned, closed, or when
	// PreviewTab is turned off.
	PreviewPath string
	// Markdown retains the embedded MarkdownEditor state for FileKindMarkdown documents.
	Markdown markdowneditor.State
	// Code retains the embedded native editor state for FileKindCode and source views.
	Code editor.State
	// ImageViewer retains modal lightbox state for FileKindImage previews.
	ImageViewer imageviewer.State
	// Scroll retains scroll position for non-editor preview surfaces.
	Scroll *ui.ScrollState

	fallbackPrefs     FilesPrefs
	editorMenu        filesEditorMenuBools
	treeView          filesTreeView
	rootHandle        ui.Element
	viewerHandle      ui.Element
	dockedTreeHandle  ui.Element
	treeToggleHandle  ui.Element
	treeDividerHandle ui.Element
	searchHandle      ui.Element
	tabStripHandle    ui.Element
	lastPanelW        float32
	lastViewerH       float32
	lastViewerW       float32
	lastTabStripW     float32

	lastWide             bool
	hasLastWide          bool
	narrowTreeView       bool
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

	submitted           *filesSaves
	codeBaseline        *string
	autoSavePending     bool
	autoSavePath        string
	autoSaveKind        FileKind
	autoSaveDue         time.Time
	lastAutoSaveEnabled bool

	treeFilterMode     string
	syncedRootPath     string
	syncedTreeFilter   bool
	syncedTreeSig      []threadcore.FileTreeSig
	syncedTreeVisited  map[any]struct{}
	syncedChangedCount int
	syncedPathIndex    map[string]*filetree.FileNode
	savedExpanded      map[string]bool
	hasSyncedTree      bool

	lastDocPath   string
	lastDocKind   FileKind
	mdSyncedKey   filesDocSyncKey
	hasMDSynced   bool
	mdLoadGen     uint64
	codeSyncedKey filesDocSyncKey
	hasCodeSynced bool
	codeLoadGen   uint64
	codeMounted   bool
	codeMountGen  uint64
	fileEdits
	previewKey    filesPreviewKey
	previewGen    uint64
	tabWidthCache filesTabWidthCache
	reveal        fileRevealState
}

type filesPreviewKey struct {
	active        bool
	root          string
	path          string
	revision      string
	kind          FileKind
	image         ui.ImageSource
	caption       string
	metadata      string
	sizeLabel     string
	content       string
	noticeSource  bool
	hasRenderPrev bool
	htmlDoc       *FileDocument
}

type filesTabWidthCache struct {
	textWidths textmeasure.Table
	widths     []float32
	visibleIdx []int
}

// FilesOptions configures layout width, persistent preferences, read-only
// behavior, syntax styling, and host callbacks for FilesPanel.
// Disable the panel by chaining Element.Disabled on the returned element or an
// ancestor, configure reduced motion via theme.WithReducedMotion or
// motion.Adopt, and call (*FilesState).RevealActive to reveal the active file
// in a visible tree pane.
type FilesOptions struct {
	// Prefs optionally supplies caller-owned persistent layout and editor
	// preferences shared across FilesPanel and FileView. When nil, FilesPanel
	// uses an internal per-state fallback.
	Prefs *FilesPrefs
	// OnPrefsChange reports updated persistent FilesPrefs snapshots after user
	// preference toggles and once on tree splitter drag commit or reset.
	OnPrefsChange func(FilesPrefs)
	// Width overrides the measured panel width in DIPs when finite and positive.
	// Widths >= WideSplitThreshold render a wide 2-column split (viewer + docked
	// 220-DIP tree) below the 2-row header; narrower widths show the viewer and
	// swap the body to a full-width inline tree when toggled.
	Width float32
	// Label overrides the accessible group label; defaults to the localized Files title.
	Label prop.Text
	// ReadOnly disables editing across Markdown, Code, and file tree structural actions.
	ReadOnly prop.Bool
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
	// the clipboard via single-click header path copy (once the clipboard write
	// succeeds), menu action, or keyboard shortcut.
	OnCopyPath func(value string)
	// OnOpenInTab renders the compact header promote button when non-nil and reports
	// a user request to open path in a main workspace tab.
	OnOpenInTab func(path string)
	// OnChange reports user edits to Markdown or Code documents with the current text.
	OnChange func(path, content string)
	// OnDraftChange reports the draft after each edit and acknowledged save.
	// Keep the latest reader per path to restore work with FileDocument.Draft.
	// The reader retains that snapshot even after switching files. A nil
	// reader means the text matches the saved version. Release the reader
	// on nil or close. Leave OnChange unset to avoid copying the entire code
	// buffer on each edit.
	OnDraftChange func(path string, read func() string)
	// OnLink receives Markdown links for host navigation. With no handler they are inert.
	OnLink func(target string)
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

// RevealActive expands loaded collapsed ancestors and scrolls the active file
// row into view inside the embedded FileTree when the tree pane is currently
// mounted and visible. When highlight is true, it also plays a one-shot reveal
// sweep unless suppressed by reduced motion, disabled state, or a hidden
// window. Calling RevealActive while unmounted, hidden, or without an active
// file is discarded immediately and never replays when opened later.
func (s *FilesState) RevealActive(highlight bool) {
	if s == nil || s.revealActiveFn == nil {
		return
	}
	s.revealActiveFn(highlight)
}

// retireRoot discards document, tree, overlay, and pending save state when
// switching workspace roots while keeping live mounted panel handles intact.
func (s *FilesState) retireRoot() {
	if s == nil {
		return
	}
	if s.composing() {
		s.ime.DiscardComposition(func(buf *editor.Buffer) {
			// Keep the source editor's observed version in step with Undo.
			// A reset must not report the discarded mark as a user edit.
			if s.hasMDSynced && s.Markdown.SourceState().Buffer == buf &&
				readers.UntrackValue(func() markdowneditor.Mode { return s.Markdown.Mode() }) == markdowneditor.ModeSource {
				s.Markdown.Undo()
			} else {
				buf.Undo()
			}
		})
		if s.hasMDSynced && s.Markdown.SourceState().Buffer != nil {
			s.syncMarkdownBaseline()
		}
		if s.codeBaseline != nil {
			s.syncCodeBaseline()
		}
	}
	s.submitted = nil
	s.Tree.CancelReads()
	s.hasSyncedTree = false
	retireEditor(s.codeHandle)
	s.codeHandle = ui.Element{}
	s.Markdown.Dismiss()
	s.ImageViewer.Dismiss()
	s.previewKey = filesPreviewKey{}
	s.narrowTreeView = false
	s.narrowTreeJustOpened = false
	s.treeFocusPending = false
	s.focusSearchPending = false
	s.optionsMenuOpen = false
	s.overflowMenuOpen = false
	s.pathMenuOpen = false
	clear(s.tabMenuOpen)
	s.tabWidthCache.textWidths.Clear()
	clear(s.syncedTreeVisited)
	s.cancelAutoSave()
	s.reveal.clearHighlight()
}

// Reset dismisses open overlays, cancels pending directory reads and auto-save
// timers, resets view handles, and dismisses nested Markdown and ImageViewer
// overlays while keeping FilesState reusable across remounts. Safe on a nil
// receiver and idempotent.
func (s *FilesState) Reset() {
	if s == nil {
		return
	}
	s.retireRoot()
	s.rootHandle = ui.Element{}
	s.viewerHandle = ui.Element{}
	s.dockedTreeHandle = ui.Element{}
	s.treeToggleHandle = ui.Element{}
	s.treeDividerHandle = ui.Element{}
	s.searchHandle = ui.Element{}
	s.tabStripHandle = ui.Element{}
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
	threadcore.PruneStringKeys(openFiles, func(isLive func(string) bool) {
		if isLive == nil {
			clear(s.tabMenuOpen)
			return
		}
		for k := range s.tabMenuOpen {
			if !isLive(k) {
				delete(s.tabMenuOpen, k)
			}
		}
	})
}

func normalizeFilesTabSize(size int) int {
	return threadcore.NormalizeFilesTabSize(size)
}

func (s *FilesState) applyEditorPrefs(prefs *FilesPrefs) {
	if prefs == nil {
		return
	}
	applyEditorStatePrefs(&s.Code, prefs.Editor)
	applyEditorStatePrefs(s.Markdown.SourceState(), prefs.Editor)
}

func applyEditorStatePrefs(ed *editor.State, p FilesEditorPrefs) {
	if ed == nil {
		return
	}
	ed.SoftWrap = p.SoftWrap()
	if p.LineNumbers() {
		ed.LineNumbers = editor.LineNumbersOn
	} else {
		ed.LineNumbers = editor.LineNumbersOff
	}
	ed.NoIndentGuides = !p.IndentGuides()
	if p.ShowWhitespace {
		ed.Whitespace = editor.WhitespaceAll
	} else {
		ed.Whitespace = editor.WhitespaceSelection
	}
	ed.TabSize = normalizeFilesTabSize(p.TabSize)
}

func (s *FilesState) cancelAutoSave() {
	s.autoSaveTimer.invalidate()
	s.autoSavePending = false
	s.autoSavePath = ""
	s.autoSaveKind = FileKindAuto
	s.autoSaveDue = time.Time{}
}

func (s *FilesState) scheduleAutoSave(autoSave bool, docPath string, kind FileKind, dirty, readOnly bool) {
	s.scheduleAutoSaveIn(ui.Current(), autoSave, docPath, kind, dirty, readOnly)
}

func (s *FilesState) scheduleAutoSaveIn(c *ui.Context, autoSave bool, docPath string, kind FileKind, dirty, readOnly bool) {
	if c == nil || c.WindowHidden().Peek() || s.composing() || !autoSave || readOnly || docPath == "" || !dirty {
		s.cancelAutoSave()
		return
	}
	s.autoSavePending = true
	s.autoSavePath = docPath
	s.autoSaveKind = kind
	s.autoSaveDue = c.Now().Add(filesAutoSaveDelay)
	s.autoSaveTimer.schedule(c, filesAutoSaveDelay, func() { s.Refresh() })
}

func (s *FilesState) pendingAutoSaveContent() (string, bool) {
	if s.composing() || !s.autoSavePending || s.autoSavePath == "" {
		return "", false
	}
	if s.autoSaveKind == FileKindMarkdown {
		if s.hasMDSynced && s.mdSyncedKey.path == s.autoSavePath && ui.Untrack(func() bool { return s.Markdown.Dirty() }) {
			return readers.UntrackValue(func() string { return s.Markdown.Markdown() }), true
		}
		return "", false
	}
	if s.hasCodeSynced && s.codeSyncedKey.path == s.autoSavePath && s.Code.Buffer != nil && s.codeDirty() {
		return s.Code.Buffer.String(), true
	}
	return "", false
}

func resolveDockedTreeWidth(prefs *FilesPrefs, panelWidth float32) (shown, minW, maxW float32) {
	pref := float32(0)
	if prefs != nil {
		pref = prefs.TreeWidth
	}
	return threadcore.ClampPaneWidth(pref, filesDockedTreeWidth, filesTreeMinWidth, filesTreeMaxWidth, panelWidth, filesViewerMinWidth)
}

func syncFilesDocument(state *FilesState, rootPath string, doc *FileDocument, kind FileKind, showCode bool) {
	ready := doc != nil && !doc.Loading && doc.Error == "" && !doc.TooLarge
	var path string
	if doc != nil {
		path = doc.Path
	}
	// A path can change its editor kind. Retain a source draft across a
	// preview toggle or a load with an unknown kind. Only a ready document
	// at this path can replace the previous editor.
	if state.lastDocPath != path || (ready || doc == nil) && state.lastDocKind != kind {
		state.reveal.clearHighlight()
		state.clearComposition()
		state.hasMDSynced = false
		state.mdSyncedKey = filesDocSyncKey{}
		state.clearCodeBuffer()
		state.lastDocPath, state.lastDocKind = path, kind
	}
	if doc == nil {
		if state.previewKey.active {
			if state.previewKey.kind == FileKindImage {
				state.ImageViewer.Dismiss()
			}
			state.previewKey = filesPreviewKey{}
		}
		return
	}
	isImagePreview := ready && kind == FileKindImage && !showCode
	isHTMLPreview := ready && kind == FileKindHTML && !showCode
	switch {
	case isImagePreview:
		next := filesPreviewKey{
			active:       true,
			root:         rootPath,
			path:         doc.Path,
			revision:     doc.Revision,
			kind:         FileKindImage,
			image:        doc.Image,
			caption:      doc.ImageCaption,
			metadata:     doc.ImageMetadata,
			sizeLabel:    doc.SizeLabel,
			noticeSource: doc.Image == nil && doc.hasSource(),
		}
		if state.previewKey != next {
			if state.previewKey.active && state.previewKey.kind == FileKindImage {
				state.ImageViewer.Dismiss()
			}
			state.previewKey = next
			state.previewGen++
		}
	case isHTMLPreview:
		var htmlDoc *FileDocument
		if doc.RenderPreview != nil {
			htmlDoc = doc
		}
		next := filesPreviewKey{
			active:        true,
			root:          rootPath,
			path:          doc.Path,
			revision:      doc.Revision,
			kind:          FileKindHTML,
			sizeLabel:     doc.SizeLabel,
			content:       doc.Content,
			noticeSource:  doc.RenderPreview == nil && doc.hasSource(),
			hasRenderPrev: doc.RenderPreview != nil,
			htmlDoc:       htmlDoc,
		}
		if state.previewKey != next {
			if state.previewKey.active && state.previewKey.kind == FileKindImage {
				state.ImageViewer.Dismiss()
			}
			state.previewKey = next
			state.previewGen++
		}
	default:
		if state.previewKey.active {
			if state.previewKey.kind == FileKindImage {
				state.ImageViewer.Dismiss()
			}
			state.previewKey = filesPreviewKey{}
		}
	}
	if !ready || kind == FileKindBinary {
		return
	}

	key := filesDocSyncKey{
		path:     doc.Path,
		revision: doc.Revision,
		kind:     kind,
	}
	if kind == FileKindMarkdown {
		if !state.hasMDSynced || state.mdSyncedKey != key {
			state.clearComposition()
			doc.loadMarkdown(&state.Markdown)
			state.mdSyncedKey = key
			state.hasMDSynced = true
			state.mdLoadGen++
		}
		return
	}
	if showCode {
		ensureFilesCodeBuffer(state, doc, key)
	} else if state.hasCodeSynced && state.codeSyncedKey != key {
		state.clearCodeBuffer()
	}
}

func (s *FilesState) clearCodeBuffer() {
	s.hasCodeSynced = false
	s.codeSyncedKey = filesDocSyncKey{}
	s.codeBaseline = nil
	if !s.codeMounted {
		codechrome.ReleaseDetachedMark(&s.Code)
	}
	s.Code.Buffer = nil
	s.resetCodeBuffer(nil)
}

func (doc *FileDocument) loadMarkdown(state *markdowneditor.State) {
	readers.Untrack(func() {
		if doc.Draft == nil {
			state.SetMarkdown(doc.Content)
			return
		}
		state.RestoreDraft(doc.Content, *doc.Draft)
	})
}

func (doc *FileDocument) newCodeBuffer() *editor.Buffer {
	buf := editor.NewBuffer(doc.Content)
	if doc.Draft != nil && *doc.Draft != doc.Content {
		buf.Set(*doc.Draft)
	}
	if lang := resolveCodeLanguage(doc.Path, doc.Language); lang != nil {
		buf.SetLanguage(lang)
	}
	return buf
}

func ensureFilesCodeBuffer(state *FilesState, doc *FileDocument, key filesDocSyncKey) {
	if state.hasCodeSynced && state.codeSyncedKey == key && state.Code.Buffer != nil {
		return
	}
	buf := doc.newCodeBuffer()
	state.Code.Buffer = buf
	state.codeBaseline = nil
	state.codeSyncedKey = key
	state.hasCodeSynced = true
	state.codeLoadGen++
	state.resetCodeBuffer(buf)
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

func filesDocDirty(state *FilesState, prefs *FilesPrefs, doc *FileDocument, kind FileKind, readOnly bool) bool {
	if state == nil || doc == nil || readOnly || doc.Loading || doc.Error != "" || doc.TooLarge || doc.Binary {
		return false
	}
	if kind == FileKindMarkdown {
		return state.hasMDSynced && state.mdSyncedKey.path == doc.Path && ui.Untrack(func() bool { return state.Markdown.Dirty() })
	}
	previewMode := state.reveal.preview(prefs)
	if doc.display(kind).ShowsCodeEditor(previewMode) && state.hasCodeSynced && state.codeSyncedKey.path == doc.Path && state.codeSyncedKey.kind == kind && state.Code.Buffer != nil {
		return state.codeDirty()
	}
	return false
}
