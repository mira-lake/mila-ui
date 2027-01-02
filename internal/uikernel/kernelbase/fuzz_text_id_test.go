package kernelbase

import (
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func refFoldRune(r rune) rune {
	if r == '\u0130' {
		return 'I'
	}
	if r < 0 || r > unicode.MaxRune {
		return r
	}
	minR := r
	for cur := unicode.SimpleFold(r); cur != r; cur = unicode.SimpleFold(cur) {
		if cur < minR {
			minR = cur
		}
	}
	return minR
}

func refFNV64a(s string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(s))
	return h.Sum64()
}

func FuzzTextMatchQueriesAndOrder(f *testing.F) {
	f.Add("ist", "İstanbul", "suffix", "Alpha", "alpha", "beta", int32('İ'), 0)
	f.Add("kelvin", "\u212aelvin", "", "_", "A", "B中", int32('K'), -5)
	f.Add("aba", "ababa", "baba", "ſpec", "spec", "Spec", int32('ſ'), 999)
	f.Add("  \t\n ", "anything", "", "ςύνοψη", "Σύνοψη", "σύν", int32('ς'), 1)
	f.Add("workspace-session-controller-feature-branch", "prefix/Workspace-Session-Controller-", "Feature-Branch/main.go", "Ⱥ", "ⱥ", "a", int32('Ⱥ'), 2)
	f.Add(strings.Repeat("AbCdEfGh", 35), strings.Repeat("x", 10)+strings.Repeat("aBcDeFgH", 35), "tail", "\xff\xfe", "\uFFFD\uFFFD", "\x80", int32(-1), 0)
	f.Add("\xff", "abc\xfe", "\x80", "עולם", "שלום", "中あカ한", int32('中'), 3)
	f.Add("İK", "ik", "IK", "", "\x00", "a", int32(0x110000), 10)

	f.Fuzz(func(t *testing.T, query, hay1, hay2, cmpA, cmpB, cmpC string, rawRune int32, badState int) {
		const maxText = 1024
		if len(query) > maxText {
			query = query[:maxText]
		}
		if len(hay1) > maxText {
			hay1 = hay1[:maxText]
		}
		if len(hay2) > maxText {
			hay2 = hay2[:maxText]
		}
		if len(cmpA) > maxText {
			cmpA = cmpA[:maxText]
		}
		if len(cmpB) > maxText {
			cmpB = cmpB[:maxText]
		}
		if len(cmpC) > maxText {
			cmpC = cmpC[:maxText]
		}

		// 1. CanonicalFoldRune, LowerRune, IsCJKWordRune, ToLowerASCII.
		r := rune(rawRune)
		fr := CanonicalFoldRune(r)
		if fr != refFoldRune(r) {
			t.Fatalf("CanonicalFoldRune(%U) = %U, want %U", r, fr, refFoldRune(r))
		}
		if CanonicalFoldRune(fr) != fr {
			t.Fatalf("CanonicalFoldRune(%U) not idempotent: %U -> %U", r, fr, CanonicalFoldRune(fr))
		}
		if r >= 0 && r <= unicode.MaxRune {
			if sf := unicode.SimpleFold(r); CanonicalFoldRune(sf) != fr {
				t.Fatalf("CanonicalFoldRune broke SimpleFold class: %U -> %U vs %U -> %U",
					r, fr, sf, CanonicalFoldRune(sf))
			}
		}
		if LowerRune(r) != unicode.ToLower(r) {
			t.Fatalf("LowerRune(%U) = %U, want %U", r, LowerRune(r), unicode.ToLower(r))
		}
		wantCJK := unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) ||
			unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r)
		if IsCJKWordRune(r) != wantCJK {
			t.Fatalf("IsCJKWordRune(%U) = %v, want %v", r, IsCJKWordRune(r), wantCJK)
		}
		b := byte(rawRune)
		wantLowerB := b
		if b >= 'A' && b <= 'Z' {
			wantLowerB = b + ('a' - 'A')
		}
		if ToLowerASCII(b) != wantLowerB {
			t.Fatalf("ToLowerASCII(%d) = %d, want %d", b, ToLowerASCII(b), wantLowerB)
		}

		// 2. FoldQuery vs independent folded-rune substring and overlapping scan oracle.
		fq := CompileFoldQuery(query)
		trimmedQ := strings.TrimSpace(query)
		if fq.Empty() != (trimmedQ == "") {
			t.Fatalf("FoldQuery(%q).Empty() = %v, want %v", query, fq.Empty(), trimmedQ == "")
		}
		var qRunes []rune
		for _, qr := range trimmedQ {
			qRunes = append(qRunes, refFoldRune(qr))
		}
		if fq.RuneCount() != len(qRunes) {
			t.Fatalf("FoldQuery(%q).RuneCount() = %d, want %d", query, fq.RuneCount(), len(qRunes))
		}
		if !fq.Equal(CompileFoldQuery(query)) {
			t.Fatalf("FoldQuery(%q).Equal(self) = false", query)
		}

		// Naive rune-slice match oracle on hay1.
		var h1Runes []rune
		for _, hr := range hay1 {
			h1Runes = append(h1Runes, refFoldRune(hr))
		}
		var wantMatches []int
		if len(qRunes) == 0 {
			for i := range h1Runes {
				wantMatches = append(wantMatches, i)
			}
		} else {
			for i := len(qRunes) - 1; i < len(h1Runes); i++ {
				if slices.Equal(h1Runes[i-len(qRunes)+1:i+1], qRunes) {
					wantMatches = append(wantMatches, i)
				}
			}
		}

		// Verify FeedRune finds every overlapping match position exactly.
		var gotMatches []int
		st := 0
		idx := 0
		for _, hr := range hay1 {
			var ok bool
			st, ok = fq.FeedRune(st, hr)
			if ok {
				gotMatches = append(gotMatches, idx)
			}
			idx++
		}
		if !slices.Equal(gotMatches, wantMatches) {
			t.Fatalf("FoldQuery(%q).FeedRune on %q matches=%v, want %v", query, hay1, gotMatches, wantMatches)
		}

		// Verify FeedString agrees with existence of match on hay1.
		wantHit1 := len(qRunes) == 0 || len(wantMatches) > 0
		if _, gotHit1 := fq.FeedString(0, hay1); gotHit1 != wantHit1 {
			t.Fatalf("FoldQuery(%q).FeedString(%q) = %v, want %v", query, hay1, gotHit1, wantHit1)
		}

		// Verify cross-chunk streaming on valid UTF-8 chunks (or raw strings that don't split a rune).
		if utf8.ValidString(hay1) && utf8.ValidString(hay2) {
			st2, hit := fq.FeedString(0, hay1)
			if !hit {
				_, hit = fq.FeedString(st2, hay2)
			}
			_, combinedHit := fq.FeedString(0, hay1+hay2)
			if hit != combinedHit {
				t.Fatalf("FoldQuery(%q) split FeedString(%q, %q) = %v, combined = %v",
					query, hay1, hay2, hit, combinedHit)
			}
		}

		// Arbitrary out-of-range caller state must never panic.
		_, _ = fq.FeedRune(badState, r)
		_, _ = fq.FeedString(badState, hay1)

		// 3. NormalizeQuery, CompileLowerQuery, LowerQuery.Match, ContainsLower, IsASCII.
		norm := NormalizeQuery(query)
		wantNorm := strings.ToLower(strings.TrimSpace(query))
		if norm != wantNorm {
			t.Fatalf("NormalizeQuery(%q) = %q, want %q", query, norm, wantNorm)
		}
		if NormalizeQuery(norm) != norm {
			t.Fatalf("NormalizeQuery(%q) not idempotent", query)
		}

		wantASCII := true
		for i := range len(hay1) {
			if hay1[i] >= utf8.RuneSelf {
				wantASCII = false
				break
			}
		}
		if IsASCII(hay1) != wantASCII {
			t.Fatalf("IsASCII(%q) = %v, want %v", hay1, IsASCII(hay1), wantASCII)
		}

		lq := CompileLowerQuery(query)
		if lq.Empty() != (trimmedQ == "") {
			t.Fatalf("LowerQuery(%q).Empty() = %v, want %v", query, lq.Empty(), trimmedQ == "")
		}
		wantLowerMatch := strings.Contains(strings.ToLower(hay1), wantNorm)
		if got := lq.Match(hay1); got != wantLowerMatch {
			t.Fatalf("LowerQuery(%q).Match(%q) = %v, want %v", query, hay1, got, wantLowerMatch)
		}
		wantContains := strings.Contains(strings.ToLower(hay1), strings.ToLower(query))
		if got := ContainsLower(hay1, query); got != wantContains {
			t.Fatalf("ContainsLower(%q, %q) = %v, want %v", hay1, query, got, wantContains)
		}

		// 4. CompareLower exact oracle + strict weak ordering (reflexive, antisymmetric, transitive).
		refCmp := func(x, y string) int {
			return strings.Compare(strings.ToLower(x), strings.ToLower(y))
		}
		ab := CompareLower(cmpA, cmpB)
		bc := CompareLower(cmpB, cmpC)
		ac := CompareLower(cmpA, cmpC)
		if ab != refCmp(cmpA, cmpB) || bc != refCmp(cmpB, cmpC) || ac != refCmp(cmpA, cmpC) {
			t.Fatalf("CompareLower mismatch: (%q,%q)=%d want %d; (%q,%q)=%d want %d; (%q,%q)=%d want %d",
				cmpA, cmpB, ab, refCmp(cmpA, cmpB),
				cmpB, cmpC, bc, refCmp(cmpB, cmpC),
				cmpA, cmpC, ac, refCmp(cmpA, cmpC))
		}
		if CompareLower(cmpA, cmpA) != 0 {
			t.Fatalf("CompareLower(%q, self) != 0", cmpA)
		}
		if CompareLower(cmpB, cmpA) != -ab {
			t.Fatalf("CompareLower antisymmetry violated on (%q, %q)", cmpA, cmpB)
		}
		if ab <= 0 && bc <= 0 && ac > 0 {
			t.Fatalf("CompareLower transitivity violated on (%q, %q, %q)", cmpA, cmpB, cmpC)
		}
		if ab >= 0 && bc >= 0 && ac < 0 {
			t.Fatalf("CompareLower reverse transitivity violated on (%q, %q, %q)", cmpA, cmpB, cmpC)
		}
	})
}

