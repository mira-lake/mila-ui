package annotation

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ReaderOptions controls annotation reading and collection. Embedded keeps the
// selection input in flow. ReadOnly keeps highlights, markers and native copying
// but prevents new comments. Selecting focuses the comment input so typing can
// begin immediately; press Escape to return focus to the reader, or Tab from
// the reader to re-enter an open draft. OnLocate requests a host-owned review
// surface when a source marker or highlighted span is activated.
//
// Disable a reader by chaining Disabled on the returned element or an ancestor
// container. Swap State or mount-time typography/layout options inside
// ui.DynamicOn.
type ReaderOptions struct {
	// Label provides an optional accessible description for the annotation reader scope.
	Label prop.Text
	// FontSize overrides the paragraph base font size in DIPs when positive.
	FontSize float32
	// LineHeight overrides the paragraph line-height multiplier when positive.
	LineHeight float32
	// Embedded keeps the selection comment input inline in document flow instead of a popover.
	Embedded bool
	// ReadOnly keeps highlights, markers, and copying active while preventing new comments.
	ReadOnly prop.Bool
	// OnLocate runs when the user activates a margin marker or highlighted span to reveal a note.
	OnLocate func(Note)
}

func observePreferredTokens(c *ui.Context, root ui.Element) ui.Reader[*theme.Tokens] {
	tokens := paintutil.ObserveTheme(root)
	if scoped, ok := tokens.(paintutil.ScopedTokens); ok {
		return scoped.WithPreferences(c)
	}
	return tokens
}

func peekBool(p prop.Bool) bool {
	if p == nil {
		return false
	}
	return ui.Untrack(p)
}

// Reader renders native selectable rich paragraphs, persistent range highlights
// and numbered margin markers. Paragraph text is never decorated with extra copy
// characters. Select with the pointer or Ctrl/Super+K after keyboard selection.
// A changed document leaves prior notes intact, disables capture and displays a
// source-change notice; Reset explicitly adopts a new source.
// Passing a nil state returns an empty element.
func Reader[D DocumentValue](state *State, doc D, o ReaderOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	return mountReader(state, docReader(doc), o)
}

func mountReader(state *State, readDoc func() *Document, o ReaderOptions) ui.Element {
	c := ui.Current()
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12))
	tokens := observePreferredTokens(c, root)
	fontSize, lineHeight := annotationcore.NormalizeTypography(o.FontSize, o.LineHeight)
	r := &readerMount{
		c:           c,
		root:        root,
		disSentinel: paintutil.DisabledProbe(root),
		rootSize:    root.Size(),
		winSize:     c.Size(),
		gate:        overlay.TrackAvailability(root, nil, nil),
		tokens:      tokens,
		tokStampMemo: ui.NewMemo(func() uint64 {
			return paintutil.TokenStamp(tokens.Get())
		}),
		dirReader:  mount.WatchDirection(c, root),
		st:         state,
		docMemo:    ui.NewMemo(readDoc),
		fontSize:   fontSize,
		lineHeight: lineHeight,
		label:      o.Label,
		embedded:   o.Embedded,
		readOnly:   o.ReadOnly,
		onLocate:   o.OnLocate,
	}
	r.compactMemo = ui.NewMemo(func() bool {
		w := r.rootSize.Get().Width
		if w <= 0 {
			w = r.winSize.Get().Width
		}
		return w < 480
	})
	ui.OnCleanup(func() {
		r.disSentinel = ui.Element{}
		r.root = ui.Element{}
	})
	root.Children(func() { r.mount() })
	return root
}

type paragraphIndex struct {
	keys      []string
	positions map[string]int
}

func indexParagraphs(n int, prefix string, id func(int) string) paragraphIndex {
	out := paragraphIndex{keys: make([]string, n), positions: make(map[string]int, n)}
	for i := range n {
		key := keyutil.HashKey(prefix, id(i), strconv.Itoa(i))
		out.keys[i], out.positions[key] = key, i
	}
	return out
}

type readerParagraphs struct {
	paragraphIndex
	doc *Document
}

type draftAnchorEntry struct {
	el     ui.Element
	inView ui.Reader[bool]
}

