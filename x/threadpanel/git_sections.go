package threadpanel

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The immutable commit slice can be shared across working tree snapshots.
// Its start and length identify the timeline in constant time. Keep an
// explicit Refresh effective for edits to the panel's retained state.
func mountGitHistory(state *GitState, data *ui.Signal[*GitData], render func(string)) {
	c := ui.Current()
	tokens := theme.TokensOf()
	type historyKey struct {
		first        *GitCommit
		count        int
		now          time.Time
		branch       string
		revision     uint64
		locale, font string
		size         float32
	}
	mount.Keyed(func() historyKey {
		typography := tokens.Get().Typography
		key := historyKey{
			revision: state.changes(), locale: c.Locale(),
			font: typography.UIFont, size: typography.Caption,
		}
		if d := readPtr(data); d != nil {
			key.branch, key.now, key.count = d.Branch, d.Now, len(d.Commits)
			if key.count != 0 {
				key.first = &d.Commits[0]
			}
		}
		return key
	}, func(key historyKey) { render(key.locale) })
}

// A menu update may publish fresh copies of the same branch choices or
// staged paths. Keep the controls, including focus and pending presses, as
// long as both the section settings and the items are unchanged.
func mountGitItems[K, T comparable](read func() (K, []T), render func(K, []T)) {
	type snapshot struct {
		key   K
		items []T
	}
	view := ui.NewMemoFunc(func() *snapshot {
		key, items := read()
		return &snapshot{key, items}
	}, func(a, b *snapshot) bool {
		if a.key != b.key || len(a.items) != len(b.items) {
			return false
		}
		return len(a.items) == 0 || &a.items[0] == &b.items[0] || slices.Equal(a.items, b.items)
	})
	mount.Keyed(view.Get, func(v *snapshot) { render(v.key, v.items) })
}

type gitSummary struct {
	Branch, BaseBranch, DetachedHeadDetail string
	SyncWarning                            string
	SyncState                              GitSyncState
	Ahead, Behind                          int
	locale                                 string
	revision                               uint64
}

func mountGitSummary(state *GitState, data *ui.Signal[*GitData], o GitOptions) {
	c := ui.Current()
	mountGitItems(func() (gitSummary, []GitBranchOption) {
		key := gitSummary{locale: c.Locale(), revision: state.changes()}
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

func mountGitFileChoices(state *GitState, data *ui.Signal[*GitData], o GitOptions) {
	c := ui.Current()
	type choicesKey struct {
		branch, locale string
		partial        bool
		revision       uint64
	}
	mountGitItems(func() (choicesKey, []GitFileSelection) {
		key := choicesKey{locale: c.Locale(), revision: state.changes()}
		if d := readPtr(data); d != nil {
			key.branch, key.partial = d.Branch, d.ExternalPartialStaging
			return key, d.CommitFiles
		}
		return key, nil
	}, func(key choicesKey, files []GitFileSelection) {
		if len(files) != 0 {
			renderGitPickFiles(state, files, key.partial, o)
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
	mount.Keyed(func() changesKey {
		state.changes()
		if d := readPtr(data); d != nil && d.ChangedCount > 0 {
			typography := tokens.Get().Typography
			return changesKey{
				count: d.ChangedCount, added: d.AddedLines, deleted: d.DeletedLines,
				branch: d.Branch, locale: c.Locale(), font: typography.UIFont, size: typography.Caption,
			}
		}
		return changesKey{}
	}, func(k changesKey) {
		if k.count > 0 {
			renderGitChangesBridge(state, k.count, k.added, k.deleted, k.locale, o)
		}
	})
}
