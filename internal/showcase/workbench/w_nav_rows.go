package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
)

// The release can arrive on a different control if another pointer button
// took capture. Keep keyboard activation independent of that pointer gesture.
func navClick(el ui.Element, action func()) {
	var probe ui.Element
	el.Children(func() {
		probe = ui.Box().Style(style.Position(style.Absolute), style.Size(1), style.Disabled(style.Skew(45, 45))).IgnoreInput(true).AccessHidden(true)
	})
	enabled := func() bool {
		if !probe.Valid() {
			return false
		}
		_, _, ok := probe.WindowToLocal(0, 0)
		return ok && !ui.Current().WindowHidden().Peek()
	}
	armed, rejected := false, false
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			armed = ev.Button == 0 && enabled()
			rejected = false
		case ui.PointerRelease:
			rejected = ev.Button != 0 || !armed
			armed = false
		case ui.PointerCancel:
			armed = false
		}
	}).OnKey(func(ui.KeyEvent) bool {
		rejected = false
		return false
	}).OnClick(func() {
		if !rejected && enabled() {
			action()
		}
		rejected = false
	})
}

// A filtered worktree may omit running sessions. Resolve row actions, menu
// permissions and hover details against the original objects, indexed once
// per workspace change. Never retain pointers into a reordered slice in a row.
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
	entries                    map[string]navEntry
}

func (d *navState) listing() *navListing {
	d.filter.Track()
	list := &navListing{base: d.visibleProjects(), entries: make(map[string]navEntry)}
	list.displayed, list.filtering = d.filter.FilterProjects(list.base, d.prefs)
	list.attention = sidebar.AttentionCount(list.base)
	for pi := range list.base {
		p := &list.base[pi]
		list.entries[p.ID] = navEntry{project: p}
		for i := range p.Sessions {
			sess := &p.Sessions[i]
			list.entries[sess.ID] = navEntry{project: p, session: sess}
		}
		for wi := range p.Worktrees {
			wt := &p.Worktrees[wi]
			list.entries[wt.ID] = navEntry{project: p, wt: wt}
			for i := range wt.Sessions {
				sess := &wt.Sessions[i]
				list.entries[sess.ID] = navEntry{project: p, wt: wt, session: sess}
			}
		}
	}
	return list
}

func (d *navState) sessionTailActive(_, _, id string) bool {
	return d.archives[id].Phase() != button.UndoIdle
}

func (d *navState) archiveAction(row ui.Element, id string, list ui.Reader[*navListing], reduced bool, changed func()) {
	st := new(button.UndoButtonState)
	d.archives[id] = st
	label := func(zh, en string) func() string {
		return func() string {
			name := wbText(d.locale, zh, en)
			if sess := list.Get().entries[id].session; sess != nil {
				name += " · " + sess.Title
			}
			return name
		}
	}
	archive := button.UndoButton(st, label("归档", "Archive"), button.UndoButtonOptions{
		Style:            button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: reduced},
		Icon:             icons.Archive(),
		UndoLabelFunc:    label("撤销", "Undo"),
		SuccessLabelFunc: label("已归档", "Archived"),
		OnCommit: func(ticket uint64) {
			if d.archives[id] != st {
				return
			}
			if entry := list.Peek().entries[id]; entry.session == nil || entry.disabled() {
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
	sidebar.StyleRowAction(row, archive, func() bool { return st.Phase() != button.UndoIdle }).
		Style(style.Position(style.Absolute), style.Insets(0))

	// Once accepted, the archive survives the feedback button leaving the
	// viewport or being unmounted by a filter, collapse or route change.
	visible := archive.InView(ui.InViewOptions{})
	hidden := ui.Current().WindowHidden()
	ui.Watch(func() bool {
		return st.Phase() == button.UndoSucceeded && (st.Settled() || !visible.Get() || hidden.Get())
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
