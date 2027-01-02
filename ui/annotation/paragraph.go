package annotation

import (
	"math"
	"slices"
	"strconv"
	"unicode/utf8"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func normFloat32(v float32) float32 {
	if math.IsNaN(float64(v)) || v == 0 {
		return 0
	}
	return v
}

type annotatedRunSpan struct {
	startRune int
	endRune   int
	notes     []uint64
}

type hitRect struct {
	rect  ui.Rect
	notes []uint64
}

type paraHitCache struct {
	width float32
	minY  float32
	maxY  float32
	rects []hitRect
}

type paraLayoutKey struct {
	font       string
	fontSize   float32
	lineHeight float32
	heading    int
	locale     string
	zoom       float32
	rtl        bool
	runsGen    uint64
	current    bool
}

type paraRenderState struct {
	current        bool
	spans          []ui.Span
	paraAttr       s.Attr
	annotated      []annotatedRunSpan
	hasDraft       bool
	isDraftAnchor  bool
	draftStartRune int
	draftEndRune   int
	tokStamp       uint64
	effSelectedID  uint64
	runs           []annotationcore.TextRun
	doc            *Document
	hitCache       *paraHitCache
	key            paraLayoutKey
}

func textRunsEqual(a, b []annotationcore.TextRun) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].SpanIndex != b[i].SpanIndex ||
			a[i].End != b[i].End ||
			a[i].Text != b[i].Text ||
			a[i].Draft != b[i].Draft ||
			!slices.Equal(a[i].Notes, b[i].Notes) {
			return false
		}
	}
	return true
}

// The core reuses the run buffer, but each run's immutable IDs outlive it.
func cloneTextRuns(src []annotationcore.TextRun) []annotationcore.TextRun {
	return slices.Clone(src)
}

func effectiveSelectedInRuns(runs []annotationcore.TextRun, selectedID uint64) uint64 {
	if selectedID == 0 {
		return 0
	}
	for _, r := range runs {
		if slices.Contains(r.Notes, selectedID) {
			return selectedID
		}
	}
	return 0
}

type draftAnchorPlacer struct {
	c          *ui.Context
	state      *ui.Memo[*paraRenderState]
	anchorEl   ui.Element
	cached     bool
	lastW      float32
	lastGen    uint64
	lastStart  int
	lastEnd    int
	lastAnchor ui.Rect
}

// ContentSize leaves the intrinsic size to the underlying text.
func (p *draftAnchorPlacer) ContentSize() (float32, float32) {
	return 0, 0
}

// Place aligns the draft anchor with the selected text.
func (p *draftAnchorPlacer) Place(w, _ float32) {
	if !p.anchorEl.Valid() {
		return
	}
	st := p.state.Peek()
	if st == nil || !st.isDraftAnchor || !st.hasDraft || !st.current || w <= 0 || len(st.spans) == 0 {
		// Keep a tiny invisible 1x1 anchor at paragraph origin while idle so
		// InView reflects the paragraph's own visibility and a fresh floating
		// selection mounts on Frame 1 before repositioning to the draft rect.
		p.cached = false
		p.anchorEl.Place(0, 0, 1, 1)
		return
	}
	if p.cached && p.lastW == w && p.lastGen == st.key.runsGen &&
		p.lastStart == st.draftStartRune && p.lastEnd == st.draftEndRune {
		r := p.lastAnchor
		p.anchorEl.Place(r.X, r.Y, r.W, r.H)
		return
	}
	lay := textmeasure.ShapeRichText(p.c, st.spans, st.paraAttr, max(w, 0.01), st.key.rtl)
	rects := textmeasure.SelectionRectsForRunes(lay, st.draftStartRune, st.draftEndRune)
	if len(rects) == 0 {
		p.cached = false
		p.anchorEl.Place(0, 0, 1, 1)
		return
	}
	// Anchor to the final visual rect of the draft run, matching inline span end.
	r := rects[len(rects)-1]
	if r.W <= 0 {
		r.W = 1
	}
	if r.H <= 0 {
		r.H = 1
	}
	p.cached = true
	p.lastW = w
	p.lastGen = st.key.runsGen
	p.lastStart = st.draftStartRune
	p.lastEnd = st.draftEndRune
	p.lastAnchor = r
	p.anchorEl.Place(r.X, r.Y, r.W, r.H)
}