type pointerGesture struct {
	active     bool
	selecting  bool
	doc        *Document
	draftGen   uint64
	canCapture bool
}

type readerMount struct {
	c            *ui.Context
	root         ui.Element
	disSentinel  ui.Element
	rootSize     ui.Reader[ui.Size]
	winSize      ui.Reader[ui.Size]
	gate         *overlay.AvailabilityGate
	tokens       ui.Reader[*theme.Tokens]
	tokStampMemo *ui.Memo[uint64]
	dirReader    ui.Reader[ui.Direction]
	st           *State
	docMemo      *ui.Memo[*Document]
	fontSize     float32
	lineHeight   float32
	compactMemo  *ui.Memo[bool]
	label        prop.Text
	embedded     bool
	readOnly     prop.Bool
	onLocate     func(Note)

	alive             bool
	mountID           uint64
	nextReader        *readerMount
	versionSig        *ui.Signal[uint64]
	locSeqSig         *ui.Signal[uint64]
	draftGenSig       *ui.Signal[uint64]
	hasDocMemo        *ui.Memo[bool]
	currentMemo       *ui.Memo[bool]
	conflictMemo      *ui.Memo[bool]
	isDiffViewMemo    *ui.Memo[bool]
	pending           *ui.Signal[bool]
	hasOpenSelMemo    *ui.Memo[bool]
	releasePending    bool
	escape            mount.EscapePress
	releasePostGen    uint64
	scope             ui.Element
	embeddedBox       ui.Element
	focusedMarker     ui.Element
	markerEls         map[uint64]ui.Element
	gesture           pointerGesture
	readerSlot        handlepool.Slot
	editorSlot        handlepool.Slot
	lastNoticeVis     bool
	embeddedPress     bool
	captureDoc        *Document
	captureDraftGen   uint64
	captureLossless   bool
	pendingClickNotes []uint64
	readerIDs         map[uint64]string
	draftAnchors      map[int]draftAnchorEntry
	fullyVisible      ui.Reader[bool]
}

func (r *readerMount) disabledNow() bool {
	return !r.root.Valid() || paintutil.DisabledNow(r.root, r.disSentinel)
}

func (r *readerMount) readerWidth(fallbackMargin float32) float32 {
	if w := r.rootSize.Get().Width; w > 0 {
		return w
	}
	if r.root.Valid() {
		if w := r.root.Bounds().W; w > 0 {
			return w
		}
	}
	return max(0, r.winSize.Get().Width-fallbackMargin)
}

func (r *readerMount) setNoticeVis(vis bool) {
	if vis == r.lastNoticeVis {
		return
	}
	r.lastNoticeVis = vis
	r.st.adjustReaderNoticeVisible(vis)
}

// A suspended read stops the probe before assignment. Peek alone would
// return the previous document or permission during that interval.
func sourcesReady(read func() bool) bool {
	ready := false
	pending := ui.Untrack(func() bool {
		return ui.IsPending(func() { ready = read() })
	})
	return ready && !pending
}

// Probe the live sources together. Sibling watchers may still hold the
// previous permission when a shared source starts refreshing.
func (r *readerMount) draftAccess() (ready, pending bool) {
	current, complete, locked := true, false, false
	pending = ui.Untrack(func() bool {
		return ui.IsPending(func() {
			doc := r.docMemo.Get()
			current = doc.valid() && r.st.core.SameDocument(doc.coreDoc())
			locked = prop.ReadBool(r.readOnly)
			complete = true
		})
	})
	pending = pending || !complete
	return current && !locked && !pending, current && !locked && pending
}

func (r *readerMount) sourceReady() bool {
	if !r.alive {
		return false
	}
	ready, _ := r.draftAccess()
	return ready
}

// A first load suspends the watcher itself. Retire the old permission
// unless a successful read has already superseded it.
func pendingProbe(c *ui.Context, apply func(bool)) func(func()) bool {
	var suspended bool
	ui.OnCleanup(func() { suspended = false })
	return func(read func()) bool {
		suspended = true
		defer func() {
			if suspended {
				c.Post(func() {
					if suspended {
						apply(true)
					}
				})
			}
		}()
		pending := ui.IsPending(read)
		suspended = false
		return pending
	}
}

