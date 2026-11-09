package mila

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"
)

// RepositoryRef identifies one observed repository in its original UI owner.
// Changing any member requires a different retained state; never retarget replies.
type RepositoryRef struct{ Server, Session, Root, Window, Source, Version string }
type GitScope string

const (
	GitUncommitted GitScope = "未提交 · HEAD → 工作目录（含未跟踪）"
	GitUnstaged    GitScope = "未暂存 · 暂存区 → 工作目录（含未跟踪）"
	GitStaged      GitScope = "已暂存 · HEAD → 暂存区"
)

// GitObservation distinguishes an unknown listing from a successfully empty one.
type GitObservation struct {
	State, At, Detail string
	Complete          bool
}
type GitFile struct {
	ID, Path, OldPath, Status, Statistics string
	Staged, Unstaged, Conflict            bool
}
type GitBranch struct {
	Name, Detail string
	CanSwitch    bool
}
type GitRemote struct{ Name, Detail string }
type GitSnapshot struct {
	Observation                      GitObservation
	Branch, Upstream, Tracking, Head string
	NoRepository, Unborn             bool
	Files                            []GitFile
	Branches                         []GitBranch
	Remotes                          []GitRemote
	StagedCount                      string // supplied independently of the loaded file page
	Capabilities                     []GitAction
}
type GitAction string

const (
	GitStage        GitAction = "暂存剩余改动"
	GitUnstage      GitAction = "取消暂存"
	GitCommit       GitAction = "仅提交暂存区"
	GitCreateBranch GitAction = "创建分支"
	GitSwitchBranch GitAction = "切换分支"
	GitFetch        GitAction = "获取远端"
	GitPull         GitAction = "仅快进拉取"
	GitPush         GitAction = "普通推送"
)

// GitRead is a frozen read request. List and body requests have independent clocks.
type GitRead struct {
	Ref                        RepositoryRef
	Scope                      GitScope
	Serial                     uint64
	Kind, File, Commit, Cursor string
	Limit                      int
}

// GitIntent is an original operation, including frozen file membership and message.
// Unknown is reconciled with this exact value; never resend it as a new write.
type GitIntent struct {
	Ref                                     RepositoryRef
	Scope                                   GitScope
	Number                                  uint64
	Action                                  GitAction
	Branch, Remote, Upstream, Head, Message string
	Files                                   []GitFile
}
type GitOperation struct {
	Intent         GitIntent
	Status, Detail string
}

// GitAssistance replaces only the original session's main body when the host
// explicitly handles it. Attachments remain untouched; this never sends a model request.
type GitAssistance struct {
	Ref                RepositoryRef
	Scope              GitScope
	Kind, Commit, Body string
}
type GitPanelState struct {
	needsRefresh                                             bool
	Ref                                                      RepositoryRef
	Scope                                                    GitScope
	Snapshot                                                 GitSnapshot
	Query, BranchQuery, NewBranch, Remote, Selected, Message string
	Scroll                                                   ui.ScrollState
	Operation                                                GitOperation
	Failure                                                  string
	pending                                                  GitRead
	serial, operationSerial                                  uint64
	closed                                                   bool
	BranchesOpen                                             bool
}

func NewGitPanel(ref RepositoryRef) *GitPanelState {
	return &GitPanelState{Ref: ref, Scope: GitUncommitted}
}
func (s *GitPanelState) BeginRead() GitRead {
	s.serial++
	s.pending = GitRead{Ref: s.Ref, Scope: s.Scope, Serial: s.serial, Kind: "files"}
	return s.pending
}
func (s *GitPanelState) Apply(r GitRead, v GitSnapshot, failure string) bool {
	if s.closed || r != s.pending || r.Serial == 0 || r.Ref != s.Ref || r.Scope != s.Scope {
		return false
	}
	s.pending = GitRead{}
	s.Failure = failure
	if failure == "" {
		s.Snapshot = v
		s.needsRefresh = false
	}
	return true
}
func (s *GitPanelState) SetScope(scope GitScope) {
	if scope != s.Scope {
		s.Scope = scope
		s.Snapshot = GitSnapshot{}
		s.pending = GitRead{}
		s.Selected = ""
		s.Failure = ""
	}
}
func (s *GitPanelState) Close()  { s.closed = true; s.pending = GitRead{} }
func (s *GitPanelState) Reopen() { s.closed = false }
func (s *GitPanelState) busy() bool {
	return s.Operation.Status == "running" || s.Operation.Status == "unknown"
}
func (s *GitPanelState) Can(action GitAction) bool {
	if s.closed || s.needsRefresh || s.busy() || s.Snapshot.NoRepository || s.Snapshot.Observation.State != "ready" || s.Failure != "" || s.pending.Serial != 0 {
		return false
	}
	for _, a := range s.Snapshot.Capabilities {
		if a == action {
			return true
		}
	}
	return false
}

