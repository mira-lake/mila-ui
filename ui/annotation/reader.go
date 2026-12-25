package annotation

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	effectiveDis := paintutil.EffectiveDisabled(root)
	disSentinel := paintutil.DisabledProbe(root)
	disabledNow := func() bool {
		return !root.Valid() || paintutil.DisabledNow(root, disSentinel)
	}
	ui.OnCleanup(func() {
		disSentinel = ui.Element{}
		root = ui.Element{}
	})

	rootInView := root.InView(ui.InViewOptions{})
	rootShown := root.InView(ui.InViewOptions{
		Margin: s.Edges{Top: 1e6, Right: 1e6, Bottom: 1e6, Left: 1e6},
	})
	rootSize := root.Size()
	winSize := c.Size()
	winHidden := c.WindowHidden()

	dirReader := mount.WatchDirection(c, root)
	docMemo := ui.NewMemo(readDoc)
	fontSize, lineHeight := annotationcore.NormalizeTypography(o.FontSize, o.LineHeight)

	readerWidth := func(fallbackMargin float32) float32 {
		if w := rootSize.Peek().Width; w > 0 {
			return w
		}
		if root.Valid() {
			if w := root.Bounds().W; w > 0 {
				return w
			}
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

	root.Children(func() {
		mountReaderState(readerStateDeps{
			c:            c,
			rootInView:   rootInView,
			rootShown:    rootShown,
			winHidden:    winHidden,
			tokens:       tokens,
			dirReader:    dirReader,
			effectiveDis: effectiveDis,
			disabledNow:  disabledNow,
			st:           state,
			docMemo:      docMemo,
			fontSize:     fontSize,
			lineHeight:   lineHeight,
			compactMemo:  compactMemo,
			readerWidth:  readerWidth,
			label:        o.Label,
			embedded:     o.Embedded,
			readOnly:     o.ReadOnly,
			onLocate:     o.OnLocate,
		})
	})

	return root
}

type readerStateDeps struct {
	c            *ui.Context
	rootInView   ui.Reader[bool]
	rootShown    ui.Reader[bool]
	winHidden    ui.Reader[bool]
	tokens       ui.Reader[*theme.Tokens]
	dirReader    ui.Reader[ui.Direction]
	effectiveDis ui.Reader[bool]
	disabledNow  func() bool
	st           *State
	docMemo      *ui.Memo[*Document]
	fontSize     float32
	lineHeight   float32
	compactMemo  *ui.Memo[bool]
	readerWidth  func(fallbackMargin float32) float32
	label        prop.Text
	embedded     bool
	readOnly     prop.Bool
	onLocate     func(Note)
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

	st.readerMount++
	mountID := st.readerMount

	var (
		releasePending bool
		releasePostGen uint64
		scope          ui.Element
		embeddedBox    ui.Element
	)
	ui.OnCleanup(func() {
		alive = false
		releasePending = false
		releasePostGen++
		scope = ui.Element{}
		embeddedBox = ui.Element{}
		if st.readerMount == mountID {
			st.unmountReader()
		}
	})

	// React to document changes after mount.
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
	var lastNoticeVis bool
	readers.WatchBool(func() bool {
		return hasDocMemo.Get() && !currentMemo.Get() && !d.winHidden.Get() && d.rootInView.Get()
	}, func(vis, _ bool) {
		if !alive || vis == lastNoticeVis {
			return
		}
		lastNoticeVis = vis
		became := st.core.SetReaderNoticeVisible(vis)
		if became || !vis {
			// Notify Review whenever notice visibility flips so duplicate notices
			// stay suppressed while Reader is visible and reappear when hidden.
			st.bumpVersion()
		}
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
		return hasDocMemo.Get() && currentMemo.Get() && !prop.ReadBool(d.readOnly) && !d.effectiveDis.Get() && !d.winHidden.Get() && !routeHiddenMemo.Get()
	})
	availableNow := func() bool {
		if !alive {
			return false
		}
		doc := d.docMemo.Peek()
		return doc != nil && st.core.SameDocument(doc.coreDoc()) && !peekBool(d.readOnly) && !d.disabledNow() && !d.winHidden.Peek() && !(seenShown && !d.rootShown.Peek())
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
	unregisterAnchor := func(paraIdx int, el ui.Element) {
		if cur, ok := draftAnchors[paraIdx]; ok && cur == el {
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

	selectedTexts := func() (parts []ui.SelectedText) {
		readers.Untrack(func() { parts = scope.SelectedTexts() })
		return parts
	}
	selectParts := func(doc *Document, parts []ui.SelectedText) bool {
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

	captureSelection := func() bool {
		if !availableNow() || !scope.Valid() || inCommentInputFocus() {
			return false
		}
		doc := d.docMemo.Peek()
		if doc == nil {
			return false
		}
		return selectParts(doc, selectedTexts())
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
		parts := selectedTexts()
		if wasCapture && availableNow() && !embeddedPress && !inCommentInputFocus() &&
			ui.Untrack(scope.FocusWithin) && !ui.Untrack(scope.Focused) && !markerFocused() &&
			reqDoc == doc && reqDraftGen == st.draftGen && len(parts) > 0 {
			selectParts(doc, parts)
			return
		}
		if len(clickNotes) > 0 && len(parts) == 0 && !embeddedPress && !inCommentInputFocus() &&
			st.core.SameDocument(doc.coreDoc()) && !d.disabledNow() && !d.winHidden.Peek() {
			if id := st.core.PickNoteClick(clickNotes); id != 0 {
				if note, ok := st.core.NoteByID(id); ok && st.LocateNote(id) {
					if d.onLocate != nil {
						d.onLocate(fromCoreNote(note))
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

	ui.Show(hasDocMemo, func() {
		ui.Show(showRevisionBarMemo, func() {
			renderRevisionBar(c, st)
		})

		scope = ui.Column().
			Key("ann-scope").
			Selectable().
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(14),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					if !tok.Traits.StrokeElevation {
						return s.Attr{}
					}
					return s.Of(
						s.Padding(14),
						s.Radius(tok.Radius.Card),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(tok.Border.Hairline),
					)
				}),
			)
		if d.label != nil {
			scope.Description(d.label)
		}
		st.readerSlot.Bind(scope)

		editorAvailableNow := func() bool {
			if !availableNow() {
				return false
			}
			if d.embedded {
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

		paragraphs := ui.NewMemoFunc(func() *readerParagraphs {
			doc := d.docMemo.Get()
			if isDiffViewMemo.Get() || doc == nil {
				return &readerParagraphs{}
			}
			core := doc.coreDoc()
			idx := indexParagraphs(core.ParagraphCount(), "annotation-paragraph-", func(i int) string { return core.Paragraph(i).ID })
			return &readerParagraphs{idx, doc}
		}, nil)

		paraDeps := readerParaDeps{
			c:                c,
			st:               st,
			docMemo:          d.docMemo,
			currentMemo:      currentMemo,
			versionSig:       versionSig,
			locSeqSig:        locSeqSig,
			compactMemo:      d.compactMemo,
			fontSize:         d.fontSize,
			lineHeight:       d.lineHeight,
			tokens:           d.tokens,
			dirReader:        d.dirReader,
			effectiveDis:     d.effectiveDis,
			winHidden:        d.winHidden,
			disabledNow:      d.disabledNow,
			onLocate:         d.onLocate,
			onTabAvailable:   onTabAvailable,
			onTab:            enterInput,
			onPointerUp:      scheduleRelease,
			readerIDs:        readerIDs,
			registerAnchor:   registerAnchor,
			unregisterAnchor: unregisterAnchor,
		}

		scope.Children(func() {
			ui.Show(isDiffViewMemo, func() {
				renderRevisionDiff(st, d.docMemo, versionSig, d.fontSize, d.lineHeight, d.tokens)
			})
			ui.For(func() []string { return paragraphs.Get().keys }, func(k string) string { return k }, func(key string) {
				rows := paragraphs.Peek()
				if i, ok := rows.positions[key]; ok {
					mountReaderParagraph(paraDeps, rows.doc.coreDoc().Paragraph(i).ID, i)
				}
			})

			if d.embedded {
				// Embedded selection input stays in flow below paragraphs.
				showEmbedded := ui.NewMemo(func() bool {
					return availableMemo.Get() && hasOpenSelMemo.Get()
				})
				ui.Show(showEmbedded, func() {
					col := ui.Column().
						Key("comment").
						Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Gap(8),
							s.Padding(12),
							paintutil.SurfaceBase(d.tokens),
							paintutil.HairlineBorder(d.tokens),
							paintutil.CardRadius(d.tokens),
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
						renderSelectionInput(c, st, d.tokens, availableNow)
					})
				})
			}
		})

		if !d.embedded {
			// Floating selection popover anchored to the shaped draft span.
			activeDraftAnchor := readers.Func[ui.Element](func() ui.Element {
				_ = versionSig.Get()
				_ = paragraphs.Get()
				if !hasOpenSelMemo.Get() || !currentMemo.Get() {
					return ui.Element{}
				}
				return pickDraftAnchor()
			})
			floatingOpenMemo := ui.NewMemo(func() bool {
				return availableMemo.Get() && hasOpenSelMemo.Get()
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

			surface.PopoverWith(ui.Element{}, popOpenSig, surface.PopoverOptions{
				AnchorReader: activeDraftAnchor,
				Width:        360,
				MaxHeight:    226,
				NoPadding:    true,
				Configure: func(panel ui.Element) {
					panel.Style(s.Dynamic(func() s.Attr {
						sz := c.Size().Get()
						w := min(float32(360), d.readerWidth(24))
						if sz.Width > 0 {
							edge := min(float32(12), max(0, min(sz.Width, sz.Height)/4))
							w = min(w, max(0, sz.Width-2*edge))
						}
						return s.Width(w)
					}))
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
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(12), s.Gap(8)).Children(func() {
					renderSelectionInput(c, st, d.tokens, availableNow)
				})
			})
		}
	})
}
