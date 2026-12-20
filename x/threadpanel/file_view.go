package threadpanel

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	fileViewSubHeaderHeight float32 = 36
	fileViewMinBodyH        float32 = 160
	fileViewDefaultBodyH    float32 = 420
)

// FileViewState holds caller-owned state for one mounted standalone FileView
// workspace tab (Markdown, code, image, HTML preview, or binary notice). Its
// zero value is ready to use. With RetainOnUnmount, call Reset when discarding
// the retained tab draft. Use a separate state for each tab, even for the same file.
type FileViewState struct {
	panelUpdates
	documentRoot string
	scopeKey     string
	draft        filesDocSyncKey
	docGen       *ui.Signal[uint64]
	previewKey   fileViewPreviewKey
	previewGen   uint64
	prefsRev     uint64
	codeHandle   ui.Element
	timer        saveTimer
	// Markdown retains the rich/source Markdown editor state.
	Markdown markdowneditor.State
	// Code retains the code editor buffer and cursor state.
	Code editor.State
	// ImageViewer retains the lightbox viewer state for image files.
	ImageViewer imageviewer.State
	// Scroll retains vertical scroll position for image and notice stages.
	Scroll *ui.ScrollState

	fallbackPrefs FilesPrefs
	editorMenu    filesEditorMenuBools
	fileEdits
	autoSavePending bool
	autoSaveTarget  filesDocSyncKey
	autoSaveDue     time.Time
	lastAutoSave    bool
	optionsMenuOpen bool
	pathMenuOpen    bool
	bodyHandle      ui.Element
	lastBodyW       float32
	lastBodyH       float32
}

// HasUnsavedChanges reports whether the retained document has local edits or
// uncommitted input method text. A binding follows the current editor even
// when opening a source view creates its buffer after the initial preview.
func (s *FileViewState) HasUnsavedChanges() bool {
	if s == nil {
		return false
	}
	s.documentGeneration().Get()
	if s.draft.kind == FileKindMarkdown {
		return s.Markdown.Composing() || s.Markdown.Dirty()
	}
	if s.Code.Buffer == nil {
		return false
	}
	s.changes() // Saving can mark the same version clean.
	if s.codeHandle.Valid() {
		s.Code.Version()
	}
	return s.Code.Composing() || s.Code.Buffer.Modified()
}

func (s *FileViewState) documentGeneration() *ui.Signal[uint64] {
	if s.docGen == nil {
		s.docGen = ui.NewSignal(uint64(0))
	}
	return s.docGen
}

// Rebind draft observers when the editor changes, even if a retained tab
// reconnects the same text buffer to a new native editor.
func (s *FileViewState) editorChanged() {
	gen := s.documentGeneration()
	gen.Set(gen.Peek() + 1)
}

// releaseView cancels work belonging to the old host without saving the draft.
func (s *FileViewState) releaseView() {
	retireEditor(s.codeHandle)
	s.Markdown.Dismiss()
	s.ImageViewer.Dismiss()
	s.cancelAutoSave()
	s.codeHandle, s.bodyHandle = ui.Element{}, ui.Element{}
	s.previewKey = fileViewPreviewKey{}
	s.editorMenu = filesEditorMenuBools{}
	s.optionsMenuOpen, s.pathMenuOpen = false, false
	s.resetCodeBuffer(nil)
}

// Child controls have already detached. Keep the backing documents and undo
// history without retaining a native editor's window, input or panel hooks.
func (s *FileViewState) unmount(retain bool) {
	if retain {
		s.discardComposition()
	}
	s.releaseView()
	s.panelUpdates = panelUpdates{}
	s.Scroll = nil
	s.Code = editor.State{Buffer: s.Code.Buffer}
	if !retain {
		s.discardDocument()
		s.Markdown = markdowneditor.State{}
		return
	}
	// Only a new edit or an explicit change to auto-save may arm a timer on
	// the next host.
	s.lastAutoSave = true
	if s.draft.kind == FileKindMarkdown {
		source := s.Markdown.SourceState()
		*source = editor.State{Buffer: source.Buffer, KeepScrollbars: source.KeepScrollbars, NoScrollPastEnd: source.NoScrollPastEnd}
	}
	s.editorChanged()
}

