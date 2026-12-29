package composer

import (
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	inlinePillLineHeight   float32 = 1.5
	inlinePillUnpaddedPad  float32 = 1.0
	inlinePillBorderWidth  float32 = 1
	inlinePillTooltipGap   float32 = 4
	inlinePillOverscan             = 2 // paragraphs/lines above and below the viewport
	maxRetainedShapedParas         = 2 // active multi-line paragraphs retained across scroll bands
)

type inlinePillLayoutKey struct {
	projRevision uint64
	width        float32
	font         ui.Font
	direction    ui.Direction
}

type cachedParaBand struct {
	paraIndex int
	localMinY float32
	localMaxY float32
}

type pillLine struct {
	Start, End int
	Rect       ui.Rect
}

type shapedPillParagraph struct {
	paraIndex     int
	firstSpan     int
	endSpan       int
	selection     func(int, int) []ui.Rect
	lines         []pillLine
	spanRuneStart []int
	spanRuneEnd   []int
}

type inlinePillRect struct {
	paraIndex int
	spanIndex int
	rect      ui.Rect // relative to (originX, paraTop)
}

type renderedInlinePill struct {
	refIndex  int
	spanIndex int
	rect      ui.Rect // relative to editor element top-left
}

type inlinePillState struct {
	layoutKey               inlinePillLayoutKey
	cachedFirst, cachedLast int
	cachedBands             []cachedParaBand
	shapedParas             []shapedPillParagraph
	rects                   []inlinePillRect
	rendered                []renderedInlinePill
	hoveredRef              int
	hoveredSpan             int
	hoveredRect             ui.Rect
	hoverValid              bool
	suppressUntilMove       bool
	lastPointerX            float32
	lastPointerY            float32
}

func (s *inlinePillState) clearHover() bool {
	if !s.hoverValid {
		return false
	}
	s.hoverValid = false
	s.hoveredRef = -1
	s.hoveredSpan = -1
	s.hoveredRect = ui.Rect{}
	return true
}

func (s *inlinePillState) reset() {
	s.layoutKey = inlinePillLayoutKey{}
	s.cachedFirst, s.cachedLast = 0, -1
	s.cachedBands = nil
	s.shapedParas = nil
	s.rects = nil
	s.rendered = nil
	s.clearHover()
	s.suppressUntilMove = false
}

func (s *inlinePillState) suppressHover() bool {
	s.suppressUntilMove = true
	return s.clearHover()
}

func (s *inlinePillState) syncPointer(x, y float32, over, pressed bool) {
	if !over || pressed {
		s.suppressUntilMove = false
		s.clearHover()
		return
	}
	if math.Abs(float64(x-s.lastPointerX)) > 0.5 || math.Abs(float64(y-s.lastPointerY)) > 0.5 {
		s.suppressUntilMove = false
		s.lastPointerX = x
		s.lastPointerY = y
	}
	if s.suppressUntilMove {
		s.clearHover()
		return
	}

	hitRef := -1
	hitSpan := -1
	var hitRect ui.Rect
	for _, rp := range s.rendered {
		if rp.refIndex < 0 && rp.spanIndex < 0 {
			continue
		}
		if x >= rp.rect.X && x <= rp.rect.X+rp.rect.W && y >= rp.rect.Y && y <= rp.rect.Y+rp.rect.H {
			hitRef = rp.refIndex
			hitSpan = rp.spanIndex
			hitRect = rp.rect
			break
		}
	}
	if hitRef < 0 && hitSpan < 0 {
		s.clearHover()
		return
	}
	s.hoverValid = true
	s.hoveredRef = hitRef
	s.hoveredSpan = hitSpan
	s.hoveredRect = hitRect
}

func (s *inlinePillState) cachedBandsCover(visFirst, visLast int, visMinY, visMaxY float32, lines *ui.TextLines) bool {
	if visFirst < s.cachedFirst || visLast > s.cachedLast || len(s.cachedBands) == 0 {
		return false
	}
	for p := visFirst; p <= visLast; p++ {
		idx := p - s.cachedFirst
		if idx < 0 || idx >= len(s.cachedBands) || s.cachedBands[idx].paraIndex != p {
			return false
		}
		paraTop := lines.Top(p)
		reqMinY := visMinY - paraTop
		reqMaxY := visMaxY - paraTop
		band := s.cachedBands[idx]
		if reqMinY < band.localMinY || reqMaxY > band.localMaxY {
			return false
		}
	}
	return true
}

