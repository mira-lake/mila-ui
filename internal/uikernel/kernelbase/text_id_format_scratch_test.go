package kernelbase

import (
	"strconv"
	"strings"
	"testing"
)

func TestFoldQueryTurkishKelvinRTLAndStreaming(t *testing.T) {
	// Empty / whitespace queries.
	empty := CompileFoldQuery("   \t\n ")
	if !empty.Empty() {
		t.Fatal("empty FoldQuery should report Empty")
	}
	if state, ok := empty.FeedRune(0, 'x'); state != 0 || !ok {
		t.Fatalf("empty FeedRune = (%d, %v)", state, ok)
	}
	if _, ok := empty.FeedString(0, "anything"); !ok {
		t.Fatal("empty FoldQuery.FeedString should match")
	}

	// Turkish dotted capital I (U+0130, 2 UTF-8 bytes) matches ASCII i/I.
	qI := CompileFoldQuery("ist")
	if _, ok := qI.FeedString(0, "İstanbul"); !ok {
		t.Fatal("FoldQuery('ist') failed to match 'İstanbul'")
	}

	// Kelvin sign (U+212A, 3 UTF-8 bytes) folds to ASCII K/k via SimpleFold.
	qK := CompileFoldQuery("kelvin")
	kelvin := "\u212aelvin"
	if _, ok := qK.FeedString(0, kelvin); canonicalFoldRune('\u212a') != 'K' || canonicalFoldRune('k') != 'K' || !ok {
		t.Fatal("Kelvin sign folding failed")
	}

	// RTL (Hebrew / Arabic) matching.
	qRTL := CompileFoldQuery("עולם")
	if _, ok := qRTL.FeedString(0, "שלום עולם"); !ok {
		t.Fatal("RTL query failed to match")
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
}

func TestNormalizeAndCJK(t *testing.T) {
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
