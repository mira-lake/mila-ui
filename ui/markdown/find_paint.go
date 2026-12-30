package markdown

import (
	"strconv"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func thCodeFont(th *nativemd.Theme) string {
	if th != nil && th.CodeFont != "" {
		return th.CodeFont
	}
	return theme.DefaultMonoFont
}

func thFontSize(th *nativemd.Theme) float32 {
	if th != nil && th.FontSize > 0 {
		return th.FontSize
	}
	return 14
}

func thLineHeight(th *nativemd.Theme) float32 {
	if th != nil && th.LineHeight > 0 {
		return th.LineHeight
	}
	return 1.5
}

func thCodeBlockPad(th *nativemd.Theme) float32 {
	base := thFontSize(th)
	if th != nil && th.CodeBlockPadding > 0 {
		return base * th.CodeBlockPadding
	}
	return base * 0.85
}

func (e *findBlockEntry) ensureLayout(width float32, th *nativemd.Theme, rtl, wrapCode bool) *ui.TextLayout {
	font := ""
	size := thFontSize(th)
	lineH := thLineHeight(th)
	if th != nil && th.Font != "" {
		font = th.Font
	}
	var (
		baseStyle s.Attr
		weight    s.Weight
	)
	switch e.kind {
	case findBlockHeading:
		hRatio, hWeight := resolveHeadingStyle(th, e.level)
		size = size * hRatio
		weight = hWeight
	case findBlockCode, findBlockMath:
		font = thCodeFont(th)
		if th != nil && th.CodeSize > 0 {
			size = size * th.CodeSize
		} else {
			size = size * 0.875
		}
		if th != nil && th.CodeLineHeight > 0 {
			lineH = th.CodeLineHeight
		} else {
			lineH = 1.4
		}
	}

	shapeW := width
	if e.kind == findBlockCode && !wrapCode || e.parserKind == parser.MathBlock {
		shapeW = 0
	}
	if e.cachedLayout != nil &&
		e.cachedWidth == shapeW &&
		e.cachedFont == font &&
		e.cachedSize == size &&
		e.cachedLineH == lineH &&
		e.cachedWeight == weight &&
		e.cachedRTL == rtl &&
		e.cachedPlain == e.plain &&
		e.cachedSpansHash == e.spansHash &&
		(e.kind != findBlockCode || e.cachedWrapCode == wrapCode) {
		return e.cachedLayout
	}
	switch e.kind {
	case findBlockHeading:
		baseStyle = s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH), s.FontWeight(weight))
	case findBlockCode:
		baseStyle = s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH), s.TabSize(4))
	default:
		baseStyle = s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH))
	}
	spans := e.spans
	if len(spans) == 0 {
		spans = []ui.Span{{Text: e.plain}}
	}
	res := textmeasure.ShapeRichText(nil, spans, baseStyle, shapeW, rtl)
	e.cachedWidth = shapeW
	e.cachedFont = font
	e.cachedSize = size
	e.cachedLineH = lineH
	e.cachedWeight = weight
	e.cachedRTL = rtl
	e.cachedPlain = e.plain
	e.cachedSpansHash = e.spansHash
	e.cachedWrapCode = wrapCode
	e.cachedLayout = res
	return res
}