func (s *inlinePillState) findShapedParagraph(paraIdx int) *shapedPillParagraph {
	for i := range s.shapedParas {
		if s.shapedParas[i].paraIndex == paraIdx {
			return &s.shapedParas[i]
		}
	}
	return nil
}

func (s *inlinePillState) retainShapedParagraph(sp shapedPillParagraph) {
	for i := range s.shapedParas {
		if s.shapedParas[i].paraIndex == sp.paraIndex {
			s.shapedParas[i] = sp
			return
		}
	}
	if len(s.shapedParas) >= maxRetainedShapedParas {
		copy(s.shapedParas, s.shapedParas[1:])
		s.shapedParas[len(s.shapedParas)-1] = sp
		return
	}
	s.shapedParas = append(s.shapedParas, sp)
}

func (s *inlinePillState) pruneShapedParagraphs(first, last int) {
	n := 0
	for i := range s.shapedParas {
		if s.shapedParas[i].paraIndex >= first && s.shapedParas[i].paraIndex <= last {
			s.shapedParas[n] = s.shapedParas[i]
			n++
		}
	}
	clear(s.shapedParas[n:])
	s.shapedParas = s.shapedParas[:n]
}

func (s *inlinePillState) ensureLayout(
	visFirst, visLast int,
	visMinY, visMaxY float32,
	layoutKey inlinePillLayoutKey,
	text string,
	spans []composercore.ProjectedSpan,
	lines *ui.TextLines,
) []inlinePillRect {
	if text == "" || len(spans) == 0 || layoutKey.width <= 0 {
		s.layoutKey = inlinePillLayoutKey{}
		s.cachedFirst, s.cachedLast = 0, -1
		s.cachedBands = s.cachedBands[:0]
		s.shapedParas = nil
		s.rects = s.rects[:0]
		return nil
	}
	if s.layoutKey == layoutKey && s.cachedBandsCover(visFirst, visLast, visMinY, visMaxY, lines) {
		return s.rects
	}
	if s.layoutKey != layoutKey {
		s.layoutKey = layoutKey
		s.shapedParas = nil
	}
	first := max(0, visFirst-inlinePillOverscan)
	last := visLast + inlinePillOverscan
	s.pruneShapedParagraphs(first, last)
	s.cachedFirst = first
	s.cachedLast = last
	s.cachedBands = s.cachedBands[:0]
	s.rects = s.computeInlinePillRects(s.rects[:0], first, last, visMinY, visMaxY, text, spans, layoutKey.width, layoutKey.font, layoutKey.direction, lines)
	return s.rects
}

func paragraphSpanRange(spans []composercore.ProjectedSpan, spanCursor, paraByteStart, paraByteEnd int) (int, int) {
	for spanCursor < len(spans) && spans[spanCursor].PillDisplayByteEnd <= paraByteStart {
		spanCursor++
	}
	firstSpan := spanCursor
	for spanCursor < len(spans) && spans[spanCursor].PillDisplayByteStart < paraByteEnd {
		spanCursor++
	}
	return firstSpan, spanCursor
}

