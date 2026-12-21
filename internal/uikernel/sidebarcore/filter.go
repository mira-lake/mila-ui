package sidebarcore

import (
	"sort"
	"strconv"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// NormalizeQuery trims whitespace and lowercases raw. Already-trimmed lowercase
// ASCII queries return without heap allocation.
func NormalizeQuery(raw string) string {
	return kernelbase.NormalizeQuery(raw)
}

// ContainsFold reports whether s contains lowerNeedle case-insensitively,
// assuming lowerNeedle is already lowercased (for example via NormalizeQuery).
// Pure-ASCII inputs match in place with zero heap allocations.
func ContainsFold(s, lowerNeedle string) bool {
	return kernelbase.ContainsLower(s, lowerNeedle)
}

// CompareFold orders a and b using unicode.ToLower lexicographical comparison.
// Pure-ASCII and Unicode inputs compare in place with zero heap allocations.
func CompareFold(a, b string) int {
	return kernelbase.CompareLower(a, b)
}

// FilterSignature identifies the active reveal-triggering query and filter
// inputs (query, attention mode, and facet filters) that reset temporary
// disclosure overrides when changed.
type FilterSignature struct {
	Active           bool
	Query            string
	AttentionOnly    bool
	StatusRunning    bool
	StatusWaiting    bool
	StatusIdle       bool
	StatusHibernated bool
	RuntimeAgent     bool
	RuntimeCLI       bool
	UnreadMode       string
	WorkersMode      string
}

// MakeFilterSignature builds a comparable FilterSignature from a normalized
// query and preference snapshot without formatting or heap allocation.
func MakeFilterSignature(lowerQuery string, prefs Prefs) FilterSignature {
	return FilterSignature{
		Active:           true,
		Query:            lowerQuery,
		AttentionOnly:    prefs.AttentionOnly,
		StatusRunning:    prefs.IsStatusIncluded(StatusRunning),
		StatusWaiting:    prefs.IsStatusIncluded(StatusWaiting),
		StatusIdle:       prefs.IsStatusIncluded(StatusIdle),
		StatusHibernated: prefs.IsStatusIncluded(StatusHibernated),
		RuntimeAgent:     prefs.IsRuntimeIncluded(RuntimeAgent),
		RuntimeCLI:       prefs.IsRuntimeIncluded(RuntimeCLI),
		UnreadMode:       UnreadMode(prefs.UnreadFilter),
		WorkersMode:      WorkersMode(prefs.WorkersFilter),
	}
}

// FilterDecision captures the evaluated filter and sort mode for one pass.
type FilterDecision struct {
	Query         string
	FacetCount    int
	RevealMatches bool
	SessionFilter bool
	HideEmpty     bool
	Filtering     bool
	EffectiveSort string
	PassThrough   bool
	Signature     FilterSignature
}

// EvaluateFilter inspects rawQuery, prefs, and tree project visibility without
// allocating. PassThrough is true when no filter or non-slice sort is active.
func EvaluateFilter(tree Tree, rawQuery string, prefs Prefs) FilterDecision {
	query := NormalizeQuery(rawQuery)
	facetCount := prefs.ActiveFacetCount()
	revealMatches := query != "" || prefs.AttentionOnly || facetCount > 0
	sessionFilter := revealMatches || prefs.HideHibernated
	hideEmpty := prefs.HideEmptyWorktrees && prefs.ShowWorktrees()

	projectHidden := false
	if tree != nil && len(prefs.HiddenProjects) > 0 {
		pCount := tree.ProjectCount()
		for pi := range pCount {
			if !prefs.IsProjectVisible(tree.ProjectMeta(pi).ID) {
				projectHidden = true
				break
			}
		}
	}

	filtering := sessionFilter || hideEmpty || projectHidden
	effectiveSort := prefs.EffectiveSort()
	isSliceOrder := effectiveSort == SortRecent || effectiveSort == SortManual
	if prefs.AttentionOnly && isSliceOrder {
		effectiveSort = SortStatus
		isSliceOrder = false
	}

	var sig FilterSignature
	if revealMatches {
		sig = MakeFilterSignature(query, prefs)
	}
	return FilterDecision{
		Query:         query,
		FacetCount:    facetCount,
		RevealMatches: revealMatches,
		SessionFilter: sessionFilter,
		HideEmpty:     hideEmpty,
		Filtering:     filtering,
		EffectiveSort: effectiveSort,
		PassThrough:   !filtering && isSliceOrder,
		Signature:     sig,
	}
}

// SyncFilterOverrides clears temporary filter disclosure overrides whenever
// filtering deactivates or the active FilterSignature changes.
func SyncFilterOverrides(overrides map[string]*bool, lastSig *FilterSignature, dec FilterDecision) {
	if lastSig == nil {
		return
	}
	if dec.RevealMatches {
		if dec.Signature != *lastSig {
			clear(overrides)
			*lastSig = dec.Signature
		}
		return
	}
	if lastSig.Active {
		clear(overrides)
		*lastSig = FilterSignature{}
	}
}

// FilterOverridePtr returns the temporary disclosure pointer for key, creating
// an initially-open entry on demand.
func FilterOverridePtr(overrides *map[string]*bool, key string) *bool {
	if overrides == nil || key == "" {
		return nil
	}
	if *overrides == nil {
		*overrides = make(map[string]*bool)
	}
	ptr := (*overrides)[key]
	if ptr == nil {
		v := true
		ptr = &v
		(*overrides)[key] = ptr
	}
	return ptr
}

// ExpandAllOverrides sets all active temporary disclosure override flags to
// open so a host "Expand all" action works consistently while filtering.
func ExpandAllOverrides(overrides map[string]*bool) {
	for _, ptr := range overrides {
		if ptr != nil {
			*ptr = true
		}
	}
}

// attentionCount counts non-exiting sessions across tree that currently need
// user attention.
func attentionCount(tree Tree) int {
	if tree == nil {
		return 0
	}
	n := 0
	pCount := tree.ProjectCount()
	for pi := range pCount {
		directCount := tree.SessionCount(pi, -1)
		for si := range directCount {
			s := tree.SessionMeta(pi, -1, si)
			if s.Tone.NeedsAttention(s.Exiting, s.Unread) {
				n++
			}
		}
		wCount := tree.WorktreeCount(pi)
		for wi := range wCount {
			sCount := tree.SessionCount(pi, wi)
			for si := range sCount {
				s := tree.SessionMeta(pi, wi, si)
				if s.Tone.NeedsAttention(s.Exiting, s.Unread) {
					n++
				}
			}
		}
	}
	return n
}

// hasUnreadSessions reports whether any non-exiting session in tree has unread
// activity.
func hasUnreadSessions(tree Tree) bool {
	if tree == nil {
		return false
	}
	pCount := tree.ProjectCount()
	for pi := range pCount {
		directCount := tree.SessionCount(pi, -1)
		for si := range directCount {
			s := tree.SessionMeta(pi, -1, si)
			if !s.Exiting && s.Tone.HasUnread(s.Unread) {
				return true
			}
		}
		wCount := tree.WorktreeCount(pi)
		for wi := range wCount {
			sCount := tree.SessionCount(pi, wi)
			for si := range sCount {
				s := tree.SessionMeta(pi, wi, si)
				if !s.Exiting && s.Tone.HasUnread(s.Unread) {
					return true
				}
			}
		}
	}
	return false
}

func (s SessionMeta) statusFacet() string {
	switch s.Tone {
	case ToneRunning, ToneAgents:
		return StatusRunning
	case ToneWaiting, ToneInterrupting, ToneError:
		return StatusWaiting
	case ToneIdle, ToneUnread:
		return StatusIdle
	case ToneHibernated:
		return StatusHibernated
	}
	return ""
}

func (s SessionMeta) runtimeFacet() string {
	if s.Runtime == RuntimeKindCLI {
		return RuntimeCLI
	}
	return RuntimeAgent
}

func (s SessionMeta) matchesStatus(p Prefs) bool {
	if facet := s.statusFacet(); facet != "" {
		return p.IsStatusIncluded(facet)
	}
	// Uncategorized tones only pass when all four groups are enabled.
	return p.IsStatusIncluded(StatusRunning) && p.IsStatusIncluded(StatusWaiting) &&
		p.IsStatusIncluded(StatusIdle) && p.IsStatusIncluded(StatusHibernated)
}

func (s SessionMeta) matchesUnread(filter string) bool {
	unread := s.Tone.HasUnread(s.Unread)
	return (filter != UnreadOnly || unread) && (filter != ReadOnly || !unread)
}

func (s SessionMeta) matchesWorkers(filter string) bool {
	hasWorkers := s.ActiveWorkers > 0
	return (filter != WorkersWith || hasWorkers) && (filter != WorkersWithout || !hasWorkers)
}

// SessionMatches reports whether sess satisfies attention mode, lowerQuery,
// hide-hibernated, status/runtime facets, unread mode, and worker mode in prefs.
func SessionMatches(prefs Prefs, sess SessionMeta, projLabel, branch, lowerQuery string) bool {
	return (!prefs.AttentionOnly || sess.Tone.NeedsAttention(sess.Exiting, sess.Unread)) &&
		(lowerQuery == "" || ContainsFold(sess.Title, lowerQuery) || ContainsFold(branch, lowerQuery) || ContainsFold(projLabel, lowerQuery)) &&
		(!prefs.HideHibernated || sess.Tone != ToneHibernated) &&
		sess.matchesStatus(prefs) && prefs.IsRuntimeIncluded(sess.runtimeFacet()) &&
		sess.matchesUnread(prefs.UnreadFilter) && sess.matchesWorkers(prefs.WorkersFilter)
}

// IncludeSession loosens only preferences that hide the requested session.
// It reports whether the caller needs to publish updated preferences.
func (p *Prefs) IncludeSession(projectID string, sess SessionMeta) bool {
	changed := p.SectionCollapsed
	p.SectionCollapsed = false
	if !p.IsProjectVisible(projectID) {
		p.SetProjectVisible(projectID, true)
		changed = true
	}
	if p.AttentionOnly && !sess.Tone.NeedsAttention(sess.Exiting, sess.Unread) {
		p.AttentionOnly = false
		changed = true
	}
	if p.HideHibernated && sess.Tone == ToneHibernated {
		p.HideHibernated = false
		changed = true
	}
	if !sess.matchesStatus(*p) {
		if facet := sess.statusFacet(); facet == "" {
			p.ExcludedStatuses = nil
		} else {
			p.SetStatusIncluded(facet, true)
		}
		changed = true
	}
	if facet := sess.runtimeFacet(); !p.IsRuntimeIncluded(facet) {
		p.SetRuntimeIncluded(facet, true)
		changed = true
	}
	if !sess.matchesUnread(p.UnreadFilter) {
		p.UnreadFilter = ""
		changed = true
	}
	if !sess.matchesWorkers(p.WorkersFilter) {
		p.WorkersFilter = ""
		changed = true
	}
	return changed
}

// ExpandParents opens the matching temporary search disclosures, if present.
func ExpandParents(overrides map[string]*bool, projectID, worktreeID string) {
	if p := overrides[projectOverrideKey(projectID)]; p != nil {
		*p = true
	}
	if worktreeID != "" {
		if p := overrides[worktreeOverrideKey(projectID, worktreeID)]; p != nil {
			*p = true
		}
	}
}

// CompareSessions compares two sessions under sort mode (SortName or
// SortStatus). Unrecognized or slice-order modes return 0.
func CompareSessions(a, b SessionMeta, mode string) int {
	switch mode {
	case SortName:
		return CompareFold(a.Title, b.Title)
	case SortStatus:
		ra := a.Tone.Rank(a.Unread)
		rb := b.Tone.Rank(b.Unread)
		if ra < rb {
			return -1
		}
		if ra > rb {
			return 1
		}
		return CompareFold(a.Title, b.Title)
	default:
		return 0
	}
}

// WorktreeBranchMatches reports whether a plain text search matches branch
// directly when no attention, facet, or hide-hibernated restriction narrows
// individual sessions.
func WorktreeBranchMatches(branch string, dec FilterDecision, prefs Prefs) bool {
	return dec.Query != "" && !prefs.AttentionOnly && dec.FacetCount == 0 && !prefs.HideHibernated &&
		ContainsFold(branch, dec.Query)
}

// FilteredWorktree describes one surviving worktree in a filtered projection.
type FilteredWorktree struct {
	Index          int
	SessionIndices []int
	OpenOverride   *bool
}

// FilteredProject describes one surviving project in a filtered projection.
type FilteredProject struct {
	Index          int
	Worktrees      []FilteredWorktree
	SessionIndices []int
	OpenOverride   *bool
}

func projectOverrideKey(id string) string {
	return "p:" + id
}

func worktreeOverrideKey(projID, wtID string) string {
	return "w:" + strconv.Itoa(len(projID)) + ":" + projID + ":" + wtID
}

func freshOpenOverride() *bool {
	v := true
	return &v
}

func countProjectIDs(tree Tree, pCount int) map[string]int {
	counts := make(map[string]int, pCount)
	for pi := range pCount {
		if id := tree.ProjectMeta(pi).ID; id != "" {
			counts[id]++
		}
	}
	return counts
}

func countWorktreeIDs(tree Tree, pi, wCount int) map[string]int {
	counts := make(map[string]int, wCount)
	for wi := range wCount {
		if id := tree.WorktreeMeta(pi, wi).ID; id != "" {
			counts[id]++
		}
	}
	return counts
}

// pruneStaleOverrides removes disclosure overrides whose project or worktree
// identity is no longer uniquely present in the source tree while retaining
// manual folds for groups that still exist in tree.
func pruneStaleOverrides(tree Tree, pCount int, projCounts map[string]int, overrides map[string]*bool) {
	if len(overrides) == 0 {
		return
	}
	live := make(map[string]struct{}, len(overrides))
	for pi := range pCount {
		proj := tree.ProjectMeta(pi)
		if proj.ID == "" || projCounts[proj.ID] != 1 {
			continue
		}
		live[projectOverrideKey(proj.ID)] = struct{}{}
		if proj.WorktreeCount > 0 {
			wtCounts := countWorktreeIDs(tree, pi, proj.WorktreeCount)
			for wi := range proj.WorktreeCount {
				wtID := tree.WorktreeMeta(pi, wi).ID
				if wtID != "" && wtCounts[wtID] == 1 {
					live[worktreeOverrideKey(proj.ID, wtID)] = struct{}{}
				}
			}
		}
	}
	for k := range overrides {
		if _, ok := live[k]; !ok {
			delete(overrides, k)
		}
	}
}

func sortSessionIndices(tree Tree, pi, wi int, indices []int, mode string) {
	if mode == "" || mode == SortRecent || mode == SortManual || len(indices) <= 1 {
		return
	}
	sort.SliceStable(indices, func(i, j int) bool {
		return CompareSessions(tree.SessionMeta(pi, wi, indices[i]), tree.SessionMeta(pi, wi, indices[j]), mode) < 0
	})
}

// FilterTree projects tree through active search, attention mode, facet
// filters, visibility rules, and sort order from prefs. When decision.PassThrough
// is true, it returns (nil, decision) with zero allocations so callers can reuse
// their original slice directly.
func FilterTree(
	tree Tree,
	rawQuery string,
	prefs Prefs,
	overrides *map[string]*bool,
	lastSig *FilterSignature,
) ([]FilteredProject, FilterDecision) {
	dec := EvaluateFilter(tree, rawQuery, prefs)
	if overrides != nil {
		SyncFilterOverrides(*overrides, lastSig, dec)
	} else {
		SyncFilterOverrides(nil, lastSig, dec)
	}
	if dec.PassThrough || tree == nil {
		return nil, dec
	}

	pCount := tree.ProjectCount()
	var projCounts map[string]int
	if dec.RevealMatches {
		projCounts = countProjectIDs(tree, pCount)
		if overrides != nil && len(*overrides) > 0 {
			pruneStaleOverrides(tree, pCount, projCounts, *overrides)
		}
	}
	out := make([]FilteredProject, 0, pCount)
	for pi := range pCount {
		proj := tree.ProjectMeta(pi)
		if !prefs.IsProjectVisible(proj.ID) {
			continue
		}
		projUnique := dec.RevealMatches && proj.ID != "" && projCounts[proj.ID] == 1
		if proj.WorktreeCount > 0 {
			var wtCounts map[string]int
			if projUnique {
				wtCounts = countWorktreeIDs(tree, pi, proj.WorktreeCount)
			}
			var fWorktrees []FilteredWorktree
			for wi := range proj.WorktreeCount {
				wt := tree.WorktreeMeta(pi, wi)
				if dec.HideEmpty && wt.SessionCount == 0 {
					continue
				}
				wtBranchMatch := WorktreeBranchMatches(wt.Branch, dec, prefs)
				var matched []int
				for si := range wt.SessionCount {
					if !dec.SessionFilter || wtBranchMatch || SessionMatches(prefs, tree.SessionMeta(pi, wi, si), proj.Label, wt.Branch, dec.Query) {
						matched = append(matched, si)
					}
				}
				if dec.HideEmpty && len(matched) == 0 {
					continue
				}
				if !dec.RevealMatches || wtBranchMatch || len(matched) > 0 {
					sortSessionIndices(tree, pi, wi, matched, dec.EffectiveSort)
					fw := FilteredWorktree{
						Index:          wi,
						SessionIndices: matched,
					}
					if dec.RevealMatches && len(matched) > 0 {
						if projUnique && wt.ID != "" && wtCounts[wt.ID] == 1 {
							fw.OpenOverride = FilterOverridePtr(overrides, worktreeOverrideKey(proj.ID, wt.ID))
						} else {
							fw.OpenOverride = freshOpenOverride()
						}
					}
					fWorktrees = append(fWorktrees, fw)
				}
			}
			if !dec.Filtering || len(fWorktrees) > 0 {
				fp := FilteredProject{
					Index:     pi,
					Worktrees: fWorktrees,
				}
				if dec.RevealMatches {
					if projUnique {
						fp.OpenOverride = FilterOverridePtr(overrides, projectOverrideKey(proj.ID))
					} else {
						fp.OpenOverride = freshOpenOverride()
					}
				}
				out = append(out, fp)
			}
			continue
		}

		var matched []int
		for si := range proj.SessionCount {
			if !dec.SessionFilter || SessionMatches(prefs, tree.SessionMeta(pi, -1, si), proj.Label, "", dec.Query) {
				matched = append(matched, si)
			}
		}
		if !dec.SessionFilter || len(matched) > 0 {
			sortSessionIndices(tree, pi, -1, matched, dec.EffectiveSort)
			fp := FilteredProject{
				Index:          pi,
				SessionIndices: matched,
			}
			if dec.RevealMatches {
				if projUnique {
					fp.OpenOverride = FilterOverridePtr(overrides, projectOverrideKey(proj.ID))
				} else {
					fp.OpenOverride = freshOpenOverride()
				}
			}
			out = append(out, fp)
		}
	}
	return out, dec
}