func buildParagraphAttr(font string, size, lineHeight float32, heading int) s.Attr {
	var attrs [4]s.Attr
	n := 0
	if font != "" {
		attrs[n] = s.Font(font)
		n++
	}
	attrs[n] = s.FontSize(size)
	n++
	attrs[n] = s.LineHeight(lineHeight)
	n++
	if heading > 0 {
		attrs[n] = s.FontWeight(600)
		n++
	}
	return s.Of(attrs[:n]...)
}

func buildParagraphRuns(
	st *State,
	doc *Document,
	index int,
	current bool,
	runs []annotationcore.TextRun,
	tok *theme.Tokens,
) (spans []ui.Span, annotated []annotatedRunSpan, hasDraft bool, draftStart, draftEnd int) {
	if doc == nil || index < 0 || index >= len(doc.spans) {
		return nil, nil, false, 0, 0
	}
	sourceSpans := doc.spans[index]
	if !current {
		return slices.Clone(sourceSpans), nil, false, 0, 0
	}
	spans = make([]ui.Span, 0, len(runs))
	selectedID := st.core.SelectedID()
	baseWash := tok.InlineWash(tok.Accent.Blue)
	runePos := 0
	for _, run := range runs {
		if run.SpanIndex < 0 || run.SpanIndex >= len(sourceSpans) {
			return slices.Clone(sourceSpans), nil, false, 0, 0
		}
		span := sourceSpans[run.SpanIndex]
		span.Text = run.Text
		var deco s.Attr
		hasDeco := false
		switch run.Emphasis(selectedID) {
		case annotationcore.RunDraft:
			deco = s.Background(baseWash)
			hasDeco = true
		case annotationcore.RunNote:
			deco = s.Background(baseWash)
			hasDeco = true
		case annotationcore.RunOverlap:
			deco = s.Of(s.Background(baseWash), s.Underline(true), s.DottedUnderline(false))
			hasDeco = true
		case annotationcore.RunSelected:
			deco = s.Of(s.Background(tok.Selection.MatchSurface), s.Underline(true), s.DottedUnderline(false))
			hasDeco = true
		}
		if run.Draft {
			if hasDeco {
				deco = s.Of(deco, s.DottedUnderline(true))
			} else {
				deco = s.DottedUnderline(true)
				hasDeco = true
			}
		}
		if hasDeco {
			span.Style = s.Of(span.Style, deco)
		}
		spans = append(spans, span)
		endRune := run.End
		if endRune < runePos {
			endRune = runePos + utf8.RuneCountInString(run.Text)
		}
		n := endRune - runePos
		if len(run.Notes) > 0 && n > 0 {
			if last := len(annotated) - 1; last >= 0 && annotated[last].endRune == runePos && slices.Equal(annotated[last].notes, run.Notes) {
				annotated[last].endRune = endRune
			} else {
				annotated = append(annotated, annotatedRunSpan{
					startRune: runePos,
					endRune:   endRune,
					notes:     run.Notes,
				})
			}
		}
		if run.Draft && n > 0 {
			hasDraft = true
			draftStart = runePos
			draftEnd = endRune
		}
		runePos = endRune
	}
	return spans, annotated, hasDraft, draftStart, draftEnd
}

