package filepanel

import (
	"sort"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ViewState holds caller-owned state for one mounted standalone View workspace
// tab (Markdown, code, image, HTML preview, or binary notice). Its zero value
// is ready to use. With RetainOnUnmount, call Reset when discarding the
// retained tab draft. Use a separate state for each tab, even for the same file.
type ViewState struct {
	updates      panelchrome.Updates
	documentRoot string
	scopeKey     string
	draft        docSyncKey
	docGen       *ui.Signal[uint64]
	previewKey   fileViewPreviewKey
	previewGen   uint64
	prefsRev     uint64
	appliedPrefs EditorPrefs
	codeHandle   ui.Element
	// Markdown retains the rich/source Markdown editor state.
	// After a peer persists the active document, call Markdown.MarkSavedAs
	// on the UI thread. The host maps revisions. Never use the active
	// editor to confirm a parked path.
	Markdown markdowneditor.State
	// Code retains the code editor buffer and cursor state.
	Code editor.State
	// ImageViewer retains the lightbox viewer state for image files.
	ImageViewer imageviewer.State
	// Scroll retains vertical scroll position for image and notice stages.
	Scroll *ui.ScrollState

	fallbackPrefs Prefs

	fileEdits
	save               savePipeline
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

// Refresh publishes direct edits to the view's retained fields. Call Refresh
// on the UI thread.
func (s *ViewState) Refresh() {
	if s == nil {
		return
	}
	if s.save.depth > 0 {
		s.save.refresh(s.save.queue)
		return
	}
	s.updates.Refresh()
}

type retainedCodePosition struct {
	buf       *editor.Buffer
	sels      []editor.Selection
	firstLine int
	lineOff   float64
	scrollX   float32
	pending   bool
}

type retainedRichPosition struct {
	doc       *richtext.Document
	paraIndex int
	paraTop   float32
	pending   bool
}

// HasUnsavedChanges reports whether the retained document has local edits,
// uncommitted input method text or a different write in flight. A binding
// follows the current editor even when opening a source view creates its
// buffer after the initial preview.
func (s *ViewState) HasUnsavedChanges() bool {
	if s == nil {
		return false
	}
	s.documentGeneration().Get()
	s.updates.Changes() // A receipt can change the result without another edit.
	if s.draft.kind == KindMarkdown {
		return s.Markdown.Composing() || s.Markdown.Dirty() || s.save.queue.pendingOverwrite()
	}
	if s.Code.Buffer == nil {
		return false
	}
	if s.codeHandle.Valid() {
		s.Code.Version()
	}
	return s.Code.Composing() || s.Code.Buffer.Modified() || s.save.queue.pendingOverwrite()
}

func (s *ViewState) documentGeneration() *ui.Signal[uint64] {
	if s.docGen == nil {
		s.docGen = ui.NewSignal(uint64(0))
	}
	return s.docGen
}

// Rebind draft observers when the editor changes, even if a retained tab
// reconnects the same text buffer to a new native editor.
func (s *ViewState) editorChanged() {
	gen := s.documentGeneration()
	gen.Set(gen.Peek() + 1)
}

// releaseView cancels work belonging to the old host without saving the draft.
func (s *ViewState) releaseView() {
	s.richBefore = nil
	retireEditor(s.codeHandle)
	s.Markdown.Dismiss()
	s.ImageViewer.Dismiss()
	s.cancelAutoSave()
	s.reveal.clearHighlight()
	s.codeHandle, s.bodyHandle = ui.Element{}, ui.Element{}
	s.previewKey = fileViewPreviewKey{}

	s.optionsMenuOpen, s.pathMenuOpen = false, false
	s.resetCodeBuffer(nil)
}

// Child controls have already detached. Keep the backing documents, undo
// history, and lightweight cursor/scroll positions without retaining a native
// editor's window, input or panel hooks.
func (s *ViewState) unmount(retain bool) {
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
			if s.draft.kind == KindMarkdown {
				preBuf = s.Markdown.SourceState().Buffer
			} else {
				preBuf = s.Code.Buffer
			}
			if preBuf != nil {
				preVer = preBuf.Version()
			}
		}
		s.discardComposition(func(buf *editor.Buffer) {
			if s.draft.kind == KindMarkdown && s.Markdown.SourceState().Buffer == buf &&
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
	s.updates = panelchrome.Updates{}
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
	if q := s.save.queue; q != nil {
		q.endMount()
		q.retainDraft(nil)
		q.autoEnabled = true
	}
	if s.draft.kind == KindMarkdown {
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

func (s *ViewState) clearRetainedPositions() {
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

func (s *ViewState) restoreCodePosition(st *editor.State, slot *retainedCodePosition, host ui.Element, cancelled *bool) {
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

func (s *ViewState) commitRichPosition(live retainedRichPosition) {
	if !live.pending || s.draft.kind != KindMarkdown {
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

func (s *ViewState) restoreRichPosition() (retainedRichPosition, uint64, uint64) {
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

func (s *ViewState) discardDocument() {
	hadMarkdown := s.draft.kind == KindMarkdown
	s.clearRetainedPositions()
	s.draft = docSyncKey{}
	s.save.clearEffects()
	if q := s.save.queue; q != nil {
		s.save.retire(q)
	}
	s.save.releaseDetached()
	s.documentRoot = ""
	s.scopeKey = ""
	s.Code.Buffer = nil
	if hadMarkdown {
		s.Markdown.SetMarkdown("")
	}
	s.editorChanged()
}

// Reset cancels pending auto-save timers, dismisses embedded editor and viewer
// overlays, and clears the retained draft, undo history, and view handles while
// keeping ViewState reusable for another document or remount. Safe on a nil
// receiver and idempotent.
func (s *ViewState) Reset() {
	if s != nil {
		s.save.begin()
		defer s.save.end()
		s.releaseView()
		s.reveal.reset(&s.Markdown)
		s.discardDocument()
	}
}

func (s *ViewState) applyEditorPrefs(prefs *Prefs) {
	if prefs == nil {
		return
	}
	applyEditorStatePrefs(&s.Code, prefs.Editor)
	applyMarkdownPrefs(s.Markdown.SourceState(), prefs.Editor)
	if s.appliedPrefs != prefs.Editor {
		s.appliedPrefs = prefs.Editor
		s.prefsRev++
	}
}

// ViewOptions configures standalone workspace document rendering, persistent
// preferences, and host callbacks for View. Configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type ViewOptions struct {
	// RetainOnUnmount preserves the tab's document, unsaved changes, undo
	// history, cursor, selection, and reading position when its view unmounts
	// without overriding an explicit Document.Reveal. Call ViewState.Reset when
	// retiring the tab or replacing its source.
	RetainOnUnmount bool

	// Prefs optionally supplies caller-owned persistent editor and preview
	// preferences shared across Panel and View. When nil, View uses an internal
	// per-state fallback.
	Prefs *Prefs
	// OnPrefsChange reports updated persistent Prefs snapshots after user
	// editor, auto-save, or preview/source preference toggles.
	OnPrefsChange func(Prefs)
	// RootPath supplies the root for Copy Path actions and scopes documents by default.
	RootPath prop.Text
	// ScopeKey identifies a workspace whose root may move. Use a distinct key
	// per workspace to keep drafts and undo history across RootPath changes.
	// When empty, a change of RootPath starts a new document.
	ScopeKey string
	// MissingPath is shown as secondary context when doc is nil.
	MissingPath prop.Text
	// OriginSource optionally tags image lightbox transitions (defaults to [DefaultViewSource], "filepanel-view").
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
	// A dirty View keeps its base and pauses auto-save on external changes.
	// Resolve the conflict by saving explicitly, undoing local changes
	// or editing back to the external content. A matching edit adopts
	// the external revision in place. A successful explicit retry with
	// an unchanged version adopts the recorded host revision.
	OnSave func(req SaveRequest, complete func(revision string, err error))
	// OnCopyPath optionally observes clipboard writes from the path Copy menu.
	OnCopyPath func(value string)
	// RenderHTML optionally renders custom HTML preview content when PreviewMode is true.
	RenderHTML func(doc Document)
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
	active    bool
	root      string
	path      string
	revision  string
	kind      Kind
	image     ui.ImageSource
	caption   string
	metadata  string
	sizeLabel string

	htmlDoc      *Document
	originSource string
	originItem   string
}

type fileViewBranchKey struct {
	stage        fileViewStage
	kind         Kind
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

func (o *ViewOptions) canPreview(doc *Document, kind Kind) bool {
	return doc != nil && (kind == KindImage && doc.Image != nil || kind == KindHTML && o.RenderHTML != nil)
}

// The source preference only applies when there is a choice. Rendering,
// buffer retention and autosave must all agree on the active mode.
func (o *ViewOptions) displayMode(doc *Document, kind Kind, previewMode bool) (preview, code bool) {
	preview = o.canPreview(doc, kind) && (previewMode || !doc.hasSource())
	return preview, doc.display(kind).ShowsCodeEditor(preview)
}

func computeFileViewBranch(state *ViewState, prefs *Prefs, doc *Document, o ViewOptions) fileViewBranchKey {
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
	if kind == KindMarkdown {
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

// View renders a single promoted workspace file tab (Markdown with a single
// unified 36-DIP header, or Code/Image/HTML/Binary with a 36-DIP sub-header),
// sharing editor preferences, auto-save debounce, status guards, and language
// detection with Panel. Setting Document.Reveal to a new *Location positions
// the loaded source editor to that line/column with a brief neutral highlight
// without modifying Prefs or stealing focus. Supply a retained, non-nil state
// per open file tab.
func View(state *ViewState, doc *ui.Signal[*Document], o ViewOptions) ui.Element {
	if state == nil {
		panic("filepanel: View requires a non-nil *ViewState")
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	retain := o.RetainOnUnmount
	owner := mount.Bind(state, func(s *ViewState) { s.unmount(retain) })

	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}

	readDoc := func() *Document {
		state.updates.Changes()
		return panelchrome.ReadPtr(doc)
	}
	readRO := func() bool {
		d := readDoc()
		return prop.ReadBool(o.ReadOnly) || (d != nil && d.ReadOnly)
	}
	readCanSave := func() bool {
		return !readRO() && o.OnSave != nil
	}
	readAutoSaveActive := func() bool {
		d := readDoc()
		state.documentGeneration().Get()
		q := state.save.queue
		return prefs.AutoSave && q != nil && !q.paused() && !q.autoStopped &&
			readCanSave() && d.ready() && state.draft == (docSyncKey{path: d.Path, revision: d.Revision, kind: resolveDocumentKind(d)})
	}

	branchSig := ui.NewSignal(fileViewBranchKey{}).OwnedWrite()
	prefsRevSig := ui.NewSignal(state.prefsRev).OwnedWrite()

	reconcileCurrent := func() {
		d := panelchrome.PeekPtr(doc)
		if !d.ready() {
			state.waitForDocument()
			return
		}
		kind := resolveDocumentKind(d)
		ro := readers.PeekBool(o.ReadOnly) || d.ReadOnly
		canSave := !ro && o.OnSave != nil
		key := docSyncKey{path: d.Path, revision: d.Revision, kind: kind}
		dirty := state.Code.Buffer != nil && state.Code.Buffer.Modified()
		if kind == KindMarkdown {
			dirty = ui.Untrack(func() bool { return state.Markdown.Dirty() })
		}
		if state.autoSaveReady(key, prefs.AutoSave, canSave, dirty) && state.ownsDocument(&o, key) {
			state.save.submit(key, automaticSave, o.OnSave)
		}
	}

	root := panelchrome.PanelFrame()
	gate := overlay.TrackAvailability(root, nil, nil)
	state.reveal.bindHost(c, tokens, gate)
	rootPath, scope := o.RootPath, o.ScopeKey
	state.save.bindHost(gate, &state.updates, true, prefs, o.ReadOnly, o.OnSave, func(key docSyncKey) (*Document, bool) {
		d := panelchrome.PeekPtr(doc)
		return d, state.scopeKey == scope && state.documentRoot == readers.PeekText(rootPath) && (d == nil || key.matchesDocument(d))
	})
	state.save.watchMarkdown(&state.Markdown, func() bool { return state.inputPending() })
	// Observe a mark while a revision or save is waiting. The input method
	// can clear its mark just before delivering committed text in the same
	// event. Let the editor finish that edit before retrying the revision.
	readers.WatchBool(func() bool {
		d := readDoc()
		if d == nil || state.draft.path != d.Path {
			return false
		}

		if !state.save.queue.conflicted() && state.draft.revision == d.Revision && !state.save.activeTarget() && !state.reveal.needsSync(d) {
			return false
		}
		if state.draft.kind == KindMarkdown {
			return state.Markdown.Composing()
		}
		return state.Code.Composing()
	}, func(active, prev bool) {
		if !active && prev {
			c.Post(func() {
				if owner.Owner() == state {
					d := panelchrome.PeekPtr(doc)
					if state.save.activeTarget() || !state.HasUnsavedChanges() ||
						state.reveal.needsSync(d) || d.ready() && state.draft.revision != d.Revision {
						state.Refresh()
					}
				}
			})
		}
	})
	// Reset can run from OnChange without a new host snapshot. Rebind
	// after the event so closing the tab in the same turn stays final.
	generation := state.documentGeneration()
	readers.WatchSeeded(generation.Peek(), generation.Get, func(gen, _ uint64) {
		if state.draft.kind == KindAuto {
			c.Post(func() {
				if owner.Owner() == state && state.documentGeneration().Peek() == gen && panelchrome.PeekPtr(doc).ready() {
					state.Refresh()
				}
			})
		}
	})
	initialized := false
	readers.WatchChange(func() any {
		d := panelchrome.ReadPtr(doc)
		rev := state.updates.Changes()
		ro := prop.ReadBool(o.ReadOnly)
		a := gate.Get()
		h := a.Hidden || a.Disabled
		rp := prop.ReadText(o.RootPath)
		return struct {
			d      *Document
			rev    uint64
			ro     bool
			hidden bool
			root   string
		}{d, rev, ro, h, rp}
	}, func() {
		d := panelchrome.PeekPtr(doc)
		prepareFileView(state, d, o)
		prefsRevSig.Set(state.prefsRev)
		nextBranch := computeFileViewBranch(state, prefs, d, o)
		if !initialized || branchSig.Peek() != nextBranch {
			initialized = true
			branchSig.Set(nextBranch)
		}
		if gate.Peek().Disabled {
			state.pauseAutoSave()
		} else {
			reconcileCurrent()
		}
	})

	return root.Children(func() {
		mount.KeyedAny(func() any { return branchSig.Get() }, func(raw any) {
			branch := raw.(fileViewBranchKey)
			d := panelchrome.PeekPtr(doc)
			switch branch.stage {
			case fileViewStageMissing:
				ui.Column().Key("file-view-missing").Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Padding(theme.SpaceSection), style.Gap(theme.SpaceMicro)).Children(func() {
					ui.Text(i18n.Live(c, "threadPanelFileNotFound")).Style(paintutil.SecondaryBody(tokens))
					mount.OptionalText(o.MissingPath, paintutil.MutedCaption(tokens))
				})
			case fileViewStageLoading:
				ui.Column().Key("file-view-loading").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
					renderFilesLoadingState()
				})
			case fileViewStageError:
				ui.Column().Key("file-view-error").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
					renderFilesErrorState(branch.errText)
				})
			case fileViewStageTooLarge:
				ui.Column().Key("file-view-large").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
					renderFilesNoticeCard(icons.FileWarning(),
						i18n.Live(c, "threadPanelFilesTooLargeTitle"),
						prop.Str(threadcore.JoinMiddleDot(pathcore.LiteralBase(branch.path), branch.sizeLabel)),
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

func observeFileViewHeight(state *ViewState, el ui.Element, hasSubHeader bool) func() float32 {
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
		if h := hSig.Get(); threadcore.IsFinitePositive(h) {
			return max(panelchrome.MinBodyHeight, h)
		}
		winH := c.Size().Get().Height
		inset := float32(72)
		if hasSubHeader {
			inset += panelchrome.SubHeaderHeight
		}
		if winH > inset {
			return max(panelchrome.MinBodyHeight, winH-inset)
		}
		return panelchrome.DefaultBodyHeight
	}
}
