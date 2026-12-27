package sidebar_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestNavigationPressTarget(t *testing.T) {
	for _, keyboard := range []bool{false, true} {
		for _, command := range []bool{false, true} {
			t.Run(fmt.Sprintf("keyboard=%t/command=%t", keyboard, command), func(t *testing.T) {
				calls := 0
				run := func() { calls++ }
				nodes := []sidebar.SidebarNode{{ID: "same", Label: "Before"}}
				if command {
					nodes[0].OnActivate = run
				}
				var data hostChanges
				tt := testkit.New(t, func() {
					sidebar.Sidebar(nil, func() []sidebar.SidebarNode { data.track(); return nodes }, sidebar.Options{OnSelect: func(string) { calls++ }}).Style(s.Width(240), s.Height(180))
				}, testkit.WithReduceMotion(true)).Tester
				tt.Frame()
				row, ok := tt.AccessByRole(ui.RoleTreeItem, "Before")
				if !ok {
					t.Fatal("missing row")
				}
				p := row.Bounds.Center()
				if keyboard {
					tt.Key(0, ui.KeyTab)
					tt.KeyPress(0, ui.KeySpace)
				} else {
					tt.Press(p, 0)
				}
				nodes[0].Label = "After"
				if command {
					nodes[0].OnActivate = nil
				} else {
					nodes[0].OnActivate = run
				}
				data.publish()
				tt.Frame()
				if keyboard {
					tt.KeyRelease(0, ui.KeySpace)
				} else {
					tt.Release(p)
				}
				if calls != 0 {
					t.Fatalf("stale press fired %d times", calls)
				}
				tt.ClickAt(p)
				if calls != 1 {
					t.Fatal("fresh press lost")
				}
			})
		}
	}
}

func TestNavigationHeadingAccordion(t *testing.T) {
	heading := true
	nodes := []sidebar.SidebarNode{{ID: "h", Heading: true, Open: &heading, Children: []sidebar.SidebarNode{}}, {ID: "b", Label: "Branch", Children: []sidebar.SidebarNode{}}}
	events := ""
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, nodes, sidebar.Options{Accordion: true, OnToggle: func(id string, _ bool) { events += id }}).Style(s.Width(240), s.Height(180))
	}).Tester
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if !heading || events != "b" {
		t.Fatalf("heading=%v events=%s", heading, events)
	}
}

func TestNavigationFiniteHeight(t *testing.T) {
	for _, h := range []float32{float32(math.NaN()), float32(math.Inf(1))} {
		tt := testkit.New(t, func() {
			sidebar.Sidebar(nil, []sidebar.SidebarNode{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, sidebar.Options{TreeGuides: true, GuideRowHeight: h}).Style(s.Width(240), s.Height(180))
		}).Tester
		tt.Frame()
		row, ok := tt.AccessByRole(ui.RoleTreeItem, "B")
		if !ok || row.Bounds.H != 32 {
			t.Errorf("height %g gave %v", h, row.Bounds)
		}
	}
}

func TestNavigationFooterIdentity(t *testing.T) {
	reads, mounts := 0, 0
	show := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		sidebar.NavRail([]sidebar.NavRailItem{}, sidebar.NavRailOptions{Footer: func() { mounts++; ui.Text("Custom") }, FooterItems: func() []sidebar.NavRailItem {
			reads++
			if show.Get() {
				return []sidebar.NavRailItem{{ID: "a", Label: "A"}}
			}
			return nil
		}})
	}).Tester
	tt.Frame()
	show.Set(true)
	tt.Frame()
	show.Set(false)
	tt.Frame()
	if mounts != 1 || reads != 3 {
		t.Fatalf("mounts=%d reads=%d", mounts, reads)
	}
}

