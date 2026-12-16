package kernelbase

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestFoldQueryTurkishKelvinRTLAndHighlights(t *testing.T) {
	// Empty / whitespace queries.
	empty := CompileFoldQuery("   \t\n ")
	if !empty.Empty() || !empty.match("anything") || !empty.match("") {
		t.Fatal("empty FoldQuery should match all inputs")
	}
	if state, ok := empty.FeedRune(0, 'x'); state != 0 || !ok {
		t.Fatalf("empty FeedRune = (%d, %v)", state, ok)
	}
	if spans := empty.highlightSpans("", nil); spans != nil {
		t.Fatalf("HighlightSpans empty text = %+v, want nil", spans)
	}
	if spans := empty.highlightSpans("hello", nil); len(spans) != 1 || spans[0] != (HighlightSpan{Start: 0, End: 5, Matched: false}) {
		t.Fatalf("HighlightSpans empty query = %+v", spans)
	}

	// Turkish dotted capital I (U+0130, 2 UTF-8 bytes) matches ASCII i/I with exact byte spans.
	qI := CompileFoldQuery("ist")
	istanbul := "İstanbul"
	if !qI.match(istanbul) {
		t.Fatal("FoldQuery('ist') failed to match 'İstanbul'")
	}
	spans := qI.highlightSpans(istanbul, nil)
	if len(spans) != 2 || !spans[0].Matched || istanbul[spans[0].Start:spans[0].End] != "İst" ||
		spans[1].Matched || istanbul[spans[1].Start:spans[1].End] != "anbul" {
		t.Fatalf("Turkish İ HighlightSpans = %+v", spans)
	}

	// Kelvin sign (U+212A, 3 UTF-8 bytes) folds to ASCII K/k via SimpleFold.
	qK := CompileFoldQuery("kelvin")
	kelvin := "\u212aelvin"
	if CanonicalFoldRune('\u212a') != 'K' || CanonicalFoldRune('k') != 'K' || !qK.match(kelvin) {
		t.Fatal("Kelvin sign folding failed")
	}
	kSpans := qK.highlightSpans("temp "+kelvin+"!", nil)
	if len(kSpans) != 3 || kSpans[1].Matched != true || ("temp " + kelvin + "!")[kSpans[1].Start:kSpans[1].End] != kelvin {
		t.Fatalf("Kelvin HighlightSpans = %+v", kSpans)
	}

	// RTL (Hebrew / Arabic) matching and byte-accurate highlighting.
	rtlText := "שלום עולם"
	qRTL := CompileFoldQuery("עולם")
	if !qRTL.match(rtlText) {
		t.Fatal("RTL query failed to match")
	}
	rtlSpans := qRTL.highlightSpans(rtlText, nil)
	if len(rtlSpans) != 2 || rtlSpans[1].Matched != true || rtlText[rtlSpans[1].Start:rtlSpans[1].End] != "עולם" {
		t.Fatalf("RTL HighlightSpans = %+v", rtlSpans)
	}

	// Overlapping matches coalesce cleanly ("aa" in "aaa" -> single span [0, 3)).
	qAA := CompileFoldQuery("aa")
	aaSpans := qAA.highlightSpans("aaa", nil)
	if len(aaSpans) != 1 || aaSpans[0] != (HighlightSpan{Start: 0, End: 3, Matched: true}) {
		t.Fatalf("overlapping HighlightSpans = %+v", aaSpans)
	}

	// Multi-field streaming with FeedString + FeedRune without concatenation.
	qCross := CompileFoldQuery("foo bar")
	st, ok := qCross.FeedString(0, "prefix foo")
	if ok {
		t.Fatal("should not match before separator and second word")
	}
	st, ok = qCross.FeedRune(st, ' ')
	if ok {
		t.Fatal("should not match on space alone")
	}
	_, ok = qCross.FeedString(st, "BAR suffix")
	if !ok {
		t.Fatal("streaming cross-field match failed")
	}

	// Out-of-range caller state never panics.
	if _, ok := qCross.FeedRune(-5, 'f'); ok {
		t.Fatal("unexpected match on single rune")
	}
	if _, ok := qCross.FeedString(999, "foo bar"); !ok {
		t.Fatal("clamped bad state should still match")
	}

	// Short label highlighting stays allocation-free when reusing dst.
	qShort := CompileFoldQuery("ab")
	var scratch [8]HighlightSpan
	if allocs := testing.AllocsPerRun(50, func() {
		_ = qShort.highlightSpans("xxAByyAbzz", scratch[:0])
	}); allocs != 0 {
		t.Fatalf("HighlightSpans allocated %.1f times, want 0", allocs)
	}
}

