package mila

import "github.com/egoist/mygo/ui"

// GitCommitEntry describes one stored commit; Parents establishes the comparison.
type GitCommitEntry struct {
	ID, Subject, Author, At string
	Parents                 []string
}
type GitHistorySnapshot struct {
	Observation GitObservation
	Commits     []GitCommitEntry
	Next        string
}
type GitHistoryState struct {
	Ref      RepositoryRef
	Snapshot GitHistorySnapshot
	Selected string
	Scroll   ui.ScrollState
	Readers  map[string]*GitDiffState
	Failure  string
	pending  GitRead
	serial   uint64
	closed   bool
}

func NewGitHistory(ref RepositoryRef) *GitHistoryState {
	return &GitHistoryState{Ref: ref, Readers: make(map[string]*GitDiffState)}
}
func (s *GitHistoryState) Begin(more bool) (GitRead, bool) {
	if s.closed || s.pending.Serial != 0 || (more && s.Snapshot.Next == "") {
		return GitRead{}, false
	}
	s.serial++
	cursor := ""
	if more {
		cursor = s.Snapshot.Next
	}
	r := GitRead{Ref: s.Ref, Kind: "history", Serial: s.serial, Cursor: cursor, Limit: 15}
	s.pending = r
	return r, true
}
func (s *GitHistoryState) Apply(r GitRead, v GitHistorySnapshot, failure string) bool {
	if s.closed || r.Serial == 0 || r != s.pending || r.Ref != s.Ref {
		return false
	}
	s.pending = GitRead{}
	s.Failure = failure
	if failure != "" {
		return true
	}
	if r.Cursor != "" {
		for _, commit := range v.Commits {
			found := false
			for _, old := range s.Snapshot.Commits {
				if commit.ID == old.ID {
					found = true
					break
				}
			}
			if !found {
				s.Snapshot.Commits = append(s.Snapshot.Commits, commit)
			}
		}
		s.Snapshot.Next = v.Next
		s.Snapshot.Observation = v.Observation
	} else {
		s.Snapshot = v
	}
	return true
}
func (s *GitHistoryState) Select(id string) *GitDiffState {
	for _, commit := range s.Snapshot.Commits {
		if commit.ID == id {
			s.Selected = id
			if s.Readers[id] == nil {
				s.Readers[id] = NewGitDiff(s.Ref, GitScope("提交 "+id), id)
			}
			return s.Readers[id]
		}
	}
	return nil
}
func (s *GitHistoryState) Close() {
	s.closed = true
	s.pending = GitRead{}
	for _, r := range s.Readers {
		r.Close()
	}
}
func (s *GitHistoryState) Reopen() {
	s.closed = false
	for _, r := range s.Readers {
		r.Reopen()
	}
}

type GitHistoryOptions struct {
	Read func(GitRead)
	// Select asks the host for this commit's file list, never a branch checkout.
	Select  func(RepositoryRef, GitCommitEntry)
	Explain func(GitAssistance)
	Diff    GitDiffOptions
}

func GitHistory(c *ui.Context, s *GitHistoryState, o GitHistoryOptions) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Children(func() {
		gitObservation(c, s.Snapshot.Observation, s.Failure)
		ActionGroup(c).Children(func() {
			for _, more := range []bool{false, true} {
				label := "读取最近15条"
				if more {
					label = "更多提交"
				}
				gitButton(c, label, label, o.Read == nil || s.pending.Serial != 0 || (more && s.Snapshot.Next == ""), func() {
					if r, ok := s.Begin(more); ok {
						o.Read(r)
					}
				})
			}
		})
		c.Key("git-history-list")
		ui.Scroll(c).TrackScroll(&s.Scroll).Height(200).FillWidth().MinWidth(0).Children(func() {
			for _, commit := range s.Snapshot.Commits {
				gitButton(c, "git-history-"+commit.ID, commit.Subject, false, func() {
					s.Select(commit.ID)
					if o.Select != nil {
						o.Select(s.Ref, commit)
					}
				})
				ui.Text(c, commit.ID+" · "+commit.Author+" · "+commit.At).FontSize(FontCaption).Selectable()
			}
		})
		for _, commit := range s.Snapshot.Commits {
			if commit.ID != s.Selected {
				continue
			}
			comparison := "根提交 · 与空树比较"
			if len(commit.Parents) > 0 {
				comparison = "与第一父提交比较：" + commit.Parents[0]
			}
			if len(commit.Parents) > 1 {
				comparison = "合并提交 · " + comparison
			}
			ui.Text(c, comparison).Selectable()
			services := c.Services()
			ActionGroup(c).Children(func() {
				gitButton(c, "git-copy-id", "复制提交编号", false, func() { services.WriteClipboard(commit.ID) })
				gitButton(c, "git-explain", "解释这次提交", o.Explain == nil, func() {
					p := NewGitPanel(s.Ref)
					p.Scope = GitScope("提交 " + commit.ID)
					o.Explain(p.Assistance("解释这次提交", commit.ID))
				})
			})
			if reader := s.Readers[commit.ID]; reader != nil {
				GitDiff(c, reader, o.Diff)
			}
		}
	})
}
