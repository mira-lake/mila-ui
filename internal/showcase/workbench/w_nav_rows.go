package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/undobutton"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func navClick(el ui.Element, action func()) {
	wbGuardedClick(el, action)
}

// A filtered worktree may omit running sessions. Resolve row actions, menu
// permissions and hover details against the original objects. Index just the
// parents on workspace changes. Rows resolve sessions by stable ID.
type navEntry struct {
	project *sidebar.WorkspaceProject
	wt      *sidebar.WorkspaceWorktree
	session *sidebar.WorkspaceSession
}

// A worktree ID is scoped to its project. A project without worktrees
// owns its sessions directly and uses the empty worktree ID.
type navParentKey struct {
	projectID, worktreeID string
}

type navGroup struct {
	navEntry
	cursor  int
	wrapped bool
	byID    map[string]int
}

func (e navEntry) disabled() bool {
	return e.project == nil || e.project.Disabled || e.wt != nil && e.wt.Disabled ||
		e.session != nil && (e.session.Exiting || e.session.Disabled)
}

type navListing struct {
	base, displayed            []sidebar.WorkspaceProject
	filtering                  bool
	jumpDisabled, peekDisabled bool
	attention                  int
	parents                    map[navParentKey]*navGroup
}

func (d *navState) listing() *navListing {
	d.filter.Track()
	list := &navListing{base: d.visibleProjects(), parents: make(map[navParentKey]*navGroup)}
	list.displayed, list.filtering = d.filter.FilterProjects(list.base, d.prefs)
	list.attention = sidebar.AttentionCount(list.base)
	for pi := range list.base {
		p := &list.base[pi]
		list.parents[navParentKey{projectID: p.ID}] = &navGroup{navEntry: navEntry{project: p}}
		for wi := range p.Worktrees {
			wt := &p.Worktrees[wi]
			list.parents[navParentKey{p.ID, wt.ID}] = &navGroup{navEntry: navEntry{project: p, wt: wt}}
		}
	}
	return list
}

func (l *navListing) parent(project, tree string) navEntry {
	if group := l.parents[navParentKey{project, tree}]; group != nil {
		return group.navEntry
	}
	return navEntry{}
}

// Only mounted session rows need an entry. The last index is a hint
// into the current unfiltered parent, never a pointer into an old slice.
type navSessionRef struct {
	projectID, worktreeID, id string
	index                     int
}

func (r *navSessionRef) entry(l *navListing) navEntry {
	group := l.parents[navParentKey{r.projectID, r.worktreeID}]
	if group == nil {
		return navEntry{}
	}
	e := group.navEntry
	rows := e.project.Sessions
	if e.wt != nil {
		rows = e.wt.Sessions
	}

	if r.index >= len(rows) || rows[r.index].ID != r.id {
		i, ok := group.position(rows, r.id)
		if !ok || i >= len(rows) || rows[i].ID != r.id {
			return navEntry{}
		}
		r.index = i
	}
	e.session = &rows[r.index]
	return e
}

// New rows normally arrive in order, even for sparse search results.
// Share a forward scan across them and allow one jump back to the top.
// Repeated out-of-order lookups share an index for this listing.
func (g *navGroup) position(rows []sidebar.WorkspaceSession, id string) (int, bool) {
	for g.byID == nil {
		for i := g.cursor; i < len(rows); i++ {
			if rows[i].ID == id {
				g.cursor = i
				return i, true
			}
		}
		if g.cursor != 0 && !g.wrapped {
			g.cursor, g.wrapped = 0, true
			continue
		}
		g.byID = make(map[string]int, len(rows))
		for i := range rows {
			g.byID[rows[i].ID] = i
		}
	}
	i, ok := g.byID[id]
	return i, ok
}

func (d *navState) sessionTailActive(_, _, id string) bool {
	return d.archives[id].Phase() != undobutton.Idle
}

func (d *navState) archiveAction(row ui.Element, ref navSessionRef, list ui.Reader[*navListing], reduced bool, changed func()) {
	id := ref.id
	st := new(undobutton.State)
	d.archives[id] = st
	label := func(zh, en string) func() string {
		return func() string {
			name := wbText(d.locale, zh, en)
			if sess := ref.entry(list.Get()).session; sess != nil {
				name += " · " + sess.Title
			}
			return name
		}
	}
	archive := undobutton.Button(st, label("归档", "Archive"), undobutton.Options{
		Style:        button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
		Icon:         icons.Archive,
		UndoLabel:    label("撤销", "Undo"),
		SuccessLabel: label("已归档", "Archived"),
		OnCommit: func(ticket uint64) {
			if d.archives[id] != st {
				return
			}
			if entry := ref.entry(list.Peek()); entry.session == nil || entry.disabled() {
				st.Reset()
				return
			}
			if !st.Complete(ticket, nil) {
				return
			}
			d.archived[id] = true
			if d.selectedID == id {
				d.selectFallback()
			}
			d.pruneSettledArchives(d.locale)
			changed()
		},
	}).Key("archive-action")
	sidebar.StyleRowAction(row, archive, func() bool { return st.Phase() != undobutton.Idle }).
		Style(style.Position(style.Absolute), style.Insets(0))

	// Once accepted, the archive survives the feedback button leaving the
	// viewport or being unmounted by a filter, collapse or route change.
	visible := archive.InView(ui.InViewOptions{})
	hidden := ui.Current().WindowHidden()
	ui.Watch(func() bool {
		return st.Phase() == undobutton.Succeeded && (st.Settled() || !visible.Get() || hidden.Get())
	}, func(done, _ bool) {
		if done && d.archives[id] == st && d.archived[id] {
			d.archiveSessionByID(d.locale, id)
			changed()
		}
	})
	c := ui.Current()
	ui.OnCleanup(func() {
		if d.archives[id] != st {
			return
		}
		delete(d.archives, id)
		if d.archived[id] {
			c.Post(func() {
				if d.archived[id] {
					d.pruneSettledArchives(d.locale)
					changed()
				}
			})
		}
	})
}