func TestContainsCompareNormalizeAndCJK(t *testing.T) {
	if got := NormalizeQuery("  Hello World "); got != "hello world" {
		t.Fatalf("NormalizeQuery = %q", got)
	}
	if allocs := testing.AllocsPerRun(50, func() {
		if NormalizeQuery("already-lower") != "already-lower" {
			t.Fatal("unexpected normalize result")
		}
	}); allocs != 0 {
		t.Fatalf("NormalizeQuery already-lower ASCII allocated %.1f times", allocs)
	}

	// Short ASCII path, long repetitive anti-quadratic path (>16 bytes), and Unicode path.
	if !containsFold("Hello World", "world") || containsFold("Hello", "world") || !containsFold("anything", "") {
		t.Fatal("ContainsFold short ASCII mismatch")
	}
	longNeedle := strings.Repeat("a", 24) + "b"
	longHay := strings.Repeat("A", 128) + "B"
	if !containsFold(longHay, longNeedle) || containsFold(strings.Repeat("A", 128), longNeedle) {
		t.Fatal("ContainsFold long ASCII mismatch")
	}
	if !containsFold("Café Menu", "café") {
		t.Fatal("ContainsFold Unicode mismatch")
	}
	if allocs := testing.AllocsPerRun(50, func() {
		_ = containsFold("Hello World", "world")
	}); allocs != 0 {
		t.Fatalf("ContainsFold short ASCII allocated %.1f times", allocs)
	}

	if compareFold("abc", "ABC") != 0 || compareFold("abc", "abd") >= 0 || compareFold("abd", "ABC") <= 0 || compareFold("ab", "abc") >= 0 {
		t.Fatal("CompareFold ASCII mismatch")
	}
	if compareFold("Ä", "ä") != 0 {
		t.Fatal("CompareFold Unicode mismatch")
	}
	// SimpleFold parity with FoldQuery (long s U+017F vs 's', final sigma U+03C2 vs U+03C3).
	if !containsFold("ſample", "s") || !containsFold("λόγος", "σ") {
		t.Fatal("ContainsFold failed SimpleFold parity for ſ/s or ς/σ")
	}
	if compareFold("ſ", "s") != 0 || compareFold("ς", "σ") != 0 {
		t.Fatal("CompareFold failed SimpleFold parity for ſ/s or ς/σ")
	}
	if containsFold("foo", "   ") {
		t.Fatal("ContainsFold must not trim literal whitespace needle")
	}

	if !IsASCII("abc123!~") || IsASCII("café") || ToLowerASCII('Z') != 'z' || ToLowerASCII('a') != 'a' || ToLowerASCII('9') != '9' {
		t.Fatal("IsASCII / ToLowerASCII mismatch")
	}

	for _, r := range []rune{'中', 'あ', 'カ', '한'} {
		if !IsCJKWordRune(r) {
			t.Fatalf("IsCJKWordRune(%q) = false, want true", r)
		}
	}
	for _, r := range []rune{'a', '1', ' ', '。', 'é'} {
		if IsCJKWordRune(r) {
			t.Fatalf("IsCJKWordRune(%q) = true, want false", r)
		}
	}
}

