package filepanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

const (
	// DefaultSource is the default FileRef.Source and imageviewer.Origin.Source
	// emitted by Panel when State.Tree.Ref.Source is not pre-populated.
	DefaultSource = "filepanel"
	// DefaultViewSource is the default imageviewer.Origin.Source emitted by
	// View when ViewOptions.OriginSource is empty.
	DefaultViewSource = "filepanel-view"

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
	filesFilterModeAll             = "all"
	filesFilterModeChanged         = "changed"
)

// Kind classifies how Panel presents a Document inside its viewer or editor
// pane. The zero value (KindAuto) infers the kind from the file path extension.
type Kind uint8

const (
	// KindAuto infers the document presentation kind from the path extension.
	KindAuto Kind = iota
	// KindMarkdown renders the document in ui/markdowneditor.
	KindMarkdown
	// KindCode renders the document in ui/codeeditor.
	KindCode
	// KindImage renders a decoded image preview with an optional source toggle.
	KindImage
	// KindHTML renders an optional host HTML preview slot with a source toggle.
	KindHTML
	// KindBinary renders a non-editable binary file notice card.
	KindBinary
)

// ResolveKind resolves kind for filePath, returning explicit non-auto kinds
// unchanged and otherwise inferring Kind from the lowercase file extension.
func ResolveKind(filePath string, kind Kind) Kind {
	return Kind(threadcore.ResolveFileKind(pathcore.LiteralBase(filePath), threadcore.FileKind(kind)))
}

func resolveDocumentKind(doc *Document) Kind {
	if doc == nil {
		return KindAuto
	}
	return Kind(threadcore.ResolveDocumentKind(true, pathcore.LiteralBase(doc.Path), threadcore.FileKind(doc.Kind), doc.Binary))
}

func (doc *Document) ready() bool {
	return doc != nil && !doc.Loading && doc.Error == "" && !doc.TooLarge
}

func (doc *Document) hasDraft() bool {
	return doc.Draft != nil && *doc.Draft != doc.Content
}

func (doc *Document) hasSource() bool {
	return doc != nil && (doc.HasSource || doc.Content != "" || doc.Draft != nil)
}

func (doc *Document) display(kind Kind) threadcore.FileDisplay {
	return threadcore.FileDisplay{
		Kind:      threadcore.FileKind(kind),
		Ready:     doc != nil && !doc.Loading && doc.Error == "" && !doc.TooLarge && !doc.Binary,
		HasSource: doc.hasSource(),
	}
}

// Document holds the caller-supplied snapshot for the currently open file
// inside Panel or View. All fields are host facts; filepanel performs no I/O.
type Document struct {
	// Path is the literal workspace path displayed in the header and reported in callbacks.
	Path string
	// Revision identifies a storage revision. Use a fresh identifier for
	// every change, including rollbacks. Do not use content hashes. Recent
	// versions are ignored as delayed echoes. Pass the new revision to the
	// save completion to preserve the editor and undo history.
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
	// On a fresh revision, nil discards a Panel draft. Repeating the same
	// unsaved draft preserves its original save base and pauses auto-save.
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
	// Kind selects or overrides the presentation mode; KindAuto infers from Path.
	Kind Kind
	// Image supplies decoded image content (*ui.Bitmap or *ui.SVG) for KindImage.
	Image ui.ImageSource
	// ReadOnly prevents editing this document even when Options.ReadOnly is false.
	ReadOnly bool
	// Binary marks the document as non-text binary data (resolved as KindBinary).
	Binary bool
	// TooLarge renders a calm guardrail card instead of mounting an inline editor.
	TooLarge bool
	// Loading replaces the editor with a loading indicator and clears editor focus.
	// For background refreshes, keep Loading false and publish the new revision
	// when the content arrives.
	Loading bool
	// RenderPreview optionally renders a host-owned preview inside the viewer body
	// when preview mode is active for KindHTML.
	RenderPreview func()
	// Reveal optionally requests a one-shot source jump and brief neutral line
	// highlight once this document has loaded. Supply a new immutable pointer
	// for each explicit jump, retain the same pointer across ordinary document
	// refreshes so manual scrolling and preview toggles are not interrupted,
	// and leave nil for ordinary opens.
	Reveal *Location
}

