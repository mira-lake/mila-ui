package threadpanel

import (
	"sort"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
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
	autoSaveTarget     filesDocSyncKey
	autoSaveDue        time.Time
	lastAutoSave       bool
	optionsMenuOpen    bool
	pathMenuOpen       bool
	bodyHandle         ui.Element
	lastBodyW          float32
	lastBodyH          float32
	reveal             fileRevealState
	retainedCode       retainedCodePosition
	retainedMDSource   retainedCodePosition
	retainedRich       retainedRichPosition
	preComposeCode     retainedCodePosition
	preComposeMDSource retainedCodePosition
	restoreGen         uint64
}

type retainedCodePosition struct {
	buf       *editor.Buffer
	sels      []editor.Selection
	firstLine int
	lineOff   float64
	scrollY   float64
	scrollX   float32
	pending   bool
}

type retainedRichPosition struct {
	doc       *richtext.Document
	paraIndex int
	paraTop   float32
	pending   bool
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
	s.reveal.clearHighlight()
	s.codeHandle, s.bodyHandle = ui.Element{}, ui.Element{}
	s.previewKey = fileViewPreviewKey{}
	s.editorMenu = filesEditorMenuBools{}
	s.optionsMenuOpen, s.pathMenuOpen = false, false
	s.resetCodeBuffer(nil)
}

// Child controls have already detached. Keep the backing documents, undo
// history, and lightweight cursor/scroll positions without retaining a native
// editor's window, input or panel hooks.
func (s *FileViewState) unmount(retain bool) {
	var (
		preBuf        *editor.Buffer
		preVer        uint64
		beforeCompose editor.Snapshot
		hadCompose    bool
	)
	if retain {
		if before, ok := s.beforeComposition(); ok {
			hadCompose = true
			beforeCompose = before
			if s.draft.kind == FileKindMarkdown {
				preBuf = s.Markdown.SourceState().Buffer
			} else {
				preBuf = s.Code.Buffer
			}
			if preBuf != nil {
				preVer = preBuf.Version()
			}
		}
		s.discardCompositionWith(func(buf *editor.Buffer) {
			if s.draft.kind == FileKindMarkdown && s.Markdown.SourceState().Buffer == buf &&
				readers.UntrackValue(func() markdowneditor.Mode { return s.Markdown.Mode() }) == markdowneditor.ModeSource {
				readers.Untrack(func() { s.Markdown.Undo() })
			} else {
				buf.Undo()
			}
		})
	}
	usePreCompose := func(buf *editor.Buffer, saved retainedCodePosition) bool {
		if !hadCompose || !saved.pending || buf == nil || saved.buf != buf || preBuf != buf {
			return false
		}
		return buf.Version() != preVer || codechrome.BufferTextEquals(buf, beforeCompose.String())
	}
	s.releaseView()
	s.panelUpdates = panelUpdates{}
	s.Scroll = nil
	if retain {
		if usePreCompose(s.Code.Buffer, s.preComposeCode) {
			s.retainedCode = s.preComposeCode
		} else {
			s.retainedCode = captureCodePosition(&s.Code, s.retainedCode)
		}
	}
	s.preComposeCode = retainedCodePosition{}
	s.Code = editor.State{Buffer: s.Code.Buffer}
	if !retain {
		s.preComposeMDSource = retainedCodePosition{}
		s.reveal.forceSource, s.reveal.forcedMarkdown = false, false
		s.discardDocument()
		s.Markdown = markdowneditor.State{}
		return
	}
	// Only a new edit or an explicit change to auto-save may arm a timer on
	// the next host.
	s.lastAutoSave = true
	if s.draft.kind == FileKindMarkdown {
		source := s.Markdown.SourceState()
		if usePreCompose(source.Buffer, s.preComposeMDSource) {
			s.retainedMDSource = s.preComposeMDSource
		} else {
			s.retainedMDSource = captureCodePosition(source, s.retainedMDSource)
		}
		*source = editor.State{Buffer: source.Buffer, KeepScrollbars: source.KeepScrollbars, NoScrollPastEnd: source.NoScrollPastEnd}
	}
	s.preComposeMDSource = retainedCodePosition{}
	s.editorChanged()
}

func (s *FileViewState) clearRetainedPositions() {
	s.retainedCode = retainedCodePosition{}
	s.retainedMDSource = retainedCodePosition{}
	s.retainedRich = retainedRichPosition{}
	s.preComposeCode = retainedCodePosition{}
	s.preComposeMDSource = retainedCodePosition{}
	s.restoreGen++
}