// Begin validates action availability and captures target membership before dispatch.
func (s *GitPanelState) Begin(action GitAction, files []GitFile) (GitIntent, bool) {
	if !s.Can(action) {
		return GitIntent{}, false
	}
	if action == GitStage || action == GitUnstage {
		if len(files) == 0 {
			return GitIntent{}, false
		}
		for _, f := range files {
			found := false
			for _, known := range s.Snapshot.Files {
				if f == known {
					found = true
					break
				}
			}
			if !found || (action == GitStage && !f.Unstaged) || (action == GitUnstage && !f.Staged) {
				return GitIntent{}, false
			}
		}
	}
	if action == GitCommit && strings.TrimSpace(s.Message) == "" {
		return GitIntent{}, false
	}
	if action == GitCreateBranch && strings.TrimSpace(s.NewBranch) == "" {
		return GitIntent{}, false
	}
	if action == GitSwitchBranch {
		found := false
		for _, b := range s.Snapshot.Branches {
			if b.Name == s.NewBranch && b.CanSwitch {
				found = true
			}
		}
		if !found {
			return GitIntent{}, false
		}
	}
	if action == GitFetch {
		found := false
		for _, r := range s.Snapshot.Remotes {
			if r.Name == s.Remote {
				found = true
			}
		}
		if !found {
			return GitIntent{}, false
		}
	}
	if (action == GitPull || action == GitPush) && s.Snapshot.Upstream == "" {
		return GitIntent{}, false
	}
	s.operationSerial++
	i := GitIntent{Ref: s.Ref, Scope: s.Scope, Number: s.operationSerial, Action: action, Branch: s.Snapshot.Branch, Remote: s.Remote, Upstream: s.Snapshot.Upstream, Head: s.Snapshot.Head, Message: s.Message, Files: append([]GitFile(nil), files...)}
	if action == GitCreateBranch || action == GitSwitchBranch {
		i.Branch = s.NewBranch
	}
	s.Operation = GitOperation{Intent: i, Status: "running"}
	return i, true
}
func (s *GitPanelState) ApplyOperation(i GitIntent, status, detail string) bool {
	old := s.Operation.Intent
	if i.Ref != s.Ref || i.Number == 0 || i.Number != old.Number || i.Action != old.Action || !s.busy() {
		return false
	}
	if status != "success" && status != "failed" && status != "unknown" {
		return false
	}
	if status == "failed" || status == "success" {
		s.needsRefresh = true
	}
	s.Operation.Status = status
	s.Operation.Detail = detail
	return true
}

// Assistance captures the repository, comparison and commit in an editable request.
func (s *GitPanelState) Assistance(kind, commit string) GitAssistance {
	return GitAssistance{Ref: s.Ref, Scope: s.Scope, Kind: kind, Commit: commit, Body: fmt.Sprintf("%s\n服务器：%s\n仓库：%s\n分支：%s\n范围：%s\n版本：%s\n提交：%s", kind, s.Ref.Server, s.Ref.Root, s.Snapshot.Branch, s.Scope, s.Ref.Version, commit)}
}

type GitPanelOptions struct {
	Read      func(GitRead)
	Execute   func(GitIntent)
	Reconcile func(GitIntent)
	Select    func(GitFile)
	Assist    func(GitAssistance)
}

func gitButton(c *ui.Context, key, label string, disabled bool, fn func()) {
	c.Key(key)
	StyleButton(c, ui.Button(c, label), ButtonStyle{Size: Small, Disabled: disabled}).OnClick(func() {
		if fn != nil {
			fn()
		}
	})
}
func gitObservation(c *ui.Context, o GitObservation, failure string) {
	label := o.State
	if label == "" {
		label = "尚未读取"
	}
	if !o.Complete && o.State == "ready" {
		label += " · 部分／截断"
	}
	ui.Text(c, label+" · "+o.At+" "+o.Detail).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
	if failure != "" {
		ui.Text(c, failure+" · 保留上次观察").TextColor(c.Theme().Danger)
	}
}

