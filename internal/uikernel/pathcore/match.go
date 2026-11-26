package pathcore

import (
	"cmp"
	"slices"
	"strings"
)

// MatchSpan marks an inclusive-exclusive rune range [Start, End) in a matched name.
type MatchSpan struct {
	Start int
	End   int
}

// FuzzyMatch matches query against name (case-insensitive) and returns a score,
// merged rune highlight spans, and whether name matched. Empty query always
// matches with score 0 and no spans.
func FuzzyMatch(name, query string) (int, []MatchSpan, bool) {
	q := strings.TrimSpace(query)
	if q == "" {
		return 0, nil, true
	}
	if name == "" {
		return 0, nil, false
	}
	rawRunes := []rune(name)
	lowNameRunes := []rune(strings.ToLower(name))
	lowQueryRunes := []rune(strings.ToLower(q))

	if len(lowNameRunes) < len(lowQueryRunes) {
		return 0, nil, false
	}

	// 1. Exact match
	if slices.Equal(lowNameRunes, lowQueryRunes) {
		return 1000, []MatchSpan{{Start: 0, End: len(rawRunes)}}, true
	}

	// 2. Prefix match
	if slices.Equal(lowNameRunes[:len(lowQueryRunes)], lowQueryRunes) {
		score := 840 - min(len(lowNameRunes)-len(lowQueryRunes), 120)
		return score, []MatchSpan{{Start: 0, End: len(lowQueryRunes)}}, true
	}

	// 3. Word/segment boundary contiguous match
	if pos := findBoundarySubstring(rawRunes, lowNameRunes, lowQueryRunes); pos >= 0 {
		score := 680 - min(pos*3, 120)
		return score, []MatchSpan{{Start: pos, End: pos + len(lowQueryRunes)}}, true
	}

	// 4. Contiguous substring match
	if pos := findSubstringRunes(lowNameRunes, lowQueryRunes); pos >= 0 {
		score := 500 - min(pos*3, 120)
		return score, []MatchSpan{{Start: pos, End: pos + len(lowQueryRunes)}}, true
	}

	// 5. Ordered fuzzy subsequence favoring word boundaries and consecutive runs.
	indices, score, ok := fuzzySubsequence(rawRunes, lowNameRunes, lowQueryRunes)
	if !ok {
		return 0, nil, false
	}
	return score, mergeIndicesToSpans(indices), true
}

func findBoundarySubstring(raw, low, needle []rune) int {
	limit := len(low) - len(needle)
	for i := 1; i <= limit; i++ {
		if !isWordBoundary(raw, i) {
			continue
		}
		if slices.Equal(low[i:i+len(needle)], needle) {
			return i
		}
	}
	return -1
}

func findSubstringRunes(haystack, needle []rune) int {
	limit := len(haystack) - len(needle)
	for i := 0; i <= limit; i++ {
		if slices.Equal(haystack[i:i+len(needle)], needle) {
			return i
		}
	}
	return -1
}

func fuzzySubsequence(raw, low, needle []rune) ([]int, int, bool) {
	n := len(low)
	m := len(needle)
	if m == 0 || n < m {
		return nil, 0, false
	}

	// Quick forward feasibility check before scoring.
	positions := make([]int, m)
	qi := 0
	for i := 0; i < n && qi < m; i++ {
		if low[i] == needle[qi] {
			positions[qi] = i
			qi++
		}
	}
	if qi < m {
		return nil, 0, false
	}

	// Backward tighten pass pulls earlier matches closer to the end to produce
	// more compact, natural contiguous clusters (e.g. matching "picker" in "ui/pathpicker").
	best := make([]int, m)
	copy(best, positions)
	rightBound := positions[m-1]
	for k := m - 2; k >= 0; k-- {
		for i := rightBound - 1; i >= positions[k]; i-- {
			if low[i] == needle[k] {
				if i+1 == rightBound || isWordBoundary(raw, i) {
					best[k] = i
					break
				}
			}
		}
		rightBound = best[k]
	}

	// Pick whichever of forward vs tightened yields higher score.
	fwdScore := scorePositions(raw, positions)
	tightScore := scorePositions(raw, best)
	if tightScore > fwdScore {
		return best, tightScore, true
	}
	return positions, fwdScore, true
}

