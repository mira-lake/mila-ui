package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type splitDocument struct {
	Draft  string
	Scroll ui.ScrollState
	Editor ui.Handle
	Pane   ui.Handle
}
type splitState struct {
	Width                      float32
	Kind                       int
	Closed, Expanded, MainOnly bool
	Docs                       [3]splitDocument
	Open                       [2]ui.Handle
}

func (s *State) splits(c *ui.Context) {
	n := &s.Split
	w, _ := c.Size()
	narrow := w < 720
	available := w - 272
	if narrow {
		available = w - 40
	}
	ui.Text(c, "分栏与恢复").FontSize(mila.FontTitle).FontWeight(600)
	text(c, "拖动分隔线；Tab 后用方向键调整，双击恢复默认宽度。", 14, mila.Colors(s.Dark).Secondary)
	mila.ActionGroup(c).Children(func() {
		for i, label := range []string{"说明面板", "记录面板"} {
			c.Key(fmt.Sprintf("split-kind-%d", i))
			mila.StyleButton(c, ui.Button(c, label), mila.ButtonStyle{}).Bind(&n.Open[i]).OnClick(func() { n.Kind = i; n.Closed = false; n.MainOnly = false })
		}
		action(c, "split-main", "查看主栏", mila.ButtonStyle{}, func() { n.MainOnly = true })
		action(c, "split-both", "返回分栏", mila.ButtonStyle{}, func() { n.Closed = false; n.Expanded = false; n.MainOnly = false })
	})
	mode := mila.SplitBoth
	if n.Closed || n.MainOnly {
		mode = mila.SplitMain
	} else if n.Expanded || narrow {
		mode = mila.SplitSide
	}
	c.Key("split-layout")
	mila.SplitLayout(c, mila.SplitOptions{Width: available, SideWidth: &n.Width, Reset: 360, Mode: mode}, func() {
		s.splitPane(c, &n.Docs[0], "主栏", narrow, nil, nil, false)
	}, func() {
		// Both local documents remain built; switching content does not remount an editor.
		for i := range 2 {
			c.Key(fmt.Sprintf("document-%d", i))
			ui.Column(c).Fill().Hidden(n.Kind != i).Children(func() {
				s.splitPane(c, &n.Docs[i+1], []string{"说明面板", "记录面板"}[i], narrow, func() { n.Expanded = !n.Expanded }, func() { n.Closed = true; n.Open[n.Kind].Focus(c) }, n.Expanded)
			})
		}
	}).Height(430)
	text(c, "本地示例：两种右侧内容共用用户宽度；关闭只收起呈现。", 12, mila.Colors(s.Dark).Secondary)
	code(c, "mila.SplitLayout(c, mila.SplitOptions{\n    Width: available, SideWidth: &state.Width,\n    Reset: 360, Mode: mode,\n}, mainPane, sidePane).Height(430)")
}
func (s *State) splitPane(c *ui.Context, d *splitDocument, title string, narrow bool, expand, close func(), expanded bool) {
	ui.Column(c).Fill().Bind(&d.Pane).Background(c.Theme().Surface).Children(func() {
		mila.PanelHeader(c, mila.PanelHeaderOptions{Title: title, Narrow: narrow, Expanded: expanded, Expand: expand, Close: close})
		ui.Column(c).Padding(12).Shrink(0).Children(func() {
			c.Key("editor")
			mila.StyleInput(c, ui.TextInput(c, &d.Draft)).Bind(&d.Editor).Label(title + "本地稿").Placeholder("在此编辑本地备注")
		})
		c.Key("reading")
		ui.Scroll(c).TrackScroll(&d.Scroll).Grow(1).MinHeight(0).Padding(12).Gap(12).Children(func() {
			for i := range 45 {
				text(c, fmt.Sprintf("%02d · %s的合成长内容。可独立滚动，切换呈现后接着阅读。", i+1, title), 14, mila.Colors(s.Dark).Secondary)
			}
		})
	})
}
