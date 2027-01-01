package codeblock

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// Locate-pulse fade and reduced-motion hold durations for transient line arrival emphasis.
	locatePulseFadeDuration        = 900 * time.Millisecond
	locatePulseReducedHoldDuration = 900 * time.Millisecond
)

var locatePulseTiming = codeblockcore.PulseTiming{
	Hold:        theme.DurationSlow,
	Fade:        locatePulseFadeDuration,
	ReducedHold: locatePulseReducedHoldDuration,
	ReducedFade: theme.DurationSlow,
}

type highlightPaletteKey struct {
	background       s.Color
	text             s.Color
	lineNumber       s.Color
	activeLineNumber s.Color
	activeLine       s.Color
	tokens           [codeblockcore.TokenCount]s.Color
}

func makeHighlightPaletteKey(t *editor.Theme) highlightPaletteKey {
	out := highlightPaletteKey{
		background:       t.Background,
		text:             t.Text,
		lineNumber:       t.LineNumber,
		activeLineNumber: t.ActiveLineNumber,
		activeLine:       t.ActiveLine,
	}
	for kind, ek := range editorTokenKinds {
		out.tokens[kind] = t.Tokens[ek].Color
	}
	return out
}

type wideLocatePulseColors struct {
	cap    s.Color
	colors [256]s.Color
}

func (p *wideLocatePulseColors) rebuild(syntax *editor.Theme, wash, base s.Color) {
	p.cap = theme.WithAlpha8(wash, 0)
	p.colors = [256]s.Color{}
	var lastReadable s.Color
	for alpha := 1; alpha <= int(wash.A); alpha++ {
		washAtAlpha := theme.WithAlpha8(wash, uint8(alpha))
		bg := theme.Composite(washAtAlpha, base)
		if codeWashReadableNative(syntax, bg) {
			p.cap = washAtAlpha
			lastReadable = bg
		}
		// Match capCodeWashNative's downward search for every quantized alpha.
		p.colors[alpha] = lastReadable
	}
}

// Search is painted over the active line. Keep text readable on both
// backdrops while allowing more emphasis than a full-line highlight.
func searchWash(code *editor.Theme, wash s.Color) s.Color {
	active := theme.Composite(code.ActiveLine, code.Background)
	return capCodeWashNative(wash, func(c s.Color) bool {
		plain, line := theme.Composite(c, code.Background), theme.Composite(c, active)
		return dualCodeContrast(code.Tokens[editor.TokenComment].Color, plain, line) >= 3 &&
			dualCodeContrast(code.Text, plain, line) >= theme.ContrastNormalText
	})
}

func paintedCodeWashNative(syntax *editor.Theme, wash, base s.Color) s.Color {
	wash = capCodeWashNative(wash, func(c s.Color) bool {
		return codeWashReadableNative(syntax, theme.Composite(c, base))
	})
	if wash.A == 0 {
		return s.Transparent
	}
	return theme.Composite(wash, base)
}

func capCodeWashNative(wash s.Color, readable func(s.Color) bool) s.Color {
	for wash.A > 0 {
		if readable(wash) {
			return wash
		}
		wash = theme.WithAlpha8(wash, wash.A-1)
	}
	return wash
}

func codeWashReadableNative(syntax *editor.Theme, bg s.Color) bool {
	over := syntax.ActiveLine
	return codePaletteReadableNative(syntax, bg) && (over.A == 0 || codePaletteReadableNative(syntax, theme.Composite(over, bg)))
}

func codePaletteReadableNative(syntax *editor.Theme, bg s.Color) bool {
	if theme.ContrastRatio(syntax.LineNumber, bg) < theme.ContrastNormalText ||
		theme.ContrastRatio(syntax.ActiveLineNumber, bg) < theme.ContrastNormalText ||
		theme.ContrastRatio(syntax.Text, bg) < theme.ContrastNormalText {
		return false
	}
	for _, token := range syntax.Tokens {
		if token.Color.A != 0 && theme.ContrastRatio(token.Color, bg) < theme.ContrastNormalText {
			return false
		}
	}
	return true
}

