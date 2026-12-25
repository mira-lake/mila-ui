package codeblock

import (
	"math"
	"slices"
	"sort"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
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

type highlightSpanList [][2]int

// Len returns the number of clamped highlight line spans.
func (s highlightSpanList) Len() int { return len(s) }

// Less orders highlight spans by starting line, then ending line.
func (s highlightSpanList) Less(i, j int) bool {
	return s[i][0] < s[j][0] || (s[i][0] == s[j][0] && s[i][1] < s[j][1])
}

// Swap exchanges two highlight spans in place.
func (s highlightSpanList) Swap(i, j int) { s[i], s[j] = s[j], s[i] }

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

func paintedCodeWashNative(syntax *editor.Theme, wash, base s.Color) s.Color {
	wash = capCodeWashNative(syntax, wash, base)
	if wash.A == 0 {
		return s.Transparent
	}
	return theme.Composite(wash, base)
}

func capCodeWashNative(syntax *editor.Theme, wash, base s.Color) s.Color {
	for wash.A > 0 {
		if codeWashReadableNative(syntax, theme.Composite(wash, base)) {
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
	if !editorPaletteHasWide(&resolved) && !isWideColor(host) {
		core := codeblockcore.ResolveHighlightPalette(syntaxToCore(&resolved), syntaxToCore(defaults), toCoreRGBA(host))
		resolved.Background = fromCoreRGBA(core.Background)
		resolved.Text = fromCoreRGBA(core.Text)
		resolved.LineNumber = fromCoreRGBA(core.LineNumber)
		resolved.ActiveLineNumber = fromCoreRGBA(core.ActiveLineNumber)
		resolved.ActiveLine = fromCoreRGBA(core.ActiveLine)
		for kind, ek := range editorTokenKinds {
			resolved.Tokens[ek].Color = fromCoreRGBA(core.Tokens[kind])
		}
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

func applyCodeHighlights(
	now time.Time,
	st *State,
	highlights []CodeLineRange,
	hasCustomTheme bool,
	colorMode CodeColorMode,
	tok theme.Tokens,
	style CodeStyle,
	contrastSyntax *editor.Theme,
	hidden bool,
	reduced bool,
) highlightApplyResult {
	shade := tok.Accent.Blue.SurfacePressed
	markLines := codeblockcore.UseGutterMarks(len(highlights) > 0, hasCustomTheme, codeblockcore.Style(style), codeblockcore.ColorMode(colorMode), tok.Traits.FlatRestingSurfaces)
	if tok.Traits.FlatRestingSurfaces {
		shade = tok.Selection.TextSurface
		if markLines {
			shade = tok.Focus.Ring
		}
	}

	step := codeblockcore.PulseStep{Line: -1}
	if st.pulse.Active() {
		step = st.pulse.Advance(now, st.lines, hidden, reduced, locatePulseTiming)
	}
	pulseStrength := step.Strength

	if len(highlights) > 0 || pulseStrength > 0 {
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
	if !markLines && len(highlights) > 0 {
		if isWideColor(shade) || isWideColor(contrastSyntax.Background) {
			if st.highlightNativeWash != shade {
				st.highlightNativeWash = shade
				st.highlightNativeBackdrop = paintedCodeWashNative(contrastSyntax, shade, contrastSyntax.Background)
			}
			shade = st.highlightNativeBackdrop
		} else {
			shade = fromCoreRGBA(st.highlightCache.ResolveStaticWash(toCoreRGBA(shade)))
		}
	}

	pulseBase := tok.Accent.Blue.Mark
	pulseWash := tok.Accent.Blue.SurfacePressed
	switch {
	case tok.Mode == theme.AppearanceLight:
		pulseWash = tok.Selection.SurfacePressed
	case tok.Traits.FlatRestingSurfaces:
		pulseBase, pulseWash = tok.Focus.Ring, tok.Selection.TextSurface
	}
	var pulseColor s.Color
	pulseLine := -1
	if pulseStrength > 0 && step.Line >= 0 && step.Line < st.lines {
		pulseLine = step.Line
		base := contrastSyntax.Background
		if !markLines && shade.A != 0 {
			for _, r := range highlights {
				if codeblockcore.RangeContainsLine(r.First, r.Last, pulseLine) {
					base = shade
					break
				}
			}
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

	staticChanged := !slices.Equal(st.highlights, highlights) || st.highlightLines != st.lines || st.highlightColor != shade || st.highlightMarks != markLines
	if staticChanged {
		st.highlights, st.highlightLines, st.highlightColor = slices.Clone(highlights), st.lines, shade
		st.view.LineBackgrounds = st.view.LineBackgrounds[:0]
		if markLines || st.highlightMarks {
			st.view.GutterMarks = st.view.GutterMarks[:0]
		}
		st.highlightMarks = markLines
		if markLines {
			var spans [][2]int
			for _, r := range highlights {
				if first, last, ok := codeblockcore.ClampLineRange(r.First, r.Last, st.lines); ok {
					spans = append(spans, [2]int{first, last})
				}
			}
			sort.Sort(highlightSpanList(spans))
			lastAdded := -1
			for _, sp := range spans {
				start := max(sp[0], lastAdded+1)
				for line := start; line <= sp[1]; line++ {
					st.view.GutterMarks = append(st.view.GutterMarks, editor.GutterMark{Line: line, Color: shade})
					lastAdded = line
				}
			}
		} else {
			for _, r := range highlights {
				if first, last, ok := codeblockcore.ClampLineRange(r.First, r.Last, st.lines); ok {
					st.view.LineBackgrounds = append(st.view.LineBackgrounds, editor.LineBackground{First: first, Last: last, Color: shade})
				}
			}
		}
		st.staticBgCount = len(st.view.LineBackgrounds)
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
	sourceRev  uint64
	width      int32
	fontSize   float32
	lineHeight float32
	scale      float32
	firstVis   int
	lastVis    int
}

type wrapMetricsCache struct {
	key      wrapMetricsKey
	valid    bool
	totalH   float64
	firstVis int
	tops     []float64

	postGen uint64
	posted  bool
	postedK wrapMetricsKey
}

func quantizeWidth(w float32) int32 {
	return int32(math.Round(float64(w * 2)))
}

func (wc *wrapMetricsCache) lineTop(st *State, lh float32, line int) float64 {
	if st.wrap && wc != nil && wc.valid && wc.key.sourceRev == st.revision {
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
	wrappedBottomSig *ui.Signal[float64],
	atEndSig *ui.Signal[bool],
	repaintOnChange bool,
) {
	if wc == nil || !st.wrap || !*alive {
		return
	}
	if wc.valid && wc.key == key {
		if wc.posted {
			wc.posted = false
			wc.postGen++
		}
		return
	}
	if wc.posted && wc.postedK == key {
		return
	}
	wc.postGen++
	gen := wc.postGen
	wc.posted = true
	wc.postedK = key
	c.Post(func() {
		if !*alive || gen != wc.postGen {
			return
		}
		wc.posted = false
		if !st.wrap {
			return
		}
		curRev := st.revision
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
		tops := make([]float64, count)
		for i := range tops {
			tops[i] = st.view.LineTop(firstVis + i)
		}
		changed := !wc.valid || wc.firstVis != firstVis || !slices.Equal(wc.tops, tops) || math.Abs(wc.totalH-totalH) > 0.5
		key.sourceRev = curRev
		key.firstVis = firstVis
		key.lastVis = lastVis
		wc.key = key
		wc.valid = true
		wc.totalH = totalH
		wc.firstVis = firstVis
		wc.tops = tops
		if needsWB != nil && needsWB() && wrappedBottomSig != nil && math.Abs(wrappedBottomSig.Peek()-totalH) > 0.5 {
			wrappedBottomSig.Set(totalH)
		}
		if atEndSig != nil && !st.pendingFollowEnd {
			ae := codeblockcore.AtEnd(st.ready, totalH, st.view.ViewportHeight(), st.view.ScrollY())
			if atEndSig.Peek() != ae {
				atEndSig.Set(ae)
			}
		}
		if changed && repaintOnChange && view.Valid() {
			view.Repaint()
		}
	})
}

func attachGutterHighlightOverlay(
	c *ui.Context,
	view ui.Element,
	st *State,
	panels *codechrome.PanelParts,
	paintState *highlightPaintState,
	wrapCache *wrapMetricsCache,
	needsWB func() bool,
	wrappedBottomSig *ui.Signal[float64],
	atEndSig *ui.Signal[bool],
	alive *bool,
) {
	var scrollPostGen uint64
	var scrollPosted bool
	var postedH float32
	var postedLine int
	var followPostGen uint64
	var followPosted bool
	var samplePostGen uint64
	var samplePending bool
	var pendingAtEnd bool
	var pendingWB float64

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
					st.restoreReadingScroll = false
					if view.Valid() {
						view.Repaint()
					}
				})
			}
		} else if scrollPosted {
			scrollPosted = false
			scrollPostGen++
		}
		if st.pendingFollowEnd && st.pendingScrollLine <= 0 {
			wantH := r.H
			if !followPosted {
				followPostGen++
				gen := followPostGen
				followPosted = true
				c.Post(func() {
					if !*alive || gen != followPostGen {
						return
					}
					followPosted = false
					if !st.pendingFollowEnd {
						return
					}
					st.pendingFollowEnd = false
					target := codeblockcore.EndScrollY(st.view.LineTop(st.lines), float64(wantH))
					st.view.SetScrollY(target)
					st.readingScroll = st.view.ScrollY()
					if view.Valid() {
						view.Repaint()
					}
				})
			}
		} else if followPosted {
			followPosted = false
			followPostGen++
		}

		// Observe committed scroll-at-end and wrapped bottom directly on view.DrawOver
		// (never calling editor.State.LineTop during paint) so any scroll of the
		// editor viewport updates atEndSig without relying on sibling repaints.
		if !st.pendingFollowEnd {
			scale := p.Scale()
			lh := codechrome.LineHeight(st.view.Font, st.view.LineHeight, scale)
			totalH := float64(st.lines) * float64(lh)
			haveTotalH := true
			if st.wrap && wrapCache != nil {
				firstVis, lastVis := st.view.VisibleLines()
				firstVis, lastVis, okVis := codeblockcore.ClampVisibleLines(firstVis, lastVis, st.lines)
				if !okVis {
					firstVis, lastVis = 0, -1
				}
				key := wrapMetricsKey{
					sourceRev:  st.revision,
					width:      quantizeWidth(r.W),
					fontSize:   st.view.Font.Size,
					lineHeight: st.view.LineHeight,
					scale:      scale,
					firstVis:   firstVis,
					lastVis:    lastVis,
				}
				if wrapCache.valid && wrapCache.key.sourceRev == key.sourceRev &&
					wrapCache.key.width == key.width &&
					wrapCache.key.fontSize == key.fontSize &&
					wrapCache.key.lineHeight == key.lineHeight &&
					wrapCache.key.scale == key.scale {
					totalH = wrapCache.totalH
				} else {
					wrapCache.requestSample(c, view, st, alive, key, needsWB, wrappedBottomSig, atEndSig, false)
					haveTotalH = false
				}
			}
			if haveTotalH {
				ae := codeblockcore.AtEnd(st.ready, totalH, st.view.ViewportHeight(), st.view.ScrollY())
				wb := wrappedBottomSig.Peek()
				if needsWB != nil && needsWB() {
					wb = totalH
				}
				aeChanged := atEndSig != nil && ae != atEndSig.Peek()
				wbChanged := wrappedBottomSig != nil && math.Abs(wb-wrappedBottomSig.Peek()) > 0.5
				if !aeChanged && !wbChanged {
					if samplePending {
						samplePending = false
						samplePostGen++
					}
				} else if !samplePending || pendingAtEnd != ae || math.Abs(pendingWB-wb) > 0.5 {
					samplePostGen++
					gen := samplePostGen
					samplePending = true
					pendingAtEnd = ae
					pendingWB = wb
					c.Post(func() {
						if !*alive || gen != samplePostGen {
							return
						}
						samplePending = false
						if atEndSig != nil && atEndSig.Peek() != ae {
							atEndSig.Set(ae)
						}
						if wrappedBottomSig != nil && math.Abs(wrappedBottomSig.Peek()-wb) > 0.5 {
							wrappedBottomSig.Set(wb)
						}
					})
				}
			}
		}

		ps := *paintState
		maskTrailing := ps.lineNumbers && st.hasTrailingEmptyLine()
		if len(st.view.LineBackgrounds) == 0 && ps.pulseLine < 0 && !maskTrailing {
			return
		}
		charW := codechrome.MeasureCharWidth(p, st.view.Font)
		gutterW := float32(4)
		if ps.lineNumbers {
			gutterW = codechrome.GutterWidth(charW, st.lines)
		}
		if !(gutterW > 0) {
			return
		}
		lh := codechrome.LineHeight(st.view.Font, st.view.LineHeight, p.Scale())
		firstVis, lastVis := st.view.VisibleLines()
		firstVis, lastVis, ok := codeblockcore.ClampVisibleLines(firstVis, lastVis, st.lines)
		if !ok {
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

		scrollY := st.view.ScrollY()
		if st.wrap && wrapCache != nil {
			key := wrapMetricsKey{
				sourceRev:  st.revision,
				width:      quantizeWidth(r.W),
				fontSize:   st.view.Font.Size,
				lineHeight: st.view.LineHeight,
				scale:      p.Scale(),
				firstVis:   firstVis,
				lastVis:    lastVis,
			}
			wrapCache.requestSample(c, view, st, alive, key, needsWB, wrappedBottomSig, atEndSig, true)
		}
		bgs := st.view.LineBackgrounds
		for _, strip := range strips[:stripCount] {
			stripTop, stripBot := strip[0], strip[1]
			p.Clip(ui.Rect{X: r.X, Y: r.Y + stripTop, W: clipW, H: stripBot - stripTop}, 0, func() {
				for line := firstVis; line <= lastVis; line++ {
					rowBg := bg
					hasStatic := false
					hasPulse := line == ps.pulseLine
					for idx, b := range bgs {
						if line < b.First || line > b.Last {
							continue
						}
						bc := resolveCol(b.Color)
						if isWideColor(bc) || isWideColor(rowBg) {
							rowBg = theme.Composite(bc, rowBg)
						} else {
							rowBg = fromCoreRGBA(codeblockcore.Composite(toCoreRGBA(bc), toCoreRGBA(rowBg)))
						}
						hasStatic = hasStatic || idx < st.staticBgCount
					}
					hideTrailingNumber := maskTrailing && line == st.lines-1
					if !hasStatic && !hasPulse && !hideTrailingNumber {
						continue
					}
					y0 := float32(wrapCache.lineTop(st, lh, line) - scrollY)
					y1 := float32(wrapCache.lineTop(st, lh, line+1) - scrollY)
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
