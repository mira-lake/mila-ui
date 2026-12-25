package annotation

import (
	"math"
	"slices"
	"strconv"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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

type paraLayoutKey struct {
	font       string
	fontSize   float32
	lineHeight float32
	heading    int
	locale     string
	zoom       float32
	rtl        bool
	runsGen    uint64
	doc        *Document
	current    bool
}

type paraRenderState struct {
	current        bool
	spans          []ui.Span
	paraAttr       s.Attr
	annotated      []annotatedRunSpan
	hasDraft       bool
	draftStartRune int
	draftEndRune   int
	tokStamp       uint64
	effSelectedID  uint64
	runs           []annotationcore.TextRun
	key            paraLayoutKey
}

func textRunsEqual(a, b []annotationcore.TextRun) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].SpanIndex != b[i].SpanIndex ||
			a[i].Text != b[i].Text ||
			a[i].Draft != b[i].Draft ||
			!slices.Equal(a[i].Notes, b[i].Notes) {
			return false
		}
	}
	return true
}

func cloneTextRuns(src []annotationcore.TextRun) []annotationcore.TextRun {
	if len(src) == 0 {
		return nil
	}
	dst := make([]annotationcore.TextRun, len(src))
	for i, r := range src {
		dst[i] = annotationcore.TextRun{
			SpanIndex: r.SpanIndex,
			Text:      r.Text,
			Notes:     slices.Clone(r.Notes),
			Draft:     r.Draft,
		}
	}
	return dst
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
	c        *ui.Context
	state    *ui.Memo[*paraRenderState]
	anchorEl ui.Element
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
	if !st.hasDraft || !st.current || w <= 0 || len(st.spans) == 0 {
		// Keep a tiny invisible 1x1 anchor at paragraph origin while idle so
		// InView reflects the paragraph's own visibility and a fresh floating
		// selection mounts on Frame 1 before repositioning to the draft rect.
		p.anchorEl.Place(0, 0, 1, 1)
		return
	}
	lay := textmeasure.ShapeRichText(p.c, st.spans, st.paraAttr, max(w, 0.01), st.key.rtl)
	rects := textmeasure.SelectionRectsForRunes(lay, st.draftStartRune, st.draftEndRune)
	if len(rects) == 0 {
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
		n := utf8.RuneCountInString(run.Text)
		if len(run.Notes) > 0 && n > 0 {
			annotated = append(annotated, annotatedRunSpan{
				startRune: runePos,
				endRune:   runePos + n,
				notes:     run.Notes,
			})
		}
		if run.Draft && n > 0 {
			hasDraft = true
			draftStart = runePos
			draftEnd = runePos + n
		}
		runePos += n
	}
	return spans, annotated, hasDraft, draftStart, draftEnd
}

type readerParaDeps struct {
	c                *ui.Context
	st               *State
	docMemo          *ui.Memo[*Document]
	currentMemo      *ui.Memo[bool]
	versionSig       *ui.Signal[uint64]
	locSeqSig        *ui.Signal[uint64]
	compactMemo      *ui.Memo[bool]
	fontSize         float32
	lineHeight       float32
	tokens           ui.Reader[*theme.Tokens]
	dirReader        ui.Reader[ui.Direction]
	effectiveDis     ui.Reader[bool]
	winHidden        ui.Reader[bool]
	disabledNow      func() bool
	onLocate         func(Note)
	onTabAvailable   func() bool
	onTab            func()
	onPointerUp      func()
	readerIDs        map[uint64]string
	registerAnchor   func(paraIdx int, el ui.Element)
	unregisterAnchor func(paraIdx int, el ui.Element)
}

