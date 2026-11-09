package mila

import (
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func TestTaskOriginalInputActionsAndMismatch(t *testing.T) {
	original := TaskRef{Task: "worker", Input: "old", Window: "w1"}
	state := TaskDetailState{Ref: original, InputOpen: true}
	var sent []TaskSnapshot
	o := TaskDetailOptions{Ref: original, Title: "同名", Instruction: "OLD-INPUT", Result: "OLD-RESULT", Source: "ORIGINAL-SOURCE", Facts: []TaskFact{{ID: "delivery", Label: "投递"}}, Actions: []TaskAction{{ID: "check", Label: "核原投递"}, {ID: "stop", Label: "停止", DisabledReason: "原输入已结束"}}, Intent: func(s TaskSnapshot) { sent = append(sent, s) }}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(true))
		ui.Scroll(c).Fill().Children(func() { TaskDetail(c, &state, o, nil) })
	}, 700, 1000)
	if len(sent) != 0 || !tt.HasText("未知／未提供") {
		t.Fatal("view dispatched or invented receipt")
	}
	if err := tt.Click("核原投递"); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 1 || sent[0].Ref != original || sent[0].Instruction != "OLD-INPUT" || sent[0].Result != "OLD-RESULT" {
		t.Fatalf("wrong snapshot %+v", sent)
	}
	o.Ref.Input = "later"
	tt.Frame()
	if !tt.HasText("原任务与阅读窗口不匹配") || tt.HasText("核原投递") {
		t.Fatal("old window rebound")
	}
}
func TestTaskListSameWorkerInputsKeyboard(t *testing.T) {
	a := TaskRef{Task: "worker", Input: "first", Window: "w"}
	b := a
	b.Input = "second"
	var opened []TaskRef
	var list ui.ListState
	rows := []TaskRow{{ID: "worker", Title: "worker", Source: "Mila", Inputs: []TaskSummary{{Ref: a, Title: "第一次", Status: "结束"}, {Ref: b, Title: "第二次", Status: "进行"}}}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		TaskList(c, &list, TaskListOptions{Rows: rows, Height: 400, Open: func(r TaskRef) { opened = append(opened, r) }})
	}, 500, 500)
	if err := tt.Click("第一次 · 结束"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(opened) != 2 || opened[0] != a || opened[1] != b {
		t.Fatalf("input identity/keyboard %+v", opened)
	}
	rows = append([]TaskRow{{ID: "new", Title: "new"}}, rows...)
	tt.Frame()
	if len(opened) != 2 {
		t.Fatal("update dispatched")
	}
}
func TestTaskQuestionImmediateSlot(t *testing.T) {
	ref := TaskRef{Task: "question", Input: "i", Window: "w"}
	state := TaskDetailState{Ref: ref}
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		TaskDetail(c, &state, TaskDetailOptions{Ref: ref, Kind: TaskQuestion, Result: "original question"}, func(c *ui.Context, got TaskRef) {
			if got != ref {
				t.Fatal("wrong original")
			}
			calls++
			ui.Text(c, "injected original card")
		})
	}, 500, 500)
	if calls == 0 || !tt.HasText("injected original card") {
		t.Fatal("slot not composed")
	}
	if tt.HasText("提交回答") {
		t.Fatal("detail invented editor")
	}
}

func TestTaskMarkdownLinksAreOriginalIntents(t *testing.T) {
	ref := TaskRef{Task: "original", Input: "input", Window: "w"}
	state := TaskDetailState{Ref: ref}
	var sent TaskSnapshot
	tt := ui.NewTester(func(c *ui.Context) {
		TaskDetail(c, &state, TaskDetailOptions{Ref: ref, Result: "[原来源链接](https://example.invalid/original)", Intent: func(s TaskSnapshot) { sent = s }}, nil)
	}, 700, 800)
	info, ok := tt.AccessByRole(ui.RoleLink, "原来源链接")
	if !ok {
		t.Fatal("missing native link")
	}
	tt.ClickAt(info.Bounds.X+5, info.Bounds.Y+info.Bounds.H/2)
	tt.Frame()
	if sent.Ref != ref || sent.Action != "link" || sent.Link != "https://example.invalid/original" {
		t.Fatalf("link was not an original intent: %+v", sent)
	}
}

func TestTaskCommandOutputFollowsOnlyAtLatest(t *testing.T) {
	ref := TaskRef{Task: "command", Input: "original", Window: "window"}
	state := TaskDetailState{Ref: ref}
	o := TaskDetailOptions{Ref: ref, Kind: TaskCommand, Title: "命令输出", Result: strings.Repeat("原输入的长输出\n", 60)}
	var output ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		TaskDetail(c, &state, o, nil)
		output = state.Output.Handle.Bounds(c)
	}, 600, 800)
	tt.Frame()
	if state.Output.MaxY <= 0 || state.Output.Y != state.Output.MaxY {
		t.Fatalf("initial output did not follow its end: %+v", state.Output)
	}
	tt.Scroll(output.X+output.W/2, output.Y+output.H/2, 0, -120)
	tt.Frame()
	if state.Output.Y >= state.Output.MaxY {
		t.Fatal("cannot scroll up through command output")
	}
	readingY := state.Output.Y
	o.Result += strings.Repeat("后续输出\n", 20)
	tt.Frame()
	if state.Output.Y != readingY {
		t.Fatalf("append pulled the reader to the end: before=%v after=%v", readingY, state.Output.Y)
	}
	if err := tt.Click("回到最新输出"); err != nil {
		t.Fatal(err)
	}
	if state.Output.Y != state.Output.MaxY {
		t.Fatalf("explicit return did not reach latest: %+v", state.Output)
	}
}
