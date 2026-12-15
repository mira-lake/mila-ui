package textmeasure

import (
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// JoinSpanText concatenates the text of spans into a single UTF-8 string.
func JoinSpanText(spans []ui.Span) string {
	if len(spans) == 1 {
		return spans[0].Text
	}
	var total int
	for i := range spans {
		total += len(spans[i].Text)
	}
	if total == 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(total)
	for i := range spans {
		b.WriteString(spans[i].Text)
	}
	return b.String()
}

// ByteRangeToRunes converts a half-open UTF-8 byte interval [start, end) in text
// into the covering half-open rune interval [rStart, rEnd), clamping safely to
// string bounds and enclosing UTF-8 rune boundaries.
func ByteRangeToRunes(text string, start, end int) (int, int) {
	n := len(text)
	if start < 0 {
		start = 0
	}
	if end > n {
		end = n
	}
	if end <= start {
		return 0, 0
	}
	rStart, rEnd := -1, -1
	runeIdx := 0
	for off := 0; off < n; {
		size := 1
		if text[off] >= utf8.RuneSelf {
			_, size = utf8.DecodeRuneInString(text[off:])
		}
		if rStart < 0 && off+size > start {
			rStart = runeIdx
		}
		off += size
		runeIdx++
		if rEnd < 0 && off >= end {
			rEnd = runeIdx
			break
		}
	}
	if rStart < 0 {
		rStart = runeIdx
	}
	if rEnd < 0 {
		rEnd = runeIdx
	}
	return rStart, rEnd
}

// ShapeRichText shapes spans under base at width (clamping negative widths to 0
// for unbounded single-line shaping) and returns MyGo's *ui.TextLayout.
func ShapeRichText(c *ui.Context, spans []ui.Span, base s.Attr, width float32, rtl bool) *ui.TextLayout {
	if len(spans) == 0 {
		return nil
	}
	if width < 0 {
		width = 0
	}
	if rtl || c == nil {
		return ui.ShapeRichTextWith(spans, base, ui.TextShape{Width: width, RTL: rtl})
	}
	return c.ShapeRichText(spans, base, width)
}

// SelectionRectsForRunes returns the selection rectangles covering the
// half-open rune interval [start, end) in lay.
func SelectionRectsForRunes(lay *ui.TextLayout, start, end int) []ui.Rect {
	if lay == nil || end <= start {
		return nil
	}
	if start < 0 {
		start = 0
	}
	if n := len(lay.Runes); end > n {
		end = n
	}
	if end <= start {
		return nil
	}
	raw := lay.Selection(start, end)
	if len(raw) == 0 {
		return nil
	}
	out := make([]ui.Rect, len(raw))
	for i, rr := range raw {
		out[i] = ui.Rect{X: rr.X, Y: rr.Y, W: rr.W, H: rr.H}
	}
	return out
}

// SelectionRects returns the selection rectangles covering the half-open UTF-8
// byte interval [start, end) in text within lay.
func SelectionRects(lay *ui.TextLayout, text string, start, end int) []ui.Rect {
	if lay == nil || end <= start {
		return nil
	}
	rStart, rEnd := ByteRangeToRunes(text, start, end)
	return SelectionRectsForRunes(lay, rStart, rEnd)
}
