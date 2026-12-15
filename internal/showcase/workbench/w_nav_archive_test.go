package workbench

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

func TestNavArchiveFeedbackAndCollapse(t *testing.T) {
	for _, collapse := range []bool{false, true} {
		name := "settle"
		if collapse {
			name = "collapse"
		}
		t.Run(name, func(t *testing.T) {
			var d navState
			d.init("en")
			t.Cleanup(d.close)
			changed := ui.NewSignal[uint64](0)
			notify := func() { bumpRev(changed) }
			tt := newWorkbenchTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				list := ui.NewMemo(func() *navListing {
					changed.Get()
					return d.listing()
				})
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					d.renderProjectsHeader(list, sidebar.WorkspaceSectionBarOptions{}, true, notify)
					d.renderWorkspaceTree(list, sidebar.WorkspaceTreeOptions{
						OnSelectSession: func(_, _, id string) { d.selectID(id); notify() },
					}, true, notify)
				})
			}, 320, 780, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			const id = "wb-sess-contrast"
			const title = "OLED contrast verification"
			click := func(name string) {
				t.Helper()
				if err := tt.Click(name); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
			}
			if err := tt.Hover(title); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			click("Archive · " + title)
			click("Undo · " + title)
			if d.archives[id].Phase() != undobutton.Idle {
				t.Fatal("second press did not cancel archive")
			}
			before := d.archivedCount()
			click("Archive · " + title)
			tt.Advance(500 * time.Millisecond)
			click("Local build and test CLI")
			if d.selectedID != "wb-sess-cli" || d.archives[id].Phase() != undobutton.Pending {
				t.Fatalf("selection=%q, archive phase=%v", d.selectedID, d.archives[id].Phase())
			}
			tt.Advance(2100 * time.Millisecond)
			tt.Frame()
			if d.archives[id].Phase() != undobutton.Succeeded || !d.archived[id] {
				t.Fatalf("missing accepted archive, phase=%v", d.archives[id].Phase())
			}
			if collapse {
				click("Projects")
			}
			tt.Advance(700 * time.Millisecond)
			tt.Frame()
			if d.archivedCount() != before+1 || d.archivedEntries()[0].ID != id || d.archives[id] != nil {
				t.Fatalf("archive did not settle once, count=%d, phase=%v", d.archivedCount(), d.archives[id].Phase())
			}
			if collapse {
				click("Projects")
			}
			if tt.HasText(title) {
				t.Fatal("archived session still present")
			}
		})
	}
}

func TestNavArchiveAndRestoreInOneTurn(t *testing.T) {
	var d navState
	d.init("en")
	t.Cleanup(d.close)
	changed := ui.NewSignal[uint64](0)
	notify := func() { bumpRev(changed) }
	var post func(func())
	tt := newWorkbenchTester(t, func() {
		post = ui.Current().Post
		list := ui.NewMemo(func() *navListing { changed.Get(); return d.listing() })
		ui.Column().Style(style.Width(320), style.Height(style.Fill)).Children(func() {
			d.renderWorkspaceTree(list, sidebar.WorkspaceTreeOptions{}, false, notify)
		})
	}, 460, 800)
	const title = "OLED contrast verification"
	const id = "wb-sess-contrast"
	if err := tt.Hover(title); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Archive · " + title); err != nil {
		t.Fatal(err)
	}
	previous := d.archives[id]
	if previous.Phase() != undobutton.Pending {
		t.Fatal("failed to start archive")
	}
	post(func() {
		d.archiveSessionByID("en", id)
		d.restoreArchivedSessions([]string{id})
		notify()
	})
	tt.Frame()
	tt.Advance(4 * time.Second)
	tt.Frame()
	if d.archived[id] || d.archives[id].Phase() != undobutton.Idle || previous.Phase() != undobutton.Idle || !tt.HasText(title) {
		t.Fatal("old archive leaked onto restored session")
	}
	if err := tt.Hover(title); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Archive · " + title); err != nil {
		t.Fatal(err)
	}
	if d.archives[id].Phase() != undobutton.Pending {
		t.Fatal("restored row retained stale archive handler")
	}
	tt.SetWindowHidden(true)
	tt.Advance(4 * time.Second)
	if d.archived[id] || d.archives[id].Phase() != undobutton.Idle || tt.Timers() != 0 {
		t.Fatalf("archive survived hidden window, phase=%v timers=%d", d.archives[id].Phase(), tt.Timers())
	}
}
