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
			SelectionRectsForRunes(ltr, 0, 5),
			SelectionRectsForRunes(ltr, 6, 11),
			SelectionRectsForRunes(ltr, 10, 5),
		}
		rtlRects = [][]ui.Rect{
			SelectionRectsForRunes(rtl, 0, 5),
			SelectionRectsForRunes(rtl, 6, 11),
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

func TestSelectionRectsForRunesCJKAndClamping(t *testing.T) {
	ui.TakeTurn(t)
	var (
		cjkRects   [][]ui.Rect
		clampRects [][]ui.Rect
		fullCJK    *ui.TextLayout
	)
	tt := ui.NewTester(func() {
		c := ui.Current()
		base := s.FontSize(14)
		cjkSpans := []ui.Span{{Text: "你好世界"}}
		fullCJK = ShapeRichText(c, cjkSpans, base, 300, false)
		cjkRects = [][]ui.Rect{
			SelectionRectsForRunes(fullCJK, 0, 1), // "你"
			SelectionRectsForRunes(fullCJK, 1, 2), // "好"
			SelectionRectsForRunes(fullCJK, 2, 4), // "世界"
			SelectionRectsForRunes(fullCJK, 0, 4), // full string
		}
		clampRects = [][]ui.Rect{
			SelectionRectsForRunes(fullCJK, -4, 1),
			SelectionRectsForRunes(fullCJK, 3, 99),
			SelectionRectsForRunes(fullCJK, 99, 120),
		}
	}, 360, 120)
	defer tt.Close()
	tt.Frame()

	for i, rs := range cjkRects {
		if len(rs) == 0 || rs[0].W <= 0 {
			t.Fatalf("cjkRects[%d] empty or zero-width: %+v", i, rs)
		}
	}
	if cjkRects[1][0].X <= cjkRects[0][0].X || cjkRects[2][0].X <= cjkRects[1][0].X {
		t.Fatalf("CJK selection rects did not advance monotonically: %+v", cjkRects)
	}
	if fullCJK != nil && fullCJK.Width > 0 && cjkRects[3][0].W > fullCJK.Width+2 {
		t.Fatalf("full CJK selection width %g exceeds shaped width %g", cjkRects[3][0].W, fullCJK.Width)
	}
	if len(clampRects[0]) == 0 || clampRects[0][0] != cjkRects[0][0] {
		t.Fatalf("negative start clamp did not match first CJK rune rect: %+v vs %+v", clampRects[0], cjkRects[0])
	}
	if len(clampRects[1]) == 0 {
		t.Fatalf("clamped tail range returned empty: %+v", clampRects[1])
	}
	if len(clampRects[2]) != 0 {
		t.Fatalf("out-of-bounds range expected nil, got %+v", clampRects[2])
	}
}

func TestRichTextRTLFontDefaults(t *testing.T) {
	ui.TakeTurn(t)
	tt := ui.NewTester(func() {
		c := ui.Current()
		th := *ui.Untrack(c.Theme)
		th.FontSize = 32
		c.SetTheme(&th)
		for _, tc := range []struct{ base, span, want float32 }{
			{0, 0, 32}, {18, 0, 18}, {18, 24, 24},
		} {
			spans := []ui.Span{{Text: "Hello", Style: s.FontSize(tc.span)}}
			want := c.ShapeRichText(spans, s.FontSize(tc.want), 0).Width
			if got := ShapeRichText(c, spans, s.FontSize(tc.base), 0, true).Width; got != want {
				t.Errorf("base %g span %g: RTL width %g, want %g", tc.base, tc.span, got, want)
			}
		}
	}, 260, 80)
	defer tt.Close()
	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("untracked reads during shaping: %v", got)
	}
}
