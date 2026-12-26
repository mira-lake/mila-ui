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

// RevisionSelectID separates explicit picker keys from decimal anonymous
// positions. The prefix is private to the picker and preview identity.
func RevisionSelectID(revID string, index int) string {
	if revID != "" {
		return "id:" + revID
	}
	return strconv.Itoa(index + 1)
}

// RevisionSelection retains anonymous positions when a numeric ID already
// owns the corresponding ordinal in the host's selection map.
type RevisionSelection struct {
	anonymous map[string]int
}

// Select translates a picker key back to the host value and reports changes.
func (s *RevisionSelection) Select(versions *map[string]string, artifactID, key string, count int, idAt func(int) string) (string, bool) {
	if s == nil || versions == nil || artifactID == "" || count <= 0 || idAt == nil {
		return "", false
	}
	id, explicit := strings.CutPrefix(key, "id:")
	if id == "" {
		return "", false
	}
	position := 0
	if !explicit {
		n, err := strconv.Atoi(key)
		if err != nil || n < 1 || n > count || idAt(n-1) != "" {
			return "", false
		}
		// Retain legacy ordinals where they are unambiguous. On collision
		// the empty revision ID signals an anonymous selection.
		for i := range count {
			if idAt(i) == key {
				id = ""
				position = n
				break
			}
		}
	}
	if old, ok := (*versions)[artifactID]; ok && old == id && s.anonymous[artifactID] == position {
		return id, false
	}
	if position > 0 {
		if s.anonymous == nil {
			s.anonymous = make(map[string]int)
		}
		s.anonymous[artifactID] = position
	} else {
		delete(s.anonymous, artifactID)
	}
	if *versions == nil {
		*versions = make(map[string]string)
	}
	(*versions)[artifactID] = id
	return id, true
}

// Active resolves an anonymous position only while the corresponding empty
// host entry exists and the revision at that position still has no ID.
func (s *RevisionSelection) Active(artifactID string, count int, idAt func(int) string, versions map[string]string) (int, bool, bool) {
	if s != nil && artifactID != "" {
		if id, ok := versions[artifactID]; !ok || id != "" {
			delete(s.anonymous, artifactID)
		} else if n := s.anonymous[artifactID]; n > 0 && n <= count && idAt(n-1) == "" {
			return n - 1, n == count, true
		}
	}
	return ActiveRevisionIndex(artifactID, count, idAt, versions)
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
			fallback := -1
			for i := latestIdx; i >= 0; i-- {
				revID := idAt(i)
				if revID == want {
					return i, i == latestIdx, true
				}
				if revID == "" && RevisionSelectID(revID, i) == want {
					fallback = i
				}
			}
			if fallback >= 0 {
				return fallback, fallback == latestIdx, true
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

// PrepareArtifacts deduplicates items in [0, count) by non-empty ID (newest
// updatedAt wins; later item breaks ties), stably sorts indices newest-first
// with zero timestamps last, and returns both the ordered index slice and ID
// lookup map. Empty-ID items are preserved in order and omitted from byID.
func PrepareArtifacts(count int, idAt func(int) string, updatedAt func(int) time.Time) ([]int, map[string]int) {
	if count <= 0 || idAt == nil || updatedAt == nil {
		return nil, nil
	}
	ordered := make([]int, 0, count)
	indexByID := make(map[string]int, count)
	for i := range count {
		id := idAt(i)
		if id == "" {
			ordered = append(ordered, i)
			continue
		}
		if prevPos, exists := indexByID[id]; exists {
			prevTime := updatedAt(ordered[prevPos])
			currTime := updatedAt(i)
			if !currTime.Before(prevTime) {
				ordered[prevPos] = i
			}
			continue
		}
		indexByID[id] = len(ordered)
		ordered = append(ordered, i)
	}
	for id, pos := range indexByID {
		indexByID[id] = ordered[pos]
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		ta, tb := updatedAt(ordered[i]), updatedAt(ordered[j])
		if ta.IsZero() {
			return false
		}
		if tb.IsZero() {
			return true
		}
		return ta.After(tb)
	})
	return ordered, indexByID
}

// ResolveArtifactWithSiblings resolves targetID and its referenced sibling
// indices using the exact deduplication precedence of PrepareArtifacts without
// sorting or indexing the full slice.
func ResolveArtifactWithSiblings(
	count int,
	targetID string,
	idAt func(int) string,
	siblingsAt func(int) []string,
	updatedAt func(int) time.Time,
) (selectedIdx int, byID map[string]int, ok bool) {
	if targetID == "" || count <= 0 || idAt == nil || updatedAt == nil {
		return -1, nil, false
	}
	selectedIdx = -1
	for i := range count {
		if idAt(i) != targetID {
			continue
		}
		if selectedIdx < 0 || !updatedAt(i).Before(updatedAt(selectedIdx)) {
			selectedIdx = i
		}
	}
	if selectedIdx < 0 {
		return -1, nil, false
	}
	byID = map[string]int{targetID: selectedIdx}
	var sibIDs []string
	if siblingsAt != nil {
		sibIDs = siblingsAt(selectedIdx)
	}
	if len(sibIDs) == 0 {
		return selectedIdx, byID, true
	}
	want := make(map[string]struct{}, len(sibIDs))
	for _, sibID := range sibIDs {
		if sibID != "" && sibID != targetID {
			want[sibID] = struct{}{}
		}
	}
	for i := range count {
		id := idAt(i)
		if _, wanted := want[id]; !wanted {
			continue
		}
		if prevIdx, exists := byID[id]; !exists || !updatedAt(i).Before(updatedAt(prevIdx)) {
			byID[id] = i
		}
	}
	return selectedIdx, byID, true
}

// FilterArtifactIndices filters items in [0, count) by ArtifactKind and
// case-insensitive substring query. When both kind and query are empty, it
// returns (nil, true) without allocating so callers can reuse their input slice.
func FilterArtifactIndices(
	count int,
	kind ArtifactKind,
	query string,
	kindAt func(int) ArtifactKind,
	matchesQuery func(int, string) bool,
) (indices []int, allMatched bool) {
	needle := NormalizeQuery(query)
	if kind == "" && needle == "" {
		return nil, true
	}
	if count <= 0 {
		return nil, false
	}
	filtered := make([]int, 0, count)
	for i := range count {
		if kind != "" && (kindAt == nil || NormalizeArtifactKind(kindAt(i)) != kind) {
			continue
		}
		if needle != "" && (matchesQuery == nil || !matchesQuery(i, needle)) {
			continue
		}
		filtered = append(filtered, i)
	}
	return filtered, false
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

// ResolveSiblingIDs returns the unique, non-self sibling IDs present according
// to hasID, preserving the order in siblingIDs.
func ResolveSiblingIDs(selfID string, siblingIDs []string, hasID func(string) bool) []string {
	if len(siblingIDs) == 0 || hasID == nil {
		return nil
	}
	seen := make(map[string]bool, len(siblingIDs))
	siblings := make([]string, 0, len(siblingIDs))
	for _, id := range siblingIDs {
		if id == "" || id == selfID || seen[id] || !hasID(id) {
			continue
		}
		seen[id] = true
		siblings = append(siblings, id)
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
