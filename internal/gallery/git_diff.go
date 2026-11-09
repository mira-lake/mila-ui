package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

type gitDiffDemo struct {
	Appearance *mila.Appearance
	State      *mila.GitDiffState
	Reads      []mila.GitRead
	Last       string
}

func gitDemoBody(id string) mila.GitDiffBody {
	b := mila.GitDiffBody{Observation: mila.GitObservation{State: "ready", At: "正文独立观察 10:31", Complete: true}, Kind: "text", Language: "go", Detail: "完整同范围文本 · 合成资料"}
	switch id {
	case "code":
		b.Old = "package sample\r\n\nfunc greeting() string {\n return \"旧内容\"\n}\n" + strings.Repeat("// unchanged context\n", 45) + "// " + strings.Repeat("long_path_", 35) + "\n"
		b.New = strings.Replace(b.Old, "旧内容", "新的中文内容", 1) + "// END\n"
	case "rename":
		b.Old = "package sample\n"
		b.New = b.Old
		b.Detail = "仅路径与模式变化 · 100644 → 100755"
	case "binary":
		b.Kind = "二进制"
		b.Detail = "不提供文本差异"
	case "conflict":
		b.Kind = "冲突"
		b.Detail = "未合并 · 合成宿主未提供两方正文，不能显示无改动"
	default:
		b.Old = ""
		b.New = "未跟踪文件\n"
	}
	return b
}
func newGitDiffDemo() *gitDiffDemo {
	d := &gitDiffDemo{State: mila.NewGitDiff(gitDemoRef(0), mila.GitUncommitted, "")}
	d.State.SetFiles(gitDemoSnapshot().Files)
	for _, f := range d.State.Files {
		r, _ := d.State.Begin(f.File.ID, false)
		d.State.Apply(r, gitDemoBody(f.File.ID), "")
	}
	return d
}
func (d *gitDiffDemo) View(c *ui.Context) {
	mila.ActionGroup(c).Children(func() {
		action(c, "git-diff-ok", "回传正文", mila.ButtonStyle{}, func() { d.reply(false) })
		action(c, "git-diff-fail", "正文失败保旧", mila.ButtonStyle{}, func() { d.reply(true) })
		action(c, "git-locate", "定位新侧第4行", mila.ButtonStyle{}, func() {
			if d.State.Locate("code", editor.DiffNew, 4) {
				d.Last = "定位已读原文第4行"
			}
		})
	})
	mila.GitDiff(c, d.State, mila.GitDiffOptions{Appearance: d.Appearance, Height: 580, Read: func(r mila.GitRead) { d.Reads = append(d.Reads, r) }, OpenFile: func(ref mila.RepositoryRef, f mila.GitFile) {
		d.Last = "原文件Open intent · " + ref.Root + " / " + f.Path
	}})
	ui.Text(c, d.Last)
}
func (d *gitDiffDemo) reply(fail bool) {
	if len(d.Reads) == 0 {
		return
	}
	r := d.Reads[0]
	d.Reads = d.Reads[1:]
	failure := ""
	if fail {
		failure = "合成正文失败"
	}
	d.State.Apply(r, gitDemoBody(r.File), failure)
}