func mountReaderParagraph(d readerParaDeps, paraID string, index int) {
	c := d.c
	st := d.st
	alive := true

	headingMemo := ui.NewMemo(func() int {
		doc := d.docMemo.Get()
		if doc == nil || index < 0 || index >= doc.coreDoc().ParagraphCount() {
			return 0
		}
		return doc.coreDoc().Paragraph(index).Heading
	})

	stackedMemo := ui.NewMemo(func() bool {
		return d.compactMemo.Get() || headingMemo.Get() > 0
	})

	var cachedPara *paraRenderState
	var runsGen uint64
	paraMemo := ui.NewMemoFunc(func() *paraRenderState {
		_ = d.versionSig.Get()
		doc := d.docMemo.Get()
		cur := d.currentMemo.Get()
		tok := d.tokens.Get()
		tokStamp := paintutil.TokenStamp(tok)
		heading := headingMemo.Get()
		pSize := annotationcore.HeadingFontSize(d.fontSize, heading)
		font := tok.Typography.UIFont
		if font == "" {
			font = c.Theme().Font
		}
		rtl := d.dirReader.Get() == ui.RightToLeft
		loc := c.Locale()
		zoom := c.Zoom()
		var runs []annotationcore.TextRun
		var effSel uint64
		if cur {
			runs = st.core.ParagraphRuns(index)
			effSel = effectiveSelectedInRuns(runs, st.core.SelectedID())
		}
		if cachedPara != nil &&
			cachedPara.key.font == font &&
			cachedPara.key.fontSize == pSize &&
			cachedPara.key.lineHeight == d.lineHeight &&
			cachedPara.key.heading == heading &&
			cachedPara.key.locale == loc &&
			cachedPara.key.zoom == zoom &&
			cachedPara.key.rtl == rtl &&
			cachedPara.key.doc == doc &&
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
			paraAttr:       buildParagraphAttr(font, pSize, d.lineHeight, heading),
			annotated:      annotated,
			hasDraft:       hasDraft,
			draftStartRune: dStart,
			draftEndRune:   dEnd,
			tokStamp:       tokStamp,
			effSelectedID:  effSel,
			runs:           clonedRuns,
			key: paraLayoutKey{
				font:       font,
				fontSize:   pSize,
				lineHeight: d.lineHeight,
				heading:    heading,
				locale:     loc,
				zoom:       zoom,
				rtl:        rtl,
				runsGen:    runsGen,
				doc:        doc,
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
		placer        *draftAnchorPlacer
	)
	ui.OnCleanup(func() {
		alive = false
		textEl = ui.Element{}
		anchorOverlay = ui.Element{}
		draftAnchorEl = ui.Element{}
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
						tok := d.tokens.Get()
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
					textEl.Role(ui.RoleNone).Level(0)
				}
			})

			placer = &draftAnchorPlacer{c: c, state: paraMemo}
			anchorOverlay = ui.Box().
				Style(paintutil.CanvasStyle).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				Placer(placer)
			anchorOverlay.Children(func() {
				draftAnchorEl = ui.Box().
					PassThrough(true).
					IgnoreInput(true).
					AccessHidden(true)
				placer.anchorEl = draftAnchorEl
			})
		})

		// Register paragraph text element ID for native SelectedTexts resolution.
		if textEl.Valid() {
			elID := textEl.ID()
			d.readerIDs[elID] = paraID
			ui.OnCleanup(func() {
				if cur, ok := d.readerIDs[elID]; ok && cur == paraID {
					delete(d.readerIDs, elID)
				}
			})

			// Tab from paragraph text enters an open selection draft.
			textEl.OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyTab && k.Mods == 0 && d.onTabAvailable != nil && d.onTabAvailable() {
					if d.onTab != nil {
						d.onTab()
					}
					return true
				}
				return false
			})

			// Cache shaped layout for exact highlight hit-testing across clicks.
			type layoutCache struct {
				key   paraLayoutKey
				width float32
				lay   *ui.TextLayout
			}
			var cached layoutCache
			hitNotes := func(x, y float32) []uint64 {
				ps := paraMemo.Peek()
				if !ps.current || len(ps.annotated) == 0 || len(ps.spans) == 0 {
					return nil
				}
				w := textEl.Bounds().W
				if w <= 0 {
					return nil
				}
				if cached.lay == nil || cached.key != ps.key || cached.width != w {
					cached.lay = textmeasure.ShapeRichText(c, ps.spans, ps.paraAttr, max(w, 0.01), ps.key.rtl)
					cached.key = ps.key
					cached.width = w
				}
				for _, ar := range ps.annotated {
					for _, r := range textmeasure.SelectionRectsForRunes(cached.lay, ar.startRune, ar.endRune) {
						if x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H {
							return ar.notes
						}
					}
				}
				return nil
			}

			textEl.ObserveInput(func(ev ui.InputEvent) {
				if ev.Button != 0 {
					return
				}
				switch ev.Kind {
				case ui.InputPointerDown:
					st.core.BeginClick(ev.X, ev.Y)
					if notes := hitNotes(ev.X, ev.Y); len(notes) > 0 {
						st.core.ArmClick(notes)
					}
				case ui.InputPointerUp:
					st.core.EndClick(ev.X, ev.Y, ev.Canceled)
					if d.onPointerUp != nil {
						d.onPointerUp()
					}
				}
			})
		}

		// Register draft anchor element without writing signals during mount,
		// and relayout Placer whenever draft geometry changes.
		if draftAnchorEl.Valid() {
			if d.registerAnchor != nil {
				d.registerAnchor(index, draftAnchorEl)
			}
			ui.OnCleanup(func() {
				if d.unregisterAnchor != nil {
					d.unregisterAnchor(index, draftAnchorEl)
				}
			})
			type placeSnap struct {
				has   bool
				start int
				end   int
				key   paraLayoutKey
			}
			placeReady := false
			readers.WatchChange(func() any {
				ps := paraMemo.Get()
				k := ps.key
				k.fontSize = normFloat32(k.fontSize)
				k.lineHeight = normFloat32(k.lineHeight)
				k.zoom = normFloat32(k.zoom)
				return placeSnap{
					has:   ps.hasDraft && ps.current,
					start: ps.draftStartRune,
					end:   ps.draftEndRune,
					key:   k,
				}
			}, func() {
				if !alive {
					return
				}
				if placeReady && anchorOverlay.Valid() {
					anchorOverlay.Relayout()
				}
				placeReady = true
			})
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
			_ = d.versionSig.Get()
			if !d.currentMemo.Get() {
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
				mountParagraphMarker(d, noteID)
			})
		})
	})
}

