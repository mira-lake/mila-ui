package keybindingscore

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
)

var fuzzScopes = []string{
	"",
	"Always",
	"  always ",
	"GLOBAL",
	"*",
	"editorFocus",
	"EDITORFOCUS",
	"terminalFocus",
	"diffFocus",
	"panel.search",
	"编辑区",
	"Scope\u00df",
}

func fuzzChordFromBytes(modB, keyB byte) shortcutcore.Chord {
	// Include raw high modifier bits and out-of-range keys to exercise normalization.
	return shortcutcore.Chord{
		Modifiers: shortcutcore.Modifiers(modB),
		Key:       shortcutcore.Key(keyB % 96),
	}
}

func FuzzConflictsAndConfirmation(f *testing.F) {
	f.Add([]byte{0, 2, 30, 1, 2, 30, 5, 2, 30, 6, 3, 31}, uint8(0), uint8(2), uint8(30), uint8(0))
	f.Add([]byte{255, 255, 4, 2, 1, 4, 5, 6, 40, 7, 255, 40}, uint8(5), uint8(255), uint8(40), uint8(1))
	f.Add([]byte{}, uint8(0), uint8(0), uint8(0), uint8(0))

	f.Fuzz(func(t *testing.T, raw []byte, scopeIdx, targetMod, targetKey, flags uint8) {
		type entry struct {
			id    string
			scope string
			chord shortcutcore.Chord
		}
		n := min(len(raw)/3, 32)
		items := make([]entry, n)
		for i := range n {
			b0, b1, b2 := raw[i*3], raw[i*3+1], raw[i*3+2]
			id := "cmd-" + strconv.Itoa(int(b0%8))
			if b0%11 == 0 {
				id = ""
			}
			items[i] = entry{
				id:    id,
				scope: fuzzScopes[int(b0>>3)%len(fuzzScopes)],
				chord: fuzzChordFromBytes(b1, b2),
			}
		}
		itemAt := func(i int) (string, string, shortcutcore.Chord) {
			return items[i].id, items[i].scope, items[i].chord
		}

		// Optional custom symmetric overlap predicate.
		var customOverlap func(a, b string) bool
		if flags&1 != 0 {
			customOverlap = func(a, b string) bool {
				return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
			}
		}
		effectiveOverlap := shortcutcore.ScopesCollide
		if customOverlap != nil {
			effectiveOverlap = customOverlap
		}

		targetChord := fuzzChordFromBytes(targetMod, targetKey)
		normTarget := targetChord.Normalized()
		if normTarget.Normalized() != normTarget {
			t.Fatalf("Chord.Normalized not idempotent: %+v -> %+v", targetChord, normTarget)
		}
		scope := fuzzScopes[int(scopeIdx)%len(fuzzScopes)]
		excludeID := ""
		if flags&2 != 0 && n > 0 {
			excludeID = items[int(scopeIdx)%n].id
		}

		// Independent O(N) reference oracle for FindConflictIndices.
		var want []int
		if !normTarget.IsZero() {
			for i, it := range items {
				if (excludeID == "" || it.id != excludeID) &&
					!it.chord.Normalized().IsZero() &&
					it.chord.Normalized() == normTarget &&
					effectiveOverlap(scope, it.scope) {
					want = append(want, i)
				}
			}
		}

		gotRaw := FindConflictIndices(n, excludeID, scope, targetChord, customOverlap, itemAt)
		gotNorm := FindConflictIndices(n, excludeID, scope, normTarget, customOverlap, itemAt)
		if !slices.Equal(gotRaw, want) {
			t.Fatalf("FindConflictIndices mismatch: got=%v want=%v (chord=%+v scope=%q exclude=%q)",
				gotRaw, want, targetChord, scope, excludeID)
		}
		if !slices.Equal(gotNorm, gotRaw) {
			t.Fatalf("FindConflictIndices differed between raw and normalized chord: %v != %v", gotRaw, gotNorm)
		}
		if normTarget.IsZero() && gotRaw != nil {
			t.Fatalf("zero chord produced non-nil conflicts: %v", gotRaw)
		}

		// O(N^2) pairwise symmetry and self-exclusion invariants.
		for i := range n {
			selfHits := FindConflictIndices(n, items[i].id, items[i].scope, items[i].chord, customOverlap, itemAt)
			if items[i].id != "" && slices.Contains(selfHits, i) {
				t.Fatalf("item %d (%q) conflicted with itself", i, items[i].id)
			}
			allFromI := FindConflictIndices(n, "", items[i].scope, items[i].chord, customOverlap, itemAt)
			for _, j := range allFromI {
				if j < 0 || j >= n {
					t.Fatalf("conflict index %d out of range [0,%d)", j, n)
				}
				allFromJ := FindConflictIndices(n, "", items[j].scope, items[j].chord, customOverlap, itemAt)
				if !slices.Contains(allFromJ, i) {
					t.Fatalf("conflict relation not symmetric: %d->%d present, %d->%d absent", i, j, j, i)
				}
			}
		}

		// FindNewScopeConflict independent oracle.
		oldScope := scope
		nextScope := fuzzScopes[int(scopeIdx+3)%len(fuzzScopes)]
		wantNew := -1
		if !normTarget.IsZero() {
			for i, it := range items {
				if it.id != excludeID &&
					!it.chord.Normalized().IsZero() &&
					it.chord.Normalized() == normTarget &&
					effectiveOverlap(nextScope, it.scope) &&
					!effectiveOverlap(oldScope, it.scope) {
					wantNew = i
					break
				}
			}
		}
		gotNew := FindNewScopeConflict(n, excludeID, oldScope, nextScope, targetChord, customOverlap, itemAt)
		if gotNew != wantNew {
			t.Fatalf("FindNewScopeConflict = %d, want %d", gotNew, wantNew)
		}

		// AddConfirmation oracle.
		var curConflicts []ConflictIdentity
		for _, idx := range gotRaw {
			curConflicts = append(curConflicts, ConflictIdentity{ID: items[idx].id, Scope: items[idx].scope})
		}
		var conf AddConfirmation
		if ok, idx := conf.Covers(scope, targetChord, nil); !ok || idx != -1 {
			t.Fatalf("empty current conflicts must be covered: (%v, %d)", ok, idx)
		}
		if len(curConflicts) > 0 {
			if ok, idx := conf.Covers(scope, targetChord, curConflicts); ok || idx != 0 {
				t.Fatalf("unrecorded confirmation covered conflicts: (%v, %d)", ok, idx)
			}
			// Record a subset (dropping the last distinct identity if >=2).
			recorded := curConflicts
			if len(recorded) > 1 && flags&4 != 0 {
				recorded = curConflicts[:len(curConflicts)-1]
			}
			conf.Record(scope, targetChord, recorded)
			recSet := make(map[ConflictIdentity]bool, len(recorded))
			for _, cf := range recorded {
				recSet[cf] = true
			}
			wantAll := !normTarget.IsZero()
			wantIdx := -1
			if !wantAll {
				wantIdx = 0
			} else {
				for i, cf := range curConflicts {
					if !recSet[cf] {
						wantAll = false
						wantIdx = i
						break
					}
				}
			}
			gotAll, gotIdx := conf.Covers(scope, normTarget, curConflicts)
			if gotAll != wantAll || gotIdx != wantIdx {
				t.Fatalf("AddConfirmation.Covers = (%v, %d), want (%v, %d)", gotAll, gotIdx, wantAll, wantIdx)
			}
			// Different scope must never be covered.
			if otherScope := scope + ".other"; otherScope != scope {
				if ok, idx := conf.Covers(otherScope, targetChord, curConflicts); ok || idx != 0 {
					t.Fatalf("different scope covered: (%v, %d)", ok, idx)
				}
			}
			conf.Clear()
			if ok, idx := conf.Covers(scope, targetChord, curConflicts); ok || idx != 0 {
				t.Fatalf("cleared confirmation covered conflicts: (%v, %d)", ok, idx)
			}
		}
	})
}