// Match the editor's zero-value inheritance when evaluating a caller-owned
// palette. The editor still receives the original palette.
func codeHighlightPalette(face *ui.Theme, syntax *editor.Theme, host s.Color) editor.Theme {
	defaults := editor.DefaultTheme(face)
	resolved := *syntax
	host = resolveSymbolicColor(face, host)
	resolveField := func(c *s.Color, def s.Color) {
		if *c == (s.Color{}) {
			*c = def
		}
		*c = resolveSymbolicColor(face, *c)
	}
	resolveField(&resolved.Background, defaults.Background)
	resolveField(&resolved.Text, defaults.Text)
	resolveField(&resolved.LineNumber, defaults.LineNumber)
	resolveField(&resolved.ActiveLineNumber, defaults.ActiveLineNumber)
	resolveField(&resolved.ActiveLine, defaults.ActiveLine)
	for kind := range resolved.Tokens {
		resolveField(&resolved.Tokens[kind].Color, defaults.Tokens[kind].Color)
	}
	if !isWideColor(resolved.Background) && !isWideColor(host) {
		resolved.Background = fromCoreRGBA(codeblockcore.Composite(toCoreRGBA(resolved.Background), toCoreRGBA(host)))
		return resolved
	}
	resolved.Background = theme.Composite(resolved.Background, host)
	return resolved
}

type highlightPaintState struct {
	bg            s.Color
	fallbackInk   s.Color
	numInk        s.Color
	railColor     s.Color
	pulseBase     s.Color
	pulseLine     int
	pulseStrength float32
	lineNumbers   bool
}

type highlightApplyResult struct {
	changed       bool
	staticChanged bool
	step          codeblockcore.PulseStep
	pulseBase     s.Color
	pulseLine     int
	pulseStrength float32
}

func (st *State) applyStaticGutterMarks(spansChanged bool, mark s.Color) {
	wasMarks := len(st.view.GutterMarks) > 0
	if !spansChanged && st.highlightColor == mark && wasMarks {
		return
	}
	st.highlightColor = mark
	st.view.LineBackgrounds = st.view.LineBackgrounds[:0]
	st.view.GutterMarks = st.view.GutterMarks[:0]
	for _, sp := range st.staticSpans {
		for line := sp[0]; line <= sp[1]; line++ {
			st.view.GutterMarks = append(st.view.GutterMarks, editor.GutterMark{Line: line, Color: mark})
		}
	}
	st.staticBgCount = 0
	st.highlightStaticRev++
}

func (st *State) applyStaticLineWash(spansChanged bool, wash s.Color, contrastSyntax *editor.Theme) {
	if len(st.staticSpans) > 0 {
		if isWideColor(wash) || isWideColor(contrastSyntax.Background) {
			if st.highlightNativeWash != wash {
				st.highlightNativeWash = wash
				st.highlightNativeBackdrop = paintedCodeWashNative(contrastSyntax, wash, contrastSyntax.Background)
			}
			wash = st.highlightNativeBackdrop
		} else {
			wash = fromCoreRGBA(st.highlightCache.ResolveStaticWash(toCoreRGBA(wash)))
		}
	}
	wasMarks := len(st.view.GutterMarks) > 0
	if !spansChanged && st.highlightColor == wash && !wasMarks {
		return
	}
	st.highlightColor = wash
	st.view.LineBackgrounds = st.view.LineBackgrounds[:0]
	if wasMarks {
		st.view.GutterMarks = st.view.GutterMarks[:0]
	}
	for _, sp := range st.staticSpans {
		st.view.LineBackgrounds = append(st.view.LineBackgrounds, editor.LineBackground{First: sp[0], Last: sp[1], Color: wash})
	}
	st.staticBgCount = len(st.view.LineBackgrounds)
	st.highlightStaticRev++
}