func (e *findBlockEntry) ensureTableGeo(th *nativemd.Theme, rtl bool) *findTableGeo {
	if e.tableCols <= 0 || len(e.tableCells) == 0 {
		return nil
	}
	font := ""
	if th != nil && th.Font != "" {
		font = th.Font
	}
	size := thFontSize(th)
	lineH := thLineHeight(th)
	padXEm := float32(0.6)
	padYEm := float32(0.35)
	maxColEm := float32(24)
	strongW := s.Semibold
	if th != nil {
		if th.TableCellPadding[0] > 0 {
			padXEm = th.TableCellPadding[0]
		}
		if th.TableCellPadding[1] > 0 {
			padYEm = th.TableCellPadding[1]
		}
		if th.TableMaxColumn > 0 {
			maxColEm = th.TableMaxColumn
		}
		if th.StrongWeight > 0 {
			strongW = th.StrongWeight
		}
	}
	padX := size * padXEm
	padY := size * padYEm
	maxW := size * maxColEm

	key := findTableGeoKey{
		rev:     e.tableContentRev,
		font:    font,
		size:    size,
		lineH:   lineH,
		strongW: strongW,
		padX:    padX,
		padY:    padY,
		maxW:    maxW,
		rtl:     rtl,
	}
	if e.tableGeo.valid && e.tableGeo.key == key {
		return &e.tableGeo
	}

	cols := e.tableCols
	colW := make([]float32, cols)
	numRows := 0
	for i := range e.tableCells {
		cell := &e.tableCells[i]
		if cell.row+1 > numRows {
			numRows = cell.row + 1
		}
		if cell.col < 0 || cell.col >= cols {
			continue
		}
		spans := cell.spans
		if len(spans) == 0 {
			spans = []ui.Span{{Text: cell.plain}}
		}
		base := s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH))
		if cell.hdr {
			base = s.Of(base, s.FontWeight(strongW))
		}
		lay := ui.ShapeRichTextWith(spans, base, ui.TextShape{Width: 0, RTL: rtl})
		cw := float32(0)
		if lay != nil {
			cw = lay.Width
		}
		colW[cell.col] = max(colW[cell.col], min(cw, maxW)+2*padX+1)
	}
	colX := make([]float32, cols)
	totalW := float32(2) // 1px left + 1px right border
	if !rtl {
		var x float32
		for c := 0; c < cols; c++ {
			colX[c] = x
			x += colW[c]
		}
		totalW += x
	} else {
		var x float32
		for c := cols - 1; c >= 0; c-- {
			colX[c] = x
			x += colW[c]
		}
		totalW += x
	}

	rowH := make([]float32, max(1, numRows))
	cellLayouts := make([]*ui.TextLayout, len(e.tableCells))
	for i := range e.tableCells {
		cell := &e.tableCells[i]
		if cell.col < 0 || cell.col >= cols || cell.row < 0 || cell.row >= len(rowH) {
			continue
		}
		textW := max(float32(1), colW[cell.col]-2*padX)
		spans := cell.spans
		if len(spans) == 0 {
			spans = []ui.Span{{Text: cell.plain}}
		}
		align := s.Start
		switch cell.align {
		case parser.AlignCenter:
			align = s.Center
		case parser.AlignRight:
			align = s.End
		}
		base := s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH), s.TextAlign(align))
		if cell.hdr {
			base = s.Of(base, s.FontWeight(strongW))
		}
		lay := textmeasure.ShapeRichText(nil, spans, base, textW, rtl)
		if lay != nil {
			rowH[cell.row] = max(rowH[cell.row], lay.Height+2*padY)
		} else {
			rowH[cell.row] = max(rowH[cell.row], size*lineH+2*padY)
		}
		cellLayouts[i] = lay
	}

	rowY := make([]float32, len(rowH))
	var y float32
	for r := range rowH {
		rowY[r] = y
		y += rowH[r]
	}

	e.tableGeo = findTableGeo{
		valid:  true,
		key:    key,
		colW:   colW,
		colX:   colX,
		rowH:   rowH,
		rowY:   rowY,
		totalW: totalW,
		totalH: y + 2,
		padX:   padX,
		padY:   padY,
		cells:  cellLayouts,
	}
	return &e.tableGeo
}

func (e *findBlockEntry) contentOriginY(rect ui.Rect, layoutH float32, th *nativemd.Theme) float32 {
	extra := float32(0)
	if e.kind == findBlockHeading && th != nil && e.level >= 1 && e.level <= 6 && th.Headings[e.level-1].Rule {
		extra = thFontSize(th)*0.3 + 1
	}
	topPad := max(float32(0), rect.H-layoutH-extra)
	return rect.Y + topPad
}

func (e *findBlockEntry) paintBlockMatches(
	p *ui.Painter,
	rect ui.Rect,
	matches []findMatch,
	currentOrdinal int,
	colors findColorPair,
	th *nativemd.Theme,
	rtl, wrapCode bool,
) {
	lay := e.ensureLayout(rect.W, th, rtl, wrapCode)
	if lay == nil {
		return
	}
	originY := e.contentOriginY(rect, lay.Height, th)

	otherCol := paintutil.PainterColor(p, nil, colors.match)
	curCol := paintutil.PainterColor(p, nil, colors.current)
	for _, em := range matches {
		if em.runeEnd <= em.runeStart {
			continue
		}
		col := otherCol
		if em.ordinal == currentOrdinal {
			col = curCol
		}
		for _, rr := range e.selectionRects(lay, em) {
			rr.X += rect.X
			rr.Y += originY
			if e.parserKind == parser.MathBlock {
				rr = rr.Intersect(rect)
			}
			if rr.W > 0 && rr.H > 0 {
				p.Fill(rr, col, 2)
			}
		}
	}
}

