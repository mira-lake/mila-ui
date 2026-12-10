package codeblock

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// Locate-pulse fade and reduced-motion hold durations for transient line arrival emphasis.
	locatePulseFadeDuration        = 900 * time.Millisecond
	locatePulseReducedHoldDuration = 900 * time.Millisecond
)

func advanceLocatePulse(c *ui.Context, s *State, hidden, reduceMotion bool) float32 {
	if !s.pulseActive {
		return 0
	}
	if hidden || c.WindowHidden() || s.pulseLine < 0 || s.pulseLine >= s.lines {
		s.clearPulse()
		return 0
	}
	now := c.Now()
	if s.pulsePending || s.pulseStarted.IsZero() {
		s.pulsePending = false
		s.pulseStarted = now
	}
	elapsed := max(time.Duration(0), now.Sub(s.pulseStarted))
	reduced := motion.Reduced(c, reduceMotion)
	hold := theme.DurationSlow
	fade := locatePulseFadeDuration
	peak := float32(1.0)
	if reduced {
		hold = locatePulseReducedHoldDuration
		fade = theme.DurationSlow
		peak = 0.65
	}
	total := hold + fade
	if elapsed >= total {
		s.clearPulse()
		return 0
	}
	if elapsed < hold {
		c.After(hold - elapsed)
		return peak
	}
	u := float32(elapsed-hold) / float32(fade)
	rem := 1 - u
	motion.RequestContextFrame(c)
	if reduced {
		return peak * rem
	}
	return peak * rem * rem
}

