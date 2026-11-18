package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallKeepsReaderOpenAndWaitsForApproval(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ToolCall-01")
	tt := ui.NewTester(s.View, 1100, 3600)
	head, found := tt.Find("执行命令 go test ./tests/export 已完成 2.4 s")
	body, bodyFound := tt.Find(galleryText("zh-Hans", "callCheckIntro"))
	if !found || !bodyFound || body.H <= 0 || head.H+2 > 1.5*body.H {
		t.Fatalf("folded header plus border exceeds 1.5 body lines: head=%v body=%v", head, body)
	}
	t.Logf("folded card including border %.1f DIP, one line of assistant text %.1f DIP", head.H+2, body.H)
	shot(t, tt, "single-call")
	read := "读取文件 tests/export/order_test.go 已完成 0.1 s"
	mustClick(t, tt, read)
	if !s.toolCall.historyOpen[1] || s.toolCall.historyOpen[0] || s.toolCall.initial.expanded {
		t.Fatal("history row did not expand independently")
	}
	mustClick(t, tt, read)
	mustClick(t, tt, "复现失败")
	tt.Advance(800 * time.Millisecond)
	sameClockEdge := func(value string) {
		t.Helper()
		ref, ok := tt.Find("0.3 s")
		r, found := tt.Find(value)
		if !ok || !found || ref.X+ref.W != r.X+r.W {
			t.Fatalf("duration %q moved across states: %v, reference %v", value, r, ref)
		}
	}
	sameClockEdge("0.8 s")
	shot(t, tt, "tool-call-running")
	mustClick(t, tt, "执行命令 go test ./tests/export 运行中 0.8 s")
	tt.Advance(2 * time.Second)
	if !s.toolCall.events[0].expanded || !tt.HasText("退出码 1") {
		t.Fatal("running disclosure lost its expanded failure result")
	}
	sameClockEdge("2.4 s")
	shot(t, tt, "single-call-failure")
	mustClick(t, tt, "请求写入")
	tt.Advance(4 * time.Second)
	if !tt.HasText("待许可") || !tt.HasText("拟追加") || tt.HasText("追加记录 notes/review.md") {
		t.Fatal("write ran without approval")
	}
	shot(t, tt, "permission-pending")
	mustClick(t, tt, "拒绝")
	if !tt.HasText("已拒绝") || tt.HasText("追加记录 notes/review.md") {
		t.Fatal("denied write was not preserved")
	}
	mustClick(t, tt, "请求写入")
	mustClick(t, tt, "允许写入")
	tt.Advance(3 * time.Second)
	if !tt.HasText("写入授权 notes/review.md 已允许") || !tt.HasText("写入授权 notes/review.md 已拒绝") || !tt.HasText("追加记录 notes/review.md 已完成") || !tt.HasText("检查结论已追加到审阅记录。") {
		t.Fatal("approved invocation did not complete")
	}
	mustClick(t, tt, "写入授权 notes/review.md 已允许")
	if !tt.HasText("拟追加") || tt.HasText("允许写入") {
		t.Fatal("recorded approval lost the proposal or still accepts input")
	}
	shot(t, tt, "permission-recorded")
	mustClick(t, tt, "运行检查")
	tt.Advance(7 * time.Second)
	sameClockEdge("7.0 s")
	tt.Advance(5 * time.Second)
	sameClockEdge("12.0 s")
	if tt.HasText("运行中") {
		t.Fatal("activity continued after the replay finished")
	}
}