func captureCodePosition(st *editor.State, existing retainedCodePosition) retainedCodePosition {
	if st == nil || st.Buffer == nil {
		return retainedCodePosition{}
	}
	if existing.pending && existing.buf == st.Buffer {
		return existing
	}
	return readers.UntrackValue(func() retainedCodePosition {
		sels := st.Selections()
		primary := st.Selection()
		if len(sels) > 1 {
			for i, sel := range sels {
				if sel == primary {
					copy(sels[i:], sels[i+1:])
					sels[len(sels)-1] = primary
					break
				}
			}
		}
		scrollY := st.ScrollY()
		scrollX := st.ScrollX()
		firstLine := 0
		var lineOff float64
		if n := st.Buffer.LineCount(); n > 0 && scrollY > 0 {
			lineOff = scrollY
			if first, _ := st.VisibleLines(); first >= 0 && first < n {
				top := st.LineTop(first)
				if top <= scrollY && (first+1 >= n || scrollY < st.LineTop(first+1)) {
					firstLine = first
					lineOff = max(0, scrollY-top)
				} else if st.LineTop(n) > 0 {
					idx := sort.Search(n, func(i int) bool { return st.LineTop(i) > scrollY }) - 1
					if idx < 0 {
						idx = 0
					}
					firstLine = idx
					lineOff = max(0, scrollY-st.LineTop(firstLine))
				}
			}
		}
		return retainedCodePosition{
			buf:       st.Buffer,
			sels:      sels,
			firstLine: firstLine,
			lineOff:   lineOff,
			scrollY:   scrollY,
			scrollX:   scrollX,
			pending:   true,
		}
	})
}

func editorRowHeight(st *editor.State) float64 {
	size := float64(st.Font.Size)
	if size <= 0 {
		size = 13
	}
	mult := float64(st.LineHeight)
	if mult <= 0 {
		mult = 1.5
	}
	return size * mult
}

// clampIntraBlockOffset keeps an intra-line or intra-paragraph scroll offset
// inside the block's current height so widening or disabling wrap never jumps
// past into the following line or paragraph.
func clampIntraBlockOffset(off, height, rowH float64) float64 {
	if off <= 0 || height <= 0 {
		return 0
	}
	if off < height {
		return off
	}
	if rowH > 0 && height > rowH {
		return height - rowH
	}
	return 0
}

func (s *FileViewState) restoreCodePosition(st *editor.State, slot *retainedCodePosition, host ui.Element, cancelled *bool) {
	if st == nil || slot == nil || !slot.pending {
		return
	}
	saved := *slot
	*slot = retainedCodePosition{}
	if st.Buffer == nil || st.Buffer != saved.buf {
		return
	}
	s.restoreGen++
	gen := s.restoreGen
	buf := st.Buffer
	wantVer := buf.Version()
	rowH := editorRowHeight(st)
	var needRefine bool
	readers.Untrack(func() {
		if len(saved.sels) > 0 {
			st.SetSelections(saved.sels...)
		}
		lineCount := buf.LineCount()
		if lineCount == 0 {
			st.SetScrollY(0)
			if !st.SoftWrap {
				st.SetScrollX(saved.scrollX)
			}
			return
		}
		line := min(max(saved.firstLine, 0), lineCount-1)
		top := st.LineTop(line)
		nextTop := st.LineTop(line + 1)
		lineH := nextTop - top
		if !st.SoftWrap {
			if lineH > 0 {
				off := clampIntraBlockOffset(saved.lineOff, lineH, lineH)
				st.SetScrollY(top + off)
			} else {
				st.ScrollTo(line)
				needRefine = true
			}
			st.SetScrollX(saved.scrollX)
			return
		}
		if saved.lineOff > 0 && (lineH <= 0 || saved.lineOff >= lineH) {
			st.ScrollTo(line)
			needRefine = true
		} else {
			off := clampIntraBlockOffset(saved.lineOff, lineH, rowH)
			st.SetScrollY(top + off)
			if line > 0 || saved.lineOff > 0 {
				needRefine = true
			}
		}
	})
	if !needRefine || !host.Valid() {
		return
	}
	sz := host.Size()
	done := false
	readers.WatchFunc(func() ui.Size { return sz.Get() }, func(v, _ ui.Size) {
		if done || (cancelled != nil && *cancelled) || v.Width <= 0 || v.Height <= 0 {
			return
		}
		done = true
		if s.restoreGen != gen || st.Buffer != buf || buf.Version() != wantVer {
			return
		}
		readers.Untrack(func() {
			line := min(max(saved.firstLine, 0), max(0, buf.LineCount()-1))
			top := st.LineTop(line)
			nextTop := st.LineTop(line + 1)
			lineH := nextTop - top
			stepH := rowH
			if !st.SoftWrap {
				stepH = lineH
			}
			off := clampIntraBlockOffset(saved.lineOff, lineH, stepH)
			st.SetScrollY(top + off)
			if !st.SoftWrap {
				st.SetScrollX(saved.scrollX)
			}
		})
	}, func(a, b ui.Size) bool { return a == b })
}

func (s *FileViewState) commitRichPosition(live retainedRichPosition) {
	if !live.pending || s.draft.kind != FileKindMarkdown {
		return
	}
	readers.Untrack(func() {
		if s.Markdown.Mode() != markdowneditor.ModeRich {
			return
		}
		doc := s.Markdown.Document()
		if doc == nil || doc != live.doc {
			return
		}
		if boxes := doc.VisibleParagraphs(); len(boxes) > 0 {
			s.retainedRich = retainedRichPosition{
				doc:       doc,
				paraIndex: boxes[0].Index,
				paraTop:   boxes[0].Top,
				pending:   true,
			}
			return
		}
		s.retainedRich = live
	})
}