func (s *FileViewState) ownsDocument(root string, key filesDocSyncKey) bool {
	return s.documentRoot == root && s.draft.path == key.path && s.draft.kind == key.kind
}

func (s *FileViewState) discardDocument() {
	hadMarkdown := s.draft.kind == FileKindMarkdown
	s.draft = filesDocSyncKey{}
	s.documentRoot = ""
	s.scopeKey = ""
	s.Code.Buffer = nil
	if hadMarkdown {
		s.Markdown.SetMarkdown("")
	}
	s.lastAutoSave = false
	s.editorChanged()
}

// Reset cancels pending auto-save timers, dismisses embedded editor and viewer
// overlays, and clears the retained draft, undo history, and view handles while
// keeping FileViewState reusable for another document or remount. Safe on a nil
// receiver and idempotent.
func (s *FileViewState) Reset() {
	if s != nil {
		s.releaseView()
		s.discardDocument()
	}
}

func (s *FileViewState) applyEditorPrefs(prefs *FilesPrefs) {
	if prefs == nil {
		return
	}
	applyEditorStatePrefs(&s.Code, prefs.Editor)
	applyEditorStatePrefs(s.Markdown.SourceState(), prefs.Editor)
	s.prefsRev++
}

func (s *FileViewState) cancelAutoSave() {
	s.timer.invalidate()
	s.autoSavePending = false
	s.autoSaveTarget = filesDocSyncKey{}
	s.autoSaveDue = time.Time{}
}

func (s *FileViewState) scheduleAutoSave(autoSave bool, key filesDocSyncKey, dirty, canSave bool) {
	c := ui.Current()
	if c == nil || c.WindowHidden().Peek() || !autoSave || !canSave || key.path == "" || !dirty {
		s.cancelAutoSave()
		return
	}
	s.autoSavePending = true
	s.autoSaveTarget = key
	s.autoSaveDue = c.Now().Add(filesAutoSaveDelay)
	s.timer.schedule(c, filesAutoSaveDelay, func() { s.Refresh() })
}

// reconcileAutoSave validates any armed debounce timer against the current
// snapshot's path, revision, kind, and write capability, cancelling stale
// intents so an older draft never overwrites a newer host revision.
func (s *FileViewState) reconcileAutoSave(autoSave bool, key filesDocSyncKey, dirty, canSave bool, flush func()) {
	c := ui.Current()
	if c == nil || c.WindowHidden().Peek() || s.composing() {
		s.cancelAutoSave()
		s.lastAutoSave = false
		return
	}
	if !autoSave || !canSave {
		s.cancelAutoSave()
		s.lastAutoSave = autoSave
		return
	}
	if s.autoSavePending && s.autoSaveTarget != key {
		// Target path, revision, or mode changed before debounce elapsed: cancel
		// auto-save while keeping the user's dirty draft intact for explicit save.
		s.cancelAutoSave()
	}
	if !s.lastAutoSave && dirty && !s.autoSavePending {
		// Turning AutoSave on for an already-dirty document only arms if the
		// draft matches the current host revision.
		if s.draft == key {
			s.scheduleAutoSave(autoSave, key, true, canSave)
		}
	} else if s.autoSavePending {
		if !dirty {
			s.cancelAutoSave()
		} else if now := c.Now(); !now.Before(s.autoSaveDue) {
			s.cancelAutoSave()
			if flush != nil {
				flush()
			}
		}
	}
	s.lastAutoSave = autoSave
}

