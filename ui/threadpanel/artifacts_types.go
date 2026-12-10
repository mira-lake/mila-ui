package threadpanel

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

const artifactsMaxPreviewBytes = 32 * 1024

// ArtifactKind classifies a session deliverable for filtering, iconography,
// and preview rendering.
type ArtifactKind string

const (
	// ArtifactKindDoc identifies a Markdown document deliverable rendered with markdown.MarkdownReader.
	ArtifactKindDoc ArtifactKind = "doc"
	// ArtifactKindImage identifies an image deliverable rendered as a summary preview card.
	ArtifactKindImage ArtifactKind = "image"
	// ArtifactKindData identifies a code, JSON, or structured text deliverable rendered with codeblock.CodeBlock.
	ArtifactKindData ArtifactKind = "data"
	// ArtifactKindPage identifies an HTML or web page deliverable rendered as a summary preview card.
	ArtifactKindPage ArtifactKind = "page"
	// ArtifactKindOther identifies a deliverable without an inline preview renderer.
	ArtifactKindOther ArtifactKind = "other"
)

// ArtifactRevision holds one immutable version snapshot of an Artifact.
type ArtifactRevision struct {
	// ID uniquely identifies this revision within its parent Artifact (for example, "1" or "2").
	ID string
	// Path is the host-supplied workspace path for display, copying, and open-in-workspace intents.
	Path string
	// SizeLabel is the caller-formatted file size readout (for example, "14 KB").
	SizeLabel string
	// UpdatedAt records when this revision was written. The zero time means unknown.
	UpdatedAt time.Time
	// Content carries inline preview text (Markdown for ArtifactKindDoc, or code/JSON/text
	// for ArtifactKindData). Rendering caps overly large previews at 32 KiB without mutating Content.
	Content string
	// Language optionally declares the syntax highlighting language for codeblock.CodeBlock
	// (for example, "json" or "go").
	Language string
	// Summary optionally supplies a short caption for image and page preview cards.
	Summary string
}

// Artifact describes one deduplicated deliverable produced during a session.
// Revisions are ordered oldest-to-newest so the last element (highest index)
// is the latest revision.
type Artifact struct {
	// ID uniquely identifies the deliverable within ArtifactsData.Items.
	ID string
	// Title is the display name of the deliverable.
	Title string
	// Kind selects filtering behavior, iconography, and preview rendering.
	// An empty value is treated as ArtifactKindOther.
	Kind ArtifactKind
	// SourceAgent names the agent or collaborator that produced the deliverable.
	// An empty string indicates the current session.
	SourceAgent string
	// SourceTurnID identifies the originating conversation turn for jump-to-turn navigation.
	SourceTurnID string
	// TurnExcerpt optionally supplies a short excerpt from the originating turn.
	TurnExcerpt string
	// Revisions stores versions ordered oldest-to-newest; Revisions[len(Revisions)-1]
	// is treated as the latest revision.
	Revisions []ArtifactRevision
	// SiblingIDs optionally lists IDs of other deliverables produced in the same turn.
	SiblingIDs []string
}

// ArtifactsData carries the immutable deliverable snapshot and reference clock
// rendered by ArtifactsPanel.
type ArtifactsData struct {
	// Items holds the session deliverables to deduplicate, sort newest-first, and display.
	Items []Artifact
	// Now is the caller-owned reference clock for relative timestamps. The zero time means unknown.
	Now time.Time
}