// GitPanel renders only UI. Retain one state per repository/window and never do
// repository I/O in View. Publish asynchronous results through its Window.Update.
func GitPanel(c *ui.Context, s *GitPanelState, o GitPanelOptions) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Children(func() {
		ui.Text(c, s.Ref.Root).FontSize(FontSection).FontWeight(600).Selectable()
		ui.Text(c, s.Ref.Server+" · "+s.Snapshot.Branch+" · "+s.Snapshot.Upstream).Selectable()
		gitObservation(c, s.Snapshot.Observation, s.Failure)
		if s.needsRefresh {
			ui.Text(c, "操作已返回 · 请刷新仓库观察后再操作").FontSize(FontCaption)
		}
		if s.Snapshot.NoRepository {
			ui.Text(c, "此目录不是仓库")
			return
		}
		if s.Snapshot.Unborn {
			ui.Text(c, "尚无首提交 · HEAD基线使用空树")
		}
		ui.Text(c, s.Snapshot.Tracking).FontSize(FontCaption)
		ActionGroup(c).Children(func() {
			gitButton(c, "git-refresh", "刷新观察", o.Read == nil || s.pending.Serial != 0, func() { o.Read(s.BeginRead()) })
			for _, scope := range []GitScope{GitUncommitted, GitUnstaged, GitStaged} {
				gitButton(c, "git-scope-"+string(scope), string(scope), false, func() {
					s.SetScope(scope)
					if o.Read != nil {
						o.Read(s.BeginRead())
					}
				})
			}
		})
		c.Key("git-path-query")
		StyleInput(c, ui.TextInput(c, &s.Query).Placeholder("搜索已载文件路径")).Label("搜索已载文件路径")
		c.Key("git-files")
		ui.Scroll(c).TrackScroll(&s.Scroll).Height(180).FillWidth().MinWidth(0).Children(func() {
			for _, f := range s.Snapshot.Files {
				if !strings.Contains(strings.ToLower(f.Path+" "+f.OldPath), strings.ToLower(s.Query)) {
					continue
				}
				c.Key(f.ID)
				ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceInline).Children(func() {
					label := f.Path
					if f.OldPath != "" {
						label = f.OldPath + " → " + f.Path
					}
					if s.Selected == f.ID {
						label = "● " + label
					}
					gitButton(c, "git-file-"+f.ID, label, false, func() {
						s.Selected = f.ID
						if o.Select != nil {
							o.Select(f)
						}
					})
					ui.Text(c, f.Status+" · "+f.Statistics).FontSize(FontCaption)
					ActionGroup(c).Children(func() {
						for _, a := range []GitAction{GitStage, GitUnstage} {
							a := a
							gitButton(c, string(a)+f.ID, string(a), o.Execute == nil || !s.Can(a) || (a == GitStage && !f.Unstaged) || (a == GitUnstage && !f.Staged), func() {
								if i, ok := s.Begin(a, []GitFile{f}); ok {
									o.Execute(i)
								}
							})
						}
					})
				})
			}
			if len(s.Snapshot.Files) == 0 && s.Snapshot.Observation.State == "ready" && s.Snapshot.Observation.Complete {
				ui.Text(c, "此范围无改动")
			}
		})
		ui.Text(c, "已暂存："+s.Snapshot.StagedCount+" · 提交仅包含暂存区").FontSize(FontCaption)
		c.Key("git-message")
		StyleInput(c, ui.TextArea(c, &s.Message).Placeholder("本仓库提交说明")).Height(80).Label("本仓库提交说明")
		ActionGroup(c).Children(func() {
			gitButton(c, "git-commit", string(GitCommit), o.Execute == nil || !s.Can(GitCommit) || strings.TrimSpace(s.Message) == "", func() {
				if i, ok := s.Begin(GitCommit, nil); ok {
					o.Execute(i)
				}
			})
			for _, kind := range []string{"提交协助", "起草提交说明", "冲突帮助"} {
				gitButton(c, "git-assist-"+kind, kind, o.Assist == nil, func() { o.Assist(s.Assistance(kind, "")) })
			}
		})
		c.Key("git-branches")
		ui.Collapsible(c, "分支与远端", &s.BranchesOpen, func() {
			c.Key("git-branch-query")
			StyleInput(c, ui.TextInput(c, &s.BranchQuery)).Label("搜索已载分支")
			for _, b := range s.Snapshot.Branches {
				if strings.Contains(strings.ToLower(b.Name), strings.ToLower(s.BranchQuery)) {
					gitButton(c, "git-branch-"+b.Name, b.Name+" "+b.Detail, false, func() { s.NewBranch = b.Name })
				}
			}
			c.Key("git-new-branch")
			StyleInput(c, ui.TextInput(c, &s.NewBranch)).Label("目标分支")
			for _, r := range s.Snapshot.Remotes {
				gitButton(c, "git-remote-"+r.Name, r.Name+" "+r.Detail, false, func() { s.Remote = r.Name })
			}
			ui.Text(c, "获取远端："+s.Remote+" · 拉取／推送沿原上游 "+s.Snapshot.Upstream).FontSize(FontCaption)
			ActionGroup(c).Children(func() {
				for _, a := range []GitAction{GitCreateBranch, GitSwitchBranch, GitFetch, GitPull, GitPush} {
					gitButton(c, "git-op-"+string(a), string(a), o.Execute == nil || !s.Can(a), func() {
						if i, ok := s.Begin(a, nil); ok {
							o.Execute(i)
						}
					})
				}
			})
		})
		if s.Operation.Status != "" {
			ui.Text(c, string(s.Operation.Intent.Action)+" · "+s.Operation.Status+" · "+s.Operation.Detail)
			if s.Operation.Status == "unknown" {
				gitButton(c, "git-reconcile", "核对原操作", o.Reconcile == nil, func() { o.Reconcile(s.Operation.Intent) })
			}
		}
	})
}
