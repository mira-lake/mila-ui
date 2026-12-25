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
		baseStyle = s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH), s.FontWeight(hWeight))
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
		if e.kind == findBlockCode {
			baseStyle = s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH), s.TabSize(4))
		} else {
			baseStyle = s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH))
		}
	default:
		baseStyle = s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH))
	}

	shapeW := width
	if e.kind == findBlockCode && !wrapCode {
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
		e.cachedWrapCode == wrapCode {
		return e.cachedLayout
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
	matches []findEntryMatch,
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
		if em.match.runeEnd <= em.match.runeStart {
			continue
		}
		col := otherCol
		if em.ordinal == currentOrdinal {
			col = curCol
		}
		for _, rr := range lay.Selection(em.match.runeStart, em.match.runeEnd) {
			if rr.W <= 0 || rr.H <= 0 {
				continue
			}
			p.Fill(ui.Rect{X: rect.X + rr.X, Y: originY + rr.Y, W: rr.W, H: rr.H}, col, 2)
		}
	}
}

func clipRect(r, bounds ui.Rect) ui.Rect {
	x0 := max(r.X, bounds.X)
	y0 := max(r.Y, bounds.Y)
	x1 := min(r.X+r.W, bounds.X+bounds.W)
	y1 := min(r.Y+r.H, bounds.Y+bounds.H)
	if x1 <= x0 || y1 <= y0 {
		return ui.Rect{}
	}
	return ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

func (f *readerFind) codeMatchRects(e *findBlockEntry, m findMatch, th *nativemd.Theme, wrapCode bool) ([]ui.Rect, ui.Rect, bool) {
	baseFS := thFontSize(th)
	if bodyEl, ok := f.codeBodies[e.sourceLine]; ok && bodyEl.Valid() {
		br := bodyEl.Bounds()
		if isFiniteRect(br) && br.W > 0 && br.H > 0 {
			pad := thCodeBlockPad(th)
			padTop := baseFS * 0.25
			contentW := max(float32(1), br.W-2*pad)
			lay := e.ensureLayout(contentW, th, false, wrapCode)
			if lay != nil && m.runeEnd > m.runeStart {
				raw := lay.Selection(m.runeStart, m.runeEnd)
				if len(raw) > 0 {
					out := make([]ui.Rect, 0, len(raw))
					for _, rr := range raw {
						if rr.W <= 0 || rr.H <= 0 {
							continue
						}
						cr := clipRect(ui.Rect{
							X: br.X + pad + rr.X,
							Y: br.Y + padTop + rr.Y,
							W: rr.W,
							H: rr.H,
						}, br)
						if cr.W > 0 && cr.H > 0 {
							out = append(out, cr)
						}
					}
					if len(out) > 0 {
						return out, br, true
					}
				}
			}
			// Fallback to O(log L) line offset inside the code body.
			totalLines := max(1, len(e.lineStarts))
			lineIdx := lineIndexForByte(e.lineStarts, min(m.byteStart, len(e.plain)))
			lineH := br.H / float32(totalLines)
			band := ui.Rect{X: br.X + 4, Y: br.Y + float32(lineIdx)*lineH + 1, W: max(0, br.W-8), H: max(2, lineH-2)}
			return []ui.Rect{band}, br, band.W > 0 && band.H > 0
		}
	}
	if !e.el.Valid() {
		return nil, ui.Rect{}, false
	}
	r := e.el.Bounds()
	if !isFiniteRect(r) || r.W <= 0 || r.H <= 0 {
		return nil, ui.Rect{}, false
	}
	lay := e.ensureLayout(r.W, th, false, wrapCode)
	if lay != nil && m.runeEnd > m.runeStart {
		raw := lay.Selection(m.runeStart, m.runeEnd)
		if len(raw) > 0 {
			originY := e.contentOriginY(r, lay.Height, th)
			out := make([]ui.Rect, 0, len(raw))
			for _, rr := range raw {
				cr := clipRect(ui.Rect{X: r.X + rr.X, Y: originY + rr.Y, W: rr.W, H: rr.H}, r)
				if cr.W > 0 && cr.H > 0 {
					out = append(out, cr)
				}
			}
			if len(out) > 0 {
				return out, r, true
			}
		}
	}
	totalLines := max(1, len(e.lineStarts))
	lineIdx := lineIndexForByte(e.lineStarts, min(m.byteStart, len(e.plain)))
	lineH := r.H / float32(totalLines)
	band := ui.Rect{X: r.X + 4, Y: r.Y + float32(lineIdx)*lineH + 1, W: max(0, r.W-8), H: max(2, lineH-2)}
	return []ui.Rect{band}, r, band.W > 0 && band.H > 0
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
				raw := cg.Selection(m.runeStart, m.runeEnd)
				if len(raw) > 0 {
					out := make([]ui.Rect, 0, len(raw))
					for _, rr := range raw {
						cr := clipRect(ui.Rect{
							X: cellX + geo.padX + rr.X,
							Y: cellY + geo.padY + rr.Y,
							W: rr.W,
							H: rr.H,
						}, r)
						if cr.W > 0 && cr.H > 0 {
							out = append(out, cr)
						}
					}
					if len(out) > 0 {
						return out, true
					}
				}
			}
			band := clipRect(ui.Rect{
				X: cellX + 2,
				Y: cellY + 1,
				W: max(0, geo.colW[cell.col]-4),
				H: max(2, geo.rowH[cell.row]-2),
			}, r)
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
		if rects, _, rok := f.codeMatchRects(e, m, th, wrapCode); rok && len(rects) > 0 {
			return rects[0].Y - viewTopY, rects[0].H, true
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

func appendLiteralMatches(dst []findMatch, text, query string, entryIdx, cellIdx int) []findMatch {
	if text == "" || query == "" {
		return dst
	}
	qRunes := utf8.RuneCountInString(query)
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
			byteEnd:   matchEnd,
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
	var matches []findMatch
	for idx, e := range entries {
		if e.kind == findBlockTable {
			for ci := range e.tableCells {
				matches = appendLiteralMatches(matches, e.tableCells[ci].plain, query, idx, ci)
			}
			continue
		}
		matches = appendLiteralMatches(matches, e.plain, query, idx, -1)
	}
	return matches
}

func (f *readerFind) paintOverlayBlocks(
	p *ui.Painter,
	viewRect ui.Rect,
	currentOrdinal int,
	colors findColorPair,
	th *nativemd.Theme,
	rtl, wrapCode bool,
) {
	if len(f.overlayEntries) == 0 || !isFiniteRect(viewRect) {
		return
	}
	otherCol := paintutil.PainterColor(p, nil, colors.match)
	curCol := paintutil.PainterColor(p, nil, colors.current)
	for _, e := range f.overlayEntries {
		if e == nil || !e.el.Valid() {
			continue
		}
		blockMatches := f.matchesByEntry[e.id]
		if len(blockMatches) == 0 {
			continue
		}
		if e.kind == findBlockTable {
			for _, em := range blockMatches {
				col := otherCol
				if em.ordinal == currentOrdinal {
					col = curCol
				}
				rects, ok := e.tableMatchRects(em.match, th, rtl)
				if !ok {
					continue
				}
				for _, rr := range rects {
					p.Fill(rr, col, 2)
				}
			}
		} else if e.kind == findBlockCode {
			for _, em := range blockMatches {
				col := otherCol
				if em.ordinal == currentOrdinal {
					col = curCol
				}
				rects, _, ok := f.codeMatchRects(e, em.match, th, wrapCode)
				if !ok {
					continue
				}
				for _, rr := range rects {
					p.Fill(rr, col, 2)
				}
			}
		}
	}
}

func (f *readerFind) repaintEntries(viewEl ui.Element) {
	for _, e := range f.entries {
		if e != nil && e.overlayEl.Valid() {
			e.overlayEl.Repaint()
		}
	}
	if viewEl.Valid() {
		viewEl.Repaint()
	}
}

type findBarDeps struct {
	st             *State
	mountGen       uint64
	sessionGen     uint64
	querySig       *ui.Signal[string]
	countSig       *ui.Signal[int]
	currentSig     *ui.Signal[int]
	isDisabledNow  func() bool
	isCurrentOwner func() bool
	onMove         func(delta int)
	onClose        func(restoreFocus bool)
	onFieldMount   func(field *ui.TextInputElement)
}

func buildReaderFindBar(d findBarDeps) {
	barAlive := true
	var field *ui.TextInputElement

	ui.OnCleanup(func() {
		barAlive = false
		if field != nil && field.Valid() {
			field.SetTextSelection(0, 0)
		}
	})

	localQuery := ui.NewSignal(d.querySig.Peek())
	ui.Watch(localQuery.Get, func(next, _ string) {
		if !barAlive {
			return
		}
		if d.isCurrentOwner != nil && !d.isCurrentOwner() {
			if field != nil && field.Valid() {
				field.SetTextSelection(0, 0)
			}
			return
		}
		if d.querySig.Peek() != next {
			d.querySig.Set(next)
		}
	})
	ui.Watch(d.querySig.Get, func(next, _ string) {
		if !barAlive {
			return
		}
		if d.isCurrentOwner != nil && !d.isCurrentOwner() {
			return
		}
		if localQuery.Peek() != next {
			localQuery.Set(next)
		}
	})

	c := ui.Current()
	var slotHijacked bool
	allowAction := func() bool {
		if !barAlive || slotHijacked {
			return false
		}
		if d.isCurrentOwner != nil && !d.isCurrentOwner() {
			return false
		}
		return d.isDisabledNow == nil || !d.isDisabledNow()
	}

	slot := ui.Column().
		Key("md-find-bar-"+strconv.FormatUint(d.mountGen, 16)+"-"+strconv.FormatUint(d.sessionGen, 16)).
		Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, 0, 8, 0))
	mount.ObserveInput(slot, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			slotHijacked = ev.Button != 0
		case ui.InputPointerUp:
			if ev.Canceled {
				slotHijacked = false
			} else if ev.Button != 0 && slotHijacked {
				c.Post(func() { slotHijacked = false })
			}
		case ui.InputKeyDown:
			slotHijacked = false
		}
	})
	slot.Children(func() {
		codechrome.SearchFindBar(codechrome.SearchFindBarOptions{
			Query:     localQuery,
			Count:     d.countSig.Get,
			Active:    d.currentSig.Get,
			NoMatches: i18n.Live(c, "markdownFindNoMatches"),
			AutoFocus: true,
			OnNext: func() {
				if allowAction() {
					d.onMove(1)
				}
			},
			OnPrev: func() {
				if allowAction() {
					d.onMove(-1)
				}
			},
			OnClose: func() {
				if allowAction() {
					d.onClose(true)
				}
			},
			OnFieldMount: func(f *ui.TextInputElement) {
				field = f
				if d.onFieldMount != nil {
					d.onFieldMount(f)
				}
			},
		})
	})
}