func TestToolCallReadingColumns(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"en", "zh-Hans"} {
		for _, viewport := range []struct {
			width int
			dark  bool
		}{{780, true}, {360, false}} {
			t.Run(fmt.Sprintf("%s/%d", locale, viewport.width), func(t *testing.T) {
				var d toolCallDemo
				tt := ui.NewTester(func(c *ui.Context) {
					palette := theme.Theme(viewport.dark)
					palette.Font = galleryfont.Family
					c.SetTheme(palette)
					ui.Column(c).Fill().Background(palette.Background).Children(func() { d.render(c) })
				}, viewport.width, 2400)
				tt.SetLocale(locale)
				first, ok := tt.Find("TestExportOrder")
				if !ok || first.W <= 0 {
					t.Fatal("missing first summary")
				}
				for _, summary := range []string{"tests/export/order_test.go", "go test -race ./tests/export", "go test -fuzz=FuzzExportOrder -fuzztime=26h ./tests/export", "go test ./tests/export"} {
					r, ok := tt.Find(summary)
					if !ok || r.X != first.X || r.W <= 0 {
						t.Fatalf("%q bounds %v, first summary %v", summary, r, first)
					}
				}
				short, ok := tt.Find("0.3 s")
				if !ok {
					t.Fatal("missing subsecond duration")
				}
				for _, duration := range []string{"0.1 s", "03:07", "26:04:12", "2.4 s"} {
					r, ok := tt.Find(duration)
					if !ok || r.X+r.W != short.X+short.W {
						t.Fatalf("duration %q at %v, expected trailing edge %v", duration, r, short.X+short.W)
					}
				}
				head, ok := tt.Find(galleryText(locale, "callTraceSearch") + " TestExportOrder " + galleryText(locale, "callDone") + " 0.3 s")
				if !ok {
					t.Fatal("missing search disclosure")
				}
				x := int(head.X + head.W/2)
				img := tt.Image()
				if img.RGBAAt(x, int(head.Y)+2) != img.RGBAAt(x, int(head.Y)-4) {
					t.Fatal("idle card paints over the conversation background")
				}
				shot(t, tt, fmt.Sprintf("tool-call-%s-%d", locale, viewport.width))
			})
		}
	}
}

func TestToolCallElapsedPrecision(t *testing.T) {
	for _, tc := range []struct {
		elapsed time.Duration
		want    string
	}{
		{0, "0.0 s"}, {100 * time.Millisecond, "0.1 s"}, {59*time.Second + 999*time.Millisecond, "59.9 s"},
		{time.Minute, "01:00"}, {time.Hour - time.Millisecond, "59:59"},
		{time.Hour, "1:00:00"}, {26*time.Hour + 4*time.Minute + 12*time.Second, "26:04:12"},
		{123 * time.Hour, "123:00:00"},
	} {
		if got := toolCallElapsed(tc.elapsed); got != tc.want {
			t.Errorf("elapsed %v rendered as %q, want %q", tc.elapsed, got, tc.want)
		}
	}
}

func TestToolCallTodoUpdatesRemainInTheTranscript(t *testing.T) {
	var d toolCallDemo
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		d.render(c)
	}, 780, 2600)
	tt.SetLocale("zh-Hans")
	initial := "更新待办 组件审阅 · 2/5 已更新"
	if _, found := tt.Find(initial); !found {
		t.Fatal("missing initial plan")
	}
	shot(t, tt, "todo-folded")
	mustClick(t, tt, initial)
	mustClick(t, tt, "更新清单")
	mustClick(t, tt, "更新待办 组件审阅 · 3/5 已更新")
	if !d.planOpen[0] || !d.planOpen[1] || !tt.HasText("检查并发问题 · 待办") || !tt.HasText("检查并发问题 · 已完成") {
		t.Fatal("appending an update changed the earlier plan or its disclosure")
	}
	mustClick(t, tt, initial)
	if !d.planOpen[1] || !tt.HasText("执行命令 go test ./tests/export") {
		t.Fatal("lost another transcript entry")
	}
	shot(t, tt, "todo-expanded")
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("settled plan requested another frame")
	}
}

func TestRecordedToolHeadsAreIndependentlyReadable(t *testing.T) {
	for _, lang := range []string{"zh-Hans", "en"} {
		var d toolCallDemo
		tt := ui.NewTester(d.render, 780, 3200)
		tt.SetLocale(lang)
		for i, row := range recordedToolHeads {
			name := galleryText(lang, row.key+"Name")
			target := galleryText(lang, row.key+"Target")
			status := galleryText(lang, "callDone")
			if row.status != "" {
				status = galleryText(lang, row.status)
			}
			label := name + " " + target + " " + status
			mustClick(t, tt, label)
			if !d.recordedOpen[i] || !tt.HasText(galleryText(lang, row.key+"Detail")) {
				t.Fatalf("%s: missing %s detail", lang, row.key)
			}
			mustClick(t, tt, label)
		}
	}
}
