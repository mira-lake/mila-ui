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

func (e navEntry) disabled() bool {
	return e.project == nil || e.project.Disabled || e.wt != nil && e.wt.Disabled ||
		e.session != nil && (e.session.Exiting || e.session.Disabled)
}

type navListing struct {
	base, displayed            []sidebar.WorkspaceProject
	filtering                  bool
	jumpDisabled, peekDisabled bool
	attention                  int
	parents                    map[string]navEntry
	lastSession                int
}

func (d *navState) listing() *navListing {
	d.filter.Track()
	list := &navListing{base: d.visibleProjects(), parents: make(map[string]navEntry)}
	list.displayed, list.filtering = d.filter.FilterProjects(list.base, d.prefs)
	list.attention = sidebar.AttentionCount(list.base)
	for pi := range list.base {
		p := &list.base[pi]
		list.parents[p.ID] = navEntry{project: p}
		for wi := range p.Worktrees {
			wt := &p.Worktrees[wi]
			list.parents[wt.ID] = navEntry{project: p, wt: wt}
		}
	}
	return list
}

// Only mounted session rows need an entry. The last index is a hint
// into the current unfiltered parent, never a pointer into an old slice.
type navSessionRef struct {
	projectID, worktreeID, id string
	index                     int
}

func (r *navSessionRef) entry(l *navListing) navEntry {
	parent := r.projectID
	if r.worktreeID != "" {
		parent = r.worktreeID
	}
	e := l.parents[parent]
	if e.project == nil || e.project.ID != r.projectID || e.worktreeID() != r.worktreeID {
		return navEntry{}
	}
	rows := e.project.Sessions
	if e.wt != nil {
		rows = e.wt.Sessions
	}

	i := r.position(rows, l.lastSession)
	if i < 0 {
		return navEntry{}
	}
	r.index, l.lastSession = i, i
	e.session = &rows[i]
	return e
}

// Newly mounted rows usually arrive in order, even after a distant jump.
// Check the last match and its neighbors before searching the entire group.
func (r *navSessionRef) position(rows []sidebar.WorkspaceSession, last int) int {
	for _, i := range [...]int{r.index, last, last + 1, last - 1} {
		if i >= 0 && i < len(rows) && rows[i].ID == r.id {
			return i
		}
	}
	for i := range rows {
		if rows[i].ID == r.id {
			return i
		}
	}
	return -1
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
