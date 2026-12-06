package threadpanel

import (
	"path"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

const (
	filesTopBarHeight      float32 = 36
	filesDockedTreeWidth   float32 = 220
	filesDrawerMaxWidth    float32 = 260
	filesDrawerMinWidth    float32 = 160
	filesDrawerMargin      float32 = 24
	filesDefaultViewerH    float32 = 420
	filesMinViewerH        float32 = 120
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
	// TreeOpen controls whether the right-side file tree (docked when wide, overlay
	// drawer when narrow) is visible. When nil, it lazily initializes to true at
	// widths >= WideSplitThreshold and false below WideSplitThreshold.
	TreeOpen *bool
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

	rootHandle         ui.Handle
	viewerHandle       ui.Handle
	treeToggleHandle   ui.Handle
	drawerSearchHandle ui.Handle
	lastViewerH        float32
	lastViewerW        float32

	lastWide         bool
	hasLastWide      bool
	userToggledTree  bool
	drawerJustOpened bool
	treeFocusPending bool

	treeFilterMode     string
	syncedRootPath     string
	syncedTreeFilter   bool
	syncedTreeSig      []filesTreeSig
	syncedChangedCount int
	syncedPathIndex    map[string]*filetree.FileNode
	savedExpanded      map[string]bool
	hasSyncedTree      bool

	lastDocPath     string
	hasLastDocPath  bool
	mdSyncedKey     filesDocSyncKey
	hasMDSynced     bool
	codeSyncedKey   filesDocSyncKey
	hasCodeSynced   bool
	lastCodeBuf     *editor.Buffer
	lastCodeVer     uint64
	lastImagePath   string
	hasLastImageRev bool
}

// FilesOptions configures layout width, read-only behavior, syntax styling,
// motion reduction, and host callbacks for FilesPanel.
type FilesOptions struct {
	// Width overrides the measured panel width in DIPs when finite and positive.
	// Widths >= WideSplitThreshold render a wide 2-column layout (viewer + docked
	// 220-DIP right tree); narrower widths render a full-width viewer with a
	// dismissible right overlay drawer.
	Width float32
	// Label overrides the accessible group label; defaults to the localized Files title.
	Label string
	// ReadOnly disables editing across Markdown, Code, and file tree structural actions.
	ReadOnly bool
	// ReduceMotion disables optional animations in addition to system reduced motion.
	ReduceMotion bool
	// CodeStyle selects the syntax palette shared by embedded MarkdownEditor and CodeEditor.
	CodeStyle codeblock.CodeStyle
	// ColorMode pins light or dark syntax styling when non-zero.
	ColorMode codeblock.CodeColorMode
	// OnSelectFile reports when the user activates a non-directory file in the tree.
	OnSelectFile func(path string)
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
	s.drawerJustOpened = false
	s.treeFocusPending = false
	if s.hasLastWide && !s.lastWide && s.TreeOpen != nil {
		*s.TreeOpen = false
	}
}

func (s *FilesState) syncTreeOpen(wide bool) bool {
	if s.TreeOpen == nil {
		open := wide
		s.TreeOpen = &open
		s.lastWide = wide
		s.hasLastWide = true
		return open
	}
	if !s.hasLastWide {
		s.userToggledTree = true
		s.lastWide = wide
		s.hasLastWide = true
		return *s.TreeOpen
	}
	if s.lastWide != wide {
		s.lastWide = wide
		s.drawerJustOpened = false
		if !s.userToggledTree {
			*s.TreeOpen = wide
		} else if !wide {
			*s.TreeOpen = false
		}
	}
	return *s.TreeOpen
}

func (s *FilesState) setTreeOpen(open bool, user bool) {
	if s.TreeOpen == nil {
		v := open
		s.TreeOpen = &v
	} else {
		*s.TreeOpen = open
	}
	if user {
		s.userToggledTree = true
	}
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
