package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestToolCallKeepsReaderOpenAndWaitsForApproval(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ToolCall-01")
	tt := ui.NewTester(s.View, 1100, 900)
	head, found := tt.Find("执行命令 go test ./tests/export 已完成 2.4 s")
	body, bodyFound := tt.Find(galleryText("zh-Hans", "callCheckIntro"))
	if !found || !bodyFound || body.H <= 0 || head.H+2 > 1.5*body.H {
		t.Fatalf("folded header plus border exceeds 1.5 body lines: head=%v body=%v", head, body)
	}
	t.Logf("folded card including border %.1f DIP, one line of assistant text %.1f DIP", head.H+2, body.H)
	shot(t, tt, "single-call")
	read := "读取文件 tests/export/order_test.go 已完成 0.1 s"
	mustClick(t, tt, read)
	if !s.toolCall.historyOpen[1] || s.toolCall.historyOpen[0] || s.toolCall.expanded {
		t.Fatal("history row did not expand independently")
	}
	mustClick(t, tt, read)
	mustClick(t, tt, "复现失败")
	tt.Advance(800 * time.Millisecond)
	mustClick(t, tt, "执行命令 go test ./tests/export 运行中")
	tt.Advance(2 * time.Second)
	if !s.toolCall.expanded || !tt.HasText("退出码 1") {
		t.Fatal("running disclosure lost its expanded failure result")
	}
	shot(t, tt, "single-call-failure")
	mustClick(t, tt, "请求写入")
	tt.Advance(4 * time.Second)
	if !tt.HasText("待许可") {
		t.Fatal("write ran without approval")
	}
	mustClick(t, tt, "拒绝")
	if !tt.HasText("已拒绝") {
		t.Fatal("denied write was not preserved")
	}
	mustClick(t, tt, "请求写入")
	mustClick(t, tt, "允许写入")
	tt.Advance(3 * time.Second)
	if !tt.HasText("检查结论已追加到审阅记录。") {
		t.Fatal("approved invocation did not complete")
	}
}
