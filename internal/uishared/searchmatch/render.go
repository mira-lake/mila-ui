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
// semantic theme defaults (tok.Typography.Label, weight 400, ModeTokens,
// single-line ellipsis).
type Options struct {
	Mode            MatchMode
	Font            string
	Size            float32
	Weight          int
	MatchWeight     int
	Color           ui.Color
	MatchColor      ui.Color
	MatchBackground ui.Color
	Style           HighlightStyle
	// Wrap allows multi-line wrapping; when false (the default), text always
	// renders on a single ellipsized line regardless of MaxLines. When Wrap is
	// true and MaxLines > 0, text clamps to MaxLines with an ellipsis.
	Wrap       bool
	MaxLines   int
	LineHeight float32
	Features   string
}

type resolvedStyle struct {
	font        string
	size        float32
	weight      int
	matchWeight int
	baseColor   ui.Color
	matchColor  ui.Color
	matchBg     ui.Color
	radius      float32
	features    string
}

func resolveStyle(c *ui.Context, o Options) resolvedStyle {
	tok := theme.TokensOf(c)
	size := o.Size
	if !(size > 0) {
		size = tok.Typography.Label
	}
	weight := o.Weight
	if weight <= 0 {
		weight = 400
	}
	matchWeight := o.MatchWeight
	if matchWeight <= 0 {
		if weight >= 600 {
			matchWeight = 700
		} else {
			matchWeight = 600
		}
	}
	baseColor := o.Color
	if baseColor.A == 0 {
		baseColor = tok.Text.Primary
	}
	matchColor := o.MatchColor
	if matchColor.A == 0 {
		matchColor = tok.Text.Primary
	}
	var matchBg ui.Color
	if o.Style != HighlightWeightOnly {
		matchBg = o.MatchBackground
		if matchBg.A == 0 {
			matchBg = tok.Selection.Surface
		}
	}
	return resolvedStyle{
		font:        o.Font,
		size:        size,
		weight:      weight,
		matchWeight: matchWeight,
		baseColor:   baseColor,
		matchColor:  matchColor,
		matchBg:     matchBg,
		radius:      tok.Radius.Micro,
		features:    o.Features,
	}
}

func assembleSpans(text string, segments []Span, st resolvedStyle) []ui.Span {
	spans := make([]ui.Span, 0, len(segments))
	for _, seg := range segments {
		sp := ui.Span{
			Text:     text[seg.Start:seg.End],
			Font:     st.font,
			Size:     st.size,
			Weight:   st.weight,
			Color:    st.baseColor,
			Features: st.features,
		}
		if seg.Matched {
			sp.Weight = st.matchWeight
			sp.Color = st.matchColor
			if st.matchBg.A != 0 {
				sp.Background = st.matchBg
				sp.Radius = st.radius
			}
		}
		spans = append(spans, sp)
	}
	return spans
}

// BuildSpans converts text and query into styled MyGo RichText spans using
// semantic theme tokens and o.Mode.
func BuildSpans(c *ui.Context, text, query string, o Options) []ui.Span {
	return BuildSpansWithQuery(c, text, Compile(query, o.Mode), o)
}

// BuildSpansWithQuery converts text and a pre-compiled Query into styled MyGo
// RichText spans using semantic theme tokens.
func BuildSpansWithQuery(c *ui.Context, text string, q Query, o Options) []ui.Span {
	segments := q.Spans(text)
	if len(segments) == 0 {
		return nil
	}
	return assembleSpans(text, segments, resolveStyle(c, o))
}

// Text renders text with restrained inline highlighting for query using o.Mode.
// When query is empty or matches nothing, it emits a plain ui.Text with
// identical typography and wrapping configuration.
func Text(c *ui.Context, text, query string, o Options) ui.Element {
	return TextWithQuery(c, text, Compile(query, o.Mode), o)
}

// TextWithQuery renders text with restrained inline highlighting for a
// pre-compiled Query so filtering and rendering share identical match rules.
func TextWithQuery(c *ui.Context, text string, q Query, o Options) ui.Element {
	st := resolveStyle(c, o)
	segments := q.Spans(text)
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
		if st.font != "" {
			el.Font(st.font)
		}
		el.FontSize(st.size).FontWeight(st.weight).TextColor(st.baseColor)
		if st.features != "" {
			el.FontFeatures(st.features)
		}
	} else {
		el = ui.RichText(c, assembleSpans(text, segments, st)...)
	}

	el.MinWidth(0)
	if o.LineHeight > 0 {
		el.LineHeight(o.LineHeight)
	}
	if !o.Wrap {
		el.SingleLine().Ellipsis("…")
	} else if o.MaxLines > 0 {
		el.MaxLines(o.MaxLines).Ellipsis("…")
	}
	return el
}
