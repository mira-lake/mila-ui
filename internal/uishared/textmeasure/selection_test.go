package textmeasure

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestShapeRichTextSelectionLTRAndRTL(t *testing.T) {
	ui.TakeTurn(t)
	var ltrRects, rtlRects [][]ui.Rect
	tt := ui.NewTester(func() {
		c := ui.Current()
		text := "hello world from mila"
		spans := []ui.Span{{Text: text}}
		base := s.FontSize(14)
		ltr := ShapeRichText(c, spans, base, 200, false)
		rtl := ShapeRichText(c, spans, base, 200, true)
		ltrRects = [][]ui.Rect{
			SelectionRects(ltr, text, 0, 5),
			SelectionRects(ltr, text, 6, 11),
			SelectionRects(ltr, text, 10, 5),
		}
		rtlRects = [][]ui.Rect{
			SelectionRects(rtl, text, 0, 5),
			SelectionRects(rtl, text, 6, 11),
		}
	}, 260, 80)
	defer tt.Close()

	tt.Frame()
	if len(ltrRects) != 3 {
		t.Fatalf("len(ltrRects) = %d, want 3", len(ltrRects))
	}
	if len(ltrRects[0]) == 0 || ltrRects[0][0].W <= 0 || ltrRects[0][0].H <= 0 {
		t.Fatalf("expected positive rect for first LTR range, got %+v", ltrRects[0])
	}
	if len(ltrRects[1]) == 0 || ltrRects[1][0].X <= ltrRects[0][0].X {
		t.Fatalf("expected second LTR range to the right of first: %+v vs %+v", ltrRects[1], ltrRects[0])
	}
	if len(ltrRects[2]) != 0 {
		t.Fatalf("expected empty rects for inverted range, got %+v", ltrRects[2])
	}
	if len(rtlRects) != 2 || len(rtlRects[0]) == 0 || len(rtlRects[1]) == 0 {
		t.Fatalf("expected non-empty RTL selection rects, got %+v", rtlRects)
	}
}

