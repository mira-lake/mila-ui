package gallery

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestFilesDemo(t *testing.T) {
	d := newFilesDemo()
	tt := ui.NewTester(func(c *ui.Context) { d.View(c) }, 1280, 900)
	tt.Frame()
	d.Visible = false
	d.subscription()
	tt.Frame()
	d.Visible = true
	tt.Frame()
	d.Workspace.Current.Mode = "编辑"
	tt.Frame()
	d.Workspace.Current.Editor.Insert("中文")
	d.Workspace.Current.Mode = "阅读"
	tt.Frame()
	if !d.Workspace.Current.Dirty() {
		t.Fatal("lost draft")
	}
	if len(d.Workspace.Items) != 3 {
		t.Fatal("open items")
	}
}

func TestFilesSessionsAndOriginalReply(t *testing.T) {
	d := newFilesDemo()
	tt := ui.NewTester(d.View, 1280, 900)
	tt.Frame()
	original := d.Workspace.Current
	original.Editor.Buffer.Set("原会话新稿")
	token, _ := original.BeginSave()
	d.queue(token)
	tt.Click("切服务器／会话")
	if d.Session != 1 || len(d.Workspace.Items) != 1 || d.Workspace.Current == original {
		t.Fatal("session items leaked")
	}
	tt.Click("成功回执")
	if original.Dirty() || original.Disk.Text != "原会话新稿" {
		t.Fatal("reply missed original")
	}
	if d.Workspace.Current.Disk.Text == "原会话新稿" {
		t.Fatal("reply hit selected session")
	}
	tt.Click("切服务器／会话")
	if d.Workspace.Current != original || len(d.Workspace.Items) != 3 {
		t.Fatal("did not retain original selection")
	}
}

func TestFilesReaderBranches(t *testing.T) {
	d := newFilesDemo()
	tt := ui.NewTester(d.View, 1280, 1200)
	tt.Frame()
	for _, label := range []string{"Go 源码", "合成图片", "只读外部路径", "真空文件", "部分", "不存在", "无权限", "不支持", "失败"} {
		tt.Click(label)
		tt.Frame()
	}
}
