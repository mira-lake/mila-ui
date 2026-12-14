package textmeasure

import (
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ByteRange identifies a half-open UTF-8 byte interval [Start, End) within
// shaped rich text.
type ByteRange struct {
	Start int
	End   int
}

// RichSelection wraps a shaped rich-text layout so callers can read its
// measured bounds and query selection rectangles for any byte range without
// re-shaping or naming internal layout types.
type RichSelection struct {
	// Width is the measured layout width in DIPs.
	Width float32
	// Height is the measured layout height in DIPs.
	Height float32
	// Valid reports whether shaping produced a layout.
	Valid bool
	rects func(start, end int) []ui.Rect
}

// Rects returns the selection rectangles covering byte range [start, end)
// within the shaped rich text.
func (r RichSelection) Rects(start, end int) []ui.Rect {
	if !r.Valid || r.rects == nil || end <= start {
		return nil
	}
	return r.rects(start, end)
}

func joinSpanText(spans []ui.Span) string {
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

// byteRangeToRunes converts a half-open UTF-8 byte interval [start, end) in text
// into the covering half-open rune interval [rStart, rEnd), clamping safely to
// string bounds and enclosing UTF-8 rune boundaries.
func byteRangeToRunes(text string, start, end int) (int, int) {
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
		_, size := utf8.DecodeRuneInString(text[off:])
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

// ShapeRichSelection shapes spans under base at width (clamped to a positive
// minimum when non-positive only if rtl requires wrapping, preserving 0 for
// unbounded single-line shaping) and returns a queryable RichSelection.
func ShapeRichSelection(c *ui.Context, spans []ui.Span, base s.Attr, width float32, rtl bool) RichSelection {
	if len(spans) == 0 {
		return RichSelection{}
	}
	w := width
	if w < 0 {
		w = 0
	}
	full := joinSpanText(spans)
	asciiOnly := utf8.RuneCountInString(full) == len(full)
	rangeToRunes := func(start, end int) (int, int) {
		if asciiOnly {
			n := len(full)
			if start < 0 {
				start = 0
			}
			if end > n {
				end = n
			}
			if end <= start {
				return 0, 0
			}
			return start, end
		}
		return byteRangeToRunes(full, start, end)
	}

	if rtl || c == nil {
		lay := ui.ShapeRichTextWith(spans, base, ui.TextShape{Width: w, RTL: rtl})
		if lay == nil {
			return RichSelection{}
		}
		return RichSelection{
			Width:  lay.Width,
			Height: lay.Height,
			Valid:  true,
			rects: func(start, end int) []ui.Rect {
				rStart, rEnd := rangeToRunes(start, end)
				if rEnd <= rStart {
					return nil
				}
				raw := lay.Selection(rStart, rEnd)
				if len(raw) == 0 {
					return nil
				}
				out := make([]ui.Rect, len(raw))
				for i, rr := range raw {
					out[i] = ui.Rect{X: rr.X, Y: rr.Y, W: rr.W, H: rr.H}
				}
				return out
			},
		}
	}
	lay := c.ShapeRichText(spans, base, w)
	if lay == nil {
		return RichSelection{}
	}
	return RichSelection{
		Width:  lay.Width,
		Height: lay.Height,
		Valid:  true,
		rects: func(start, end int) []ui.Rect {
			rStart, rEnd := rangeToRunes(start, end)
			if rEnd <= rStart {
				return nil
			}
			raw := lay.Selection(rStart, rEnd)
			if len(raw) == 0 {
				return nil
			}
			out := make([]ui.Rect, len(raw))
			for i, rr := range raw {
				out[i] = ui.Rect{X: rr.X, Y: rr.Y, W: rr.W, H: rr.H}
			}
			return out
		},
	}
}

// ShapeSelectionRects shapes spans once under base and width (respecting rtl)
// and returns the selection rectangles for each requested ByteRange in order.
func ShapeSelectionRects(c *ui.Context, spans []ui.Span, base s.Attr, width float32, rtl bool, ranges []ByteRange) [][]ui.Rect {
	if len(ranges) == 0 || len(spans) == 0 {
		return nil
	}
	shaped := ShapeRichSelection(c, spans, base, width, rtl)
	if !shaped.Valid {
		return nil
	}
	out := make([][]ui.Rect, len(ranges))
	for i, r := range ranges {
		out[i] = shaped.Rects(r.Start, r.End)
	}
	return out
}