func (r *readerMount) availableNow() bool {
	return r.sourceReady() && !r.disabledNow() && r.gate.Peek().CanAct()
}

func (r *readerMount) inCommentInputFocus() bool {
	if ui.Untrack(r.c.FocusTakesText) {
		return true
	}
	if ed := r.editorSlot.Element(); ed.Valid() && ui.Untrack(ed.FocusWithin) {
		return true
	}
	return r.embeddedBox.Valid() && ui.Untrack(r.embeddedBox.FocusWithin)
}

func (r *readerMount) markerFocused() bool {
	return r.focusedMarker.Valid() && ui.Untrack(r.focusedMarker.Focused)
}

func (r *readerMount) registerAnchor(paraIdx int, el ui.Element, inView ui.Reader[bool]) {
	if r.draftAnchors == nil {
		return
	}
	if el.Valid() {
		r.draftAnchors[paraIdx] = draftAnchorEntry{el: el, inView: inView}
	} else {
		delete(r.draftAnchors, paraIdx)
	}
}

func (r *readerMount) unregisterAnchor(paraIdx int, el ui.Element) {
	if cur, ok := r.draftAnchors[paraIdx]; ok && cur.el == el {
		delete(r.draftAnchors, paraIdx)
	}
}

func (r *readerMount) pickDraftAnchorEntry() draftAnchorEntry {
	if r.embedded || !r.st.core.HasOpenSelection() {
		return draftAnchorEntry{}
	}
	doc := r.docMemo.Peek()
	if !doc.valid() || !r.st.core.SameDocument(doc.coreDoc()) {
		return draftAnchorEntry{}
	}
	if idx := r.st.core.DraftAnchorParagraph(); idx >= 0 {
		if entry, ok := r.draftAnchors[idx]; ok && entry.el.Valid() {
			return entry
		}
	}
	if r.scope.Valid() {
		return draftAnchorEntry{el: r.scope}
	}
	return draftAnchorEntry{}
}

func (r *readerMount) editorAvailableNow() bool {
	if r.st.draftOwner.Peek() != r.mountID || !r.availableNow() {
		return false
	}
	if r.embedded {
		return true
	}
	entry := r.pickDraftAnchorEntry()
	if !entry.el.Valid() {
		return false
	}
	if entry.inView != nil {
		return entry.inView.Peek()
	}
	return r.gate.Peek().CanAct()
}

func (r *readerMount) enterInput() bool {
	if !r.editorAvailableNow() || !r.st.core.HasOpenSelection() {
		return false
	}
	return r.editorSlot.Focus()
}

func (r *readerMount) selectedTexts() (parts []ui.SelectedText) {
	readers.Untrack(func() { parts = r.scope.SelectedTexts() })
	return parts
}

func (r *readerMount) clearPending() {
	r.releasePending = false
	r.releasePostGen++
	r.gesture = pointerGesture{}
	r.captureDoc = nil
	r.captureLossless = false
	r.pendingClickNotes = nil
}

func (r *readerMount) selectParts(doc *Document, parts []ui.SelectedText, lossless bool) bool {
	if len(parts) == 0 || !r.scope.Valid() || ui.Untrack(r.scope.Selecting) {
		return false
	}
	st := r.st
	if lossless && (st.core.HasOpenSelection() || st.draft != "") {
		return false
	}
	st.selectedScratch = st.selectedScratch[:0]
	for _, part := range parts {
		id, found := r.readerIDs[part.Element.ID()]
		st.selectedScratch = append(st.selectedScratch, annotationcore.SelectedSpan{
			ParagraphID: id,
			Found:       found,
			Text:        part.Text,
			Start:       part.Start,
			End:         part.End,
		})
	}
	rng, ok := doc.coreDoc().ResolveSelection(st.selectedScratch)
	clear(st.selectedScratch)
	st.selectedScratch = st.selectedScratch[:0]
	if !ok {
		return false
	}
	return st.selectFrom(r.mountID, doc, fromCoreRange(rng)) == nil
}

