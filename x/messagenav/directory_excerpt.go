package messagenav

import (
	"math"
	"slices"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type spanDisplayConfig struct {
	excerpt    bool
	maxLines   int
	lineHeight float32
	readAvailW func() float32
	readFont   func(*theme.Tokens) (font string, size float32, weight s.Weight)
	readColors func(*theme.Tokens) (baseInk, rowFill s.Color)
}

type excerptInput struct {
	text     string
	query    string
	availW   int32
	font     string
	fontSize float32
	weight   s.Weight
	locale   string
	zoom     float32
}

type spanExcerpt struct {
	display string
	ranges  []searchmatch.SpanRange
}

// Test the first hit with its actual weight. Reserve just the ellipses
// needed for omitted content, so a short original prefix can beat a cut.
func fitsExcerptBox(
	c *ui.Context,
	baseAttr s.Attr,
	availW float32,
	maxLines, maxRunes int,
	prefixEllipsis bool,
	lead, match string,
	hasTail bool,
) bool {
	if len(lead)+len(match) > maxRunes*4 || utf8.RuneCountInString(lead)+utf8.RuneCountInString(match) > maxRunes {
		return false
	}
	var buf [4]ui.Span
	spans := buf[:0]
	if prefixEllipsis {
		spans = append(spans, ui.Span{Text: "…"})
	}
	if lead != "" {
		spans = append(spans, ui.Span{Text: lead})
	}
	spans = append(spans, ui.Span{Text: match, Style: s.FontWeight(s.Semibold)})
	if hasTail {
		spans = append(spans, ui.Span{Text: "…"})
	}
	layout := c.ShapeRichText(spans, baseAttr, availW)
	if layout == nil || len(layout.Lines) == 0 || len(layout.Lines) > maxLines {
		return false
	}
	for i, line := range layout.Lines {
		if line.Width <= availW {
			continue
		}
		if i == len(layout.Lines)-1 || len(line.Glyphs) <= 1 {
			return false
		}
	}
	return true
}

func excerptBaseAttr(font string, fontSize float32, weight s.Weight, lineHeight float32) s.Attr {
	var family, height s.Attr
	if font != "" {
		family = s.Font(font)
	}
	if lineHeight > 0 {
		height = s.LineHeight(lineHeight)
	}
	return s.Of(family, s.FontSize(fontSize), s.FontWeight(weight), height)
}

// Keep a complete extra line for native wrapping and ellipsis. Stop on
// the following line's cluster boundary, never on the probe's last glyph.
func excerptWindow(c *ui.Context, text string, attr s.Attr, width float32, lines, probe int) int {
	for probe < len(text) {
		end := probe
		for end < len(text) && !utf8.RuneStart(text[end]) {
			end++
		}
		layout := c.ShapeText(text[:end], attr, width)
		if layout != nil && len(layout.Lines) > lines+1 {
			remaining := layout.Lines[lines+1].Start
			for i := range text {
				if remaining == 0 {
					return i
				}
				remaining--
			}
		}
		if probe > len(text)/2 {
			break
		}
		probe *= 2
	}
	return len(text)
}

func highlightSpans(
	c *ui.Context,
	scratch *messagenavcore.TextScratch,
	tokens ui.Reader[*theme.Tokens],
	readText func() string,
	readQuery func() string,
	cfg spanDisplayConfig,
) ui.Element {
	// Keep layout and match ranges independent of row hover and selection.
	textMemo := ui.NewMemo(readText)
	inputMemo := ui.NewMemo(func() excerptInput {
		text := textMemo.Get()
		query := readQuery()
		if text == "" || query == "" {
			return excerptInput{text: text}
		}
		in := excerptInput{text: text, query: query}
		if cfg.excerpt && cfg.readAvailW != nil && cfg.readFont != nil {
			tok := tokens.Get()
			in.font, in.fontSize, in.weight = cfg.readFont(tok)
			w := cfg.readAvailW()
			if w <= 0 {
				w = c.Size().Get().Width
			}
			in.availW = max(1, int32(math.Floor(float64(w))))
			in.locale = c.Locale()
			in.zoom = c.Zoom()
		}
		return in
	})
	excerptMemo := ui.NewMemoFunc(func() spanExcerpt {
		in := inputMemo.Get()
		if in.text == "" || in.query == "" {
			return spanExcerpt{display: in.text}
		}
		var display string
		var hlSpans []messagenavcore.HighlightSpan
		if cfg.excerpt {
			if in.availW > 0 && cfg.maxLines > 0 && in.fontSize > 0 {
				availW := float32(in.availW)
				baseAttr := excerptBaseAttr(in.font, in.fontSize, in.weight, cfg.lineHeight)
				maxRunes := max(32, int(float64(cfg.maxLines)*float64(availW)/max(1, 0.25*float64(in.fontSize))))
				display, hlSpans = messagenavcore.ExcerptHighlightSpansFit(in.text, in.query, scratch, func(prefix bool, lead, match string, hasTail bool) bool {
					return fitsExcerptBox(c, baseAttr, availW, cfg.maxLines, maxRunes, prefix, lead, match, hasTail)
				}, func(text string) int { return excerptWindow(c, text, baseAttr, availW, cfg.maxLines, maxRunes) })
			} else {
				display, hlSpans = messagenavcore.ExcerptHighlightSpans(in.text, in.query, scratch)
			}
		} else {
			display = in.text
			hlSpans = messagenavcore.HighlightSpans(in.text, in.query, scratch)
		}
		var ranges []searchmatch.SpanRange
		for _, sp := range hlSpans {
			if sp.Matched {
				if n := len(ranges); n > 0 && ranges[n-1].End == sp.Start {
					ranges[n-1].End = sp.End
					continue
				}
				ranges = append(ranges, searchmatch.SpanRange{Start: sp.Start, End: sp.End})
			}
		}
		return spanExcerpt{display: display, ranges: ranges}
	}, func(a, b spanExcerpt) bool {
		return a.display == b.display && slices.Equal(a.ranges, b.ranges)
	})
	return ui.Spans(func() []ui.Span {
		ex := excerptMemo.Get()
		tok := tokens.Get()
		baseInk, rowFill := cfg.readColors(tok)
		if ex.display == "" {
			return []ui.Span{{}}
		}
		if len(ex.ranges) == 0 {
			return []ui.Span{{Text: ex.display, Style: s.TextColor(baseInk)}}
		}
		return searchmatch.SpansForRanges(ex.display, ex.ranges, *tok, baseInk, rowFill)
	})
}
