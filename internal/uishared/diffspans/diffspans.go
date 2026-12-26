// Package diffspans builds theme-aware inline diff spans, visible whitespace
// markers, and shaped marker geometry shared across inline diff views.
package diffspans

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Display selects which source contributions appear in the rendered span flow.
type Display uint8

const (
	// Combined renders deletions and insertions together in reading order.
	Combined Display = iota
	// OriginalOnly renders only the unchanged and deleted segments without diff styling.
	OriginalOnly
	// ReplacementOnly renders only the unchanged and inserted segments without diff styling.
	ReplacementOnly
)

// Colors holds resolved foreground and background colors for inline additions
// and deletions.
type Colors struct {
	AddedText      s.Color
	AddedSurface   s.Color
	DeletedText    s.Color
	DeletedSurface s.Color
}

// Marker describes an accessible deletion or insertion range as a half-open
// rune offset interval [StartRune, EndRune) into the concatenated rendered span
// text. BuildSpans and BuildSpansWith assign each Marker a unique ID within a
// single result (its source segment index) and emit non-overlapping intervals
// in increasing text order; PlaceMarkers passes ID through verbatim.
type Marker struct {
	ID        int
	Role      ui.AccessRole
	Label     string
	StartRune int
	EndRune   int
}

// MarkerDraw pairs a Marker with its shaped visual bounding box inside the
// rich-text layout.
type MarkerDraw struct {
	Marker Marker
	Bounds ui.Rect
	Valid  bool
}

// Palette returns contrast-checked inline diff colors for tok, lifting surface
// washes on pure-black OLED appearances while maintaining WCAG normal-text
// contrast.
func Palette(tok *theme.Tokens) Colors {
	if tok == nil {
		return Colors{}
	}
	diff := tok.Diff
	out := Colors{
		AddedText:      diff.AddedText,
		AddedSurface:   diff.AddedSurface,
		DeletedText:    diff.DeletedText,
		DeletedSurface: diff.DeletedSurface,
	}
	if tok.Traits.FlatRestingSurfaces {
		out.AddedSurface = tok.InlineWash(tok.Status.Success)
		out.DeletedSurface = tok.Surface.Canvas.Mix(tok.Status.Danger.Mark, 0.30)
		out.AddedText = paintutil.FitInk(out.AddedText, out.AddedSurface, theme.ContrastNormalText, tok.Text.Primary)
		out.DeletedText = paintutil.FitInk(out.DeletedText, out.DeletedSurface, theme.ContrastNormalText, tok.Text.Primary)
	}
	return out
}

// MutedPalette returns a dimmed variant of Palette(tok) for streaming or
// provisional inline diff previews.
func MutedPalette(tok *theme.Tokens) Colors {
	c := Palette(tok)
	c.AddedText = theme.MutedDiffColor(c.AddedText)
	c.AddedSurface = theme.MutedDiffColor(c.AddedSurface)
	c.DeletedText = theme.MutedDiffColor(c.DeletedText)
	c.DeletedSurface = theme.MutedDiffColor(c.DeletedSurface)
	return c
}

// usesLineBackground reports whether text contains non-ASCII symbol, enclosing
// mark, or variation-selector runes that may resolve to fixed-strike bitmap
// glyphs (such as color emoji). Those runs use native line-bounded
// TextBackground instead of glyph-size-scaled hugging Background pills so
// oversized bitmap strikes never bleed into neighboring lines.
func usesLineBackground(text string) bool {
	for _, r := range text {
		if r >= utf8.RuneSelf && (unicode.IsSymbol(r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Variation_Selector, r)) {
			return true
		}
	}
	return false
}

func formatWhitespace(text string, inserted bool) (string, int) {
	if text == "" {
		return "", 0
	}
	breakStr, breakRunes := "⏎", 1
	if inserted {
		breakStr, breakRunes = "⏎\n", 2
	}
	var outBytes uint64
	outRunes := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case ' ':
			outBytes += 2
			outRunes++
		case '\t':
			outBytes += 3
			outRunes++
		case '\r':
			if i+1 < len(text) && text[i+1] == '\n' {
				i++
			}
			outBytes += uint64(len(breakStr))
			outRunes += breakRunes
		case '\n':
			outBytes += uint64(len(breakStr))
			outRunes += breakRunes
		default:
			outBytes++
			outRunes++
		}
	}
	var b strings.Builder
	if outBytes <= uint64(math.MaxInt) {
		b.Grow(int(outBytes))
	}
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case ' ':
			b.WriteString("·")
		case '\t':
			b.WriteString("→")
		case '\r':
			if i+1 < len(text) && text[i+1] == '\n' {
				i++
			}
			b.WriteString(breakStr)
		case '\n':
			b.WriteString(breakStr)
		default:
			b.WriteByte(text[i])
		}
	}
	return b.String(), outRunes
}

// BuildSpans converts diff segments into styled ui.Span runs and accessibility
// markers for display using tok and base styling.
func BuildSpans(segs []textdiffcore.Segment, display Display, tok *theme.Tokens, base s.Attr) ([]ui.Span, []Marker) {
	return BuildSpansWith(segs, display, tok, base, 0, false)
}

