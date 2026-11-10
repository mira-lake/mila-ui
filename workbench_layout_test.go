package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestWorkbenchLayoutWidthsAndNativeUndo(t *testing.T) {
	a, cw := float32(250), float32(400)
	pane := WorkbenchAll
	draft := ""
	var editor ui.Handle
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(true))
		w, _ := c.Size()
		WorkbenchLayout(c, WorkbenchLayoutOptions{Width: w, NavigationWidth: &a, ToolWidth: &cw, NavigationReset: 250, ToolReset: 400, Pane: pane}, func() { ui.Text(c, "项目") }, func() { StyleInput(c, ui.TextInput(c, &draft)).Bind(&editor).Label("原编辑") }, func() { ui.Text(c, "原工具") }).FillHeight()
	}, 1280, 900)
	r, ok := tt.Find("Divider")
	if !ok {
		t.Fatal("no native divider")
	}
	tt.Press(r.X, r.Y+100)
	tt.Move(r.X+30, r.Y+100)
	tt.Release(r.X+30, r.Y+100)
	if a != 280 {
		t.Fatalf("A width %v", a)
	}
	tt.Click("原编辑")
	tt.Type("中文 draft")
	savedA, savedC := a, cw
	pane = WorkbenchTool
	tt.Frame()
	tt.SetSize(390, 844)
	tt.Frame()
	pane = WorkbenchNavigation
	tt.Frame()
	pane = WorkbenchConversation
	tt.Frame()
	tt.SetSize(1280, 900)
	pane = WorkbenchAll
	tt.Frame()
	if a != savedA || cw != savedC || draft != "中文 draft" {
		t.Fatal("presentation changed model or widths")
	}
	tt.Click("原编辑")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if draft != "" {
		t.Fatalf("native undo lost: %q", draft)
	}
}
