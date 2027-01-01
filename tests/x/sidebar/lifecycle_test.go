package sidebar_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestWorkspaceTreeCaptureAndSourceReplacement(t *testing.T) {
	for _, secondary := range []int{1, 2} {
		t.Run(fmt.Sprint(secondary), func(t *testing.T) {
			projects := []sidebar.WorkspaceProject{{ID: "p", Label: "Project", Expanded: true, Sessions: []sidebar.WorkspaceSession{{ID: "a", Title: "First", Status: sidebar.SessionStatus{Tone: session.Idle}}, {ID: "b", Title: "Last", Status: sidebar.SessionStatus{Tone: session.Idle}}}}}
			var data hostChanges
			var selected, reordered int
			owner := "one"
			tt := testkit.New(t, func() {
				ui.DynamicOn(func() string { data.track(); return owner }, func(_ string) {
					sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
						data.track()
						return projects
					}, sidebar.WorkspaceTreeOptions{ShowWorktrees: true,
						OnSelectSession:  func(string, string, string) { selected++ },
						OnReorderSession: func(string, string, string, int) { reordered++ },
					}).Style(s.Width(290), s.Height(520))
				})
			}, testkit.WithoutTheme(), testkit.WithSize(320, 560)).Tester
			center := func(label string) ui.Point {
				b := treeItemBoundsByPrefix(t, tt, label)
				return ui.Point{X: b.X + 50, Y: b.Y + b.H/2}
			}
			a, b := center("First"), center("Last")
			tt.Press(a, 0)
			tt.PressButton(b, secondary, 1)
			tt.Release(b)
			tt.ReleaseButton(b, secondary)
			tt.MoveTo(ui.Point{})
			tt.Frame()
			if selected != 0 || reordered != 0 || tt.Timers() != 0 {
				t.Fatalf("capture transfer leaked a click or a timer: %d, %d, %d", selected, reordered, tt.Timers())
			}
			tt.Press(a, 0)
			tt.MoveTo(b)
			owner = "two"
			data.publish()
			tt.Frame()
			tt.Release(b)
			tt.MoveTo(ui.Point{})
			tt.Advance(300 * time.Millisecond)
			if selected != 0 || reordered != 0 || tt.Timers() != 0 {
				t.Fatalf("old gesture reached the new owner: %d, %d, %d", selected, reordered, tt.Timers())
			}
			tt.ClickAt(b)
			if selected != 1 || reordered != 0 {
				t.Fatalf("new owner missed a fresh click: %d, %d", selected, reordered)
			}
		})
	}
}

func TestWorkspaceVirtualRowsStayBoundToTheirOriginalSession(t *testing.T) {
	sessions := make([]sidebar.WorkspaceSession, 2000)
	for i := range sessions {
		sessions[i] = sidebar.WorkspaceSession{ID: fmt.Sprintf("item-%04d", i), Title: fmt.Sprintf("Task %04d", i), Status: sidebar.SessionStatus{Tone: session.Idle}}
	}
	projects := []sidebar.WorkspaceProject{{ID: "p", Label: "Project", Expanded: true, Sessions: sessions}}
	var data hostChanges
	scroll := ui.NewScrollState()
	live := map[string]ui.Element{}
	allocations := 0
	reads := 0
	selected := ""
	var ws sidebar.WorkspaceState
	ws.Reveal(sidebar.WorkspaceTarget{SessionID: "item-0001"})
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(&ws, func() []sidebar.WorkspaceProject {
			data.track()
			reads++
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Scroll: scroll, SelectedID: func() string { data.track(); return selected },
			AnimateChanges: true, RevealHighlight: prop.True,
			OnSelectSession: func(_, _, id string) { selected = id; data.refresh() },
			OnSessionRow: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, session sidebar.WorkspaceSession, row ui.Element) {
				allocations++
				id := session.ID
				live[id] = row
				ui.OnCleanup(func() {
					if live[id] == row {
						delete(live, id)
					}
				})
			},
		}).Style(s.Width(290), s.Height(250))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 300)).Tester
	tt.Frame()
	before := live["item-0001"]
	if !before.Valid() || len(live) > 48 {
		t.Fatalf("initial range has %d rows and target valid=%v", len(live), before.Valid())
	}
	oldMounts, oldReads := allocations, reads
	tt.Advance(900 * time.Millisecond)
	if allocations != oldMounts || reads != oldReads || live["item-0001"] != before {
		t.Fatalf("an animation rebuilt the data or the rows: reads %d -> %d, mounts %d -> %d", oldReads, reads, oldMounts, allocations)
	}
	scroll.ScrollTo(0, 30)
	tt.Frame()
	tt.Frame()
	if reads != oldReads || live["item-0001"] != before {
		t.Fatal("scroll remounted the retained row or read the host collection")
	}
	scroll.ScrollTo(0, scroll.MaxY())
	tt.Frame()
	tt.Frame()
	if before.Valid() || len(live) > 48 || reads != oldReads {
		t.Fatalf("scrolled-out identity retained or data reloaded: valid=%v rows=%d reads=%d", before.Valid(), len(live), reads)
	}
	last := treeItemBoundsByPrefix(t, tt, "Task 1999")
	tt.ClickAt(ui.Point{X: last.X + 50, Y: last.Y + last.H/2})
	if selected != "item-1999" {
		t.Fatalf("recycled row selected %q", selected)
	}
}

func TestArchivePendingRestoreDoesNotFollowReusedIDs(t *testing.T) {
	entries := []sidebar.ArchivedSession{{ID: "row", Title: "Archived", ProjectID: "p", ProjectLabel: "Project"}}
	owner := "one"
	states := map[string]*sidebar.ArchivedSessionsState{"one": {}, "two": {}}
	t.Cleanup(func() {
		states["one"].Close()
		states["two"].Close()
	})
	var data hostChanges
	var callbacks []string
	tt := testkit.New(t, func() {
		ui.DynamicOn(func() string { data.track(); return owner }, func(id string) {
			sidebar.ArchivedSessionsView(states[id], func() []sidebar.ArchivedSession {
				data.track()
				return entries
			}, sidebar.ArchivedSessionsOptions{
				RestoreUndo: 300 * time.Millisecond,
				OnRestore:   func(_ []string, complete func(error)) { callbacks = append(callbacks, id); complete(nil) },
			})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(1000, 600)).Tester
	if err := tt.Click("恢复"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(60 * time.Millisecond)
	// Retiring source "one" via DismissTransient cancels its pending countdown
	// before switching to source "two" with the same row ID.
	states["one"].DismissTransient()
	owner = "two"
	data.publish()
	tt.Frame()
	tt.Advance(time.Second)
	if len(callbacks) != 0 || tt.Timers() != 0 {
		t.Fatalf("retired restore reached a reused ID: %v timers=%d", callbacks, tt.Timers())
	}
	if err := tt.Click("恢复"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if len(callbacks) != 1 || callbacks[0] != "two" {
		t.Fatalf("new source restore = %v", callbacks)
	}
	// Switching views without dismissing source "two" keeps "two" isolated from "one":
	// "one" starts Idle and never receives "two"'s pending commit.
	tt.Advance(700 * time.Millisecond)
	if err := tt.Click("恢复"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(60 * time.Millisecond)
	owner = "one"
	data.publish()
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !slices.Equal(callbacks, []string{"two", "two"}) {
		t.Fatalf("unmounted source two bled into source one: %v", callbacks)
	}
	tt.Advance(700 * time.Millisecond)
}