func (s *inlinePillState) computeInlinePillRects(
	dst []inlinePillRect,
	first, last int,
	visMinY, visMaxY float32,
	text string,
	spans []composercore.ProjectedSpan,
	cw float32,
	font ui.Font,
	dir ui.Direction,
	lines *ui.TextLines,
) []inlinePillRect {
	lineH := max(float32(1), font.Size*inlinePillLineHeight)
	overscanY := float32(inlinePillOverscan) * lineH
	blockH := overscanY

	paraIdx := 0
	paraByteStart := 0
	spanCursor := 0

	for paraByteStart <= len(text) && paraIdx <= last {
		relNL := strings.IndexByte(text[paraByteStart:], '\n')
		paraByteEnd := len(text)
		if relNL >= 0 {
			paraByteEnd = paraByteStart + relNL
		}

		var firstSpan int
		firstSpan, spanCursor = paragraphSpanRange(spans, spanCursor, paraByteStart, paraByteEnd)

		if paraIdx >= first {
			paraTop := lines.Top(paraIdx)
			reqMinY := visMinY - paraTop
			reqMaxY := visMaxY - paraTop
			minBlock := int(math.Floor(float64((reqMinY - overscanY) / blockH)))
			maxBlock := max(minBlock+1, int(math.Ceil(float64((reqMaxY+overscanY)/blockH))))
			bandMinY := float32(minBlock) * blockH
			bandMaxY := float32(maxBlock) * blockH

			coveredFromTop, coveredToBottom := true, true
			if firstSpan < spanCursor && paraByteEnd > paraByteStart {
				sp := s.findShapedParagraph(paraIdx)
				if sp == nil || sp.firstSpan != firstSpan || sp.endSpan != spanCursor {
					built, ok := buildShapedPillParagraph(paraIdx, text[paraByteStart:paraByteEnd], paraByteStart, spans, firstSpan, spanCursor, cw, font, dir)
					if ok {
						if len(built.lines) > 1 {
							s.retainShapedParagraph(built)
							sp = s.findShapedParagraph(paraIdx)
						} else {
							sp = &built
						}
					} else {
						sp = nil
					}
				}
				if sp != nil {
					dst, coveredFromTop, coveredToBottom = extractParagraphPillRects(dst, sp, spans, cw, font, bandMinY, bandMaxY)
				}
			}
			storedMinY := bandMinY
			if coveredFromTop {
				storedMinY = -math.MaxFloat32
			}
			storedMaxY := bandMaxY
			if coveredToBottom {
				storedMaxY = math.MaxFloat32
			}
			s.cachedBands = append(s.cachedBands, cachedParaBand{
				paraIndex: paraIdx,
				localMinY: storedMinY,
				localMaxY: storedMaxY,
			})
		}

		if relNL < 0 {
			break
		}
		paraByteStart = paraByteEnd + 1
		paraIdx++
	}
	return dst
}

func buildShapedPillParagraph(
	paraIdx int,
	paraText string,
	paraByteStart int,
	allSpans []composercore.ProjectedSpan,
	firstSpan, endSpan int,
	cw float32,
	font ui.Font,
	dir ui.Direction,
) (shapedPillParagraph, bool) {
	layout := shapeEditorParagraph(paraText, paraByteStart, allSpans[firstSpan:endSpan], cw, font, dir)
	if layout == nil {
		return shapedPillParagraph{}, false
	}
	shapedLines := make([]pillLine, len(layout.Lines))
	for i, line := range layout.Lines {
		shapedLines[i] = pillLine{line.Start, line.End, ui.Rect{Y: line.Y, H: line.Height}}
	}

	nSpans := endSpan - firstSpan
	uStarts := make([]int, nSpans)
	uEnds := make([]int, nSpans)
	runeByte := 0
	runePos := 0
	advanceRunes := func(targetByte int) int {
		for runeByte < targetByte && runeByte < len(paraText) {
			_, size := utf8.DecodeRuneInString(paraText[runeByte:])
			runePos++
			runeByte += size
		}
		return runePos
	}
	for i := range nSpans {
		sp := allSpans[firstSpan+i]
		localStart := max(0, sp.PillDisplayByteStart-paraByteStart)
		localEnd := min(len(paraText), sp.PillDisplayByteEnd-paraByteStart)
		if localStart >= localEnd {
			uStarts[i], uEnds[i] = runePos, runePos
			continue
		}
		uStarts[i] = advanceRunes(localStart)
		uEnds[i] = advanceRunes(localEnd)
	}
	return shapedPillParagraph{
		paraIndex: paraIdx,
		firstSpan: firstSpan,
		endSpan:   endSpan,
		selection: func(a, b int) []ui.Rect {
			rects := layout.Selection(a, b)
			out := make([]ui.Rect, len(rects))
			for i, r := range rects {
				out[i] = ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
			}
			return out
		},
		lines:         shapedLines,
		spanRuneStart: uStarts,
		spanRuneEnd:   uEnds,
	}, true
}

