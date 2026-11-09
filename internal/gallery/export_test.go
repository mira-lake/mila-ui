package gallery

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestExportDirectoryKeepsOpeningIdentity(t *testing.T) {
	for _, change := range []string{"target", "window"} {
		t.Run(change, func(t *testing.T) {
			s := New()
			s.Page = 34
			d := &s.Export
			d.Open = true
			d.Draft.Destination = 1
			width, height := 1280, 900
			if change == "window" {
				width, height = 390, 844
			}
			tt := ui.NewTester(s.View, width, height)
			mustClick(t, tt, "选择目录")
			mustClick(t, tt, "目录候选")
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("/sample/original-target-only")
			mustClick(t, tt, "浏览")
			if change == "target" {
				d.Target++
			} else {
				d.Window++
			}
			tt.Frame()
			_ = tt.Click("采用目录")
			if d.DirectoryOpen || d.Draft.Directory != "/sample/output" {
				t.Fatalf("stale picker crossed opening %s: open=%v directory=%q", change, d.DirectoryOpen, d.Draft.Directory)
			}
			shot(t, tt, "export-picker-after-"+change)
		})
	}
}

func TestExportNativeEvents(t *testing.T) {
	s := New()
	s.Page = 34
	s.Export.Open = true
	tt := ui.NewTester(s.View, 1280, 900)
	d := &s.Export
	for _, label := range exportLabels(false).Scopes {
		mustClick(t, tt, label)
	}
	if d.Changes != 6 {
		t.Fatalf("scope events=%d", d.Changes)
	}
	// All six toggles really bind independently; clear the four now enabled.
	labels := exportLabels(false)
	for _, label := range labels.Scopes[2:] {
		mustClick(t, tt, label)
	}
	if d.Draft.Valid() {
		t.Fatal("empty scope accepted")
	}
	mustClick(t, tt, "生成记录包")
	if d.Generates != 0 {
		t.Fatal("invalid dispatch")
	}
	mustClick(t, tt, "原始事件")
	mustClick(t, tt, "仅引用与信息")
	mustClick(t, tt, "包含可读取内容")
	if d.Draft.Attachments != 2 {
		t.Fatal("attachment choice lost")
	}
	mustClick(t, tt, "生成记录包")
	sent := d.Sent
	d.reply("missing", sent)
	tt.Frame()
	if !d.State.CanDownload() {
		t.Fatal("complete missing attachments blocked")
	}
	// Direct key-based click bypasses scroll only through real Tester input.
	mustClick(t, tt, "文件名")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("changed.ndjson")
	if d.State.CanDownload() || d.Sent != sent {
		t.Fatal("edit failed invalidation or mutated intent")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.State.CanDownload() {
		t.Fatal("undo revived result")
	}
	mustClick(t, tt, "执行机器")
	mustClick(t, tt, "选择目录")
	mustClick(t, tt, "取消目录")
	if d.Draft.Directory != "/sample/output" {
		t.Fatal("cancel adopted candidate")
	}
	mustClick(t, tt, "选择目录")
	mustClick(t, tt, "浏览")
	mustClick(t, tt, "采用目录")
	if d.Draft.Directory != "/sample/output" {
		t.Fatal("typed draft should not implicitly browse")
	}
	mustClick(t, tt, "生成记录包")
	d.reply("write-failed", d.Sent)
	tt.Frame()
	if d.State.CanDownload() || d.Draft.Filename == "" {
		t.Fatal("server failure lost draft")
	}
	d.reply("complete", sent)
	if d.Rejected != 1 {
		t.Fatal("late old reply not rejected")
	}
}

func TestExportDeliveryAndWindowReceipts(t *testing.T) {
	s := New()
	s.Page = 34
	s.Export.Open = true
	tt := ui.NewTester(s.View, 1280, 900)
	d := &s.Export
	for _, choice := range []string{"不包含", "仅引用与信息", "包含可读取内容"} {
		current := exportLabels(false).AttachmentModes[d.Draft.Attachments]
		mustClick(t, tt, current)
		mustClick(t, tt, choice)
	}
	mustClick(t, tt, "生成记录包")
	sent := d.Sent
	d.reply("interrupted", sent)
	tt.Frame()
	if d.State.CanDownload() {
		t.Fatal("interrupted output downloadable")
	}
	d.reply("missing", sent)
	tt.Frame()
	tt.Scroll(700, 550, 0, 350)
	tt.Frame()
	mustClick(t, tt, "下载记录包")
	if d.Downloads != 1 || d.Receipt.Missing == "" || !d.Receipt.CompleteEnd {
		t.Fatal("handoff lost generated evidence")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	d.reply("complete", sent)
	if d.Rejected != 1 || d.Open {
		t.Fatal("old closed window accepted reply")
	}
	tt.Scroll(1000, 600, 0, 400)
	tt.Frame()
	mustClick(t, tt, "记录导出")
	tt.Scroll(700, 500, 0, -1200)
	tt.Frame()
	mustClick(t, tt, "生成记录包")
	newSent := d.Sent
	d.Target = 1
	d.State.Sync("synthetic-1", newSent.Window, d.Draft)
	d.reply("complete", newSent)
	if d.Rejected != 2 {
		t.Fatal("changed target accepted reply")
	}
}
