package keybindingscore

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// RowSlotKey identifies a row by ID or by its index in the current snapshot.
type RowSlotKey struct {
	ID          string
	FallbackIdx int
}

// ResolveRowSlots keeps the first occurrence of each non-empty ID. Empty
// IDs and later duplicates get snapshot-local indices and are read-only.
func ResolveRowSlots(n int, idAt func(int) string) ([]RowSlotKey, []bool) {
	slotKeys := make([]RowSlotKey, n)
	invalidRow := make([]bool, n)
	seen := make(map[string]struct{}, n)
	for i := range n {
		id := idAt(i)
		if id == "" {
			slotKeys[i] = RowSlotKey{FallbackIdx: i}
			invalidRow[i] = true
			continue
		}
		if _, dup := seen[id]; dup {
			slotKeys[i] = RowSlotKey{FallbackIdx: i}
			invalidRow[i] = true
			continue
		}
		seen[id] = struct{}{}
		slotKeys[i] = RowSlotKey{ID: id, FallbackIdx: -1}
	}
	return slotKeys, invalidRow
}

// EffectiveDefault returns raw when non-empty, otherwise fallback.
func EffectiveDefault(raw, fallback string) string {
	if raw != "" {
		return raw
	}
	return fallback
}

var compactQueryReplacer = strings.NewReplacer(" ", "", "+", "")

// NormalizeQuery lowercases, trims, and produces a compact (space/plus stripped)
// form of query for flexible shortcut search matching.
func NormalizeQuery(query string) (string, string) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return "", ""
	}
	return q, compactQueryReplacer.Replace(q)
}

const stackMatchRuneLimit = 64

// containsLowerRunes matches lowerNeedle inside candidate under unicode.ToLower
// without heap allocations for queries up to stackMatchRuneLimit runes. When
// skipCompact is true, spaces and "+" separators in candidate are skipped.
func containsLowerRunes(candidate, lowerNeedle string, skipCompact bool) bool {
	if lowerNeedle == "" {
		return true
	}
	// The needle is already lowercase. Compacting an ASCII candidate
	// only removes bytes. For Unicode, bound the number of possible runes.
	if len(lowerNeedle) > len(candidate) && (len(lowerNeedle)/utf8.UTFMax > len(candidate) || kernelbase.IsASCII(candidate)) {
		return false
	}
	if !skipCompact {
		if strings.Contains(candidate, lowerNeedle) {
			return true
		}
		if kernelbase.IsASCII(candidate) && kernelbase.IsASCII(lowerNeedle) {
			return kernelbase.ContainsLower(candidate, lowerNeedle)
		}
	}
	var needle [stackMatchRuneLimit]rune
	m := 0
	for _, r := range lowerNeedle {
		if m >= stackMatchRuneLimit {
			low := strings.ToLower(candidate)
			if skipCompact {
				low = compactQueryReplacer.Replace(low)
			}
			return strings.Contains(low, lowerNeedle)
		}
		needle[m] = kernelbase.LowerRune(r)
		m++
	}
	if m == 0 {
		return true
	}
	if m == 1 {
		target := needle[0]
		for _, r := range candidate {
			if skipCompact && (r == ' ' || r == '+') {
				continue
			}
			if kernelbase.LowerRune(r) == target {
				return true
			}
		}
		return false
	}
	var lps [stackMatchRuneLimit]uint8
	for i, length := 1, 0; i < m; {
		if needle[i] == needle[length] {
			length++
			lps[i] = uint8(length)
			i++
		} else if length > 0 {
			length = int(lps[length-1])
		} else {
			i++
		}
	}
	j := 0
	for i := 0; i < len(candidate); {
		r, size := utf8.DecodeRuneInString(candidate[i:])
		i += size
		if skipCompact && (r == ' ' || r == '+') {
			continue
		}
		lr := kernelbase.LowerRune(r)
		for j > 0 && lr != needle[j] {
			j = int(lps[j-1])
		}
		if lr == needle[j] {
			j++
			if j == m {
				return true
			}
		}
	}
	return false
}

