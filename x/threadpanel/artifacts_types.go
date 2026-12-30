package threadpanel

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// ArtifactKind classifies a session deliverable for filtering, iconography,
// and preview rendering.
type ArtifactKind string

const (
	// ArtifactKindDoc identifies a Markdown document deliverable rendered with markdown.Reader.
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
	// for ArtifactKindData). ArtifactsPanel retains up to 32 KiB of source plus a truncation marker.
	// ArtifactView displays the full source. Neither changes Content.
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
	panelUpdates
	// SelectedID identifies the currently inspected Artifact.ID.
	SelectedID string
	// SelectedVersions maps Artifact.ID to the chosen ArtifactRevision.ID.
	// A revision without an ID uses its one-based position. If that position
	// conflicts with an explicit ID, the map stores "" and only this
	// ArtifactsState can recover the selected position. Missing or unknown
	// selections fall back to the latest revision. Leaving a preview clears
	// its entry without calling OnSelectVersion.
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
	ListScroll *ui.ScrollState
	// PreviewScroll retains the scroll offset of the preview pane.
	PreviewScroll *ui.ScrollState
	// CodeState retains read-only editor presentation state for ArtifactKindData previews.
	CodeState codeblock.State

	revisionSelection threadcore.RevisionSelection
	markdownState     markdown.State
	activePreviewKey  artifactRevisionKey
	relTimeWidthCache textmeasure.Table
	preparedCache     artifactsPreparedCache
}

// Reset resets the embedded Markdown preview state and clears cached prepared
// snapshots while keeping ArtifactsState reusable across remounts. Safe on a
// nil receiver and idempotent.
func (s *ArtifactsState) Reset() {
	if s != nil {
		s.markdownState.Reset()
		s.preparedCache = artifactsPreparedCache{}
	}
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

// ArtifactsOptions configures layout mode, accessibility label, and host intent
// callbacks for ArtifactsPanel. Configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type ArtifactsOptions struct {
	// Width is the panel width in DIPs used to select narrow drill-down
	// (< WideSplitThreshold) versus wide master-detail split (>= WideSplitThreshold).
	// When <= 0, ArtifactsPanel falls back to the active context width.
	Width float32
	// Label overrides the accessible label of the panel region.
	// When nil or returning empty, the localized artifacts title is used.
	Label prop.Text
	// OnSelect reports that the user selected an artifact by ID via the list or a sibling chip.
	OnSelect func(id string)
	// OnSelectVersion reports that the user selected revisionID for artifactID.
	// An anonymous revision whose position conflicts with an explicit ID
	// reports "". Only the current ArtifactsState retains its position.
	// Supply unique nonempty revision IDs for unambiguous callbacks.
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
	var selected map[string]string
	var selection *threadcore.RevisionSelection
	if s != nil {
		selection = &s.revisionSelection
		selected = s.SelectedVersions
	}
	idx, isLatest, ok := selection.Active(item.ID, len(item.Revisions), func(i int) string {
		return item.Revisions[i].ID
	}, selected)
	if !ok {
		return ArtifactRevision{}, -1, false, false
	}
	return item.Revisions[idx], idx, isLatest, true
}

func latestRevisionAt(item Artifact) (ArtifactRevision, int, bool) {
	idx, ok := threadcore.LatestRevisionIndex(len(item.Revisions))
	if !ok {
		return ArtifactRevision{}, -1, false
	}
	return item.Revisions[idx], idx, true
}

func latestUpdatedAt(item Artifact) time.Time {
	rev, _, ok := latestRevisionAt(item)
	if !ok {
		return time.Time{}
	}
	return rev.UpdatedAt
}

func normalizeArtifactKind(kind ArtifactKind) ArtifactKind {
	return ArtifactKind(threadcore.NormalizeArtifactKind(threadcore.ArtifactKind(kind)))
}

func revisionSelectID(rev ArtifactRevision, index int) string {
	return threadcore.RevisionSelectID(rev.ID, index)
}

func versionNumber(id string, index int) string {
	return threadcore.VersionNumber(id, index)
}