func paintCodeBlockGutterHighlights(services ui.Services, view ui.Element, s *State, bg, fallbackInk, numInk, railColor, pulseBase ui.Color, pulseLine int, pulseStrength float32, panels codechrome.PanelParts) {
	view.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		if s.pendingScrollLine > 0 {
			idx := min(max(s.pendingScrollLine, 1)-1, s.lines-1)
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
		if lastVis >= s.lines {
			lastVis = s.lines - 1
		}
		if firstVis < 0 {
			firstVis = 0
		}
		clipW := min(gutterW, r.W)
		panelRect := panels.PanelBounds()
		panelOverlap := panelRect.H > 0 && panelRect.X < r.X+clipW && panelRect.X+panelRect.W > r.X
		var stripBuf [2][2]float32
		strips := stripBuf[:0]
		if panelOverlap {
			panelTop := max(float32(0), panelRect.Y-r.Y)
			panelBottom := min(r.H, panelRect.Y+panelRect.H-r.Y)
			if panelTop > 0 {
				strips = append(strips, [2]float32{0, panelTop})
			}
			if panelBottom < r.H {
				strips = append(strips, [2]float32{panelBottom, r.H})
			}
		} else {
			strips = append(strips, [2]float32{0, r.H})
		}
		if len(strips) == 0 {
			return
		}
		scrollY := s.view.ScrollY()
		bgs := s.view.LineBackgrounds
		for _, strip := range strips {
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
						rowBg = theme.Composite(b.Color, rowBg)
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
					ink := numInk
					if theme.ContrastRatio(ink, rowBg) < theme.ContrastNormalText {
						ink = fallbackInk
					}
					if theme.ContrastRatio(ink, rowBg) < theme.ContrastNormalText {
						ink = codeContrastInk(rowBg)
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
	resolved := *syntax
	defaults := editor.DefaultTheme(face)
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

// Use the resolved opaque color so overlapping static ranges cannot accumulate
// opacity. The pulse is evaluated on the static face when their ranges overlap.
func paintedCodeWash(syntax *editor.Theme, wash, base ui.Color) ui.Color {
	wash = capCodeWash(syntax, wash, base)
	if wash.A == 0 {
		return ui.Transparent
	}
	return theme.Composite(wash, base)
}

func capCodeWash(syntax *editor.Theme, wash, base ui.Color) ui.Color {
	for wash.A > 0 {
		if codeWashReadable(syntax, theme.Composite(wash, base)) {
			return wash
		}
		wash = theme.WithAlpha8(wash, wash.A-1)
	}
	return wash
}

func codeWashReadable(syntax *editor.Theme, bg ui.Color) bool {
	over := syntax.ActiveLine
	return codePaletteReadable(syntax, bg) && (over.A == 0 || codePaletteReadable(syntax, theme.Composite(over, bg)))
}

type locatePulseColors struct {
	cap    ui.Color
	colors [256]ui.Color
}

func newLocatePulseColors(syntax *editor.Theme, wash, base ui.Color) *locatePulseColors {
	pulse := &locatePulseColors{cap: theme.WithAlpha8(wash, 0)}
	var lastReadable ui.Color
	for alpha := 1; alpha <= int(wash.A); alpha++ {
		washAtAlpha := theme.WithAlpha8(wash, uint8(alpha))
		bg := theme.Composite(washAtAlpha, base)
		if codeWashReadable(syntax, bg) {
			pulse.cap = washAtAlpha
			lastReadable = bg
		}
		// Match capCodeWash's downward search for every quantized alpha.
		pulse.colors[alpha] = lastReadable
	}
	return pulse
}

func codePaletteReadable(syntax *editor.Theme, bg ui.Color) bool {
	passes := func(ink ui.Color) bool { return theme.ContrastRatio(ink, bg) >= theme.ContrastNormalText }
	if !passes(syntax.LineNumber) || !passes(syntax.ActiveLineNumber) || !passes(syntax.Text) {
		return false
	}
	for _, token := range syntax.Tokens {
		if token.Color.A != 0 && !passes(token.Color) {
			return false
		}
	}
	return true
}

func updateCodeHighlights(c *ui.Context, s *State, o Options, tok theme.Tokens, style CodeStyle, contrastSyntax *editor.Theme) (pulseBase ui.Color, pulseLine int, pulseStrength float32) {
	shade := tok.Accent.Blue.SurfacePressed
	markLines := len(o.Highlights) > 0 && o.Theme == nil && style == CodeStyleMila &&
		o.ColorMode != CodeColorDark && o.ColorMode != CodeColorLight && tok.Traits.FlatRestingSurfaces
	if tok.Traits.FlatRestingSurfaces {
		shade = tok.Selection.TextSurface
		if markLines {
			shade = tok.Focus.Ring
		}
	}
	pulseStrength = advanceLocatePulse(c, s, o.Collapsible && s.Collapsed, o.ReduceMotion)
	if (len(o.Highlights) > 0 || pulseStrength > 0) && s.highlightPalette != *contrastSyntax {
		s.highlightPalette = *contrastSyntax
		s.highlightWash = ui.Transparent
		s.locatePulse = nil
	}
	if !markLines && len(o.Highlights) > 0 {
		if s.highlightWash != shade {
			s.highlightWash = shade
			s.highlightBackdrop = paintedCodeWash(contrastSyntax, shade, contrastSyntax.Background)
		}
		shade = s.highlightBackdrop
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
	if pulseStrength > 0 && s.pulseLine >= 0 && s.pulseLine < s.lines {
		pulseLine = s.pulseLine
		base := contrastSyntax.Background
		if !markLines && shade.A != 0 {
			for _, r := range o.Highlights {
				if r.First > 0 && r.Last >= r.First && pulseLine+1 >= r.First && pulseLine+1 <= r.Last {
					base = shade
					break
				}
			}
		}
		wash := theme.WithAlpha8(pulseBase, pulseWash.A)
		if s.locatePulse == nil || s.locateWash != wash || s.locateBackdrop != base {
			s.locateWash, s.locateBackdrop = wash, base
			s.locatePulse = newLocatePulseColors(contrastSyntax, wash, base)
		}
		pulseColor = s.locatePulse.colors[s.locatePulse.cap.Alpha(pulseStrength).A]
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
			if r.First > 0 && r.Last >= r.First && r.First <= s.lines {
				first, last := r.First-1, min(r.Last, s.lines)-1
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