func extractParagraphPillRects(
	dst []inlinePillRect,
	sp *shapedPillParagraph,
	allSpans []composercore.ProjectedSpan,
	cw float32,
	font ui.Font,
	localMinY, localMaxY float32,
) ([]inlinePillRect, bool, bool) {
	lines := sp.lines
	if len(lines) == 0 {
		return dst, true, true
	}
	firstLine := sort.Search(len(lines), func(i int) bool {
		return lines[i].Rect.Y+lines[i].Rect.H >= localMinY
	})
	if firstLine >= len(lines) || lines[firstLine].Rect.Y > localMaxY {
		return dst, firstLine == 0 && localMinY <= 0, firstLine >= len(lines)
	}
	visRuneStart := lines[firstLine].Start
	visRuneEnd := lines[firstLine].End
	lastLine := firstLine
	for i := firstLine + 1; i < len(lines); i++ {
		if lines[i].Rect.Y > localMaxY {
			break
		}
		lastLine = i
		visRuneStart = min(visRuneStart, lines[i].Start)
		visRuneEnd = max(visRuneEnd, lines[i].End)
	}
	coveredFromTop := firstLine == 0
	coveredToBottom := lastLine == len(lines)-1

	nSpans := sp.endSpan - sp.firstSpan
	startIdx := sort.Search(nSpans, func(i int) bool {
		return sp.spanRuneEnd[i] > visRuneStart
	})
	for i := startIdx; i < nSpans; i++ {
		uStart := sp.spanRuneStart[i]
		if uStart >= visRuneEnd {
			break
		}
		uEnd := sp.spanRuneEnd[i]
		if uEnd <= uStart || uEnd <= visRuneStart {
			continue
		}
		si := sp.firstSpan + i
		span := allSpans[si]
		selRects := sp.selection(uStart, uEnd)
		if len(selRects) == 0 {
			continue
		}

		// Padded pills already include universal NBSP inner horizontal padding on
		// both sides, so their box aligns cleanly on exact SelectionRect edges
		// without bleeding into adjacent gaps. Unpadded live-typing spans keep a
		// tight 1-DIP outline.
		padX := float32(0)
		if !span.Padded {
			padX = inlinePillUnpaddedPad
		}

		for _, sr := range selRects {
			if sr.W <= 0 || sr.H <= 0 {
				continue
			}
			x0 := max(0, sr.X-padX)
			x1 := min(cw, sr.X+sr.W+padX)
			pillH := min(max(sr.H-3, font.Size*1.32), sr.H)
			pillY := sr.Y + (sr.H-pillH)/2
			dst = append(dst, inlinePillRect{
				paraIndex: sp.paraIndex,
				spanIndex: si,
				rect: ui.Rect{
					X: x0,
					Y: pillY,
					W: max(0, x1-x0),
					H: pillH,
				},
			})
		}
	}
	return dst, coveredFromTop, coveredToBottom
}

func inlinePillColors(tone theme.Tone, dangerFill, dangerBorder, disabledFill, disabledBorder style.Color, black, armed, hovered, disabled bool) (fill, border style.Color) {
	if disabled {
		if black {
			return style.Transparent, disabledBorder
		}
		return disabledFill, disabledBorder
	}
	if armed {
		if black {
			return style.Transparent, dangerBorder
		}
		return dangerFill, dangerBorder
	}
	if black {
		edge := tone.Border
		if hovered && tone.Mark.A > 0 {
			edge = tone.Mark
		}
		return style.Transparent, edge
	}
	bg := tone.Surface
	edge := tone.Border
	if hovered {
		if tone.SurfaceHover.A > 0 {
			bg = tone.SurfaceHover
		}
		if tone.Mark.A > 0 {
			edge = tone.Mark
		}
	}
	return bg, edge
}

func caretParagraphIndex(text string, caretRune int) int {
	if caretRune <= 0 || text == "" {
		return 0
	}
	para := 0
	seen := 0
	for _, r := range text {
		if seen >= caretRune {
			break
		}
		if r == '\n' {
			para++
		}
		seen++
	}
	return para
}

