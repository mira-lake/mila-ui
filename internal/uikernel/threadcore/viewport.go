package threadcore

import (
	"math"
	"path"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// IsFinitePositive reports whether v is finite and strictly greater than zero.
func IsFinitePositive(v float32) bool {
	return kernelbase.PosFinite32(v)
}

// SaturatingAddUint64 returns a + b, clamping at math.MaxUint64 on overflow.
func SaturatingAddUint64(a, b uint64) uint64 {
	sum, _ := kernelbase.SaturatingAddUint64(a, b)
	return sum
}

// UintDigits returns the base-10 digit count of v (1 for zero).
func UintDigits(v uint64) int {
	n := 1
	for v >= 10 {
		v /= 10
		n++
	}
	return n
}

// ResolvePanelHeight returns boundsH when finite and positive, falling back to
// fallbackH when finite and positive, or 0 otherwise.
func ResolvePanelHeight(boundsH, fallbackH float32) float32 {
	if IsFinitePositive(boundsH) {
		return boundsH
	}
	if IsFinitePositive(fallbackH) {
		return fallbackH
	}
	return 0
}

// ResolvePanelWidth selects the first finite positive width among explicitW,
// boundsW, lastW, and fallbackW, returning 0 when none are finite and positive.
func ResolvePanelWidth(explicitW, boundsW, lastW, fallbackW float32) float32 {
	if IsFinitePositive(explicitW) {
		return explicitW
	}
	if IsFinitePositive(boundsW) {
		return boundsW
	}
	if IsFinitePositive(lastW) {
		return lastW
	}
	if IsFinitePositive(fallbackW) {
		return fallbackW
	}
	return 0
}

// ClampPaneWidth computes a docked side-pane width and its dynamic [minW, maxW]
// drag bounds from pref, defaultW, static minBound/maxBound, panelWidth, and
// minSiblingWidth. Non-finite or non-positive preferences fall back to defaultW,
// and panelWidth uses the static maximum for +Inf and minimum for NaN or -Inf.
func ClampPaneWidth(pref, defaultW, minBound, maxBound, panelWidth, minSiblingWidth float32) (shown, minW, maxW float32) {
	minBound = kernelbase.ClampNonNeg32(minBound)
	if !kernelbase.IsFinite32(maxBound) || maxBound < minBound {
		maxBound = minBound
	}
	minSiblingWidth = kernelbase.ClampNonNeg32(minSiblingWidth)
	minW = minBound
	switch {
	case math.IsInf(float64(panelWidth), 1):
		maxW = maxBound
	case !kernelbase.IsFinite32(panelWidth):
		maxW = minW
	default:
		maxW = min(maxBound, panelWidth-minSiblingWidth)
		if maxW < minW {
			maxW = minW
		}
	}
	if !IsFinitePositive(pref) {
		pref = defaultW
	}
	if !kernelbase.IsFinite32(pref) {
		pref = minW
	}
	shown = min(maxW, max(minW, pref))
	return shown, minW, maxW
}

// ViewportFitSection describes one auto-managed section participating in a
// synchronized three-tier viewport budget pass.
type ViewportFitSection struct {
	Open    *bool
	Total   int
	Limit   *int
	MinKeep int
	Cost    func(quota int) float32
}

// ViewportFitConfig controls the budget and overflow strategy for
// FitViewportSections.
type ViewportFitConfig struct {
	Remaining      float32
	MinQuota       int
	MaxQuota       int
	FoldOnOverflow bool
}

// FitViewportSections applies a three-tier vertical budget policy to sections:
// Tier 0 uses each section's default presentation (Cost(0)) if it fits.
// Tier 1 picks the largest positive common quota in [MinQuota, MaxQuota].
// Tier 2 either folds all sections in sync (when FoldOnOverflow is true) or
// keeps each section's MinKeep floor even if it exceeds the budget. A nil Cost
// costs zero. NaN Remaining leaves the output pointers untouched.
func FitViewportSections(sections []ViewportFitSection, cfg ViewportFitConfig) {
	if len(sections) == 0 || math.IsNaN(float64(cfg.Remaining)) {
		return
	}
	setLimit := func(sec ViewportFitSection, v int) {
		if sec.Limit != nil {
			*sec.Limit = v
		}
	}
	costOf := func(sec ViewportFitSection, quota int) (float32, bool) {
		if sec.Cost == nil {
			return 0, true
		}
		c := sec.Cost(quota)
		if !kernelbase.IsFinite32(c) {
			return 0, false
		}
		return c, true
	}

	var fullTotal float32
	fullValid := true
	for _, sec := range sections {
		c, ok := costOf(sec, 0)
		if !ok {
			fullValid = false
			break
		}
		fullTotal += c
	}
	if fullValid && kernelbase.IsFinite32(fullTotal) && cfg.Remaining >= fullTotal {
		for _, sec := range sections {
			if sec.Open != nil {
				*sec.Open = true
			}
			setLimit(sec, 0)
		}
		return
	}

	for k := cfg.MaxQuota; k >= max(1, cfg.MinQuota); k-- {
		var sum float32
		valid := true
		for _, sec := range sections {
			c, ok := costOf(sec, k)
			if !ok {
				valid = false
				break
			}
			sum += c
		}
		if valid && kernelbase.IsFinite32(sum) && sum <= cfg.Remaining {
			for _, sec := range sections {
				if sec.Open != nil {
					*sec.Open = true
				}
				if k < sec.Total {
					setLimit(sec, k)
				} else {
					setLimit(sec, 0)
				}
			}
			return
		}
	}

	if cfg.FoldOnOverflow {
		for _, sec := range sections {
			if sec.Open != nil {
				*sec.Open = false
			}
			setLimit(sec, 0)
		}
		return
	}

	for _, sec := range sections {
		if sec.Open != nil {
			*sec.Open = true
		}
		if sec.MinKeep > 0 && sec.Total > sec.MinKeep {
			setLimit(sec, sec.MinKeep)
		} else {
			setLimit(sec, 0)
		}
	}
}

// GitViewportFitInput carries the pure geometric and structural inputs used to
// compute the viewport-fitted commit row limit for GitPanel.
type GitViewportFitInput struct {
	TotalCommits  int
	ViewportY     float32
	ViewportH     float32
	ListY         float32
	ListH         float32
	ScrollY       float32
	FallbackH     float32
	BottomPadH    float32
	SectionPadTop float32
	HasWarning    bool
	ShowChanges   bool
	ShowActions   bool
	ShowCommitBox bool
}

// ComputeGitAutoCommitLimit returns the viewport-fitted commit row limit (0
// means no automatic truncation, including when height is unavailable).
// Non-finite inputs are guarded and execution allocates no heap memory.
func ComputeGitAutoCommitLimit(in GitViewportFitInput) int {
	if in.TotalCommits <= 0 {
		return 0
	}
	const (
		rowH     float32 = 28
		moreRowH float32 = 28
	)
	bottomPadH := kernelbase.FiniteOrZero32(in.BottomPadH)
	sectionPadTop := kernelbase.FiniteOrZero32(in.SectionPadTop)

	var remaining float32
	if IsFinitePositive(in.ViewportH) && IsFinitePositive(in.ListH) && kernelbase.IsFinite32(in.ViewportY) && kernelbase.IsFinite32(in.ListY) {
		scrollY := kernelbase.FiniteOrZero32(in.ScrollY)
		offset := float64(in.ListY) - float64(in.ViewportY) + float64(scrollY)
		remaining = float32(float64(in.ViewportH) - offset - float64(bottomPadH))
	} else {
		availH := ResolvePanelHeight(in.ViewportH, in.FallbackH)
		if availH <= 0 {
			return 0
		}
		used := float32(62) + bottomPadH + sectionPadTop + 24
		if in.HasWarning {
			used += 38
		}
		if in.ShowChanges {
			used += 42
		}
		if in.ShowActions {
			if in.ShowCommitBox {
				used += 156
			} else {
				used += 56
			}
		}
		remaining = availH - used
	}
	if !kernelbase.IsFinite32(remaining) {
		return 0
	}

	maxK := in.TotalCommits - 1
	if remaining > moreRowH {
		if bound := int((remaining-moreRowH)/rowH) + 1; bound < maxK {
			maxK = bound
		}
	} else {
		maxK = 1
	}

	limit := 0
	total := in.TotalCommits
	costFn := func(quota int) float32 {
		if quota > 0 && quota < total {
			return float32(quota)*rowH + moreRowH
		}
		return float32(total) * rowH
	}
	var sections [1]ViewportFitSection
	sections[0] = ViewportFitSection{
		Total:   total,
		Limit:   &limit,
		MinKeep: 2,
		Cost:    costFn,
	}
	FitViewportSections(sections[:], ViewportFitConfig{
		Remaining:      remaining,
		MinQuota:       2,
		MaxQuota:       maxK,
		FoldOnOverflow: false,
	})
	return limit
}

// CollabViewportFitInput carries the pure metrics used to balance visible row
// quotas across Context, Child Sessions, and Subagents in CollaborationPanel.
type CollabViewportFitInput struct {
	AvailH          float32
	HeaderH         float32
	RowStepH        float32
	SectionHeaderH  float32
	SectionGapH     float32
	ScrollPadH      float32
	SearchOpen      bool
	ShowCompleted   bool
	ContextCount    int
	ChildRowCount   int
	SubagentCount   int
	CompletedHeight float32
	SearchBarHeight float32
	MoreRowHeight   float32
}

// CollabAutoLimits holds the active FitViewport per-section visible row quotas
// (0 means no automatic truncation for that section).
type CollabAutoLimits struct {
	Context  int
	Child    int
	Subagent int
}

// ComputeCollabAutoLimits computes balanced per-section row quotas so every
// non-empty collaboration section retains its minimum even on overflow. It allocates
// zero heap memory.
func ComputeCollabAutoLimits(in CollabViewportFitInput) CollabAutoLimits {
	var out CollabAutoLimits
	if !IsFinitePositive(in.AvailH) || !IsFinitePositive(in.RowStepH) {
		return out
	}

	used := in.HeaderH + in.ScrollPadH
	if in.SearchOpen {
		used += in.SearchBarHeight
	}
	if in.ShowCompleted {
		used += in.CompletedHeight + in.SectionGapH
	}

	costFor := func(total, quota int) float32 {
		shown := total
		truncated := false
		if quota > 0 && quota < total {
			shown = quota
			truncated = true
		}
		cost := float32(shown) * in.RowStepH
		if truncated {
			cost += in.MoreRowHeight
		}
		return cost
	}

	var sectionsBuf [3]ViewportFitSection
	n := 0
	if in.ContextCount > 0 {
		total := in.ContextCount
		sectionsBuf[n] = ViewportFitSection{
			Total:   total,
			Limit:   &out.Context,
			MinKeep: 2,
			Cost:    func(quota int) float32 { return costFor(total, quota) },
		}
		n++
	}
	if in.ChildRowCount > 0 {
		total := in.ChildRowCount
		sectionsBuf[n] = ViewportFitSection{
			Total:   total,
			Limit:   &out.Child,
			MinKeep: 1,
			Cost:    func(quota int) float32 { return costFor(total, quota) },
		}
		n++
	}
	if in.SubagentCount > 0 {
		total := in.SubagentCount
		sectionsBuf[n] = ViewportFitSection{
			Total:   total,
			Limit:   &out.Subagent,
			MinKeep: 1,
			Cost:    func(quota int) float32 { return costFor(total, quota) },
		}
		n++
	}
	if n == 0 {
		return out
	}

	sections := sectionsBuf[:n]
	used += float32(n) * in.SectionHeaderH
	if n > 1 {
		used += float32(n-1) * in.SectionGapH
	}
	remaining := in.AvailH - used
	if !kernelbase.IsFinite32(remaining) {
		return out
	}

	maxTotal := 0
	for _, sec := range sections {
		if sec.Total > maxTotal {
			maxTotal = sec.Total
		}
	}
	// Between section totals, the set of truncated lists is fixed and
	// cost increases monotonically even when the more row is taller.
	maxK := maxTotal - 1
	for maxK > 32 {
		lo := 2
		for _, sec := range sections {
			if sec.Total <= maxK {
				lo = max(lo, sec.Total)
			}
		}
		start, hi := lo, maxK
		for lo <= hi {
			mid := lo + (hi-lo)/2
			var cost float32
			for _, sec := range sections {
				cost += sec.Cost(mid)
			}
			if kernelbase.IsFinite32(cost) && cost <= remaining {
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
		maxK = hi
		if hi >= start {
			break
		}
	}

	FitViewportSections(sections, ViewportFitConfig{
		Remaining:      remaining,
		MinQuota:       2,
		MaxQuota:       maxK,
		FoldOnOverflow: false,
	})
	return out
}

// OverviewMetadataCounts holds the presence flags used to count visible
// metadata rows in Overview.
type OverviewMetadataCounts struct {
	HasParentOptions bool
	ParentID         string
	HasProject       bool
	HasEnvironment   bool
	HasMachine       bool
	HasDirectory     bool
	HasBranch        bool
	HasBaseOptions   bool
	Ahead            int
	Behind           int
	HasPullRequest   bool
}

// OverviewMetadataRowCount returns the number of visible metadata description
// rows produced by Overview for the supplied snapshot flags.
func OverviewMetadataRowCount(m OverviewMetadataCounts) int {
	rows := 0
	if m.HasParentOptions {
		rows++
		if m.ParentID != "" && m.ParentID != "none" {
			rows++
		}
	}
	if m.HasProject {
		rows++
	}
	if m.HasEnvironment {
		rows++
	}
	if m.HasMachine {
		rows++
	}
	if m.HasDirectory {
		rows++
	}
	if m.HasBranch {
		rows++
	}
	if m.HasBaseOptions {
		rows++
	}
	if m.HasBranch || m.HasBaseOptions || m.Ahead > 0 || m.Behind > 0 {
		rows++
	}
	if m.HasPullRequest {
		rows++
	}
	return rows
}

// OverviewVisibleTreeRows counts the total number of directory and unique file
// rows that would render for the supplied Git paths.
func OverviewVisibleTreeRows(count int, pathAt func(int) string) int {
	if count <= 0 || pathAt == nil {
		return 0
	}
	dirs := make(map[string]struct{}, count)
	seen := make(map[string]bool, count)
	fileCount := 0
	for i := range count {
		p := pathAt(i)
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		fileCount++
		dir, _ := GitPathParts(p)
		for cur := dir; cur != "" && cur != "." && cur != "/"; cur = path.Dir(cur) {
			if _, seen := dirs[cur]; seen {
				break
			}
			dirs[cur] = struct{}{}
		}
	}
	return len(dirs) + fileCount
}

// OverviewViewportFitInput carries the pure vertical metrics and user-override
// state for Overview's synchronized FitViewport pass across Commits, Files
// changed, and Artifacts.
type OverviewViewportFitInput struct {
	AvailH              float32
	MetaRows            int
	AutomationsCount    int
	AutomationsOpen     bool
	AutomationsExpanded bool
	CollabOpen          bool
	CollabVisibleRows   int
	CollabSearchOpen    bool
	ForksCount          int
	ForksOpen           bool
	ForksExpanded       bool
	UncommittedCount    int
	UncommittedOpen     bool
	UncommittedTreeRows int

	CommitsCount      int
	CommitsOpen       *bool
	CommitsManual     bool
	CommitsExpanded   bool
	CommitsLimit      int
	FilesCount        int
	FilesOpen         *bool
	FilesManual       bool
	FilesTreeRowsFor  func(shown int) int
	IncludeArtifacts  bool
	ArtifactsCount    int
	ArtifactsOpen     *bool
	ArtifactsManual   bool
	ArtifactsExpanded bool
	ArtifactsLimit    int
	ArtifactSearch    bool
}

// OverviewAutoLimits holds the computed viewport-fit preview caps for Overview.
type OverviewAutoLimits struct {
	Commits   int
	Files     int
	Artifacts int
}

// ComputeOverviewViewportFit updates the auto-managed open pointers and returns
// synchronized viewport-fit limits for Overview's secondary sections.
func ComputeOverviewViewportFit(in OverviewViewportFitInput) OverviewAutoLimits {
	var out OverviewAutoLimits
	if !IsFinitePositive(in.AvailH) {
		return out
	}

	const (
		scrollPadH   float32 = 20
		metaRowH     float32 = 28
		metaBasePadH float32 = 20
		sectionHeadH float32 = 42
		sectionPadH  float32 = 10
		gitHeadingH  float32 = 26
		listRowH     float32 = 28
		treeRowH     float32 = 26
		moreRowH     float32 = 28
	)

	used := scrollPadH
	if in.MetaRows > 0 {
		used += float32(in.MetaRows)*metaRowH + metaBasePadH
	}
	if in.AutomationsCount > 0 {
		used += sectionHeadH
		if in.AutomationsOpen {
			shown := in.AutomationsCount
			if shown > 6 && !in.AutomationsExpanded {
				shown = 5
				used += moreRowH
			}
			used += float32(shown)*listRowH + sectionPadH
		}
	}

	used += sectionHeadH
	if in.CollabOpen {
		used += float32(in.CollabVisibleRows)*listRowH + sectionPadH
		if in.CollabSearchOpen {
			used += 36
		}
	}

	used += gitHeadingH

	if in.ForksCount > 0 {
		used += sectionHeadH
		if in.ForksOpen {
			shown := in.ForksCount
			if shown > 6 && !in.ForksExpanded {
				shown = 5
				used += moreRowH
			}
			used += float32(shown)*listRowH + sectionPadH
		}
	}

	if in.UncommittedCount > 0 {
		used += sectionHeadH
		if in.UncommittedOpen {
			used += float32(in.UncommittedTreeRows)*treeRowH + sectionPadH
		}
	}

	if in.IncludeArtifacts {
		used += 3 * sectionHeadH
	} else {
		used += 2 * sectionHeadH
	}

	remaining := in.AvailH - used
	if !kernelbase.IsFinite32(remaining) {
		return out
	}

	commitsCost := func(quota int) float32 {
		total := in.CommitsCount
		shown := total
		if quota > 0 && quota < total {
			shown = quota
		} else if quota == 0 && total > 6 && !in.CommitsExpanded {
			shown = 5
		}
		cost := float32(shown)*listRowH + sectionPadH
		if shown < total {
			cost += moreRowH
		}
		return cost
	}
	filesCost := func(quota int) float32 {
		total := in.FilesCount
		shown := total
		if quota > 0 && quota < total {
			shown = quota
		}
		treeRows := shown
		if in.FilesTreeRowsFor != nil {
			treeRows = in.FilesTreeRowsFor(shown)
		}
		cost := float32(treeRows)*treeRowH + sectionPadH
		if shown < total {
			cost += moreRowH
		}
		return cost
	}
	artifactsCost := func(quota int) float32 {
		total := in.ArtifactsCount
		shown := total
		if quota > 0 && quota < total {
			shown = quota
		}
		cost := float32(shown)*listRowH + sectionPadH
		if shown < total {
			cost += moreRowH
		}
		if in.ArtifactSearch {
			cost += 36
		}
		return cost
	}

	var autoBuf [3]ViewportFitSection
	n := 0

	if in.CommitsManual {
		if in.CommitsOpen != nil && *in.CommitsOpen {
			limit := 0
			if !in.CommitsExpanded && in.CommitsLimit > 0 && in.CommitsLimit < in.CommitsCount {
				limit = in.CommitsLimit
			}
			remaining -= commitsCost(limit)
		}
	} else {
		autoBuf[n] = ViewportFitSection{
			Open:  in.CommitsOpen,
			Total: in.CommitsCount,
			Limit: &out.Commits,
			Cost:  commitsCost,
		}
		n++
	}

	if in.FilesManual {
		if in.FilesOpen != nil && *in.FilesOpen {
			remaining -= filesCost(0)
		}
	} else {
		autoBuf[n] = ViewportFitSection{
			Open:  in.FilesOpen,
			Total: in.FilesCount,
			Limit: &out.Files,
			Cost:  filesCost,
		}
		n++
	}

	if in.IncludeArtifacts {
		if in.ArtifactsManual {
			if in.ArtifactsOpen != nil && *in.ArtifactsOpen {
				limit := 0
				if !in.ArtifactsExpanded && !in.ArtifactSearch && in.ArtifactsLimit > 0 && in.ArtifactsLimit < in.ArtifactsCount {
					limit = in.ArtifactsLimit
				}
				remaining -= artifactsCost(limit)
			}
		} else {
			autoBuf[n] = ViewportFitSection{
				Open:  in.ArtifactsOpen,
				Total: in.ArtifactsCount,
				Limit: &out.Artifacts,
				Cost:  artifactsCost,
			}
			n++
		}
	}

	FitViewportSections(autoBuf[:n], ViewportFitConfig{
		Remaining:      remaining,
		MinQuota:       2,
		MaxQuota:       5,
		FoldOnOverflow: true,
	})
	return out
}
