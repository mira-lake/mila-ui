package threadpanel

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
		first                             *GitCommit
		count                             int
		branch, locale, font              string
		size                              float32
		selected, previewSHA, previewFile string
	}
	mount.KeyedAny(func() any {
		state.changes()
		key := historyKey{locale: c.Locale()}
		if detail {
			typography := tokens.Get().Typography
			key.font, key.size = typography.UIFont, typography.Caption
			key.selected = state.SelectedSHA
			key.previewSHA, key.previewFile = state.previewSHA, state.previewFile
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
func mountGitItems[K, T comparable](state *GitState, read func() (K, []T), render func(K, []T)) {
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
		if !shared && !slices.Equal(items, next) {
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
		key.SyncState, key.SyncWarning, key.Ahead, key.Behind = d.SyncState, d.SyncWarning, d.Ahead, d.Behind
		if d.OnDefaultBranch {
			return key, nil
		}
		return key, d.BaseOptions
	}, func(key gitSummary, options []GitBranchOption) {
		renderGitSummary(state, key, options, o)
	})
}

func mountGitFileChoices(state *GitState, data *ui.Signal[*GitData], normalPickOpen, partialPickOpen *ui.Signal[bool], o GitOptions) {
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
	}, func(key choicesKey, files []GitFileSelection) {
		if len(files) != 0 {
			renderGitPickFiles(state, files, key.partial, normalPickOpen, partialPickOpen, o)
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