// The layout's rectangle type is private. Keep its scratch slice alongside
// the converted rectangles and consume each result before the next call.
func (e *findBlockEntry) selectionRects(l *ui.TextLayout, m findMatch) []ui.Rect {
	if e.selection == nil {
		raw := l.Selection(0, 0)
		var out []ui.Rect
		e.selection = func(layout *ui.TextLayout, start, end int) []ui.Rect {
			raw = layout.AppendSelection(raw[:0], start, end, false)
			out = out[:0]
			for _, r := range raw {
				out = append(out, ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H})
			}
			return out
		}
	}
	return e.selection(l, m.runeStart, m.runeEnd)
}

// codeLayout keeps the content origin independent of the viewport clip.
// Navigation can reveal a match even when it is entirely outside that clip.
type codeLayout struct {
	lay    *ui.TextLayout
	bounds ui.Rect
	x, y   float32
}

func (e *findBlockEntry) codeLayout(body findCodeBody, th *nativemd.Theme, wrap bool) codeLayout {
	if !body.el.Valid() {
		return codeLayout{}
	}
	br := body.el.Bounds()
	if !isFiniteRect(br) || br.H <= 0 {
		return codeLayout{}
	}
	pad := thCodeBlockPad(th)
	return codeLayout{lay: e.ensureLayout(max(1, br.W-2*pad), th, false, wrap), bounds: br,
		x: br.X + pad - ui.Untrack(body.scroll.X), y: br.Y + thFontSize(th)*0.25}
}

func (g codeLayout) visible(matches []findMatch) []findMatch {
	// Matches are disjoint and ordered by rune range. Keep matches crossing
	// either edge, including spans that start above the first visible line.
	lines := g.lay.Lines
	top, bottom := g.bounds.Y-g.y, g.bounds.Y-g.y+g.bounds.H
	// Seek to the first visible line, then walk just the viewport.
	first, end := 0, len(lines)
	for first < end {
		mid := first + (end-first)/2
		if lines[mid].Y+lines[mid].Height <= top {
			first = mid + 1
		} else {
			end = mid
		}
	}
	for end < len(lines) && lines[end].Y < bottom {
		end++
	}
	if first == end {
		return nil
	}
	lo, hi := lines[first].Start, lines[end-1].End
	// A hard break owns a selection box on the preceding line. A soft
	// wrap starts the next line at End and has no such box.
	if end < len(lines) && lines[end].Start > hi {
		hi++
	}
	a, b := 0, len(matches)
	for a < b {
		mid := a + (b-a)/2
		if matches[mid].runeEnd <= lo {
			a = mid + 1
		} else {
			b = mid
		}
	}
	for b < len(matches) && matches[b].runeStart < hi {
		b++
	}
	return matches[a:b]
}

func clipSelection(raw []ui.Rect, x, y float32, bounds ui.Rect) []ui.Rect {
	out := raw[:0]
	for _, r := range raw {
		r.X += x
		r.Y += y
		if cr := r.Intersect(bounds); cr.W > 0 {
			out = append(out, cr)
		}
	}
	return out
}

func (e *findBlockEntry) tableMatchRects(m findMatch, th *nativemd.Theme, rtl bool) ([]ui.Rect, bool) {
	if !e.el.Valid() {
		return nil, false
	}
	r := e.el.Bounds()
	if !isFiniteRect(r) || r.W <= 0 || r.H <= 0 {
		return nil, false
	}
	geo := e.ensureTableGeo(th, rtl)
	if geo != nil && m.cellIdx >= 0 && m.cellIdx < len(e.tableCells) && m.cellIdx < len(geo.cells) {
		cell := &e.tableCells[m.cellIdx]
		if cell.row >= 0 && cell.row < len(geo.rowY) && cell.col >= 0 && cell.col < len(geo.colX) {
			gridX := r.X + 1
			if rtl && r.W > geo.totalW {
				gridX = r.X + (r.W - geo.totalW) + 1
			}
			gridY := r.Y + max(float32(0), r.H-geo.totalH) + 1
			cellX := gridX + geo.colX[cell.col]
			cellY := gridY + geo.rowY[cell.row]
			cg := geo.cells[m.cellIdx]
			if cg != nil && m.runeEnd > m.runeStart {
				raw := e.selectionRects(cg, m)
				if len(raw) > 0 {
					out := clipSelection(raw, cellX+geo.padX, cellY+geo.padY, r)
					return out, len(out) > 0
				}
			}
			band := ui.Rect{
				X: cellX + 2,
				Y: cellY + 1,
				W: max(0, geo.colW[cell.col]-4),
				H: max(2, geo.rowH[cell.row]-2),
			}.Intersect(r)
			if band.W > 0 && band.H > 0 {
				return []ui.Rect{band}, true
			}
		}
	}
	return nil, false
}

