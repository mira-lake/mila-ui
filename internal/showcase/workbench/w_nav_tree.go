package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

// The section bar takes its project menu and totals at mount. Keep its
// identity through selection, disclosure and sort changes.
type navSection struct {
	projects         []sidebar.WorkspaceProject
	attention, count int
	unread           bool
}

func sameNavSection(a, b *navSection) bool {
	if a.attention != b.attention || a.count != b.count || a.unread != b.unread || len(a.projects) != len(b.projects) {
		return false
	}
	for i := range a.projects {
		if a.projects[i].ID != b.projects[i].ID || a.projects[i].Label != b.projects[i].Label {
			return false
		}
	}
	return true
}

func (d *navState) renderProjectsHeader(list ui.Reader[*navListing], o sidebar.WorkspaceSectionBarOptions, reduced bool, changed func()) {
	section := ui.NewMemoFunc(func() *navSection {
		l := list.Get()
		return &navSection{
			projects: append([]sidebar.WorkspaceProject(nil), l.base...), attention: l.attention,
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
		wbWithReduced(reduced, func() {
			ui.DynamicOn(section.Get, func(data *navSection) {
				o.AttentionCount = func() int { return data.attention }
				o.CollapsedCount = func() int { return data.count }
				sidebar.WorkspaceSectionBar(&d.filter, data.projects, o)
			})
		}, style.Width(style.Fill), style.MinWidth(0))
	})
}

func (d *navState) renderWorkspaceTree(list ui.Reader[*navListing], o sidebar.WorkspaceTreeOptions, reduced bool, changed func()) {
	o.Scroll = d.scroll
	o.AnimateChanges = true
	o.Footer = func() {
		ui.Show(func() bool {
			l := list.Get()
			return l.filtering && len(l.displayed) == 0
		}, func() {
			wbWithReduced(reduced, func() {
				sidebar.WorkspaceEmptyFilterFooter(&d.filter, sidebar.WorkspaceEmptyFilterOptions{
					Prefs: &d.prefs,
					OnPrefsChange: func(next sidebar.WorkspacePrefs) {
						d.applyPrefsChange(next)
						changed()
					},
				})
			}, style.Width(style.Fill), style.MinWidth(0))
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
	o.OnSessionTail = func(p sidebar.WorkspaceProject, wt *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) bool {
		ref := navSessionRef{projectID: p.ID, id: sess.ID}
		if wt != nil {
			ref.worktreeID = wt.ID
		}
		d.archiveAction(row, ref, list, reduced, changed)
		return false
	}
	o.SessionTailActive = d.sessionTailActive

	ui.Show(func() bool {
		list.Get()
		return !d.prefs.SectionCollapsed
	}, func() {
		// A fresh tree has no record of earlier jumps. Do not replay one
		// over the scroll position the user left when closing the tree.
		var ws sidebar.WorkspaceState
		previous := d.revealedSeq
		if d.revealSeq != previous && d.revealID != "" {
			d.revealedSeq = d.revealSeq
			ws.RevealInProject(d.revealProject, d.revealID)
		}
		ui.Watch(func() uint64 {
			list.Get()
			return d.revealSeq
		}, func(seq, _ uint64) {
			d.revealedSeq = seq
			if seq != previous && d.revealID != "" {
				ws.RevealInProject(d.revealProject, d.revealID)
			}
		})
		type treeDisplayKey struct {
			showWorktrees      bool
			runtimeTagMode     sidebar.RuntimeTagMode
			hideWorkerBadges   bool
			hideWorktreeGuides bool
			hideWorktreeNodes  bool
		}
		wbWithReduced(reduced, func() {
			ui.DynamicOn(func() treeDisplayKey {
				list.Get()
				return treeDisplayKey{
					showWorktrees:      d.prefs.ShowWorktrees(),
					runtimeTagMode:     d.runtimeTagMode(),
					hideWorkerBadges:   !d.prefs.ShowWorkerBadges(),
					hideWorktreeGuides: !d.prefs.ShowWorktreeGuides(),
					hideWorktreeNodes:  !d.prefs.ShowWorktreeNodes(),
				}
			}, func(cfg treeDisplayKey) {
				opts := o
				opts.SelectedID = func() string { list.Get(); return d.selectedID }
				opts.SelectedProjectID = func() string { list.Get(); return d.selectedProject }
				opts.ShowWorktrees = cfg.showWorktrees
				opts.RuntimeTagMode = cfg.runtimeTagMode
				opts.HideWorkerBadges = cfg.hideWorkerBadges
				opts.HideWorktreeGuides = cfg.hideWorktreeGuides
				opts.HideWorktreeNodes = cfg.hideWorktreeNodes
				opts.Jump = sidebar.WorkspaceJumpOptions{Enabled: func() bool { return !list.Get().jumpDisabled }, Modifier: ui.Alt}
				opts.WorktreePeek = sidebar.WorkspaceWorktreePeekOptions{Enabled: func() bool { return !list.Get().peekDisabled }, Modifier: ui.Alt | ui.Shift}
				opts.DisableReorder = func() bool { return list.Get().filtering }
				opts.RevealHighlight = func() bool { list.Get(); return d.prefs.RevealHighlight() }
				sidebar.WorkspaceTree(&ws, func() []sidebar.WorkspaceProject { return list.Get().displayed }, opts).
					Key("wb-nav-tree").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
			})
		}, style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
	}, func() {
		ui.Spacer().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
	})
}