func buildParaHitCache(c *ui.Context, ps *paraRenderState, width float32) *paraHitCache {
	lay := textmeasure.ShapeRichText(c, ps.spans, ps.paraAttr, max(width, 0.01), ps.key.rtl)
	cache := &paraHitCache{width: width}
	if lay == nil {
		return cache
	}
	nRunes := len(lay.Runes)
	minY := float32(math.Inf(1))
	maxY := float32(math.Inf(-1))
	for _, ar := range ps.annotated {
		start := max(0, ar.startRune)
		end := min(nRunes, ar.endRune)
		if end <= start {
			continue
		}
		for _, rr := range lay.Selection(start, end) {
			r := ui.Rect{X: rr.X, Y: rr.Y, W: rr.W, H: rr.H}
			if r.Y < minY {
				minY = r.Y
			}
			if r.Y+r.H > maxY {
				maxY = r.Y + r.H
			}
			cache.rects = append(cache.rects, hitRect{rect: r, notes: ar.notes})
		}
	}
	if len(cache.rects) > 0 {
		cache.minY = minY
		cache.maxY = maxY
	}
	return cache
}

func (ps *paraRenderState) hits(c *ui.Context, text ui.Element) *paraHitCache {
	if ps == nil || !ps.current || len(ps.annotated) == 0 || len(ps.spans) == 0 {
		return nil
	}
	w := text.LayoutBounds().W
	if w <= 0 {
		return nil
	}
	if ps.hitCache == nil || ps.hitCache.width != w {
		ps.hitCache = buildParaHitCache(c, ps, w)
	}
	return ps.hitCache
}