func (b *composerBinding) pills(wrap ui.Element, editor *ui.TextAreaElement, lines ui.Reader[ui.TextLines]) func() {
	state := b.state
	c := ui.Current()
	hover := ui.NewSignal(0)
	clear := func() {
		if state.ed.inlinePills.clearHover() {
			hover.Set(hover.Peek() + 1)
		}
	}
	editor.OnHover(func(in bool) {
		if !in {
			clear()
		}
	})
	editor.OnPointerMove(func(x, y float32) {
		ip := &state.ed.inlinePills
		prev := ip.hoveredRect
		ip.syncPointer(x, y, true, false)
		if prev != ip.hoveredRect {
			hover.Set(hover.Peek() + 1)
		}
	})
	readers.WatchAny(func() any { return lines.Get() }, func(next, prev any) {
		v := next.(ui.TextLines)
		state.ed.editorLines = v
		if p, ok := prev.(ui.TextLines); ok && v.ScrollY != p.ScrollY {
			clear()
		}
		if len(state.ed.pillProj.Spans) > 0 {
			wrap.Repaint()
		}
	})
	type pillLayoutWatch struct {
		wBits uint32
		hBits uint32
		stamp uint64
	}
	readers.WatchChange(func() any {
		sz := editor.Size().Get()
		return pillLayoutWatch{
			wBits: composerface.NormFloat32(sz.Width),
			hBits: composerface.NormFloat32(sz.Height),
			stamp: paintutil.TokenStamp(b.frame.Get().tok),
		}
	}, func() { clear(); wrap.Repaint() })
	ui.Effect(func() {
		b.frame.Get()
		hover.Get()
		wrap.Repaint()
	})
	wrap.Draw(func(p *ui.Painter, r ui.Rect) {
		if !editor.Valid() || !wrap.Valid() {
			return
		}
		area, parent := editor.LayoutBounds(), wrap.LayoutBounds()
		r.X += area.X - parent.X
		r.Y += area.Y - parent.Y
		r.W = area.W
		r.H = area.H
		f := b.frame.Peek()
		proj, trailClearance, composing, caretDisplayRune := state.ed.pillProj, f.clearance, editor.Composing(), state.ed.lastDispCaret
		armedRefIdx, armedSpanIdx, o, tok, palette, completionOpen := f.armed, f.armedSpan, f.o, *f.tok, f.palette, f.session.open
		spans := proj.Spans
		if len(spans) == 0 {
			state.ed.inlinePills.reset()
			return
		}

		textSnapshot := proj.Display
		font := ui.Font{
			Family: tok.Typography.UIFont,
			Size:   tok.Typography.Body,

			Lang: c.Locale(),
		}
		dir := b.gate.Dir.Peek()
		projRev := state.ed.pillProjRevision
		disabled := o.disabled
		hoveredRef := -1
		hoveredSpan := -1
		if state.ed.inlinePills.hoverValid {
			hoveredRef = state.ed.inlinePills.hoveredRef
			hoveredSpan = state.ed.inlinePills.hoveredSpan
		}
		composePara := -1
		if composing {
			composePara = caretParagraphIndex(textSnapshot, caretDisplayRune)
		}

		black, radius := tok.Traits.FlatRestingSurfaces, tok.Radius.Small
		dangerFill, dangerBorder := tok.Status.Danger.Surface, tok.Status.Danger.Border
		disabledFill, disabledBorder := tok.Disabled.Surface, tok.Disabled.Border
		layout := lines.Peek()
		cw := r.W - trailClearance
		// The native editor reserves one DIP at the wrap boundary for the caret.
		if cw > 1 {
			cw--
		}
		if cw <= 0 || r.H <= 0 {
			state.ed.inlinePills.rendered = state.ed.inlinePills.rendered[:0]

			return
		}
		originX := float32(0)
		if dir == ui.RightToLeft {
			originX = trailClearance
		}
		scrollY := layout.ScrollY
		visMinY := max(float32(0), scrollY)
		visMaxY := max(visMinY, scrollY+r.H)
		first, last := layout.At(visMinY), layout.At(visMaxY)
		layoutKey := inlinePillLayoutKey{
			projRevision: projRev,
			width:        cw,
			font:         font,
			direction:    dir,
		}
		cached := state.ed.inlinePills.ensureLayout(first, last, visMinY, visMaxY, layoutKey, textSnapshot, spans, &layout)
		rendered := state.ed.inlinePills.rendered[:0]

		p.Clip(r, 0, func() {
			for _, item := range cached {
				if item.spanIndex < 0 || item.spanIndex >= len(spans) {
					continue
				}
				sp := spans[item.spanIndex]
				if composePara >= 0 && item.paraIndex == composePara && sp.PillDisplayRuneEnd > caretDisplayRune {
					continue
				}
				paraTop := layout.Top(item.paraIndex)
				local := ui.Rect{
					X: originX + item.rect.X,
					Y: paraTop - scrollY + item.rect.Y,
					W: item.rect.W,
					H: item.rect.H,
				}
				if local.Y+local.H < 0 || local.Y > r.H || local.W <= 0 || local.H <= 0 {
					continue
				}
				hoverSpanIdx := -1
				if sp.Kind == composercore.TriggerVerbatim {
					hoverSpanIdx = item.spanIndex
				}
				rendered = append(rendered, renderedInlinePill{
					refIndex:  sp.RefIndex,
					spanIndex: hoverSpanIdx,
					rect:      local,
				})
				tone := referenceTone(sp.Kind, sp.Category, palette)
				armed := (sp.RefIndex >= 0 && sp.RefIndex == armedRefIdx) ||
					(sp.Kind == composercore.TriggerVerbatim && item.spanIndex == armedSpanIdx)
				hovered := !disabled && !completionOpen &&
					((sp.RefIndex >= 0 && sp.RefIndex == hoveredRef) ||
						(sp.Kind == composercore.TriggerVerbatim && item.spanIndex == hoveredSpan))
				fill, border := inlinePillColors(tone, dangerFill, dangerBorder, disabledFill, disabledBorder, black, armed, hovered, disabled)
				drawRect := ui.Rect{
					X: r.X + local.X,
					Y: r.Y + local.Y,
					W: local.W,
					H: local.H,
				}
				if fill.A > 0 {
					p.Fill(drawRect, fill, radius)
				}
				if border.A > 0 {
					p.Border(drawRect, border, inlinePillBorderWidth, radius)
				}
			}
		})
		state.ed.inlinePills.rendered = rendered

	})
	type inlineRefTooltipSnap struct {
		tip      string
		anchor   ui.Rect
		tokStamp uint64
	}
	inlineTooltipMemo := readers.MemoFunc(func() inlineRefTooltipSnap {
		f := b.frame.Get()
		hover.Get()
		if !state.ed.inlinePills.hoverValid || editor.Composing() || f.session.open || f.o.disabled || state.tray.draftBox.previewVisible {
			return inlineRefTooltipSnap{}
		}
		idx := state.ed.inlinePills.hoveredRef
		spanIdx := state.ed.inlinePills.hoveredSpan
		var tip string
		if idx >= 0 && idx < len(state.ed.refs) {
			tip = state.inlinePillTooltipText(state.ed.refs[idx])
		} else if spanIdx >= 0 && spanIdx < len(state.ed.pillProj.Spans) &&
			state.ed.pillProj.Spans[spanIdx].Kind == composercore.TriggerVerbatim {
			tip = i18n.TextFor(i18n.ResolveLocaleIn(c), "composerKeepVerbatimDesc", nil)
		} else {
			state.ed.inlinePills.clearHover()
			return inlineRefTooltipSnap{}
		}
		if tip == "" {
			return inlineRefTooltipSnap{}
		}
		return inlineRefTooltipSnap{
			tip:      tip,
			anchor:   state.ed.inlinePills.hoveredRect,
			tokStamp: visualTokenStamp(f.tok),
		}
	}, func(a, b inlineRefTooltipSnap) bool { return a == b })
	ui.Dynamic(func() {
		tip := inlineTooltipMemo.Get().tip
		if tip == "" {
			return
		}
		readers.Untrack(func() {
			f := b.frame.Peek()
			renderInlineRefHoverTooltip(editor.Element, wrap, state, f.o, *f.tok, editor.Composing(), f.session.open, tip)
		})
	})
	return func() {
		if state.ed.inlinePills.suppressHover() {
			hover.Set(hover.Peek() + 1)
		}
	}
}

