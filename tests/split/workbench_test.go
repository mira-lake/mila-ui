package split_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
)

func TestWorkbenchLayoutWidthsAndNativeUndo(t *testing.T) {
	a, cw := float32(250), float32(400)
	pane := split.WorkbenchAll
	draft := ""
	var editor ui.Handle
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		w, _ := c.Size()
		split.WorkbenchLayout(c, split.WorkbenchLayoutOptions{Width: w, NavigationWidth: &a, ToolWidth: &cw, NavigationReset: 250, ToolReset: 400, Pane: pane}, func() { ui.Text(c, "项目") }, func() { input.StyleInput(c, ui.TextInput(c, &draft)).Bind(&editor).Label("原编辑") }, func() { ui.Text(c, "原工具") }).FillHeight()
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
	pane = split.WorkbenchTool
	tt.Frame()
	tt.SetSize(390, 844)
	tt.Frame()
	pane = split.WorkbenchNavigation
	tt.Frame()
	pane = split.WorkbenchConversation
	tt.Frame()
	tt.SetSize(1280, 900)
	pane = split.WorkbenchAll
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
