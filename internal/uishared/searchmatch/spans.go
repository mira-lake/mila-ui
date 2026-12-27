package searchmatch

import (
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SpanRange specifies a half-open byte range [Start, End) within text to
// highlight as a matched segment.
type SpanRange struct {
	Start int
	End   int
}

func isRestingRowFill(tok *theme.Tokens, fill s.Color) bool {
	return fill == tok.Surface.Canvas ||
		fill == tok.Surface.Base ||
		fill == tok.Surface.Subtle ||
		fill == tok.Surface.Inset
}

func isSelectionRowFill(tok *theme.Tokens, fill s.Color) bool {
	return fill == tok.Selection.Surface ||
		fill == tok.Selection.SurfaceHover ||
		fill == tok.Selection.SurfacePressed
}

func clearsContrast(ink s.Color, minRatio float64, bgs ...s.Color) bool {
	if ink.A == 0 {
		return false
	}
	for _, bg := range bgs {
		if bg.A != 0 && theme.ContrastRatio(ink, bg) < minRatio {
			return false
		}
	}
	return true
}

func minContrast(ink s.Color, bgs ...s.Color) float64 {
	worst := 22.0
	for _, bg := range bgs {
		if bg.A != 0 {
			if ratio := theme.ContrastRatio(ink, bg); ratio < worst {
				worst = ratio
			}
		}
	}
	return worst
}

func fitSpanInk(preferred, fallback s.Color, minRatio float64, bgs ...s.Color) s.Color {
	if clearsContrast(preferred, minRatio, bgs...) {
		return preferred
	}
	if clearsContrast(fallback, minRatio, bgs...) {
		return fallback
	}
	if len(bgs) == 0 {
		return s.Color{}
	}
	pole := theme.ContrastPole(bgs[0])
	if clearsContrast(pole, minRatio, bgs...) {
		return pole
	}
	alt := theme.ContrastPole(pole)
	if minContrast(alt, bgs...) > minContrast(pole, bgs...) {
		return alt
	}
	return pole
}

func collectHighlightBackdrops(tok *theme.Tokens, bg, rowFill s.Color) (bgs [4]s.Color, n int) {
	canvas := tok.Surface.Canvas
	raised := tok.Surface.Raised
	if raised.A == 0 {
		raised = canvas
	}
	add := func(row, host s.Color) {
		if row.A == 0 {
			return
		}
		eff := theme.Composite(bg, theme.Composite(row, host))
		for i := 0; i < n; i++ {
			if bgs[i] == eff {
				return
			}
		}
		bgs[n] = eff
		n++
	}
	add(rowFill, canvas)
	switch {
	case isRestingRowFill(tok, rowFill):
		add(tok.Surface.Hover, canvas)
		add(tok.Selection.SurfacePressed, canvas)
		add(tok.Selection.SurfacePressed, raised)
	case isSelectionRowFill(tok, rowFill):
		add(rowFill, raised)
		add(tok.Selection.SurfacePressed, canvas)
		add(tok.Selection.SurfacePressed, raised)
	}
	return bgs, n
}

func selectHighlightInk(tok *theme.Tokens, baseInk s.Color, bgs []s.Color) s.Color {
	if ms := tok.Selection.MatchSurface; ms.A == 255 && ms.R == ms.G && ms.G == ms.B {
		return fitSpanInk(tok.Selection.Text, tok.Text.Primary, theme.ContrastNormalText, bgs...)
	}
	if clearsContrast(tok.Status.Info.Text, theme.ContrastNormalText, bgs...) {
		return tok.Status.Info.Text
	}
	return fitSpanInk(baseInk, tok.Text.Primary, theme.ContrastNormalText, bgs...)
}

func resolveRangeHighlight(tok *theme.Tokens, baseInk, rowFill s.Color) (bg, ink s.Color) {
	if rowFill.A == 0 {
		rowFill = tok.Surface.Canvas
	}
	bg = tok.Selection.MatchSurface
	if bg.A == 0 {
		bg = tok.InlineWash(tok.Status.Info)
	}
	bgs, n := collectHighlightBackdrops(tok, bg, rowFill)
	ink = selectHighlightInk(tok, baseInk, bgs[:n])
	if clearsContrast(ink, theme.ContrastNormalText, bgs[:n]...) {
		return bg, ink
	}
	// If translucent MatchSurface over an elevated pressed selection backdrop
	// leaves even pure white/black below AA, dial down only the wash alpha to
	// the highest opacity that satisfies AA across all checked backdrops.
	if bg.A > 0 && bg.A < 255 {
		// Changing the foreground across multiple backdrops makes the
		// passing opacities non-monotonic.
		for a := bg.A; a > 0; a-- {
			candBg := theme.WithAlpha8(bg, a-1)
			candBgs, cn := collectHighlightBackdrops(tok, candBg, rowFill)
			candInk := selectHighlightInk(tok, baseInk, candBgs[:cn])
			if clearsContrast(candInk, theme.ContrastNormalText, candBgs[:cn]...) {
				return candBg, candInk
			}
		}
	}
	return bg, ink
}

func validByteBoundary(text string, idx int) bool {
	if idx < 0 || idx > len(text) {
		return false
	}
	return idx == len(text) || utf8.RuneStart(text[idx])
}

// SpansForRanges converts precomputed byte ranges within text into styled MyGo
// text spans with OLED-safe contrast checking against rowFill. Pass ranges in
// ascending Start order. Ranges starting before the previous accepted end
// are skipped, as are empty, out-of-bounds and mid-rune ranges.
func SpansForRanges(text string, ranges []SpanRange, tok theme.Tokens, baseInk, rowFill s.Color) []ui.Span {
	if text == "" {
		return nil
	}
	if tok.Text.Primary.A == 0 {
		tok = *theme.TokensPtrFor(nil)
	}
	if baseInk.A == 0 {
		baseInk = tok.Text.Primary
	}
	baseStyle := s.TextColor(baseInk)
	if len(ranges) == 0 {
		return []ui.Span{{Text: text, Style: baseStyle}}
	}

	matchBg, matchInk := resolveRangeHighlight(&tok, baseInk, rowFill)
	matchStyle := s.Of(
		s.Background(matchBg),
		s.Radius(tok.Radius.Micro),
		s.TextColor(matchInk),
		s.FontWeight(s.Semibold),
	)

	spans := make([]ui.Span, 0, len(ranges)*2+1)
	at := 0
	for _, r := range ranges {
		if r.Start < at || r.End <= r.Start || r.End > len(text) {
			continue
		}
		if !validByteBoundary(text, r.Start) || !validByteBoundary(text, r.End) {
			continue
		}
		if r.Start > at {
			spans = append(spans, ui.Span{Text: text[at:r.Start], Style: baseStyle})
		}
		spans = append(spans, ui.Span{Text: text[r.Start:r.End], Style: matchStyle})
		at = r.End
	}
	if at < len(text) {
		spans = append(spans, ui.Span{Text: text[at:], Style: baseStyle})
	}
	return spans
}