// MatchesCandidate reports whether candidate contains q directly or after
// stripping spaces and "+" separators. Callers must pass the lowercase
// query forms q and compactQ returned by [NormalizeQuery].
func MatchesCandidate(candidate, q, compactQ string) bool {
	if candidate == "" {
		return false
	}
	if containsLowerRunes(candidate, q, false) {
		return true
	}
	return compactQ != "" && containsLowerRunes(candidate, compactQ, true)
}

// MatchesQueryNormalized matches item metadata, extra search terms, and chord
// labels against pre-normalized query forms produced by NormalizeQuery.
func MatchesQueryNormalized(id, scope, title, groupTitle string, itemTerms, groupTerms, chordLabels []string, q, compactQ string) bool {
	if q == "" {
		return true
	}
	if MatchesCandidate(id, q, compactQ) ||
		MatchesCandidate(scope, q, compactQ) ||
		MatchesCandidate(title, q, compactQ) ||
		MatchesCandidate(groupTitle, q, compactQ) {
		return true
	}
	for _, term := range itemTerms {
		if MatchesCandidate(term, q, compactQ) {
			return true
		}
	}
	for _, term := range groupTerms {
		if MatchesCandidate(term, q, compactQ) {
			return true
		}
	}
	for _, label := range chordLabels {
		if MatchesCandidate(label, q, compactQ) {
			return true
		}
	}
	return false
}

// GroupIndex reuses per-group matched-item index slices across filter passes.
type GroupIndex struct {
	grouped map[string][]int
}

// Indices returns a read-only slice of matched item indices for groupID.
// Clone it to retain the indices across GroupFiltered or Clear calls.
func (g *GroupIndex) Indices(groupID string) []int {
	if g == nil {
		return nil
	}
	return slices.Clip(g.grouped[groupID])
}

// Clear releases retained group buckets.
func (g *GroupIndex) Clear() {
	if g == nil {
		return
	}
	clear(g.grouped)
	g.grouped = nil
}

// GroupFiltered groups matching items under their groups while reusing g's
// internal per-group index slices. Declared groups appear first in order
// (deduplicated by ID), followed by any undeclared item groups in encounter
// order. It returns the ordered group IDs, a map from declared group ID to its
// index in [0, groupCount), and the total count of matched items.
func (g *GroupIndex) GroupFiltered(
	groupCount int,
	groupAt func(i int) (id, title string, terms []string),
	itemCount int,
	itemGroup func(i int) string,
	match func(itemIdx int, groupTitle string, groupTerms []string) bool,
) (order []string, groupIndex map[string]int, matchedTotal int) {
	if g == nil {
		return nil, nil, 0
	}
	groupIndex = make(map[string]int, groupCount)
	order = make([]string, 0, groupCount)
	seen := make(map[string]struct{}, groupCount)
	for i := range groupCount {
		id, _, _ := groupAt(i)
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		groupIndex[id] = i
		order = append(order, id)
	}
	if g.grouped == nil {
		g.grouped = make(map[string][]int, len(order))
	} else {
		for k, v := range g.grouped {
			g.grouped[k] = v[:0]
		}
	}
	for i := range itemCount {
		gid := itemGroup(i)
		groupTitle := gid
		var groupTerms []string
		if idx, declared := groupIndex[gid]; declared {
			_, title, terms := groupAt(idx)
			if title != "" {
				groupTitle = title
			}
			groupTerms = terms
		}
		if match(i, groupTitle, groupTerms) {
			if _, ok := seen[gid]; !ok {
				seen[gid] = struct{}{}
				order = append(order, gid)
			}
			g.grouped[gid] = append(g.grouped[gid], i)
			matchedTotal++
		}
	}
	// Allow for slice growth so a search with no matches can reuse the
	// full snapshot's buckets. Share the budget to bound rotating groups.
	spare := 2 * itemCount
	for k, indices := range g.grouped {
		if _, keep := seen[k]; !keep {
			delete(g.grouped, k)
			continue
		}
		excess := cap(indices) - max(8, 2*len(indices))
		if excess > spare {
			g.grouped[k] = slices.Clone(indices)
		} else if excess > 0 {
			spare -= excess
		}
	}
	return order, groupIndex, matchedTotal
}