func TestIdentityTrackerSetAndKeyEncoding(t *testing.T) {
	// OccurrenceTracker small inline path (zero allocs) + overflow promotion + shrink on Reset.
	var tr OccurrenceTracker
	k1 := tr.Next("a")
	k2 := tr.Next("a")
	if k1 != (IdentityKey{ID: "a", Occurrence: 1}) || k2 != (IdentityKey{ID: "a", Occurrence: 2}) || !k1.Valid() {
		t.Fatalf("OccurrenceTracker duplicate keys = %+v, %+v", k1, k2)
	}
	tr.Reset()
	if allocs := testing.AllocsPerRun(20, func() {
		tr.Reset()
		for i := range 16 {
			tr.Next(FormatTwoDigits(i))
		}
	}); allocs != 0 {
		t.Fatalf("OccurrenceTracker small path allocated %.1f times, want 0", allocs)
	}
	// Promote past 16 and past 256 then verify Reset shrinks overflow map.
	tr.Reset()
	for i := range 300 {
		k := tr.Next("id-" + strconv.Itoa(i))
		if k.Occurrence != 1 {
			t.Fatalf("unexpected duplicate occurrence for %d: %+v", i, k)
		}
	}
	if tr.overflow == nil {
		t.Fatal("expected overflow map after 300 distinct IDs")
	}
	tr.Reset()
	if tr.overflow != nil {
		t.Fatal("expected overflow map to drop after peak > 256")
	}

	// SmallStringSet small path, caller slice isolation, overflow, and shrink.
	var set SmallStringSet
	src := []string{"alpha", "beta"}
	set.Reset(src)
	src[0] = "mutated"
	if !set.Contains("alpha") || set.Contains("mutated") || !set.Contains("beta") {
		t.Fatal("SmallStringSet small path failed or aliased caller slice")
	}
	big := make([]string, 300)
	for i := range big {
		big[i] = "item-" + strconv.Itoa(i)
	}
	set.Reset(big)
	if !set.Contains("item-0") || !set.Contains("item-299") || set.Contains("missing") {
		t.Fatal("SmallStringSet large set lookup failed")
	}
	set.Reset(nil)
	if set.set != nil || set.Contains("item-0") {
		t.Fatal("SmallStringSet did not shrink/clear after peak > 256")
	}

	// CleanKeyPart matches keyutil.KeyPart contract.
	if CleanKeyPart("item-123") != "item-123" || CleanKeyPart("") != "" || CleanKeyPart("界面") != "界面" {
		t.Fatal("CleanKeyPart clean inputs altered")
	}
	for _, dirty := range []string{"~", "|", "a\x00b", "a\nb", "\xff", strings.Repeat("a", 41)} {
		got := CleanKeyPart(dirty)
		if !strings.HasPrefix(got, "~") || strings.ContainsRune(got, '|') {
			t.Fatalf("CleanKeyPart(%q) = %q, want hashed '~...' without '|'", dirty, got)
		}
	}

	// HashKeyParts length framing prevents concatenation collisions.
	if HashKeyParts("a", "bc") == HashKeyParts("ab", "c") {
		t.Fatal("HashKeyParts collided across length boundary")
	}
	if got := HashKeyParts("a", "bc"); got != "39c6949a7c839820" {
		t.Fatalf("HashKeyParts('a','bc') = %q, want 39c6949a7c839820", got)
	}

	// EncodeScopedKey & EncodeOccurrence injectivity across NUL bytes, delimiters, and explicit flags.
	scoped := []IdentityKey{
		{ID: "", Occurrence: 1},
		{ID: "a", Occurrence: 1},
		{ID: "a", Occurrence: 2},
		{ID: "a|1", Occurrence: 1},
		{ID: "a\x001", Occurrence: 1},
		{ID: "a\x002", Occurrence: 1},
		{ID: "~3-abc", Occurrence: 1},
		{ID: "e|a", Occurrence: 1},
	}
	seen := make(map[string]IdentityKey, len(scoped))
	for _, k := range scoped {
		enc := encodeScopedKey("k:", k)
		if prev, dup := seen[enc]; dup {
			t.Fatalf("EncodeScopedKey collision: %+v vs %+v -> %q", prev, k, enc)
		}
		seen[enc] = k
	}

	if encodeScopedKey("a", IdentityKey{ID: "bc", Occurrence: 1}) == encodeScopedKey("ab", IdentityKey{ID: "c", Occurrence: 1}) {
		t.Fatal("EncodeScopedKey collided across prefix/ID boundary")
	}
	if encodeOccurrence("a", "bc", true, 1) == encodeOccurrence("ab", "c", true, 1) {
		t.Fatal("EncodeOccurrence collided across prefix/ID boundary")
	}
	occSeen := make(map[string]string)
	for _, explicit := range []bool{false, true} {
		for _, id := range []string{"", "a", "a|0", "a\x00b", "e|a", "a|e"} {
			for _, occ := range []int{0, 1} {
				enc := encodeOccurrence("p:", id, explicit, occ)
				desc := strconv.FormatBool(explicit) + ":" + id + ":" + strconv.Itoa(occ)
				if prev, dup := occSeen[enc]; dup {
					t.Fatalf("EncodeOccurrence collision: %s vs %s -> %q", prev, desc, enc)
				}
				occSeen[enc] = desc
			}
		}
	}
}