func (f *readerFind) matchTopY(e *findBlockEntry, m findMatch, viewTopY float32, th *nativemd.Theme, rtl, wrapCode bool) (topY, height float32, ok bool) {
	if e == nil || !e.el.Valid() {
		return 0, 0, false
	}
	if e.kind == findBlockTable {
		if rects, rok := e.tableMatchRects(m, th, rtl); rok && len(rects) > 0 {
			return rects[0].Y - viewTopY, rects[0].H, true
		}
		rect := e.el.Bounds()
		if !isFiniteRect(rect) || rect.H <= 0 {
			return 0, 0, false
		}
		return rect.Y - viewTopY, rect.H, true
	}
	if e.kind == findBlockCode {
		body := f.codeBody(e.sourceLine)
		g := e.codeLayout(body, th, wrapCode)
		if g.lay != nil {
			if rects := e.selectionRects(g.lay, m); len(rects) > 0 {
				r := rects[0]
				if !wrapCode && (g.x+r.X < g.bounds.X || g.x+r.X+r.W > g.bounds.X+g.bounds.W) {
					body.scroll.ScrollTo(max(0, r.X-g.bounds.W*0.2), 0)
				}
				return g.y + r.Y - viewTopY, r.H, true
			}
		}
		rect := e.el.Bounds()
		if !isFiniteRect(rect) || rect.H <= 0 {
			return 0, 0, false
		}
		return rect.Y - viewTopY, rect.H, true
	}
	rect := e.el.Bounds()
	if !isFiniteRect(rect) || rect.H <= 0 {
		return 0, 0, false
	}
	lay := e.ensureLayout(rect.W, th, rtl, wrapCode)
	if lay != nil && m.runeEnd > m.runeStart {
		if rects := lay.Selection(m.runeStart, m.runeEnd); len(rects) > 0 {
			originY := e.contentOriginY(rect, lay.Height, th)
			return (originY - viewTopY) + rects[0].Y, rects[0].H, true
		}
	}
	return rect.Y - viewTopY, rect.H, true
}

func appendLiteralMatches(dst []findMatch, text, query string, entryIdx, cellIdx, qRunes int) []findMatch {
	if len(text) < len(query) || query == "" {
		return dst
	}

	off := 0
	runeOff := 0
	for off < len(text) {
		rel := strings.Index(text[off:], query)
		if rel < 0 {
			break
		}
		matchStart := off + rel
		runeOff += utf8.RuneCountInString(text[off:matchStart])
		matchEnd := matchStart + len(query)
		dst = append(dst, findMatch{
			entryIdx:  entryIdx,
			cellIdx:   cellIdx,
			byteStart: matchStart,

			runeStart: runeOff,
			runeEnd:   runeOff + qRunes,
		})
		off = matchEnd
		runeOff += qRunes
	}
	return dst
}

func computeFindMatches(entries []*findBlockEntry, query string) []findMatch {
	if query == "" || len(entries) == 0 {
		return nil
	}
	qRunes := utf8.RuneCountInString(query)
	var matches []findMatch
	for idx, e := range entries {
		if e.kind == findBlockTable {
			for ci := range e.tableCells {
				matches = appendLiteralMatches(matches, e.tableCells[ci].plain, query, idx, ci, qRunes)
			}
			continue
		}
		matches = appendLiteralMatches(matches, e.plain, query, idx, -1, qRunes)
	}
	return matches
}

func (f *readerFind) paintOverlayBlocks(
	p *ui.Painter,
	viewRect ui.Rect,
	currentOrdinal int,
	tok *theme.Tokens,
	th *nativemd.Theme,
	rtl, wrapCode bool,
) {
	if len(f.overlayEntries) == 0 || !isFiniteRect(viewRect) {
		return
	}
	if tok == nil {
		tok = theme.TokensPtrFor(nil)
	}
	colors := findColorsFor(tok)
	otherCol := paintutil.PainterColor(p, nil, colors.match)
	curCol := paintutil.PainterColor(p, nil, colors.current)
	for _, e := range f.overlayEntries {
		if e == nil || !e.el.Valid() || e.el.Bounds().Intersect(viewRect).H <= 0 {
			continue
		}
		blockMatches := f.matchesByEntry[e.id]
		if len(blockMatches) == 0 {
			continue
		}
		var g codeLayout
		if e.kind == findBlockCode {
			g = e.codeLayout(f.codeBody(e.sourceLine), th, wrapCode)
			g.bounds = g.bounds.Intersect(viewRect)
			if g.lay == nil || g.bounds.H <= 0 {
				continue
			}
			blockMatches = g.visible(blockMatches)
		}
		for _, em := range blockMatches {
			var rects []ui.Rect
			switch e.kind {
			case findBlockTable:
				rects, _ = e.tableMatchRects(em, th, rtl)
			case findBlockCode:
				rects = clipSelection(e.selectionRects(g.lay, em), g.x, g.y, g.bounds)
			}
			col := otherCol
			current := em.ordinal == currentOrdinal
			if current {
				col = curCol
			}
			for _, r := range rects {
				// Code and tables paint after the glyphs. An opaque background
				// wash would erase them, so mark the perimeter instead.
				if col.A == 255 {
					ink := tok.Accent.Blue.Mark
					if current {
						ink = tok.Accent.Brand.Mark
					}
					p.Border(r, paintutil.PainterColor(p, nil, ink), 1, 2)
				} else {
					p.Fill(r, col, 2)
				}
			}
		}
	}
}

