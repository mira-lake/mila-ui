package gallery

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestGitHistoryDemo(t *testing.T) {
	d := newGitHistoryDemo()
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { d.View(c) }) }, 1280, 900)
	tt.Click("更多提交")
	d.reply(false)
	if len(d.State.Snapshot.Commits) != 30 {
		t.Fatal("history pages")
	}
	tt.Click("00 · 合成提交记录")
	if d.State.Selected != "synthetic-00" {
		t.Fatal("selection")
	}
	tt.Click("解释这次提交")
	if d.Input == "合成已有主稿" {
		t.Fatal("not replaced")
	}
}
