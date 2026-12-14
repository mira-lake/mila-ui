package threadpanel

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/menu"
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
// zero value is ready to use. With RetainOnUnmount, call Close when the tab
// closes permanently. Use a separate state for each tab, even for the same file.
type FileViewState struct {
	panelUpdates
	documentRoot string
	draft        filesDocSyncKey
	docGen       uint64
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

// releaseView cancels work belonging to the old host without saving the draft.
func (s *FileViewState) releaseView() {
	retireEditor(s.codeHandle)
	s.Markdown.Close()
	s.ImageViewer.Close()
	s.cancelAutoSave()
	s.codeHandle, s.bodyHandle = ui.Element{}, ui.Element{}
	s.previewKey = fileViewPreviewKey{}
	s.editorMenu = filesEditorMenuBools{}
	s.optionsMenuOpen, s.pathMenuOpen = false, false
	s.fileEdits = fileEdits{}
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
}

func (s *FileViewState) ownsDocument(root string, key filesDocSyncKey) bool {
	return s.documentRoot == root && s.draft.path == key.path && s.draft.kind == key.kind
}

func (s *FileViewState) discardDocument() {
	hadMarkdown := s.draft.kind == FileKindMarkdown
	s.draft = filesDocSyncKey{}
	s.documentRoot = ""
	s.Code.Buffer = nil
	if hadMarkdown {
		s.Markdown.SetMarkdown("")
	}
	s.lastAutoSave = false
}

// Close cancels pending saves, releases the active view and discards the
// retained draft and its undo history. It is safe to call more than once.
func (s *FileViewState) Close() {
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
	if c == nil || c.WindowHidden().Peek() || s.marked != nil {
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
	// history when its view unmounts. Close the state when retiring the tab
	// or replacing its source.
	RetainOnUnmount bool

	// Prefs optionally supplies caller-owned persistent editor and preview
	// preferences shared across FilesPanel and FileView. When nil, FileView
	// uses an internal per-state fallback.
	Prefs *FilesPrefs
	// OnPrefsChange reports updated persistent FilesPrefs snapshots after user
	// editor, auto-save, or preview/source preference toggles.
	OnPrefsChange func(FilesPrefs)
	// RootPath scopes document identity and supplies the root for Copy Path actions.
	RootPath prop.Text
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
	dualToggle   bool
	errText      string
	sizeLabel    string
	imgCaption   string
	imgMetadata  string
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
			docGen: state.docGen,
			root:   rootPath,
			path:   doc.Path,
		}
	}
	previewMode := prefs.PreviewMode()
	canPreviewImage := kind == FileKindImage && doc.Image != nil
	canPreviewHTML := kind == FileKindHTML && o.RenderHTML != nil
	showsPreview := (canPreviewImage && previewMode) || (canPreviewHTML && previewMode)
	showCode := kind == FileKindCode || (!showsPreview && (kind == FileKindImage || kind == FileKindHTML) && doc.Content != "")
	dualToggle := (canPreviewImage || canPreviewHTML) && doc.Content != ""
	key := fileViewBranchKey{
		stage:        fileViewStageStandard,
		kind:         kind,
		docGen:       state.docGen,
		root:         rootPath,
		path:         doc.Path,
		showsPreview: showsPreview,
		showCode:     showCode,
		dualToggle:   dualToggle,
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
	mount.Bind(state, func(s *FileViewState) { s.unmount(retain) })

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
				if !canSave || state.marked != nil || !state.ownsDocument(readers.PeekText(o.RootPath), key) {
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
		previewMode := prefs.PreviewMode()
		showsPreview := (kind == FileKindImage && d.Image != nil && previewMode) || (kind == FileKindHTML && o.RenderHTML != nil && previewMode)
		showCode := kind == FileKindCode || (!showsPreview && (kind == FileKindImage || kind == FileKindHTML) && d.Content != "")
		if !showCode {
			state.cancelAutoSave()
			return
		}
		dirty := state.Code.Buffer != nil && state.Code.Buffer.Modified()
		state.reconcileAutoSave(prefs.AutoSave, key, dirty, canSave, func() {
			if !canSave || state.Code.Buffer == nil || state.marked != nil || !state.ownsDocument(readers.PeekText(o.RootPath), key) {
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
				state.lastCodeBuf = buf
				state.lastCodeVer = buf.Version()
				state.Refresh()
			}
		})
	}

	hidden := c.WindowHidden()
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

func renderFileViewMarkdown(
	state *FileViewState,
	prefs *FilesPrefs,
	docSig *ui.Signal[*FileDocument],
	doc *FileDocument,
	o FileViewOptions,
	readRO func() bool,
	readCanSave func() bool,
	readAutoSaveActive func() bool,
) ui.Element {
	if doc == nil {
		return ui.Box()
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	docPath := doc.Path
	name, dir := pathcore.SplitDisplayPath(docPath)
	if name == "" {
		name = docPath
	}

	currentKey := func() filesDocSyncKey {
		rev := doc.Revision
		if cur := peekPtr(docSig); cur != nil && cur.Path == docPath {
			rev = cur.Revision
		}
		return filesDocSyncKey{path: docPath, revision: rev, kind: FileKindMarkdown}
	}

	var saveMD func(string)
	if o.OnSave != nil {
		onSave := o.OnSave
		saveMD = func(md string) {
			key := currentKey()
			rootPath := readers.PeekText(o.RootPath)
			if !ui.Untrack(readCanSave) || state.marked != nil || !state.ownsDocument(rootPath, key) {
				return
			}
			state.cancelAutoSave()
			onSave(docPath, md)
			if state.ownsDocument(rootPath, key) && readers.UntrackValue(func() string { return state.Markdown.Markdown() }) == md {
				readers.Untrack(func() { state.Markdown.MarkSaved() })
				state.draft = key
			}
		}
	}

	root := ui.Column().Key("file-view").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip))
	fullH := observeFileViewHeight(state, root, false)
	root.Children(func() {
		changed := func(md string, edited bool) {
			key := currentKey()
			if ui.Untrack(readRO) || state.marked != nil || !state.ownsDocument(readers.PeekText(o.RootPath), key) {
				return
			}
			if ui.Untrack(readAutoSaveActive) && state.draft == key {
				state.scheduleAutoSave(prefs.AutoSave, key, ui.Untrack(func() bool { return state.Markdown.Dirty() }), ui.Untrack(readCanSave))
			}
			if edited && o.OnChange != nil {
				o.OnChange(docPath, md)
			}
		}
		handle := markdowneditor.MarkdownEditor(&state.Markdown, markdowneditor.Options{
			Label:             prop.Str(docPath),
			Frameless:         true,
			HideStatus:        true,
			Height:            ui.Untrack(fullH),
			ReadOnly:          readRO,
			CodeStyle:         o.CodeStyle,
			ColorMode:         o.ColorMode,
			HideSaveWhenClean: true,
			OnLink:            markdownLink(o.OnLink),
			AutoSave:          readAutoSaveActive,
			Leading: func() {
				idRow := ui.Row().Key("file-view-md-leading").Style(style.Shrink(1), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceMicro)).Tooltip(docPath)
				idRow.Children(func() {
					icons.DrawFileType(docPath, theme.IconSmall, theme.Tint{})
					ui.Text(name).Style(paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens), style.FontWeight(600), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(1))
					if dir != "" {
						ui.Text(dir).Style(paintutil.MutedCaption(tokens), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(2))
					}
					ui.Show(func() bool { return !readRO() && state.Markdown.Dirty() && !readAutoSaveActive() }, func() {
						badge.Badge(badge.Options{
							Dot:   true,
							Tone:  func() badge.Tone { return badge.BadgeWarning },
							Label: i18n.Live(c, "threadPanelFilesUnsaved"),
						}).Key("dirty").Style(style.Width(6), style.Height(6))
					})
				})
				attachFileViewPathContextMenu(idRow, state, o.RootPath, docPath, o.OnCopyPath)
			},
			TrailingActions: func() {
				divider.Divider(divider.Options{
					Orientation: ui.Vertical,
					Hairline:    true,
					Length:      16,
					Decorative:  true,
				}).Key("file-view-md-options-divider").Style(style.Margin(0, theme.SpaceHairline))
				renderFileViewOptionsMenu(state, prefs, o.OnPrefsChange, readCanSave)
			},
			OnChange: func(md string) { changed(md, true) },
			OnSave:   saveMD,
		}).Key("file-view-md").Style(style.Width(style.Fill), style.MinWidth(0), style.Height(fullH))
		state.watchComposition(state.Markdown.SourceState(), handle, func() { state.cancelAutoSave() }, func(edited bool) {
			changed(readers.UntrackValue(func() string { return state.Markdown.Markdown() }), edited)
		})
	})
	return root
}

