package annotation

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	probeOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
	disabledSentinelStyle = s.Of(
		s.Position(s.Absolute),
		s.Width(0),
		s.Height(0),
		s.Disabled(s.Pose(s.Transform{SkewX: 45, SkewY: 45})),
	)
)

func mountDisabledSentinel(host ui.Element) (sentinel ui.Element) {
	if !host.Valid() {
		return ui.Element{}
	}
	defer func() {
		if recover() != nil {
			sentinel = ui.Element{}
		}
	}()
	host.Children(func() {
		sentinel = ui.Box().
			Style(disabledSentinelStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	return sentinel
}

func sentinelDisabledNow(host, sentinel ui.Element) bool {
	if !host.Valid() || !sentinel.Valid() {
		return false
	}
	_, _, ok := sentinel.WindowToLocal(0, 0)
	return !ok
}

func sameThemePtr(a, b *ui.Theme) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

type hostProbe struct {
	c             *ui.Context
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	disSig        *ui.Signal[bool]
	alive         bool

	pending      bool
	postGen      uint64
	pendingDis   bool
	pendingTheme *ui.Theme
}

func attachHostProbe(c *ui.Context, host ui.Element) *hostProbe {
	p := &hostProbe{
		c:             c,
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignalFunc[*ui.Theme](nil, sameThemePtr),
		disSig:        ui.NewSignal(false),
		alive:         true,
	}
	ui.OnCleanup(func() {
		p.alive = false
		p.pending = false
		p.postGen++
	})
	if !host.Valid() {
		return p
	}
	var box ui.Element
	host.Children(func() {
		box = ui.Box().
			Style(probeOverlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	if box.Valid() {
		box.Draw(func(painter *ui.Painter, _ ui.Rect) {
			p.sample(painter.Theme(), painter.Disabled())
		})
	}
	return p
}

func (p *hostProbe) sample(nt *ui.Theme, paintDisabled bool) {
	if p == nil || !p.alive {
		return
	}
	baseTok := p.baseTokens.Peek()
	var desiredTheme *ui.Theme
	if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
		cp := *nt
		desiredTheme = &cp
	}
	themeChanged := !sameThemePtr(desiredTheme, p.overrideTheme.Peek())
	disChanged := paintDisabled != p.disSig.Peek()
	if !themeChanged && !disChanged {
		if p.pending {
			p.pending = false
			p.postGen++
		}
		return
	}
	if p.pending && p.pendingDis == paintDisabled && sameThemePtr(p.pendingTheme, desiredTheme) {
		return
	}
	p.postGen++
	gen := p.postGen
	p.pending = true
	p.pendingDis = paintDisabled
	p.pendingTheme = desiredTheme
	p.c.Post(func() {
		if !p.alive || gen != p.postGen {
			return
		}
		p.pending = false
		if p.disSig.Peek() != paintDisabled {
			p.disSig.Set(paintDisabled)
		}
		if !sameThemePtr(p.overrideTheme.Peek(), desiredTheme) {
			p.overrideTheme.Set(desiredTheme)
		}
	})
}

func (p *hostProbe) tokens(c *ui.Context) ui.Reader[*theme.Tokens] {
	return ui.NewMemo(func() *theme.Tokens {
		base := p.baseTokens.Get()
		if nt := p.overrideTheme.Get(); nt != nil {
			prefs := c.Preferences()
			tok := theme.TokensFor(nt)
			if prefs.HighContrast && !tok.HighContrast {
				cp := *nt
				hc := theme.NewAppearance(theme.AppearanceOptions{Mode: tok.Mode, HighContrast: true}).Theme
				cp.Border = hc.Border
				cp.Focus = hc.Focus
				tok = theme.TokensFor(&cp)
			}
			if prefs.ReduceTransparency {
				tok.ReduceTransparency = true
			}
			return &tok
		}
		return base
	})
}

func readOptString(static string, fn func() string) func() string {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get
	}
	return func() string { return static }
}

func readOptBool(static bool, fn func() bool) func() bool {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get
	}
	return func() bool { return static }
}

func readOptFloat32(static float32, fn func() float32) func() float32 {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get
	}
	return func() float32 { return static }
}

// ReaderOptions controls annotation reading and collection. Embedded keeps the
// selection input in flow. ReadOnly keeps highlights, markers and native copying
// but prevents new comments. Selecting focuses the comment input so typing can
// begin immediately; press Escape to return focus to the reader, or Tab from
// the reader to re-enter an open draft. ReduceMotion also respects the system
// preference. OnLocate requests a host-owned review surface when a source
// marker or highlighted span is activated.
//
// Optional *Func fields reactively override their static counterparts when
// non-nil. When StateFunc returns nil, any previously mounted State is retired
// immediately and the reader hides without adding flex gap.
type ReaderOptions struct {
	StateFunc        func() *State
	DocumentFunc     func() *Document
	Label            string
	LabelFunc        func() string
	FontSize         float32
	FontSizeFunc     func() float32
	LineHeight       float32
	LineHeightFunc   func() float32
	Embedded         bool
	EmbeddedFunc     func() bool
	ReadOnly         bool
	ReadOnlyFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	Disabled         bool
	DisabledFunc     func() bool
	OnLocate         func(Note)
	OnLocateFunc     func() func(Note)
}

type stateOwnerSlot struct {
	st  *State
	gen uint64
}

type readerMountOwner struct {
	state *State
}

// Reader renders native selectable rich paragraphs, persistent range highlights
// and numbered margin markers. Paragraph text is never decorated with extra copy
// characters. Select with the pointer or Ctrl/Super+K after keyboard selection.
// A changed document leaves prior notes intact, disables capture and displays a
// source-change notice; Reset explicitly adopts a new source.
// Passing a nil state without StateFunc returns an empty element.
func Reader(state *State, d *Document, o ReaderOptions) ui.Element {
	if state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	c := ui.Current()

	// Outer root carries caller layout/Disabled without internal Disabled
	// overrides so caller-chained .Disabled(true) is never clobbered.
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12))
	rootSentinel := mountDisabledSentinel(root)
	probe := attachHostProbe(c, root)
	tokens := probe.tokens(c)
	rootInView := root.InView(ui.InViewOptions{})
	rootShown := root.InView(ui.InViewOptions{
		Margin: s.Edges{Top: 1e6, Right: 1e6, Bottom: 1e6, Left: 1e6},
	})
	rootSize := root.Size()
	winSize := c.Size()
	winHidden := c.WindowHidden()

	dirReader := ui.NewMemo(func() ui.Direction {
		dir := c.Direction()
		if root.Valid() {
			root.Children(func() {
				dir = ui.Untrack(c.Direction)
			})
		}
		return dir
	})

	readDoc := func() *Document { return d }
	if o.DocumentFunc != nil {
		m := ui.NewMemo(o.DocumentFunc)
		readDoc = m.Get
	}
	readLabel := readOptString(o.Label, o.LabelFunc)
	readFontSize := readOptFloat32(o.FontSize, o.FontSizeFunc)
	readLineHeight := readOptFloat32(o.LineHeight, o.LineHeightFunc)
	readEmbedded := readOptBool(o.Embedded, o.EmbeddedFunc)
	readReadOnly := readOptBool(o.ReadOnly, o.ReadOnlyFunc)
	readOwnReduce := readOptBool(o.ReduceMotion, o.ReduceMotionFunc)
	readOwnDis := readOptBool(o.Disabled, o.DisabledFunc)
	readOnLocate := func() func(Note) {
		if o.OnLocateFunc != nil {
			return o.OnLocateFunc()
		}
		return o.OnLocate
	}

	reducedReader := motion.Reduced(readOwnReduce)
	reducedMemo := ui.NewMemo(func() bool { return reducedReader.Get() })
	effectiveDis := ui.NewMemo(func() bool {
		return readOwnDis() || probe.disSig.Get()
	})
	disabledNow := func() bool {
		return ui.Untrack(readOwnDis) || probe.disSig.Peek() || sentinelDisabledNow(root, rootSentinel)
	}

	docMemo := ui.NewMemo(readDoc)
	sizeMemo := ui.NewMemo(func() float32 {
		sz, _ := annotationcore.NormalizeTypography(readFontSize(), readLineHeight())
		return sz
	})
	heightMemo := ui.NewMemo(func() float32 {
		_, lh := annotationcore.NormalizeTypography(readFontSize(), readLineHeight())
		return lh
	})
	readerWidth := func(fallbackMargin float32) float32 {
		if w := rootSize.Peek().Width; w > 0 {
			return w
		}
		if w := root.Bounds().W; w > 0 {
			return w
		}
		return max(0, winSize.Peek().Width-fallbackMargin)
	}
	compactMemo := ui.NewMemo(func() bool {
		w := rootSize.Get().Width
		if w <= 0 {
			w = winSize.Get().Width
		}
		return w < 480
	})

	mountInner := func(st *State) {
		if st == nil {
			return
		}
		// Keep internal Disabled/DisabledFunc on a dedicated inner container so
		// outer caller-chained .Disabled(true) remains intact.
		inner := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12))
		if o.DisabledFunc != nil {
			inner.Disabled(readOwnDis)
		} else if o.Disabled {
			inner.Disabled(true)
		}
		inner.Children(func() {
			mountReaderState(readerStateDeps{
				c:            c,
				root:         root,
				rootInView:   rootInView,
				rootShown:    rootShown,
				winHidden:    winHidden,
				tokens:       tokens,
				dirReader:    dirReader,
				reducedMemo:  reducedMemo,
				effectiveDis: effectiveDis,
				disabledNow:  disabledNow,
				st:           st,
				docMemo:      docMemo,
				sizeMemo:     sizeMemo,
				heightMemo:   heightMemo,
				compactMemo:  compactMemo,
				readerWidth:  readerWidth,
				readLabel:    readLabel,
				readEmbedded: readEmbedded,
				readReadOnly: readReadOnly,
				readOnLocate: readOnLocate,
			})
		})
	}

	if o.StateFunc != nil {
		var (
			curSlot stateOwnerSlot
			hasSlot bool
		)
		ownerMemo := ui.NewMemo(func() stateOwnerSlot {
			next := o.StateFunc()
			if !hasSlot || curSlot.st != next {
				curSlot = stateOwnerSlot{st: next, gen: curSlot.gen + 1}
				hasSlot = true
			}
			return curSlot
		})
		isNilState := ui.NewMemo(func() bool { return ownerMemo.Get().st == nil })
		root.Hidden(isNilState.Get)
		ownerList := ui.NewMemoFunc(func() []stateOwnerSlot {
			slot := ownerMemo.Get()
			if slot.st == nil {
				return nil
			}
			return []stateOwnerSlot{slot}
		}, slices.Equal)
		root.Children(func() {
			ui.For(ownerList, func(slot stateOwnerSlot) uint64 { return slot.gen }, func(slot stateOwnerSlot) {
				mountInner(slot.st)
			})
		})
	} else {
		root.Children(func() {
			mountInner(state)
		})
	}

	return root
}