func TestNavigationBadgeIdentity(t *testing.T) {
	selected := ui.NewSignal("a")
	b := badge.Item{Count: 23}
	var data hostChanges
	h := testkit.New(t, func() {
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return []sidebar.SidebarNode{{ID: "a", Label: "A", TrailingBadge: &b, Status: "Active"}, {ID: "b", Label: "B"}}
		}, sidebar.Options{SelectedID: selected.Get}).Style(s.Width(320), s.Height(200))
	}, testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()
	before := h.Stats().Made
	selected.Set("b")
	h.Frame()
	if made := h.Stats().Made - before; made != 0 {
		t.Errorf("selection made %d nodes", made)
	}
	b.Count = 42
	data.publish()
	h.Frame()
	if !h.HasText("42") {
		t.Errorf("stale badge %v", h.Texts())
	}
}

func TestNavigationFamilyPress(t *testing.T) {
	var clicks int
	tone := ui.NewSignal(session.Idle)
	h := testkit.New(t, func() {
		sidebar.SessionHoverCardContent(sidebar.SessionHoverCardOptions{Title: prop.Str("Session"), Status: func() sidebar.SessionStatus { return sidebar.SessionStatus{Tone: tone.Get()} }, OnOpenFamily: func() { clicks++ }})
	}, testkit.WithSize(360, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	action, ok := h.AccessByRole(ui.RoleButton, "Open collaboration panel")
	if !ok {
		t.Fatal("missing action")
	}
	p := action.Bounds.Center()
	h.Press(p, 0)
	tone.Set(session.Running)
	h.Frame()
	h.Release(p)
	if clicks != 1 {
		t.Fatalf("clicks=%d", clicks)
	}
}

func TestNavigationIndependentCard(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		var panel ui.Reader[ui.Element]
		show := ui.NewSignal(true)
		clicks := 0
		tt := testkit.New(t, func() {
			ui.Show(show.Get, func() {
				row := ui.ButtonBase().Style(s.Width(180), s.Height(32)).Label("Session")
				o := sidebar.SessionHoverCardOptions{ID: "session", Title: prop.Str("Details"), OpenDelay: -1, OnOpenFamily: func() { clicks++ }}
				if explicit {
					o.WarmDelay = -1
				}
				panel = sidebar.SessionHoverCard(row, o)
			})
		}, testkit.WithSize(900, 640), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()
		tt.MoveTo(ui.Point{X: 40, Y: 14})
		tt.Advance(time.Second)
		action, ok := tt.AccessByRole(ui.RoleButton, "Open collaboration panel")
		if !ok {
			t.Fatal("missing action")
		}
		tt.ClickAt(action.Bounds.Center())
		tt.MoveTo(ui.Point{X: 850, Y: 580})
		tt.Advance(time.Second)
		if clicks != 1 || panel.Peek().Valid() {
			t.Errorf("clicks=%d open=%t", clicks, panel.Peek().Valid())
		}
		tt.MoveTo(ui.Point{X: 40, Y: 14})
		tt.Advance(time.Second)
		if !panel.Peek().Valid() {
			t.Fatal("card did not reopen")
		}
		show.Set(false)
		tt.Frame()
		if panel.Peek() != (ui.Element{}) {
			t.Errorf("explicit=%t retained panel", explicit)
		}
	}
}

func TestNavigationInlineMenu(t *testing.T) {
	var state menu.ActionMenuState
	reads := 0
	q := ui.NewSignal("First")
	h := testkit.New(t, func() {
		sidebar.SessionActionMenu(&state, sidebar.SessionMenuOptions{ObjectID: "s", TriggerLabel: prop.Str("Actions"), CommandMode: true, QueueCommand: func() string { reads++; return q.Get() }, OnAction: func(string, sidebar.SessionMenuActionID) {}}, ui.Element{})
	}, testkit.WithSize(640, 800), testkit.WithReduceMotion(true))
	h.Frame()
	for _, label := range []string{"First", "Second"} {
		before := reads
		q.Set(label)
		h.Frame()
		if reads != before || (label == "First" && reads != 0) {
			t.Errorf("closed reads %d -> %d", before, reads)
		}
		btn, ok := h.AccessNamed("Actions")
		if !ok {
			t.Fatal("missing trigger")
		}
		h.ClickAt(btn.Bounds.Center())
		h.Frame()
		if !state.IsOpen() || !h.HasText(label) {
			t.Fatalf("missing %s in %v", label, h.Texts())
		}
		state.Dismiss()
		h.Frame()
	}
}

func TestNavigationWorkspaceEdges(t *testing.T) {
	projects := makeScaleWorkspace(160)
	scroll := ui.NewScrollState()
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject { data.track(); return projects }, sidebar.WorkspaceTreeOptions{ShowWorktrees: true, Scroll: scroll}).Style(s.Width(340), s.Height(320))
	}, testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	scroll.ScrollTo(0, 2700)
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if scroll.Y() > 8 {
		t.Errorf("home y=%g", scroll.Y())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	end := scroll.Y()
	scroll.ScrollTo(0, 0)
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if scroll.Y() != end || end == 0 {
		t.Errorf("end y=%g want %g", scroll.Y(), end)
	}
}

func TestNavigationGlide(t *testing.T) {
	for _, scenario := range []string{"host", "selection", "pending", "resize"} {
		t.Run(scenario, func(t *testing.T) {
			nodes := makeLongSidebarNodes(3, 12, []bool{true, true, true})
			selected := ui.NewSignal("item-2-5")
			height := ui.NewSignal(float32(220))
			scroll := ui.NewScrollState()
			var state sidebar.State
			tt := testkit.New(t, func() {
				sidebar.Sidebar(&state, nodes, sidebar.Options{Scroll: scroll, SelectedID: selected.Get}).Style(s.Width(260), s.Height(height.Get))
			}, testkit.WithSize(320, 300), testkit.WithReduceMotion(false)).Tester
			tt.Frame()
			state.RevealSelected()
			tt.Frame()
			if scenario == "pending" {
				selected.Set("item-0-1")
				tt.Advance(time.Second)
				if scroll.Y() != 0 {
					t.Fatalf("pending scroll %g", scroll.Y())
				}
				return
			}
			tt.Frame()
			tt.Advance(16 * time.Millisecond)
			if !scroll.Scrolling() {
				t.Fatal("no glide")
			}
			switch scenario {
			case "host":
				tt.Advance(time.Second)
				scroll.ScrollTo(0, 100, ui.Animation{Duration: 500 * time.Millisecond, Ease: ui.Linear})
				tt.Advance(50 * time.Millisecond)
				selected.Set("")
				tt.Advance(time.Second)
				if scroll.Y() != 100 {
					t.Fatalf("host stopped at %g", scroll.Y())
				}
			case "selection":
				selected.Set("item-0-1")
				tt.Frame()
				y := scroll.Y()
				tt.Advance(time.Second)
				if scroll.Y() != y || y == 0 {
					t.Fatalf("continued %g -> %g", y, scroll.Y())
				}
			case "resize":
				height.Set(90)
				tt.Advance(time.Second)
				row, ok := tt.AccessByRole(ui.RoleTreeItem, "Item 2-5")
				if !ok || row.Bounds.H != 34 || row.Bounds.Y < 0 || row.Bounds.Y+34 > 90 {
					t.Fatalf("row=%v", row.Bounds)
				}
			}
		})
	}
}

func TestNavigationExpansion(t *testing.T) {
	for _, scenario := range []string{"move", "remove", "callback"} {
		t.Run(scenario, func(t *testing.T) {
			nodes := []sidebar.SidebarNode{{ID: "1"}, {ID: "2"}, {ID: "3"}, {ID: "4"}, {ID: "a", Label: "A", Children: []sidebar.SidebarNode{{ID: "old", Label: "Old"}, {ID: "new", Label: "New"}}}}
			if scenario == "callback" {
				nodes[4].Children = nodes[4].Children[1:]
				nodes = append(nodes, sidebar.SidebarNode{ID: "b", Label: "B", Expanded: true, Children: []sidebar.SidebarNode{{ID: "other", Label: "Other"}}})
			}
			var data hostChanges
			scroll := ui.NewScrollState()
			tt := testkit.New(t, func() {
				sidebar.Sidebar(nil, func() []sidebar.SidebarNode { data.track(); return nodes }, sidebar.Options{Scroll: scroll, Accordion: scenario != "callback", AnimateChanges: true, OnToggle: func(id string, open bool) {
					if scenario == "callback" && id == "a" && open {
						nodes[4], nodes[5] = nodes[5], nodes[4]
						data.publish()
					}
				}}).Style(s.Width(260), s.Height(212))
			}, testkit.WithSize(320, 320), testkit.WithReduceMotion(false)).Tester
			tt.Frame()
			if err := tt.Click("A"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(50 * time.Millisecond)
			if scenario != "callback" {
				if scenario == "move" {
					nodes[0] = nodes[4].Children[0]
				}
				nodes[4].Children = nodes[4].Children[1:]
				data.publish()
			}
			tt.Advance(time.Second)
			row, ok := tt.AccessByRole(ui.RoleTreeItem, "New")
			parent, found := tt.AccessByRole(ui.RoleTreeItem, "A")
			if !ok || row.Bounds.H != 34 || !found || parent.Bounds.H != 34 {
				t.Fatalf("parent=%v child=%v y=%g", parent.Bounds, row.Bounds, scroll.Y())
			}
		})
	}
}

func TestNavigationBranchFont(t *testing.T) {
	nodes := []sidebar.SidebarNode{{ID: "a", Label: "Branch", Children: []sidebar.SidebarNode{}, OnActivate: func() {}}, {ID: "b", Label: "Branch B", Children: []sidebar.SidebarNode{}}}
	h := testkit.New(t, func() { sidebar.Sidebar(nil, nodes, sidebar.Options{}).Style(s.Width(260), s.Height(180)) }, testkit.WithReduceMotion(true))
	h.Frame()
	if a, b := h.MustFind("Branch"), h.MustFind("Branch B"); a.H != b.H {
		t.Errorf("branch heights %g and %g", a.H, b.H)
	}
}

func TestNavigationPressRefresh(t *testing.T) {
	for _, change := range []string{"label", "disabled", "command", "temporary"} {
		t.Run(change, func(t *testing.T) {
			var data hostChanges
			calls := 0
			nodes := []sidebar.SidebarNode{{ID: "same", Label: "Before"}}
			if change == "command" {
				nodes[0].OnActivate = func() { calls++ }
			}
			tt := testkit.New(t, func() {
				sidebar.Sidebar(nil, func() []sidebar.SidebarNode { data.track(); return nodes }, sidebar.Options{OnSelect: func(string) { calls++ }}).Style(s.Width(240), s.Height(180))
			}, testkit.WithReduceMotion(true)).Tester
			tt.Frame()
			row, ok := tt.AccessByRole(ui.RoleTreeItem, "Before")
			if !ok {
				t.Fatal("missing row")
			}
			p := row.Bounds.Center()
			tt.Press(p, 0)
			want := 0
			switch change {
			case "label":
				nodes[0].Label = "After"
				want = 1
			case "disabled":
				nodes[0].Disabled = true
				data.publish()
				tt.Frame()
				nodes[0].Disabled = false
			case "command":
				nodes[0].OnActivate = func() { calls += 2 }
			case "temporary":
				nodes[0].OnActivate = func() { calls++ }
				data.publish()
				tt.Frame()
				nodes[0].OnActivate = nil
			}
			data.publish()
			tt.Frame()
			tt.Release(p)
			if calls != want {
				t.Fatalf("calls=%d want %d", calls, want)
			}
		})
	}
}