func versionTag(id string, index int) string {
	return threadcore.VersionTag(id, index)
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
	raw := cloneArtifactsSnapshot(items)
	ordered, byID := prepareArtifacts(raw)
	if state != nil {
		state.preparedCache = artifactsPreparedCache{
			valid:   true,
			raw:     raw,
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

func sameTimeWithLocation(a, b time.Time) bool {
	if !a.Equal(b) {
		return false
	}
	if a.Location() == b.Location() {
		return true
	}
	nameA, offA := a.Zone()
	nameB, offB := b.Zone()
	return offA == offB && nameA == nameB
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
		if !sameArtifactRevision(a.Revisions[i], b.Revisions[i]) {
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
	order, byIdx := threadcore.PrepareArtifacts(
		len(items),
		func(i int) string { return items[i].ID },
		func(i int) time.Time { return latestUpdatedAt(items[i]) },
	)
	if len(order) == 0 {
		return nil, nil
	}
	ordered := make([]Artifact, len(order))
	for i, idx := range order {
		ordered[i] = items[idx]
	}
	byID := make(map[string]Artifact, len(byIdx))
	for id, idx := range byIdx {
		byID[id] = items[idx]
	}
	return ordered, byID
}

// resolveArtifactWithSiblings resolves targetID and its referenced siblings using
// the same deduplication precedence as prepareArtifacts without sorting or
// filtering the full item slice during narrow detail-only repaints.
func resolveArtifactWithSiblings(items []Artifact, targetID string) (Artifact, map[string]Artifact, bool) {
	selIdx, byIdx, ok := threadcore.ResolveArtifactWithSiblings(
		len(items),
		targetID,
		func(i int) string { return items[i].ID },
		func(i int) []string { return items[i].SiblingIDs },
		func(i int) time.Time { return latestUpdatedAt(items[i]) },
	)
	if !ok {
		return Artifact{}, nil, false
	}
	byID := make(map[string]Artifact, len(byIdx))
	for id, idx := range byIdx {
		byID[id] = items[idx]
	}
	return items[selIdx], byID, true
}

func filterArtifacts(items []Artifact, kind ArtifactKind, query, currentSessionLabel string) []Artifact {
	indices, all := threadcore.FilterArtifactIndices(
		len(items),
		threadcore.ArtifactKind(kind),
		query,
		func(i int) threadcore.ArtifactKind { return threadcore.ArtifactKind(items[i].Kind) },
		func(i int, needle string) bool {
			item := items[i]
			return threadcore.ArtifactMatchesQuery(
				item.Title,
				item.SourceAgent,
				item.TurnExcerpt,
				currentSessionLabel,
				needle,
				len(item.Revisions),
				func(rIdx int) (string, string, string) {
					r := item.Revisions[rIdx]
					return r.Path, r.Summary, r.Language
				},
			)
		},
	)
	if all {
		return items
	}
	filtered := make([]Artifact, len(indices))
	for i, idx := range indices {
		filtered[i] = items[idx]
	}
	return filtered
}

func resolveSiblings(item Artifact, byID map[string]Artifact) []Artifact {
	ids := threadcore.ResolveSiblingIDs(item.ID, item.SiblingIDs, func(id string) bool {
		_, ok := byID[id]
		return ok
	})
	if len(ids) == 0 {
		return nil
	}
	out := make([]Artifact, len(ids))
	for i, id := range ids {
		out[i] = byID[id]
	}
	return out
}

func truncatePreviewContent(content string) string {
	return threadcore.TruncatePreviewContent(content, threadcore.ArtifactsMaxPreviewBytes)
}

func joinMiddleDot(parts ...string) string {
	return threadcore.JoinMiddleDot(parts...)
}

func pathBaseOrTitle(path, title string) string {
	return threadcore.PathBaseOrTitle(path, title)
}

func listTrailingWidth(hasMultiVersion, hasTimestamps bool, measuredTimeWidth float32) float32 {
	timeSlot := max(float32(48), measuredTimeWidth)
	switch {
	case hasMultiVersion && hasTimestamps:
		return max(float32(88), 36+timeSlot)
	case hasTimestamps:
		return max(float32(58), timeSlot+10)
	case hasMultiVersion:
		return 36
	default:
		return 0
	}
}

type artifactsPreviewSnap struct {
	hasSelected    bool
	item           Artifact
	siblings       []Artifact
	activeRev      ArtifactRevision
	activeIdx      int
	isLatest       bool
	hasRev         bool
	activeID       string
	now            time.Time
	locale         string
	currentSession string
}

func sameArtifactRevision(a, b ArtifactRevision) bool {
	return a.ID == b.ID &&
		a.Path == b.Path &&
		a.SizeLabel == b.SizeLabel &&
		sameTimeWithLocation(a.UpdatedAt, b.UpdatedAt) &&
		a.Content == b.Content &&
		a.Language == b.Language &&
		a.Summary == b.Summary
}

func sameRevisionChoices(a, b []ArtifactRevision) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].SizeLabel != b[i].SizeLabel || !sameTimeWithLocation(a[i].UpdatedAt, b[i].UpdatedAt) {
			return false
		}
	}
	return true
}

func sameArtifactSiblings(a, b []Artifact) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Kind != b[i].Kind || a[i].Title != b[i].Title {
			return false
		}
	}
	return true
}

func sameArtifactsPreviewBody(a, b *artifactsPreviewSnap) bool {
	if a.hasSelected != b.hasSelected {
		return false
	}
	if !a.hasSelected {
		return true
	}
	return a.item.ID == b.item.ID &&
		a.activeID == b.activeID &&
		a.item.Kind == b.item.Kind &&
		a.hasRev == b.hasRev &&
		a.item.Title == b.item.Title &&
		a.item.SourceAgent == b.item.SourceAgent &&
		a.item.SourceTurnID == b.item.SourceTurnID &&
		a.item.TurnExcerpt == b.item.TurnExcerpt &&
		a.currentSession == b.currentSession &&
		sameArtifactRevision(a.activeRev, b.activeRev) &&
		sameArtifactSiblings(a.siblings, b.siblings)
}

func sameArtifactsPreviewHeader(a, b *artifactsPreviewSnap) bool {
	if a.hasSelected != b.hasSelected {
		return false
	}
	if !a.hasSelected {
		return true
	}
	return a.item.ID == b.item.ID &&
		a.activeID == b.activeID &&
		a.item.Kind == b.item.Kind &&
		a.hasRev == b.hasRev &&
		a.isLatest == b.isLatest &&
		a.activeIdx == b.activeIdx &&
		a.item.Title == b.item.Title &&
		a.activeRev.Path == b.activeRev.Path &&
		a.activeRev.ID == b.activeRev.ID &&
		a.locale == b.locale &&
		sameRevisionChoices(a.item.Revisions, b.item.Revisions)
}

func sameArtifactsPreviewSnap(a, b *artifactsPreviewSnap) bool {
	return sameArtifactsPreviewHeader(a, b) && sameArtifactsPreviewBody(a, b) && sameTimeWithLocation(a.now, b.now)
}