func applyCodeHighlights(
	now time.Time,
	st *State,
	highlights []CodeLineRange,
	highlightsSeq uint64,
	hasCustomTheme bool,
	colorMode CodeColorMode,
	tok theme.Tokens,
	style CodeStyle,
	contrastSyntax *editor.Theme,
	hidden bool,
	paused bool,
	reduced bool,
) highlightApplyResult {
	spansChanged := !st.highlightSpansValid || st.highlightSpansSeq != highlightsSeq || st.highlightSpansLines != st.lines
	if spansChanged {
		spans := st.staticSpans[:0]
		for _, r := range highlights {
			if first, last, ok := codeblockcore.ClampLineRange(r.First, r.Last, st.lines); ok {
				spans = append(spans, [2]int{first, last})
			}
		}
		st.staticSpans = codeblockcore.MergeLineSpans(spans)
		st.highlightSpansSeq = highlightsSeq
		st.highlightSpansLines = st.lines
		st.highlightSpansValid = true
	}

	plan := themerecipe.CodeHighlight(&tok, len(st.staticSpans) > 0, hasCustomTheme, codeblockcore.Style(style), codeblockcore.ColorMode(colorMode))

	step := codeblockcore.PulseStep{Line: -1}
	if st.pulse.Active() {
		if hidden {
			st.pulse.Clear()
		} else if !paused {
			step = st.pulse.Advance(now, st.lines, false, reduced, locatePulseTiming)
		}
	}
	pulseStrength := step.Strength

	if len(st.staticSpans) > 0 || pulseStrength > 0 {
		paletteKey := makeHighlightPaletteKey(contrastSyntax)
		if !st.highlightNativeValid || st.highlightNativePalette != paletteKey {
			st.highlightNativePalette = paletteKey
			st.highlightNativeValid = true
			st.highlightNativeWash = s.Transparent
			st.highlightNativeBackdrop = s.Transparent
			st.locateNativeValid = false
			coreSyntax := syntaxToCore(contrastSyntax)
			st.highlightCache.SyncPalette(&coreSyntax)
		}
	}

	prevStaticRev := st.highlightStaticRev
	if plan.DrawGutterMarks {
		st.applyStaticGutterMarks(spansChanged, plan.GutterMark)
	} else {
		st.applyStaticLineWash(spansChanged, plan.LineWash, contrastSyntax)
	}
	staticChanged := st.highlightStaticRev != prevStaticRev

	pulseBase := plan.PulseBase
	pulseWash := plan.PulseWash
	var pulseColor s.Color
	pulseLine := -1
	if pulseStrength > 0 && step.Line >= 0 && step.Line < st.lines {
		pulseLine = step.Line
		base := contrastSyntax.Background
		if st.staticBgCount > 0 && st.highlightColor.A != 0 && codeblockcore.SpanListContains(st.staticSpans, pulseLine) {
			base = st.highlightColor
		}
		if isWideColor(pulseBase) || isWideColor(base) {
			wash := theme.WithAlpha8(pulseBase, pulseWash.A)
			if !st.locateNativeValid || st.locateNativePulse == nil || st.locateNativeWash != wash || st.locateNativeBackdrop != base {
				st.locateNativeWash, st.locateNativeBackdrop = wash, base
				if st.locateNativePulse == nil {
					st.locateNativePulse = &wideLocatePulseColors{}
				}
				st.locateNativePulse.rebuild(contrastSyntax, wash, base)
				st.locateNativeValid = true
			}
			pulseColor = st.locateNativePulse.colors[st.locateNativePulse.cap.Alpha(pulseStrength).A]
		} else {
			pulseColor = fromCoreRGBA(st.highlightCache.ResolvePulseColor(toCoreRGBA(pulseBase), pulseWash.A, toCoreRGBA(base), pulseStrength))
		}
	}

	pulseChanged := staticChanged || st.highlightPulseLine != pulseLine || st.highlightPulseColor != pulseColor
	if pulseChanged {
		st.highlightPulseLine, st.highlightPulseColor = pulseLine, pulseColor
		if st.staticBgCount > len(st.view.LineBackgrounds) {
			st.staticBgCount = len(st.view.LineBackgrounds)
		}
		st.view.LineBackgrounds = st.view.LineBackgrounds[:st.staticBgCount]
		if pulseColor.A > 0 && pulseLine >= 0 && pulseLine < st.lines {
			st.view.LineBackgrounds = append(st.view.LineBackgrounds, editor.LineBackground{First: pulseLine, Last: pulseLine, Color: pulseColor})
		}
	}

	return highlightApplyResult{
		changed:       pulseChanged,
		staticChanged: staticChanged,
		step:          step,
		pulseBase:     pulseBase,
		pulseLine:     pulseLine,
		pulseStrength: pulseStrength,
	}
}