func TestFormatAndScratchHelpers(t *testing.T) {
	if JoinPairMiddleDot("a", "b") != "a · b" || JoinPairMiddleDot("a", "") != "a" || JoinPairMiddleDot("", "b") != "b" || JoinPairMiddleDot("", "") != "" {
		t.Fatal("JoinPairMiddleDot mismatch")
	}
	// Preserves caller whitespace without trimming.
	if got := JoinPairMiddleDot("  a ", " b  "); got != "  a  ·  b  " {
		t.Fatalf("JoinPairMiddleDot trimmed content: %q", got)
	}
	if JoinMiddleDot() != "" || JoinMiddleDot("", "") != "" || JoinMiddleDot("", "only", "") != "only" || JoinMiddleDot("a", "", "b", "c") != "a · b · c" {
		t.Fatal("JoinMiddleDot mismatch")
	}
	if FormatTwoDigits(0) != "00" || FormatTwoDigits(7) != "07" || FormatTwoDigits(99) != "99" || FormatTwoDigits(100) != "100" || FormatTwoDigits(-5) != "-5" {
		t.Fatal("FormatTwoDigits mismatch")
	}
	if allocs := testing.AllocsPerRun(50, func() {
		_ = FormatTwoDigits(42)
	}); allocs != 0 {
		t.Fatalf("FormatTwoDigits(42) allocated %.1f times, want 0", allocs)
	}

	// Scratch slice helpers.
	buf := make([]string, 2, 8)
	buf[0], buf[1] = "keep", "secret"
	reused := ResetStringSlice(buf, 8)
	if len(reused) != 0 || cap(reused) != 8 {
		t.Fatalf("ResetStringSlice reuse = len %d cap %d", len(reused), cap(reused))
	}
	if reused[:2][0] != "" || reused[:2][1] != "" {
		t.Fatal("ResetStringSlice did not zero elements")
	}
	if ResetStringSlice(buf, 4) != nil || ResetStringSlice(buf, 0) != nil {
		t.Fatal("ResetStringSlice should drop slice exceeding maxRetain")
	}

	ibuf := make([]int, 3, 8)
	if r := resetIntSlice(ibuf, 8); len(r) != 0 || cap(r) != 8 {
		t.Fatalf("ResetIntSlice reuse = len %d cap %d", len(r), cap(r))
	}
	if resetIntSlice(ibuf, 4) != nil || resetIntSlice(nil, 8) != nil {
		t.Fatal("ResetIntSlice drop mismatch")
	}

	if !StringsEqual(nil, []string{}) || !StringsEqual([]string{"a", "b"}, []string{"a", "b"}) || StringsEqual([]string{"a"}, []string{"b"}) {
		t.Fatal("StringsEqual mismatch")
	}
	if !StringsContains([]string{"x", "y"}, "y") || StringsContains([]string{"x", "y"}, "z") || StringsIndex([]string{"x", "y"}, "y") != 1 || StringsIndex(nil, "a") != -1 {
		t.Fatal("StringsContains / StringsIndex mismatch")
	}
	if StringsClone(nil) != nil {
		t.Fatal("StringsClone(nil) should be nil")
	}
	emptyClone := StringsClone([]string{})
	if emptyClone == nil || len(emptyClone) != 0 {
		t.Fatal("StringsClone([]string{}) should preserve non-nil empty")
	}
	orig := []string{"one", "two"}
	cloned := StringsClone(orig)
	cloned[0] = "changed"
	if orig[0] != "one" {
		t.Fatal("StringsClone aliased input slice")
	}
}