func (r *readerMount) captureSelection() bool {
	if !r.availableNow() || !r.scope.Valid() || r.inCommentInputFocus() {
		return false
	}
	doc := r.docMemo.Peek()
	if !doc.valid() {
		return false
	}
	return r.selectParts(doc, r.selectedTexts(), false)
}

func (r *readerMount) processRelease() {
	if !r.alive || !r.scope.Valid() {
		return
	}
	clickNotes := r.pendingClickNotes
	r.pendingClickNotes = nil
	reqDoc := r.captureDoc
	reqDraftGen := r.captureDraftGen
	lossless := r.captureLossless
	r.captureDoc = nil
	r.captureLossless = false
	if reqDoc == nil && len(clickNotes) == 0 {
		return
	}
	doc := r.docMemo.Peek()
	if !doc.valid() {
		return
	}
	st := r.st
	parts := r.selectedTexts()
	if reqDoc != nil && r.availableNow() && !r.embeddedPress && !r.inCommentInputFocus() &&
		ui.Untrack(r.scope.FocusWithin) && !ui.Untrack(r.scope.Focused) && !r.markerFocused() &&
		reqDoc == doc && reqDraftGen == st.draftGen && len(parts) > 0 {
		r.selectParts(doc, parts, lossless)
		return
	}
	if len(clickNotes) > 0 && len(parts) == 0 && !r.embeddedPress && !r.inCommentInputFocus() &&
		st.core.SameDocument(doc.coreDoc()) && !r.disabledNow() && r.gate.Peek().CanAct() {
		if id := st.core.PickNoteClick(clickNotes); id != 0 {
			if note, ok := st.core.NoteByID(id); ok && st.LocateNote(id) {
				if r.onLocate != nil {
					r.onLocate(fromCoreNote(note))
				}
			}
		}
	}
}

func (r *readerMount) scheduleRelease() {
	if r.releasePending || !r.alive {
		return
	}
	r.releasePending = true
	r.releasePostGen++
	gen := r.releasePostGen
	r.c.Post(func() {
		if !r.alive || gen != r.releasePostGen {
			return
		}
		r.releasePending = false
		r.processRelease()
	})
}

func (r *readerMount) onClickReady(notes []uint64) {
	r.pendingClickNotes = notes
	r.scheduleRelease()
}

func (r *readerMount) requestCaptureIfEligible(canceled, lossless bool) {
	g := r.gesture
	r.gesture = pointerGesture{}
	if canceled || !g.active || !g.selecting || !g.canCapture {
		return
	}
	st := r.st
	if lossless && (st.core.HasOpenSelection() || st.draft != "") {
		return
	}
	if !r.availableNow() || r.embeddedPress || r.inCommentInputFocus() {
		return
	}
	if !ui.Untrack(r.scope.FocusWithin) || ui.Untrack(r.scope.Focused) || r.markerFocused() {
		return
	}
	if g.doc != r.docMemo.Peek() || g.draftGen != st.draftGen {
		return
	}
	r.captureDoc = g.doc
	r.captureDraftGen = g.draftGen
	r.captureLossless = lossless
	r.scheduleRelease()
}

func (r *readerMount) collectDraft() {
	if !r.availableNow() {
		return
	}
	if _, err := r.st.Collect(); err == nil {
		r.readerSlot.Focus()
	}
}

func (r *readerMount) dismissDraft(fromEscape bool) {
	if fromEscape {
		r.escape.Take()
	}
	r.st.Cancel()
	r.readerSlot.Focus()
}

func (r *readerMount) cancelDraft(fromEscape bool) {
	if r.availableNow() {
		r.dismissDraft(fromEscape)
	}
}

func (r *readerMount) cleanup() {
	r.alive = false
	r.clearPending()
	r.scope = ui.Element{}
	r.embeddedBox = ui.Element{}
	r.focusedMarker = ui.Element{}
	clear(r.markerEls)
	r.setNoticeVis(false)
	r.readerSlot.Release()
	r.editorSlot.Release()
	r.st.unmountReader(r)
}