// BuildSpansWith converts diff segments into styled ui.Span runs and markers
// starting at rune offset startRune, optionally dimming colors with muted.
func BuildSpansWith(
	segs []textdiffcore.Segment,
	display Display,
	tok *theme.Tokens,
	base s.Attr,
	startRune int,
	muted bool,
) ([]ui.Span, []Marker) {
	if len(segs) == 0 {
		return nil, nil
	}
	if display == OriginalOnly || display == ReplacementOnly {
		var b strings.Builder
		for _, seg := range segs {
			if seg.Kind == textdiffcore.Equal ||
				(display == OriginalOnly && seg.Kind == textdiffcore.Delete) ||
				(display == ReplacementOnly && seg.Kind == textdiffcore.Insert) {
				b.WriteString(seg.Text)
			}
		}
		if b.Len() == 0 {
			return nil, nil
		}
		return []ui.Span{{Text: b.String(), Style: base}}, nil
	}

	var colors Colors
	if muted {
		colors = MutedPalette(tok)
	} else {
		colors = Palette(tok)
	}
	microRadius := float32(2)
	if tok != nil {
		microRadius = tok.Radius.Micro
	}

	tag := s.Of(s.Padding(0, 2), s.Radius(microRadius))
	delWSAttr := s.Of(base, tag, s.TextColor(colors.DeletedText), s.Background(colors.DeletedSurface))
	delTextAttr := s.Of(delWSAttr, s.Strikethrough(true))
	insAttr := s.Of(base, tag, s.TextColor(colors.AddedText), s.Background(colors.AddedSurface), s.Underline(true))
	var lineAttrsReady bool
	var delLineAttr, insLineAttr s.Attr

	spans := make([]ui.Span, 0, len(segs))
	var markers []Marker
	runePos := startRune

	for i, seg := range segs {
		if seg.Kind == textdiffcore.Equal {
			spans = append(spans, ui.Span{Text: seg.Text, Style: base})
			runePos += utf8.RuneCountInString(seg.Text)
			continue
		}
		inserted := seg.Kind == textdiffcore.Insert
		role := ui.RoleDeletion
		if inserted {
			role = ui.RoleInsertion
		}
		trimmedLeft := strings.TrimLeft(seg.Text, " \t\r\n")
		if trimmedLeft == "" {
			ws, n := formatWhitespace(seg.Text, inserted)
			attr := delWSAttr
			if inserted {
				attr = insAttr
			}
			spans = append(spans, ui.Span{Text: ws, Style: attr})
			markers = append(markers, Marker{
				ID:        i,
				Role:      role,
				Label:     ws,
				StartRune: runePos,
				EndRune:   runePos + n,
			})
			runePos += n
			continue
		}

		lead := seg.Text[:len(seg.Text)-len(trimmedLeft)]
		body := strings.TrimRight(trimmedLeft, " \t\r\n")
		trail := trimmedLeft[len(body):]
		segStart := runePos
		if lead != "" {
			spans = append(spans, ui.Span{Text: lead, Style: base})
			runePos += utf8.RuneCountInString(lead)
		}
		attr := delTextAttr
		if inserted {
			attr = insAttr
		}
		if usesLineBackground(body) {
			if !lineAttrsReady {
				pad := s.Padding(0, 2)
				delLineAttr = s.Of(base, pad, s.TextColor(colors.DeletedText), s.TextBackground(colors.DeletedSurface), s.Strikethrough(true))
				insLineAttr = s.Of(base, pad, s.TextColor(colors.AddedText), s.TextBackground(colors.AddedSurface), s.Underline(true))
				lineAttrsReady = true
			}
			attr = delLineAttr
			if inserted {
				attr = insLineAttr
			}
		}
		spans = append(spans, ui.Span{Text: body, Style: attr})
		runePos += utf8.RuneCountInString(body)
		if trail != "" {
			spans = append(spans, ui.Span{Text: trail, Style: base})
			runePos += utf8.RuneCountInString(trail)
		}
		markers = append(markers, Marker{
			ID:        i,
			Role:      role,
			Label:     seg.Text,
			StartRune: segStart,
			EndRune:   runePos,
		})
	}
	return spans, markers
}

type rectAccum struct {
	valid          bool
	x0, y0, x1, y1 float32
}

func (b *rectAccum) include(x0, y0, x1, y1 float32) {
	if !b.valid {
		b.valid = true
		b.x0, b.y0, b.x1, b.y1 = x0, y0, x1, y1
		return
	}
	b.x0 = min(b.x0, x0)
	b.y0 = min(b.y0, y0)
	b.x1 = max(b.x1, x1)
	b.y1 = max(b.y1, y1)
}

func clusterEdge(left, right float32, runes int, rtl bool, at int) float32 {
	if rtl {
		at = runes - at
	}
	switch at {
	case 0:
		return left
	case runes:
		return right
	}
	return left + (right-left)*(float32(at)/float32(runes))
}

