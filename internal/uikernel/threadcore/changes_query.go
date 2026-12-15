package threadcore

import (
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// ActiveChangeScope resolves the effective scope when scope or options may be empty.
func ActiveChangeScope(scope ChangeScope, options []ChangeScope) ChangeScope {
	if scope != "" {
		return scope
	}
	if len(options) > 0 {
		return options[0]
	}
	return defaultChangeScopes[0]
}

// ResolveChangeScopes returns the deduplicated selectable scope list and active
// scope, ensuring active is always included.
func ResolveChangeScopes(scope ChangeScope, options []ChangeScope) ([]ChangeScope, ChangeScope) {
	if len(options) == 0 {
		active := scope
		if active == "" {
			active = defaultChangeScopes[0]
		}
		seen := make(map[ChangeScope]bool, len(defaultChangeScopes)+1)
		out := make([]ChangeScope, 0, len(defaultChangeScopes)+1)
		for _, sc := range defaultChangeScopes {
			seen[sc] = true
			out = append(out, sc)
		}
		if !seen[active] {
			out = append(out, active)
		}
		return out, active
	}
	active := scope
	if active == "" {
		active = options[0]
	}
	seen := make(map[ChangeScope]bool, len(options)+1)
	out := make([]ChangeScope, 0, len(options)+1)
	add := func(sc ChangeScope) {
		if sc == "" || seen[sc] {
			return
		}
		seen[sc] = true
		out = append(out, sc)
	}
	for _, sc := range options {
		add(sc)
	}
	add(active)
	return out, active
}

// DedupeChangeFileIndices identifies non-empty-path entries dropping later
// duplicate (Path, Staged) entries (or Path-only duplicates when allowStaging
// is false). When every input entry is already clean and unique, it returns
// (nil, true) so callers can reuse their input slice without cloning.
func DedupeChangeFileIndices(count int, allowStaging bool, keyAt func(int) (filePath string, staged bool)) (indices []int, clean bool) {
	if count <= 0 || keyAt == nil {
		return nil, true
	}
	seen := make(map[ChangeEntryKey]bool, count)
	clean = true
	for i := range count {
		p, staged := keyAt(i)
		if p == "" {
			clean = false
			break
		}
		k := ChangeEntryKey{Path: p, Staged: allowStaging && staged}
		if seen[k] {
			clean = false
			break
		}
		seen[k] = true
	}
	if clean {
		return nil, true
	}
	clear(seen)
	out := make([]int, 0, count)
	for i := range count {
		p, staged := keyAt(i)
		if p == "" {
			continue
		}
		k := ChangeEntryKey{Path: p, Staged: allowStaging && staged}
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, i)
	}
	return out, false
}

// DuplicateStagedPaths returns the set of file paths that appear in both staged
// and unstaged groups when allowStaging is true, or nil when none do.
func DuplicateStagedPaths(count int, allowStaging bool, keyAt func(int) (filePath string, staged bool)) map[string]bool {
	if !allowStaging || count < 2 || keyAt == nil {
		return nil
	}
	const (
		seenUnstaged uint8 = 1 << iota
		seenStaged
	)
	flags := make(map[string]uint8, count)
	var dups map[string]bool
	for i := range count {
		p, staged := keyAt(i)
		if p == "" {
			continue
		}
		bit := seenUnstaged
		if staged {
			bit = seenStaged
		}
		flags[p] |= bit
		if flags[p] == (seenUnstaged | seenStaged) {
			if dups == nil {
				dups = make(map[string]bool)
			}
			dups[p] = true
		}
	}
	return dups
}

// FilterChangeFileIndices filters count files by hideTests and case-insensitive
// substring query on Path. When neither filter is active, it returns (nil, true)
// without allocation so callers can reuse their input slice directly.
func FilterChangeFileIndices(count int, hideTests bool, query string, infoAt func(int) (filePath string, isTest bool)) (indices []int, allMatched bool) {
	needle := NormalizeQuery(query)
	if !hideTests && needle == "" {
		return nil, true
	}
	if count <= 0 || infoAt == nil {
		return nil, false
	}
	out := make([]int, 0, count)
	for i := range count {
		p, isTest := infoAt(i)
		if hideTests && isTest {
			continue
		}
		if needle != "" && !ContainsFold(p, needle) {
			continue
		}
		out = append(out, i)
	}
	return out, false
}

