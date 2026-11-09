package mila

import "testing"

func TestGitHistoryOriginalPagination(t *testing.T) {
	s := NewGitHistory(gitTestRef())
	r, _ := s.Begin(false)
	if r.Limit != 15 {
		t.Fatal("initial limit")
	}
	v := GitHistorySnapshot{Observation: GitObservation{State: "ready", Complete: true}, Commits: []GitCommitEntry{{ID: "root"}, {ID: "merge", Parents: []string{"first", "second"}}}, Next: "cursor"}
	s.Apply(r, v, "")
	d := s.Select("root")
	d.Wrap = true
	r, _ = s.Begin(true)
	if r.Cursor != "cursor" {
		t.Fatal("cursor")
	}
	s.Apply(r, GitHistorySnapshot{}, "failed")
	if s.Selected != "root" || s.Select("root") != d {
		t.Fatal("failed history lost state")
	}
	r, _ = s.Begin(true)
	s.Apply(r, GitHistorySnapshot{Commits: []GitCommitEntry{{ID: "merge"}, {ID: "third"}}}, "")
	if len(s.Snapshot.Commits) != 3 {
		t.Fatal("append overlap")
	}
	r, _ = s.Begin(false)
	s.Close()
	s.Reopen()
	if s.Apply(r, v, "") {
		t.Fatal("late closed response")
	}
	if s.Select("nonexistent") != nil {
		t.Fatal("invented commit")
	}
}