func FuzzNavEnabledSteps(f *testing.F) {
	f.Add(uint8(5), []byte{0, 1, 0, 1, 0}, 1, 1, false)
	f.Add(uint8(5), []byte{0, 1, 0, 1, 0}, -1, -1, false)
	f.Add(uint8(5), []byte{0, 0, 0, 0, 0}, 2, 1, false)
	f.Add(uint8(1), []byte{1}, 0, 1, false)
	f.Add(uint8(0), []byte{}, 0, 1, true)
	f.Add(uint8(8), []byte{1, 1, 1, 1, 1, 1, 1, 1}, math.MinInt, math.MinInt, false)
	f.Add(uint8(8), []byte{1, 0, 0, 0, 0, 0, 0, 1}, math.MaxInt, math.MaxInt, false)
	f.Add(uint8(6), []byte{0, 0, 1, 0, 0, 0}, 10, 0, false)

	f.Fuzz(func(t *testing.T, rawCount uint8, mask []byte, current, delta int, useNilPred bool) {
		count := int(rawCount%65) - 2 // covers [-2, 62]
		var enabled func(int) bool
		var enabledList []int
		if count > 0 {
			if useNilPred {
				for i := range count {
					enabledList = append(enabledList, i)
				}
			} else {
				bits := make([]bool, count)
				for i := range count {
					if len(mask) > 0 && mask[i%len(mask)]&1 != 0 {
						bits[i] = true
						enabledList = append(enabledList, i)
					}
				}
				enabled = func(i int) bool {
					if i < 0 || i >= count {
						t.Fatalf("enabled predicate called with out-of-range index %d (count=%d)", i, count)
					}
					return bits[i]
				}
			}
		}

		// Independent oracle for StepCyclicEnabled.
		wantCyclic := -1
		if count > 0 && delta != 0 && len(enabledList) > 0 {
			switch {
			case current < 0 || current >= count:
				if delta > 0 {
					wantCyclic = enabledList[0]
				} else {
					wantCyclic = enabledList[len(enabledList)-1]
				}
			case delta > 0:
				wantCyclic = enabledList[0]
				for _, idx := range enabledList {
					if idx > current {
						wantCyclic = idx
						break
					}
				}
			default:
				wantCyclic = enabledList[len(enabledList)-1]
				for i := len(enabledList) - 1; i >= 0; i-- {
					if enabledList[i] < current {
						wantCyclic = enabledList[i]
						break
					}
				}
			}
		}
		gotCyclic := StepCyclicEnabled(count, current, delta, enabled)
		if gotCyclic != wantCyclic {
			t.Fatalf("StepCyclicEnabled(count=%d cur=%d delta=%d nil=%v enabled=%v) = %d, want %d",
				count, current, delta, useNilPred, enabledList, gotCyclic, wantCyclic)
		}

		// Independent oracle for StepLinearEnabled.
		wantLinear := current
		if count <= 0 {
			wantLinear = -1
		} else if delta != 0 && len(enabledList) > 0 {
			switch {
			case current < 0:
				if delta > 0 {
					wantLinear = enabledList[0]
				} else {
					wantLinear = enabledList[len(enabledList)-1]
				}
			case current >= count:
				if delta < 0 {
					wantLinear = enabledList[len(enabledList)-1]
				}
			case delta > 0:
				for _, idx := range enabledList {
					if idx > current {
						wantLinear = idx
						break
					}
				}
			default:
				for i := len(enabledList) - 1; i >= 0; i-- {
					if enabledList[i] < current {
						wantLinear = enabledList[i]
						break
					}
				}
			}
		}
		gotLinear := StepLinearEnabled(count, current, delta, enabled)
		if gotLinear != wantLinear {
			t.Fatalf("StepLinearEnabled(count=%d cur=%d delta=%d nil=%v enabled=%v) = %d, want %d",
				count, current, delta, useNilPred, enabledList, gotLinear, wantLinear)
		}
	})
}

