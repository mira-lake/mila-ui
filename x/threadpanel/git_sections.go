package threadpanel

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Share the lookup between the narrow layout decision and its detail pane.
// A new history or a different selection invalidates even a missing result.
type gitSelectionCache struct {
	first, commit *GitCommit
	count         int
	sha, branch   string
}

func (cache *gitSelectionCache) resolve(state *GitState, d GitData) *GitCommit {
	var start *GitCommit
	if len(d.Commits) > 0 {
		start = &d.Commits[0]
	}
	if cache.first == start && cache.count == len(d.Commits) && cache.sha == state.SelectedSHA && cache.branch == d.Branch {
		return cache.commit
	}
	keepPreview := cache.branch == d.Branch && state.previewSHA == state.SelectedSHA && state.previewSHA != ""
	*cache = gitSelectionCache{first: start, count: len(d.Commits), sha: state.SelectedSHA, branch: d.Branch}
	find := func(commits []GitCommit) int {
		return threadcore.FindGitCommitIndex(len(commits), cache.sha, func(i int) string { return commits[i].SHA })
	}
	if i := find(d.Commits); i >= 0 && find(d.Commits[i+1:]) < 0 {
		cache.commit = &d.Commits[i]
	}
	if keepPreview && cache.commit != nil {
		for _, file := range cache.commit.Files {
			if file.Path == state.previewFile && (file.OldText != "" || file.NewText != "") {
				return cache.commit
			}
		}
	}
	state.previewSHA, state.previewFile = "", ""
	return cache.commit
}

// An immutable commit slice can be shared across working tree snapshots.
// Read the clock independently so a tick only updates mounted timestamps.
func mountGitHistory(state *GitState, data *ui.Signal[*GitData], detail bool, render func(string, func() time.Time)) {
	c := ui.Current()
	tokens := theme.TokensOf()
	now := ui.NewMemo(func() time.Time {
		state.changes()
		if d := readPtr(data); d != nil {
			return d.Now
		}
		return time.Time{}
	})
	type historyKey struct {
		first                *GitCommit
		count                int
		branch, locale, font string
		size                 float32
		selected             string
	}
	mount.KeyedAny(func() any {
		state.changes()
		key := historyKey{locale: c.Locale()}
		if detail {
			typography := tokens.Get().Typography
			key.font, key.size = typography.UIFont, typography.Caption
			key.selected = state.SelectedSHA
		}
		if d := readPtr(data); d != nil {
			key.branch, key.count = d.Branch, len(d.Commits)
			if key.count != 0 {
				key.first = &d.Commits[0]
			}
		}
		return key
	}, func(key any) { render(key.(historyKey).locale, now.Get) })
}

// Reuse controls for equivalent choices. Hold a compact copy for mounted
// callbacks so a short subslice cannot retain a previous large snapshot.
// Refresh also checks for a change to the existing slice.
func mountGitItems[K, T comparable](state *GitState, read func() (K, []T), equal func(T, T) bool, render func(K, []T)) {
	var key K
	var items []T
	var first *T
	var refresh, version uint64
	mount.Keyed(func() uint64 {
		rev := state.changes()
		nextKey, next := read()
		var start *T
		if len(next) > 0 {
			start = &next[0]
		}
		shared := start == first && len(items) == len(next) && rev == refresh
		first, refresh = start, rev
		if !shared && !slices.EqualFunc(items, next, equal) {
			items = slices.Clone(next)
			version++
		}
		if key != nextKey {
			key = nextKey
			version++
		}
		return version
	}, func(uint64) { render(key, items) })
}

type gitSummary struct {
	Branch, BaseBranch, DetachedHeadDetail string
	SyncWarning                            string
	SyncState                              GitSyncState
	Ahead, Behind                          int
	locale                                 string
}

func mountGitSummary(state *GitState, data *ui.Signal[*GitData], o GitOptions) {
	c := ui.Current()
	mountGitItems(state, func() (gitSummary, []GitBranchOption) {
		key := gitSummary{locale: c.Locale()}
		d := readPtr(data)
		if d == nil {
			return key, nil
		}
		key.Branch, key.BaseBranch, key.DetachedHeadDetail = d.Branch, d.BaseBranch, d.DetachedHeadDetail
		if d.OnDefaultBranch {
			return key, nil
		}
		return key, d.BaseOptions
	}, func(a, b GitBranchOption) bool { return a == b }, func(key gitSummary, options []GitBranchOption) {
		renderGitSummary(state, key, options, o, func() gitSummary {
			state.changes()
			summary := key
			if d := readPtr(data); d != nil {
				summary.SyncState, summary.SyncWarning, summary.Ahead, summary.Behind = d.SyncState, d.SyncWarning, d.Ahead, d.Behind
			}
			return summary
		})
	})
}

func mountGitFileChoices(state *GitState, data *ui.Signal[*GitData], pickOpen func(bool) *ui.Signal[bool], selectedCount func() int, o GitOptions) {
	c := ui.Current()
	type choicesKey struct {
		branch, locale string
		partial        bool
	}
	mountGitItems(state, func() (choicesKey, []GitFileSelection) {
		key := choicesKey{locale: c.Locale()}
		if d := readPtr(data); d != nil {
			key.branch, key.partial = d.Branch, d.ExternalPartialStaging
			return key, d.CommitFiles
		}
		return key, nil
	}, func(a, b GitFileSelection) bool {
		// Staging is bound separately so a confirmation only replaces its own checkbox.
		a.Staged = b.Staged
		return a == b
	}, func(key choicesKey, files []GitFileSelection) {
		if len(files) != 0 {
			staged := func(i int) bool {
				state.changes()
				if d := readPtr(data); d != nil && i < len(d.CommitFiles) {
					return d.CommitFiles[i].Staged
				}
				return false
			}
			renderGitPickFiles(files, key.partial, pickOpen(key.partial), selectedCount, staged, o)
		}
	})
}

func mountGitChangesBridge(state *GitState, data *ui.Signal[*GitData], o GitOptions) {
	if o.OnOpenChanges == nil {
		return
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	type changesKey struct {
		count                int
		added, deleted       uint64
		branch, locale, font string
		size                 float32
	}
	mount.KeyedAny(func() any {
		state.changes()
		if d := readPtr(data); d != nil && d.ChangedCount > 0 {
			typography := tokens.Get().Typography
			return changesKey{
				count: d.ChangedCount, added: d.AddedLines, deleted: d.DeletedLines,
				branch: d.Branch, locale: c.Locale(), font: typography.UIFont, size: typography.Caption,
			}
		}
		return changesKey{}
	}, func(raw any) {
		k := raw.(changesKey)
		if k.count > 0 {
			renderGitChangesBridge(state, k.count, k.added, k.deleted, k.locale, o)
		}
	})
}
