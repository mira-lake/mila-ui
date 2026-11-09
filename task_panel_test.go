package mila

import "testing"

func TestTaskPanelOriginalOwnerAndStableSelection(t *testing.T) {
	s := TaskPanelState{Ref: TaskPanelRef{Program: "p", Session: "a", Window: "w", Source: "s", Version: "1"}, Selected: TaskRef{Task: "old", Input: "i", Window: "w"}, Limits: [2]int{18, 6}, History: true}
	original := s.Selected
	r := s.Begin("a")
	other := r
	other.Ref.Session = "b"
	if s.Apply(other, [2]TaskPanelGroup{}) {
		t.Fatal("cross-session read")
	}
	g := TaskPanelGroup{Rows: []TaskRow{{ID: "running"}, {ID: "attention"}}, Attention: []string{"attention"}, Total: -1}
	s.Apply(r, [2]TaskPanelGroup{g, {Total: -1}})
	if taskPanelOrdered(g)[0].ID != "attention" || s.Selected != original || s.Limits[0] != 18 || !s.History {
		t.Fatal("update stole retained UI state")
	}
	s.Close()
	if s.Apply(r, [2]TaskPanelGroup{}) {
		t.Fatal("late close")
	}
}
