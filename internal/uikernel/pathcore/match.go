package pathcore

import (
	"sort"
	"strings"
	"unicode"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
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
	failure       []int
}

const unicodeQueryStackCap = 32

func prepareQuery(query string) preparedQuery {
	if strings.TrimSpace(query) == "" {
		return preparedQuery{empty: true}
	}
	low := strings.ToLower(query)
	if kernelbase.IsASCII(low) {
		var lowRunes []rune
		if len(low) > unicodeQueryStackCap {
			lowRunes = make([]rune, len(low))
			for i := range len(low) {
				lowRunes[i] = rune(low[i])
			}
		}
		return preparedQuery{
			ascii:         true,
			lowASCII:      low,
			lowQueryRunes: lowRunes,
			failure:       queryFailure(lowRunes),
		}
	}
	runes := []rune(low)
	return preparedQuery{lowQueryRunes: runes, failure: queryFailure(runes)}
}

// Long queries share a KMP failure table across the listing. Short
// queries use bounded comparisons without allocating a table.
func queryFailure(q []rune) []int {
	if len(q) <= unicodeQueryStackCap {
		return nil
	}
	table := make([]int, len(q))
	j := 0
	for i := 1; i < len(q); i++ {
		for j > 0 && q[j] != q[i] {
			j = table[j-1]
		}
		if q[j] == q[i] {
			j++
		}
		table[i] = j
	}
	return table
}

// contiguous finds the first word boundary match, falling back to the
// first interior match. The caller has already checked the prefix.
func (pq preparedQuery) contiguous(n int, at func(int) rune, boundary func(int) bool) (pos, base int) {
	q := pq.lowQueryRunes
	pos = -1
	j := 0
	for i := range n {
		r := at(i)
		for j > 0 && q[j] != r {
			j = pq.failure[j-1]
		}
		if q[j] != r {
			continue
		}
		j++
		if j == len(q) {
			start := i + 1 - j
			if boundary(start) {
				return start, 680
			}
			if pos < 0 {
				pos = start
			}
			j = pq.failure[j-1]
		}
	}
	return pos, 500
}

func runesEqual(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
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

func fuzzyMatchPreparedInto(name, lowerName string, pq preparedQuery, dst []MatchSpan) (int, []MatchSpan, bool) {
	if pq.empty {
		return 0, dst, true
	}
	if name == "" {
		return 0, dst, false
	}
	if kernelbase.IsASCII(name) {
		if !pq.ascii {
			return 0, dst, false
		}
		return fuzzyMatchASCIIInto(name, lowerName, pq, dst)
	}
	return fuzzyMatchUnicodeInto(name, lowerName, pq, dst)
}

func fuzzyMatchASCIIInto(name, lowerName string, pq preparedQuery, dst []MatchSpan) (int, []MatchSpan, bool) {
	lowQuery := pq.lowASCII
	n := len(name)
	m := len(lowQuery)
	if n < m {
		return 0, dst, false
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
			if kernelbase.ToLowerASCII(name[i]) == lowQuery[qi] {
				qi++
			}
		}
	}
	if qi < m {
		return 0, dst, false
	}

	byteAt := func(i int) byte {
		if hasLower {
			return lowerName[i]
		}
		return kernelbase.ToLowerASCII(name[i])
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
			return 1000, append(dst, MatchSpan{Start: 0, End: n}), true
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
		return score, append(dst, MatchSpan{Start: 0, End: m}), true
	}

	if pq.failure != nil {
		if pos, base := pq.contiguous(n, func(i int) rune { return rune(byteAt(i)) }, func(i int) bool { return isWordBoundaryASCII(name, i) }); pos >= 0 {
			return base - min(pos*3, 120), append(dst, MatchSpan{Start: pos, End: pos + len(pq.lowQueryRunes)}), true
		}
	} else {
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
				return score, append(dst, MatchSpan{Start: i, End: i + m}), true
			}
		}

		// 4. Contiguous substring match.
		if hasLower {
			if pos := strings.Index(lowerName, lowQuery); pos >= 0 {
				score := 500 - min(pos*3, 120)
				return score, append(dst, MatchSpan{Start: pos, End: pos + m}), true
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
					return score, append(dst, MatchSpan{Start: i, End: i + m}), true
				}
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
		return tightScore, appendMergedSpans(dst, best), true
	}
	return fwdScore, appendMergedSpans(dst, positions), true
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