func renderFileViewStandard(
	state *FileViewState,
	prefs *FilesPrefs,
	docSig *ui.Signal[*FileDocument],
	doc *FileDocument,
	o FileViewOptions,
	branch fileViewBranchKey,
	readRO func() bool,
	readCanSave func() bool,
	readAutoSaveActive func() bool,
	prefsRevSig *ui.Signal[uint64],
) ui.Element {
	if doc == nil {
		return ui.Box()
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	docPath := doc.Path
	kind := branch.kind
	name, dir := pathcore.SplitDisplayPath(docPath)
	if name == "" {
		name = docPath
	}
	showsPreview := branch.showsPreview
	showCode := branch.showCode
	dualToggle := branch.dualToggle

	currentKey := func() filesDocSyncKey {
		rev := doc.Revision
		if cur := peekPtr(docSig); cur != nil && cur.Path == docPath {
			rev = cur.Revision
		}
		return filesDocSyncKey{path: docPath, revision: rev, kind: kind}
	}

	var saveCode func()
	if showCode && o.OnSave != nil {
		onSave := o.OnSave
		saveCode = func() {
			key := currentKey()
			rootPath := readers.PeekText(o.RootPath)
			if !ui.Untrack(readCanSave) || state.Code.Buffer == nil || state.marked != nil || !state.ownsDocument(rootPath, key) {
				return
			}
			buf := state.Code.Buffer
			ver := buf.Version()
			body := buf.String()
			state.cancelAutoSave()
			onSave(docPath, body)
			if state.Code.Buffer == buf && buf.Version() == ver && state.ownsDocument(rootPath, key) {
				buf.MarkSaved()
				state.draft = key
				state.lastCodeBuf = buf
				state.lastCodeVer = buf.Version()
				state.Refresh()
			}
		}
	}

	editableCode := func() bool { return showCode && !readRO() }
	codeVer := func() uint64 {
		state.changes()
		if !showCode {
			return 0
		}
		return state.Code.Version()
	}
	dirtyState := ui.NewMemo(func() bool {
		codeVer()
		return fileTools(nil, &state.Code, kind, editableCode()).dirty
	})
	canUndoState := ui.NewMemo(func() bool {
		codeVer()
		return editableCode() && state.Code.Buffer != nil && state.Code.Buffer.CanUndo()
	})
	canRedoState := ui.NewMemo(func() bool {
		codeVer()
		return editableCode() && state.Code.Buffer != nil && state.Code.Buffer.CanRedo()
	})

	return ui.Column().Key("file-view").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
		ui.Row().Key("file-view-bar").Style(
			style.Width(style.Fill),
			style.Height(fileViewSubHeaderHeight),
			style.NoShrink(true),
			style.MinWidth(0),
			style.Padding(0, theme.SpaceTight),
			style.Gap(theme.SpaceMicro),
			style.Align(style.Center),
			paintutil.SurfaceSubtle(tokens),
			seamBorderColor(tokens),
			style.BorderWidth(0, 0, theme.BorderWidthBase, 0),
		).Children(func() {
			idRow := ui.Row().Key("file-view-identity").Style(style.Shrink(1), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceMicro)).Tooltip(docPath)
			idRow.Children(func() {
				icons.DrawFileType(docPath, theme.IconSmall, theme.Tint{})
				ui.Text(name).Style(paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens), style.FontWeight(600), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(1))
				if dir != "" {
					ui.Text(dir).Style(paintutil.MutedCaption(tokens), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(2))
				}
				ui.Show(func() bool { return dirtyState.Get() && !readAutoSaveActive() }, func() {
					badge.Badge(badge.Options{
						Dot:   true,
						Tone:  func() badge.Tone { return badge.BadgeWarning },
						Label: i18n.Live(c, "threadPanelFilesUnsaved"),
					}).Key("dirty").Style(style.Width(6), style.Height(6))
				})
			})
			attachFileViewPathContextMenu(idRow, state, o.RootPath, docPath, o.OnCopyPath)

			ui.Box().Style(style.Grow(1), style.MinWidth(0)).AccessHidden(true)

			ui.Show(editableCode, func() {
				undoLabel := i18n.Live(c, "markdownEditorUndo")
				undoTip := func() string { return undoLabel() + " (" + filesShortcutHint("⌘Z", "Ctrl+Z") + ")" }
				bindPanelClick(button.IconButton(undoLabel, icons.Undo2(), button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				}).Disabled(func() bool { return !canUndoState.Get() }).Key("code-undo").KeepFocus().Tooltip(undoTip).Description(undoTip).
					KeyShortcuts(ui.Cmd, ui.KeyZ), func() {
					defer state.Refresh()
					if !state.Code.Run(editor.Undo) && state.Code.Buffer != nil {
						state.Code.Buffer.Undo()
					}
				})
				redoLabel := i18n.Live(c, "markdownEditorRedo")
				redoTip := func() string { return redoLabel() + " (" + filesShortcutHint("⇧⌘Z", "Ctrl+Shift+Z") + ")" }
				bindPanelClick(button.IconButton(redoLabel, icons.Redo2(), button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				}).Disabled(func() bool { return !canRedoState.Get() }).Key("code-redo").KeepFocus().Tooltip(redoTip).Description(redoTip).
					KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyZ), func() {
					defer state.Refresh()
					if !state.Code.Run(editor.Redo) && state.Code.Buffer != nil {
						state.Code.Buffer.Redo()
					}
				})
				if dualToggle || showCode {
					divider.Divider(divider.Options{
						Orientation: ui.Vertical,
						Hairline:    true,
						Length:      16,
						Decorative:  true,
					}).Key("code-divider").Style(style.Margin(0, theme.SpaceHairline))
				}
			})

			if saveCode != nil {
				ui.Show(func() bool { return editableCode() && readCanSave() && !readAutoSaveActive() && dirtyState.Get() }, func() {
					saveLabel := i18n.Live(c, "threadPanelFilesSave")
					saveTip := func() string { return saveLabel() + " (" + filesShortcutHint("⌘S", "Ctrl+S") + ")" }
					bindPanelClick(button.IconButton(saveLabel, icons.Save(), button.Style{
						Variant: button.Primary,
						Size:    button.Compact,
					}).Key("save-code").KeepFocus().Tooltip(saveTip).Description(saveTip).
						KeyShortcuts(ui.Cmd, ui.KeyS), saveCode)
				})
			}

			if dualToggle {
				previewMode := func() bool { state.changes(); return prefs.PreviewMode() }
				lbl := func() string {
					if !previewMode() {
						return panelTextIn(c, "threadPanelFilesViewPreview", nil)
					}
					return panelTextIn(c, "threadPanelFilesViewSource", nil)
				}
				bindPanelClick(button.Button(lbl, button.Options{
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     button.Compact,
						IconOnly: true,
						Selected: func() bool { return !previewMode() },
					},
					Icon: func() *ui.SVG {
						if !previewMode() {
							return icons.Eye()
						}
						return icons.Code()
					},
				}).Key("toggle-preview").KeepFocus().Tooltip(lbl), func() {
					defer state.Refresh()
					prefs.DisablePreview = !prefs.DisablePreview
					notifyFilesPrefsChange(o.OnPrefsChange, prefs)
				})
			}

			if showCode {
				renderFileViewOptionsMenu(state, prefs, o.OnPrefsChange, readCanSave)
			}
		})

		body := ui.Column().Key("file-view-body").Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip))
		var bodyH func() float32
		if showCode {
			bodyH = observeFileViewHeight(state, body, true)
		}
		body.Children(func() {
			switch {
			case kind == FileKindBinary:
				ui.Column().Key("file-view-bin").Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Padding(theme.SpaceSection), style.Gap(theme.SpaceMicro)).Children(func() {
					ui.Icon(icons.Binary()).Style(style.Width(theme.IconDefault), style.Height(theme.IconDefault), paintutil.MutedText(tokens)).AccessHidden(true)
					ui.Text(i18n.Live(c, "threadPanelFilesBinaryTitle")).Style(paintutil.PrimaryBody(tokens), style.FontWeight(600))
					if doc.SizeLabel != "" {
						ui.Text(doc.SizeLabel).Style(paintutil.MutedCaption(tokens), style.FontFeatures("tnum"))
					}
				})
			case showsPreview && kind == FileKindImage:
				// A size notification arrives after layout. Keep the laid-out
				// thumbnail mounted so the first click has a live target.
				pane, window := body.Size(), c.Size()
				size := ui.NewMemoFunc(func() *ui.Size {
					v := pane.Get()
					if !isFinitePositive(v.Width) || !isFinitePositive(v.Height) {
						v = window.Get()
						v.Height -= 72 + fileViewSubHeaderHeight
					}
					v.Height = max(fileViewMinBodyH, v.Height)
					return &v
				}, func(a, b *ui.Size) bool { return *a == *b })
				src := o.OriginSource
				if src == "" {
					src = "threadpanel-file-view"
				}
				itemID := o.OriginItem
				if itemID == "" {
					itemID = docPath
				}
				ui.ScrollView().Key("img-scroll").TrackScroll(scrollState(&state.Scroll)).Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
					ui.Column().Key("img-stage").Style(style.Width(style.Fill), style.MinHeight(func() float32 { return size.Get().Height }), style.Align(style.Center), style.Justify(style.Center), style.Padding(theme.SpaceSection), style.Gap(theme.SpaceTight)).Children(func() {
						ui.DynamicOn(func() uint64 {
							v := size.Get()
							w := min(640, max(200, v.Width-2*theme.SpaceSection))
							h := min(460, max(160, v.Height-112))
							return (uint64(math.Float32bits(w)) << 32) | uint64(math.Float32bits(h))
						}, func(bits uint64) {
							w := math.Float32frombits(uint32(bits >> 32))
							h := math.Float32frombits(uint32(bits))
							imageviewer.Thumbnail(&state.ImageViewer, imageviewer.Item{
								Origin:   imageviewer.Origin{Source: src, Item: itemID},
								Image:    doc.Image,
								Title:    name,
								Caption:  doc.ImageCaption,
								Metadata: doc.ImageMetadata,
							}, imageviewer.ThumbnailOptions{
								Width:  w,
								Height: h,
								Fit:    ui.Contain,
							}).Key("img-thumb")
						})
						if doc.ImageCaption != "" {
							ui.Text(doc.ImageCaption).Style(paintutil.SecondaryCaption(tokens))
						}
					})
				})
				imageviewer.Viewer(&state.ImageViewer, imageviewer.Options{}).Key("img-viewer")
			case showsPreview && kind == FileKindHTML:
				o.RenderHTML(*doc)
			case showCode:
				// The native editor reads the locale while mounting its commands; defer
				// locale remounts during active IME composition and rebind watchCode per mount.
				appliedLocale := state.deferredLocale(c)
				mount.KeyedString(appliedLocale.Get, func(_ string) {
					renderFileViewCodeEditor(state, prefs, docSig, doc, o, kind, bodyH, readRO, readCanSave, saveCode, prefsRevSig)
				})
			case kind == FileKindImage:
				renderFilesNoticeCard(icons.Image(),
					i18n.Live(c, "threadPanelFilesImageUnavailable"),
					prop.Str(joinMiddleDot(name, joinMiddleDot(doc.ImageMetadata, doc.SizeLabel))),
					nil, "", nil, nil, nil)
			default:
				renderFilesNoticeCard(icons.Globe(),
					i18n.Live(c, "threadPanelFilesHTMLNoticeTitle"),
					prop.Str(joinMiddleDot(name, doc.SizeLabel)),
					i18n.Live(c, "threadPanelFilesHTMLNoticeDetail"),
					"", nil, nil, nil)
			}
		})
	})
}