type wrapMetricsKey struct {
	sourceRev   uint64
	textWidth   int32
	lineNumbers bool
	fontFamily  string
	fontSize    float32
	lineHeight  float32
	scale       float32
	firstVis    int
	lastVis     int
}

func (k wrapMetricsKey) matchesLayout(other wrapMetricsKey) bool {
	return k.sourceRev == other.sourceRev &&
		k.textWidth == other.textWidth &&
		k.lineNumbers == other.lineNumbers &&
		k.fontFamily == other.fontFamily &&
		k.fontSize == other.fontSize &&
		k.lineHeight == other.lineHeight &&
		k.scale == other.scale
}

func makeWrapMetricsKey(st *State, rW, scale float32, firstVis, lastVis int) wrapMetricsKey {
	return wrapMetricsKey{
		sourceRev:   st.revision,
		textWidth:   quantizeWidth(rW - st.view.GutterWidth()),
		lineNumbers: st.view.LineNumbers == editor.LineNumbersOn,
		fontFamily:  st.view.Font.Family,
		fontSize:    st.view.Font.Size,
		lineHeight:  st.view.LineHeight,
		scale:       scale,
		firstVis:    firstVis,
		lastVis:     lastVis,
	}
}

type wrapMetricsCache struct {
	key      wrapMetricsKey
	valid    bool
	totalH   float64
	firstVis int
	tops     []float64

	postGen       uint64
	posted        bool
	postedK       wrapMetricsKey
	postedRepaint bool
}

func quantizeWidth(w float32) int32 {
	return int32(math.Round(float64(w * 2)))
}

func (wc *wrapMetricsCache) lineTop(st *State, key wrapMetricsKey, lh float32, line int) float64 {
	if st.wrap && wc != nil && wc.valid && wc.key.matchesLayout(key) {
		idx := line - wc.firstVis
		if idx >= 0 && idx < len(wc.tops) {
			return wc.tops[idx]
		}
	}
	return float64(line) * float64(lh)
}

func (wc *wrapMetricsCache) requestSample(
	c *ui.Context,
	view ui.Element,
	st *State,
	alive *bool,
	key wrapMetricsKey,
	needsWB func() bool,
	followEnabled func() bool,
	wrappedBottomSig *ui.Signal[float64],
	atEndSig *ui.Signal[bool],
	repaintOnChange bool,
) {
	if wc == nil || !st.wrap || !*alive {
		return
	}
	if wc.valid && wc.key == key && !st.pendingFollowEnd {
		if wc.posted {
			wc.posted = false
			wc.postedRepaint = false
			wc.postGen++
		}
		return
	}
	if wc.posted && wc.postedK == key {
		if repaintOnChange {
			wc.postedRepaint = true
		}
		return
	}
	wc.postGen++
	gen := wc.postGen
	wc.posted = true
	wc.postedK = key
	wc.postedRepaint = repaintOnChange
	c.Post(func() {
		if !*alive || gen != wc.postGen {
			return
		}
		shouldRepaint := wc.postedRepaint
		wc.posted = false
		wc.postedRepaint = false
		if !st.wrap || st.revision != key.sourceRev {
			return
		}
		firstVis, lastVis := st.view.VisibleLines()
		firstVis, lastVis, ok := codeblockcore.ClampVisibleLines(firstVis, lastVis, st.lines)
		if !ok {
			firstVis, lastVis = 0, -1
		}
		totalH := st.view.LineTop(st.lines)
		count := 0
		if lastVis >= firstVis {
			count = lastVis - firstVis + 2
		}
		changed := !wc.valid || !wc.key.matchesLayout(key) || wc.firstVis != firstVis || len(wc.tops) != count || math.Abs(wc.totalH-totalH) > 0.5
		if cap(wc.tops) < count {
			wc.tops = make([]float64, count)
			changed = true
		} else {
			wc.tops = wc.tops[:count]
		}
		for i := range wc.tops {
			v := st.view.LineTop(firstVis + i)
			if !changed && wc.tops[i] != v {
				changed = true
			}
			wc.tops[i] = v
		}
		key.firstVis = firstVis
		key.lastVis = lastVis
		wc.key = key
		wc.valid = true
		wc.totalH = totalH
		wc.firstVis = firstVis
		if needsWB != nil && needsWB() && wrappedBottomSig != nil && math.Abs(wrappedBottomSig.Peek()-totalH) > 0.5 {
			wrappedBottomSig.Set(totalH)
		}
		st.reconcileFollowAfterLayout(totalH, st.view.ViewportHeight(), followEnabled, atEndSig, view)
		if changed && shouldRepaint && view.Valid() {
			view.Repaint()
		}
	})
}