func accumulateClusters(
	active []Marker,
	bounds []rectAccum,
	y0, y1 float32,
	cStart, cRunes int,
	cLeft, cRight float32,
	cRTL bool,
	cursor *int,
) {
	cEnd := cStart + cRunes
	mi := *cursor
	if mi > 0 && (mi >= len(active) || active[mi].StartRune > cStart) && active[mi-1].EndRune > cStart {
		lo, hi := 0, mi
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if active[mid].EndRune <= cStart {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		mi = lo
	} else {
		for mi < len(active) && active[mi].EndRune <= cStart {
			mi++
		}
	}
	*cursor = mi
	for k := mi; k < len(active) && active[k].StartRune < cEnd; k++ {
		a := max(active[k].StartRune, cStart)
		z := min(active[k].EndRune, cEnd)
		if a >= z {
			continue
		}
		x0 := clusterEdge(cLeft, cRight, cRunes, cRTL, a-cStart)
		x1 := clusterEdge(cLeft, cRight, cRunes, cRTL, z-cStart)
		lo, hi := min(x0, x1), max(x0, x1)
		if hi > lo {
			bounds[k].include(lo, y0, hi, y1)
		}
	}
}

func shapeRichLayout[L any](
	c *ui.Context,
	spans []ui.Span,
	base s.Attr,
	width float32,
	rtl bool,
	withFn func([]ui.Span, s.Attr, ui.TextShape) L,
	ctxFn func(*ui.Context, []ui.Span, s.Attr, float32) L,
) L {
	if !rtl && c != nil {
		return ctxFn(c, spans, base, width)
	}
	return withFn(spans, base, ui.TextShape{Width: width, RTL: rtl})
}

// PlaceMarkers shapes spans at width using base and computes visual bounding
// boxes for markers, handling LTR/RTL clusters and newline spans.
//
// Preconditions: markers must be half-open rune intervals [StartRune, EndRune)
// into the concatenated span text that are non-overlapping and sorted in
// increasing text order (both StartRune and EndRune non-decreasing, as returned
// by BuildSpans and BuildSpansWith). Nested or out-of-order intervals are not
// supported.
//
// When shaping succeeds, the returned slice has the same length and order as
// markers, with each MarkerDraw.Marker (including its ID) copied verbatim from
// the input. Empty markers or spans, non-positive width, or a nil text layout
// return nil.
func PlaceMarkers(
	c *ui.Context,
	spans []ui.Span,
	base s.Attr,
	width, fontSize float32,
	rtl bool,
	markers []Marker,
) []MarkerDraw {
	n := len(markers)
	if n == 0 || len(spans) == 0 || width <= 0 {
		return nil
	}
	if c == nil {
		c = ui.Current()
	}
	shapeW := max(width, 0.01)
	lay := shapeRichLayout(c, spans, base, shapeW, rtl, ui.ShapeRichTextWith, (*ui.Context).ShapeRichText)
	if lay == nil {
		return nil
	}
	acc := make([]rectAccum, n)
	newlineW := fontSize / 3
	firstMarker := 0

	for li := range lay.Lines {
		line := &lay.Lines[li]
		for firstMarker < n && markers[firstMarker].EndRune <= line.Start {
			firstMarker++
		}
		if firstMarker >= n {
			break
		}
		lastMarker := firstMarker
		for lastMarker < n && markers[lastMarker].StartRune <= line.End {
			lastMarker++
		}
		if lastMarker == firstMarker {
			continue
		}
		active := markers[firstMarker:lastMarker]
		activeBounds := acc[firstMarker:lastMarker]
		mi := 0
		for gIdx := 0; gIdx < len(line.Glyphs); {
			g := line.Glyphs[gIdx]
			cStart, cRunes, cRTL := g.Cluster, g.Runes, g.RTL
			cLeft, cRight := g.X, g.X+g.Advance
			gIdx++
			for ; gIdx < len(line.Glyphs); gIdx++ {
				ng := line.Glyphs[gIdx]
				if ng.Cluster != cStart || ng.Runes != cRunes {
					break
				}
				cLeft = min(cLeft, ng.X)
				cRight = max(cRight, ng.X+ng.Advance)
			}
			if cRunes <= 0 {
				continue
			}
			accumulateClusters(active, activeBounds, line.Y, line.Y+line.Height, cStart, cRunes, cLeft, cRight, cRTL, &mi)
		}
		if li < len(lay.Lines)-1 && lay.Lines[li+1].Start > line.End && newlineW > 0 {
			nx := line.X + line.Width
			if line.RTL {
				nx = line.X - newlineW
			}
			for k := len(active) - 1; k >= 0 && active[k].EndRune > line.End; k-- {
				if active[k].StartRune <= line.End {
					activeBounds[k].include(nx, line.Y, nx+newlineW, line.Y+line.Height)
				}
			}
		}
	}

	out := make([]MarkerDraw, n)
	for i, m := range markers {
		b := acc[i]
		draw := MarkerDraw{Marker: m, Valid: b.valid}
		if b.valid {
			draw.Bounds = ui.Rect{
				X: b.x0,
				Y: b.y0,
				W: max(b.x1-b.x0, 0),
				H: max(b.y1-b.y0, 0),
			}
		}
		out[i] = draw
	}
	return out
}