func (r *readerMount) mount() {
	st := r.st
	r.alive = true

	// Synchronize initial document before capturing signals so runs and
	// current-document status are immediately ready on Frame 1. If first mount
	// bound a previously unbound State or adopted a replacement snapshot,
	// notify already-mounted subscribers (such as Review) via Post.
	seededDoc := r.docMemo.Peek()
	if st.readers == nil && st.core.HasOpenSelection() {
		// Let siblings mounted in this pass claim the initial focus request.
		gen := st.draftGen
		r.c.Post(func() {
			if st.draftGen == gen && st.draftOwner.Peek() == 0 {
				st.deferPermissionFocus()
			}
		})
	}
	if st.syncReaderDocument(seededDoc) {
		r.c.Post(func() {
			if r.alive {
				r.st.bumpVersion()
			}
		})
	}

	r.versionSig = st.versionSignal()
	r.locSeqSig = st.locSeqSignal()
	r.draftGenSig = st.draftGenSignal()
	r.pending = ui.NewSignal(true).OwnedWrite()
	r.mountID = st.mountReader(r)
	r.readerIDs = make(map[uint64]string)
	r.markerEls = make(map[uint64]ui.Element)
	if !r.embedded {
		r.draftAnchors = make(map[int]draftAnchorEntry)
	}
	ui.OnCleanup(func() { r.cleanup() })
	st.guardMarkerRepeat(r.c, r.disSentinel, r.docMemo)

	// React to document changes after mount, seeded with the mount-time sample
	// so a pending Async source still synchronizes on its first resolve.
	prevDoc := seededDoc
	ui.Watch(r.docMemo.Get, func(next, _ *Document) {
		if !r.alive || next == prevDoc {
			return
		}
		prevDoc = next
		r.clearPending()
		if !next.valid() {
			r.setNoticeVis(false)
			r.st.clearReaderDocument(r.mountID)
			return
		}
		r.st.syncReaderDocument(next)
		r.st.bumpVersion()
	})

	r.hasDocMemo = ui.NewMemo(func() bool {
		return r.docMemo.Get().valid()
	})
	r.currentMemo = ui.NewMemo(func() bool {
		_ = r.versionSig.Get()
		doc := r.docMemo.Get()
		return doc.valid() && r.st.core.SameDocument(doc.coreDoc())
	})
	r.conflictMemo = ui.NewMemo(func() bool {
		_ = r.versionSig.Get()
		doc := r.docMemo.Get()
		return doc.valid() && r.st.core.HasDocument() && !r.st.core.SameDocument(doc.coreDoc())
	})
	r.isDiffViewMemo = ui.NewMemo(func() bool {
		_ = r.versionSig.Get()
		return r.conflictMemo.Get() && r.st.core.IsDiffView()
	})

	// Keep merged source-change notice ownership synchronized with Review.
	readers.WatchBool(func() bool {
		a := r.gate.Get()
		return r.conflictMemo.Get() && a.InView && !a.BeforeLayout && !a.Hidden
	}, func(vis, _ bool) {
		if r.alive {
			r.setNoticeVis(vis)
		}
	})

	r.hasOpenSelMemo = ui.NewMemo(func() bool {
		_ = r.versionSig.Get()
		return r.st.core.HasOpenSelection() && st.draftOwner.Get() == r.mountID
	})

	refresh := func(pending bool) {
		r.pending.Set(pending)
		if pending || !r.availableNow() {
			r.clearPending()
			r.editorSlot.CancelFocus()
		}
		st.chooseDraftOwner(st.draftOwner.Peek())
	}
	probe := pendingProbe(r.c, refresh)
	readers.WatchFunc(func() bool {
		_ = r.versionSig.Get()
		_ = r.gate.Get()
		return probe(func() {
			r.docMemo.Get()
			prop.ReadBool(r.readOnly)
		})
	}, func(pending, _ bool) { refresh(pending) }, nil)

	ui.Show(r.hasDocMemo, func() { r.renderContent() })
}