type readerStateDeps struct {
	c            *ui.Context
	root         ui.Element
	rootInView   ui.Reader[bool]
	rootShown    ui.Reader[bool]
	winHidden    ui.Reader[bool]
	tokens       ui.Reader[*theme.Tokens]
	dirReader    ui.Reader[ui.Direction]
	reducedMemo  *ui.Memo[bool]
	effectiveDis *ui.Memo[bool]
	disabledNow  func() bool
	st           *State
	docMemo      *ui.Memo[*Document]
	sizeMemo     *ui.Memo[float32]
	heightMemo   *ui.Memo[float32]
	compactMemo  *ui.Memo[bool]
	readerWidth  func(fallbackMargin float32) float32
	readLabel    func() string
	readEmbedded func() bool
	readReadOnly func() bool
	readOnLocate func() func(Note)
}

type paraItem struct {
	id    string
	index int
}

// String returns the compact key shown in the automation tree.
func (p paraItem) String() string {
	return keyutil.HashKey("annotation-paragraph-", p.id, strconv.Itoa(p.index))
}

func mountReaderState(d readerStateDeps) {
	c := d.c
	st := d.st
	alive := true

	// Synchronize initial document before capturing signals so runs and
	// current-document status are immediately ready on Frame 1.
	if initDoc := d.docMemo.Peek(); initDoc != nil {
		cur := st.core.SyncDocument(initDoc.coreDoc())
		if cur && st.doc != initDoc {
			st.doc = initDoc
		}
		if cur || (!st.core.IsDiffView() && st.diff.to != initDoc) {
			st.diff = revisionDiff{}
		}
	} else {
		st.core.UnmountReader()
		st.diff = revisionDiff{}
	}

	versionSig := st.versionSignal()
	locSeqSig := st.locSeqSignal()

	// Retire reader-owned state cleanly on unmount or StateFunc swap using a
	// reader-specific owner type so Review mounts never supersede Reader teardown.
	mount.Bind(readerMountOwner{state: st}, func(old readerMountOwner) {
		if old.state != nil {
			old.state.unmountReader()
		}
	})

	var (
		releasePending bool
		releasePostGen uint64
	)
	ui.OnCleanup(func() {
		alive = false
		releasePending = false
		releasePostGen++
	})

	// React to DocumentFunc changes after mount.
	docInit := false
	ui.Watch(d.docMemo.Get, func(next, _ *Document) {
		if !alive {
			return
		}
		if !docInit {
			docInit = true
			return
		}
		if next == nil {
			st.unmountReader()
			return
		}
		cur := st.core.SyncDocument(next.coreDoc())
		if cur && st.doc != next {
			st.doc = next
		}
		if cur || (!st.core.IsDiffView() && st.diff.to != next) {
			st.diff = revisionDiff{}
		}
		st.bumpVersion()
	})

	currentMemo := ui.NewMemo(func() bool {
		_ = versionSig.Get()
		doc := d.docMemo.Get()
		return doc != nil && st.core.SameDocument(doc.coreDoc())
	})
	hasDocMemo := ui.NewMemo(func() bool {
		return d.docMemo.Get() != nil
	})
	showRevisionBarMemo := ui.NewMemo(func() bool {
		return hasDocMemo.Get() && !currentMemo.Get()
	})
	isDiffViewMemo := ui.NewMemo(func() bool {
		_ = versionSig.Get()
		return hasDocMemo.Get() && !currentMemo.Get() && st.core.IsDiffView()
	})

	// Keep merged source-change notice ownership synchronized with Review.
	type noticeEnv struct {
		hasDoc  bool
		current bool
		hidden  bool
		inView  bool
	}
	syncNotice := func(env noticeEnv) {
		visible := env.hasDoc && !env.current && !env.hidden && env.inView
		prev := !st.core.ShouldShowReviewNotice(d.docMemo.Peek().coreDoc())
		_ = prev
		became := st.core.SetReaderNoticeVisible(visible)
		if became || !visible {
			// Notify Review whenever notice visibility flips so duplicate notices
			// stay suppressed while Reader is visible and reappear when hidden.
			st.bumpVersion()
		}
	}
	var lastNoticeVis bool
	ui.Watch(func() noticeEnv {
		return noticeEnv{
			hasDoc:  hasDocMemo.Get(),
			current: currentMemo.Get(),
			hidden:  d.winHidden.Get(),
			inView:  d.rootInView.Get(),
		}
	}, func(next, _ noticeEnv) {
		if !alive {
			return
		}
		vis := next.hasDoc && !next.current && !next.hidden && next.inView
		if vis == lastNoticeVis {
			return
		}
		lastNoticeVis = vis
		syncNotice(next)
	})

	seenShown := d.rootShown.Peek()
	routeHiddenMemo := ui.NewMemo(func() bool {
		shown := d.rootShown.Get()
		if shown {
			seenShown = true
			return false
		}
		return seenShown
	})
	availableMemo := ui.NewMemo(func() bool {
		return hasDocMemo.Get() && currentMemo.Get() && !d.readReadOnly() && !d.effectiveDis.Get() && !d.winHidden.Get() && !routeHiddenMemo.Get()
	})
	availableNow := func() bool {
		if !alive {
			return false
		}
		doc := d.docMemo.Peek()
		return doc != nil && st.core.SameDocument(doc.coreDoc()) && !ui.Untrack(d.readReadOnly) && !d.disabledNow() && !d.winHidden.Peek() && !(seenShown && !d.rootShown.Peek())
	}

	hasOpenSelMemo := ui.NewMemo(func() bool {
		_ = versionSig.Get()
		return st.core.HasOpenSelection()
	})

	// Clear pending one-shot editor focus whenever the reader becomes unavailable
	// (e.g. ReadOnly, Disabled, changed source, or hidden window) so returning
	// later restores the draft without unexpectedly stealing focus.
	availInit := false
	ui.Watch(availableMemo.Get, func(avail, _ bool) {
		if !alive {
			return
		}
		if !availInit {
			availInit = true
			if !avail {
				st.editorSlot.CancelFocus()
				st.core.ClearFocusInput()
			}
			return
		}
		if !avail {
			st.editorSlot.CancelFocus()
			st.core.ClearFocusInput()
		}
	})

	readerIDs := make(map[uint64]string)

	var scope ui.Element
	var embeddedBox ui.Element
	var embeddedPress bool
	var captureDoc *Document
	var captureDraftGen uint64

	inCommentInputFocus := func() bool {
		if ui.Untrack(c.FocusTakesText) {
			return true
		}
		if ed := st.editorSlot.Element(); ed.Valid() && ui.Untrack(ed.FocusWithin) {
			return true
		}
		if embeddedBox.Valid() && ui.Untrack(embeddedBox.FocusWithin) {
			return true
		}
		return false
	}

	markerFocused := func() bool {
		for _, note := range st.core.NoteRecords() {
			if u := st.noteUI[note.ID]; u != nil {
				if el := u.marker.Element(); el.Valid() && ui.Untrack(el.Focused) {
					return true
				}
			}
		}
		return false
	}

	draftAnchors := make(map[int]ui.Element)
	registerAnchor := func(paraIdx int, el ui.Element) {
		if el.Valid() {
			draftAnchors[paraIdx] = el
		} else {
			delete(draftAnchors, paraIdx)
		}
	}
	pickDraftAnchor := func() ui.Element {
		if !st.core.HasOpenSelection() {
			return ui.Element{}
		}
		doc := d.docMemo.Peek()
		if doc == nil || !st.core.SameDocument(doc.coreDoc()) {
			return ui.Element{}
		}
		n := doc.coreDoc().ParagraphCount()
		for i := n - 1; i >= 0; i-- {
			for _, run := range st.core.ParagraphRuns(i) {
				if run.Draft {
					if el := draftAnchors[i]; el.Valid() {
						return el
					}
					break
				}
			}
		}
		if scope.Valid() {
			return scope
		}
		return ui.Element{}
	}

	captureSelection := func() bool {
		if !availableNow() || !scope.Valid() || inCommentInputFocus() {
			return false
		}
		doc := d.docMemo.Peek()
		if doc == nil {
			return false
		}
		parts := ui.Untrack(scope.SelectedTexts)
		if len(parts) == 0 {
			return false
		}
		st.selectedScratch = st.selectedScratch[:0]
		for _, part := range parts {
			id, found := readerIDs[part.Element.ID()]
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
		return st.Select(doc, fromCoreRange(rng)) == nil
	}

	processRelease := func() {
		if !alive || !scope.Valid() {
			return
		}
		clickNotes := st.core.TakeReadyClick()
		wasCapture := st.core.TakeCapture()
		reqDoc := captureDoc
		reqDraftGen := captureDraftGen
		captureDoc = nil
		if !wasCapture && len(clickNotes) == 0 {
			return
		}
		doc := d.docMemo.Peek()
		if doc == nil {
			return
		}
		parts := ui.Untrack(scope.SelectedTexts)
		if wasCapture && availableNow() && !embeddedPress && !inCommentInputFocus() &&
			ui.Untrack(scope.FocusWithin) && !ui.Untrack(scope.Focused) && !markerFocused() &&
			reqDoc == doc && reqDraftGen == st.draftGen && len(parts) > 0 {
			st.selectedScratch = st.selectedScratch[:0]
			for _, part := range parts {
				id, found := readerIDs[part.Element.ID()]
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
			if ok {
				_ = st.Select(doc, fromCoreRange(rng))
			}
			return
		}
		if len(clickNotes) > 0 && len(parts) == 0 && !embeddedPress && !inCommentInputFocus() &&
			st.core.SameDocument(doc.coreDoc()) && !d.disabledNow() && !d.winHidden.Peek() {
			if id := st.core.PickNoteClick(clickNotes); id != 0 {
				if note, ok := st.core.NoteByID(id); ok && st.LocateNote(id) {
					if fn := ui.Untrack(d.readOnLocate); fn != nil {
						fn(fromCoreNote(note))
					}
				}
			}
		}
	}

	scheduleRelease := func() {
		if releasePending || !alive {
			return
		}
		releasePending = true
		releasePostGen++
		gen := releasePostGen
		c.Post(func() {
			if !alive || gen != releasePostGen {
				return
			}
			releasePending = false
			processRelease()
		})
	}

	ui.Show(hasDocMemo.Get, func() {
		ui.Show(showRevisionBarMemo.Get, func() {
			renderRevisionBar(c, st, d.reducedMemo)
		})

		scope = ui.Column().
			Key("ann-scope-"+st.stateID()).
			Selectable().
			Description(d.readLabel).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(14),
				s.Dynamic(func() s.Attr {
					tok := d.tokens.Get()
					if tok.Traits.StrokeElevation {
						return s.Of(
							s.Padding(14),
							s.Radius(tok.Radius.Card),
							s.BorderWidth(theme.BorderWidthBase),
							s.BorderColor(tok.Border.Hairline),
						)
					}
					return s.Attr{}
				}),
			)
		st.readerSlot.Bind(scope)

		editorAvailableNow := func() bool {
			if !availableNow() {
				return false
			}
			if ui.Untrack(d.readEmbedded) {
				return true
			}
			a := pickDraftAnchor()
			return a.Valid() && ui.Untrack(a.InView(ui.InViewOptions{}).Get)
		}

		enterInput := func() {
			if availableNow() && st.core.HasOpenSelection() {
				st.editorSlot.Focus()
			}
		}
		onTabAvailable := func() bool {
			return availableNow() && st.core.HasOpenSelection()
		}

		// Scoped keyboard shortcuts on the reader container. When unavailable
		// (changed source, read-only, disabled), when editing in a text field,
		// or when no reading selection exists, return false so host shortcuts
		// receive Ctrl/Super+K cleanly.
		scope.OnKey(func(k ui.KeyEvent) bool {
			if !availableNow() {
				return false
			}
			if k.Key == ui.KeyK && (k.Mods == ui.Ctrl || k.Mods == ui.Super) {
				if inCommentInputFocus() {
					return false
				}
				return captureSelection()
			}
			if st.core.HasOpenSelection() {
				if k.Key == ui.KeyTab && k.Mods == 0 && ui.Untrack(scope.Focused) {
					enterInput()
					return true
				}
				if k.Key == ui.KeyEscape && k.Mods == 0 {
					st.Cancel()
					st.readerSlot.Focus()
					return true
				}
			}
			return false
		})

		// Observe pointer gestures across the selection region so drags ending in
		// the gap between paragraphs still capture, while embedded comment input
		// clicks, marker presses, and secondary-button context menus never open
		// or replace a draft.
		scope.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown {
				embeddedPress = false
				if ev.Button == 0 {
					st.core.ClearClick()
				}
			}
			if ev.Kind != ui.InputPointerUp || ev.Button != 0 || ev.Canceled {
				return
			}
			if !availableNow() || embeddedPress || inCommentInputFocus() {
				return
			}
			if !ui.Untrack(scope.FocusWithin) || ui.Untrack(scope.Focused) || markerFocused() {
				return
			}
			captureDoc = d.docMemo.Peek()
			captureDraftGen = st.draftGen
			st.core.RequestCapture()
			scheduleRelease()
		})

		paraListMemo := ui.NewMemoFunc(func() []paraItem {
			if isDiffViewMemo.Get() {
				return nil
			}
			doc := d.docMemo.Get()
			if doc == nil {
				return nil
			}
			n := doc.coreDoc().ParagraphCount()
			out := make([]paraItem, n)
			for i := range n {
				out[i] = paraItem{id: doc.coreDoc().Paragraph(i).ID, index: i}
			}
			return out
		}, slices.Equal)

		paraDeps := readerParaDeps{
			c:              c,
			st:             st,
			docMemo:        d.docMemo,
			currentMemo:    currentMemo,
			versionSig:     versionSig,
			locSeqSig:      locSeqSig,
			compactMemo:    d.compactMemo,
			sizeMemo:       d.sizeMemo,
			heightMemo:     d.heightMemo,
			tokens:         d.tokens,
			dirReader:      d.dirReader,
			reducedMemo:    d.reducedMemo,
			effectiveDis:   d.effectiveDis,
			winHidden:      d.winHidden,
			disabledNow:    d.disabledNow,
			readOnLocate:   d.readOnLocate,
			onTabAvailable: onTabAvailable,
			onTab:          enterInput,
			onPointerUp:    scheduleRelease,
			readerIDs:      readerIDs,
			registerAnchor: registerAnchor,
		}

		scope.Children(func() {
			ui.Show(isDiffViewMemo.Get, func() {
				renderRevisionDiff(st, d.docMemo, versionSig, d.sizeMemo, d.heightMemo, d.tokens)
			})
			ui.For(paraListMemo, func(item paraItem) paraItem { return item }, func(item paraItem) {
				mountReaderParagraph(paraDeps, item.id, item.index)
			})

			// Embedded selection input stays in flow below paragraphs.
			showEmbedded := ui.NewMemo(func() bool {
				return availableMemo.Get() && d.readEmbedded() && hasOpenSelMemo.Get()
			})
			ui.Show(showEmbedded.Get, func() {
				col := ui.Column().
					Key("comment").
					Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Gap(8),
						s.Padding(12),
						s.Dynamic(func() s.Attr {
							tok := d.tokens.Get()
							return s.Of(
								s.Background(tok.Surface.Base),
								s.BorderWidth(theme.BorderWidthBase),
								s.BorderColor(tok.Border.Base),
								s.Radius(tok.Radius.Card),
							)
						}),
					)
				embeddedBox = col
				col.ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerDown {
						embeddedPress = true
					}
				})
				ui.OnCleanup(func() {
					if embeddedBox == col {
						embeddedBox = ui.Element{}
						embeddedPress = false
					}
				})
				col.Children(func() {
					renderSelectionInput(c, st, d.tokens, d.reducedMemo, availableNow)
				})
			})
		})

		// Floating selection popover anchored to the shaped draft span.
		activeDraftAnchorMemo := ui.NewMemo(func() ui.Element {
			_ = versionSig.Get()
			_ = paraListMemo.Get()
			if !hasOpenSelMemo.Get() || !currentMemo.Get() {
				return ui.Element{}
			}
			return pickDraftAnchor()
		})
		floatingOpenMemo := ui.NewMemo(func() bool {
			return availableMemo.Get() && !d.readEmbedded() && hasOpenSelMemo.Get()
		})
		popOpenSig := ui.NewSignal(floatingOpenMemo.Peek())
		popWatchInit := false
		ui.Watch(floatingOpenMemo.Get, func(want, _ bool) {
			if !alive {
				return
			}
			if !popWatchInit {
				popWatchInit = true
				return
			}
			if popOpenSig.Peek() != want {
				popOpenSig.Set(want)
			}
		})

		popDisabledMemo := ui.NewMemo(func() bool {
			return !availableMemo.Get() || d.readEmbedded()
		})
		surface.PopoverWith(ui.Element{}, popOpenSig, surface.PopoverOptions{
			AnchorReader: activeDraftAnchorMemo,
			WidthFunc: func() float32 {
				return min(360, d.readerWidth(24))
			},
			MaxHeight:    226,
			Padding:      12,
			Gap:          8,
			DisabledFunc: popDisabledMemo.Get,
			Configure: func(panel ui.Element) {
				panel.OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEscape && k.Mods == 0 && availableNow() && st.core.HasOpenSelection() {
						st.Cancel()
						st.readerSlot.Focus()
						return true
					}
					return false
				})
			},
			OnDismiss: func() {
				if availableNow() && editorAvailableNow() && st.core.HasOpenSelection() {
					st.Cancel()
					st.readerSlot.Focus()
				}
			},
		}, func() {
			renderSelectionInput(c, st, d.tokens, d.reducedMemo, availableNow)
		})
	})
}
