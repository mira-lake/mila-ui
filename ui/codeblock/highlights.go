package codeblock

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// Locate-pulse fade and reduced-motion hold durations for transient line arrival emphasis.
	locatePulseFadeDuration        = 900 * time.Millisecond
	locatePulseReducedHoldDuration = 900 * time.Millisecond
)

type highlightPaletteKey struct {
	background       ui.Color
	text             ui.Color
	lineNumber       ui.Color
	activeLineNumber ui.Color
	activeLine       ui.Color
	tokens           [codeblockcore.TokenCount]ui.Color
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
	cap    ui.Color
	colors [256]ui.Color
}

func (p *wideLocatePulseColors) rebuild(syntax *editor.Theme, wash, base ui.Color) {
	p.cap = theme.WithAlpha8(wash, 0)
	p.colors = [256]ui.Color{}
	var lastReadable ui.Color
	for alpha := 1; alpha <= int(wash.A); alpha++ {
		washAtAlpha := theme.WithAlpha8(wash, uint8(alpha))
		bg := theme.Composite(washAtAlpha, base)
		if codeWashReadableNative(syntax, bg) {
			p.cap = washAtAlpha
			lastReadable = bg
		}
		// Match capCodeWash's downward search for every quantized alpha.
		p.colors[alpha] = lastReadable
	}
}

func paintedCodeWashNative(syntax *editor.Theme, wash, base ui.Color) ui.Color {
	wash = capCodeWashNative(syntax, wash, base)
	if wash.A == 0 {
		return ui.Transparent
	}
	return theme.Composite(wash, base)
}

func capCodeWashNative(syntax *editor.Theme, wash, base ui.Color) ui.Color {
	for wash.A > 0 {
		if codeWashReadableNative(syntax, theme.Composite(wash, base)) {
			return wash
		}
		wash = theme.WithAlpha8(wash, wash.A-1)
	}
	return wash
}

func codeWashReadableNative(syntax *editor.Theme, bg ui.Color) bool {
	over := syntax.ActiveLine
	return codePaletteReadableNative(syntax, bg) && (over.A == 0 || codePaletteReadableNative(syntax, theme.Composite(over, bg)))
}

func codePaletteReadableNative(syntax *editor.Theme, bg ui.Color) bool {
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

func advanceLocatePulse(c *ui.Context, s *State, hidden, reduceMotion bool) codeblockcore.PulseStep {
	if !s.pulse.Active() {
		return codeblockcore.PulseStep{Line: -1}
	}
	step := s.pulse.Advance(c.Now(), s.lines, hidden || c.WindowHidden(), motion.Reduced(c, reduceMotion), codeblockcore.PulseTiming{
		Hold:        theme.DurationSlow,
		Fade:        locatePulseFadeDuration,
		ReducedHold: locatePulseReducedHoldDuration,
		ReducedFade: theme.DurationSlow,
	})
	if step.WakeAfter > 0 {
		c.After(step.WakeAfter)
	} else if step.NeedsFrame {
		motion.RequestContextFrame(c)
	}
	return step
}

func paintCodeBlockGutterHighlights(services ui.Services, view ui.Element, s *State, bg, fallbackInk, numInk, railColor, pulseBase ui.Color, pulseLine int, pulseStrength float32, panels codechrome.PanelParts) {
	view.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		if s.pendingScrollLine > 0 {
			idx := codeblockcore.ClampLineIndex(s.pendingScrollLine, s.lines)
			prevY := s.view.ScrollY()
			s.applyUpperThirdScroll(idx, float64(r.H))
			s.pendingScrollLine = 0
			s.restoreReadingScroll = false
			if math.Abs(s.view.ScrollY()-prevY) > 0.5 {
				services.Invalidate()
				return
			}
		}
		maskTrailing := s.LineNumbers && s.hasTrailingEmptyLine()
		if len(s.view.LineBackgrounds) == 0 && pulseLine < 0 && !maskTrailing {
			return
		}
		charW := codechrome.MeasureCharWidth(p, s.view.Font)
		gutterW := float32(4)
		if s.LineNumbers {
			gutterW = codechrome.GutterWidth(charW, s.lines)
		}
		if !(gutterW > 0) {
			return
		}
		lh := codechrome.LineHeight(s.view.Font, s.view.LineHeight, p.Scale())
		firstVis, lastVis := s.view.VisibleLines()
		firstVis, lastVis, ok := codeblockcore.ClampVisibleLines(firstVis, lastVis, s.lines)
		if !ok {
			return
		}
		clipW := min(gutterW, r.W)
		panelRect := panels.PanelBounds()
		strips, stripCount := codeblockcore.GutterClipStrips(r.X, r.Y, r.H, clipW, panelRect.X, panelRect.Y, panelRect.W, panelRect.H)
		if stripCount == 0 {
			return
		}
		scrollY := s.view.ScrollY()
		bgs := s.view.LineBackgrounds
		for _, strip := range strips[:stripCount] {
			stripTop, stripBot := strip[0], strip[1]
			p.Clip(ui.Rect{X: r.X, Y: r.Y + stripTop, W: clipW, H: stripBot - stripTop}, 0, func() {
				for line := firstVis; line <= lastVis; line++ {
					rowBg := bg
					hasStatic := false
					hasPulse := line == pulseLine
					for idx, b := range bgs {
						if line < b.First || line > b.Last {
							continue
						}
						if isWideColor(b.Color) || isWideColor(rowBg) {
							rowBg = theme.Composite(b.Color, rowBg)
						} else {
							rowBg = fromCoreRGBA(codeblockcore.Composite(toCoreRGBA(b.Color), toCoreRGBA(rowBg)))
						}
						hasStatic = hasStatic || idx < s.staticBgCount
					}
					hideTrailingNumber := maskTrailing && line == s.lines-1
					if !hasStatic && !hasPulse && !hideTrailingNumber {
						continue
					}
					y0 := float32(s.view.LineTop(line) - scrollY)
					y1 := float32(s.view.LineTop(line+1) - scrollY)
					cy0 := max(stripTop, y0)
					cy1 := min(stripBot, y1)
					if cy1 <= cy0 {
						continue
					}
					if s.LineNumbers {
						p.Fill(ui.Rect{X: r.X, Y: r.Y + cy0, W: clipW, H: cy1 - cy0}, rowBg, 0)
					}
					if hasStatic {
						p.Fill(ui.Rect{X: r.X, Y: r.Y + cy0, W: 2, H: cy1 - cy0}, railColor, 0)
					}
					if hasPulse {
						x := r.X
						if hasStatic {
							x += 2
						}
						p.Fill(ui.Rect{X: x, Y: r.Y + cy0, W: 2, H: cy1 - cy0}, pulseBase.Alpha(pulseStrength), 0)
					}
					if s.LineNumbers && len(s.view.GutterMarks) > 0 {
						d := lh * 0.45
						for _, m := range s.view.GutterMarks {
							if m.Line == line {
								p.Fill(ui.Rect{X: r.X + 3, Y: r.Y + y0 + (lh-d)/2, W: d, H: d}, m.Color, d/2)
							}
						}
					}
					if !s.LineNumbers || hideTrailingNumber {
						continue
					}
					var ink ui.Color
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
					codechrome.PaintGutterNumber(p, r.X, gutterW, charW, r.Y+y0, lh, s.view.Font, line+1, ink)
				}
			})
		}
	})
}