// Data supplies the immutable directory tree snapshot and active file
// document rendered by Panel.
type Data struct {
	// Tree holds the caller-owned root directory and file nodes. Panel never
	// mutates caller nodes when projecting search or changed-only filters.
	Tree []*filetree.FileNode
	// RootPath optionally records the literal workspace root path for Tree.CWD and Ref.Root.
	RootPath string
	// ChangedCount optionally overrides the changed-file count displayed in the
	// directory tree filter. When <= 0, Panel counts unique changed file leaves in Tree.
	ChangedCount int
	// OpenFiles optionally lists open workspace-relative file paths displayed as
	// Row 1 tabs. When empty and Document is non-nil, [Document.Path] is treated
	// as the single open tab so existing callers keep working seamlessly.
	OpenFiles []string
	// Document holds the active file snapshot, or nil when no file is open.
	Document *Document
}

// State retains caller-owned interactive state for one mounted Panel.
// Its zero value is ready to use; keep one instance per mounted panel and
// window. Changing tabs retains dirty or saving documents. Paths listed
// in Data.OpenFiles retain native undo history until closed or replaced
// by an external revision. Reset clears
// these sessions, overlays, timers, and view handles. Do not copy after use.
type State struct {
	updates        panelchrome.Updates
	documentRoot   string
	rootGeneration uint64
	codeHandle     ui.Element
	focusCode      bool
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
	// Markdown retains the embedded MarkdownEditor state for KindMarkdown documents.
	// After a peer persists the active document, call Markdown.MarkSavedAs
	// on the UI thread. The host maps revisions. Never use the active
	// editor to confirm a parked path.
	Markdown markdowneditor.State
	// Code retains the embedded native editor state for KindCode and source views.
	Code editor.State
	// ImageViewer retains modal lightbox state for KindImage previews.
	ImageViewer imageviewer.State
	// Scroll retains scroll position for non-editor preview surfaces.
	Scroll *ui.ScrollState

	fallbackPrefs Prefs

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

	lastWide             bool
	hasLastWide          bool
	narrowTreeView       bool
	narrowTreeJustOpened bool
	treeWasSwap          bool
	wasEmptyDoc          bool
	hasWasEmptyDoc       bool
	treeFocusPending     bool
	focusSearchPending   bool
	optionsMenuOpen      bool
	overflowMenuOpen     bool
	pathMenuOpen         bool
	tabMenuOpen          map[string]*bool
	pendingPreview       string
	mdModeSel            string

	save             savePipeline
	outgoingWritable bool

	syncedRootPath     string
	syncedTreeFilter   bool
	syncedTreeSig      []threadcore.FileTreeSig
	syncedTreeVisited  map[any]struct{}
	syncedChangedCount int
	syncedPathIndex    map[string]*filetree.FileNode
	fullTree           []*filetree.FileNode
	directories        []projectedDirectory
	hasSyncedTree      bool

	lastDocPath   string
	lastDocKind   Kind
	mdSyncedKey   docSyncKey
	hasMDSynced   bool
	codeSyncedKey docSyncKey
	hasCodeSynced bool
	loadGen       uint64
	codeMounted   bool
	codeMountGen  uint64
	fileEdits
	previewKey    filesPreviewKey
	previewGen    uint64
	tabWidthCache filesTabWidthCache
	reveal        fileRevealState
}

// Refresh publishes direct edits to the panel's retained fields. Call Refresh
// on the UI thread.
func (s *State) Refresh() {
	if s == nil {
		return
	}
	if s.save.depth > 0 {
		s.save.refresh(s.save.queue)
		return
	}
	s.updates.Refresh()
}

type filesPreviewKey struct {
	active        bool
	root          string
	path          string
	revision      string
	kind          Kind
	image         ui.ImageSource
	caption       string
	metadata      string
	sizeLabel     string
	content       string
	noticeSource  bool
	hasRenderPrev bool
	htmlDoc       *Document
}

type filesTabWidthCache struct {
	textWidths textmeasure.Table
	widths     []float32
	visibleIdx []int
}