func mountReaderParagraph(r *readerMount, paraID string, index int) {
	c := r.c
	st := r.st
	alive := true

	headingMemo := ui.NewMemo(func() int {
		doc := r.docMemo.Get()
		if !doc.valid() || index < 0 || index >= doc.coreDoc().ParagraphCount() {
			return 0
		}
		return doc.coreDoc().Paragraph(index).Heading
	})

	stackedMemo := ui.NewMemo(func() bool {
		return r.compactMemo.Get() || headingMemo.Get() > 0
	})

	var cachedPara *paraRenderState
	var runsGen uint64
	paraMemo := ui.NewMemoFunc(func() *paraRenderState {
		_ = r.versionSig.Get()
		doc := r.docMemo.Get()
		cur := r.currentMemo.Get()
		tokStamp := r.tokStampMemo.Get()
		tok := r.tokens.Peek()
		heading := headingMemo.Get()
		pSize := annotationcore.HeadingFontSize(r.fontSize, heading)
		font := tok.Typography.UIFont
		if font == "" {
			font = c.Theme().Font
		}
		rtl := r.dirReader.Get() == ui.RightToLeft
		loc := c.Locale()
		zoom := c.Zoom()
		var runs []annotationcore.TextRun
		var effSel uint64
		isAnchor := false
		if cur && doc.valid() {
			runs = st.core.ParagraphRunsFor(doc.coreDoc(), index)
			effSel = effectiveSelectedInRuns(runs, st.core.SelectedID())
			isAnchor = !r.embedded && st.core.DraftAnchorParagraph() == index
		}
		if cachedPara != nil &&
			cachedPara.doc == doc &&
			cachedPara.isDraftAnchor == isAnchor &&
			cachedPara.key.font == font &&
			cachedPara.key.fontSize == pSize &&
			cachedPara.key.lineHeight == r.lineHeight &&
			cachedPara.key.heading == heading &&
			cachedPara.key.locale == loc &&
			cachedPara.key.zoom == zoom &&
			cachedPara.key.rtl == rtl &&
			cachedPara.key.current == cur &&
			cachedPara.tokStamp == tokStamp &&
			cachedPara.effSelectedID == effSel &&
			textRunsEqual(cachedPara.runs, runs) {
			return cachedPara
		}
		runsGen++
		clonedRuns := cloneTextRuns(runs)
		spans, annotated, hasDraft, dStart, dEnd := buildParagraphRuns(st, doc, index, cur, clonedRuns, tok)
		next := &paraRenderState{
			current:        cur,
			spans:          spans,
			paraAttr:       buildParagraphAttr(font, pSize, r.lineHeight, heading),
			annotated:      annotated,
			hasDraft:       hasDraft,
			isDraftAnchor:  isAnchor,
			draftStartRune: dStart,
			draftEndRune:   dEnd,
			tokStamp:       tokStamp,
			effSelectedID:  effSel,
			runs:           clonedRuns,
			doc:            doc,
			key: paraLayoutKey{
				font:       font,
				fontSize:   pSize,
				lineHeight: r.lineHeight,
				heading:    heading,
				locale:     loc,
				zoom:       zoom,
				rtl:        rtl,
				runsGen:    runsGen,
				current:    cur,
			},
		}
		cachedPara = next
		return next
	}, func(a, b *paraRenderState) bool { return a == b })

	row := ui.Box().
		Key(annotationSafeKey("ann-p-", paraID)).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				if stackedMemo.Get() {
					return s.Of(s.Direction(s.Vertical), s.Gap(4))
				}
				return s.Of(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8))
			}),
		)

	var (
		textEl        ui.Element
		anchorOverlay ui.Element
		draftAnchorEl ui.Element
		draftInView   ui.Reader[bool]
		placer        *draftAnchorPlacer
	)
	ui.OnCleanup(func() {
		alive = false
		cachedPara = nil
		textEl = ui.Element{}
		anchorOverlay = ui.Element{}
		draftAnchorEl = ui.Element{}
		draftInView = nil
		if placer != nil {
			placer.anchorEl = ui.Element{}
		}
	})

	row.Children(func() {
		textWrap := ui.Box().Style(
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				if stackedMemo.Get() {
					return s.Of(s.Width(s.Fill), s.Grow(0))
				}
				return s.Grow(1)
			}),
		)

		textWrap.Children(func() {
			textEl = ui.Spans(func() []ui.Span { return paraMemo.Get().spans }).
				Key("text").
				Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						tok := r.tokens.Get()
						ps := paraMemo.Get()
						return s.Of(ps.paraAttr, s.TextColor(tok.Text.Primary))
					}),
				)

			// Heading accessibility role/level tracks formatting-only document updates.
			if h := headingMemo.Peek(); h > 0 {
				textEl.Role(ui.RoleHeading).Level(h)
			}
			headInit := false
			ui.Watch(headingMemo.Get, func(h, _ int) {
				if !headInit {
					headInit = true
					return
				}
				if !alive || !textEl.Valid() {
					return
				}
				if h > 0 {
					textEl.Role(ui.RoleHeading).Level(h)
				} else {
					textEl.Role(ui.RoleText).Level(0)
				}
			})

			if !r.embedded {
				placer = &draftAnchorPlacer{c: c, state: paraMemo}
				// Pass pointer hits through both boxes. Ignoring input here
				// would also skip the anchored popover in the Tab order.
				anchorOverlay = ui.Box().
					Style(paintutil.CanvasStyle).
					PassThrough(true).
					AccessHidden(true).
					Placer(placer)
				anchorOverlay.Children(func() {
					draftAnchorEl = ui.Box().
						PassThrough(true).
						AccessHidden(true)
					draftInView = draftAnchorEl.InView(ui.InViewOptions{})
					placer.anchorEl = draftAnchorEl
				})
			}
		})

		// Register paragraph text element ID for native SelectedTexts resolution.
		if textEl.Valid() {
			elID := textEl.ID()
			r.readerIDs[elID] = paraID
			ui.OnCleanup(func() {
				if cur, ok := r.readerIDs[elID]; ok && cur == paraID {
					delete(r.readerIDs, elID)
				}
			})

			// Tab from paragraph text enters an open selection draft when its editor is reachable.
			textEl.OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyTab && k.Mods == 0 {
					return r.enterInput()
				}
				return false
			})

			hitNotes := func(x, y float32) []uint64 {
				hc := paraMemo.Peek().hits(c, textEl)
				if hc == nil || len(hc.rects) == 0 || y < hc.minY || y >= hc.maxY {
					return nil
				}
				for _, hr := range hc.rects {
					rc := hr.rect
					if x >= rc.X && x < rc.X+rc.W && y >= rc.Y && y < rc.Y+rc.H {
						return hr.notes
					}
				}
				return nil
			}

			mount.ObserveInput(textEl, func(ev ui.InputEvent) {
				if ev.Button != 0 {
					return
				}
				switch ev.Kind {
				case ui.InputPointerDown:
					st.beginClick(r.mountID, paraID, ev.X, ev.Y)
					if notes := hitNotes(ev.X, ev.Y); len(notes) > 0 {
						st.core.ArmClick(notes)
					}
				case ui.InputPointerUp:
					if notes := st.endClick(r.mountID, paraID, ev.X, ev.Y, ev.Canceled); len(notes) > 0 {
						r.onClickReady(notes)
					}
				}
			})
		}

		// Register draft anchor element without writing signals during mount,
		// and relayout Placer whenever draft geometry changes.
		if !r.embedded && draftAnchorEl.Valid() {
			r.registerAnchor(index, draftAnchorEl, draftInView)
			ui.OnCleanup(func() {
				r.unregisterAnchor(index, draftAnchorEl)
			})
			type placeSnap struct {
				active bool
				start  int
				end    int
				key    paraLayoutKey
			}
			mounting := true
			readers.WatchChange(func() any {
				ps := paraMemo.Get()
				k := ps.key
				k.fontSize = normFloat32(k.fontSize)
				k.lineHeight = normFloat32(k.lineHeight)
				k.zoom = normFloat32(k.zoom)
				return placeSnap{
					active: ps.isDraftAnchor && ps.hasDraft && ps.current,
					start:  ps.draftStartRune,
					end:    ps.draftEndRune,
					key:    k,
				}
			}, func() {
				if !alive {
					return
				}
				if !mounting && anchorOverlay.Valid() {
					anchorOverlay.Relayout()
				}
			})
			mounting = false
		}

		// A stable wide rail and full-width narrow row keep annotation numbers
		// outside selectable text and prevent collection from rewrapping it.
		rail := ui.Row().
			Key("markers").
			Unselectable().
			Style(
				s.Wrap(true),
				s.Gap(4),
				s.Dynamic(func() s.Attr {
					if stackedMemo.Get() {
						return s.Of(s.Width(s.Auto), s.Shrink(1), s.Justify(s.Start))
					}
					return s.Of(s.Width(68), s.Shrink(0), s.Justify(s.End))
				}),
			)

		var cachedMarkers *noteIndex
		markerIDs := ui.NewMemoFunc(func() *noteIndex {
			_ = r.versionSig.Get()
			if !r.currentMemo.Get() {
				cachedMarkers = emptyNoteIndex
				return emptyNoteIndex
			}
			records := st.core.NoteRecords()
			indices := st.core.ParagraphMarkers(index)
			if cachedMarkers.matchesMarkers(records, indices) {
				return cachedMarkers
			}
			out := newNoteIndex(len(indices))
			for _, idx := range indices {
				if idx >= 0 && idx < len(records) {
					out.add(records[idx].ID)
				}
			}
			cachedMarkers = out
			return out
		}, sameNoteIndex)

		rail.Children(func() {
			ui.For(func() []string { return markerIDs.Get().keys }, func(id string) string { return id }, func(key string) {
				noteID := markerIDs.Peek().ids[key]
				mountParagraphMarker(r, noteID, func() {
					// A number may wrap onto a separate line. Reveal the
					// first highlighted line as well as its focus target.
					if hits := paraMemo.Peek().hits(c, textEl); hits != nil {
						for _, hit := range hits.rects {
							if slices.Contains(hit.notes, noteID) {
								textEl.Reveal(hit.rect)
								return
							}
						}
					}
				})
			})
		})
	})
}

