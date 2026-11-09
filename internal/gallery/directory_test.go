package gallery

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestDirectoryManualRepliesAndCancel(t *testing.T) {
	s := New()
	s.Page = 32
	d := &s.Directory
	tt := ui.NewTester(s.View, 1280, 900)
	tt.Click("sample-posix")
	tt.Click("回包：目录")
	if d.Listing != "/" || d.Targets[0].Adopted != "/" {
		t.Fatalf("initial state: %+v", d)
	}
	tt.Click("绝对路径稿")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("/合成 新目录/长中文")
	tt.Click("前往")
	old := d.Pending
	tt.Click("回包：读取拒绝")
	if d.Draft != old.Path || d.Listing != "/" || len(d.Entries) == 0 {
		t.Fatal("failure lost draft or retained listing")
	}
	tt.Click("使用此目录")
	if !d.Open {
		t.Fatal("failed target adopted")
	}
	tt.Click("取消")
	tt.Click("sample-posix")
	d.reply(old, "ok")
	tt.Frame()
	if d.Confirmed {
		t.Fatal("old window response accepted")
	}
	tt.Click("回包：目录")
	d.request("/first")
	first := d.Pending
	d.request("/second")
	d.reply(first, "ok")
	tt.Frame()
	if d.Listing != "/" {
		t.Fatal("old navigation accepted")
	}
	tt.Click("回包：空目录")
	if len(d.Entries) != 0 || d.Listing != "/second" {
		t.Fatal("empty response not real empty")
	}
	tt.Click("使用此目录")
	if d.Targets[0].Adopted != "/second" || d.Targets[0].CWD != "/synthetic/session" {
		t.Fatal("adoption changed cwd or wrong path")
	}
	tt.Click("sample-posix")
	old = d.Pending
	tt.Click("切换合成节点")
	d.reply(old, "ok")
	tt.Frame()
	if d.Confirmed || d.Targets[1].Adopted != `D:\Synthetic workspace` {
		t.Fatal("reply crossed node")
	}
	tt.Click("回包：不可选择")
	tt.Click("使用此目录")
	if !d.Open {
		t.Fatal("denied location adopted")
	}
	tt.Key(0, ui.KeyEscape)
	if d.Open {
		t.Fatal("Escape did not dismiss")
	}
}
