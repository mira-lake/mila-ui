package searchmatch

import (
	s "github.com/egoist/mygo/style"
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
// semantic theme defaults (tok.Typography.Label, s.Regular,
// single-line ellipsis).
type Options struct {
	// Deprecated: Compile determines the match mode. This field has no effect.
	Mode            MatchMode
	Font            string
	Size            float32
	Weight          s.Weight
	MatchWeight     s.Weight
	Color           s.Color
	MatchColor      s.Color
	MatchBackground s.Color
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
	weight      s.Weight
	matchWeight s.Weight
	baseColor   s.Color
	matchColor  s.Color
	matchBg     s.Color
	radius      float32
	features    string
}

func resolveStyle(tok *theme.Tokens, o Options) resolvedStyle {
	if tok == nil {
		tok = theme.TokensPtrFor(nil)
	}
	size := o.Size
	if !(size > 0) {
		size = tok.Typography.Label
	}
	weight := o.Weight
	if weight <= 0 {
		weight = s.Regular
	}
	matchWeight := o.MatchWeight
	if matchWeight <= 0 {
		if weight >= s.Semibold {
			matchWeight = s.Bold
		} else {
			matchWeight = s.Semibold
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
	var matchBg s.Color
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

func spanBaseAttr(st resolvedStyle) s.Attr {
	var attrs [5]s.Attr
	n := 0
	if st.font != "" {
		attrs[n] = s.Font(st.font)
		n++
	}
	attrs[n] = s.FontSize(st.size)
	n++
	attrs[n] = s.FontWeight(st.weight)
	n++
	attrs[n] = s.TextColor(st.baseColor)
	n++
	if st.features != "" {
		attrs[n] = s.FontFeatures(st.features)
		n++
	}
	return s.Of(attrs[:n]...)
}

func spanMatchAttr(st resolvedStyle) s.Attr {
	var attrs [7]s.Attr
	n := 0
	if st.font != "" {
		attrs[n] = s.Font(st.font)
		n++
	}
	attrs[n] = s.FontSize(st.size)
	n++
	attrs[n] = s.FontWeight(st.matchWeight)
	n++
	attrs[n] = s.TextColor(st.matchColor)
	n++
	if st.features != "" {
		attrs[n] = s.FontFeatures(st.features)
		n++
	}
	if st.matchBg.A != 0 {
		attrs[n] = s.Background(st.matchBg)
		n++
		attrs[n] = s.Radius(st.radius)
		n++
	}
	return s.Of(attrs[:n]...)
}

func layoutAttr(o Options) s.Attr {
	var attrs [4]s.Attr
	n := 0
	attrs[n] = s.MinWidth(0)
	n++
	if o.LineHeight > 0 {
		attrs[n] = s.LineHeight(o.LineHeight)
		n++
	}
	if !o.Wrap {
		attrs[n] = s.SingleLine(true)
		n++
		attrs[n] = s.Ellipsis("…")
		n++
	} else if o.MaxLines > 0 {
		attrs[n] = s.MaxLines(o.MaxLines)
		n++
		attrs[n] = s.Ellipsis("…")
		n++
	}
	return s.Of(attrs[:n]...)
}

func assembleSpans(text string, segments []Span, st resolvedStyle) []ui.Span {
	baseAttr := spanBaseAttr(st)
	var matchAttr s.Attr
	matchBuilt := false
	spans := make([]ui.Span, 0, len(segments))
	for _, seg := range segments {
		attr := baseAttr
		if seg.Matched {
			if !matchBuilt {
				matchAttr = spanMatchAttr(st)
				matchBuilt = true
			}
			attr = matchAttr
		}
		spans = append(spans, ui.Span{
			Text:  text[seg.Start:seg.End],
			Style: attr,
		})
	}
	return spans
}

// BuildSpansWithQuery converts text and a pre-compiled Query into styled MyGo
// spans using semantic theme tokens. A nil tok falls back to the default light
// tokens.
func BuildSpansWithQuery(tok *theme.Tokens, text string, q Query, o Options) []ui.Span {
	segments := q.Spans(text)
	if len(segments) == 0 {
		return nil
	}
	return assembleSpans(text, segments, resolveStyle(tok, o))
}

type dynamicTextInput struct {
	text string
	q    Query
	o    Options
}

// TextFunc renders reactive text with restrained inline match highlighting that
// updates in place whenever fn's signals or theme.TokensOf() change, without
// remounting the element.
func TextFunc(fn func() (text string, q Query, o Options)) ui.Element {
	tokens := theme.TokensOf()
	if fn == nil {
		return ui.Text("")
	}
	input := ui.NewMemoFunc(func() *dynamicTextInput {
		text, q, o := fn()
		return &dynamicTextInput{text: text, q: q, o: o}
	}, nil)
	return ui.Spans(func() []ui.Span {
		in := input.Get()
		if in == nil {
			return nil
		}
		return BuildSpansWithQuery(tokens.Get(), in.text, in.q, in.o)
	}).Style(s.Dynamic(func() s.Attr {
		in := input.Get()
		if in == nil {
			return s.Attr{}
		}
		return layoutAttr(in.o)
	}))
}