func refLowerString(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

func FuzzQueryMatchingAndGroupIndex(f *testing.F) {
	f.Add("Ctrl + K", "Ctrl+Shift+K", []byte{0, 1, 2, 3, 4, 5, 6, 7})
	f.Add("  导航 ", "快捷导航栏", []byte{1, 1, 0, 2, 3, 4})
	f.Add(strings.Repeat("a", 70), "prefix"+strings.Repeat("A", 70)+"suffix", []byte{0, 2, 4, 6})
	f.Add("Ⱥ", "ⱥ", []byte{2, 0, 1})
	f.Add("  +++  ", "foo+bar", []byte{5, 6, 7, 8})
	f.Add("\xffbad", "cand\xffbad", []byte{0, 3})

	f.Fuzz(func(t *testing.T, query, candidate string, ops []byte) {
		if len(query) > 512 || len(candidate) > 1024 {
			return
		}
		q, compactQ := NormalizeQuery(query)
		if q2, c2 := NormalizeQuery(q); q2 != q || c2 != compactQ {
			t.Fatalf("NormalizeQuery not idempotent: (%q,%q) -> (%q,%q)", q, compactQ, q2, c2)
		}
		if strings.ContainsAny(compactQ, " +") {
			t.Fatalf("compactQ still contains space or plus: %q", compactQ)
		}

		// Reference oracle for MatchesCandidate under unicode.ToLower without
		// sharing the production replacer.
		gotMatch := MatchesCandidate(candidate, q, compactQ)
		wantMatch := false
		if candidate != "" {
			lowCand := refLowerString(candidate)
			if strings.Contains(lowCand, q) {
				wantMatch = true
			} else if compactQ != "" {
				compCand := strings.ReplaceAll(strings.ReplaceAll(lowCand, " ", ""), "+", "")
				wantMatch = strings.Contains(compCand, compactQ)
			}
		}
		if gotMatch != wantMatch {
			t.Fatalf("MatchesCandidate(%q, %q, %q) = %v, want %v", candidate, q, compactQ, gotMatch, wantMatch)
		}

		// ResolveRowSlots invariants.
		idCount := min(len(ops), 24)
		ids := make([]string, idCount)
		for i := range idCount {
			b := ops[i]
			if b%5 == 0 {
				ids[i] = ""
			} else {
				ids[i] = "id-" + strconv.Itoa(int(b%6))
			}
		}
		slots, invalid := ResolveRowSlots(idCount, func(i int) string { return ids[i] })
		if len(slots) != idCount || len(invalid) != idCount {
			t.Fatalf("ResolveRowSlots lengths mismatch: %d, %d vs %d", len(slots), len(invalid), idCount)
		}
		seenID := map[string]bool{}
		seenKey := map[RowSlotKey]bool{}
		for i, id := range ids {
			wantInvalid := id == "" || seenID[id]
			if invalid[i] != wantInvalid {
				t.Fatalf("ResolveRowSlots invalid[%d]=%v want=%v (id=%q)", i, invalid[i], wantInvalid, id)
			}
			if wantInvalid {
				if slots[i] != (RowSlotKey{FallbackIdx: i}) {
					t.Fatalf("invalid row %d got unexpected slot %+v", i, slots[i])
				}
			} else {
				seenID[id] = true
				if slots[i] != (RowSlotKey{ID: id, FallbackIdx: -1}) {
					t.Fatalf("valid row %d got unexpected slot %+v", i, slots[i])
				}
			}
			if seenKey[slots[i]] {
				t.Fatalf("duplicate RowSlotKey %+v at %d", slots[i], i)
			}
			seenKey[slots[i]] = true
		}

		// GroupIndex multi-pass stateful oracle vs fresh GroupIndex.
		var reused GroupIndex
		rounds := min(len(ops)/2+1, 6)
		for r := range rounds {
			shift := byte(r)
			if r < len(ops) {
				shift = ops[r]
			}
			gCount := int(shift%5) + 1
			groupIDs := make([]string, gCount)
			groupTitles := make([]string, gCount)
			for i := range gCount {
				groupIDs[i] = "g-" + strconv.Itoa(int((byte(i)+shift)%4))
				if i%2 == 0 {
					groupTitles[i] = "Group " + groupIDs[i]
				}
			}
			iCount := min(len(ops), 20)
			itemGroups := make([]string, iCount)
			itemMatch := make([]bool, iCount)
			for i := range iCount {
				itemGroups[i] = "g-" + strconv.Itoa(int((ops[i]+shift)%6))
				itemMatch[i] = ((ops[i] ^ shift) & 1) != 0
			}
			groupAt := func(i int) (string, string, []string) {
				return groupIDs[i], groupTitles[i], nil
			}
			itemGroup := func(i int) string { return itemGroups[i] }
			matchFn := func(i int, _ string, _ []string) bool { return itemMatch[i] }

			order1, map1, total1 := reused.GroupFiltered(gCount, groupAt, iCount, itemGroup, matchFn)
			var fresh GroupIndex
			order2, map2, total2 := fresh.GroupFiltered(gCount, groupAt, iCount, itemGroup, matchFn)

			if !slices.Equal(order1, order2) || total1 != total2 || len(map1) != len(map2) {
				t.Fatalf("round %d GroupFiltered reused vs fresh mismatch: (%v,%d) vs (%v,%d)",
					r, order1, total1, order2, total2)
			}
			for k, v := range map2 {
				if map1[k] != v {
					t.Fatalf("round %d groupIndex[%q]=%d want %d", r, k, map1[k], v)
				}
			}
			sum := 0
			for _, gid := range order1 {
				gotIdx := reused.Indices(gid)
				wantIdx := fresh.Indices(gid)
				if !slices.Equal(gotIdx, wantIdx) {
					t.Fatalf("round %d Indices(%q)=%v want %v", r, gid, gotIdx, wantIdx)
				}
				if cap(gotIdx) != len(gotIdx) {
					t.Fatalf("round %d Indices(%q) not clipped: len=%d cap=%d", r, gid, len(gotIdx), cap(gotIdx))
				}
				for j, idx := range gotIdx {
					if idx < 0 || idx >= iCount {
						t.Fatalf("round %d index %d out of bounds [0,%d)", r, idx, iCount)
					}
					if j > 0 && idx <= gotIdx[j-1] {
						t.Fatalf("round %d Indices(%q) not strictly increasing: %v", r, gid, gotIdx)
					}
				}
				sum += len(gotIdx)
			}
			if sum != total1 {
				t.Fatalf("round %d sum(len(Indices))=%d != matchedTotal=%d", r, sum, total1)
			}
		}
		reused.Clear()
		if reused.Indices("g-0") != nil {
			t.Fatal("Clear did not release buckets")
		}
	})
}

func FuzzFormatOverridesJSON(f *testing.F) {
	f.Add("cmd.\b\f\t\n\r\"\\<>&\u2028\u2029", "scope\x00\x1f", []byte{1, 2, 30, 3, 31})
	f.Add("invalid\xff\xfe", "Always", []byte{0, 2, 30, 0, 0})
	f.Add("editor.find", "  editorFocus  ", []byte{0, 2, 20, 2, 21})

	f.Fuzz(func(t *testing.T, idBase, scopeBase string, raw []byte) {
		if len(idBase) > 128 || len(scopeBase) > 128 {
			return
		}
		type row struct {
			id       string
			custom   bool
			defChord shortcutcore.Chord
			chord    shortcutcore.Chord
			defScope string
			scope    string
		}
		n := min(len(raw)/5, 16)
		rows := make([]row, n)
		for i := range n {
			b := raw[i*5 : i*5+5]
			rows[i] = row{
				id:       idBase + "-" + strconv.Itoa(i),
				custom:   b[0]&1 != 0,
				defChord: fuzzChordFromBytes(b[1], b[2]),
				chord:    fuzzChordFromBytes(b[3], b[4]),
				defScope: fuzzScopes[int(b[0]>>1)%len(fuzzScopes)],
				scope:    scopeBase,
			}
			if b[0]&8 != 0 {
				rows[i].scope = fuzzScopes[int(b[0]>>4)%len(fuzzScopes)]
			}
		}
		read := func(i int) (string, bool, shortcutcore.Chord, shortcutcore.Chord, string, string) {
			r := rows[i]
			return r.id, r.custom, r.defChord, r.chord, r.defScope, r.scope
		}

		// Independent modified/when predicates (do not share production isModified/normalizeWhenJSON).
		refModified := func(r row) bool {
			return r.custom || r.chord.Normalized() != r.defChord.Normalized() || r.scope != r.defScope
		}
		refWhen := func(scope string) string {
			s := strings.TrimSpace(scope)
			if s == "" || s == "*" || strings.EqualFold(s, "always") || strings.EqualFold(s, "global") {
				return ""
			}
			return s
		}

		// Independent ModifiedCountFunc check.
		wantMod := 0
		for _, r := range rows {
			if refModified(r) {
				wantMod++
			}
		}
		gotMod := ModifiedCountFunc(n, func(i int) bool {
			r := rows[i]
			return isModified(r.custom, r.chord, r.defChord, r.scope, r.defScope)
		})
		if gotMod != wantMod {
			t.Fatalf("ModifiedCountFunc = %d, want %d", gotMod, wantMod)
		}

		gotJSON := FormatOverridesJSONFunc(n, read)

		// Compare byte-for-byte with stdlib encoding/json on the independent reference entry slice.
		var env shortcutcore.HostEnv
		wantEntries := make([]jsonEntry, 0, n*2)
		for _, r := range rows {
			if !refModified(r) {
				continue
			}
			defNorm := r.defChord.Normalized()
			curNorm := r.chord.Normalized()
			if !r.custom && !defNorm.IsZero() {
				wantEntries = append(wantEntries, jsonEntry{
					Command: r.id,
					Key:     "-" + strings.ToLower(defNorm.String(env)),
					When:    refWhen(r.defScope),
				})
			}
			if !curNorm.IsZero() {
				wantEntries = append(wantEntries, jsonEntry{
					Command: r.id,
					Key:     strings.ToLower(curNorm.String(env)),
					When:    refWhen(r.scope),
				})
			}
		}
		wantBytes, err := json.MarshalIndent(wantEntries, "", "  ")
		if err != nil {
			t.Fatalf("json.MarshalIndent failed: %v", err)
		}
		// Compare byte-for-byte with stdlib encoding/json on valid UTF-8 inputs.
		if utf8.ValidString(idBase) && utf8.ValidString(scopeBase) && gotJSON != string(wantBytes) {
			t.Fatalf("FormatOverridesJSONFunc != encoding/json:\ngot:\n%s\nwant:\n%s", gotJSON, string(wantBytes))
		}

		// Output must always unmarshal cleanly and match encoding/json semantically
		// (including invalid UTF-8 replacement to U+FFFD).
		var parsed, parsedStdlib []jsonEntry
		if err := json.Unmarshal([]byte(gotJSON), &parsed); err != nil {
			t.Fatalf("FormatOverridesJSONFunc emitted invalid JSON: %v\n%s", err, gotJSON)
		}
		if err := json.Unmarshal(wantBytes, &parsedStdlib); err != nil {
			t.Fatalf("unmarshal stdlib JSON failed: %v", err)
		}
		if !slices.Equal(parsed, parsedStdlib) {
			t.Fatalf("semantic JSON mismatch:\ngot =%+v\nwant=%+v", parsed, parsedStdlib)
		}
	})
}