func noteOrderNumber(st *State, noteID uint64) int {
	if _, order, ok := st.noteLookup(noteID); ok {
		return order
	}
	return 0
}

func mountParagraphMarker(d readerParaDeps, noteID uint64) {
	c := d.c
	st := d.st
	u := st.noteUIFor(noteID)

	numMemo := ui.NewMemo(func() int {
		_ = d.versionSig.Get()
		return noteOrderNumber(st, noteID)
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
		_ = d.versionSig.Get()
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
				tok := d.tokens.Get()
				return s.Of(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Quiet))
			}),
		)

	u.marker.Bind(marker)
	attachGuardedClick(marker, func() bool {
		return !d.winHidden.Peek() && !d.disabledNow() && d.currentMemo.Peek()
	}, func() {
		if st.LocateNote(noteID) {
			if d.onLocate != nil {
				if live, ok := st.core.NoteByID(noteID); ok {
					d.onLocate(fromCoreNote(live))
				}
			}
		}
	})

	attachLocationReveal(c, st, marker, noteID, true, d.locSeqSig, d.winHidden, d.effectiveDis, d.disabledNow, d.currentMemo)
}

func attachLocationReveal(
	c *ui.Context,
	st *State,
	target ui.Element,
	noteID uint64,
	source bool,
	locSeqSig *ui.Signal[uint64],
	winHidden ui.Reader[bool],
	effectiveDis ui.Reader[bool],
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

	tryReveal := func(initialMount bool) {
		if !alive || !target.Valid() || !st.core.MatchesLocation(noteID, source) {
			return
		}
		if winHidden.Peek() || disabledNow() || !isValidPeek() {
			return
		}
		if initialMount {
			// On fresh mount (for example when Reader remounts after being hidden),
			// AutoFocus executes during beforeLayout in the same frame if visible.
			target.AutoFocus()
		}
		if target.Bounds().H > 0 {
			target.ScrollIntoView(ui.ScrollIntoViewOptions{})
			target.Focus()
			if ui.Untrack(target.Focused) {
				pending := st.core.BeginLocationPlacement()
				if st.core.MarkLocationPlaced(pending) {
					st.core.ConsumeLocationIfPlaced(noteID, source, true)
				}
				return
			}
		}
		st.core.BeginLocationPlacement()
		target.Repaint()
	}

	// Handle a location request that was already pending before this target mounted.
	tryReveal(true)

	// React whenever a new LocateSource/LocateNote arrives or visibility/disabled changes.
	watchInit := false
	readers.WatchUint64(func() uint64 {
		var bits uint64
		if winHidden.Get() {
			bits |= 1
		}
		if effectiveDis.Get() {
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
		if winHidden.Peek() || disabledNow() || !isValidPeek() {
			return
		}
		expected := annotationcore.LocationRequest{ID: noteID, Source: source}
		postGen++
		gen := postGen
		c.Post(func() {
			if !alive || gen != postGen || !target.Valid() {
				return
			}
			if winHidden.Peek() || disabledNow() || !isValidPeek() {
				return
			}
			if !st.core.MarkLocationPlaced(expected) {
				return
			}
			if st.core.ConsumeLocationIfPlaced(noteID, source, target.Bounds().H > 0) {
				target.ScrollIntoView(ui.ScrollIntoViewOptions{})
				target.Focus()
			}
		})
	})
}