func scorePositions(raw []rune, pos []int) int {
	if len(pos) == 0 {
		return 0
	}
	consecutive := 0
	boundaries := 0
	for i, p := range pos {
		if i > 0 && p == pos[i-1]+1 {
			consecutive++
		}
		if p == 0 || isWordBoundary(raw, p) {
			boundaries++
		}
	}
	span := pos[len(pos)-1] - pos[0] + 1
	gaps := span - len(pos)
	score := 220 + consecutive*24 + boundaries*26 - min(gaps*7, 130) - min(pos[0]*2, 40)
	if score < 80 {
		score = 80
	}
	if score > 380 {
		score = 380
	}
	return score
}

func mergeIndicesToSpans(indices []int) []MatchSpan {
	if len(indices) == 0 {
		return nil
	}
	spans := make([]MatchSpan, 0, len(indices))
	start := indices[0]
	end := start + 1
	for _, idx := range indices[1:] {
		if idx == end {
			end++
			continue
		}
		spans = append(spans, MatchSpan{Start: start, End: end})
		start = idx
		end = idx + 1
	}
	spans = append(spans, MatchSpan{Start: start, End: end})
	return spans
}

// EntryCandidate is the minimal pure view of a directory entry used for
// filtering, ranking, and sorting.
type EntryCandidate struct {
	Index    int
	Name     string
	IsDir    bool
	Hidden   bool
	Favorite bool
	Disabled bool
}

// FilterOptions configures directory entry visibility and ordering.
type FilterOptions struct {
	Query                    string
	ShowHidden               bool
	FileMode                 bool
	ShowFilesInDirectoryMode bool
	AllowedExtensions        []string
}

// RankedEntry identifies a surviving entry, its fuzzy match score, highlight
// spans, and whether it is selectable in the current mode.
type RankedEntry struct {
	Index      int
	Score      int
	Spans      []MatchSpan
	Selectable bool
	ContextRow bool
}

// FilterAndSort filters entries according to hidden rules, mode/extension rules,
// and fuzzy query matching, returning deterministic display order (directories
// first, then files; higher match score first; favorites preferred on empty
// query; case-insensitive alphabetical tie-breaker).
func FilterAndSort(entries []EntryCandidate, opts FilterOptions) (results []RankedEntry, hiddenCount int) {
	revealHidden := ShouldRevealHidden(opts.ShowHidden, opts.Query)
	hasQuery := strings.TrimSpace(opts.Query) != ""

	results = make([]RankedEntry, 0, len(entries))
	for _, e := range entries {
		hidden := e.Hidden || IsHiddenName(e.Name)
		if hidden && !revealHidden {
			hiddenCount++
			continue
		}
		if !e.IsDir {
			if !opts.FileMode {
				if !opts.ShowFilesInDirectoryMode {
					continue
				}
			} else if !MatchExtension(e.Name, opts.AllowedExtensions) {
				continue
			}
		}

		score, spans, ok := FuzzyMatch(e.Name, opts.Query)
		if !ok {
			continue
		}
		selectable := !e.Disabled
		contextRow := false
		if !opts.FileMode && !e.IsDir {
			selectable = false
			contextRow = true
		}
		results = append(results, RankedEntry{
			Index:      e.Index,
			Score:      score,
			Spans:      spans,
			Selectable: selectable,
			ContextRow: contextRow,
		})
	}

	byIndex := make(map[int]EntryCandidate, len(entries))
	for _, e := range entries {
		byIndex[e.Index] = e
	}

	slices.SortStableFunc(results, func(a, b RankedEntry) int {
		ea, eb := byIndex[a.Index], byIndex[b.Index]
		// Context-only files in directory mode always sit below selectable folders.
		if a.ContextRow != b.ContextRow {
			if a.ContextRow {
				return 1
			}
			return -1
		}
		// Directories precede files at equal tier.
		if ea.IsDir != eb.IsDir {
			if ea.IsDir {
				return -1
			}
			return 1
		}
		if hasQuery && a.Score != b.Score {
			return cmp.Compare(b.Score, a.Score)
		}
		if !hasQuery && ea.Favorite != eb.Favorite {
			if ea.Favorite {
				return -1
			}
			return 1
		}
		if c := cmp.Compare(strings.ToLower(ea.Name), strings.ToLower(eb.Name)); c != 0 {
			return c
		}
		return cmp.Compare(ea.Name, eb.Name)
	})

	return results, hiddenCount
}
