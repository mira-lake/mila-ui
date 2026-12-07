package searchmatch

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// HighlightStyle controls how matched segments are visually emphasized.
type HighlightStyle uint8

const (
	// HighlightDefault emphasizes matches with Text.Primary, semi-bold weight,
	// and a subtle Selection.Surface backing pill.
	HighlightDefault HighlightStyle = iota
	// HighlightWeightOnly emphasizes matches with foreground color and
	// semi-bold weight without adding a background fill (useful inside rows
	// that already carry a selection surface or compact monospace paths).
	HighlightWeightOnly
)

// Options configures inline search-match text rendering. Zero values inherit
// semantic theme defaults (tok.Typography.Label, weight 400, single-line
// ellipsis).
type Options struct {
	Font            string
	Size            float32
	Weight          int
	MatchWeight     int
	Color           ui.Color
	MatchColor      ui.Color
	MatchBackground ui.Color
	Style           HighlightStyle
	// Wrap allows multi-line wrapping; false renders a single ellipsized line.
	Wrap       bool
	MaxLines   int
	LineHeight float32
	Features   string
}

func resolveOptions(c *ui.Context, o Options) (tok theme.Tokens, font string, size float32, weight, matchWeight int, baseColor, matchColor, matchBg ui.Color) {
	tok = theme.TokensOf(c)
	font = o.Font
	size = o.Size
	if !(size > 0) {
		size = tok.Typography.Label
	}
	weight = o.Weight
	if weight <= 0 {
		weight = 400
	}
	matchWeight = o.MatchWeight
	if matchWeight <= 0 {
		if weight >= 600 {
			matchWeight = 700
		} else {
			matchWeight = 600
		}
	}
	baseColor = o.Color
	if baseColor.A == 0 {
		baseColor = tok.Text.Primary
	}
	matchColor = o.MatchColor
	if matchColor.A == 0 {
		matchColor = tok.Text.Primary
	}
	if o.Style != HighlightWeightOnly {
		matchBg = o.MatchBackground
		if matchBg.A == 0 {
			matchBg = tok.Selection.Surface
		}
	}
	return tok, font, size, weight, matchWeight, baseColor, matchColor, matchBg
}

// BuildSpans converts text and query into styled MyGo RichText spans using
// semantic theme tokens.
func BuildSpans(c *ui.Context, text, query string, o Options) []ui.Span {
	segments := MatchSpans(text, query)
	if len(segments) == 0 {
		return nil
	}
	tok, font, size, weight, matchWeight, baseColor, matchColor, matchBg := resolveOptions(c, o)
	radius := min(tok.Radius.Micro, float32(2))
	spans := make([]ui.Span, 0, len(segments))
	for _, seg := range segments {
		sp := ui.Span{
			Text:     text[seg.Start:seg.End],
			Font:     font,
			Size:     size,
			Weight:   weight,
			Color:    baseColor,
			Features: o.Features,
		}
		if seg.Matched {
			sp.Weight = matchWeight
			sp.Color = matchColor
			if matchBg.A != 0 {
				sp.Background = matchBg
				sp.Radius = radius
			}
		}
		spans = append(spans, sp)
	}
	return spans
}

// Text renders text with restrained inline highlighting for any tokens in
// query that match case-insensitively. When query is empty or matches nothing,
// it emits a plain ui.Text with identical typography and wrapping configuration.
func Text(c *ui.Context, text, query string, o Options) ui.Element {
	tok, font, size, weight, matchWeight, baseColor, matchColor, matchBg := resolveOptions(c, o)
	segments := MatchSpans(text, query)
	hasMatch := false
	for _, seg := range segments {
		if seg.Matched {
			hasMatch = true
			break
		}
	}

	var el ui.Element
	if !hasMatch {
		el = ui.Text(c, text)
		if font != "" {
			el.Font(font)
		}
		el.FontSize(size).FontWeight(weight).TextColor(baseColor)
		if o.Features != "" {
			el.FontFeatures(o.Features)
		}
	} else {
		radius := min(tok.Radius.Micro, float32(2))
		spans := make([]ui.Span, 0, len(segments))
		for _, seg := range segments {
			sp := ui.Span{
				Text:     text[seg.Start:seg.End],
				Font:     font,
				Size:     size,
				Weight:   weight,
				Color:    baseColor,
				Features: o.Features,
			}
			if seg.Matched {
				sp.Weight = matchWeight
				sp.Color = matchColor
				if matchBg.A != 0 {
					sp.Background = matchBg
					sp.Radius = radius
				}
			}
			spans = append(spans, sp)
		}
		el = ui.RichText(c, spans...)
	}

	el.MinWidth(0)
	if o.LineHeight > 0 {
		el.LineHeight(o.LineHeight)
	}
	if o.MaxLines > 1 {
		el.MaxLines(o.MaxLines).Ellipsis("…")
	} else if !o.Wrap {
		el.SingleLine().Ellipsis("…")
	}
	return el
}
