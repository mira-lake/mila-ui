package codeblockcore

import (
	"math"
	"strings"
	"testing"
)

func TestSourceClassifyPrefixScanAndOffsets(t *testing.T) {
	if got := ClassifySourceUpdate(true, "a", "a", 0); got != SourceUnchanged {
		t.Fatalf("ClassifySourceUpdate unchanged = %v", got)
	}
	if got := ClassifySourceUpdate(false, "", "a", 0); got != SourceInitial {
		t.Fatalf("ClassifySourceUpdate initial = %v", got)
	}
	if got := ClassifySourceUpdate(true, "a", "ab", 0); got != SourceAppended {
		t.Fatalf("ClassifySourceUpdate appended = %v", got)
	}
	if got := ClassifySourceUpdate(true, "b", "a\nb", 2); got != SourcePrefixed {
		t.Fatalf("ClassifySourceUpdate prefixed = %v", got)
	}
	if got := ClassifySourceUpdate(true, "a", "x", 0); got != SourceUnrelated {
		t.Fatalf("ClassifySourceUpdate unrelated = %v", got)
	}
	if got := ClassifySourceUpdate(true, "", "x", 0); got != SourceUnrelated {
		t.Fatalf("ClassifySourceUpdate empty-prev = %v", got)
	}

	// RestoredPrefix edge cases.
	for _, tc := range []struct {
		prev, next, want string
	}{
		{"", "a\nb\n", ""},
		{"a\n", "a\nb\n", ""},
		{"a\n", "a\n", ""}, // valid empty prefix (identical snapshot)
		{"body\n", "head1\nhead2\nbody\ntail\n", "head1\nhead2\n"},
		{"body\r\n", "head\r\nbody\r\ntail\r\n", "head\r\n"},
		{"body\r", "head\rbody\rtail\r", "head\r"},
		{"\nbody", "head\r\nbody", ""},         // CR cannot split CRLF when prev starts with LF
		{"body", "prefix_body", ""},            // not line-aligned
		{"dup\n", "head\ndup\nmid\ndup\n", ""}, // non-unique occurrence rejected
		{"line\n", "xline\n\nline\n", ""},      // repeated substring with only one line-aligned occurrence (second)
		{"line\n", "head\nline\nxline\n", ""},  // repeated substring with only one line-aligned occurrence (first)
		{"missing", "head\nother\n", ""},       // absent
	} {
		if got := RestoredPrefix(tc.prev, tc.next); got != tc.want {
			t.Errorf("RestoredPrefix(%q, %q) = %q, want %q", tc.prev, tc.next, got, tc.want)
		}
	}

	// ScanSource & CRLF offset round-trip.
	for _, src := range []string{"", "a\nb\n", "a\r\n中文\r\n", "a\rb\r\r\nc", "\r\n\r\n"} {
		breaks, meta := ScanSource(nil, src, 0)
		if meta.PureLF != !strings.Contains(src, "\r") {
			t.Errorf("%q PureLF = %t", src, meta.PureLF)
		}
		for i := 0; i <= len(src); i++ {
			if i > 0 && i < len(src) && src[i-1] == '\r' && src[i] == '\n' {
				// Inside CRLF resolves to the start of the newline.
				if got := ViewOffset(len(src), breaks, i); got != ViewOffset(len(src), breaks, i-1) {
					t.Errorf("%q mid-CRLF offset %d -> %d, want %d", src, i, got, ViewOffset(len(src), breaks, i-1))
				}
				continue
			}
			if got := RawOffset(len(src), breaks, ViewOffset(len(src), breaks, i)); got != i {
				t.Errorf("%q round-trip(%d) = %d", src, i, got)
			}
		}
	}

	// PrefixLines counting across LF, CRLF, bare CR, and clamped prefixBytes.
	_, m1 := ScanSource(nil, "a\r\nb\rc\nd", 7)
	if m1.Lines != 4 || m1.PrefixLines != 3 || m1.PureLF || !m1.ValidUTF8 {
		t.Fatalf("ScanSource mixed = %+v", m1)
	}
	_, mNeg := ScanSource(nil, "a\nb", -10)
	if mNeg.PrefixLines != 0 || mNeg.Lines != 2 || !mNeg.PureLF {
		t.Fatalf("ScanSource neg prefix = %+v", mNeg)
	}
	_, mOver := ScanSource(nil, "a\nb\n", 999)
	if mOver.PrefixLines != 2 {
		t.Fatalf("ScanSource huge prefix = %+v", mOver)
	}

	// Oversized breaks slice shrinks cleanly.
	big, _ := ScanSource(nil, strings.Repeat("x\r\n", 4096), 0)
	if cap(big) <= 1024 {
		t.Fatalf("expected large cap, got %d", cap(big))
	}
	shrunkNil, _ := ScanSource(big, "a\nb\n", 0)
	if shrunkNil != nil || cap(shrunkNil) != 0 {
		t.Fatalf("empty shrunk breaks = len %d cap %d, want nil", len(shrunkNil), cap(shrunkNil))
	}
	shrunkSmall, _ := ScanSource(big, "a\r\nb\r\n", 0)
	if len(shrunkSmall) != 2 || cap(shrunkSmall) > 1024 {
		t.Fatalf("small shrunk breaks = len %d cap %d", len(shrunkSmall), cap(shrunkSmall))
	}

	// AppendLFInfo positive and negative table cases.
	for _, tc := range []struct {
		name              string
		pureLF, validUTF8 bool
		tail              string
		wantAdded         int
		wantOK            bool
	}{
		{"valid-empty-tail", true, true, "", 0, true},
		{"valid-multi-lf", true, true, "one\ntwo\n", 2, true},
		{"impure-base", false, true, "a\n", 0, false},
		{"invalid-utf8-base", true, false, "a\n", 0, false},
		{"crlf-tail", true, true, "a\r\n", 0, false},
		{"bare-cr-tail", true, true, "a\rb\n", 0, false},
		{"invalid-utf8-tail", true, true, "a\xff\n", 0, false},
		{"truncated-utf8-tail", true, true, "\xe4\xb8", 0, false},
	} {
		gotAdded, gotOK := AppendLFInfo(tc.pureLF, tc.validUTF8, tc.tail)
		if gotAdded != tc.wantAdded || gotOK != tc.wantOK {
			t.Errorf("AppendLFInfo[%s](%t,%t,%q) = (%d,%t), want (%d,%t)",
				tc.name, tc.pureLF, tc.validUTF8, tc.tail, gotAdded, gotOK, tc.wantAdded, tc.wantOK)
		}
	}

	// Offset clamping edge cases.
	if got := RawOffset(0, nil, 5); got != 0 {
		t.Fatalf("RawOffset(0) = %d", got)
	}
	if got := RawOffset(2, []int{0, 1, 2}, 1); got != 0 {
		t.Fatalf("RawOffset(breaks>=len) = %d", got)
	}
	if got := RawOffset(5, nil, math.MinInt); got != 0 {
		t.Fatalf("RawOffset(MinInt) = %d", got)
	}
	if got := RawOffset(5, nil, math.MaxInt); got != 5 {
		t.Fatalf("RawOffset(MaxInt) = %d", got)
	}
	if got := ViewOffset(0, nil, 5); got != 0 {
		t.Fatalf("ViewOffset(0) = %d", got)
	}
	if got := ViewOffset(5, nil, math.MinInt); got != 0 {
		t.Fatalf("ViewOffset(MinInt) = %d", got)
	}
	if got := ViewOffset(5, nil, math.MaxInt); got != 5 {
		t.Fatalf("ViewOffset(MaxInt) = %d", got)
	}

	// HasTrailingEmptyLine.
	if !HasTrailingEmptyLine("a\n", 2) || !HasTrailingEmptyLine("a\r", 2) || !HasTrailingEmptyLine("a\r\n", 2) {
		t.Fatal("HasTrailingEmptyLine missed trailing newline")
	}
	if HasTrailingEmptyLine("", 1) || HasTrailingEmptyLine("a", 1) || HasTrailingEmptyLine("a\nb", 2) || HasTrailingEmptyLine("\n", 1) {
		t.Fatal("HasTrailingEmptyLine false positive")
	}
}