func (s *State) inlinePillTooltipText(ref composercore.TrackedRef) string {
	if ref.Trigger == composercore.TriggerAttachment {
		if anchorFromRef(ref).Category == "paste" {
			for _, sn := range s.att.pastedSnippets {
				if sn.ID == ref.ID {
					return attachmentTip(ref.Token, sn.Preview)
				}
			}
		} else {
			var tip string
			s.draftFiles().ForEach(func(item dropzone.ItemSummary) bool {
				if item.ID != ref.ID {
					return true
				}
				tip = fileTip(ref.Token, item)
				return false
			})
			if tip != "" {
				return tip
			}
		}
	}
	tip := formatReferenceTooltip(ref)
	if tip == "" || tip == ref.Token {
		return ""
	}
	if ref.Trigger == composercore.TriggerMention && tip == strings.TrimPrefix(ref.Token, "@") {
		return ""
	}
	return tip
}

func renderInlineRefHoverTooltip(

	editor ui.Element,
	editorWrap ui.Element,
	state *State,
	o resolvedOptions,
	tok theme.Tokens,
	composing bool,
	completionOpen bool,
	tip string,
) {
	if !state.ed.inlinePills.hoverValid || composing || completionOpen || o.disabled || state.tray.draftBox.previewVisible || tip == "" {
		return
	}

	wrapBounds := editorWrap.Bounds()
	edBounds := editor.Bounds()
	offX := edBounds.X - wrapBounds.X
	offY := edBounds.Y - wrapBounds.Y
	if edBounds.W <= 0 {
		offX, offY = 0, 3
	}
	anchor := state.ed.inlinePills.hoveredRect
	maxTipW := float32(340)
	if wrapBounds.W > 0 {
		maxTipW = min(maxTipW, max(float32(120), wrapBounds.W-12))
	}

	const estTipH float32 = 24
	left := max(0, offX+anchor.X)
	if wrapBounds.W > 0 && left+maxTipW > wrapBounds.W {
		left = max(0, wrapBounds.W-maxTipW)
	}
	top := offY + anchor.Y - estTipH - inlinePillTooltipGap
	if wrapBounds.Y+top < 4 {
		top = offY + anchor.Y + anchor.H + inlinePillTooltipGap
	}

	bg := tok.RestingSurface(tok.Surface.Raised)
	border := tok.Border.Control
	if tok.Traits.StrokeElevation {
		border = tok.Border.Strong
	}

	bubble := ui.Row().
		Key("inline-ref-tooltip").
		Style(style.Position(style.Absolute), style.Left(left), style.Top(top), style.ZIndex(4), style.MaxWidth(maxTipW),
			style.Padding(3, 8), style.Radius(tok.Radius.Control), style.Background(bg), style.BorderWidth(1),
			style.BorderColor(border)).
		IgnoreInput(true).Role(ui.RoleTooltip).Label(tip)
	bubble.Style(tok.Shadow.Floating.Attr())
	bubble.Children(func() {
		ui.Text(tip).Style(style.FontSize(tok.Typography.Micro), style.FontWeight(500), style.TextColor(tok.Text.Primary), style.SingleLine(true), style.Ellipsis("…")).AccessHidden(true)
	})
}