func renderFileViewCodeEditor(
	state *FileViewState,
	prefs *FilesPrefs,
	docSig *ui.Signal[*FileDocument],
	doc *FileDocument,
	o FileViewOptions,
	kind FileKind,
	bodyH func() float32,
	readRO func() bool,
	readCanSave func() bool,
	saveCode func(),
	prefsRevSig *ui.Signal[uint64],
) {
	docPath := doc.Path
	currentKey := func() filesDocSyncKey {
		rev := doc.Revision
		if cur := peekPtr(docSig); cur != nil && cur.Path == docPath {
			rev = cur.Revision
		}
		return filesDocSyncKey{path: docPath, revision: rev, kind: kind}
	}

	codeEl := codeeditor.CodeEditor(&state.Code, codeeditor.Options{
		Label:      prop.Str(docPath),
		Frameless:  true,
		HideHeader: true,
		HideStatus: true,
		Height:     ui.Untrack(bodyH),
		ReadOnly:   readRO,
		Style:      o.CodeStyle,
		ColorMode:  o.ColorMode,
		OnSave:     saveCode,
		Revision:   prefsRevSig.Get,
	}).Key("file-view-code").Style(style.Height(bodyH)).Ref(&state.codeHandle)
	ui.OnCleanup(func() {
		if state.codeHandle == codeEl {
			state.codeHandle = ui.Element{}
		}
	})

	state.watchCode(&state.Code, codeEl, func() { state.cancelAutoSave() }, func(buf *editor.Buffer, edited bool) {
		key := currentKey()
		if !ui.Untrack(readRO) && state.marked == nil && state.ownsDocument(readers.PeekText(o.RootPath), key) {
			canSave := ui.Untrack(readCanSave)
			if prefs.AutoSave && canSave && state.draft == key {
				state.scheduleAutoSave(prefs.AutoSave, key, buf.Modified(), canSave)
			}
			if edited && o.OnChange != nil {
				o.OnChange(docPath, buf.String())
			}
		}
	})
}

