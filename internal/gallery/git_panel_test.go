package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestGitPanelDemo(t *testing.T) {
	d := newGitPanelDemo()
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { d.View(c) }) }, 1280, 900)
	if e := tt.Click("起草提交说明"); e != nil {
		t.Fatal(e)
	}
	if len(d.Attachments) != 1 || d.Inputs[d.Target] == "合成甲主稿" {
		t.Fatal("replace body keep attachments")
	}
	s := d.States[0]
	s.Message = "repo A"
	tt.Click("切换仓库与会话")
	if d.States[d.Target].Ref.Session == s.Ref.Session {
		t.Fatal("session unchanged")
	}
	tt.Click("切换仓库与会话")
	if d.States[d.Target].Message != "repo A" {
		t.Fatal("lost draft")
	}
	r := s.BeginRead()
	d.Reads = append(d.Reads, r)
	d.reply(true)
	if s.Failure == "" {
		t.Fatal("failure")
	}
	_ = mila.GitStage
}