func TestLayoutScrollAndHeaderHelpers(t *testing.T) {
	if !NeedsWrappedHeight(0, true, true) || !NeedsWrappedHeight(float32(math.NaN()), true, true) ||
		NeedsWrappedHeight(120, true, true) || NeedsWrappedHeight(0, false, true) || NeedsWrappedHeight(0, true, false) {
		t.Fatal("NeedsWrappedHeight mismatch")
	}

	// Explicit finite height bypasses auto calculation.
	h, lim, auto := ViewportHeight(180, 0, 13, 1.5, 10, false, 0)
	if h != 180 || lim != 320 || auto {
		t.Fatalf("explicit height = (%v, %v, %t)", h, lim, auto)
	}
	// Standard auto height clamps to [84, max(limit, 84)].
	h, lim, auto = ViewportHeight(float32(math.NaN()), float32(math.Inf(1)), 13, 1.5, 1, false, 0)
	if h != 84 || lim != 320 || !auto {
		t.Fatalf("standard single-line auto = (%v, %v, %t)", h, lim, auto)
	}
	// Compact single line uses content height (1*13*1.5 + 12 = 31.5).
	h, lim, auto = ViewportHeight(0, 140, 13, 1.5, 1, true, 0)
	if h != 31.5 || lim != 140 || !auto {
		t.Fatalf("compact single-line auto = (%v, %v, %t)", h, lim, auto)
	}
	// Compact wrapped honors wrappedBottom up to limit.
	h, _, _ = ViewportHeight(0, 140, 13, 1.5, 1, true, 90)
	if h != 102 {
		t.Fatalf("compact wrapped = %v, want 102", h)
	}
	// Extreme overflow and negative inputs stay finite and clamped.
	h, _, _ = ViewportHeight(0, 200, math.MaxFloat32, 2, 1000, true, math.MaxFloat64)
	if h != 200 {
		t.Fatalf("overflow compact height = %v, want 200", h)
	}
	h, _, _ = ViewportHeight(0, 200, -5, float32(math.NaN()), -3, true, math.NaN())
	if h != 12 {
		t.Fatalf("negative/NaN compact height = %v, want 12", h)
	}

	// ExpandHeightForFind.
	if got := ExpandHeightForFind(31.5, 140); got != 104 {
		t.Fatalf("ExpandHeightForFind(31.5, 140) = %v", got)
	}
	if got := ExpandHeightForFind(31.5, 80); got != 80 {
		t.Fatalf("ExpandHeightForFind(31.5, 80) = %v", got)
	}
	if got := ExpandHeightForFind(float32(math.NaN()), -1); got != 104 {
		t.Fatalf("ExpandHeightForFind(NaN, -1) = %v", got)
	}

	// DockedFindFits checks bar + one line against fixed and auto height budgets.
	if !DockedFindFits(84, 0, 13, 1.5, 38, false) || !DockedFindFits(64, 0, 13, 1.5, 38, false) ||
		DockedFindFits(48, 0, 13, 1.5, 38, false) || DockedFindFits(76, 0, 13, 1.5, 66, false) ||
		!DockedFindFits(0, 140, 13, 1.5, 65, true) || DockedFindFits(0, 75, 13, 1.5, 65, true) ||
		!DockedFindFits(64, 0, 13, 1.5, float32(math.NaN()), false) {
		t.Fatal("DockedFindFits mismatch")
	}

	// ClampLineIndex, UpperThirdScrollY, EndScrollY, AtEnd.
	if ClampLineIndex(0, 10) != 0 || ClampLineIndex(1, 10) != 0 || ClampLineIndex(10, 10) != 9 ||
		ClampLineIndex(99, 10) != 9 || ClampLineIndex(5, 0) != 0 || ClampLineIndex(math.MinInt, 5) != 0 {
		t.Fatal("ClampLineIndex mismatch")
	}
	if got := UpperThirdScrollY(300, 1000, 300); got != 200 {
		t.Fatalf("UpperThirdScrollY = %v, want 200", got)
	}
	if got := UpperThirdScrollY(50, 1000, 300); got != 0 {
		t.Fatalf("UpperThirdScrollY top clamp = %v, want 0", got)
	}
	if got := UpperThirdScrollY(950, 1000, 300); got != 700 {
		t.Fatalf("UpperThirdScrollY bottom clamp = %v, want 700", got)
	}
	if got := UpperThirdScrollY(math.NaN(), 1000, 300); got != 0 {
		t.Fatalf("UpperThirdScrollY(NaN) = %v", got)
	}
	if got := EndScrollY(1000, 300); got != 700 {
		t.Fatalf("EndScrollY = %v, want 700", got)
	}
	if got := EndScrollY(100, 300); got != 0 {
		t.Fatalf("EndScrollY short = %v, want 0", got)
	}
	if got := EndScrollY(100, -10); got != 100 {
		t.Fatalf("EndScrollY neg viewport = %v, want 100", got)
	}
	if got := EndScrollY(math.NaN(), 100); got != 0 {
		t.Fatalf("EndScrollY(NaN) = %v", got)
	}
	if !AtEnd(false, 1000, 300, 0) || !AtEnd(true, 1000, 0, 0) || !AtEnd(true, 1000, 300, 699.5) ||
		AtEnd(true, 1000, 300, 698) || !AtEnd(true, math.NaN(), 300, 0) {
		t.Fatal("AtEnd mismatch")
	}

	// Header & label helpers.
	if !IsDiffLanguage("diff", "") || !IsDiffLanguage("DIFF", "") || !IsDiffLanguage("", "Diff") || IsDiffLanguage("go", "go") {
		t.Fatal("IsDiffLanguage mismatch")
	}
	if AccessibleLabel("L", "T", "F") != "L" || AccessibleLabel("", "T", "F") != "T" || AccessibleLabel("", "", "F") != "F" {
		t.Fatal("AccessibleLabel mismatch")
	}
	if LanguageLabel("go", "Go", "Plain") != "Go" || LanguageLabel("go", "", "Plain") != "go" || LanguageLabel("", "", "Plain") != "Plain" {
		t.Fatal("LanguageLabel mismatch")
	}
	if CompactToolSuffix(true, "Result") != " · Result" || CompactToolSuffix(false, "Result") != "" || CompactToolSuffix(true, "") != "" {
		t.Fatal("CompactToolSuffix mismatch")
	}
	if CompactToolLabel("Wrap", true, "Result") != "Wrap · Result" || CompactToolLabel("Wrap", false, "Result") != "Wrap" || CompactToolLabel("Wrap", true, "") != "Wrap" {
		t.Fatal("CompactToolLabel mismatch")
	}
}