// ArtifactsState holds caller-owned interactive state for one mounted ArtifactsPanel.
// Its zero value is ready to use; do not copy after first use.
type ArtifactsState struct {
	// SelectedID identifies the currently inspected Artifact.ID.
	SelectedID string
	// SelectedVersions maps Artifact.ID to the chosen ArtifactRevision.ID.
	// Absent or unrecognized IDs fall back to the artifact's latest revision.
	SelectedVersions map[string]string
	// KindFilter restricts the deliverable list to a single ArtifactKind.
	// An empty string displays all artifact kinds.
	KindFilter ArtifactKind
	// Query holds the case-insensitive search substring applied to the deliverable list.
	Query string
	// DetailOpen tracks narrow-mode drill-down from the deliverable list into the preview pane.
	DetailOpen bool
	// ProvenanceOpen controls whether the provenance metadata section is expanded.
	// When nil, ArtifactsPanel lazily initializes it to true in wide mode and false in narrow mode.
	ProvenanceOpen *bool
	// List retains native focus, scroll, and item identity for the deliverable list.
	List list.State
	// ListScroll retains the scroll offset of the deliverable list pane.
	ListScroll ui.ScrollState
	// PreviewScroll retains the scroll offset of the preview pane.
	PreviewScroll ui.ScrollState
	// CodeState retains read-only editor presentation state for ArtifactKindData previews.
	CodeState codeblock.State

	markdownState     markdown.State
	versionSelection  string
	activePreviewKey  artifactRevisionKey
	activeCodeKey     artifactRevisionKey
	relTimeWidthCache textmeasure.Table
	preparedCache     artifactsPreparedCache
}

type artifactsPreparedCache struct {
	valid   bool
	raw     []Artifact
	ordered []Artifact
	byID    map[string]Artifact
}

type artifactRevisionKey struct {
	artifactID string
	revisionID string
	valid      bool
}

// ArtifactsOptions configures layout mode, accessibility label, motion, and
// host intent callbacks for ArtifactsPanel.
type ArtifactsOptions struct {
	// Width is the panel width in DIPs used to select narrow drill-down
	// (< WideSplitThreshold) versus wide master-detail split (>= WideSplitThreshold).
	// When <= 0, ArtifactsPanel falls back to the active context width.
	Width float32
	// Label overrides the accessible label of the panel region.
	// When empty, the localized artifacts title is used.
	Label string
	// ReduceMotion disables local motion in addition to system reduced-motion settings.
	ReduceMotion bool
	// OnSelect reports that the user selected an artifact by ID via the list or a sibling chip.
	OnSelect func(id string)
	// OnSelectVersion reports that the user selected revisionID for artifactID.
	OnSelectVersion func(artifactID, revisionID string)
	// OnOpenInWorkspace requests opening path for artifactID in a main workspace tab.
	OnOpenInWorkspace func(artifactID, path string)
	// OnJumpToTurn requests jumping to turnID for artifactID in the conversation view.
	OnJumpToTurn func(artifactID, turnID string)
}

// ActiveRevision returns the selected ArtifactRevision for item, or the latest
// revision (last element of item.Revisions) when no matching selection exists,
// together with whether the returned revision is the latest. If item.Revisions
// is empty, ActiveRevision returns the zero ArtifactRevision and false.
func (s *ArtifactsState) ActiveRevision(item Artifact) (ArtifactRevision, bool) {
	rev, _, isLatest, ok := activeRevisionAt(s, item)
	if !ok {
		return ArtifactRevision{}, false
	}
	return rev, isLatest
}

func activeRevisionAt(s *ArtifactsState, item Artifact) (ArtifactRevision, int, bool, bool) {
	n := len(item.Revisions)
	if n == 0 {
		return ArtifactRevision{}, -1, false, false
	}
	latestIdx := n - 1
	if s != nil && len(s.SelectedVersions) > 0 {
		if want := s.SelectedVersions[item.ID]; want != "" {
			for i := latestIdx; i >= 0; i-- {
				if revisionSelectID(item.Revisions[i], i) == want || item.Revisions[i].ID == want {
					return item.Revisions[i], i, i == latestIdx, true
				}
			}
		}
	}
	return item.Revisions[latestIdx], latestIdx, true, true
}

func latestRevisionAt(item Artifact) (ArtifactRevision, int, bool) {
	n := len(item.Revisions)
	if n == 0 {
		return ArtifactRevision{}, -1, false
	}
	return item.Revisions[n-1], n - 1, true
}

func latestUpdatedAt(item Artifact) time.Time {
	rev, _, ok := latestRevisionAt(item)
	if !ok {
		return time.Time{}
	}
	return rev.UpdatedAt
}