// Options configures layout width, persistent preferences, read-only behavior,
// syntax styling, and host callbacks for Panel.
// Disable the panel by chaining Element.Disabled on the returned element or an
// ancestor, configure reduced motion via theme.WithReducedMotion or
// motion.Adopt, and call (*State).RevealActive to reveal the active file
// in a visible tree pane.
type Options struct {
	// Prefs optionally supplies caller-owned persistent layout and editor
	// preferences shared across Panel and View. When nil, Panel uses an
	// internal per-state fallback.
	Prefs *Prefs
	// OnPrefsChange reports updated persistent Prefs snapshots after user
	// preference toggles and once on tree splitter drag commit or reset.
	OnPrefsChange func(Prefs)
	// Width overrides the measured panel width in DIPs when finite and positive.
	// Widths >= 520 DIP render a wide 2-column split (viewer + docked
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
	// Close to Right, Close All). When nil, Panel falls back to looping
	// OnCloseFile.
	OnCloseFiles func(paths []string)
	// OnCopyPath optionally runs after Panel copies a path or file name to
	// the clipboard via single-click header path copy (once the clipboard write
	// succeeds), menu action, or keyboard shortcut.
	OnCopyPath func(value string)
	// OnOpenInTab renders the compact header promote button when non-nil and reports
	// a user request to open path in a main workspace tab.
	OnOpenInTab func(path string)
	// OnChange reports user edits to Markdown or Code documents with the current text.
	OnChange func(path, content string)
	// OnDraftChange reports the latest draft after edits and save results.
	// Panel serializes save and draft callbacks. Pending notifications for
	// one path may coalesce. Reset and root changes cancel old notifications.
	// Keep the latest reader per path to restore work with Document.Draft.
	// Undo during a write immediately reports the restored text. When the
	// saved baseline changes, Panel may report the same text again. Replace
	// the previous reader as usual. A nil reader releases the draft when
	// committed text matches storage and no different write is in flight,
	// or when a new revision or document kind replaces the draft.
	// Release the reader on nil or close.
	// Leave OnChange unset to avoid copying the entire code buffer on each edit.
	OnDraftChange func(path string, read func() string)
	// OnLink receives Markdown links for host navigation. With no handler they are inert.
	OnLink func(target string)
	// OnSave requests a write of req.Content against req.Revision. Check
	// that base for conflicts. Writes serialize per document within this
	// instance. Coordinate other instances and direct writes in the host.
	// Call complete once on the UI thread with the new revision (required
	// if changed) and nil, or a non-nil error. Failure pauses the failed
	// draft. A different queued edit follows immediately on the unchanged
	// base unless an external revision intervenes. Other edits follow the
	// usual auto-save delay. Publish snapshots before or after complete.
	// Recent versions are ignored as echoes. Use fresh identifiers even
	// for rollbacks. Do not use content hashes.
	// A queued explicit save survives tab switches and disabling auto-save.
	// Automatic follow-ups require a visible, writable panel with auto-save
	// enabled. If an external revision carries the same unsaved Draft,
	// Panel pauses auto-save and uses the original base for explicit saves
	// until a save succeeds, local changes are undone, or an edit
	// matches the external content and adopts its revision in place.
	OnSave func(req SaveRequest, complete func(revision string, err error))
	// OnReadDir forwards lazy directory expansion requests from the embedded FileTree.
	OnReadDir func(filetree.FileTreeRead)
	// OnRefresh forwards refresh requests from the embedded FileTree.
	OnRefresh func(filetree.FileRef)
	// OnTreeAction forwards create, rename, delete, or move intents from the embedded FileTree.
	OnTreeAction func(filetree.FileTreeActionRequest)
}

type docSyncKey struct {
	path     string
	revision string
	kind     Kind
}

// RevealActive expands loaded collapsed ancestors and scrolls the active file
// row into view inside the embedded FileTree when the tree pane is currently
// mounted and visible. When highlight is true, it also plays a one-shot reveal
// sweep unless suppressed by reduced motion, disabled state, or a hidden
// window. Calling RevealActive while unmounted, hidden, or without an active
// file is discarded immediately and never replays when opened later.
func (s *State) RevealActive(highlight bool) {
	if s == nil || s.revealActiveFn == nil {
		return
	}
	s.revealActiveFn(highlight)
}

