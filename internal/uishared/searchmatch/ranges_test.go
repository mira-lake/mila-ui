package searchmatch

import (
	"slices"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRanges(t *testing.T) {
	for _, tc := range []struct {
		raw, text string
		want      []SpanRange
	}{
		{"a", "", nil},
		{"", "abc", nil},
		{"x", "abc", nil},
		{"a", "aba", []SpanRange{{0, 1}, {2, 3}}},
		{"ab bc", "!abcabc!", []SpanRange{{1, 7}}},
		{"İ ſ K ς a b c d e", "-iS-KΣ", []SpanRange{{1, 3}, {4, 9}}},
	} {
		if got := Compile(tc.raw, ModeTokens).Ranges(tc.text); !slices.Equal(got, tc.want) {
			t.Errorf("Ranges(%q, %q) = %v, want %v", tc.raw, tc.text, got, tc.want)
		}
	}
}

func TestRangeAllocations(t *testing.T) {
	q := Compile("a", ModeTokens)
	for _, pattern := range []string{"ab", "aa", "bb"} {
		text := strings.Repeat(pattern, 1024)
		limit := 2
		if pattern == "bb" {
			limit = 0
		}
		if n := testing.AllocsPerRun(10, func() { q.Ranges(text) }); n > float64(limit) {
			t.Errorf("%q: %g allocations, want at most %d", pattern, n, limit)
		}
	}
}

func BenchmarkRangeHighlight(b *testing.B) {
	q := Compile("a", ModeTokens)
	tok := theme.Resolve(theme.AppearanceBlack, false)
	for _, pattern := range []string{"ab", "aa", "bb"} {
		text := strings.Repeat(pattern, 1024)
		b.Run(pattern, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				SpansForRanges(text, q.Ranges(text), *tok, tok.Text.Primary, tok.Surface.Canvas)
			}
		})
	}
}