// walkNearestIndices visits indices in [0, n) starting at pos (clamped),
// radiating outward with right before left at equal distance, stopping on the
// first visit that returns true.
func walkNearestIndices(n, pos int, visit func(idx int) bool) bool {
	if n <= 0 {
		return false
	}
	start := min(max(pos, 0), n-1)
	if visit(start) {
		return true
	}
	for d := 1; d < n; d++ {
		if start+d < n && visit(start+d) {
			return true
		}
		if start-d >= 0 && visit(start-d) {
			return true
		}
	}
	return false
}

func noteOrderNumber(st *State, noteID uint64) int {
	if _, order, ok := st.noteLookup(noteID); ok {
		return order
	}
	return 0
}

func mountParagraphMarker(r *readerMount, noteID uint64, revealText func()) {
	c := r.c
	st := r.st

	lastIdx := 0
	numMemo := ui.NewMemo(func() int {
		_ = r.versionSig.Get()
		n := noteOrderNumber(st, noteID)
		if n > 0 {
			lastIdx = n - 1
		}
		return n
	})
	numText := func() string {
		n := numMemo.Get()
		if n <= 0 {
			return ""
		}
		return strconv.Itoa(n)
	}
	openLabel := func() string {
		n := numMemo.Get()
		if n <= 0 {
			return ""
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "annotationOpenNote", map[string]any{"number": n})
	}
	selectedMemo := ui.NewMemo(func() bool {
		_ = r.versionSig.Get()
		return st.core.SelectedID() == noteID
	})

	marker := button.Button(numText, button.Options{
		Style: button.Style{
			Size:     button.Small,
			Variant:  button.Quiet,
			Pill:     true,
			Selected: selectedMemo.Get,
		},
	}).
		Key(noteID).
		Label(openLabel).
		Tooltip(openLabel).
		Style(
			s.MinWidth(28),
			s.Padding(0, 6),
			s.Dynamic(func() s.Attr {
				if selectedMemo.Get() {
					return s.Attr{}
				}
				tok := r.tokens.Get()
				return s.Of(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Quiet))
			}),
		)

	mount.IgnoreInheritedRepeat(marker)
	r.markerEls[noteID] = marker
	focused := ui.Untrack(marker.Focused)
	marker.OnFocus(func(on bool) {
		focused = on
		if on {
			r.focusedMarker = marker
		} else if r.focusedMarker == marker {
			r.focusedMarker = ui.Element{}
		}
	})
	active, hidden := c.WindowActive(), c.WindowHidden()
	ui.OnCleanup(func() {
		if cur, ok := r.markerEls[noteID]; ok && cur == marker {
			delete(r.markerEls, noteID)
		}
		if r.focusedMarker == marker {
			r.focusedMarker = ui.Element{}
		}
		if !focused || !r.alive || !r.scope.Valid() || !r.currentMemo.Peek() || r.disabledNow() || !r.gate.Peek().CanAct() {
			return
		}
		if !active.Peek() || hidden.Peek() || c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin) {
			return
		}
		records := st.core.NoteRecords()
		opts := ui.FocusOptions{PreventScroll: true}
		handed := walkNearestIndices(len(records), lastIdx, func(idx int) bool {
			id := records[idx].ID
			if id == noteID {
				return false
			}
			if el := r.markerEls[id]; el.Valid() {
				el.Focus(opts)
				return ui.Untrack(el.Focused)
			}
			return false
		})
		if !handed {
			r.readerSlot.Focus(opts)
		}
	})
	var down ui.Point
	var mouse markerClick
	marker.OnPointer(func(ev ui.PointerEvent) {
		mouse = markerClick{}
		if ev.Kind == ui.PointerPress {
			down = ev.Window
		} else if ev.Kind == ui.PointerRelease && ev.Pointer == ui.PointerMouse && ev.Button == 0 {
			mouse = markerClick{window: weak.Make(c), point: down}
			c.Post(func() { mouse = markerClick{} })
		}
	})
	attachGuardedClick(marker, func() bool {
		return r.gate.Peek().CanAct() && !r.disabledNow() && r.currentMemo.Peek()
	}, func() {
		if mouse.window.Value() == c {
			st.markerClick = mouse
			mouse = markerClick{}
		}
		if st.LocateNote(noteID) {
			if r.onLocate != nil {
				if live, ok := st.core.NoteByID(noteID); ok {
					r.onLocate(fromCoreNote(live))
				}
			}
		}
	})

	attachLocationReveal(c, st, marker, revealText, noteID, true, r.locSeqSig, r.gate, func() bool { return r.disabledNow() }, r.currentMemo)
}