// FileViewOptions configures standalone workspace document rendering, persistent
// preferences, and host callbacks for FileView. Configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type FileViewOptions struct {
	// RetainOnUnmount preserves the tab's document, unsaved changes and undo
	// history when its view unmounts. Call FileViewState.Reset when retiring
	// the tab or replacing its source.
	RetainOnUnmount bool

	// Prefs optionally supplies caller-owned persistent editor and preview
	// preferences shared across FilesPanel and FileView. When nil, FileView
	// uses an internal per-state fallback.
	Prefs *FilesPrefs
	// OnPrefsChange reports updated persistent FilesPrefs snapshots after user
	// editor, auto-save, or preview/source preference toggles.
	OnPrefsChange func(FilesPrefs)
	// RootPath supplies the root for Copy Path actions and scopes documents by default.
	RootPath prop.Text
	// ScopeKey identifies a workspace whose root may move. Use a distinct key
	// per workspace to keep drafts and undo history across RootPath changes.
	// When empty, a change of RootPath starts a new document.
	ScopeKey string
	// MissingPath is shown as secondary context when doc is nil.
	MissingPath prop.Text
	// OriginSource optionally tags image lightbox transitions (defaults to "threadpanel-file-view").
	OriginSource string
	// OriginItem optionally tags the lightbox item ID (defaults to doc.Path).
	OriginItem string
	// ReadOnly disables editing and save actions even when doc.ReadOnly is false.
	ReadOnly prop.Bool
	// CodeStyle optionally overrides the code editor syntax palette.
	CodeStyle codeblock.CodeStyle
	// ColorMode optionally overrides syntax color mode.
	ColorMode codeblock.CodeColorMode
	// OnChange fires when editable Markdown or code text changes.
	OnChange func(path, content string)
	// OnLink receives Markdown links for host navigation. With no handler they are inert.
	OnLink func(target string)
	// OnSave fires when the user saves or debounced AutoSave flushes edits.
	OnSave func(path, content string)
	// OnCopyPath optionally observes clipboard writes from the path Copy menu.
	OnCopyPath func(value string)
	// RenderHTML optionally renders custom HTML preview content when PreviewMode is true.
	RenderHTML func(doc FileDocument)
}

type fileViewStage uint8

const (
	fileViewStageMissing fileViewStage = iota
	fileViewStageLoading
	fileViewStageError
	fileViewStageTooLarge
	fileViewStageMarkdown
	fileViewStageStandard
)

type fileViewPreviewKey struct {
	active       bool
	root         string
	path         string
	revision     string
	kind         FileKind
	image        ui.ImageSource
	caption      string
	metadata     string
	sizeLabel    string
	content      string
	htmlDoc      *FileDocument
	originSource string
	originItem   string
}

type fileViewBranchKey struct {
	stage        fileViewStage
	kind         FileKind
	docGen       uint64
	previewGen   uint64
	root         string
	path         string
	revision     string
	showsPreview bool
	showCode     bool
	errText      string
	sizeLabel    string
	imgCaption   string
	imgMetadata  string
}

func (o *FileViewOptions) canPreview(doc *FileDocument, kind FileKind) bool {
	return doc != nil && (kind == FileKindImage && doc.Image != nil || kind == FileKindHTML && o.RenderHTML != nil)
}

// The source preference only applies when there is a choice. Rendering,
// buffer retention and autosave must all agree on the active mode.
func (o *FileViewOptions) displayMode(doc *FileDocument, kind FileKind, prefs *FilesPrefs) (preview, code bool) {
	preview = o.canPreview(doc, kind) && (prefs.PreviewMode() || !doc.hasSource())
	return preview, doc.display(kind).ShowsCodeEditor(preview)
}

func computeFileViewBranch(state *FileViewState, prefs *FilesPrefs, rootPath string, doc *FileDocument, o FileViewOptions) fileViewBranchKey {
	if doc == nil {
		return fileViewBranchKey{stage: fileViewStageMissing, root: rootPath}
	}
	if doc.Loading {
		return fileViewBranchKey{stage: fileViewStageLoading, root: rootPath}
	}
	if doc.Error != "" {
		return fileViewBranchKey{stage: fileViewStageError, root: rootPath, errText: doc.Error}
	}
	if doc.TooLarge {
		return fileViewBranchKey{stage: fileViewStageTooLarge, root: rootPath, path: doc.Path, revision: doc.Revision, sizeLabel: doc.SizeLabel}
	}
	kind := resolveDocumentKind(doc)
	if kind == FileKindMarkdown {
		return fileViewBranchKey{
			stage:  fileViewStageMarkdown,
			kind:   kind,
			docGen: state.documentGeneration().Peek(),
			root:   rootPath,
			path:   doc.Path,
		}
	}
	showsPreview, showCode := o.displayMode(doc, kind, prefs)
	key := fileViewBranchKey{
		stage:        fileViewStageStandard,
		kind:         kind,
		docGen:       state.documentGeneration().Peek(),
		root:         rootPath,
		path:         doc.Path,
		showsPreview: showsPreview,
		showCode:     showCode,
	}
	if showsPreview {
		key.previewGen = state.previewGen
		key.revision = doc.Revision
		key.sizeLabel = doc.SizeLabel
		key.imgCaption = doc.ImageCaption
		key.imgMetadata = doc.ImageMetadata
	} else if !showCode {
		key.revision = doc.Revision
		key.sizeLabel = doc.SizeLabel
		key.imgCaption = doc.ImageCaption
		key.imgMetadata = doc.ImageMetadata
	}
	return key
}