// Match the editor's zero-value inheritance when evaluating a caller-owned
// palette. The editor still receives the original palette.
func codeHighlightPalette(face *ui.Theme, syntax *editor.Theme, host ui.Color) editor.Theme {
	defaults := editor.DefaultTheme(face)
	resolved := *syntax
	if !editorPaletteHasWide(syntax) && !editorPaletteHasWide(defaults) && !isWideColor(host) {
		core := codeblockcore.ResolveHighlightPalette(syntaxToCore(syntax), syntaxToCore(defaults), toCoreRGBA(host))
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
	if resolved.Background == (ui.Color{}) {
		resolved.Background = defaults.Background
	}
	resolved.Background = theme.Composite(resolved.Background, host)
	if resolved.Text == (ui.Color{}) {
		resolved.Text = defaults.Text
	}
	if resolved.LineNumber == (ui.Color{}) {
		resolved.LineNumber = defaults.LineNumber
	}
	if resolved.ActiveLineNumber == (ui.Color{}) {
		resolved.ActiveLineNumber = defaults.ActiveLineNumber
	}
	if resolved.ActiveLine == (ui.Color{}) {
		resolved.ActiveLine = defaults.ActiveLine
	}
	for kind := range resolved.Tokens {
		if resolved.Tokens[kind].Color == (ui.Color{}) {
			resolved.Tokens[kind].Color = defaults.Tokens[kind].Color
		}
	}
	return resolved
}

func updateCodeHighlights(c *ui.Context, s *State, o Options, tok theme.Tokens, style CodeStyle, contrastSyntax *editor.Theme) (pulseBase ui.Color, pulseLine int, pulseStrength float32) {
	shade := tok.Accent.Blue.SurfacePressed
	markLines := codeblockcore.UseGutterMarks(len(o.Highlights) > 0, o.Theme != nil, codeblockcore.Style(style), codeblockcore.ColorMode(o.ColorMode), tok.Traits.FlatRestingSurfaces)
	if tok.Traits.FlatRestingSurfaces {
		shade = tok.Selection.TextSurface
		if markLines {
			shade = tok.Focus.Ring
		}
	}
	step := advanceLocatePulse(c, s, o.Collapsible && s.Collapsed, o.ReduceMotion)
	pulseStrength = step.Strength
	if len(o.Highlights) > 0 || pulseStrength > 0 {
		paletteKey := makeHighlightPaletteKey(contrastSyntax)
		if !s.highlightNativeValid || s.highlightNativePalette != paletteKey {
			s.highlightNativePalette = paletteKey
			s.highlightNativeValid = true
			s.highlightNativeWash = ui.Transparent
			s.highlightNativeBackdrop = ui.Transparent
			s.locateNativeValid = false
			coreSyntax := syntaxToCore(contrastSyntax)
			s.highlightCache.SyncPalette(&coreSyntax)
		}
	}
	if !markLines && len(o.Highlights) > 0 {
		if isWideColor(shade) || isWideColor(contrastSyntax.Background) {
			if s.highlightNativeWash != shade {
				s.highlightNativeWash = shade
				s.highlightNativeBackdrop = paintedCodeWashNative(contrastSyntax, shade, contrastSyntax.Background)
			}
			shade = s.highlightNativeBackdrop
		} else {
			shade = fromCoreRGBA(s.highlightCache.ResolveStaticWash(toCoreRGBA(shade)))
		}
	}
	pulseBase = tok.Accent.Blue.Mark
	pulseWash := tok.Accent.Blue.SurfacePressed
	switch {
	case tok.Mode == theme.AppearanceLight:
		pulseWash = tok.Selection.SurfacePressed
	case tok.Traits.FlatRestingSurfaces:
		pulseBase, pulseWash = tok.Focus.Ring, tok.Selection.TextSurface
	}
	var pulseColor ui.Color
	pulseLine = -1
	if pulseStrength > 0 && step.Line >= 0 && step.Line < s.lines {
		pulseLine = step.Line
		base := contrastSyntax.Background
		if !markLines && shade.A != 0 {
			for _, r := range o.Highlights {
				if codeblockcore.RangeContainsLine(r.First, r.Last, pulseLine) {
					base = shade
					break
				}
			}
		}
		if isWideColor(pulseBase) || isWideColor(base) {
			wash := theme.WithAlpha8(pulseBase, pulseWash.A)
			if !s.locateNativeValid || s.locateNativePulse == nil || s.locateNativeWash != wash || s.locateNativeBackdrop != base {
				s.locateNativeWash, s.locateNativeBackdrop = wash, base
				if s.locateNativePulse == nil {
					s.locateNativePulse = &wideLocatePulseColors{}
				}
				s.locateNativePulse.rebuild(contrastSyntax, wash, base)
				s.locateNativeValid = true
			}
			pulseColor = s.locateNativePulse.colors[s.locateNativePulse.cap.Alpha(pulseStrength).A]
		} else {
			pulseColor = fromCoreRGBA(s.highlightCache.ResolvePulseColor(toCoreRGBA(pulseBase), pulseWash.A, toCoreRGBA(base), pulseStrength))
		}
	}
	staticChanged := !slices.Equal(s.highlights, o.Highlights) || s.highlightLines != s.lines || s.highlightColor != shade || s.highlightMarks != markLines
	if staticChanged {
		s.highlights, s.highlightLines, s.highlightColor = slices.Clone(o.Highlights), s.lines, shade
		s.view.LineBackgrounds = s.view.LineBackgrounds[:0]
		if markLines || s.highlightMarks {
			s.view.GutterMarks = s.view.GutterMarks[:0]
		}
		s.highlightMarks = markLines
		for _, r := range o.Highlights {
			if first, last, ok := codeblockcore.ClampLineRange(r.First, r.Last, s.lines); ok {
				if markLines {
					for line := first; line <= last; line++ {
						s.view.GutterMarks = append(s.view.GutterMarks, editor.GutterMark{Line: line, Color: shade})
					}
				} else {
					s.view.LineBackgrounds = append(s.view.LineBackgrounds, editor.LineBackground{First: first, Last: last, Color: shade})
				}
			}
		}
		s.staticBgCount = len(s.view.LineBackgrounds)
	}
	if staticChanged || s.highlightPulseLine != pulseLine || s.highlightPulseColor != pulseColor {
		s.highlightPulseLine, s.highlightPulseColor = pulseLine, pulseColor
		if s.staticBgCount > len(s.view.LineBackgrounds) {
			s.staticBgCount = len(s.view.LineBackgrounds)
		}
		s.view.LineBackgrounds = s.view.LineBackgrounds[:s.staticBgCount]
		if pulseColor.A > 0 && pulseLine >= 0 && pulseLine < s.lines {
			s.view.LineBackgrounds = append(s.view.LineBackgrounds, editor.LineBackground{First: pulseLine, Last: pulseLine, Color: pulseColor})
		}
	}
	return pulseBase, pulseLine, pulseStrength
}
