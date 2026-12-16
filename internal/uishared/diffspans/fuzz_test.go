package diffspans_test

import (
	"testing"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
	"github.com/mira-lake/mila-ui/internal/uishared/diffspans"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func assertSpansValidUTF8(t *testing.T, label string, spans []ui.Span) {
	t.Helper()
	for i, sp := range spans {
		if !utf8.ValidString(sp.Text) {
			t.Fatalf("%s span[%d] has invalid UTF-8: %q", label, i, sp.Text)
		}
	}
}

func FuzzCompareAndBuildSpans(f *testing.F) {
	f.Add("", "", true, false, uint8(0))
	f.Add("hello old world", "hello new world", true, false, uint8(0))
	f.Add(" \t\r\n", "  \n", true, true, uint8(4))
	f.Add("family 👨‍👩‍👧‍👦 ok", "family 👩‍🚀 ok", true, false, uint8(1))
	f.Add("cafe\u0301 na\u0308ive", "café naïve", false, false, uint8(7))
	f.Add("中文第一行\r\n第二行", "中文首行\n第二行", true, true, uint8(3))
	f.Add("مرحبا قديم", "مرحبا جديد", true, false, uint8(2))
	f.Add("\xff\xfe", "valid", true, false, uint8(0))
	f.Add("\xed\xa0\x80", "\xed\xbf\xbf", false, false, uint8(0))
	f.Add("\xc9", "\xb0", true, false, uint8(32))

	tok := theme.Resolve(theme.AppearanceDark, false)

	f.Fuzz(func(t *testing.T, before, after string, words, muted bool, rawStart uint8) {
		// Keep fuzz cases bounded to fast inline sizes while exercising multi-KB text.
		if len(before) > 16<<10 || len(after) > 16<<10 {
			return
		}
		startRune := int(rawStart)
		validUTF8 := utf8.ValidString(before) && utf8.ValidString(after)

		res, err := textdiffcore.Compare(before, after, words)
		if !validUTF8 {
			if err == nil {
				t.Fatalf("Compare accepted invalid UTF-8 (%q, %q)", before, after)
			}
			// Even on arbitrary raw segment strings, BuildSpansWith must not panic.
			segs := []textdiffcore.Segment{
				{Kind: textdiffcore.Delete, Text: before},
				{Kind: textdiffcore.Insert, Text: after},
			}
			spans, markers := diffspans.BuildSpansWith(segs, diffspans.Combined, tok, s.Attr{}, startRune, muted)
			verifySpanAndMarkerInvariants(t, segs, spans, markers, startRune, false)
			return
		}
		if err != nil {
			t.Fatalf("Compare valid UTF-8 failed: %v", err)
		}

		origSpans, origMarkers := diffspans.BuildSpans(res.Segments, diffspans.OriginalOnly, tok, s.Attr{})
		if len(origMarkers) != 0 {
			t.Fatalf("OriginalOnly emitted %d markers", len(origMarkers))
		}
		assertSpansValidUTF8(t, "OriginalOnly", origSpans)
		if got := concatSpans(origSpans); got != before {
			t.Fatalf("OriginalOnly mismatch: got %q, want %q", got, before)
		}

		replSpans, replMarkers := diffspans.BuildSpans(res.Segments, diffspans.ReplacementOnly, tok, s.Attr{})
		if len(replMarkers) != 0 {
			t.Fatalf("ReplacementOnly emitted %d markers", len(replMarkers))
		}
		assertSpansValidUTF8(t, "ReplacementOnly", replSpans)
		if got := concatSpans(replSpans); got != after {
			t.Fatalf("ReplacementOnly mismatch: got %q, want %q", got, after)
		}

		combSpans, combMarkers := diffspans.BuildSpansWith(res.Segments, diffspans.Combined, tok, s.Attr{}, startRune, muted)
		verifySpanAndMarkerInvariants(t, res.Segments, combSpans, combMarkers, startRune, true)
	})
}

func FuzzFormatWhitespaceAndSyntheticSpans(f *testing.F) {
	f.Add(" \t\r\n", "  body  ", "\ttrail\r", uint8(0), false, uint8(0))
	f.Add("👨‍👩‍👧‍👦 ", "\r\n", " e\u0301 ", uint8(1), true, uint8(12))
	f.Add("", "", "", uint8(2), false, uint8(5))
	f.Add("\u00a0\u3000", " \r\r\n\t ", "中文", uint8(0), true, uint8(3))
	f.Add("\xef", "\x80", "\xb0", uint8(0), true, uint8(73))

	modes := []*theme.Tokens{
		nil,
		theme.Resolve(theme.AppearanceLight, false),
		theme.Resolve(theme.AppearanceDark, true),
		theme.Resolve(theme.AppearanceBlack, true),
	}

	f.Fuzz(func(t *testing.T, a, b, c string, rawDisp uint8, muted bool, rawStart uint8) {
		if len(a) > 4096 || len(b) > 4096 || len(c) > 4096 {
			return
		}
		for _, text := range []string{a, b, c} {
			for _, ins := range []bool{false, true} {
				out := diffspans.FormatWhitespace(text, ins)
				if utf8.ValidString(text) && !utf8.ValidString(out) {
					t.Fatalf("FormatWhitespace broke valid UTF-8 for %q (inserted=%t): %q", text, ins, out)
				}
			}
			_ = diffspans.IsWhitespaceOnly(text)
		}

		segs := []textdiffcore.Segment{
			{Kind: textdiffcore.Equal, Text: a},
			{Kind: textdiffcore.Delete, Text: b},
			{Kind: textdiffcore.Insert, Text: c},
		}
		disp := diffspans.Display(rawDisp % 3)
		tok := modes[int(rawDisp/3)%len(modes)]
		startRune := int(rawStart)
		allValid := utf8.ValidString(a) && utf8.ValidString(b) && utf8.ValidString(c)

		spans, markers := diffspans.BuildSpansWith(segs, disp, tok, s.Attr{}, startRune, muted)
		switch disp {
		case diffspans.OriginalOnly:
			if utf8.ValidString(a) && utf8.ValidString(b) {
				assertSpansValidUTF8(t, "OriginalOnly", spans)
			}
			if len(markers) != 0 || concatSpans(spans) != a+b {
				t.Fatalf("OriginalOnly failed: got=%q want=%q markers=%d", concatSpans(spans), a+b, len(markers))
			}
		case diffspans.ReplacementOnly:
			if utf8.ValidString(a) && utf8.ValidString(c) {
				assertSpansValidUTF8(t, "ReplacementOnly", spans)
			}
			if len(markers) != 0 || concatSpans(spans) != a+c {
				t.Fatalf("ReplacementOnly failed: got=%q want=%q markers=%d", concatSpans(spans), a+c, len(markers))
			}
		default:
			verifySpanAndMarkerInvariants(t, segs, spans, markers, startRune, allValid)
		}
	})
}