// FileView renders a single promoted workspace file tab (Markdown with a single
// unified 36-DIP header, or Code/Image/HTML/Binary with a 36-DIP sub-header),
// sharing editor preferences, auto-save debounce, status guards, and language
// detection with FilesPanel. Supply a retained, non-nil state per open file tab.
func FileView(state *FileViewState, doc *ui.Signal[*FileDocument], o FileViewOptions) ui.Element {
	if state == nil {
		panic("threadpanel: FileView requires a non-nil *FileViewState")
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	retain := o.RetainOnUnmount
	owner := mount.Bind(state, func(s *FileViewState) { s.unmount(retain) })

	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}

	readDoc := func() *FileDocument {
		state.changes()
		return readPtr(doc)
	}
	readRO := func() bool {
		d := readDoc()
		return prop.ReadBool(o.ReadOnly) || (d != nil && d.ReadOnly)
	}
	readCanSave := func() bool {
		return !readRO() && o.OnSave != nil
	}
	readAutoSaveActive := func() bool {
		state.changes()
		return prefs.AutoSave && readCanSave()
	}

	branchSig := ui.NewSignal(fileViewBranchKey{}).OwnedWrite()
	prefsRevSig := ui.NewSignal(state.prefsRev).OwnedWrite()

	reconcileCurrent := func() {
		d := peekPtr(doc)
		if d == nil || d.Loading || d.Error != "" || d.TooLarge {
			state.cancelAutoSave()
			return
		}
		kind := resolveDocumentKind(d)
		ro := readers.PeekBool(o.ReadOnly) || d.ReadOnly
		canSave := !ro && o.OnSave != nil
		key := filesDocSyncKey{path: d.Path, revision: d.Revision, kind: kind}
		if kind == FileKindMarkdown {
			dirty := ui.Untrack(func() bool { return state.Markdown.Dirty() })
			state.reconcileAutoSave(prefs.AutoSave, key, dirty, canSave, func() {
				if !canSave || state.composing() || !state.ownsDocument(readers.PeekText(o.RootPath), key) {
					return
				}
				md := readers.UntrackValue(func() string { return state.Markdown.Markdown() })
				state.cancelAutoSave()
				o.OnSave(d.Path, md)
				if state.ownsDocument(readers.PeekText(o.RootPath), key) && readers.UntrackValue(func() string { return state.Markdown.Markdown() }) == md {
					readers.Untrack(func() { state.Markdown.MarkSaved() })
					state.draft = key
				}
			})
			return
		}
		_, showCode := o.displayMode(d, kind, prefs)
		if !showCode {
			state.cancelAutoSave()
			return
		}
		dirty := state.Code.Buffer != nil && state.Code.Buffer.Modified()
		state.reconcileAutoSave(prefs.AutoSave, key, dirty, canSave, func() {
			if !canSave || state.Code.Buffer == nil || state.composing() || !state.ownsDocument(readers.PeekText(o.RootPath), key) {
				return
			}
			buf := state.Code.Buffer
			ver := buf.Version()
			body := buf.String()
			state.cancelAutoSave()
			o.OnSave(d.Path, body)
			if state.Code.Buffer == buf && buf.Version() == ver && state.ownsDocument(readers.PeekText(o.RootPath), key) {
				buf.MarkSaved()
				state.draft = key
				state.syncCodeBuffer(buf)
				state.Refresh()
			}
		})
	}

	hidden := c.WindowHidden()
	// Observe a mark only when a new revision is waiting. The input method
	// can clear its mark just before delivering committed text in the same
	// event. Let the editor finish that edit before retrying the revision.
	readers.WatchBool(func() bool {
		d := readDoc()
		if d == nil || state.draft.path != d.Path || state.draft.revision == d.Revision {
			return false
		}
		if state.draft.kind == FileKindMarkdown {
			return state.Markdown.Composing()
		}
		return state.Code.Composing()
	}, func(active, prev bool) {
		if !active && prev {
			c.Post(func() {
				if owner.Owner() == state && !state.HasUnsavedChanges() {
					state.Refresh()
				}
			})
		}
	})
	initialized := false
	readers.WatchChange(func() any {
		d := readPtr(doc)
		rev := state.changes()
		ro := prop.ReadBool(o.ReadOnly)
		h := hidden.Get()
		rp := prop.ReadText(o.RootPath)
		return struct {
			d      *FileDocument
			rev    uint64
			ro     bool
			hidden bool
			root   string
		}{d, rev, ro, h, rp}
	}, func() {
		d := peekPtr(doc)
		prepareFileView(state, d, o)
		prefsRevSig.Set(state.prefsRev)
		nextBranch := computeFileViewBranch(state, prefs, readers.PeekText(o.RootPath), d, o)
		if !initialized || branchSig.Peek() != nextBranch {
			initialized = true
			branchSig.Set(nextBranch)
		}
		reconcileCurrent()
	})

	root := panelFrame()
	return root.Children(func() {
		mount.KeyedAny(func() any { return branchSig.Get() }, func(raw any) {
			branch := raw.(fileViewBranchKey)
			d := peekPtr(doc)
			switch branch.stage {
			case fileViewStageMissing:
				state.cancelAutoSave()
				ui.Column().Key("file-view-missing").Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Padding(theme.SpaceSection), style.Gap(theme.SpaceMicro)).Children(func() {
					ui.Text(i18n.Live(c, "threadPanelFileNotFound")).Style(paintutil.SecondaryBody(tokens))
					mount.OptionalText(o.MissingPath, paintutil.MutedCaption(tokens))
				})
			case fileViewStageLoading:
				state.cancelAutoSave()
				ui.Column().Key("file-view-loading").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
					renderFilesLoadingState()
				})
			case fileViewStageError:
				state.cancelAutoSave()
				ui.Column().Key("file-view-error").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
					renderFilesErrorState(branch.errText)
				})
			case fileViewStageTooLarge:
				state.cancelAutoSave()
				ui.Column().Key("file-view-large").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
					renderFilesNoticeCard(icons.FileWarning(),
						i18n.Live(c, "threadPanelFilesTooLargeTitle"),
						prop.Str(joinMiddleDot(pathcore.LiteralBase(branch.path), branch.sizeLabel)),
						i18n.Live(c, "threadPanelFilesTooLargeDetail"),
						branch.path, nil, nil, nil)
				})
			case fileViewStageMarkdown:
				renderFileViewMarkdown(state, prefs, doc, d, o, readRO, readCanSave, readAutoSaveActive)
			default:
				renderFileViewStandard(state, prefs, doc, d, o, branch, readRO, readCanSave, readAutoSaveActive, prefsRevSig)
			}
		})
	})
}

func observeFileViewHeight(state *FileViewState, el ui.Element, hasSubHeader bool) func() float32 {
	c := ui.Current()
	el.Ref(&state.bodyHandle)
	ui.OnCleanup(func() {
		if state.bodyHandle == el {
			state.bodyHandle = ui.Element{}
		}
	})
	hSig := ui.NewSignal(state.lastBodyH).OwnedWrite()
	lastSize := ui.Size{Width: state.lastBodyW, Height: state.lastBodyH}
	mount.WatchSize(el, &lastSize, func(wChanged, hChanged bool) {
		if wChanged {
			state.lastBodyW = lastSize.Width
		}
		if hChanged {
			state.lastBodyH = lastSize.Height
			hSig.Set(lastSize.Height)
		}
	})
	return func() float32 {
		if h := hSig.Get(); isFinitePositive(h) {
			return max(fileViewMinBodyH, h)
		}
		winH := c.Size().Get().Height
		inset := float32(72)
		if hasSubHeader {
			inset += fileViewSubHeaderHeight
		}
		if winH > inset {
			return max(fileViewMinBodyH, winH-inset)
		}
		return fileViewDefaultBodyH
	}
}
