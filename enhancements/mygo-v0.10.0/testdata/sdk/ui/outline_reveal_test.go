package ui

import (
	"fmt"
	"testing"
	"time"
)

func TestOutlineExpansionInputCallback(t *testing.T) {
	selected := 0
	events := []string{}
	s := OutlineState[string]{List: ListState{Selected: &selected}, OnOpenChange: func(id string, open bool) { events = append(events, fmt.Sprint(id, ":", open)) }}
	children := func(id string) []string {
		if id == "a" {
			return []string{"child"}
		}
		return nil
	}
	tt := coreNewTester(func(c *context) {
		coreOutlineTable(c, &s, []TableColumn{{Title: "Name"}}, []string{"a", "z"}, children, func(id string, col int) { coreText(c, id) }).Fill()
	}, 300, 200)
	tt.Click("a")
	tt.Key(0, KeyRight)
	if len(events) != 1 || events[0] != "a:true" {
		t.Fatalf("missing native expansion event: %v", events)
	}
	tt.Frame()
	tt.Frame()
	if len(events) != 1 {
		t.Fatal("rendering repeated event")
	}
	tt.Key(0, KeyLeft)
	if len(events) != 2 || events[1] != "a:false" {
		t.Fatalf("missing collapse event: %v", events)
	}
}

func TestOutlineRowRevealGhostsAndScrollCancellation(t *testing.T) {
	selected := 0
	s := OutlineState[string]{List: ListState{Selected: &selected, ReorderAnimation: &Snappy, RevealRows: true, KeepOffset: true}}
	children := func(id string) []string {
		if id == "a" {
			return []string{"a1", "a2"}
		}
		return nil
	}
	nodes := map[string]*node{}
	tt, now := clockTester(func(c *context) {
		coreOutlineTable(c, &s, []TableColumn{{Title: "Name"}}, []string{"a", "z"}, children, func(id string, col int) {
			for n := c.parent; n != nil; n = n.parent {
				if n.listRow {
					nodes[id] = n
					break
				}
			}
			coreText(c, id)
		}).Fill()
	}, 300, 200)
	tt.Click("a")
	tt.Key(0, KeyRight)
	*now = now.Add(60 * time.Millisecond)
	tt.Frame()
	if r := tt.rt.trans[nodes["a1"].id]; r == nil || r.t.Enter == nil {
		t.Fatal("new child has no reveal transition")
	}
	tt.Key(0, KeyDown)
	bounds := nodes["a"].Bounds()
	tt.ClickAt(bounds.X+18, bounds.Y+16)
	if s.Open.Has("a") || selected != 0 {
		t.Fatal("collapse failed to return current row to ancestor")
	}
	ghosts := 0
	for _, r := range tt.rt.trans {
		if r.ghost != nil {
			ghosts++
		}
	}
	if ghosts == 0 {
		t.Fatal("removed children have no exit copies")
	}
	s.List.ReorderAnimation, s.List.RevealRows = nil, false
	tt.Frame()
	for _, r := range tt.rt.trans {
		if r.ghost != nil {
			t.Fatal("disabling motion kept an already departing row")
		}
	}
	*now = now.Add(time.Second)
	tt.Frame()
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("reveal failed to settle")
	}
	// Virtual materialization from scrolling must never create exit trails.
	state := ListState{ReorderAnimation: &Snappy, RevealRows: true, KeepOffset: true, Key: func(i int) any { return i }}
	view, clock := clockTester(func(c *context) {
		coreTable(c, &state, []TableColumn{{Title: "N"}}, 1000, func(i, col int) { coreText(c, fmt.Sprint(i)).Height(30) }).Fill()
	}, 300, 200)
	state.ScrollTo(500, Start)
	view.Frame()
	for _, r := range view.rt.trans {
		if r.ghost != nil {
			t.Fatal("scroll left an exit copy")
		}
	}
	*clock = clock.Add(time.Second)
	view.Frame()
	state.RevealRows = false
	state.ReorderAnimation = nil
	view.Frame()
	for _, r := range view.rt.trans {
		if r.ghost != nil {
			t.Fatal("reduced row motion retained a copy")
		}
	}
}

func TestOutlineScrollCancelsAlreadyDepartingRows(t *testing.T) {
	s := OutlineState[string]{List: ListState{ReorderAnimation: &Snappy, RevealRows: true, KeepOffset: true}}
	s.Open.Add("a")
	children := func(id string) []string {
		if id == "a" {
			return []string{"a1", "a2", "a3", "a4", "a5", "a6"}
		}
		return nil
	}
	tt, _ := clockTester(func(c *context) {
		coreOutlineTable(c, &s, []TableColumn{{Title: "Name"}}, []string{"a", "z", "z1", "z2", "z3", "z4", "z5"}, children, func(id string, col int) { coreText(c, id).Height(30) }).Fill()
	}, 300, 200)
	s.Open.Remove("a")
	tt.Frame()
	ghost := false
	for _, r := range tt.rt.trans {
		ghost = ghost || r.ghost != nil
	}
	if !ghost {
		t.Fatal("test requires an active departing row")
	}
	s.List.ScrollToEnd()
	tt.Frame()
	for _, r := range tt.rt.trans {
		if r.ghost != nil {
			t.Fatal("scrolling retained a departing row")
		}
	}
}