func fuzzyMatchUnicodeInto(name, lowerName string, pq preparedQuery, dst []MatchSpan) (int, []MatchSpan, bool) {
	var queryBuf [unicodeQueryStackCap]rune
	lowQueryRunes := pq.lowQueryRunes
	if len(lowQueryRunes) == 0 {
		if len(pq.lowASCII) <= len(queryBuf) {
			lowQueryRunes = queryBuf[:len(pq.lowASCII)]
		} else {
			lowQueryRunes = make([]rune, len(pq.lowASCII))
		}
		for i := 0; i < len(pq.lowASCII); i++ {
			lowQueryRunes[i] = rune(pq.lowASCII[i])
		}
	}

	var rawBuf [64]rune
	var rawRunes []rune
	if len(name) <= len(rawBuf) {
		rawRunes = rawBuf[:0]
		for _, r := range name {
			rawRunes = append(rawRunes, r)
		}
	} else {
		n := 0
		overflow := false
		for _, r := range name {
			if n == len(rawBuf) {
				overflow = true
				break
			}
			rawBuf[n] = r
			n++
		}
		if overflow {
			rawRunes = []rune(name)
		} else {
			rawRunes = rawBuf[:n]
		}
	}

	var lowBuf [64]rune
	var lowNameRunes []rune
	if lowerName != "" {
		if len(lowerName) <= len(lowBuf) {
			lowNameRunes = lowBuf[:0]
			for _, r := range lowerName {
				lowNameRunes = append(lowNameRunes, r)
			}
		} else {
			n := 0
			overflow := false
			for _, r := range lowerName {
				if n == len(lowBuf) {
					overflow = true
					break
				}
				lowBuf[n] = r
				n++
			}
			if overflow {
				lowNameRunes = []rune(lowerName)
			} else {
				lowNameRunes = lowBuf[:n]
			}
		}
	}
	if len(lowNameRunes) != len(rawRunes) {
		if len(rawRunes) <= len(lowBuf) {
			lowNameRunes = lowBuf[:len(rawRunes)]
		} else {
			lowNameRunes = make([]rune, len(rawRunes))
		}
		for i, r := range rawRunes {
			lowNameRunes[i] = unicode.ToLower(r)
		}
	}

	if len(lowNameRunes) < len(lowQueryRunes) {
		return 0, dst, false
	}

	// 1. Exact match
	if runesEqual(lowNameRunes, lowQueryRunes) {
		return 1000, append(dst, MatchSpan{Start: 0, End: len(rawRunes)}), true
	}

	// 2. Prefix match
	if runesEqual(lowNameRunes[:len(lowQueryRunes)], lowQueryRunes) {
		score := 840 - min(len(lowNameRunes)-len(lowQueryRunes), 120)
		return score, append(dst, MatchSpan{Start: 0, End: len(lowQueryRunes)}), true
	}

	if pq.failure != nil {
		if pos, base := pq.contiguous(len(rawRunes), func(i int) rune { return lowNameRunes[i] }, func(i int) bool { return isWordBoundary(rawRunes, i) }); pos >= 0 {
			return base - min(pos*3, 120), append(dst, MatchSpan{Start: pos, End: pos + len(pq.lowQueryRunes)}), true
		}
	} else {
		// 3. Word/segment boundary contiguous match
		if pos := findBoundarySubstring(rawRunes, lowNameRunes, lowQueryRunes); pos >= 0 {
			score := 680 - min(pos*3, 120)
			return score, append(dst, MatchSpan{Start: pos, End: pos + len(lowQueryRunes)}), true
		}

		// 4. Contiguous substring match
		if pos := findSubstringRunes(lowNameRunes, lowQueryRunes); pos >= 0 {
			score := 500 - min(pos*3, 120)
			return score, append(dst, MatchSpan{Start: pos, End: pos + len(lowQueryRunes)}), true
		}

	}
	// 5. Ordered fuzzy subsequence favoring word boundaries and consecutive runs.
	return fuzzySubsequenceInto(rawRunes, lowNameRunes, lowQueryRunes, dst)
}

func findBoundarySubstring(raw, low, needle []rune) int {
	limit := len(low) - len(needle)
	for i := 1; i <= limit; i++ {
		if !isWordBoundary(raw, i) {
			continue
		}
		if runesEqual(low[i:i+len(needle)], needle) {
			return i
		}
	}
	return -1
}

func findSubstringRunes(haystack, needle []rune) int {
	limit := len(haystack) - len(needle)
	for i := 0; i <= limit; i++ {
		if runesEqual(haystack[i:i+len(needle)], needle) {
			return i
		}
	}
	return -1
}

