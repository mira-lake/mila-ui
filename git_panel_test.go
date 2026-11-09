package mila

import "testing"

func gitTestRef() RepositoryRef {
	return RepositoryRef{Server: "server", Session: "session", Root: "/repo", Window: "window", Source: "source", Version: "1"}
}
func gitTestSnapshot() GitSnapshot {
	return GitSnapshot{Observation: GitObservation{State: "ready", Complete: true}, Branch: "main", Head: "head", Upstream: "origin/main", Files: []GitFile{{ID: "a", Path: "a", Staged: true, Unstaged: true}}, Remotes: []GitRemote{{Name: "origin"}}, Capabilities: []GitAction{GitStage, GitUnstage, GitCommit, GitFetch, GitPull, GitPush}}
}
func TestGitPanelOriginalReads(t *testing.T) {
	s := NewGitPanel(gitTestRef())
	a := s.BeginRead()
	b := s.BeginRead()
	if s.Apply(a, gitTestSnapshot(), "") {
		t.Fatal("superseded")
	}
	if !s.Apply(b, gitTestSnapshot(), "") {
		t.Fatal("current")
	}
	s.Selected = "a"
	s.Message = "own draft"
	r := s.BeginRead()
	if !s.Apply(r, GitSnapshot{}, "failure") || len(s.Snapshot.Files) != 1 || s.Message != "own draft" || s.Selected != "a" {
		t.Fatal("failed refresh lost state")
	}
	r = s.BeginRead()
	s.SetScope(GitStaged)
	if s.Apply(r, gitTestSnapshot(), "") {
		t.Fatal("scope leak")
	}
	for _, mutate := range []func(*RepositoryRef){func(r *RepositoryRef) { r.Server = "x" }, func(r *RepositoryRef) { r.Session = "x" }, func(r *RepositoryRef) { r.Root = "x" }, func(r *RepositoryRef) { r.Window = "x" }, func(r *RepositoryRef) { r.Source = "x" }, func(r *RepositoryRef) { r.Version = "x" }} {
		r = s.BeginRead()
		mutate(&r.Ref)
		if s.Apply(r, gitTestSnapshot(), "") {
			t.Fatal("identity leak")
		}
	}
	s.Close()
	if s.Apply(s.pending, gitTestSnapshot(), "") {
		t.Fatal("closed")
	}
}
func TestGitOperationsFreezeUnknown(t *testing.T) {
	s := NewGitPanel(gitTestRef())
	r := s.BeginRead()
	s.Apply(r, gitTestSnapshot(), "")
	s.Message = "original"
	files := append([]GitFile(nil), s.Snapshot.Files...)
	i, ok := s.Begin(GitStage, files)
	if !ok {
		t.Fatal("begin")
	}
	files[0].Path = "new"
	s.Selected = "other"
	s.Message = "newer"
	if i.Files[0].Path != "a" {
		t.Fatal("membership changed")
	}
	if _, ok = s.Begin(GitCommit, nil); ok {
		t.Fatal("double write")
	}
	s.ApplyOperation(i, "unknown", "")
	if _, ok = s.Begin(GitStage, s.Snapshot.Files); ok {
		t.Fatal("unknown retried")
	}
	if !s.ApplyOperation(i, "failed", "") {
		t.Fatal("original reconcile")
	}
	if s.Message != "newer" {
		t.Fatal("new draft lost")
	}
	if _, ok = s.Begin(GitStage, []GitFile{{ID: "outsider"}}); ok {
		t.Fatal("hidden membership")
	}
	refresh := s.BeginRead()
	s.Apply(refresh, gitTestSnapshot(), "")
	i, ok = s.Begin(GitCommit, nil)
	if !ok || len(i.Files) != 0 || i.Message != "newer" {
		t.Fatal("commit staging")
	}
	if s.Assistance("explain", "commit").Ref != s.Ref {
		t.Fatal("assistance target")
	}
}
func TestGitEmptyPartialUnknown(t *testing.T) {
	s := NewGitPanel(gitTestRef())
	if s.Can(GitStage) {
		t.Fatal("unknown actionable")
	}
	r := s.BeginRead()
	v := gitTestSnapshot()
	v.Observation.Complete = false
	s.Apply(r, v, "")
	if _, ok := s.Begin(GitStage, v.Files); !ok {
		t.Fatal("explicit loaded members should work in partial list")
	}
}

func TestGitBranchRemoteAndDraftTargets(t *testing.T) {
	s := NewGitPanel(gitTestRef())
	v := gitTestSnapshot()
	v.Branches = []GitBranch{{Name: "topic", CanSwitch: true}}
	v.Capabilities = append(v.Capabilities, GitCreateBranch, GitSwitchBranch)
	for _, action := range []GitAction{GitFetch, GitPull, GitPush, GitCreateBranch, GitSwitchBranch} {
		r := s.BeginRead()
		s.Apply(r, v, "")
		s.Remote = "origin"
		s.NewBranch = "topic"
		i, ok := s.Begin(action, nil)
		if !ok {
			t.Fatalf("%s unavailable", action)
		}
		if i.Upstream != "origin/main" || i.Head != "head" || i.Ref != s.Ref {
			t.Fatal("target lost")
		}
		s.Remote = "another"
		if i.Remote != "origin" || s.Snapshot.Upstream != "origin/main" {
			t.Fatal("fetch changed upstream")
		}
		s.ApplyOperation(i, "success", "")
		if s.Can(action) {
			t.Fatal("post-write observation should refresh")
		}
	}
}
