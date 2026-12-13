package threadcore

import (
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ArtifactsMaxPreviewBytes caps inline artifact preview text rendered in UI.
const ArtifactsMaxPreviewBytes = 32 * 1024

// ArtifactKind classifies a session deliverable for filtering and preview
// rendering.
type ArtifactKind string

// Canonical artifact kinds.
const (
	ArtifactKindDoc   ArtifactKind = "doc"
	ArtifactKindImage ArtifactKind = "image"
	ArtifactKindData  ArtifactKind = "data"
	ArtifactKindPage  ArtifactKind = "page"
	ArtifactKindOther ArtifactKind = "other"
)

// NormalizeArtifactKind maps unrecognized or empty kinds to ArtifactKindOther.
func NormalizeArtifactKind(kind ArtifactKind) ArtifactKind {
	switch kind {
	case ArtifactKindDoc, ArtifactKindImage, ArtifactKindData, ArtifactKindPage, ArtifactKindOther:
		return kind
	default:
		return ArtifactKindOther
	}
}

// RevisionSelectID returns revID when non-empty, or the 1-based string index.
func RevisionSelectID(revID string, index int) string {
	if revID != "" {
		return revID
	}
	return strconv.Itoa(index + 1)
}

// VersionNumber strips optional leading 'v'/'V' and whitespace from id, falling
// back to the 1-based index when empty.
func VersionNumber(id string, index int) string {
	trimmed := strings.TrimSpace(id)
	if len(trimmed) > 1 && (trimmed[0] == 'v' || trimmed[0] == 'V') {
		trimmed = trimmed[1:]
	}
	if trimmed != "" {
		return trimmed
	}
	return strconv.Itoa(index + 1)
}

// VersionTag formats id as a "v<num>" badge label.
func VersionTag(id string, index int) string {
	return "v" + VersionNumber(id, index)
}

// LatestRevisionIndex returns the index of the latest revision (count-1) and
// true, or (-1, false) when count <= 0.
func LatestRevisionIndex(count int) (int, bool) {
	if count <= 0 {
		return -1, false
	}
	return count - 1, true
}

// ActiveRevisionIndex resolves the selected revision index for an artifact with
// revCount revisions. When artifactID is empty or wantVersion does not match
// any revision, the latest revision (revCount-1) is selected.
func ActiveRevisionIndex(artifactID string, revCount int, idAt func(int) string, selectedVersions map[string]string) (idx int, isLatest, ok bool) {
	if revCount <= 0 {
		return -1, false, false
	}
	latestIdx := revCount - 1
	if artifactID != "" && len(selectedVersions) > 0 {
		if want := selectedVersions[artifactID]; want != "" {
			for i := latestIdx; i >= 0; i-- {
				revID := idAt(i)
				if revID == want || RevisionSelectID(revID, i) == want {
					return i, i == latestIdx, true
				}
			}
		}
	}
	return latestIdx, true, true
}

// ResolveSelectedVersionID resolves the active revision ID for Overview's
// artifact version picker, falling back to the latest revision's ID when the
// stored selection is absent or stale.
func ResolveSelectedVersionID(artifactID string, revCount int, idAt func(int) string, selectedVersions map[string]string) string {
	if revCount <= 0 {
		return ""
	}
	if artifactID != "" && selectedVersions != nil {
		if cur := selectedVersions[artifactID]; cur != "" {
			for i := range revCount {
				if idAt(i) == cur {
					return cur
				}
			}
		}
	}
	return idAt(revCount - 1)
}

// PrepareArtifacts deduplicates items by non-empty ID (newest latestUpdatedAt
// wins; later item breaks ties), stably sorts newest-first with zero timestamps
// last, and returns both the ordered slice and ID lookup map. Empty-ID items
// are preserved in the ordered slice and never inserted into byID.
func PrepareArtifacts[A any](items []A, idOf func(A) string, updatedAtOf func(A) time.Time) ([]A, map[string]A) {
	if len(items) == 0 {
		return nil, nil
	}
	ordered := make([]A, 0, len(items))
	indexByID := make(map[string]int, len(items))
	for i := range items {
		item := items[i]
		id := idOf(item)
		if id == "" {
			ordered = append(ordered, item)
			continue
		}
		if prevIdx, exists := indexByID[id]; exists {
			prevTime := updatedAtOf(ordered[prevIdx])
			currTime := updatedAtOf(item)
			if !currTime.Before(prevTime) {
				ordered[prevIdx] = item
			}
			continue
		}
		indexByID[id] = len(ordered)
		ordered = append(ordered, item)
	}
	sort.SliceStable(ordered, func(_i, _j int) bool {
		return func(a, b A) int {
			ta, tb := updatedAtOf(a), updatedAtOf(b)
			switch {
			case ta.IsZero() && tb.IsZero():
				return 0
			case ta.IsZero():
				return 1
			case tb.IsZero():
				return -1
			case ta.After(tb):
				return -1
			case tb.After(ta):
				return 1
			default:
				return 0
			}
		}(ordered[_i], ordered[_j]) < 0
	},
	)
	byID := make(map[string]A, len(ordered))
	for i := range ordered {
		if id := idOf(ordered[i]); id != "" {
			byID[id] = ordered[i]
		}
	}
	return ordered, byID
}

// ResolveArtifactWithSiblings resolves targetID and its referenced siblings
// using the exact deduplication precedence of PrepareArtifacts without sorting
// or indexing the full slice.
func ResolveArtifactWithSiblings[A any](
	items []A,
	targetID string,
	idOf func(A) string,
	siblingsOf func(A) []string,
	updatedAtOf func(A) time.Time,
) (A, map[string]A, bool) {
	var zero A
	if targetID == "" {
		return zero, nil, false
	}
	var selected A
	hasSelected := false
	for i := range items {
		item := items[i]
		if idOf(item) != targetID {
			continue
		}
		if !hasSelected || !updatedAtOf(item).Before(updatedAtOf(selected)) {
			selected = item
			hasSelected = true
		}
	}
	if !hasSelected {
		return zero, nil, false
	}
	byID := map[string]A{targetID: selected}
	sibIDs := siblingsOf(selected)
	if len(sibIDs) == 0 {
		return selected, byID, true
	}
	want := make(map[string]struct{}, len(sibIDs))
	for _, sibID := range sibIDs {
		if sibID != "" && sibID != targetID {
			want[sibID] = struct{}{}
		}
	}
	for i := range items {
		item := items[i]
		id := idOf(item)
		if _, ok := want[id]; !ok {
			continue
		}
		if prev, exists := byID[id]; !exists || !updatedAtOf(item).Before(updatedAtOf(prev)) {
			byID[id] = item
		}
	}
	return selected, byID, true
}

// FilterArtifacts filters items by ArtifactKind and case-insensitive substring
// query. When both kind and query are empty, items is returned directly without
// allocation.
func FilterArtifacts[A any](
	items []A,
	kind ArtifactKind,
	query string,
	kindOf func(A) ArtifactKind,
	matchesQuery func(A, string) bool,
) []A {
	needle := NormalizeQuery(query)
	if kind == "" && needle == "" {
		return items
	}
	filtered := make([]A, 0, len(items))
	for i := range items {
		item := items[i]
		if kind != "" && NormalizeArtifactKind(kindOf(item)) != kind {
			continue
		}
		if needle != "" && !matchesQuery(item, needle) {
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered
}

// ArtifactMatchesQuery reports whether an artifact's metadata or revisions
// match lowerNeedle (normalized via NormalizeQuery).
func ArtifactMatchesQuery(
	title, sourceAgent, turnExcerpt, currentSessionLabel, lowerNeedle string,
	revCount int,
	revTextAt func(int) (path, summary, language string),
) bool {
	if ContainsFold(title, lowerNeedle) {
		return true
	}
	source := sourceAgent
	if source == "" {
		source = currentSessionLabel
	}
	if ContainsFold(source, lowerNeedle) {
		return true
	}
	if turnExcerpt != "" && ContainsFold(turnExcerpt, lowerNeedle) {
		return true
	}
	for i := range revCount {
		p, summary, lang := revTextAt(i)
		if ContainsFold(p, lowerNeedle) || ContainsFold(summary, lowerNeedle) || ContainsFold(lang, lowerNeedle) {
			return true
		}
	}
	return false
}

// ResolveSiblings returns the unique, non-self sibling artifacts present in byID
// preserving the order in siblingIDs.
func ResolveSiblings[A any](selfID string, siblingIDs []string, byID map[string]A) []A {
	if len(siblingIDs) == 0 || len(byID) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(siblingIDs))
	siblings := make([]A, 0, len(siblingIDs))
	for _, id := range siblingIDs {
		if id == "" || id == selfID || seen[id] {
			continue
		}
		sib, ok := byID[id]
		if !ok {
			continue
		}
		seen[id] = true
		siblings = append(siblings, sib)
	}
	return siblings
}

// TruncatePreviewContent caps content at maxBytes along a valid UTF-8 rune
// boundary and appends "\n…" when truncated. When maxBytes <= 0,
// ArtifactsMaxPreviewBytes is used.
func TruncatePreviewContent(content string, maxBytes int) string {
	if maxBytes <= 0 {
		maxBytes = ArtifactsMaxPreviewBytes
	}
	if len(content) <= maxBytes {
		return content
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(content[cut]) {
		cut--
	}
	return content[:cut] + "\n…"
}

// JoinMiddleDot joins non-blank trimmed parts with " · ".
func JoinMiddleDot(parts ...string) string {
	var b strings.Builder
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteString(" · ")
		}
		b.WriteString(part)
	}
	return b.String()
}
