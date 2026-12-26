package threadcore

import (
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// GitSyncState describes the host-reported synchronization state between the
// active branch and its comparison base.
type GitSyncState uint8

// Canonical Git synchronization states.
const (
	gitSyncEven GitSyncState = iota
	GitSyncAheadBehind
	GitSyncClean
	GitSyncWarning
	GitSyncConflict
)

// GitSyncSummaryKind identifies which localized phrasing template should render
// for a Git synchronization snapshot.
type GitSyncSummaryKind uint8

// Canonical Git synchronization summary template kinds.
const (
	GitSyncSummaryClean GitSyncSummaryKind = iota
	GitSyncSummaryEven
	GitSyncSummaryAheadBehind
)

// GitSyncSummary holds the resolved summary kind, comparison reference, and
// non-negative ahead/behind counts.
type GitSyncSummary struct {
	Kind   GitSyncSummaryKind
	Base   string
	Ahead  int
	Behind int
}

// GitShortSHALength is the default abbreviated commit SHA rune count.
const GitShortSHALength = 7

// GitCommitPreviewThreshold is the default commit count above which GitPanel
// truncates to GitCommitPreviewLimit when FitViewport is disabled.
const (
	GitCommitPreviewThreshold = 6
	GitCommitPreviewLimit     = 5
)

// ResolveGitSyncSummary resolves the summary wording category and normalized
// reference for a Git status snapshot with zero heap allocations.
func ResolveGitSyncSummary(state GitSyncState, branch, baseBranch string, ahead, behind int) GitSyncSummary {
	base := strings.TrimSpace(baseBranch)
	ahead = max(0, ahead)
	behind = max(0, behind)

	switch state {
	case GitSyncClean:
		return GitSyncSummary{Kind: GitSyncSummaryClean}
	case GitSyncAheadBehind:
		if base == "" {
			if ahead == 0 && behind == 0 {
				return GitSyncSummary{Kind: GitSyncSummaryClean}
			}
			base = strings.TrimSpace(branch)
			if base == "" {
				base = "HEAD"
			}
		}
		return GitSyncSummary{
			Kind:   GitSyncSummaryAheadBehind,
			Base:   base,
			Ahead:  ahead,
			Behind: behind,
		}
	case GitSyncWarning, GitSyncConflict:
		if (ahead > 0 || behind > 0) && base != "" {
			return GitSyncSummary{
				Kind:   GitSyncSummaryAheadBehind,
				Base:   base,
				Ahead:  ahead,
				Behind: behind,
			}
		}
		if base != "" {
			return GitSyncSummary{Kind: GitSyncSummaryEven, Base: base}
		}
		return GitSyncSummary{Kind: GitSyncSummaryClean}
	default: // GitSyncEven
		if base == "" {
			return GitSyncSummary{Kind: GitSyncSummaryClean}
		}
		return GitSyncSummary{Kind: GitSyncSummaryEven, Base: base}
	}
}

// ShortCommitSHA returns shortSHA when non-empty, or truncates sha to
// GitShortSHALength Unicode runes. ASCII SHAs allocate zero heap memory.
func ShortCommitSHA(sha, shortSHA string) string {
	if shortSHA != "" {
		return shortSHA
	}
	if len(sha) <= GitShortSHALength {
		return sha
	}
	if kernelbase.IsASCII(sha[:GitShortSHALength]) {
		return sha[:GitShortSHALength]
	}
	count := 0
	for i := range sha {
		if count == GitShortSHALength {
			return sha[:i]
		}
		count++
	}
	return sha
}

// CommitSubject returns subject when non-empty, falling back to the short SHA
// and finally "—".
func CommitSubject(subject, sha, shortSHA string) string {
	if subject != "" {
		return subject
	}
	if short := ShortCommitSHA(sha, shortSHA); short != "" {
		return short
	}
	return "—"
}

// IncludeGitMenuAction reports whether a secondary Git menu action should be
// displayed after filtering blank labels and deduplicating against primaryID.
func IncludeGitMenuAction(label, actionID, primaryID string) bool {
	if label == "" {
		return false
	}
	if primaryID != "" && actionID == primaryID {
		return false
	}
	return true
}

// FilterGitMenuActionIndices returns the indices of menu actions that have a
// non-empty label and whose ID does not match non-empty primaryID.
func FilterGitMenuActionIndices(count int, primaryID string, infoAt func(int) (label, id string)) []int {
	if count <= 0 || infoAt == nil {
		return nil
	}
	out := make([]int, 0, count)
	for i := range count {
		label, id := infoAt(i)
		if !IncludeGitMenuAction(label, id, primaryID) {
			continue
		}
		out = append(out, i)
	}
	return out
}

// FindGitCommitIndex returns the index of the first commit matching sha, or -1
// when sha is empty or not found.
func FindGitCommitIndex(count int, sha string, shaAt func(int) string) int {
	if sha == "" || count <= 0 || shaAt == nil {
		return -1
	}
	for i := range count {
		if shaAt(i) == sha {
			return i
		}
	}
	return -1
}

// UniqueCommitItemID derives a unique list item ID for commit index i,
// disambiguating empty or duplicate SHAs using seenIDs.
func UniqueCommitItemID(sha, shortSHA string, index int, seenIDs map[string]bool) string {
	baseID := sha
	if baseID == "" {
		baseID = shortSHA
	}
	if baseID == "" {
		baseID = "commit-" + strconv.Itoa(index)
	}
	if !seenIDs[baseID] {
		seenIDs[baseID] = true
		return baseID
	}
	itemID := baseID + "#1"
	if seenIDs[itemID] {
		// Generated suffixes for a SHA form a dense prefix. Locate its end
		// without replaying every prior duplicate. Literal IDs containing
		// '#' can leave gaps, so always verify the candidate as well.
		lo, hi := 2, len(seenIDs)
		for lo < hi {
			mid := lo + (hi-lo)/2
			if seenIDs[baseID+"#"+strconv.Itoa(mid)] {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		itemID = baseID + "#" + strconv.Itoa(lo)
		for seenIDs[itemID] {
			lo++
			itemID = baseID + "#" + strconv.Itoa(lo)
		}
	}
	seenIDs[itemID] = true
	return itemID
}

// ResolveGitCommitLimit returns the effective visible commit cap (0 means no
// truncation) given FitViewport mode and the computed autoLimit.
func ResolveGitCommitLimit(total, autoLimit int, fitViewport bool) int {
	if total <= 0 {
		return 0
	}
	if fitViewport {
		if autoLimit > 0 && autoLimit < total {
			return autoLimit
		}
		return 0
	}
	if total > GitCommitPreviewThreshold {
		return GitCommitPreviewLimit
	}
	return 0
}

// OverviewFileTotals sums added and deleted line counts across count files using
// saturating uint64 arithmetic with zero allocations.
func OverviewFileTotals(count int, countsAt func(int) (added, deleted uint64)) (added, deleted uint64) {
	if count <= 0 || countsAt == nil {
		return 0, 0
	}
	for i := range count {
		a, d := countsAt(i)
		added = SaturatingAddUint64(added, a)
		deleted = SaturatingAddUint64(deleted, d)
	}
	return added, deleted
}