func TestCompareFoldTransitivityAndContainsLowerZeroAlloc(t *testing.T) {
	// Strict weak ordering must hold across mixed ASCII / non-ASCII keys.
	triples := [][3]string{
		{"_", "a", "b中"},
		{"_", "A", "B中"},
		{"_z", "alpha", "beta中"},
	}
	for _, tri := range triples {
		if CompareLower(tri[0], tri[1]) >= 0 {
			t.Fatalf("CompareLower(%q, %q) >= 0", tri[0], tri[1])
		}
		if CompareLower(tri[1], tri[2]) >= 0 {
			t.Fatalf("CompareLower(%q, %q) >= 0", tri[1], tri[2])
		}
		if CompareLower(tri[0], tri[2]) >= 0 {
			t.Fatalf("CompareLower transitivity broken: %q vs %q >= 0", tri[0], tri[2])
		}
		if CompareLower(tri[2], tri[0]) <= 0 {
			t.Fatalf("CompareLower antisymmetry broken: %q vs %q <= 0", tri[2], tri[0])
		}
	}
	// CompareFold must also satisfy strict weak ordering across mixed ASCII/Unicode keys ("a" < "b中" < "_").
	if compareFold("a", "b中") >= 0 || compareFold("b中", "_") >= 0 || compareFold("a", "_") >= 0 {
		t.Fatal("CompareFold transitivity broken across mixed ASCII/Unicode keys")
	}

	// ContainsLower matches strings.ToLower without SimpleFold expansions.
	if ContainsLower("ſpec", "spec") {
		t.Fatal("ContainsLower must not fold long-s 'ſ' onto 's'")
	}
	if !ContainsLower("Spec", "spec") {
		t.Fatal("ContainsLower failed on ASCII case difference")
	}
	if ContainsLower("ςύνοψη", "σύν") {
		t.Fatal("ContainsLower must not fold final sigma 'ς' onto 'σ'")
	}
	if !ContainsLower("Σύνοψη", "σύν") || !ContainsLower("İstanbul", "istanbul") || !ContainsLower("Kelvin", "kelvin") {
		t.Fatal("ContainsLower failed ToLower Unicode parity")
	}

	// Long pure-ASCII queries (>16 bytes) must stay zero-alloc in ContainsLower and LowerQuery.
	longNeedle := "workspace-session-controller-feature-branch"
	longHaystack := "prefix/repo/Workspace-Session-Controller-Feature-Branch/main.go"
	if !ContainsLower(longHaystack, longNeedle) {
		t.Fatal("ContainsLower failed on long ASCII match")
	}
	if allocs := testing.AllocsPerRun(50, func() {
		if !ContainsLower(longHaystack, longNeedle) {
			t.Fatal("unexpected mismatch")
		}
	}); allocs != 0 {
		t.Fatalf("ContainsLower long ASCII allocs = %v, want 0", allocs)
	}
	lq := CompileLowerQuery(longNeedle)
	if allocs := testing.AllocsPerRun(50, func() {
		if !lq.Match(longHaystack) {
			t.Fatal("unexpected LowerQuery mismatch")
		}
	}); allocs != 0 {
		t.Fatalf("LowerQuery.Match long ASCII allocs = %v, want 0", allocs)
	}
}

func TestContainsFoldLongRepetitiveASCIIAndEdgeCases(t *testing.T) {
	for _, tc := range [][2]string{
		{"", ""},
		{"abc", ""},
		{"", "a"},
		{"ab", "abc"},
		{"Hello World", "world"},
		{"Hello World", "worx"},
		{"Über", "über"},
	} {
		want := strings.Contains(strings.ToLower(tc[0]), tc[1])
		if got := containsFold(tc[0], tc[1]); got != want {
			t.Fatalf("containsFold(%q, %q) = %v, want %v", tc[0], tc[1], got, want)
		}
	}

	haystack := strings.Repeat("a", 40000) + "b"
	upperHaystack := strings.Repeat("A", 40000) + "B"
	hitNeedle := strings.Repeat("a", 20000) + "b"
	missNeedle := strings.Repeat("a", 20000) + "c"

	if !containsFold(haystack, hitNeedle) {
		t.Fatal("long repetitive ASCII match failed")
	}
	if !containsFold(upperHaystack, hitNeedle) {
		t.Fatal("long repetitive uppercase ASCII match failed")
	}
	if containsFold(haystack, missNeedle) {
		t.Fatal("long repetitive ASCII mismatch unexpectedly matched")
	}
	exactShort := strings.Repeat("a", 15) + "b"
	exactLong := strings.Repeat("a", 16) + "b"
	for _, needle := range []string{exactShort, exactLong} {
		for _, hay := range []string{strings.Repeat("A", 64) + "B", strings.Repeat("A", 64) + "C"} {
			want := strings.Contains(strings.ToLower(hay), needle)
			if got := containsFold(hay, needle); got != want {
				t.Fatalf("containsFold(len=%d, len=%d) = %v, want %v", len(hay), len(needle), got, want)
			}
		}
	}
}

