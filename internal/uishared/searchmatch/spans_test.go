package searchmatch

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSpansForRangesSplitsAndGuardsBoundaries(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceDark, false)
	spans := SpansForRanges("alpha beta gamma", []SpanRange{
		{Start: 6, End: 10},
		{Start: 8, End: 12}, // overlapping: skipped
		{Start: 11, End: 16},
	}, tok, tok.Text.Primary, tok.Surface.Canvas)
	if len(spans) != 4 {
		t.Fatalf("len(spans) = %d, want 4: %+v", len(spans), spans)
	}
	want := []string{"alpha ", "beta", " ", "gamma"}
	for i, w := range want {
		if spans[i].Text != w {
			t.Fatalf("spans[%d].Text = %q, want %q", i, spans[i].Text, w)
		}
	}
}

func TestSpansForRangesSkipsInvalidUTF8AndClearsContrastAcrossModes(t *testing.T) {
	text := "中文match"
	tok := *theme.Resolve(theme.AppearanceBlack, false)
	spans := SpansForRanges(text, []SpanRange{
		{Start: 1, End: 4}, // mid-rune boundary: skipped
		{Start: 6, End: 11},
	}, tok, s.Color{}, s.Color{})
	if len(spans) != 2 || spans[0].Text != "中文" || spans[1].Text != "match" {
		t.Fatalf("unexpected UTF-8 spans: %+v", spans)
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tokens := *theme.Resolve(mode, false)
		bg, ink := resolveRangeHighlight(tokens, tokens.Text.Primary, tokens.Surface.Inset)
		eff := theme.Composite(bg, tokens.Surface.Inset)
		if ratio := theme.ContrastRatio(ink, eff); ratio < theme.ContrastNormalText {
			t.Fatalf("mode %v contrast %.2f < %.2f", mode, ratio, theme.ContrastNormalText)
		}
	}
}
