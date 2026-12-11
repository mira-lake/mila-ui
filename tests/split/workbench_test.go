package split_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWorkbenchLayoutWidthsAndNativeUndo(t *testing.T) {
	a := ui.NewSignal(float32(250))
	cw := ui.NewSignal(float32(400))
	pane := ui.NewSignal(split.WorkbenchAll)
	draft := ui.NewSignal("")

	h := testkit.New(t, func() {
		size := ui.Current().Size()
		split.WorkbenchLayout(split.WorkbenchLayoutOptions{
			WidthFunc:       func() float32 { return size.Get().Width },
			NavigationWidth: a,
			ToolWidth:       cw,
			NavigationReset: 250,
			ToolReset:       400,
			PaneFunc:        pane.Get,
		},
			func() { ui.Text("项目") },
			func() { ui.TextInput(draft).Label("原编辑").Style(s.Width(s.Fill)) },
			func() { ui.Text("原工具") },
		).Style(s.Height(s.Fill))
	}, testkit.WithSize(1280, 900), testkit.WithMode(theme.AppearanceDark))

	r, ok := h.Find("Divider")
	if !ok {
		t.Fatal("no native divider")
	}
	h.Press(ui.Point{X: r.X, Y: r.Y + 100}, 0)
	h.MoveTo(ui.Point{X: r.X + 30, Y: r.Y + 100})
	h.Release(ui.Point{X: r.X + 30, Y: r.Y + 100})
	if a.Peek() != 280 {
		t.Fatalf("A width %v", a.Peek())
	}
	h.MustClick("原编辑")
	h.Type("中文 draft")
	savedA, savedC := a.Peek(), cw.Peek()
	pane.Set(split.WorkbenchTool)
	h.Frame()
	h.Resize(390, 844)
	h.Frame()
	pane.Set(split.WorkbenchNavigation)
	h.Frame()
	pane.Set(split.WorkbenchConversation)
	h.Frame()
	h.Resize(1280, 900)
	pane.Set(split.WorkbenchAll)
	h.Frame()
	if a.Peek() != savedA || cw.Peek() != savedC || draft.Peek() != "中文 draft" {
		t.Fatal("presentation changed model or widths")
	}
	h.MustClick("原编辑")
	h.Key(ui.Ctrl, ui.KeyZ)
	if draft.Peek() != "" {
		t.Fatalf("native undo lost: %q", draft.Peek())
	}
}