func fuzzySubsequenceInto(raw, low, needle []rune, dst []MatchSpan) (int, []MatchSpan, bool) {
	n := len(low)
	m := len(needle)
	if m == 0 || n < m {
		return 0, dst, false
	}

	// Quick forward feasibility check before allocating for long queries.
	var posBuf [32]int
	var positions []int
	if m <= len(posBuf) {
		positions = posBuf[:m]
		qi := 0
		for i := 0; i < n && qi < m; i++ {
			if low[i] == needle[qi] {
				positions[qi] = i
				qi++
			}
		}
		if qi < m {
			return 0, dst, false
		}
	} else {
		qi := 0
		for i := 0; i < n && qi < m; i++ {
			if low[i] == needle[qi] {
				qi++
			}
		}
		if qi < m {
			return 0, dst, false
		}
		positions = make([]int, m)
		qi = 0
		for i := 0; i < n && qi < m; i++ {
			if low[i] == needle[qi] {
				positions[qi] = i
				qi++
			}
		}
	}

	// Backward tighten pass pulls earlier matches closer to the end to produce
	// more compact, natural contiguous clusters.
	var bestBuf [32]int
	var best []int
	if m <= len(bestBuf) {
		best = bestBuf[:m]
	} else {
		best = make([]int, m)
	}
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
		return tightScore, appendMergedSpans(dst, best), true
	}
	return fwdScore, appendMergedSpans(dst, positions), true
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

func appendMergedSpans(dst []MatchSpan, indices []int) []MatchSpan {
	if len(indices) == 0 {
		return dst
	}
	start := indices[0]
	end := start + 1
	for _, idx := range indices[1:] {
		if idx == end {
			end++
			continue
		}
		dst = append(dst, MatchSpan{Start: start, End: end})
		start = idx
		end = idx + 1
	}
	return append(dst, MatchSpan{Start: start, End: end})
}

// FilterOptions configures directory entry visibility and ordering.
type FilterOptions struct {
	Query                    string
	ShowHidden               bool
	RevealPath               string
	FileMode                 bool
	ShowFilesInDirectoryMode bool
	AllowedExtensions        []string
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
	for _, e := range p.exts {
		if strings.HasSuffix(lowerName, e) && len(lowerName) > len(e) {
			return true
		}
	}
	return false
}

type matchRow struct {
	index       int
	score       int
	spanStart   int
	spanEnd     int
	isDir       bool
	favorite    bool
	selectable  bool
	contextRow  bool
	missingPath bool
}

type matchRowSorter struct {
	rows     []matchRow
	meta     []entryIndexMeta
	names    []string
	hasQuery bool
}

func (s *matchRowSorter) Len() int { return len(s.rows) }
func (s *matchRowSorter) Swap(i, j int) {
	s.rows[i], s.rows[j] = s.rows[j], s.rows[i]
}
func (s *matchRowSorter) Less(i, j int) bool {
	a, b := s.rows[i], s.rows[j]
	// Context-only files in directory mode always sit below selectable folders.
	if a.contextRow != b.contextRow {
		return !a.contextRow
	}
	// Directories precede files at equal tier.
	if a.isDir != b.isDir {
		return a.isDir
	}
	if s.hasQuery && a.score != b.score {
		return a.score > b.score
	}
	if !s.hasQuery && a.favorite != b.favorite {
		return a.favorite
	}
	al, bl := s.meta[a.index].lowerName, s.meta[b.index].lowerName
	if al != bl {
		return al < bl
	}
	return s.names[a.index] < s.names[b.index]
}

func resolveEntryPath(desc EntryDescriptor, indexedKey, loadedDir string, style Style, sameStyle bool) (resolvedPath, pathKey string) {
	if desc.Path == "" {
		if loadedDir != "" {
			resolvedPath = Join(loadedDir, desc.Name, style)
			pathKey = CanonicalPathKey(resolvedPath, style)
		}
		return resolvedPath, pathKey
	}
	if sameStyle {
		return "", indexedKey
	}
	return "", CanonicalPathKey(desc.Path, style)
}