func firstOverlappingStaticSpan(bgs []editor.LineBackground, line int) int {
	lo, hi := 0, len(bgs)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if bgs[mid].Last < line {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

func attachGutterHighlightOverlay(
	c *ui.Context,
	view ui.Element,
	st *State,
	panels *codechrome.PanelParts,
	paintState *highlightPaintState,
	wrapCache *wrapMetricsCache,
	needsWB func() bool,
	followEnabled func() bool,
	wrappedBottomSig *ui.Signal[float64],
	atEndSig *ui.Signal[bool],
	alive *bool,
) {
	var scrollPostGen uint64
	var scrollPosted bool
	var postedH float32
	var postedLine int
	var samplePostGen uint64
	var samplePending bool
	var pendingAtEnd bool
	var pendingWB float64
	var pendingFollow bool
	var charWidthValid bool
	var charWidthFont editor.Font
	var charWidthScale float32
	var charWidthVal float32

	view.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !*alive || r.W <= 0 || r.H <= 0 {
			return
		}
		if st.pendingScrollLine > 0 {
			wantLine := st.pendingScrollLine
			wantH := r.H
			if !scrollPosted || postedLine != wantLine || math.Abs(float64(postedH-wantH)) > 0.5 {
				scrollPostGen++
				gen := scrollPostGen
				scrollPosted = true
				postedLine = wantLine
				postedH = wantH
				c.Post(func() {
					if !*alive || gen != scrollPostGen {
						return
					}
					scrollPosted = false
					if st.pendingScrollLine <= 0 {
						return
					}
					idx := codeblockcore.ClampLineIndex(st.pendingScrollLine, st.lines)
					st.applyUpperThirdScroll(idx, float64(wantH))
					st.pendingScrollLine = 0
					st.followLocked = followEnabled != nil && followEnabled() && !st.hasSelection() && st.atEnd()
					if st.followLocked {
						st.followScrollY = ui.Untrack(st.view.ScrollY)
					}
					if view.Valid() {
						view.Repaint()
					}
				})
			}
		} else if scrollPosted {
			scrollPosted = false
			scrollPostGen++
		}

		// Observe committed scroll-at-end, follow-output intent, and wrapped
		// bottom directly on view.DrawOver (never calling editor.State.LineTop
		// during paint) so layout growth or viewport narrowing reconciles cleanly.
		scale := p.Scale()
		lh := codechrome.LineHeight(st.view.Font, st.view.LineHeight, scale)
		firstVis, lastVis := st.view.VisibleLines()
		firstVis, lastVis, okVis := codeblockcore.ClampVisibleLines(firstVis, lastVis, st.lines)
		if !okVis {
			firstVis, lastVis = 0, -1
		}
		wrapKey := makeWrapMetricsKey(st, r.W, scale, firstVis, lastVis)

		totalH := float64(st.lines) * float64(lh)
		haveTotalH := true
		if st.wrap && wrapCache != nil {
			if wrapCache.valid && wrapCache.key.matchesLayout(wrapKey) && !st.pendingFollowEnd {
				totalH = wrapCache.totalH
			} else {
				wrapCache.requestSample(c, view, st, alive, wrapKey, needsWB, followEnabled, wrappedBottomSig, atEndSig, false)
				haveTotalH = false
			}
		}
		if haveTotalH {
			viewH := st.view.ViewportHeight()
			if viewH <= 0 {
				viewH = float64(r.H)
			}
			curScrollY := ui.Untrack(st.view.ScrollY)
			ae := codeblockcore.AtEnd(st.ready, totalH, viewH, curScrollY)
			wb := wrappedBottomSig.Peek()
			if needsWB != nil && needsWB() {
				wb = totalH
			}
			needFollow := st.pendingScrollLine <= 0 &&
				(st.pendingFollowEnd || (!ae && st.followLocked && followEnabled != nil && followEnabled() && curScrollY >= st.followScrollY-0.5))
			aeChanged := atEndSig != nil && ae != atEndSig.Peek()
			wbChanged := wrappedBottomSig != nil && math.Abs(wb-wrappedBottomSig.Peek()) > 0.5
			if !needFollow && !aeChanged && !wbChanged {
				if samplePending {
					samplePending = false
					samplePostGen++
				}
			} else if !samplePending || pendingFollow != needFollow || pendingAtEnd != ae || math.Abs(pendingWB-wb) > 0.5 {
				samplePostGen++
				gen := samplePostGen
				samplePending = true
				pendingFollow = needFollow
				pendingAtEnd = ae
				pendingWB = wb
				wantH := float64(r.H)
				c.Post(func() {
					if !*alive || gen != samplePostGen {
						return
					}
					samplePending = false
					if wrappedBottomSig != nil && math.Abs(wrappedBottomSig.Peek()-wb) > 0.5 {
						wrappedBottomSig.Set(wb)
					}
					curViewH := st.view.ViewportHeight()
					if curViewH <= 0 {
						curViewH = wantH
					}
					curTotal := totalH
					if !st.wrap {
						curTotal = st.view.LineTop(st.lines)
					}
					st.reconcileFollowAfterLayout(curTotal, curViewH, followEnabled, atEndSig, view)
				})
			}
		}

		ps := *paintState
		maskTrailing := ps.lineNumbers && st.hasTrailingEmptyLine()
		bgs := st.view.LineBackgrounds
		if len(bgs) == 0 && ps.pulseLine < 0 && !maskTrailing {
			return
		}
		if !okVis {
			return
		}
		staticCount := min(st.staticBgCount, len(bgs))
		staticBgs := bgs[:staticCount]
		pulseBgs := bgs[staticCount:]
		startSpan := firstOverlappingStaticSpan(staticBgs, firstVis)
		hasVisibleStatic := startSpan < len(staticBgs) && staticBgs[startSpan].First <= lastVis
		hasVisiblePulse := ps.pulseLine >= firstVis && ps.pulseLine <= lastVis
		hasVisibleTrailMask := maskTrailing && st.lines-1 >= firstVis && st.lines-1 <= lastVis
		if !hasVisibleStatic && !hasVisiblePulse && !hasVisibleTrailMask {
			return
		}

		var charW float32
		gutterW := float32(4)
		if ps.lineNumbers {
			if !charWidthValid || charWidthFont != st.view.Font || charWidthScale != scale {
				charWidthVal = codechrome.MeasureCharWidth(p, st.view.Font)
				charWidthFont = st.view.Font
				charWidthScale = scale
				charWidthValid = true
			}
			charW = charWidthVal
			gutterW = codechrome.GutterWidth(charW, st.lines)
		}
		if !(gutterW > 0) {
			return
		}
		clipW := min(gutterW, r.W)
		panelRect := panels.PanelBounds()
		strips, stripCount := codeblockcore.GutterClipStrips(r.X, r.Y, r.H, clipW, panelRect.X, panelRect.Y, panelRect.W, panelRect.H)
		if stripCount == 0 {
			return
		}

		pt := p.Theme()
		resolveCol := func(col s.Color) s.Color {
			if pt != nil && col.Themed() {
				return pt.Resolve(col)
			}
			return col
		}
		bg := resolveCol(ps.bg)
		fallbackInk := resolveCol(ps.fallbackInk)
		numInk := resolveCol(ps.numInk)
		railColor := resolveCol(ps.railColor)
		pulseBase := resolveCol(ps.pulseBase)
		var staticCol s.Color
		if hasVisibleStatic {
			staticCol = resolveCol(staticBgs[startSpan].Color)
		}
		var pulseCol s.Color
		if len(pulseBgs) > 0 {
			pulseCol = resolveCol(pulseBgs[0].Color)
		}

		scrollY := ui.Untrack(st.view.ScrollY)
		if st.wrap && wrapCache != nil {
			wrapCache.requestSample(c, view, st, alive, wrapKey, needsWB, followEnabled, wrappedBottomSig, atEndSig, true)
		}
		for _, strip := range strips[:stripCount] {
			stripTop, stripBot := strip[0], strip[1]
			p.Clip(ui.Rect{X: r.X, Y: r.Y + stripTop, W: clipW, H: stripBot - stripTop}, 0, func() {
				spanIdx := startSpan
				for line := firstVis; line <= lastVis; line++ {
					for spanIdx < len(staticBgs) && staticBgs[spanIdx].Last < line {
						spanIdx++
					}
					hasStatic := spanIdx < len(staticBgs) && staticBgs[spanIdx].First <= line
					hasPulse := line == ps.pulseLine
					hideTrailingNumber := maskTrailing && line == st.lines-1
					if !hasStatic && !hasPulse && !hideTrailingNumber {
						continue
					}
					rowBg := bg
					if hasStatic {
						if isWideColor(staticCol) || isWideColor(rowBg) {
							rowBg = theme.Composite(staticCol, rowBg)
						} else {
							rowBg = fromCoreRGBA(codeblockcore.Composite(toCoreRGBA(staticCol), toCoreRGBA(rowBg)))
						}
					}
					if hasPulse && len(pulseBgs) > 0 && line >= pulseBgs[0].First && line <= pulseBgs[0].Last {
						if isWideColor(pulseCol) || isWideColor(rowBg) {
							rowBg = theme.Composite(pulseCol, rowBg)
						} else {
							rowBg = fromCoreRGBA(codeblockcore.Composite(toCoreRGBA(pulseCol), toCoreRGBA(rowBg)))
						}
					}
					y0 := float32(wrapCache.lineTop(st, wrapKey, lh, line) - scrollY)
					y1 := float32(wrapCache.lineTop(st, wrapKey, lh, line+1) - scrollY)
					cy0 := max(stripTop, y0)
					cy1 := min(stripBot, y1)
					if cy1 <= cy0 {
						continue
					}
					if ps.lineNumbers {
						p.Fill(ui.Rect{X: r.X, Y: r.Y + cy0, W: clipW, H: cy1 - cy0}, rowBg, 0)
					}
					if hasStatic {
						p.Fill(ui.Rect{X: r.X, Y: r.Y + cy0, W: 2, H: cy1 - cy0}, railColor, 0)
					}
					if hasPulse && ps.pulseStrength > 0 {
						x := r.X
						if hasStatic {
							x += 2
						}
						p.Fill(ui.Rect{X: x, Y: r.Y + cy0, W: 2, H: cy1 - cy0}, pulseBase.Alpha(ps.pulseStrength), 0)
					}
					if ps.lineNumbers && len(st.view.GutterMarks) > 0 {
						marks := st.view.GutterMarks
						lo, hi := 0, len(marks)
						for lo < hi {
							mid := int(uint(lo+hi) >> 1)
							if marks[mid].Line < line {
								lo = mid + 1
							} else {
								hi = mid
							}
						}
						if lo < len(marks) && marks[lo].Line == line {
							d := lh * 0.45
							m := marks[lo]
							p.Fill(ui.Rect{X: r.X + 3, Y: r.Y + y0 + (lh-d)/2, W: d, H: d}, resolveCol(m.Color), d/2)
						}
					}
					if !ps.lineNumbers || hideTrailingNumber {
						continue
					}
					var ink s.Color
					if isWideColor(numInk) || isWideColor(fallbackInk) || isWideColor(rowBg) {
						ink = numInk
						if theme.ContrastRatio(ink, rowBg) < theme.ContrastNormalText {
							ink = fallbackInk
						}
						if theme.ContrastRatio(ink, rowBg) < theme.ContrastNormalText {
							ink = theme.ContrastPole(rowBg)
						}
					} else {
						ink = fromCoreRGBA(codeblockcore.GutterNumberInk(toCoreRGBA(numInk), toCoreRGBA(fallbackInk), toCoreRGBA(rowBg)))
					}
					codechrome.PaintGutterNumber(p, r.X, gutterW, charW, r.Y+y0, lh, st.view.Font, line+1, ink)
				}
			})
		}
	})
}