func (s *FileViewState) restoreRichPosition() (retainedRichPosition, uint64, uint64) {
	if !s.retainedRich.pending {
		return retainedRichPosition{}, 0, 0
	}
	saved := s.retainedRich
	s.retainedRich = retainedRichPosition{}
	var doc *richtext.Document
	readers.Untrack(func() { doc = s.Markdown.Document() })
	if doc == nil || doc != saved.doc {
		return retainedRichPosition{}, 0, 0
	}
	if saved.paraIndex <= 0 && saved.paraTop >= 0 {
		return retainedRichPosition{}, 0, 0
	}
	s.restoreGen++
	gen := s.restoreGen
	wantVer := readers.UntrackValue(doc.Version)
	readers.Untrack(func() {
		doc.ScrollToParagraph(saved.paraIndex, style.Start)
	})
	return saved, gen, wantVer
}

func (s *FileViewState) discardDocument() {
	hadMarkdown := s.draft.kind == FileKindMarkdown
	s.clearRetainedPositions()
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
		s.reveal.reset(&s.Markdown)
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

// FileViewOptions configures standalone workspace document rendering, persistent
// preferences, and host callbacks for FileView. Configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type FileViewOptions struct {
	// RetainOnUnmount preserves the tab's document, unsaved changes, undo
	// history, cursor, selection, and reading position when its view unmounts
	// without overriding an explicit FileDocument.Reveal. Call
	// FileViewState.Reset when retiring the tab or replacing its source.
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
func (o *FileViewOptions) displayMode(doc *FileDocument, kind FileKind, previewMode bool) (preview, code bool) {
	preview = o.canPreview(doc, kind) && (previewMode || !doc.hasSource())
	return preview, doc.display(kind).ShowsCodeEditor(preview)
}

func computeFileViewBranch(state *FileViewState, prefs *FilesPrefs, doc *FileDocument, o FileViewOptions) fileViewBranchKey {
	if doc == nil {
		return fileViewBranchKey{stage: fileViewStageMissing}
	}
	if doc.Loading {
		return fileViewBranchKey{stage: fileViewStageLoading}
	}
	if doc.Error != "" {
		return fileViewBranchKey{stage: fileViewStageError, errText: doc.Error}
	}
	if doc.TooLarge {
		return fileViewBranchKey{stage: fileViewStageTooLarge, path: doc.Path, revision: doc.Revision, sizeLabel: doc.SizeLabel}
	}
	kind := resolveDocumentKind(doc)
	if kind == FileKindMarkdown {
		return fileViewBranchKey{
			stage:  fileViewStageMarkdown,
			kind:   kind,
			docGen: state.documentGeneration().Peek(),
			path:   doc.Path,
		}
	}

	showsPreview, showCode := o.displayMode(doc, kind, state.reveal.preview(prefs))
	key := fileViewBranchKey{
		stage:        fileViewStageStandard,
		kind:         kind,
		docGen:       state.documentGeneration().Peek(),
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
// detection with FilesPanel. Setting FileDocument.Reveal to a new
// *FileLocation positions the loaded source editor to that line/column with a
// brief neutral highlight without modifying FilesPrefs or stealing focus.
// Supply a retained, non-nil state per open file tab.
func FileView(state *FileViewState, doc *ui.Signal[*FileDocument], o FileViewOptions) ui.Element {
	if state == nil {
		panic("threadpanel: FileView requires a non-nil *FileViewState")
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	retain := o.RetainOnUnmount
	owner := mount.Bind(state, func(s *FileViewState) { s.unmount(retain) })
	state.reveal.bindHost(c, tokens)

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
			if state.autoSaveReady(key, prefs.AutoSave, canSave, dirty) {
				state.saveMarkdown(&o, key, state.markdownText())
			}
			return
		}

		_, showCode := o.displayMode(d, kind, state.reveal.preview(prefs))
		if !showCode {
			state.cancelAutoSave()
			return
		}
		dirty := state.Code.Buffer != nil && state.Code.Buffer.Modified()
		if state.autoSaveReady(key, prefs.AutoSave, canSave, dirty) {
			state.saveCode(&o, key)
		}
	}

	hidden := c.WindowHidden()
	// Observe a mark while a revision or save is waiting. The input method
	// can clear its mark just before delivering committed text in the same
	// event. Let the editor finish that edit before retrying the revision.
	readers.WatchBool(func() bool {
		d := readDoc()
		if d == nil || state.draft.path != d.Path {
			return false
		}

		if state.draft.revision == d.Revision && state.autoSaveTarget.path == "" && !state.reveal.pending(d) {
			return false
		}
		if state.draft.kind == FileKindMarkdown {
			return state.Markdown.Composing()
		}
		return state.Code.Composing()
	}, func(active, prev bool) {
		if !active && prev {
			c.Post(func() {
				if owner.Owner() == state {
					if state.autoSaveTarget.path != "" || !state.HasUnsavedChanges() || state.reveal.pending(peekPtr(doc)) {
						state.Refresh()
					}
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
		nextBranch := computeFileViewBranch(state, prefs, d, o)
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