func renderFileViewOptionsMenu(state *FileViewState, prefs *FilesPrefs, onPrefsChange func(FilesPrefs), showAutoSave func() bool) {
	c := ui.Current()
	lbl := i18n.Live(c, "threadPanelFilesOptions")
	menu.DropdownMenu(state.bindBool(&state.optionsMenuOpen), func() []menu.MenuGroup {
		state.changes()
		return buildFilesEditorOptionGroups(c, &prefs.AutoSave, &prefs.Editor, &state.editorMenu, showAutoSave())
	}, menu.Options{
		Label:     lbl,
		Placement: menu.MenuBelowEnd,
		MaxHeight: 480,
		Trigger: button.Options{
			Icon: icons.Ellipsis,
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			},
		},
		OnAction: func(id string) {
			defer state.Refresh()
			if handleFilesEditorOptionAction(id, &prefs.AutoSave, &prefs.Editor, &state.editorMenu, func() { state.cancelAutoSave() }, func() {
				state.applyEditorPrefs(prefs)
			}) {
				notifyFilesPrefsChange(onPrefsChange, prefs)
			}
		},
	}).Key("file-view-options").Tooltip(lbl)
}

func attachFileViewPathContextMenu(target ui.Element, state *FileViewState, rootPath prop.Text, docPath string, onCopy func(string)) {
	if docPath == "" {
		return
	}
	c := ui.Current()
	menu.ContextMenu(target, state.bindBool(&state.pathMenuOpen), func() []menu.MenuGroup {
		return []menu.MenuGroup{
			{ID: "copy", Items: []menu.Entry{copyPathMenuEntry(c, docPath, false)}},
		}
	}, menu.ContextMenuOptions{
		Title: prop.Str(pathcore.LiteralBase(docPath)),
		Label: panelTextLive("threadPanelCopy", nil),
		OnAction: func(id string) {
			handleCopyPathAction(id, readers.PeekText(rootPath), docPath, onCopy)
		},
	})
}