func TestFoldQueryHighlightSpansLongUnicodeAndCoalescing(t *testing.T) {
	var spans []HighlightSpan
	if got := CompileFoldQuery("beta").highlightSpans("", spans); got != nil {
		t.Fatalf("empty text spans = %+v, want nil", got)
	}
	if got := CompileFoldQuery("").highlightSpans("Hello", spans); len(got) != 1 || got[0] != (HighlightSpan{Start: 0, End: 5, Matched: false}) {
		t.Fatalf("empty query spans = %+v", got)
	}
	if got := CompileFoldQuery("a").highlightSpans("AbBa", spans); len(got) != 3 || !got[0].Matched || got[1].Matched || !got[2].Matched {
		t.Fatalf("single rune spans = %+v", got)
	}
	if got := CompileFoldQuery("aa").highlightSpans("aaaa", spans); len(got) != 1 || got[0] != (HighlightSpan{Start: 0, End: 4, Matched: true}) {
		t.Fatalf("overlapping coalesced spans = %+v", got)
	}
	if got := CompileFoldQuery("longer-than-text").highlightSpans("short", spans); len(got) != 1 || got[0].Matched {
		t.Fatalf("too-long query spans = %+v", got)
	}
	longText := strings.Repeat("中文αβ ", 20) + "İndex"
	gotSpans := CompileFoldQuery("index").highlightSpans(longText, spans)
	if len(gotSpans) != 2 || gotSpans[0].Matched || !gotSpans[1].Matched || longText[gotSpans[1].Start:gotSpans[1].End] != "İndex" {
		t.Fatalf("unicode long spans = %+v", gotSpans)
	}
	for _, sp := range gotSpans {
		if !utf8.ValidString(longText[sp.Start:sp.End]) {
			t.Fatalf("span %+v splits UTF-8 rune", sp)
		}
	}
	if got := CompileFoldQuery("zzzz").highlightSpans(longText, spans); len(got) != 1 || got[0].Matched {
		t.Fatalf("non-matching long spans = %+v", got)
	}
	qEntry := CompileFoldQuery("entry")
	spanBuf := make([]HighlightSpan, 0, 8)
	spanBuf = qEntry.highlightSpans("Entry opt-1", spanBuf)
	if allocs := testing.AllocsPerRun(100, func() {
		spanBuf = qEntry.highlightSpans("Entry opt-1", spanBuf)
	}); allocs != 0 {
		t.Fatalf("highlightSpans dst reuse allocated %.2f times per run, want 0", allocs)
	}
}

func FuzzFoldQueryHighlightSpans(f *testing.F) {
	f.Add("beta", "Beta Pro")
	f.Add("İNDEX", "index")
	f.Add("中文", "中文搜索")
	f.Add("  a b ", "b")
	f.Add("\xff\xfe", "val\xfe")
	f.Add("index", "İstanbul Index")
	f.Add("aa", "aaaa")
	f.Add("k", "\u212Aelvin")
	f.Add("", "hello")
	f.Add("missing", "")
	f.Fuzz(func(t *testing.T, rawQuery, label string) {
		q := CompileFoldQuery(rawQuery)
		spans := q.highlightSpans(label, nil)
		if label == "" {
			if len(spans) != 0 {
				t.Fatalf("non-empty spans on empty label: %+v", spans)
			}
			return
		}
		cursor := 0
		anyMatched := false
		for i, sp := range spans {
			if sp.Start != cursor || sp.End <= sp.Start || sp.End > len(label) {
				t.Fatalf("invalid span[%d]=%+v for len=%d", i, sp, len(label))
			}
			if i > 0 && spans[i-1].Matched == sp.Matched {
				t.Fatalf("adjacent spans with same Matched state: %+v", spans)
			}
			if utf8.ValidString(label) && !utf8.ValidString(label[sp.Start:sp.End]) {
				t.Fatalf("span[%d]=%+v broke valid UTF-8 string", i, sp)
			}
			if sp.Matched {
				anyMatched = true
			}
			cursor = sp.End
		}
		if cursor != len(label) {
			t.Fatalf("spans ended at %d != len(%d)", cursor, len(label))
		}
		wantMatched := !q.Empty() && q.match(label)
		if anyMatched != wantMatched {
			t.Fatalf("anyMatched=%v != wantMatched=%v for query=%q label=%q", anyMatched, wantMatched, rawQuery, label)
		}
	})
}