func normalizeArtifactKind(kind ArtifactKind) ArtifactKind {
	switch kind {
	case ArtifactKindDoc, ArtifactKindImage, ArtifactKindData, ArtifactKindPage, ArtifactKindOther:
		return kind
	default:
		return ArtifactKindOther
	}
}

func revisionSelectID(rev ArtifactRevision, index int) string {
	if rev.ID != "" {
		return rev.ID
	}
	return strconv.Itoa(index + 1)
}

func versionNumber(id string, index int) string {
	trimmed := strings.TrimSpace(id)
	if len(trimmed) > 1 && (trimmed[0] == 'v' || trimmed[0] == 'V') {
		trimmed = trimmed[1:]
	}
	if trimmed != "" {
		return trimmed
	}
	return strconv.Itoa(index + 1)
}

func versionTag(id string, index int) string {
	return "v" + versionNumber(id, index)
}

func prepareArtifactsCached(state *ArtifactsState, items []Artifact) ([]Artifact, map[string]Artifact) {
	if len(items) == 0 {
		if state != nil && state.preparedCache.valid {
			state.preparedCache = artifactsPreparedCache{}
		}
		return nil, nil
	}
	if state != nil && state.preparedCache.valid && artifactsSliceEqual(state.preparedCache.raw, items) {
		return state.preparedCache.ordered, state.preparedCache.byID
	}
	ordered, byID := prepareArtifacts(items)
	if state != nil {
		state.preparedCache = artifactsPreparedCache{
			valid:   true,
			raw:     cloneArtifactsSnapshot(items),
			ordered: ordered,
			byID:    byID,
		}
	}
	return ordered, byID
}

func artifactsSliceEqual(a, b []Artifact) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !artifactEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}

func artifactEqual(a, b Artifact) bool {
	if a.ID != b.ID ||
		a.Title != b.Title ||
		a.Kind != b.Kind ||
		a.SourceAgent != b.SourceAgent ||
		a.SourceTurnID != b.SourceTurnID ||
		a.TurnExcerpt != b.TurnExcerpt ||
		len(a.Revisions) != len(b.Revisions) ||
		len(a.SiblingIDs) != len(b.SiblingIDs) {
		return false
	}
	for i := range a.Revisions {
		ra, rb := a.Revisions[i], b.Revisions[i]
		if ra.ID != rb.ID ||
			ra.Path != rb.Path ||
			ra.SizeLabel != rb.SizeLabel ||
			ra.Content != rb.Content ||
			ra.Language != rb.Language ||
			ra.Summary != rb.Summary ||
			!ra.UpdatedAt.Equal(rb.UpdatedAt) ||
			ra.UpdatedAt.Location() != rb.UpdatedAt.Location() {
			return false
		}
	}
	for i := range a.SiblingIDs {
		if a.SiblingIDs[i] != b.SiblingIDs[i] {
			return false
		}
	}
	return true
}

func cloneArtifactsSnapshot(items []Artifact) []Artifact {
	out := make([]Artifact, len(items))
	for i, item := range items {
		item.Revisions = slices.Clone(item.Revisions)
		item.SiblingIDs = slices.Clone(item.SiblingIDs)
		out[i] = item
	}
	return out
}

func prepareArtifacts(items []Artifact) ([]Artifact, map[string]Artifact) {
	ordered := make([]Artifact, 0, len(items))
	indexByID := make(map[string]int, len(items))
	for _, item := range items {
		if item.ID == "" {
			ordered = append(ordered, item)
			continue
		}
		if prevIdx, exists := indexByID[item.ID]; exists {
			prevTime := latestUpdatedAt(ordered[prevIdx])
			currTime := latestUpdatedAt(item)
			if !currTime.Before(prevTime) {
				ordered[prevIdx] = item
			}
			continue
		}
		indexByID[item.ID] = len(ordered)
		ordered = append(ordered, item)
	}
	slices.SortStableFunc(ordered, func(a, b Artifact) int {
		ta, tb := latestUpdatedAt(a), latestUpdatedAt(b)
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
	})
	byID := make(map[string]Artifact, len(ordered))
	for _, item := range ordered {
		if item.ID != "" {
			byID[item.ID] = item
		}
	}
	return ordered, byID
}