func FuzzIdentityFormatAndScratch(f *testing.F) {
	f.Add([]byte{0, 1, 2, 1, 0, 3, 255}, "item-123", "a|b~c\x00", 42, 8)
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18}, "", strings.Repeat("x", 45), 0, 0)
	f.Add([]byte{10, 20, 30, 40}, "  lead ", " tail  ", 99, 16)
	f.Add([]byte{255, 254, 253}, "\xff\xfe", "界面", -5, -1)
	f.Add([]byte{}, "a", "bc", 100, 4)
	f.Add([]byte{1, 1, 1, 1, 1}, "ab", "c", math.MinInt, 256)

	f.Fuzz(func(t *testing.T, ops []byte, s1, s2 string, digitN, maxRetain int) {
		if len(s1) > 256 {
			s1 = s1[:256]
		}
		if len(s2) > 256 {
			s2 = s2[:256]
		}

		// 1. OccurrenceTracker state machine (inline -> overflow -> reset) + nil receiver.
		var nilTr *OccurrenceTracker
		if k := nilTr.Next(s1); k != (IdentityKey{ID: s1, Occurrence: 1}) || !k.Valid() {
			t.Fatalf("nil OccurrenceTracker.Next(%q) = %+v", s1, k)
		}
		nilTr.Reset()

		var tr OccurrenceTracker
		refCounts := make(map[string]int)
		stepLimit := min(len(ops), 80)
		for i := range stepLimit {
			b := ops[i]
			if b == 255 {
				tr.Reset()
				clear(refCounts)
				continue
			}
			var id string
			switch b % 24 {
			case 0:
				id = ""
			case 1:
				id = s1
			case 2:
				id = s2
			default:
				id = "k-" + strconv.Itoa(int(b%24))
			}
			refCounts[id]++
			got := tr.Next(id)
			want := IdentityKey{ID: id, Occurrence: refCounts[id]}
			if got != want || !got.Valid() {
				t.Fatalf("step %d OccurrenceTracker.Next(%q) = %+v, want %+v", i, id, got, want)
			}
		}
		// Trigger peak > 256 shrink boundary when ops starts with an even byte and is non-empty.
		if len(ops) > 0 && ops[0]%16 == 0 {
			tr.Reset()
			for i := range 260 {
				id := "big-" + strconv.Itoa(i)
				if k := tr.Next(id); k != (IdentityKey{ID: id, Occurrence: 1}) {
					t.Fatalf("big tracker Next(%q) = %+v", id, k)
				}
			}
			tr.Reset()
			if k := tr.Next("big-0"); k != (IdentityKey{ID: "big-0", Occurrence: 1}) {
				t.Fatalf("tracker did not reset after shrink: %+v", k)
			}
		}

		// 2. SmallStringSet state machine + input slice isolation + nil receiver.
		var nilSet *SmallStringSet
		nilSet.Reset([]string{s1})
		if nilSet.Contains(s1) {
			t.Fatal("nil SmallStringSet reported Contains=true")
		}
		var set SmallStringSet
		buildSetInput := func(raw []byte) []string {
			n := min(len(raw), 40)
			out := make([]string, n)
			for i := range n {
				switch raw[i] % 24 {
				case 0:
					out[i] = ""
				case 1:
					out[i] = s1
				case 2:
					out[i] = s2
				default:
					out[i] = "s-" + strconv.Itoa(int(raw[i]%24))
				}
			}
			return out
		}
		ids1 := buildSetInput(ops)
		refSet := make(map[string]bool, len(ids1))
		for _, id := range ids1 {
			refSet[id] = true
		}
		set.Reset(ids1)
		// Mutate caller slice to verify no aliasing.
		for i := range ids1 {
			ids1[i] = "mutated-" + strconv.Itoa(i)
		}
		for _, probe := range []string{"", s1, s2, "s-3", "s-23", "mutated-0", "never-present"} {
			if set.Contains(probe) != refSet[probe] {
				t.Fatalf("SmallStringSet.Contains(%q) = %v, want %v", probe, set.Contains(probe), refSet[probe])
			}
		}
		// Shrink back to small path after large map.
		smallIDs := []string{s1, s2}
		set.Reset(smallIDs)
		smallIDs[0] = "tampered"
		if !set.Contains(s1) || !set.Contains(s2) {
			t.Fatalf("SmallStringSet failed after transition to small path")
		}
		if s1 != "tampered" && s2 != "tampered" && set.Contains("tampered") {
			t.Fatal("SmallStringSet aliased small input slice")
		}

		// 3. CleanKeyPart, HashKeyString, HashKeyParts against hash/fnv oracle.
		clean := CleanKeyPart(s1)
		isClean := len(s1) <= maxCleanKeyPart && utf8.ValidString(s1)
		if isClean {
			for _, r := range s1 {
				if r == '~' || r == '|' || !unicode.IsPrint(r) {
					isClean = false
					break
				}
			}
		}
		if isClean {
			if clean != s1 || strings.ContainsAny(clean, "~|") {
				t.Fatalf("CleanKeyPart(%q) = %q, want verbatim clean string", s1, clean)
			}
		} else {
			wantHash := "~" + strconv.Itoa(len(s1)) + "-" + strconv.FormatUint(refFNV64a(s1), 36)
			if clean != wantHash || !strings.HasPrefix(clean, "~") || strings.ContainsRune(clean, '|') {
				t.Fatalf("CleanKeyPart(%q) = %q, want %q", s1, clean, wantHash)
			}
		}

		gotHashStr := HashKeyString(s1)
		wantHashStr := fmt.Sprintf("%016x", refFNV64a(s1))
		if gotHashStr != wantHashStr {
			t.Fatalf("HashKeyString(%q) = %q, want %q", s1, gotHashStr, wantHashStr)
		}

		parts := []string{s1, s2, ""}
		gotPartsHash := HashKeyParts(parts...)
		h := fnv.New64a()
		for _, p := range parts {
			_, _ = h.Write([]byte(strconv.Itoa(len(p))))
			_, _ = h.Write([]byte{':'})
			_, _ = h.Write([]byte(p))
			_, _ = h.Write([]byte{0})
		}
		wantPartsHash := fmt.Sprintf("%016x", h.Sum64())
		if gotPartsHash != wantPartsHash {
			t.Fatalf("HashKeyParts(%q) = %q, want %q", parts, gotPartsHash, wantPartsHash)
		}

		// 4. JoinPairMiddleDot, JoinMiddleDot, FormatTwoDigits.
		refJoin := func(ps ...string) string {
			var nonEmpty []string
			for _, p := range ps {
				if p != "" {
					nonEmpty = append(nonEmpty, p)
				}
			}
			return strings.Join(nonEmpty, " · ")
		}
		if got, want := JoinPairMiddleDot(s1, s2), refJoin(s1, s2); got != want {
			t.Fatalf("JoinPairMiddleDot(%q, %q) = %q, want %q", s1, s2, got, want)
		}
		many := []string{"", s1, "", s2, s1}
		if got, want := JoinMiddleDot(many...), refJoin(many...); got != want {
			t.Fatalf("JoinMiddleDot(%q) = %q, want %q", many, got, want)
		}

		gotDig := FormatTwoDigits(digitN)
		wantDig := strconv.Itoa(digitN)
		if digitN >= 0 && digitN < 100 {
			wantDig = fmt.Sprintf("%02d", digitN)
		}
		if gotDig != wantDig {
			t.Fatalf("FormatTwoDigits(%d) = %q, want %q", digitN, gotDig, wantDig)
		}

		// 5. Scratch slice helpers: ResetStringSlice, StringsEqual, StringsIndex, StringsContains, StringsClone.
		sliceA := buildSetInput(ops)
		if len(sliceA) > 12 {
			sliceA = sliceA[:12]
		}
		sliceB := slices.Clone(sliceA)
		if !StringsEqual(sliceA, sliceB) {
			t.Fatal("StringsEqual rejected identical clone")
		}
		cloned := StringsClone(sliceA)
		if !slices.Equal(cloned, sliceA) || (sliceA == nil) != (cloned == nil) {
			t.Fatalf("StringsClone mismatch: orig=%#v cloned=%#v", sliceA, cloned)
		}
		if len(cloned) > 0 {
			orig0 := sliceA[0]
			cloned[0] = orig0 + "-x"
			if sliceA[0] != orig0 {
				t.Fatal("StringsClone aliased input slice")
			}
			if StringsEqual(sliceA, cloned) {
				t.Fatal("StringsEqual missed mutated element")
			}
		}
		if StringsIndex(sliceA, s1) != slices.Index(sliceA, s1) {
			t.Fatalf("StringsIndex mismatch for %q", s1)
		}
		if StringsContains(sliceA, s1) != slices.Contains(sliceA, s1) {
			t.Fatalf("StringsContains mismatch for %q", s1)
		}

		// Verify ResetStringSlice clears full capacity (including elements beyond len).
		capN := len(sliceA) + 3
		buf := make([]string, capN)
		for i := range capN {
			buf[i] = "secret-" + strconv.Itoa(i)
		}
		sub := buf[:len(sliceA)]
		mr := maxRetain % 32
		res := ResetStringSlice(sub, mr)
		for i := range capN {
			if buf[i] != "" {
				t.Fatalf("ResetStringSlice left element %d uncleared: %q", i, buf[i])
			}
		}
		if mr <= 0 || capN > mr {
			if res != nil {
				t.Fatalf("ResetStringSlice(cap=%d, maxRetain=%d) = %#v, want nil", capN, mr, res)
			}
		} else {
			if res == nil || len(res) != 0 || cap(res) != capN {
				t.Fatalf("ResetStringSlice(cap=%d, maxRetain=%d) = len %d cap %d", capN, mr, len(res), cap(res))
			}
		}
	})
}