// filterIndex filters and stably ranks all entries in idx under opts, resolving
// missing paths, favorite membership, highlight spans, and canonical path lookup
// in one shared pipeline (directories first, then files; higher match score first
// on non-empty query; favorites preferred on empty query; case-insensitive
// alphabetical tie-breaker with exact-name and input-order stability).
func filterIndex(
	idx EntryIndex,
	loadedDir string,
	opts FilterOptions,
	style Style,
	favs *FavoriteSet,
	read func(int) EntryDescriptor,
) ([]CachedRow, int, map[string]int) {
	meta := idx.meta
	names := idx.names
	n := len(meta)
	if n == 0 || read == nil {
		return nil, 0, nil
	}

	revealHidden := ShouldRevealHidden(opts.ShowHidden, opts.Query)
	pq := prepareQuery(opts.Query)
	hasQuery := !pq.empty
	exts := preparedExtensions{allowAll: true}
	if opts.FileMode {
		exts = prepareExtensions(opts.AllowedExtensions)
	}
	sameStyle := idx.style == style
	revealKey := CanonicalPathKey(opts.RevealPath, style)
	hidden := func(i int, desc EntryDescriptor) bool {
		if revealHidden || (!desc.Hidden && !IsHiddenName(desc.Name)) {
			return false
		}
		if revealKey == "" {
			return true
		}
		_, key := resolveEntryPath(desc, meta[i].pathKey, loadedDir, style, sameStyle)
		return key != revealKey
	}
	needPreSortFav := !hasQuery && favs != nil && len(favs.set) > 0

	var rows []matchRow
	if !hasQuery && exts.allowAll {
		keepFiles := opts.FileMode || opts.ShowFilesInDirectoryMode
		if revealHidden && keepFiles {
			rows = make([]matchRow, 0, n)
		} else {
			capHint, countedHidden := 0, 0
			for i := range n {
				desc := read(i)
				if hidden(i, desc) {
					countedHidden++
					continue
				}
				if desc.IsDir || keepFiles {
					capHint++
				}
			}
			if capHint == 0 {
				return nil, countedHidden, nil
			}
			rows = make([]matchRow, 0, capHint)
		}
	}

	var (
		spanBuf     []MatchSpan
		synthPaths  []string
		hiddenCount int
	)
	for i := range n {
		desc := read(i)
		if hidden(i, desc) {
			hiddenCount++
			continue
		}
		lower := meta[i].lowerName
		contextRow := !opts.FileMode && !desc.IsDir
		if contextRow && !opts.ShowFilesInDirectoryMode {
			continue
		}
		if !desc.IsDir && !exts.allowAll {
			name := lower
			if style == StyleWindows {
				name = windowsSegment(name)
			}
			if !exts.match(name) {
				continue
			}
		}

		spanStart := len(spanBuf)
		score, spans, ok := fuzzyMatchPreparedInto(desc.Name, lower, pq, spanBuf)
		if !ok {
			continue
		}
		spanBuf = spans

		fav := desc.Favorite
		if !fav && needPreSortFav {
			resolvedPath, pKey := resolveEntryPath(desc, meta[i].pathKey, loadedDir, style, sameStyle)
			if resolvedPath != "" {
				if synthPaths == nil {
					synthPaths = make([]string, n)
				}
				synthPaths[i] = resolvedPath
			}
			fav = favs.Contains(pKey, false)
		}
		if rows == nil {
			rows = make([]matchRow, 0, min(n-i, 64))
		}
		rows = append(rows, matchRow{
			index:       i,
			score:       score,
			spanStart:   spanStart,
			spanEnd:     len(spanBuf),
			isDir:       desc.IsDir,
			favorite:    fav,
			selectable:  !desc.Disabled && !contextRow,
			contextRow:  contextRow,
			missingPath: desc.Path == "",
		})
	}
	if len(rows) == 0 {
		return nil, hiddenCount, nil
	}

	if len(rows) > 1 {
		sort.Stable(&matchRowSorter{
			rows:     rows,
			meta:     meta,
			names:    names,
			hasQuery: hasQuery,
		})
	}

	items := make([]CachedRow, len(rows))
	var indexByPath map[string]int
	for i, r := range rows {
		var resolvedPath, pKey string
		if r.missingPath {
			if synthPaths != nil && synthPaths[r.index] != "" {
				resolvedPath = synthPaths[r.index]
				pKey = CanonicalPathKey(resolvedPath, style)
			} else if loadedDir != "" {
				resolvedPath = Join(loadedDir, names[r.index], style)
				pKey = CanonicalPathKey(resolvedPath, style)
			}
		} else if sameStyle {
			pKey = meta[r.index].pathKey
		} else {
			pKey = CanonicalPathKey(read(r.index).Path, style)
		}
		fav := r.favorite
		if hasQuery && !fav {
			fav = favs.Contains(pKey, false)
		}
		var spans []MatchSpan
		if r.spanEnd > r.spanStart {
			spans = spanBuf[r.spanStart:r.spanEnd:r.spanEnd]
		}
		items[i] = CachedRow{
			Index:        r.index,
			ResolvedPath: resolvedPath,
			Spans:        spans,
			Selectable:   r.selectable,
			ContextRow:   r.contextRow,
			Favorite:     fav,
		}
		if pKey != "" {
			if indexByPath == nil {
				indexByPath = make(map[string]int, len(rows)-i)
			}
			if _, exists := indexByPath[pKey]; !exists {
				indexByPath[pKey] = i
				items[i].DirectKey = sameStyle && !r.missingPath
			}
		}
	}
	return items, hiddenCount, indexByPath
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
