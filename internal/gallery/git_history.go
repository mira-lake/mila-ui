package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type gitHistoryDemo struct {
	Explain     func(mila.GitAssistance)
	InputEpoch  uint64
	Appearance  *mila.Appearance
	State       *mila.GitHistoryState
	Reads       []mila.GitRead
	Input, Last string
}

func gitDemoHistory(start int) mila.GitHistorySnapshot {
	v := mila.GitHistorySnapshot{Observation: mila.GitObservation{State: "ready", At: "合成历史观察", Complete: true}}
	for i := start; i < start+15; i++ {
		parents := []string{fmt.Sprintf("parent-%d", i)}
		if i == 0 {
			parents = nil
		}
		if i == 1 {
			parents = append(parents, "second-parent")
		}
		v.Commits = append(v.Commits, mila.GitCommitEntry{ID: fmt.Sprintf("synthetic-%02d", i), Subject: fmt.Sprintf("%02d · 合成提交记录", i), Author: "Synthetic", At: "合成时点", Parents: parents})
	}
	if start == 0 {
		v.Next = "next-15"
	}
	return v
}
func newGitHistoryDemo() *gitHistoryDemo {
	d := &gitHistoryDemo{State: mila.NewGitHistory(gitDemoRef(0)), Input: "合成已有主稿"}
	r, _ := d.State.Begin(false)
	d.State.Apply(r, gitDemoHistory(0), "")
	return d
}
func (d *gitHistoryDemo) View(c *ui.Context) {
	mila.ActionGroup(c).Children(func() {
		action(c, "git-history-reply", "回传历史", mila.ButtonStyle{}, func() { d.reply(false) })
		action(c, "git-history-fail", "历史失败保旧", mila.ButtonStyle{}, func() { d.reply(true) })
	})
	d.Body(c)
	ui.Text(c, d.Last)
	c.Key(d.InputEpoch)
	mila.StyleInput(c, ui.TextArea(c, &d.Input)).Height(80).Label("历史所属合成主稿")
}
func (d *gitHistoryDemo) reply(fail bool) {
	if len(d.Reads) == 0 {
		return
	}
	r := d.Reads[0]
	d.Reads = d.Reads[1:]
	failure := ""
	if fail {
		failure = "合成历史读取失败"
	}
	start := 0
	if r.Cursor != "" {
		start = 15
	}
	d.State.Apply(r, gitDemoHistory(start), failure)
}

// Body composes the retained original history without gallery test controls.
func (d *gitHistoryDemo) Body(c *ui.Context) {
	mila.GitHistory(c, d.State, mila.GitHistoryOptions{Read: func(r mila.GitRead) { d.Reads = append(d.Reads, r) }, Select: func(ref mila.RepositoryRef, e mila.GitCommitEntry) {
		reader := d.State.Readers[e.ID]
		reader.SetFiles(gitDemoSnapshot().Files[:2])
		for _, f := range reader.Files {
			r, ok := reader.Begin(f.File.ID, false)
			if ok {
				reader.Apply(r, gitDemoBody(f.File.ID), "")
			}
		}
	}, Explain: func(a mila.GitAssistance) {
		if d.Explain != nil {
			d.Explain(a)
			return
		}
		d.Input = a.Body
		d.InputEpoch++
		d.Last = "解释请求替换所属正文 · 未发送"
	}, Diff: mila.GitDiffOptions{Appearance: d.Appearance, Height: 360, OpenFile: func(ref mila.RepositoryRef, f mila.GitFile) { d.Last = "原文件Open intent · " + f.Path }}})
}
