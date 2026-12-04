package composer

import (
	"hash/fnv"
	"math"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	inlinePillLineHeight  float32 = 1.5
	inlinePillUnpaddedPad float32 = 1.0
	inlinePillBorderWidth float32 = 1
	inlinePillTooltipGap  float32 = 4
	inlinePillOverscan            = 2 // paragraphs above and below the viewport
)

type inlinePillCacheKey struct {
	text        string
	spansDigest uint64
	widthQ      int
	font        ui.Font
	direction   ui.Direction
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
	key                     inlinePillCacheKey
	cachedFirst, cachedLast int
	rects                   []inlinePillRect
	rendered                []renderedInlinePill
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
	s.key = inlinePillCacheKey{}
	s.cachedFirst, s.cachedLast = 0, -1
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

func inlinePillSpansDigest(spans []composercore.ProjectedSpan) uint64 {
	h := fnv.New64a()
	var buf [8]byte
	put := func(v int) {
		u := uint64(v)
		buf[0] = byte(u)
		buf[1] = byte(u >> 8)
		buf[2] = byte(u >> 16)
		buf[3] = byte(u >> 24)
		buf[4] = byte(u >> 32)
		buf[5] = byte(u >> 40)
		buf[6] = byte(u >> 48)
		buf[7] = byte(u >> 56)
		_, _ = h.Write(buf[:])
	}
	for _, sp := range spans {
		put(sp.PillDisplayByteStart)
		put(sp.PillDisplayByteEnd)
		put(sp.TokenDisplayByteStart)
		put(sp.TokenDisplayByteEnd)
		if sp.Padded {
			put(1)
		} else {
			put(0)
		}
		_, _ = h.Write([]byte(sp.Kind))
		_, _ = h.Write([]byte{0})
	}
	return h.Sum64()
}

func (s *inlinePillState) ensureLayout(
	visFirst, visLast int,
	text string,
	spans []composercore.ProjectedSpan,
	cw float32,
	font ui.Font,
	dir ui.Direction,
) []inlinePillRect {
	if text == "" || len(spans) == 0 || cw <= 0 {
		s.key = inlinePillCacheKey{}
		s.cachedFirst, s.cachedLast = 0, -1
		s.rects = s.rects[:0]
		return nil
	}
	key := inlinePillCacheKey{
		text:        text,
		spansDigest: inlinePillSpansDigest(spans),
		widthQ:      int(math.Round(float64(cw) * 2)),
		font:        font,
		direction:   dir,
	}
	if s.key == key && visFirst >= s.cachedFirst && visLast <= s.cachedLast {
		return s.rects
	}
	s.key = key
	s.cachedFirst = max(0, visFirst-inlinePillOverscan)
	s.cachedLast = visLast + inlinePillOverscan
	s.rects = computeInlinePillRects(s.rects[:0], s.cachedFirst, s.cachedLast, text, spans, cw, font, dir)
	return s.rects
}

func computeInlinePillRects(
	dst []inlinePillRect,
	first, last int,
	text string,
	spans []composercore.ProjectedSpan,
	cw float32,
	font ui.Font,
	dir ui.Direction,
) []inlinePillRect {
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

		if paraIdx >= first && firstSpan < spanCursor && paraByteEnd > paraByteStart {
			paraText := text[paraByteStart:paraByteEnd]
			dst = shapeParagraphPills(dst, paraIdx, paraText, paraByteStart, spans, firstSpan, spanCursor, cw, font, dir)
		}

		if relNL < 0 {
			break
		}
		paraByteStart = paraByteEnd + 1
		paraIdx++
	}
	return dst
}

func shapeParagraphPills(
	dst []inlinePillRect,
	paraIdx int,
	paraText string,
	paraByteStart int,
	allSpans []composercore.ProjectedSpan,
	firstSpan, endSpan int,
	cw float32,
	font ui.Font,
	dir ui.Direction,
) []inlinePillRect {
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
		return dst
	}

	layout := ui.ShapeRichTextWith(richSpans, font, ui.TextShape{
		Width:     cw,
		Direction: dir,
	})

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

	for si := firstSpan; si < endSpan; si++ {
		sp := allSpans[si]
		localStart := max(0, sp.PillDisplayByteStart-paraByteStart)
		localEnd := min(len(paraText), sp.PillDisplayByteEnd-paraByteStart)
		if localStart >= localEnd {
			continue
		}
		uStart := advanceUTF16(localStart)
		uEnd := advanceUTF16(localEnd)
		if uEnd <= uStart {
			continue
		}
		selRects := layout.SelectionRects(ui.TextInputRange{Start: uStart, End: uEnd})
		if len(selRects) == 0 {
			continue
		}

		// Padded pills already include universal NBSP inner horizontal padding on
		// both sides, so their box aligns cleanly on exact SelectionRect edges
		// without bleeding into adjacent gaps. Unpadded live-typing spans keep a
		// tight 1-DIP outline.
		padX := float32(0)
		if !sp.Padded {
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
				paraIndex: paraIdx,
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
	return dst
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
		state.inlinePills.reset()
		return
	}

	if len(state.refs) > 0 && !o.Disabled && !composing && !completionOpen {
		px, py, over := editor.PointerPosition()
		state.inlinePills.syncPointer(px, py, over, editor.Pressed())
	} else {
		state.inlinePills.clearHover()
	}

	textSnapshot := proj.Display
	font := ui.Font{
		Family:     tok.Typography.UIFont,
		Size:       tok.Typography.Body,
		LineHeight: inlinePillLineHeight,
		Lang:       c.Locale(),
	}
	dir := c.Direction()
	disabled := o.Disabled
	hoveredRef := -1
	if state.inlinePills.hoverValid {
		hoveredRef = state.inlinePills.hoveredRef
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
			state.inlinePills.rendered = state.inlinePills.rendered[:0]
			return
		}
		originX := float32(0)
		if dir == ui.RightToLeft {
			originX = trailClearance
		}
		scrollY := state.editorScroll.Y
		first, last := state.editorLines.At(scrollY), state.editorLines.At(scrollY+r.H)
		cached := state.inlinePills.ensureLayout(first, last, textSnapshot, spans, cw, font, dir)
		rendered := state.inlinePills.rendered[:0]

		p.Clip(r, 0, func() {
			for _, item := range cached {
				if item.spanIndex < 0 || item.spanIndex >= len(spans) {
					continue
				}
				sp := spans[item.spanIndex]
				if composePara >= 0 && item.paraIndex == composePara && sp.PillDisplayRuneEnd > caretDisplayRune {
					continue
				}
				paraTop := state.editorLines.Top(item.paraIndex)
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
		state.inlinePills.rendered = rendered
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
	if !state.inlinePills.hoverValid || composing || completionOpen || o.Disabled || state.draftBox.previewVisible {
		return
	}
	idx := state.inlinePills.hoveredRef
	if idx < 0 || idx >= len(state.refs) {
		state.inlinePills.clearHover()
		return
	}
	tip := inlinePillTooltipText(state.refs[idx])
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
	anchor := state.inlinePills.hoveredRect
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
