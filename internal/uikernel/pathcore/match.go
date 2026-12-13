package pathcore

import (
	"cmp"
	"slices"
	"sort"
	"strings"
	"unicode"
)

// MatchSpan marks an inclusive-exclusive rune range [Start, End) in a matched name.
type MatchSpan struct {
	Start int
	End   int
}

type preparedQuery struct {
	empty         bool
	ascii         bool
	lowASCII      string
	lowQueryRunes []rune
}

func prepareQuery(query string) preparedQuery {
	if strings.TrimSpace(query) == "" {
		return preparedQuery{empty: true}
	}
	if isASCIIString(query) {
		return preparedQuery{
			ascii:    true,
			lowASCII: strings.ToLower(query),
		}
	}
	return preparedQuery{
		lowQueryRunes: lowerRunes(query),
	}
}

func isASCIIString(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func toLowerASCII(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func isBoundarySepByte(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\v', '\f', '/', '\\', '-', '_', '.', ':', '(', ')', '[', ']':
		return true
	default:
		return false
	}
}

func isWordBoundaryASCII(raw string, i int) bool {
	if i <= 0 {
		return true
	}
	prev, cur := raw[i-1], raw[i]
	if isBoundarySepByte(prev) && !isBoundarySepByte(cur) {
		return true
	}
	return prev >= 'a' && prev <= 'z' && cur >= 'A' && cur <= 'Z'
}

// FuzzyMatch matches query against name (case-insensitive) and returns a score,
// merged rune highlight spans, and whether name matched. Whitespace-only query
// always matches with score 0 and no spans.
func FuzzyMatch(name, query string) (int, []MatchSpan, bool) {
	pq := prepareQuery(query)
	return fuzzyMatchPrepared(name, "", pq)
}

func fuzzyMatchPrepared(name, lowerName string, pq preparedQuery) (int, []MatchSpan, bool) {
	if pq.empty {
		return 0, nil, true
	}
	if name == "" {
		return 0, nil, false
	}
	if pq.ascii && isASCIIString(name) {
		return fuzzyMatchASCII(name, lowerName, pq.lowASCII)
	}
	return fuzzyMatchUnicode(name, lowerName, pq)
}

func fuzzyMatchASCII(name, lowerName, lowQuery string) (int, []MatchSpan, bool) {
	n := len(name)
	m := len(lowQuery)
	if n < m {
		return 0, nil, false
	}

	// Fast feasibility check before scoring: avoids any heap allocation for non-matches.
	hasLower := len(lowerName) == n
	qi := 0
	if hasLower {
		for i := 0; i < n && qi < m; i++ {
			if lowerName[i] == lowQuery[qi] {
				qi++
			}
		}
	} else {
		for i := 0; i < n && qi < m; i++ {
			if toLowerASCII(name[i]) == lowQuery[qi] {
				qi++
			}
		}
	}
	if qi < m {
		return 0, nil, false
	}

	byteAt := func(i int) byte {
		if hasLower {
			return lowerName[i]
		}
		return toLowerASCII(name[i])
	}

	// 1. Exact match.
	if n == m {
		eq := true
		for i := 0; i < m; i++ {
			if byteAt(i) != lowQuery[i] {
				eq = false
				break
			}
		}
		if eq {
			return 1000, []MatchSpan{{Start: 0, End: n}}, true
		}
	}

	// 2. Prefix match.
	prefix := true
	for i := 0; i < m; i++ {
		if byteAt(i) != lowQuery[i] {
			prefix = false
			break
		}
	}
	if prefix {
		score := 840 - min(n-m, 120)
		return score, []MatchSpan{{Start: 0, End: m}}, true
	}

	// 3. Word/segment boundary contiguous match.
	limit := n - m
	for i := 1; i <= limit; i++ {
		if !isWordBoundaryASCII(name, i) {
			continue
		}
		ok := true
		for j := 0; j < m; j++ {
			if byteAt(i+j) != lowQuery[j] {
				ok = false
				break
			}
		}
		if ok {
			score := 680 - min(i*3, 120)
			return score, []MatchSpan{{Start: i, End: i + m}}, true
		}
	}

	// 4. Contiguous substring match.
	if hasLower {
		if pos := strings.Index(lowerName, lowQuery); pos >= 0 {
			score := 500 - min(pos*3, 120)
			return score, []MatchSpan{{Start: pos, End: pos + m}}, true
		}
	} else {
		for i := 0; i <= limit; i++ {
			ok := true
			for j := 0; j < m; j++ {
				if byteAt(i+j) != lowQuery[j] {
					ok = false
					break
				}
			}
			if ok {
				score := 500 - min(i*3, 120)
				return score, []MatchSpan{{Start: i, End: i + m}}, true
			}
		}
	}

	// 5. Ordered fuzzy subsequence favoring word boundaries and consecutive runs.
	var posBuf [32]int
	var bestBuf [32]int
	var positions, best []int
	if m <= len(posBuf) {
		positions = posBuf[:m]
		best = bestBuf[:m]
	} else {
		positions = make([]int, m)
		best = make([]int, m)
	}
	qi = 0
	for i := 0; i < n && qi < m; i++ {
		if byteAt(i) == lowQuery[qi] {
			positions[qi] = i
			qi++
		}
	}
	copy(best, positions)
	rightBound := positions[m-1]
	for k := m - 2; k >= 0; k-- {
		for i := rightBound - 1; i >= positions[k]; i-- {
			if byteAt(i) == lowQuery[k] {
				if i+1 == rightBound || isWordBoundaryASCII(name, i) {
					best[k] = i
					break
				}
			}
		}
		rightBound = best[k]
	}

	fwdScore := scorePositionsASCII(name, positions)
	tightScore := scorePositionsASCII(name, best)
	if tightScore > fwdScore {
		return tightScore, mergeIndicesToSpans(best), true
	}
	return fwdScore, mergeIndicesToSpans(positions), true
}

func scorePositionsASCII(raw string, pos []int) int {
	if len(pos) == 0 {
		return 0
	}
	consecutive := 0
	boundaries := 0
	for i, p := range pos {
		if i > 0 && p == pos[i-1]+1 {
			consecutive++
		}
		if p == 0 || isWordBoundaryASCII(raw, p) {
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

func lowerRunes(text string) []rune {
	runes := []rune(text)
	for i, r := range runes {
		runes[i] = unicode.ToLower(r)
	}
	return runes
}

func fuzzyMatchUnicode(name, lowerName string, pq preparedQuery) (int, []MatchSpan, bool) {
	lowQueryRunes := pq.lowQueryRunes
	if len(lowQueryRunes) == 0 {
		lowQueryRunes = []rune(pq.lowASCII)
	}
	lowStr := lowerName
	if lowStr == "" {
		lowStr = strings.ToLower(name)
	}
	rawRunes := []rune(name)
	lowNameRunes := []rune(lowStr)
	if len(lowNameRunes) != len(rawRunes) {
		lowNameRunes = lowerRunes(name)
	}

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
	// more compact, natural contiguous clusters.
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
// filtering, ranking, and sorting. Supplying pre-lowercased LowerName avoids
// repeated case-folding allocations across large directories.
type EntryCandidate struct {
	Index     int
	Name      string
	LowerName string
	IsDir     bool
	Hidden    bool
	Favorite  bool
	Disabled  bool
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

type preparedExtensions struct {
	allowAll bool
	exts     []string
}

func prepareExtensions(allowed []string) preparedExtensions {
	if len(allowed) == 0 {
		return preparedExtensions{allowAll: true}
	}
	out := make([]string, 0, len(allowed))
	for _, ext := range allowed {
		e := strings.ToLower(strings.TrimSpace(ext))
		if e == "" || e == "*" || e == ".*" {
			return preparedExtensions{allowAll: true}
		}
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		out = append(out, e)
	}
	return preparedExtensions{exts: out}
}

func (p preparedExtensions) match(lowerName string) bool {
	if p.allowAll {
		return true
	}
	trimmed := strings.TrimSpace(lowerName)
	if trimmed == "" {
		return false
	}
	for _, e := range p.exts {
		if strings.HasSuffix(trimmed, e) && len(trimmed) > len(e) {
			return true
		}
	}
	return false
}

type sortRow struct {
	ranked    RankedEntry
	isDir     bool
	favorite  bool
	name      string
	lowerName string
}

// FilterAndSort filters entries according to hidden rules, mode/extension rules,
// and fuzzy query matching, returning deterministic display order (directories
// first, then files; higher match score first; favorites preferred on empty
// query; case-insensitive alphabetical tie-breaker).
func FilterAndSort(entries []EntryCandidate, opts FilterOptions) (results []RankedEntry, hiddenCount int) {
	if len(entries) == 0 {
		return nil, 0
	}
	revealHidden := ShouldRevealHidden(opts.ShowHidden, opts.Query)
	pq := prepareQuery(opts.Query)
	hasQuery := !pq.empty
	exts := prepareExtensions(opts.AllowedExtensions)

	capacity := min(len(entries), 64)
	if pq.empty && revealHidden && (opts.FileMode && exts.allowAll || !opts.FileMode && opts.ShowFilesInDirectoryMode) {
		capacity = len(entries)
	}
	rows := make([]sortRow, 0, capacity)
	for i := range entries {
		e := &entries[i]
		hidden := e.Hidden || IsHiddenName(e.Name)
		if hidden && !revealHidden {
			hiddenCount++
			continue
		}
		lower := e.LowerName
		if !e.IsDir {
			if !opts.FileMode {
				if !opts.ShowFilesInDirectoryMode {
					continue
				}
			} else {
				if lower == "" {
					lower = strings.ToLower(e.Name)
				}
				if !exts.match(lower) {
					continue
				}
			}
		}

		score, spans, ok := fuzzyMatchPrepared(e.Name, lower, pq)
		if !ok {
			continue
		}
		if lower == "" {
			lower = strings.ToLower(e.Name)
		}
		selectable := !e.Disabled
		contextRow := false
		if !opts.FileMode && !e.IsDir {
			selectable = false
			contextRow = true
		}
		rows = append(rows, sortRow{
			ranked: RankedEntry{
				Index:      e.Index,
				Score:      score,
				Spans:      spans,
				Selectable: selectable,
				ContextRow: contextRow,
			},
			isDir:     e.IsDir,
			favorite:  e.Favorite,
			name:      e.Name,
			lowerName: lower,
		})
	}
	sort.SliceStable(rows, func(_i, _j int) bool {
		return func(a, b sortRow) int {
			// Context-only files in directory mode always sit below selectable folders.
			if a.ranked.ContextRow != b.ranked.ContextRow {
				if a.ranked.ContextRow {
					return 1
				}
				return -1
			}
			// Directories precede files at equal tier.
			if a.isDir != b.isDir {
				if a.isDir {
					return -1
				}
				return 1
			}
			if hasQuery && a.ranked.Score != b.ranked.Score {
				return cmp.Compare(b.ranked.Score, a.ranked.Score)
			}
			if !hasQuery && a.favorite != b.favorite {
				if a.favorite {
					return -1
				}
				return 1
			}
			if c := cmp.Compare(a.lowerName, b.lowerName); c != 0 {
				return c
			}
			return cmp.Compare(a.name, b.name)
		}(rows[_i], rows[_j]) < 0
	},
	)

	results = make([]RankedEntry, len(rows))
	for i := range rows {
		results[i] = rows[i].ranked
	}
	return results, hiddenCount
}

func isWordBoundary(runes []rune, i int) bool {
	if i <= 0 {
		return true
	}
	prev, cur := runes[i-1], runes[i]
	if isBoundarySep(prev) && !isBoundarySep(cur) {
		return true
	}
	return unicode.IsLower(prev) && unicode.IsUpper(cur)
}

func isBoundarySep(r rune) bool {
	if unicode.IsSpace(r) {
		return true
	}
	switch r {
	case '/', '\\', '-', '_', '.', ':', '(', ')', '[', ']':
		return true
	default:
		return false
	}
}
