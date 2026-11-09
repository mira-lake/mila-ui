package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type gitPanelDemo struct {
	InputEpoch  [2]uint64
	States      [2]*mila.GitPanelState
	Target      int
	Reads       []mila.GitRead
	Writes      []mila.GitIntent
	Inputs      [2]string
	Attachments []string
	Last        string
}

func gitDemoRef(n int) mila.RepositoryRef {
	if n == 0 {
		return mila.RepositoryRef{Server: "合成服务器A", Session: "session-A", Root: "/sample/repository-A", Window: "gallery-A", Source: "synthetic", Version: "v1"}
	}
	return mila.RepositoryRef{Server: "合成服务器B", Session: "session-B", Root: "/sample/repository-B", Window: "gallery-A", Source: "synthetic", Version: "v1"}
}
func gitDemoSnapshot() mila.GitSnapshot {
	return mila.GitSnapshot{
		Observation: mila.GitObservation{State: "ready", At: "合成观察 10:30", Complete: true}, Branch: "main", Head: "synthetic-head", Upstream: "origin/main", Tracking: "本地追踪：领先1 / 落后0 · 非实时远端", StagedCount: "1",
		Files: []mila.GitFile{{ID: "code", Path: "src/中文 空格/long-file-name-example.go", Status: "部分暂存 · 追加仅剩余", Statistics: "+4 −2", Staged: true, Unstaged: true}, {ID: "rename", OldPath: "old-name.go", Path: "new-name.go", Status: "重命名", Unstaged: true}, {ID: "binary", Path: "image.png", Status: "二进制", Unstaged: true}, {ID: "conflict", Path: "conflict.go", Status: "冲突", Conflict: true, Unstaged: true}, {ID: "new", Path: "untracked.txt", Status: "未跟踪", Unstaged: true}}, Branches: []mila.GitBranch{{Name: "main", Detail: "当前"}, {Name: "topic", CanSwitch: true}}, Remotes: []mila.GitRemote{{Name: "origin", Detail: "合成远端"}, {Name: "mirror", Detail: "仅获取不改上游"}}, Capabilities: []mila.GitAction{mila.GitStage, mila.GitUnstage, mila.GitCommit, mila.GitCreateBranch, mila.GitSwitchBranch, mila.GitFetch, mila.GitPull, mila.GitPush}}
}
func newGitPanelDemo() *gitPanelDemo {
	d := &gitPanelDemo{Inputs: [2]string{"合成甲主稿", "合成乙主稿"}, Attachments: []string{"合成附件"}}
	for i := range d.States {
		d.States[i] = mila.NewGitPanel(gitDemoRef(i))
		r := d.States[i].BeginRead()
		d.States[i].Apply(r, gitDemoSnapshot(), "")
	}
	return d
}
func (d *gitPanelDemo) View(c *ui.Context) {
	mila.ActionGroup(c).Children(func() {
		action(c, "git-demo-target", "切换仓库与会话", mila.ButtonStyle{}, func() { d.Target = 1 - d.Target })
		action(c, "git-demo-read-ok", "回传列表", mila.ButtonStyle{}, func() { d.reply(false) })
		action(c, "git-demo-read-fail", "列表失败保旧", mila.ButtonStyle{}, func() { d.reply(true) })
		for _, status := range []string{"success", "failed", "unknown"} {
			action(c, "git-demo-"+status, "操作回执 "+status, mila.ButtonStyle{}, func() {
				if len(d.Writes) > 0 {
					i := d.Writes[0]
					for _, s := range d.States {
						if s.ApplyOperation(i, status, "合成回执") {
							d.Last = status
						}
					}
					if status != "unknown" {
						d.Writes = d.Writes[1:]
					}
				}
			})
		}
	})
	s := d.States[d.Target]
	c.Key(s.Ref.Session)
	mila.GitPanel(c, s, mila.GitPanelOptions{Read: func(r mila.GitRead) { d.Reads = append(d.Reads, r) }, Execute: func(i mila.GitIntent) { d.Writes = append(d.Writes, i) }, Reconcile: func(i mila.GitIntent) { d.Last = "核对原操作 · " + string(i.Action) }, Select: func(f mila.GitFile) { d.Last = "原差异选择 · " + f.Path }, Assist: func(a mila.GitAssistance) {
		for n, original := range d.States {
			if original.Ref == a.Ref {
				d.Inputs[n] = a.Body
				d.InputEpoch[n]++
			}
		}
		d.Last = "替换原所属主稿（合成）；附件保持"
	}})
	ui.Text(c, d.Last).Selectable()
	for i := range d.Inputs {
		c.Key(i)
		ui.Column(c).Hidden(i != d.Target).Children(func() {
			c.Key(d.InputEpoch[i])
			mila.StyleInput(c, ui.TextArea(c, &d.Inputs[i])).Height(90).Label("合成主稿")
		})
	}
}
func (d *gitPanelDemo) reply(fail bool) {
	if len(d.Reads) == 0 {
		return
	}
	r := d.Reads[0]
	d.Reads = d.Reads[1:]
	failure := ""
	if fail {
		failure = "合成读取失败"
	}
	for _, s := range d.States {
		s.Apply(r, gitDemoSnapshot(), failure)
	}
}