func prepareFileView(state *FileViewState, doc *FileDocument, o FileViewOptions) {
	ready := doc != nil && doc.Error == "" && !doc.Loading && !doc.TooLarge
	kind := resolveDocumentKind(doc)
	rootPath := readers.PeekText(o.RootPath)
	if state.draft.kind != FileKindAuto && (state.documentRoot != rootPath ||
		doc != nil && state.draft.path != doc.Path || ready && state.draft.kind != kind) {
		state.Close()
		state.docGen++
	} else if state.documentRoot != rootPath {
		state.optionsMenuOpen, state.pathMenuOpen = false, false
		if state.previewKey.active {
			state.ImageViewer.Close()
			state.previewKey = fileViewPreviewKey{}
		}
	}
	state.documentRoot = rootPath
	if !ready {
		state.cancelAutoSave()
		retireEditor(state.codeHandle)
		state.Markdown.Close()
		if state.previewKey.active {
			state.ImageViewer.Close()
			state.previewKey = fileViewPreviewKey{}
		}
		return
	}
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}

	// A newer revision can refresh a clean view. Keep dirty drafts bound to
	// their original revision, so the new revision cannot arm an old save.
	key := filesDocSyncKey{path: doc.Path, revision: doc.Revision, kind: kind}
	if kind == FileKindMarkdown {
		if state.previewKey.active {
			state.ImageViewer.Close()
			state.previewKey = fileViewPreviewKey{}
		}
		if state.draft != key && (state.draft.kind == FileKindAuto || !ui.Untrack(func() bool { return state.Markdown.Dirty() })) {
			doc.loadMarkdown(&state.Markdown)
			state.draft = key
			state.docGen++
			state.cancelAutoSave()
		}
		state.applyEditorPrefs(prefs)
		return
	}
	preview := prefs.PreviewMode() && ((kind == FileKindHTML && o.RenderHTML != nil) || (kind == FileKindImage && doc.Image != nil))
	showCode := kind == FileKindCode || (!preview && (kind == FileKindHTML || kind == FileKindImage) && doc.Content != "")
	if preview {
		var htmlDoc *FileDocument
		var content string
		if kind == FileKindHTML {
			htmlDoc = doc
			content = doc.Content
		}
		nextPreview := fileViewPreviewKey{
			active:       true,
			root:         rootPath,
			path:         doc.Path,
			revision:     doc.Revision,
			kind:         kind,
			image:        doc.Image,
			caption:      doc.ImageCaption,
			metadata:     doc.ImageMetadata,
			sizeLabel:    doc.SizeLabel,
			content:      content,
			htmlDoc:      htmlDoc,
			originSource: o.OriginSource,
			originItem:   o.OriginItem,
		}
		if state.previewKey != nextPreview {
			if state.previewKey.active && state.previewKey.kind == FileKindImage {
				state.ImageViewer.Close()
			}
			state.previewKey = nextPreview
			state.previewGen++
		}
	} else if state.previewKey.active {
		if state.previewKey.kind == FileKindImage {
			state.ImageViewer.Close()
		}
		state.previewKey = fileViewPreviewKey{}
	}
	if !showCode {
		retireEditor(state.codeHandle)
		state.cancelAutoSave()
		return
	}
	if state.Code.Buffer == nil || state.draft.kind == FileKindAuto || state.draft != key && !state.Code.Buffer.Modified() {
		retireEditor(state.codeHandle)
		state.Code.Buffer = doc.newCodeBuffer()
		state.draft = key
		state.docGen++
		state.cancelAutoSave()
	}
	if state.lastCodeBuf != state.Code.Buffer {
		state.fileEdits = fileEdits{lastCodeBuf: state.Code.Buffer, lastCodeVer: state.Code.Buffer.Version()}
	}
	state.applyEditorPrefs(prefs)
}