func attachLocationReveal(
	c *ui.Context,
	st *State,
	target ui.Element,
	revealContent func(),
	noteID uint64,
	source bool,
	locSeqSig *ui.Signal[uint64],
	gate *overlay.AvailabilityGate,
	disabledNow func() bool,
	validReader ui.Reader[bool],
) {
	if !target.Valid() {
		return
	}
	alive := true
	var postGen uint64
	ui.OnCleanup(func() {
		alive = false
		postGen++
		target = ui.Element{}
	})

	isValidPeek := func() bool {
		return validReader == nil || validReader.Peek()
	}

	canFocusPeek := func(initialMount bool) bool {
		a := gate.Peek()
		ok := a.CanAct()
		if initialMount {
			ok = a.CanAnimate()
		}
		return ok && !disabledNow() && isValidPeek()
	}

	// Offscreen targets inside a scroll container cannot satisfy CanAct until
	// scrolled into view; permit scrolling laid-out, enabled, unhidden targets
	// first and defer focus + consumption until CanAct becomes true.
	canScrollPeek := func() bool {
		a := gate.Peek()
		return !a.Hidden && !a.Inactive && !a.Disabled && !a.IgnoreInput && !disabledNow() && isValidPeek()
	}

	reveal := func() {
		revealContent()
		if source {
			target.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	}
	// Show the comment first, then bring the quote back just far enough
	// to keep keyboard focus visible in a short viewport.
	focus := ui.FocusOptions{PreventScroll: !source}
	revealAndFocus := func() {
		reveal()
		target.Focus(focus)
		if !source && ui.Untrack(target.FocusVisible) {
			target.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	}
	tryReveal := func(initialMount bool) {
		if !alive || !target.Valid() || !st.core.MatchesLocation(noteID, source) {
			return
		}
		if canFocusPeek(initialMount) {
			if initialMount {
				// On fresh mount (for example when Reader remounts after being hidden),
				// AutoFocus executes during beforeLayout in the same frame if visible.
				target.AutoFocus(focus)
			}
			if target.Bounds().H > 0 {
				revealAndFocus()
				if ui.Untrack(target.Focused) {
					pending := st.core.BeginLocationPlacement()
					if st.core.MarkLocationPlaced(pending) {
						st.core.ConsumeLocationIfPlaced(noteID, source, true)
					}
					return
				}
			}
			target.Repaint()
			return
		}
		if !initialMount && canScrollPeek() && target.Bounds().H > 0 {
			reveal()
			target.Repaint()
		}
	}

	// Handle a location request that was already pending before this target mounted.
	tryReveal(true)

	// React whenever a new LocateSource/LocateNote arrives or availability changes.
	watchInit := false
	readers.WatchUint64(func() uint64 {
		a := gate.Get()
		var bits uint64
		if a.CanAct() {
			bits |= 1
		}
		if !a.Hidden && !a.Inactive && !a.Disabled && !a.IgnoreInput {
			bits |= 2
		}
		if validReader == nil || validReader.Get() {
			bits |= 4
		}
		return (locSeqSig.Get() << 3) | bits
	}, func(_, _ uint64) {
		if !watchInit {
			watchInit = true
			return
		}
		tryReveal(false)
	})

	// When a previously hidden or newly mounted target paints its first positive
	// frame, consume the pending location request on the UI post queue (never
	// focusing or mutating state synchronously inside DrawOver).
	target.DrawOver(func(_ *ui.Painter, bounds ui.Rect) {
		if !alive || bounds.H <= 0 || !st.core.MatchesLocation(noteID, source) {
			return
		}
		if !canFocusPeek(false) {
			return
		}
		expected := st.core.BeginLocationPlacement()
		postGen++
		gen := postGen
		c.Post(func() {
			if !alive || gen != postGen || !target.Valid() {
				return
			}
			if !canFocusPeek(false) {
				return
			}
			if target.Bounds().H <= 0 || !st.core.MarkLocationPlaced(expected) {
				return
			}
			if st.core.ConsumeLocationIfPlaced(noteID, source, true) {
				revealAndFocus()
			}
		})
	})
}