func (r *readerMount) renderContent() {
	ui.Show(r.conflictMemo, func() {
		renderRevisionBar(r.c, r.st)
	})

	scope := ui.Column().
		Key("ann-scope").
		Selectable().
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(14),
			s.Dynamic(func() s.Attr {
				return themerecipe.ReaderScopeFrame(r.tokens.Get())
			}),
		)
	if r.label != nil {
		scope.Description(r.label)
	}
	r.st.watchMarkerScroll(scope)
	r.scope = scope
	r.readerSlot.Bind(scope)
	r.escape.Bind(scope)
	mount.IgnoreInheritedRepeat(scope)

	// Scoped keyboard shortcuts on the reader container. When unavailable
	// (changed source, read-only, disabled), when editing in a text field,
	// or when no reading selection exists, return false so host shortcuts
	// receive Ctrl/Super+K cleanly.
	scope.OnKey(func(k ui.KeyEvent) bool {
		if !r.availableNow() {
			return false
		}
		if k.Key == ui.KeyK && (k.Mods == ui.Ctrl || k.Mods == ui.Super) {
			if r.inCommentInputFocus() {
				return false
			}
			return r.captureSelection()
		}
		if r.st.draftOwner.Peek() == r.mountID && r.st.core.HasOpenSelection() {
			if k.Key == ui.KeyTab && k.Mods == 0 && ui.Untrack(r.scope.Focused) {
				return r.enterInput()
			}
			if k.Key == ui.KeyEscape && k.Mods == 0 {
				if k.Repeat {
					return true
				}
				r.dismissDraft(true)
				return true
			}
		}
		return false
	})

	// Observe pointer gestures across the selection region so drags ending in
	// the gap between paragraphs still capture, while embedded comment input
	// clicks, marker presses, and secondary-button context menus never open
	// or replace a draft.
	mount.ObserveInput(scope, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown {
			r.embeddedPress = false
			r.clearPending()
			r.st.clearClick(0)
			if ev.Button == 0 {
				r.gesture = pointerGesture{
					active:     true,
					doc:        r.docMemo.Peek(),
					draftGen:   r.st.draftGen,
					canCapture: r.availableNow(),
				}
			}
			return
		}
		if ev.Kind != ui.InputPointerUp || ev.Button != 0 {
			return
		}
		r.requestCaptureIfEligible(ev.Canceled, false)
	})

	// Follow native selection dragging so:
	// 1. Entering selection advances draftGen only when this press dismissed
	//    the floating popover via OnDismiss, preserving blur-reset guards.
	// 2. Ending selection outside scope clears armed highlight clicks and
	//    performs lossless capture without overwriting an existing draft.
	readers.WatchBool(func() bool {
		return r.scope.Valid() && r.scope.Selecting()
	}, func(selecting, prev bool) {
		if !r.alive {
			return
		}
		if selecting && !prev {
			if r.gesture.active {
				r.gesture.selecting = true
				if r.gesture.draftGen+1 == r.st.draftGen && r.st.popoverDismissGen == r.st.draftGen {
					r.gesture.draftGen = r.st.draftGen
				}
				r.gesture.canCapture = r.gesture.canCapture && r.availableNow()
			}
			return
		}
		if !selecting && prev {
			r.st.clearClick(r.mountID)
			if r.gesture.active {
				r.requestCaptureIfEligible(false, true)
			}
		}
	})

	paragraphs := ui.NewMemoFunc(func() *readerParagraphs {
		doc := r.docMemo.Get()
		if r.isDiffViewMemo.Get() || !doc.valid() {
			return &readerParagraphs{}
		}
		core := doc.coreDoc()
		idx := indexParagraphs(core.ParagraphCount(), "annotation-paragraph-", func(i int) string { return core.Paragraph(i).ID })
		return &readerParagraphs{idx, doc}
	}, nil)

	scope.Children(func() {
		ui.Show(r.isDiffViewMemo, func() {
			renderRevisionDiff(r.c, r.scope, r.st, r.docMemo, r.versionSig, r.fontSize, r.lineHeight, r.tokens, r.gate)
		})
		ui.For(func() []string { return paragraphs.Get().keys }, func(k string) string { return k }, func(key string) {
			rows := paragraphs.Peek()
			if i, ok := rows.positions[key]; ok {
				mountReaderParagraph(r, rows.doc.coreDoc().Paragraph(i).ID, i)
			}
		})

		if r.embedded {
			// Embedded selection input stays in flow below paragraphs.
			ui.Show(r.hasOpenSelMemo, func() {
				col := ui.Column().
					Key("comment").
					Unselectable().
					Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Gap(8),
						s.Padding(12),
						paintutil.SurfaceBase(r.tokens),
						paintutil.HairlineBorder(r.tokens),
						paintutil.CardRadius(r.tokens),
					)
				r.embeddedBox = col
				mount.ObserveInput(col, func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerDown {
						r.embeddedPress = true
					}
				})
				ui.OnCleanup(func() {
					if r.embeddedBox == col {
						r.embeddedBox = ui.Element{}
						r.embeddedPress = false
					}
				})
				col.Children(func() {
					renderSelectionInput(r)
				})
			})
		}
	})

	if !r.embedded {
		st := r.st
		r.fullyVisible = scope.InView(ui.InViewOptions{Amount: 1})
		// The old anchor may still point at the paragraph start or a prior selection.
		readers.WatchUint64(r.draftGenSig.Get, func(gen, _ uint64) {
			if st.core.HasOpenSelection() && st.placedDraft != gen {
				overlay.AfterLayout(r.c, func() {
					if st.draftGen == gen && st.placedDraft != gen {
						st.placedDraft = gen
						st.chooseDraftOwner(st.draftOwner.Peek())
					}
				})
			}
		})
		readers.WatchSeeded(false, func() bool {
			_ = r.versionSig.Get()
			_ = paragraphs.Get()
			entry := r.pickDraftAnchorEntry()
			return entry.inView != nil && entry.inView.Get()
		}, func(bool, bool) {
			if r.alive {
				st.chooseDraftOwner(st.draftOwner.Peek())
			}
		})
		// Floating selection popover anchored to the shaped draft span.
		activeDraftAnchor := readers.Func[ui.Element](func() ui.Element {
			_ = r.versionSig.Get()
			_ = paragraphs.Get()
			if !r.hasOpenSelMemo.Get() || !r.currentMemo.Get() {
				return ui.Element{}
			}
			return r.pickDraftAnchorEntry().el
		})
		floatingOpenMemo := r.hasOpenSelMemo
		popOpenSig := ui.NewSignal(floatingOpenMemo.Peek())
		ui.Watch(floatingOpenMemo.Get, func(want, _ bool) {
			if r.alive && popOpenSig.Peek() != want {
				popOpenSig.Set(want)
			}
		})

		surface.PopoverWith(ui.Element{}, popOpenSig, surface.PopoverOptions{
			AnchorReader: activeDraftAnchor,
			Width:        360,
			MaxHeight:    226,
			NoPadding:    true,
			Configure: func(panel ui.Element) {
				panel.Style(s.Dynamic(func() s.Attr {
					sz := r.c.Size().Get()
					w := min(float32(360), r.readerWidth(24))
					if sz.Width > 0 {
						edge := min(float32(12), max(0, min(sz.Width, sz.Height)/4))
						w = min(w, max(0, sz.Width-2*edge))
					}
					return s.Width(w)
				}))
				panel.OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEscape && k.Mods == 0 {
						if k.Repeat {
							return true
						}
						if r.editorAvailableNow() && r.st.core.HasOpenSelection() {
							r.dismissDraft(true)
							return true
						}
					}
					return false
				})
			},
			OnDismiss: func() {
				if r.editorAvailableNow() && r.hasOpenSelMemo.Peek() {
					beforeGen := r.st.draftGen
					r.st.Cancel()
					if r.st.draftGen == beforeGen+1 {
						r.st.popoverDismissGen = r.st.draftGen
					}
					r.readerSlot.Focus()
					return
				}
				if r.alive && floatingOpenMemo.Peek() && !popOpenSig.Peek() {
					popOpenSig.Set(true)
				}
			},
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(12), s.Gap(8)).Children(func() {
				renderSelectionInput(r)
			})
		})
	}
}
