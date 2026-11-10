package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func (d *WorkbenchScenesDemo) openTool(id string) {
	d.rememberSessionTool()
	for _, s := range d.Sessions {
		s.Pending.State.Open = false
		s.FocusInput = false
	}
	if id == "proposal" {
		d.Sessions[d.Current].Proposal.model().Open = true
	}
	d.Tool = id
	d.ToolClosed = false
	d.rememberSessionTool()
	d.Home = false
	d.Pane = mila.WorkbenchTool
}
func (d *WorkbenchScenesDemo) selectSession(i int) {
	for _, s := range d.Sessions {
		s.FocusInput = false
	}
	d.rememberSessionTool()
	global := workbenchGlobalTool(d.Tool)
	d.Sessions[d.Current].Pending.State.Open = false
	d.Current = i
	if !global {
		d.Tool, d.ToolClosed = d.Sessions[i].Tool, d.Sessions[i].ToolClosed
	}
	d.Home = false
	d.Pane = mila.WorkbenchConversation
}

func workbenchGlobalTool(id string) bool {
	for _, tool := range workbenchTools {
		if tool.ID == id {
			return tool.Global
		}
	}
	return false
}

func (d *WorkbenchScenesDemo) rememberSessionTool() {
	if !workbenchGlobalTool(d.Tool) {
		s := d.Sessions[d.Current]
		s.Tool, s.ToolClosed = d.Tool, d.ToolClosed
	}
}

// View uses Width/Height from the real parent (or current window when zero).
// Both sessions and every visited tool keep the same keyed native parents.
func (d *WorkbenchScenesDemo) View(c *ui.Context) {
	if d.closed {
		return
	}
	w, h := c.Size()
	if d.Width > 0 {
		w = d.Width
	}
	if d.Height > 0 {
		h = d.Height
	}
	narrow := w < 900
	pane := d.Pane
	toolClosed := d.ToolClosed
	if d.Tool == "proposal" {
		p := d.Sessions[d.Current].Proposal.model()
		toolClosed = toolClosed || (!p.Open && !p.Editing)
	}
	if narrow && toolClosed && pane == mila.WorkbenchTool {
		pane = mila.WorkbenchConversation
	}
	if !narrow && !d.Expanded {
		pane = mila.WorkbenchAll
	}
	if d.Expanded || (!d.ToolClosed && d.Tool == "sidechat" && d.Sessions[d.Current].Side.States[0].Expanded) || (!d.ToolClosed && d.Tool == "proposal" && d.Sessions[d.Current].Proposal.model().Expanded) || (!d.ToolClosed && d.Tool == "tasks" && d.Sessions[d.Current].Tasks.Panel.Expanded) {
		pane = mila.WorkbenchTool
	}
	ui.Column(c).Width(w).Height(h).MinWidth(0).Children(func() {
		mila.QueryBar(c, func() {
			action(c, "wb-home", "首页", mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { d.Home = true; d.Pane = mila.WorkbenchConversation })
			action(c, "wb-nav", "项目与会话", mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { d.NavigationClosed = false; d.Pane = mila.WorkbenchNavigation })
			action(c, "wb-conversation", "返回对话", mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { d.Home = false; d.restoreConversation() })
			action(c, "wb-tools", "工具", mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { d.ToolClosed = false; d.Pane = mila.WorkbenchTool })
			action(c, "wb-inbox", "异常", mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { d.openTool("inbox") })
		})
		d.directory(c)
		d.testControls(c)
		c.Key("workbench-layout")
		mila.WorkbenchLayout(c, mila.WorkbenchLayoutOptions{Width: w, NavigationWidth: &d.NavigationWidth, ToolWidth: &d.ToolWidth, NavigationReset: 250, ToolReset: 400, Pane: pane, NavigationClosed: d.NavigationClosed, ToolClosed: toolClosed}, func() { d.navigation(c) }, func() { d.conversation(c) }, func() { ui.Column(c).Fill().MinWidth(0).Bind(&d.ToolContainer).Children(func() { d.tools(c) }) }).Grow(1).MinHeight(0)
	})
}

func (d *WorkbenchScenesDemo) conversation(c *ui.Context) {
	s := d.Sessions[d.Current]
	mila.PanelHeader(c, mila.PanelHeaderOptions{Title: s.Title, Actions: func() {
		action(c, "wb-cli", "对话 / CLI", mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { s.CLI = !s.CLI; d.Home = false })
	}})
	c.Key("home")
	ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Hidden(!d.Home).Children(func() {
		ui.Column(c).Padding(mila.SpaceSection).Gap(mila.SpaceSection).Children(func() {
			ui.Text(c, "mila").FontSize(mila.FontTitle).FontWeight(600).TextColor(mila.Colors(c.Theme().Dark).Brand)
			ui.Text(c, "从准备开始，或继续原来的会话。").FontSize(mila.FontBody)
			n := &d.Preparation
			for i, label := range []string{"程序", "Agent", "账号", "项目", "工作区"} {
				c.Key(label)
				mila.PreparationChoice(c, &n.Query[i], mila.PreparationChoiceOptions{Field: mila.FieldOptions{Label: label, Stacked: true}, Current: n.Current[i], Candidates: n.Catalog[i], Select: func(id string) { n.choose(i, id) }})
			}
			action(c, "wb-directory", "服务器目录", mila.ButtonStyle{Variant: mila.Quiet}, func() {
				d.Directory.open(0)
				q := d.Directory.Pending
				d.publish(func() { d.Directory.reply(q, "ok") })
			})
			action(c, "wb-prepare", "准备本次会话", mila.ButtonStyle{}, func() { d.Last = "已记录准备意图；未创建会话" })
			ui.Text(c, d.Last).Selectable()
		})
	})
	for i, original := range d.Sessions {
		c.Key(original.ID)
		ui.Column(c).FillWidth().Grow(1).MinHeight(0).Hidden(d.Home || i != d.Current).Children(func() {
			c.Key("history")
			ui.Column(c).FillWidth().Grow(1).MinHeight(0).Hidden(original.CLI).Children(func() {
				mila.QueryBar(c, func() {
					for _, mode := range []struct {
						label string
						value mila.MessageMode
					}{{"普通", mila.MessageNormal}, {"思考", mila.MessageThinking}, {"详细", mila.MessageVerbose}} {
						action(c, "wb-reading-"+mode.label, mode.label, mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { original.History.Flow.Flows[0].SetMode(mode.value) })
					}
				})
				mila.MessageHistoryPane(c, original.History.State, func() { mila.MessageFlow(c, original.History.Flow.Flows[0], d.Reading) })
				if i == d.Current && !d.Home && !original.CLI {
					mila.LatestButton(c, original.History.State, nil, func(r mila.HistoryRequest) {
						original.History.request(r)
						if d.HistoryLoad != nil {
							d.HistoryLoad(r)
						}
					})
				}
				ui.Text(c, "主输入新设计暂缓 · 附件与普通表单见工具").FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
			})
			c.Key("core")
			ui.Column(c).FillWidth().Grow(1).MinHeight(0).Hidden(!original.CLI).Children(func() { d.terminalBody(c, original.Core, "同会话 CLI") })
		})
	}
}

func (d *WorkbenchScenesDemo) restoreConversation() {
	d.Expanded = false
	s := d.Sessions[d.Current]
	s.Side.States[0].Expanded = false
	s.Proposal.model().Expanded = false
	s.Tasks.Panel.Expanded = false
	d.Pane = mila.WorkbenchConversation
}