func (s *State) discardPreedit() {
	s.richBefore = nil
	if s.composing() {
		s.discardComposition(func(buf *editor.Buffer) {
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
	}
}

// retireRoot discards document, tree, overlay, and pending save state when
// switching workspace roots while keeping live mounted panel handles intact.
func (s *State) retireRoot() {
	if s == nil {
		return
	}
	s.releasePanel()
	s.discardSessions()
}

func (s *State) discardSessions() {
	for _, q := range s.save.paths {
		s.save.retire(q)
	}
	s.save.queue, s.save.paths, s.save.releases = nil, nil, nil
	s.save.recent = nil
	s.save.releaseDetached()
}

func (s *State) releasePanel() {
	s.rootGeneration++
	s.discardPreedit()
	s.save.clearEffects()
	s.Tree.CancelReads()
	s.hasSyncedTree = false
	s.pendingPreview = ""
	s.Tree.Replace(nil)
	s.syncedPathIndex = nil
	s.syncedTreeSig = nil
	s.fullTree = nil
	s.directories = nil
	s.syncedChangedCount = 0
	s.syncedTreeVisited = nil
	retireEditor(s.codeHandle)
	s.codeHandle = ui.Element{}
	s.Markdown.Dismiss()
	s.ImageViewer.Dismiss()
	s.previewKey = filesPreviewKey{}
	s.treeWasSwap = false
	s.narrowTreeView = false
	s.narrowTreeJustOpened = false
	s.treeFocusPending = false
	s.focusSearchPending = false
	s.optionsMenuOpen = false
	s.overflowMenuOpen = false
	s.pathMenuOpen = false
	for _, open := range s.tabMenuOpen {
		*open = false
	}
	s.tabWidthCache.textWidths.Clear()
	clear(s.syncedTreeVisited)
	s.cancelAutoSave()
	s.reveal.clearHighlight()
}

// Reset discards active and parked drafts, cancels directory reads and auto-save
// timers, resets view handles, and dismisses nested Markdown and ImageViewer
// overlays while keeping State reusable across remounts. Safe on a nil
// receiver and idempotent.
func (s *State) Reset() {
	if s == nil {
		return
	}
	s.save.begin()
	defer s.save.end()
	s.save.resetting()
	s.detach()
	dirty := s.HasUnsavedChanges(s.lastDocPath)
	s.discardSessions()
	// Keep a confirmed buffer readable to the host until the next sync.
	if s.save.gate == nil || dirty {
		syncFilesDocument(s, "", nil, KindAuto, false)
	} else {
		s.codeSyncedKey, s.mdSyncedKey = docSyncKey{}, docSyncKey{}
	}
	s.reveal.reset(&s.Markdown)
	s.PreviewPath = ""
	// Rebuild retired inputs if the host keeps this panel mounted and
	// does not publish a replacement in the same event.
	if c := s.reveal.c; c != nil {
		generation := s.rootGeneration
		c.Post(func() {
			if generation == s.rootGeneration && s.save.gate != nil && s.save.queue == nil {
				s.Refresh()
			}
		})
	}
}

// Ordinary unmount preserves both the active editor and parked drafts.
func (s *State) detach() {
	s.save.begin()
	defer s.save.end()
	if q := s.save.queue; q != nil {
		// Unmount does not close the active tab. Reconcile the open list
		// after the next host has selected its document.
		q.keepHistory = true
		s.leave(false, nil)
	}
	s.outgoingWritable, s.hasMDSynced, s.hasCodeSynced = false, false, false
	s.releasePanel()
	for _, q := range s.save.paths {
		q.endMount()
	}
}

func (s *State) clearHandles() {
	s.rootHandle = ui.Element{}
	s.viewerHandle = ui.Element{}
	s.dockedTreeHandle = ui.Element{}
	s.treeToggleHandle = ui.Element{}
	s.treeDividerHandle = ui.Element{}
	s.searchHandle = ui.Element{}
	s.tabStripHandle = ui.Element{}
}

func (s *State) tabMenuFlag(filePath string) *bool {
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

func (s *State) pruneTabMenus(openFiles []string) {
	if len(s.tabMenuOpen) == 0 {
		return
	}
	threadcore.PruneStringKeys(openFiles, s.tabMenuOpen)
}

func normalizeFilesTabSize(size int) int {
	return threadcore.NormalizeFilesTabSize(size)
}

func (s *State) applyEditorPrefs(prefs *Prefs) {
	if prefs == nil {
		return
	}
	applyEditorStatePrefs(&s.Code, prefs.Editor)
	applyMarkdownPrefs(s.Markdown.SourceState(), prefs.Editor)
}

func applyMarkdownPrefs(ed *editor.State, p EditorPrefs) {
	wrap, numbers, guides, space, tab := ed.SoftWrap, ed.LineNumbers, ed.NoIndentGuides, ed.Whitespace, ed.TabSize
	applyEditorStatePrefs(ed, p)
	if ed.Buffer != nil && (wrap != ed.SoftWrap || numbers != ed.LineNumbers || guides != ed.NoIndentGuides || space != ed.Whitespace || tab != ed.TabSize) {
		ed.Refresh()
	}
}

func applyEditorStatePrefs(ed *editor.State, p EditorPrefs) {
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

func resolveDockedTreeWidth(prefs *Prefs, panelWidth float32) (shown, minW, maxW float32) {
	pref := float32(0)
	if prefs != nil {
		pref = prefs.TreeWidth
	}
	return threadcore.ClampPaneWidth(pref, filesDockedTreeWidth, filesTreeMinWidth, filesTreeMaxWidth, panelWidth, filesViewerMinWidth)
}

func syncFilesDocument(state *State, rootPath string, doc *Document, kind Kind, showCode bool) {
	ready := doc != nil && !doc.Loading && doc.Error == "" && !doc.TooLarge
	var p string
	if doc != nil {
		p = doc.Path
	}
	// A path can change its editor kind. Retain a source draft across a
	// preview toggle or a load with an unknown kind. Only a ready document
	// at this path can replace the previous editor.
	if state.lastDocPath != p || (ready || doc == nil) && state.lastDocKind != kind {
		state.reveal.clearHighlight()
		state.clearComposition()
		if (state.hasMDSynced || state.lastDocKind == KindMarkdown) && kind != KindMarkdown {
			readers.Untrack(func() { state.Markdown.SetMarkdown("") })
		}
		state.hasMDSynced = false
		state.mdSyncedKey = docSyncKey{}
		state.clearCodeBuffer()
		state.lastDocPath, state.lastDocKind = p, kind
	}
	if doc == nil {
		if state.previewKey.active {
			if state.previewKey.kind == KindImage {
				state.ImageViewer.Dismiss()
			}
			state.previewKey = filesPreviewKey{}
		}
		return
	}
	isImagePreview := ready && kind == KindImage && !showCode
	isHTMLPreview := ready && kind == KindHTML && !showCode
	switch {
	case isImagePreview:
		next := filesPreviewKey{
			active:       true,
			root:         rootPath,
			path:         doc.Path,
			revision:     doc.Revision,
			kind:         KindImage,
			image:        doc.Image,
			caption:      doc.ImageCaption,
			metadata:     doc.ImageMetadata,
			sizeLabel:    doc.SizeLabel,
			noticeSource: doc.Image == nil && doc.hasSource(),
		}
		if state.previewKey != next {
			if state.previewKey.active && state.previewKey.kind == KindImage {
				state.ImageViewer.Dismiss()
			}
			state.previewKey = next
			state.previewGen++
		}
	case isHTMLPreview:
		var htmlDoc *Document
		if doc.RenderPreview != nil {
			htmlDoc = doc
		}
		next := filesPreviewKey{
			active:        true,
			root:          rootPath,
			path:          doc.Path,
			revision:      doc.Revision,
			kind:          KindHTML,
			sizeLabel:     doc.SizeLabel,
			content:       doc.Content,
			noticeSource:  doc.RenderPreview == nil && doc.hasSource(),
			hasRenderPrev: doc.RenderPreview != nil,
			htmlDoc:       htmlDoc,
		}
		if state.previewKey != next {
			if state.previewKey.active && state.previewKey.kind == KindImage {
				state.ImageViewer.Dismiss()
			}
			state.previewKey = next
			state.previewGen++
		}
	default:
		if state.previewKey.active {
			if state.previewKey.kind == KindImage {
				state.ImageViewer.Dismiss()
			}
			state.previewKey = filesPreviewKey{}
		}
	}
	if !ready || kind == KindBinary {
		return
	}

	key := docSyncKey{
		path:     doc.Path,
		revision: doc.Revision,
		kind:     kind,
	}
	if kind == KindMarkdown {
		if !state.hasMDSynced || state.mdSyncedKey != key {
			state.clearComposition()
			if q := state.save.queue; q != nil && q.markdown != nil {
				draft := q.markdown
				q.markdown = nil
				readers.Untrack(func() {
					restoreRich := draft.forcedSource && state.Markdown.Mode() == markdowneditor.ModeRich
					if draft.resume == nil || !draft.resume(draft.saved) {
						state.Markdown.RestoreDraft(draft.saved, draft.text)
					} else if restoreRich {
						state.Markdown.SetMode(markdowneditor.ModeRich)
					}
				})
			} else {
				state.save.importDraft(doc).loadMarkdown(&state.Markdown)
			}
			state.mdSyncedKey = key
			state.hasMDSynced = true
		}
		return
	}
	// A preview needs a source buffer only for unsaved text. Keep a
	// submitted buffer parked until its pending write settles.
	q := state.save.queue
	pendingDraft := q != nil && q.buffer != nil && q.flight == nil
	if showCode || doc.display(kind).SupportsDualPreviewSource() && (pendingDraft || doc.hasDraft()) {
		ensureFilesCodeBuffer(state, doc, key)
		if showCode {
			doc.syncLanguage(&state.Code)
		}
	} else if state.hasCodeSynced && state.codeSyncedKey != key {
		state.clearCodeBuffer()
	}
}

func (s *State) clearCodeBuffer() {
	s.hasCodeSynced = false
	s.codeSyncedKey = docSyncKey{}
	if !s.codeMounted {
		codechrome.ReleaseDetachedMark(&s.Code)
	}
	s.Code.Buffer = nil
	s.resetCodeBuffer(nil)
}

func (doc *Document) loadMarkdown(state *markdowneditor.State) {
	readers.Untrack(func() {
		if doc.Draft == nil {
			state.SetMarkdown(doc.Content)
			return
		}
		state.RestoreDraft(doc.Content, *doc.Draft)
	})
}

func (doc *Document) newCodeBuffer() *editor.Buffer {
	buf := editor.NewBuffer(doc.Content)
	doc.applyCodeDraft(buf)
	return buf
}

func (doc *Document) applyCodeDraft(buf *editor.Buffer) {
	if doc.hasDraft() {
		buf.EditWithLineEndings(editor.Edit{End: buf.Len(), Text: *doc.Draft})
	}
}

func (doc *Document) syncLanguage(st *editor.State) {
	if lang := panelchrome.ResolveCodeLanguage(doc.Path, doc.Language); st.Buffer.Language() != lang {
		st.Buffer.SetLanguage(lang)
		st.Refresh()
	}
}

func ensureFilesCodeBuffer(state *State, doc *Document, key docSyncKey) {
	if state.hasCodeSynced && state.codeSyncedKey == key && state.Code.Buffer != nil {
		return
	}
	var buf *editor.Buffer
	if q := state.save.queue; q != nil && q.buffer != nil {
		buf, q.buffer = q.buffer, nil
	} else {
		doc = state.save.importDraft(doc)
		buf = editor.NewBuffer(doc.Content)
		if q != nil {
			q.codeBase = buf.Snapshot()
		}
		doc.applyCodeDraft(buf)
	}
	state.Code.Buffer = buf
	state.codeSyncedKey = key
	state.hasCodeSynced = true
	state.resetCodeBuffer(buf)
}

func filesDocDirty(state *State, doc *Document, kind Kind, readOnly bool) bool {
	if state == nil || doc == nil || readOnly || doc.Loading || doc.Error != "" || doc.TooLarge || doc.Binary {
		return false
	}
	if kind == KindMarkdown {
		return state.hasMDSynced && state.mdSyncedKey.path == doc.Path && ui.Untrack(func() bool { return state.Markdown.Dirty() })
	}
	if state.hasCodeSynced && state.codeSyncedKey.path == doc.Path && state.codeSyncedKey.kind == kind && state.Code.Buffer != nil {
		return state.codeDirty()
	}
	return false
}