// SplitNoiseChangeFileIndices separates generated/lock noise file indices from
// normal file indices when separate is true. When separate is false, it returns
// (nil, nil, true) without allocation.
func SplitNoiseChangeFileIndices(count int, separate bool, infoAt func(int) (filePath, baseName string, isGenerated bool)) (normal, noise []int, unsplit bool) {
	if !separate {
		return nil, nil, true
	}
	if count <= 0 || infoAt == nil {
		return nil, nil, false
	}
	normal = make([]int, 0, count)
	for i := range count {
		p, baseName, isGen := infoAt(i)
		if p == "" {
			continue
		}
		if IsNoiseChangeName(baseName, isGen) {
			noise = append(noise, i)
		} else {
			normal = append(normal, i)
		}
	}
	return normal, noise, false
}

// PartitionChangeFileIndices divides non-empty-path file indices into staged
// and unstaged index slices preserving input order.
func PartitionChangeFileIndices(count int, keyAt func(int) (filePath string, staged bool)) (staged, unstaged []int) {
	if count <= 0 || keyAt == nil {
		return nil, nil
	}
	for i := range count {
		p, isStaged := keyAt(i)
		if p == "" {
			continue
		}
		if isStaged {
			staged = append(staged, i)
		} else {
			unstaged = append(unstaged, i)
		}
	}
	return staged, unstaged
}

// FindChangeFileIndex locates targetPath, preferring entries whose Staged flag
// matches preferStaged when hasPrefer is true, falling back to the first path
// match otherwise. Returns -1 when absent.
func FindChangeFileIndex(count int, targetPath string, preferStaged, hasPrefer bool, keyAt func(int) (filePath string, staged bool)) int {
	if targetPath == "" || count <= 0 || keyAt == nil {
		return -1
	}
	fallback := -1
	for i := range count {
		p, staged := keyAt(i)
		if p != targetPath {
			continue
		}
		if !hasPrefer || staged == preferStaged {
			return i
		}
		if fallback < 0 {
			fallback = i
		}
	}
	return fallback
}

var noiseExactNames = [...]string{
	"go.sum",
	"bun.lock",
	"yarn.lock",
	"bun.lockb",
	"cargo.lock",
	"poetry.lock",
	"gemfile.lock",
	"composer.lock",
	"pnpm-lock.yaml",
	"package-lock.json",
}

var noiseSuffixes = [...]string{
	".pb.go",
	"_gen.go",
	".gen.go",
	".min.js",
	".min.css",
}

// IsNoiseChangeName reports whether baseName (the display basename of a file
// path) represents a generated, lock, or minified noise file. Pure-ASCII names
// match in place without allocating; non-ASCII names normalize via strings.ToLower
// to preserve full Unicode case-folding semantics.
func IsNoiseChangeName(baseName string, isGenerated bool) bool {
	if isGenerated {
		return true
	}
	if baseName == "" {
		return false
	}
	name := baseName
	if !kernelbase.IsASCII(baseName) {
		name = strings.ToLower(baseName)
	}
	for _, exact := range noiseExactNames {
		if len(name) == len(exact) && strings.EqualFold(name, exact) {
			return true
		}
	}
	for _, suffix := range noiseSuffixes {
		if len(name) >= len(suffix) && strings.EqualFold(name[len(name)-len(suffix):], suffix) {
			return true
		}
	}
	return false
}

// CountTextLines counts newline-delimited lines in text (0 for empty text).
func CountTextLines(text string) int {
	if text == "" {
		return 0
	}
	n := strings.Count(text, "\n")
	if !strings.HasSuffix(text, "\n") {
		n++
	}
	return n
}

// ChangesTreeSig captures the structural signature of one changed file in the
// file-index tree.
type ChangesTreeSig struct {
	Path    string
	Kind    ChangeFileKind
	Added   uint64
	Deleted uint64
}

// ChangesFilesMatchSnapshot reports whether count files match snapshot entry-for-entry.
func ChangesFilesMatchSnapshot(snapshot []ChangesTreeSig, count int, sigAt func(int) ChangesTreeSig) bool {
	if len(snapshot) != count {
		return false
	}
	if count == 0 {
		return true
	}
	if sigAt == nil {
		return false
	}
	for i := range count {
		sig := sigAt(i)
		if sig.Path == "" || snapshot[i] != sig {
			return false
		}
	}
	return true
}

// ClampNoteIndex clamps index into [0, total-1], returning 0 when total <= 0.
func ClampNoteIndex(index, total int) int {
	if total <= 0 || index < 0 {
		return 0
	}
	if index >= total {
		return total - 1
	}
	return index
}

// StepNoteIndex wraps index by delta modulo total (returning 0 when total <= 0).
func StepNoteIndex(current, total, delta int) int {
	if total <= 0 {
		return 0
	}
	cur := ClampNoteIndex(current, total)
	return (cur + delta%total + total) % total
}

// NormalizeLineRange orders and clamps start/end into non-negative [lo, hi].
func NormalizeLineRange(start, end int) (lo, hi int) {
	lo, hi = min(start, end), max(start, end)
	if lo < 0 {
		lo = 0
	}
	if hi < lo {
		hi = lo
	}
	return lo, hi
}