func (f *readerFind) repaintEntries(viewEl ui.Element) {
	for _, e := range f.entries {
		if e != nil && e.el.Valid() {
			e.el.Repaint()
		}
	}
	if viewEl.Valid() {
		viewEl.Repaint()
	}
}

func (find *mountedFind) buildBar(mountGen, session uint64, guards *readerActionGuards) ui.Element {
	query := find.st.findQuerySignal()
	barAlive := true
	var field *ui.TextInputElement

	ui.OnCleanup(func() {
		barAlive = false
		if field != nil && field.Valid() {
			field.SetTextSelection(0, 0)
		}
	})

	c := ui.Current()
	localQuery := ui.NewSignal(query.Peek())
	publish := func(next string) {
		if guards.isInactiveNow() {
			localQuery.Set(query.Peek())
			return
		}
		query.Set(next)
	}
	ui.Watch(localQuery.Get, func(next, _ string) {
		before := query.Peek()
		if !barAlive || !guards.isCurrentOwner() || next == before {
			return
		}
		// A native blur can commit a private draft while an ancestor is
		// disappearing. Wait for visibility only when focus was cleared.
		if field != nil && !ui.Untrack(field.Focused) && !ui.Untrack(c.Root().FocusWithin) && !c.FocusInOverlay() {
			doc := guards.actionStamp()
			overlay.AfterLayout(c, func() {
				if !barAlive || localQuery.Peek() != next || query.Peek() != before {
					return
				}
				if guards.actionStamp() != doc {
					localQuery.Set(before)
					return
				}
				publish(next)
			})
			return
		}
		publish(next)
	})
	ui.Watch(query.Get, func(next, _ string) {
		if barAlive && guards.isCurrentOwner() && localQuery.Peek() != next {
			localQuery.Set(next)
		}
	})

	var slotHijacked bool
	var gesture uint64
	allowAction := func() bool {
		return barAlive && !slotHijacked && guards.isCurrentOwner() && !guards.isInactiveNow()
	}

	slot := ui.Column().
		Key("md-find-bar-"+strconv.FormatUint(mountGen, 16)+"-"+strconv.FormatUint(session, 16)).
		Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, 0, 8, 0))
	mount.ObserveInput(slot, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			gesture++
			slotHijacked = ev.Button != 0
		case ui.InputPointerUp:
			if ev.Canceled {
				slotHijacked = false
			} else if ev.Button != 0 && slotHijacked {
				g := gesture
				c.Post(func() {
					if g == gesture {
						slotHijacked = false
					}
				})
			}
		case ui.InputKeyDown:
			slotHijacked = false
		}
	})
	slot.Children(func() {
		codechrome.SearchFindBar(codechrome.SearchFindBarOptions{
			Query: localQuery,
			CaptureStep: func() func() bool {
				doc, q := guards.actionStamp(), query.Peek()
				return func() bool { return doc == guards.actionStamp() && q == query.Peek() }
			},
			Count:     find.st.findCountSignal().Get,
			Active:    find.st.findCurrentSignal().Get,
			NoMatches: i18n.Live(c, "markdownFindNoMatches"),
			AutoFocus: true,
			OnNext: func() {
				if allowAction() {
					find.move(1)
				}
			},
			OnPrev: func() {
				if allowAction() {
					find.move(-1)
				}
			},
			OnEscape: func() {
				if allowAction() && find.active() {
					find.escape.Take()
					find.close(true)
				}
			},
			OnClose: func() {
				if allowAction() {
					find.close(true)
				}
			},
			OnFieldMount: func(f *ui.TextInputElement) {
				field = f
				find.field = f
			},
		})
	})
	return slot
}
