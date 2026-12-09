package composer

import (
	"math"
	"sort"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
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

type shapedPillParagraph struct {
	paraIndex    int
	firstSpan    int
	endSpan      int
	layout       *ui.TextLayout
	lines        []ui.TextLine
	spanU16Start []int
	spanU16End   []int
}

type inlinePillRect struct {
	paraIndex int
	spanIndex int
	rect      ui.Rect // relative to (originX, paraTop)
}

type renderedInlinePill struct {
	refIndex int
	rect     ui.Rect // relative to editor element top-left
}

type inlinePillState struct {
	layoutKey               inlinePillLayoutKey
	cachedFirst, cachedLast int
	cachedBands             []cachedParaBand
	shapedParas             []shapedPillParagraph
	rects                   []inlinePillRect
	rendered                []renderedInlinePill
	renderedLayout          inlinePillLayoutKey
	renderedScrollY         float32
	renderedViewH           float32
	hoveredRef              int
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
	s.renderedLayout = inlinePillLayoutKey{}
	s.renderedScrollY = 0
	s.renderedViewH = 0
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
	s.updateHover(x, y)
}

func (s *inlinePillState) updateHover(x, y float32) bool {
	hitIdx := -1
	var hitRect ui.Rect
	for _, rp := range s.rendered {
		if rp.refIndex < 0 {
			continue
		}
		if x >= rp.rect.X && x <= rp.rect.X+rp.rect.W && y >= rp.rect.Y && y <= rp.rect.Y+rp.rect.H {
			hitIdx = rp.refIndex
			hitRect = rp.rect
			break
		}
	}
	if hitIdx < 0 {
		return s.clearHover()
	}
	changed := !s.hoverValid || s.hoveredRef != hitIdx ||
		math.Abs(float64(s.hoveredRect.X-hitRect.X)) > 0.5 ||
		math.Abs(float64(s.hoveredRect.Y-hitRect.Y)) > 0.5
	s.hoverValid = true
	s.hoveredRef = hitIdx
	s.hoveredRect = hitRect
	return changed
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

		for spanCursor < len(spans) && spans[spanCursor].PillDisplayByteEnd <= paraByteStart {
			spanCursor++
		}
		firstSpan := spanCursor
		for spanCursor < len(spans) && spans[spanCursor].PillDisplayByteStart < paraByteEnd {
			spanCursor++
		}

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
	richSpans := make([]ui.Span, 0, (endSpan-firstSpan)*2+1)
	cursor := 0
	for si := firstSpan; si < endSpan; si++ {
		sp := allSpans[si]
		localStart := max(0, sp.TokenDisplayByteStart-paraByteStart)
		localEnd := min(len(paraText), sp.TokenDisplayByteEnd-paraByteStart)
		if localStart >= localEnd {
			continue
		}
		if localStart > cursor {
			richSpans = append(richSpans, ui.Span{Text: paraText[cursor:localStart]})
		}
		weight := 500
		if sp.Kind == composercore.TriggerCommand {
			weight = 600
		}
		richSpans = append(richSpans, ui.Span{
			Text:   paraText[localStart:localEnd],
			Weight: weight,
		})
		cursor = localEnd
	}
	if cursor < len(paraText) {
		richSpans = append(richSpans, ui.Span{Text: paraText[cursor:]})
	}
	if len(richSpans) == 0 {
		return shapedPillParagraph{}, false
	}

	layout := ui.ShapeRichTextWith(richSpans, font, ui.TextShape{
		Width:     cw,
		Direction: dir,
	})
	shapedLines := layout.Lines()

	nSpans := endSpan - firstSpan
	uStarts := make([]int, nSpans)
	uEnds := make([]int, nSpans)
	u16Byte := 0
	u16Pos := 0
	advanceUTF16 := func(targetByte int) int {
		for u16Byte < targetByte && u16Byte < len(paraText) {
			r, size := utf8.DecodeRuneInString(paraText[u16Byte:])
			u16Pos += utf16.RuneLen(r)
			u16Byte += size
		}
		return u16Pos
	}
	for i := range nSpans {
		sp := allSpans[firstSpan+i]
		localStart := max(0, sp.PillDisplayByteStart-paraByteStart)
		localEnd := min(len(paraText), sp.PillDisplayByteEnd-paraByteStart)
		if localStart >= localEnd {
			uStarts[i], uEnds[i] = u16Pos, u16Pos
			continue
		}
		uStarts[i] = advanceUTF16(localStart)
		uEnds[i] = advanceUTF16(localEnd)
	}
	return shapedPillParagraph{
		paraIndex:    paraIdx,
		firstSpan:    firstSpan,
		endSpan:      endSpan,
		layout:       layout,
		lines:        shapedLines,
		spanU16Start: uStarts,
		spanU16End:   uEnds,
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
	visU16Start := lines[firstLine].Start
	visU16End := lines[firstLine].End
	lastLine := firstLine
	for i := firstLine + 1; i < len(lines); i++ {
		if lines[i].Rect.Y > localMaxY {
			break
		}
		lastLine = i
		visU16Start = min(visU16Start, lines[i].Start)
		visU16End = max(visU16End, lines[i].End)
	}
	coveredFromTop := firstLine == 0
	coveredToBottom := lastLine == len(lines)-1

	nSpans := sp.endSpan - sp.firstSpan
	startIdx := sort.Search(nSpans, func(i int) bool {
		return sp.spanU16End[i] > visU16Start
	})
	for i := startIdx; i < nSpans; i++ {
		uStart := sp.spanU16Start[i]
		if uStart >= visU16End {
			break
		}
		uEnd := sp.spanU16End[i]
		if uEnd <= uStart || uEnd <= visU16Start {
			continue
		}
		si := sp.firstSpan + i
		span := allSpans[si]
		selRects := sp.layout.SelectionRects(ui.TextInputRange{Start: uStart, End: uEnd})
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

func inlinePillColors(tone theme.Tone, dangerFill, dangerBorder, disabledFill, disabledBorder ui.Color, black, armed, hovered, disabled bool) (fill, border ui.Color) {
	if disabled {
		if black {
			return ui.Transparent, disabledBorder
		}
		return disabledFill, disabledBorder
	}
	if armed {
		if black {
			return ui.Transparent, dangerBorder
		}
		return dangerFill, dangerBorder
	}
	if black {
		edge := tone.Border
		if hovered && tone.Mark.A > 0 {
			edge = tone.Mark
		}
		return ui.Transparent, edge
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

func attachInlinePills(
	c *ui.Context,
	editor ui.Element,
	editorWrap ui.Element,
	state *State,
	proj composercore.PillProjection,
	trailClearance float32,
	composing bool,
	caretDisplayRune int,
	armedRefIdx int,
	o Options,
	tok theme.Tokens,
	palette composerPalette,
	completionOpen bool,
) {
	spans := proj.Spans
	if len(spans) == 0 {
		state.ed.inlinePills.reset()
		return
	}

	textSnapshot := proj.Display
	font := ui.Font{
		Family:     tok.Typography.UIFont,
		Size:       tok.Typography.Body,
		LineHeight: inlinePillLineHeight,
		Lang:       c.Locale(),
	}
	dir := c.Direction()
	projRev := state.ed.pillProjRevision
	edBounds := editor.Bounds()
	cwNow := edBounds.W - trailClearance
	renderedFresh := state.ed.inlinePills.renderedLayout.projRevision == projRev &&
		state.ed.inlinePills.renderedLayout.font == font &&
		state.ed.inlinePills.renderedLayout.direction == dir &&
		state.ed.inlinePills.renderedScrollY == state.ed.editorScroll.Y &&
		(edBounds.W <= 0 || state.ed.inlinePills.renderedLayout.width == cwNow) &&
		(edBounds.H <= 0 || state.ed.inlinePills.renderedViewH == edBounds.H)
	if !renderedFresh {
		state.ed.inlinePills.rendered = state.ed.inlinePills.rendered[:0]
		state.ed.inlinePills.clearHover()
	}
	if renderedFresh && len(state.ed.refs) > 0 && !o.Disabled && !composing && !completionOpen {
		px, py, over := editor.PointerPosition()
		state.ed.inlinePills.syncPointer(px, py, over, editor.Pressed())
	} else {
		state.ed.inlinePills.clearHover()
	}

	disabled := o.Disabled
	hoveredRef := -1
	if state.ed.inlinePills.hoverValid {
		hoveredRef = state.ed.inlinePills.hoveredRef
	}
	composePara := -1
	if composing {
		composePara = caretParagraphIndex(textSnapshot, caretDisplayRune)
	}

	black, radius := tok.Mode == theme.AppearanceBlack, tok.Radius.Small
	dangerFill, dangerBorder := tok.Status.Danger.Surface, tok.Status.Danger.Border
	disabledFill, disabledBorder := tok.Disabled.Surface, tok.Disabled.Border
	editor.Draw(func(p *ui.Painter, r ui.Rect) {
		cw := r.W - trailClearance
		if cw <= 0 || r.H <= 0 {
			state.ed.inlinePills.rendered = state.ed.inlinePills.rendered[:0]
			state.ed.inlinePills.renderedLayout = inlinePillLayoutKey{}
			state.ed.inlinePills.renderedViewH = 0
			return
		}
		originX := float32(0)
		if dir == ui.RightToLeft {
			originX = trailClearance
		}
		scrollY := state.ed.editorScroll.Y
		visMinY := max(float32(0), scrollY)
		visMaxY := max(visMinY, scrollY+r.H)
		first, last := state.ed.editorLines.At(visMinY), state.ed.editorLines.At(visMaxY)
		layoutKey := inlinePillLayoutKey{
			projRevision: projRev,
			width:        cw,
			font:         font,
			direction:    dir,
		}
		cached := state.ed.inlinePills.ensureLayout(first, last, visMinY, visMaxY, layoutKey, textSnapshot, spans, &state.ed.editorLines)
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
				paraTop := state.ed.editorLines.Top(item.paraIndex)
				local := ui.Rect{
					X: originX + item.rect.X,
					Y: paraTop - scrollY + item.rect.Y,
					W: item.rect.W,
					H: item.rect.H,
				}
				if local.Y+local.H < 0 || local.Y > r.H || local.W <= 0 || local.H <= 0 {
					continue
				}
				rendered = append(rendered, renderedInlinePill{
					refIndex: sp.RefIndex,
					rect:     local,
				})
				tone := referenceTone(sp.Kind, sp.Category, palette)
				armed := sp.RefIndex >= 0 && sp.RefIndex == armedRefIdx
				hovered := !disabled && !completionOpen && sp.RefIndex >= 0 && sp.RefIndex == hoveredRef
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
					p.Stroke(drawRect, border, radius, inlinePillBorderWidth)
				}
			}
		})
		state.ed.inlinePills.rendered = rendered
		state.ed.inlinePills.renderedLayout = layoutKey
		state.ed.inlinePills.renderedScrollY = scrollY
		state.ed.inlinePills.renderedViewH = r.H
	})

	renderInlineRefHoverTooltip(c, editor, editorWrap, state, o, tok, composing, completionOpen)
}

func inlinePillTooltipText(ref composercore.TrackedRef) string {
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
	c *ui.Context,
	editor ui.Element,
	editorWrap ui.Element,
	state *State,
	o Options,
	tok theme.Tokens,
	composing bool,
	completionOpen bool,
) {
	if !state.ed.inlinePills.hoverValid || composing || completionOpen || o.Disabled || state.tray.draftBox.previewVisible {
		return
	}
	idx := state.ed.inlinePills.hoveredRef
	if idx < 0 || idx >= len(state.ed.refs) {
		state.ed.inlinePills.clearHover()
		return
	}
	tip := inlinePillTooltipText(state.ed.refs[idx])
	if tip == "" {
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

	bg := tok.Surface.Raised
	border := tok.Border.Control
	if tok.Mode == theme.AppearanceBlack {
		bg = tok.Surface.Canvas
		border = tok.Border.Strong
	}

	c.Key("inline-ref-tooltip")
	bubble := ui.Row(c).Absolute().Left(left).Top(top).ZIndex(4).
		MaxWidth(maxTipW).Padding(3, 8).Radius(tok.Radius.Control).
		Background(bg).Border(1, border).
		IgnoreInput(true).Role(ui.RoleTooltip).Label(tip)
	tok.Shadow.Floating.Apply(bubble)
	bubble.Children(func() {
		ui.Text(c, tip).FontSize(tok.Typography.Micro).FontWeight(500).
			TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").AccessHidden(true)
	})
}
