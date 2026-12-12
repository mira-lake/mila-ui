package workbench

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The section bar takes its project menu and totals at mount. Keep its
// identity through selection, disclosure and sort changes.
type navSection struct {
	projects         []sidebar.WorkspaceProject
	attention, count int
	unread           bool
}

func sameNavSection(a, b *navSection) bool {
	return a.attention == b.attention && a.count == b.count && a.unread == b.unread &&
		slices.EqualFunc(a.projects, b.projects, func(x, y sidebar.WorkspaceProject) bool {
			return x.ID == y.ID && x.Label == y.Label
		})
}

func (d *navState) renderProjectsHeader(list ui.Reader[*navListing], o sidebar.WorkspaceSectionBarOptions, changed func()) {
	section := ui.NewMemoFunc(func() *navSection {
		l := list.Get()
		return &navSection{
			projects: slices.Clone(l.base), attention: l.attention,
			count: len(l.displayed), unread: sidebar.HasUnreadSessions(l.base),
		}
	}, sameNavSection)
	o.HideSearchButton = true
	o.HideBottomBorder = true
	o.Padding = [4]float32{theme.SpaceMicro, theme.SpaceTight, theme.SpaceHairline, theme.SpaceTight}
	o.Prefs = &d.prefs
	o.OnPrefsChange = func(next sidebar.WorkspacePrefs) {
		d.applyPrefsChange(next)
		changed()
	}
	o.Collapsible = true
	o.DisplayControls = sidebar.WorkspaceDisplayControls{
		Worktrees: true, WorktreeGuides: true, WorktreeNodes: true,
		WorkerBadges: true, RuntimeTag: true, HoverCard: true, RevealHighlight: true,
	}
	o.OnExpandAll = func() {
		d.expandAllWorktrees()
		changed()
	}
	o.OnMarkAllRead = func() {
		d.markAllSessionsRead()
		changed()
	}
	ui.Column().Key("wb-nav-projects-header").Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true)).Children(func() {
		ui.DynamicOn(section.Get, func(data *navSection) {
			o.AttentionCount = &data.attention
			o.CollapsedCount = &data.count
			sidebar.WorkspaceSectionBar(&d.filter, data.projects, o)
		})
	})
}

func (d *navState) renderWorkspaceTree(list ui.Reader[*navListing], o sidebar.WorkspaceTreeOptions, changed func()) {
	o.Scroll = d.scroll
	o.AnimateChanges = true
	o.Footer = func() {
		ui.Show(func() bool {
			l := list.Get()
			return l.filtering && len(l.displayed) == 0
		}, func() {
			sidebar.WorkspaceEmptyFilterFooter(&d.filter, sidebar.WorkspaceEmptyFilterOptions{
				Prefs: &d.prefs, ReduceMotion: o.ReduceMotion,
				OnPrefsChange: func(next sidebar.WorkspacePrefs) {
					d.applyPrefsChange(next)
					changed()
				},
			})
		})
	}
	o.OnProjectToggle = func(id string, expanded bool) {
		d.handleProjectToggle(id, expanded)
		changed()
	}
	o.OnWorktreeToggle = func(pid, id string, expanded bool) {
		d.handleWorktreeToggle(pid, id, expanded)
		changed()
	}
	o.OnReorderProject = func(id string, toIndex int) {
		d.reorderVisibleProject(list.Peek().displayed, id, toIndex)
		changed()
	}
	o.OnReorderWorktree = func(pid, id string, toIndex int) {
		d.reorderWorktree(pid, id, toIndex)
		changed()
	}
	o.OnReorderSession = func(pid, wid, id string, toIndex int) {
		d.reorderSessionFromView(list.Peek().displayed, pid, wid, id, toIndex)
		changed()
	}
	o.OnSessionTail = func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) bool {
		d.archiveAction(row, sess.ID, list, o.ReduceMotion, changed)
		return false
	}
	o.SessionTailActive = d.sessionTailActive

	ui.Show(func() bool {
		list.Get()
		return !d.prefs.SectionCollapsed
	}, func() {
		// A fresh tree has no record of earlier jumps. Do not replay one
		// over the scroll position the user left when closing the tree.
		previous := d.revealedSeq
		ui.Watch(func() uint64 {
			list.Get()
			return d.revealSeq
		}, func(seq, _ uint64) { d.revealedSeq = seq })
		sidebar.WorkspaceTreeFunc(func() ([]sidebar.WorkspaceProject, sidebar.WorkspaceTreeOptions) {
			l := list.Get()
			opts := o
			opts.SelectedID = d.selectedID
			opts.ShowWorktrees = d.prefs.ShowWorktrees()
			opts.RuntimeTagMode = d.runtimeTagMode()
			opts.HideWorkerBadges = !d.prefs.ShowWorkerBadges()
			opts.HideWorktreeGuides = !d.prefs.ShowWorktreeGuides()
			opts.HideWorktreeNodes = !d.prefs.ShowWorktreeNodes()
			opts.Jump = sidebar.WorkspaceJumpOptions{Enabled: !l.jumpDisabled, Modifier: ui.Alt}
			opts.WorktreePeek = sidebar.WorkspaceWorktreePeekOptions{Enabled: !l.peekDisabled, Modifier: ui.Alt | ui.Shift}
			opts.DisableReorder = l.filtering
			if d.revealSeq != previous {
				opts.RevealID = d.revealID
				opts.RevealSeq = d.revealSeq
			}
			opts.RevealHighlight = d.prefs.RevealHighlight()
			return l.displayed, opts
		}).Key("wb-nav-tree").Style(style.Grow(1), style.MinHeight(0))
	}, func() {
		ui.Spacer().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
	})
}
