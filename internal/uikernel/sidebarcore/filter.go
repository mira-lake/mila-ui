package sidebarcore

import (
	"cmp"

	"sort"
	"strconv"
	"strings"
)

func asciiLower(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// NormalizeQuery trims whitespace and lowercases raw. Already-trimmed lowercase
// ASCII queries return without heap allocation.
func NormalizeQuery(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	for i := range len(trimmed) {
		b := trimmed[i]
		if b >= 0x80 || (b >= 'A' && b <= 'Z') {
			return strings.ToLower(trimmed)
		}
	}
	return trimmed
}

// ContainsFold reports whether s contains lowerNeedle case-insensitively,
// assuming lowerNeedle is already lowercased (for example via NormalizeQuery).
// Pure-ASCII inputs match in place with zero heap allocations.
func ContainsFold(s, lowerNeedle string) bool {
	if lowerNeedle == "" {
		return true
	}
	if !isASCII(s) || !isASCII(lowerNeedle) {
		return strings.Contains(strings.ToLower(s), lowerNeedle)
	}
	nLen := len(lowerNeedle)
	if nLen > len(s) {
		return false
	}
	first := lowerNeedle[0]
	limit := len(s) - nLen
	for i := 0; i <= limit; i++ {
		if asciiLower(s[i]) != first {
			continue
		}
		match := true
		for j := 1; j < nLen; j++ {
			if asciiLower(s[i+j]) != lowerNeedle[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// CompareFold orders a and b using case-folded lexicographical comparison.
// Pure-ASCII inputs compare in place with zero heap allocations.
func CompareFold(a, b string) int {
	if !isASCII(a) || !isASCII(b) {
		return cmp.Compare(strings.ToLower(a), strings.ToLower(b))
	}
	n := min(len(a), len(b))
	for i := range n {
		ca := asciiLower(a[i])
		cb := asciiLower(b[i])
		if ca != cb {
			return cmp.Compare(ca, cb)
		}
	}
	return cmp.Compare(len(a), len(b))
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
func EvaluateFilter[T Tree](tree T, rawQuery string, prefs Prefs) FilterDecision {
	query := NormalizeQuery(rawQuery)
	facetCount := prefs.ActiveFacetCount()
	revealMatches := query != "" || prefs.AttentionOnly || facetCount > 0
	sessionFilter := revealMatches || prefs.HideHibernated
	hideEmpty := prefs.HideEmptyWorktrees && prefs.ShowWorktrees()

	projectHidden := false
	if len(prefs.HiddenProjects) > 0 {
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

// AttentionCount counts non-exiting sessions across tree that currently need
// user attention.
func AttentionCount[T Tree](tree T) int {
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

// HasUnreadSessions reports whether any non-exiting session in tree has unread
// activity.
func HasUnreadSessions[T Tree](tree T) bool {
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

// SessionMatches reports whether sess satisfies attention mode, lowerQuery,
// hide-hibernated, status/runtime facets, unread mode, and worker mode in prefs.
func SessionMatches(prefs Prefs, sess SessionMeta, projLabel, branch, lowerQuery string) bool {
	if prefs.AttentionOnly && !sess.Tone.NeedsAttention(sess.Exiting, sess.Unread) {
		return false
	}
	if lowerQuery != "" {
		hit := ContainsFold(sess.Title, lowerQuery) ||
			ContainsFold(branch, lowerQuery) ||
			ContainsFold(projLabel, lowerQuery)
		if !hit {
			return false
		}
	}
	if prefs.HideHibernated && sess.Tone == ToneHibernated {
		return false
	}
	switch sess.Tone {
	case ToneRunning, ToneAgents:
		if !prefs.IsStatusIncluded(StatusRunning) {
			return false
		}
	case ToneWaiting, ToneInterrupting, ToneError:
		if !prefs.IsStatusIncluded(StatusWaiting) {
			return false
		}
	case ToneIdle, ToneUnread:
		if !prefs.IsStatusIncluded(StatusIdle) {
			return false
		}
	case ToneHibernated:
		if !prefs.IsStatusIncluded(StatusHibernated) {
			return false
		}
	default:
		// Uncategorized tones (such as ToneOffline, ToneUnknown, or zero value)
		// pass only while all four status groups remain enabled.
		if !(prefs.IsStatusIncluded(StatusRunning) &&
			prefs.IsStatusIncluded(StatusWaiting) &&
			prefs.IsStatusIncluded(StatusIdle) &&
			prefs.IsStatusIncluded(StatusHibernated)) {
			return false
		}
	}
	if sess.Runtime == RuntimeKindCLI {
		if !prefs.IsRuntimeIncluded(RuntimeCLI) {
			return false
		}
	} else if !prefs.IsRuntimeIncluded(RuntimeAgent) {
		return false
	}
	unread := sess.Tone.HasUnread(sess.Unread)
	switch prefs.UnreadFilter {
	case UnreadOnly:
		if !unread {
			return false
		}
	case ReadOnly:
		if unread {
			return false
		}
	}
	hasWorkers := sess.ActiveWorkers > 0
	switch prefs.WorkersFilter {
	case WorkersWith:
		if !hasWorkers {
			return false
		}
	case WorkersWithout:
		if hasWorkers {
			return false
		}
	}
	return true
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
		if ra != rb {
			return cmp.Compare(ra, rb)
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

func countProjectIDs[T Tree](tree T, pCount int) map[string]int {
	counts := make(map[string]int, pCount)
	for pi := range pCount {
		if id := tree.ProjectMeta(pi).ID; id != "" {
			counts[id]++
		}
	}
	return counts
}

func countWorktreeIDs[T Tree](tree T, pi, wCount int) map[string]int {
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
func pruneStaleOverrides[T Tree](tree T, pCount int, projCounts map[string]int, overrides map[string]*bool) {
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

func sortSessionIndices[T Tree](tree T, pi, wi int, indices []int, mode string) {
	if mode == "" || mode == SortRecent || mode == SortManual || len(indices) <= 1 {
		return
	}
	sort.SliceStable(indices, func(_i, _j int) bool {
		return func(a, b int) int {
			return CompareSessions(tree.SessionMeta(pi, wi, a), tree.SessionMeta(pi, wi, b), mode)
		}(indices[_i], indices[_j]) < 0
	},
	)
}

// FilterTree projects tree through active search, attention mode, facet
// filters, visibility rules, and sort order from prefs. When decision.PassThrough
// is true, it returns (nil, decision) with zero allocations so callers can reuse
// their original slice directly.
func FilterTree[T Tree](
	tree T,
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
	if dec.PassThrough {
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