func TestSelectionRectsUTF8ByteOffsetsASCII_CJK_Emoji(t *testing.T) {
	ui.TakeTurn(t)
	var (
		cjkRects   [][]ui.Rect
		emojiRects [][]ui.Rect
		multiSpan  [][]ui.Rect
		clampRects [][]ui.Rect
		runeRects  []ui.Rect
		fullCJK    *ui.TextLayout
		fullEmoji  *ui.TextLayout
	)
	tt := ui.NewTester(func() {
		c := ui.Current()
		base := s.FontSize(14)

		// CJK: "你好世界" (each rune is 3 UTF-8 bytes, total 12 bytes / 4 runes).
		cjkText := "你好世界"
		cjkSpans := []ui.Span{{Text: cjkText}}
		fullCJK = ShapeRichText(c, cjkSpans, base, 300, false)
		cjkRects = [][]ui.Rect{
			SelectionRects(fullCJK, cjkText, 0, 3),  // "你"
			SelectionRects(fullCJK, cjkText, 3, 6),  // "好"
			SelectionRects(fullCJK, cjkText, 6, 12), // "世界"
			SelectionRects(fullCJK, cjkText, 0, 12), // full string
		}
		runeRects = SelectionRectsForRunes(fullCJK, 2, 4) // "世界"

		// Emoji (4-byte UTF-8) mixed with ASCII: "a😀b🚀c"
		// byte offsets: 'a'[0,1), '😀'[1,5), 'b'[5,6), '🚀'[6,10), 'c'[10,11)
		emojiText := "a😀b🚀c"
		emojiSpans := []ui.Span{{Text: emojiText}}
		fullEmoji = ShapeRichText(c, emojiSpans, base, 300, false)
		emojiRects = [][]ui.Rect{
			SelectionRects(fullEmoji, emojiText, 0, 1),   // "a"
			SelectionRects(fullEmoji, emojiText, 1, 5),   // "😀"
			SelectionRects(fullEmoji, emojiText, 5, 6),   // "b"
			SelectionRects(fullEmoji, emojiText, 6, 10),  // "🚀"
			SelectionRects(fullEmoji, emojiText, 10, 11), // "c"
		}

		// Multi-span UTF-8 concatenation across span boundaries.
		spans := []ui.Span{{Text: "你"}, {Text: "好😀"}, {Text: "ok"}}
		// bytes: "你"[0,3), "好"[3,6), "😀"[6,10), "ok"[10,12)
		joined := JoinSpanText(spans)
		multiLay := ShapeRichText(c, spans, base, 300, false)
		multiSpan = [][]ui.Rect{
			SelectionRects(multiLay, joined, 3, 10),  // "好😀"
			SelectionRects(multiLay, joined, 10, 12), // "ok"
		}

		// Mid-rune and out-of-bounds byte clamping must never panic or overshoot.
		clampRects = [][]ui.Rect{
			SelectionRects(fullCJK, cjkText, -4, 3),   // clamps start to 0 -> "你"
			SelectionRects(fullCJK, cjkText, 1, 2),    // mid-rune inside "你" -> covers "你"
			SelectionRects(fullCJK, cjkText, 9, 99),   // clamps end to len -> "界"
			SelectionRects(fullCJK, cjkText, 99, 120), // completely past end -> nil
		}
	}, 360, 120)
	defer tt.Close()
	tt.Frame()

	// Verify CJK slices are distinct, monotonic, and strictly within layout width.
	for i, rs := range cjkRects {
		if len(rs) == 0 || rs[0].W <= 0 {
			t.Fatalf("cjkRects[%d] empty or zero-width: %+v", i, rs)
		}
	}
	if len(runeRects) == 0 || runeRects[0] != cjkRects[2][0] {
		t.Fatalf("rune selection [2,4) = %+v, want %+v", runeRects, cjkRects[2])
	}
	if cjkRects[1][0].X <= cjkRects[0][0].X || cjkRects[2][0].X <= cjkRects[1][0].X {
		t.Fatalf("CJK selection rects did not advance monotonically: %+v", cjkRects)
	}
	if cjkRects[0][0].W >= cjkRects[3][0].W-1 {
		t.Fatalf("first CJK rune selection (%g) unexpectedly covered entire string (%g); byte offsets likely not converted to runes",
			cjkRects[0][0].W, cjkRects[3][0].W)
	}
	if fullCJK != nil && fullCJK.Width > 0 && cjkRects[3][0].W > fullCJK.Width+2 {
		t.Fatalf("full CJK selection width %g exceeds shaped width %g", cjkRects[3][0].W, fullCJK.Width)
	}

	// Verify 4-byte emoji + ASCII slices advance cleanly across all 5 runes.
	for i, rs := range emojiRects {
		if len(rs) == 0 || rs[0].W <= 0 {
			t.Fatalf("emojiRects[%d] empty or zero-width: %+v", i, rs)
		}
		if i > 0 && rs[0].X <= emojiRects[i-1][0].X {
			t.Fatalf("emojiRects[%d] did not advance past [%d]: %+v vs %+v", i, i-1, rs[0], emojiRects[i-1][0])
		}
	}
	if fullEmoji != nil && fullEmoji.Width > 0 && emojiRects[4][0].X+emojiRects[4][0].W > fullEmoji.Width+2 {
		t.Fatalf("trailing ASCII rune selection exceeds shaped width %g: %+v", fullEmoji.Width, emojiRects[4][0])
	}

	// Verify multi-span UTF-8 byte range selection.
	if len(multiSpan[0]) == 0 || len(multiSpan[1]) == 0 || multiSpan[1][0].X <= multiSpan[0][0].X {
		t.Fatalf("multi-span UTF-8 rects invalid: %+v", multiSpan)
	}

	// Verify clamping behavior.
	if len(clampRects[0]) == 0 || len(clampRects[1]) == 0 || len(clampRects[2]) == 0 {
		t.Fatalf("clamped valid ranges returned empty: %+v", clampRects)
	}
	if clampRects[0][0] != cjkRects[0][0] || clampRects[1][0] != cjkRects[0][0] {
		t.Fatalf("mid-rune/negative clamp did not match first CJK rune rect: %+v vs %+v", clampRects[:2], cjkRects[0])
	}
	if len(clampRects[3]) != 0 {
		t.Fatalf("out-of-bounds range expected nil, got %+v", clampRects[3])
	}
}