func shapeEditorParagraph(paraText string, paraByteStart int, spans []composercore.ProjectedSpan, cw float32, font ui.Font, dir ui.Direction) *ui.TextLayout {
	richSpans := make([]ui.Span, 0, len(spans)*2+1)
	cursor := 0
	for _, sp := range spans {
		localStart := max(0, sp.TokenDisplayByteStart-paraByteStart)
		localEnd := min(len(paraText), sp.TokenDisplayByteEnd-paraByteStart)
		if localStart >= localEnd {
			continue
		}
		if localStart > cursor {
			richSpans = append(richSpans, ui.Span{Text: paraText[cursor:localStart]})
		}
		weight := semanticSpanWeight(sp.Kind)
		richSpans = append(richSpans, ui.Span{
			Text:  paraText[localStart:localEnd],
			Style: style.FontWeight(style.Weight(weight)),
		})
		cursor = localEnd
	}
	if cursor < len(paraText) {
		richSpans = append(richSpans, ui.Span{Text: paraText[cursor:]})
	}
	if len(richSpans) == 0 {
		return nil
	}

	return ui.ShapeRichTextWith(richSpans, style.Of(style.Font(font.Family), style.FontSize(font.Size), style.LineHeight(inlinePillLineHeight)), ui.TextShape{
		Width: cw,
		RTL:   dir == ui.RightToLeft,
	})
}