// FormatNoteLocation formats "path:line" or "path:line-end" for review notes.
func FormatNoteLocation(filePath string, line, endLine int) string {
	var b strings.Builder
	b.WriteString(filePath)
	if line > 0 {
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(line))
		if endLine > line {
			b.WriteByte('-')
			b.WriteString(strconv.Itoa(endLine))
		}
	}
	return b.String()
}

// FormatReviewNotes formats count review notes as newline-delimited
// "location: body" lines for clipboard copy.
func FormatReviewNotes(count int, partsAt func(int) (filePath string, line, endLine int, body string)) string {
	if count <= 0 || partsAt == nil {
		return ""
	}
	var b strings.Builder
	for i := range count {
		if i > 0 {
			b.WriteByte('\n')
		}
		p, line, endLine, body := partsAt(i)
		loc := FormatNoteLocation(p, line, endLine)
		switch {
		case loc != "" && body != "":
			b.WriteString(loc)
			b.WriteString(": ")
			b.WriteString(body)
		case loc != "":
			b.WriteString(loc)
		default:
			b.WriteString(body)
		}
	}
	return b.String()
}

// IndexReviewNoteIndicesByKey maps each active file's ChangeEntryKey to the
// ordered note indices targeting that file (respecting optional Staged
// filtering when allowStaging is enabled).
func IndexReviewNoteIndicesByKey(
	fileCount, noteCount int,
	allowStaging bool,
	dupPaths map[string]bool,
	fileKeyAt func(int) (filePath string, staged bool),
	noteTargetAt func(int) (filePath string, staged *bool),
) map[ChangeEntryKey][]int {
	if noteCount <= 0 || fileCount <= 0 || fileKeyAt == nil || noteTargetAt == nil {
		return nil
	}
	type fileTarget struct {
		key    ChangeEntryKey
		staged bool
	}
	byPath := make(map[string][]fileTarget, fileCount)
	for i := range fileCount {
		p, staged := fileKeyAt(i)
		if p == "" {
			continue
		}
		byPath[p] = append(byPath[p], fileTarget{
			key:    ChangeEntryKeyOf(p, staged, allowStaging, dupPaths),
			staged: staged,
		})
	}
	var out map[ChangeEntryKey][]int
	for i := range noteCount {
		notePath, noteStaged := noteTargetAt(i)
		targets := byPath[notePath]
		if len(targets) == 0 {
			continue
		}
		for _, tgt := range targets {
			if allowStaging && noteStaged != nil && *noteStaged != tgt.staged {
				continue
			}
			if out == nil {
				out = make(map[ChangeEntryKey][]int)
			}
			out[tgt.key] = append(out[tgt.key], i)
		}
	}
	return out
}

// DiffStatsExtremes captures the widest representative added/deleted/binary
// stats rows across a list of changed files so UI callers can measure a uniform
// right-aligned stats column width in O(1) text measurements.
type DiffStatsExtremes struct {
	HasBinary bool
	HasBoth   bool
	BestBothA uint64
	BestBothD uint64
	HasOnlyA  bool
	MaxOnlyA  uint64
	HasOnlyD  bool
	MaxOnlyD  uint64
}

// ComputeDiffStatsExtremes scans count files and returns the widest
// representative stat values with zero heap allocations.
func ComputeDiffStatsExtremes(count int, infoAt func(int) (filePath string, kind ChangeFileKind, added, deleted uint64)) DiffStatsExtremes {
	var ext DiffStatsExtremes
	if count <= 0 || infoAt == nil {
		return ext
	}
	bestScore := 0
	for i := range count {
		p, kind, added, deleted := infoAt(i)
		if p == "" {
			continue
		}
		if kind == ChangeFileBinary {
			ext.HasBinary = true
			continue
		}
		showA := added > 0 || deleted == 0
		showD := deleted > 0 || added == 0
		switch {
		case showA && showD:
			score := UintDigits(added) + UintDigits(deleted)
			if !ext.HasBoth || score > bestScore || (score == bestScore && SaturatingAddUint64(added, deleted) > SaturatingAddUint64(ext.BestBothA, ext.BestBothD)) {
				ext.HasBoth = true
				bestScore = score
				ext.BestBothA = added
				ext.BestBothD = deleted
			}
		case showA:
			if !ext.HasOnlyA || added > ext.MaxOnlyA {
				ext.HasOnlyA = true
				ext.MaxOnlyA = added
			}
		case showD:
			if !ext.HasOnlyD || deleted > ext.MaxOnlyD {
				ext.HasOnlyD = true
				ext.MaxOnlyD = deleted
			}
		}
	}
	return ext
}
