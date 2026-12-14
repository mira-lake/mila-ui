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

func fitSpanInk(preferred, bg s.Color, minRatio float64, fallback s.Color) s.Color {
	if preferred.A != 0 && theme.ContrastRatio(preferred, bg) >= minRatio {
		return preferred
	}
	if fallback.A != 0 && theme.ContrastRatio(fallback, bg) >= minRatio {
		return fallback
	}
	return theme.ContrastPole(bg)
}

func resolveRangeHighlight(tok theme.Tokens, baseInk, rowFill s.Color) (bg, ink s.Color) {
	if rowFill.A == 0 {
		rowFill = tok.Surface.Canvas
	}
	match := tok.Status.Info
	bg = match.SurfaceHover
	switch {
	case tok.Mode == theme.AppearanceLight:
		bg = match.SurfacePressed
	case tok.Traits.FlatRestingSurfaces:
		bg = tok.Surface.Canvas.Mix(match.Mark, 0.32)
	}
	effectiveBg := theme.Composite(bg, rowFill)
	ink = match.Text
	if ink.A == 0 || theme.ContrastRatio(ink, effectiveBg) < theme.ContrastNormalText {
		ink = fitSpanInk(baseInk, effectiveBg, theme.ContrastNormalText, tok.Text.Primary)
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
// text spans with OLED-safe contrast checking against rowFill. Out-of-bounds,
// empty, overlapping, or mid-rune ranges are skipped safely.
func SpansForRanges(text string, ranges []SpanRange, tok theme.Tokens, baseInk, rowFill s.Color) []ui.Span {
	if text == "" {
		return nil
	}
	if tok.Text.Primary.A == 0 {
		tok = *theme.Resolve(theme.AppearanceLight, false)
	}
	if baseInk.A == 0 {
		baseInk = tok.Text.Primary
	}
	baseStyle := s.TextColor(baseInk)
	if len(ranges) == 0 {
		return []ui.Span{{Text: text, Style: baseStyle}}
	}

	matchBg, matchInk := resolveRangeHighlight(tok, baseInk, rowFill)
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
	if len(spans) == 0 {
		return []ui.Span{{Text: text, Style: baseStyle}}
	}
	return spans
}
