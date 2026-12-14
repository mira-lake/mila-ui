package textmeasure

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestShapeSelectionRectsLTRAndRTL(t *testing.T) {
	ui.TakeTurn(t)
	var ltrRects, rtlRects [][]ui.Rect
	tt := ui.NewTester(func() {
		c := ui.Current()
		spans := []ui.Span{{Text: "hello world from mila"}}
		base := s.FontSize(14)
		ranges := []ByteRange{{Start: 0, End: 5}, {Start: 6, End: 11}, {Start: 10, End: 5}}
		ltrRects = ShapeSelectionRects(c, spans, base, 200, false, ranges)
		rtlRects = ShapeSelectionRects(c, spans, base, 200, true, ranges[:2])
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

func TestShapeSelectionRectsUTF8ByteOffsetsASCII_CJK_Emoji(t *testing.T) {
	ui.TakeTurn(t)
	var (
		cjkRects   [][]ui.Rect
		emojiRects [][]ui.Rect
		multiSpan  [][]ui.Rect
		clampRects [][]ui.Rect
		fullCJK    RichSelection
		fullEmoji  RichSelection
	)
	tt := ui.NewTester(func() {
		c := ui.Current()
		base := s.FontSize(14)

		// CJK: "你好世界" (each rune is 3 UTF-8 bytes, total 12 bytes / 4 runes).
		cjkText := "你好世界"
		cjkSpans := []ui.Span{{Text: cjkText}}
		fullCJK = ShapeRichSelection(c, cjkSpans, base, 300, false)
		cjkRects = ShapeSelectionRects(c, cjkSpans, base, 300, false, []ByteRange{
			{Start: 0, End: 3},  // "你"
			{Start: 3, End: 6},  // "好"
			{Start: 6, End: 12}, // "世界"
			{Start: 0, End: 12}, // full string
		})

		// Emoji (4-byte UTF-8) mixed with ASCII: "a😀b🚀c"
		// byte offsets: 'a'[0,1), '😀'[1,5), 'b'[5,6), '🚀'[6,10), 'c'[10,11)
		emojiText := "a😀b🚀c"
		emojiSpans := []ui.Span{{Text: emojiText}}
		fullEmoji = ShapeRichSelection(c, emojiSpans, base, 300, false)
		emojiRects = ShapeSelectionRects(c, emojiSpans, base, 300, false, []ByteRange{
			{Start: 0, End: 1},   // "a"
			{Start: 1, End: 5},   // "😀"
			{Start: 5, End: 6},   // "b"
			{Start: 6, End: 10},  // "🚀"
			{Start: 10, End: 11}, // "c"
		})

		// Multi-span UTF-8 concatenation across span boundaries.
		spans := []ui.Span{{Text: "你"}, {Text: "好😀"}, {Text: "ok"}}
		// bytes: "你"[0,3), "好"[3,6), "😀"[6,10), "ok"[10,12)
		multiSpan = ShapeSelectionRects(c, spans, base, 300, false, []ByteRange{
			{Start: 3, End: 10},  // "好😀"
			{Start: 10, End: 12}, // "ok"
		})

		// Mid-rune and out-of-bounds byte clamping must never panic or overshoot.
		clampRects = ShapeSelectionRects(c, cjkSpans, base, 300, false, []ByteRange{
			{Start: -4, End: 3},   // clamps start to 0 -> "你"
			{Start: 1, End: 2},    // mid-rune inside "你" -> covers "你"
			{Start: 9, End: 99},   // clamps end to len -> "界"
			{Start: 99, End: 120}, // completely past end -> nil
		})
	}, 360, 120)
	defer tt.Close()
	tt.Frame()

	// Verify CJK slices are distinct, monotonic, and strictly within layout width.
	for i, rs := range cjkRects {
		if len(rs) == 0 || rs[0].W <= 0 {
			t.Fatalf("cjkRects[%d] empty or zero-width: %+v", i, rs)
		}
	}
	if cjkRects[1][0].X <= cjkRects[0][0].X || cjkRects[2][0].X <= cjkRects[1][0].X {
		t.Fatalf("CJK selection rects did not advance monotonically: %+v", cjkRects)
	}
	if cjkRects[0][0].W >= cjkRects[3][0].W-1 {
		t.Fatalf("first CJK rune selection (%g) unexpectedly covered entire string (%g); byte offsets likely not converted to runes",
			cjkRects[0][0].W, cjkRects[3][0].W)
	}
	if fullCJK.Width > 0 && cjkRects[3][0].W > fullCJK.Width+2 {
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
	if fullEmoji.Width > 0 && emojiRects[4][0].X+emojiRects[4][0].W > fullEmoji.Width+2 {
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