// resolveArtifactWithSiblings resolves targetID and its referenced siblings using
// the same deduplication precedence as prepareArtifacts without sorting or
// filtering the full item slice during narrow detail-only repaints.
func resolveArtifactWithSiblings(items []Artifact, targetID string) (Artifact, map[string]Artifact, bool) {
	if targetID == "" {
		return Artifact{}, nil, false
	}
	var selected Artifact
	hasSelected := false
	for _, item := range items {
		if item.ID != targetID {
			continue
		}
		if !hasSelected || !latestUpdatedAt(item).Before(latestUpdatedAt(selected)) {
			selected = item
			hasSelected = true
		}
	}
	if !hasSelected {
		return Artifact{}, nil, false
	}
	byID := map[string]Artifact{targetID: selected}
	if len(selected.SiblingIDs) == 0 {
		return selected, byID, true
	}
	want := make(map[string]struct{}, len(selected.SiblingIDs))
	for _, sibID := range selected.SiblingIDs {
		if sibID != "" && sibID != targetID {
			want[sibID] = struct{}{}
		}
	}
	for _, item := range items {
		if _, ok := want[item.ID]; !ok {
			continue
		}
		if prev, exists := byID[item.ID]; !exists || !latestUpdatedAt(item).Before(latestUpdatedAt(prev)) {
			byID[item.ID] = item
		}
	}
	return selected, byID, true
}

func filterArtifacts(items []Artifact, kind ArtifactKind, query, currentSessionLabel string) []Artifact {
	needle := strings.ToLower(strings.TrimSpace(query))
	if kind == "" && needle == "" {
		return items
	}
	filtered := make([]Artifact, 0, len(items))
	for _, item := range items {
		if kind != "" && normalizeArtifactKind(item.Kind) != kind {
			continue
		}
		if needle != "" && !artifactMatchesQuery(item, needle, currentSessionLabel) {
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered
}

func artifactMatchesQuery(item Artifact, needle, currentSessionLabel string) bool {
	if strings.Contains(strings.ToLower(item.Title), needle) {
		return true
	}
	source := item.SourceAgent
	if source == "" {
		source = currentSessionLabel
	}
	if strings.Contains(strings.ToLower(source), needle) {
		return true
	}
	if item.TurnExcerpt != "" && strings.Contains(strings.ToLower(item.TurnExcerpt), needle) {
		return true
	}
	for _, rev := range item.Revisions {
		if strings.Contains(strings.ToLower(rev.Path), needle) ||
			strings.Contains(strings.ToLower(rev.Summary), needle) ||
			strings.Contains(strings.ToLower(rev.Language), needle) {
			return true
		}
	}
	return false
}

func resolveSiblings(item Artifact, byID map[string]Artifact) []Artifact {
	if len(item.SiblingIDs) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(item.SiblingIDs))
	siblings := make([]Artifact, 0, len(item.SiblingIDs))
	for _, id := range item.SiblingIDs {
		if id == "" || id == item.ID || seen[id] {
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

func truncatePreviewContent(content string) string {
	if len(content) <= artifactsMaxPreviewBytes {
		return content
	}
	cut := artifactsMaxPreviewBytes
	for cut > 0 && !utf8.RuneStart(content[cut]) {
		cut--
	}
	return content[:cut] + "\n…"
}

func joinMiddleDot(parts ...string) string {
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

func pathBaseOrTitle(path, title string) string {
	trimmed := strings.TrimRight(path, "/\\")
	if trimmed != "" {
		if idx := strings.LastIndexAny(trimmed, "/\\"); idx >= 0 && idx+1 < len(trimmed) {
			return trimmed[idx+1:]
		}
		return trimmed
	}
	return title
}
