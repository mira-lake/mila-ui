package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type workbenchTool struct {
	ID, Title, Scene string
	Global           bool
}

var workbenchTools = []workbenchTool{
	{"name", "名称前缀与表情", "W1", false}, {"chapters", "轮次与章节", "W4", false},
	{"attachments", "附件与普通表单", "W2", false}, {"pending", "Mila 待发", "W3", false}, {"native", "原生队列", "W3", false}, {"request", "原请求详情", "W3", false},
	{"context", "上下文", "W5", false}, {"proposal", "方案审阅", "W5", false}, {"goal", "持续目标", "W5", false}, {"recap", "即时回顾", "W5", false}, {"sidechat", "独立侧聊", "W5", false}, {"environment", "执行环境", "W5", false},
	{"tasks", "任务树与详情", "W6", false}, {"inbox", "通知异常", "W6", true}, {"feedback", "后台反馈", "W6", true},
	{"files", "文件", "W7", false}, {"git", "Git 状态", "W7", false}, {"diff", "连续差异", "W7", false}, {"commits", "提交历史", "W7", false}, {"export", "记录导出", "W7", false}, {"command", "命令原文", "W7", false}, {"shell", "环境 Shell", "W7", true},
	{"statistics", "统计显示与预览", "W8", false}, {"usage", "非订阅 Token 报告", "W8", true}, {"runtime", "运行资源", "W8", true}, {"subscription", "订阅设计暂缓", "W8", true}, {"archive", "归档库", "W1", true},
}

func (d *WorkbenchScenesDemo) tools(c *ui.Context) {
	var selected workbenchTool
	for _, t := range workbenchTools {
		if t.ID == d.Tool {
			selected = t
		}
	}
	// Parts that already own a PanelHeader keep their sole original header.
	ownHeader := d.Tool == "tasks" || d.Tool == "runtime" || d.Tool == "inbox" || d.Tool == "feedback" || d.Tool == "shell" || d.Tool == "sidechat" || d.Tool == "files" || d.Tool == "proposal"
	if !ownHeader {
		mila.PanelHeader(c, mila.PanelHeaderOptions{Title: selected.Title, Narrow: d.ToolContainer.Bounds(c).W < 720, Expanded: d.Expanded, Expand: func() { d.Expanded = !d.Expanded }, Close: func() { d.ToolClosed = true; d.Expanded = false; d.Pane = mila.WorkbenchConversation }})
	}
	mila.QueryBar(c, func() {
		titles := make([]string, len(workbenchTools))
		current := selected.Title
		for i, t := range workbenchTools {
			titles[i] = t.Title
		}
		c.Key("wb-tool-select")
		ui.Select(c, &current, titles).Label("C区工具").OnChange(func() {
			for _, t := range workbenchTools {
				if t.Title == current {
					d.openTool(t.ID)
				}
			}
		})
		if d.Tool == "sidechat" || d.Tool == "files" || d.Tool == "proposal" {
			action(c, "wb-expand", "放大 / 恢复", mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { d.Expanded = !d.Expanded })
			action(c, "wb-close", "关闭工具", mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { d.ToolClosed = true; d.Expanded = false; d.Pane = mila.WorkbenchConversation })
		}
	})
	for i, s := range d.Sessions {
		c.Key(s.ID)
		ui.Column(c).FillWidth().Grow(1).MinHeight(0).Hidden(i != d.Current || selected.Global).Children(func() {
			for _, t := range workbenchTools {
				if t.Global {
					continue
				}
				c.Key(t.ID)
				ui.Column(c).FillWidth().Grow(1).MinHeight(0).Hidden(t.ID != d.Tool).Children(func() { d.sessionTool(c, s, t.ID) })
			}
		})
	}
	c.Key("global-tools")
	ui.Column(c).FillWidth().Grow(1).MinHeight(0).Hidden(!selected.Global).Children(func() {
		for _, t := range workbenchTools {
			if !t.Global {
				continue
			}
			c.Key(t.ID)
			ui.Column(c).FillWidth().Grow(1).MinHeight(0).Hidden(t.ID != d.Tool).Children(func() { d.globalTool(c, t.ID) })
		}
	})
}

func (d *WorkbenchScenesDemo) sessionTool(c *ui.Context, s *workbenchSession, id string) {
	// Bounded native readers own their scroll. Short cards use one retained scroll.
	if id == "context" {
		r := s.Context.Objects[0]
		ui.Column(c).FillWidth().Grow(1).MinHeight(0).Padding(mila.SpaceControl).Children(func() {
			mila.ContextReader(c, r, mila.ContextReaderOptions{Load: func(q mila.ContextLoad) {
				d.publish(func() { doc := contextReaderSample(0, 0, true); doc.Snapshot.Ref = q.Read.Ref; r.Apply(q, doc, "") })
			}})
		})
		return
	}
	if id == "tasks" {
		s.Tasks.Header = d.toolHeader()
		s.Tasks.view(c, d.ToolContainer.Bounds(c).W)
		return
	}
	if id == "sidechat" {
		st := s.Side.States[s.Side.Current]
		mila.SidechatPanel(c, st, mila.SidechatOptions{Ref: st.Ref, Title: "侧聊", Messages: []mila.SidechatMessage{{ID: "saved-question", Role: "你", Body: "检查当前变更的原始范围。"}, {ID: "saved-reply", Role: "助手", Body: "保留创建时的主线快照，后续主线未加入。"}}, SourceSnapshot: "创建时主线快照 · 合成", CanSend: true, CanAttach: true, Send: func(q mila.SidechatSend) { s.Side.Sent = q }, Check: func(q mila.SidechatSend) { s.Side.Sent = q }, Attach: func(mila.SidechatRef) {
			st.Draft.Attachments = append(st.Draft.Attachments, mila.SidechatAttachment{ID: "attachment", Name: "说明.txt"})
		}, Close: func(mila.SidechatRef) { d.ToolClosed = true; d.Pane = mila.WorkbenchConversation }})
		return
	}
	if id == "proposal" {
		p := s.Proposal.model()
		c.Key("proposal-card")
		ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Hidden(!p.Editing).Padding(mila.SpaceControl).Children(func() { mila.ProposalCard(c, p, s.Proposal.options()) })
		c.Key("proposal-reader")
		ui.Column(c).FillWidth().Grow(1).MinHeight(0).Hidden(!p.Open).Children(func() { mila.ProposalReader(c, p, s.Proposal.options()) })
		return
	}
	if id == "files" {
		d.fileTree(c, s)
		mila.FileWorkspaceView(c, s.Files.Workspace, mila.FileWorkspaceOptions{Reader: s.Files.readerOptions(), Narrow: func() bool { return d.ToolContainer.Bounds(c).W < 720 }(), Expanded: d.Expanded, Expand: func() { d.Expanded = !d.Expanded }, Back: func() { d.Pane = mila.WorkbenchConversation; d.ToolClosed = true }})
		return
	}

	ui.Scroll(c).TrackScroll(s.Scroll[id]).FillWidth().Grow(1).MinHeight(0).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Padding(mila.SpaceControl).Gap(mila.SpaceControl).Children(func() {
			switch id {
			case "name":
				d.names(c, s)
			case "chapters":
				s.Chapters.View(c)
			case "attachments":
				ui.Text(c, "主输入综合选择器暂缓").FontSize(mila.FontSection)
				media := s.History.Flow.Media.Cards[4].Detail.Parts[1].Media
				if media != nil {
					mila.MediaCard(c, *media)
				}
				mila.StyleInput(c, ui.TextInput(c, &s.FormDraft)).Label("普通表单备注")
				action(c, "wb-form-submit", "提交普通表单", mila.ButtonStyle{}, func() { body := s.FormDraft; d.publish(func() { s.FormSent = body }) })
				ui.Text(c, s.FormSent).Selectable()
				c.Key(s.InputEpoch)
				mila.StyleInput(c, ui.TextArea(c, &s.Recap.Input)).Bind(&s.Recap.InputHandle).Height(100).Label("合成当前稿 · 非正式主输入")
				if s.FocusInput && s == d.Sessions[d.Current] && d.Tool == "attachments" {
					s.Recap.InputHandle.Focus(c)
					s.FocusInput = false
				}
				for _, a := range s.Recap.Attachments {
					ui.Text(c, a)
				}
			case "pending":
				o := s.Pending.Options
				o.Intent = s.pendingIntent
				mila.PendingQueue(c, &s.Pending.State, o)
				ui.Text(c, s.Pending.Last)
			case "native":
				s.Native.View(c)
			case "request":
				s.Requests.details(c)
			case "goal":
				g := &s.Goals
				mila.GoalDetails(c, g.State, g.Snapshot, func(q mila.GoalIntent) { g.Intent = q }, func(q mila.GoalIntent) { g.Intent = q })
			case "recap":
				r := &s.Recap
				mila.RecapCard(c, r.State, r.Snapshot, func(q mila.RecapAdoption) {
					if q.Ref == r.State.Ref {
						r.Input = q.Body
						s.InputEpoch++
						r.Adopted++
						d.showCurrentInput(s)
					}
				})
			case "environment":
				mila.EnvironmentCard(c, mila.EnvironmentOptions{Ref: mila.EnvironmentRef{Session: s.ID, Window: "workbench-window", Source: "synthetic", Version: "1"}, Summary: "合成环境", Values: []mila.ValueOptions{{Label: "服务器", Value: "synthetic-node", Known: true}, {Label: "CLI版本", Missing: "未知"}}})
			case "git":
				g := s.Git
				r := g.States[0]
				mila.GitPanel(c, r, mila.GitPanelOptions{Read: func(q mila.GitRead) { g.Reads = append(g.Reads, q) }, Select: func(mila.GitFile) { d.openTool("diff") }, Execute: func(q mila.GitIntent) { g.Writes = append(g.Writes, q) }, Reconcile: func(q mila.GitIntent) { g.Last = "核对原操作" }, Assist: func(a mila.GitAssistance) { d.gitAssistance(s, a) }})
			case "diff":
				g := s.Diff
				mila.GitDiff(c, g.State, mila.GitDiffOptions{Appearance: d.Appearance, Height: 400, Read: func(q mila.GitRead) { g.Reads = append(g.Reads, q) }, OpenFile: func(mila.RepositoryRef, mila.GitFile) { d.openTool("files") }})
			case "commits":
				s.Commits.Explain = func(a mila.GitAssistance) {
					d.gitAssistance(s, a)
				}
				s.Commits.Body(c)
			case "export":
				o := s.Export.options()
				o.Browse = nil
				mila.ExportForm(c, &s.Export.Draft, &s.Export.State, o)
				mila.ExportOutcome(c, &s.Export.State, o)
			case "command":
				x := s.Command
				mila.CommandOutput(c, &x.Output, mila.CommandOutputOptions{Ref: x.Output.Ref, Height: 360, ReadFull: func(q mila.CommandOutputRead) {
					x.Pending = q
					d.publish(func() { data := x.Output.Data; data.Coverage = mila.CommandComplete; x.Output.Apply(q, data, "") })
				}})
			case "statistics":
				d.statistics(c, s)
			}
		})
	})
}

func (d *WorkbenchScenesDemo) showCurrentInput(s *workbenchSession) {
	if !d.closed && s == d.Sessions[d.Current] {
		d.openTool("attachments")
		s.FocusInput = true
	}
}

// All Git body-only assistance uses the original repository/session route.
func (d *WorkbenchScenesDemo) gitAssistance(s *workbenchSession, a mila.GitAssistance) {
	if !d.closed && a.Ref == s.Git.States[0].Ref {
		s.Recap.Input = a.Body
		s.InputEpoch++
		d.showCurrentInput(s)
	}
}
func (d *WorkbenchScenesDemo) globalTool(c *ui.Context, id string) {
	switch id {
	case "shell":
		d.terminalBody(c, d.Shell, "环境唯一 Shell")
	case "runtime":
		mila.RuntimeOverview(c, &d.Runtime.State, mila.RuntimeOptions{Header: d.toolHeader(), Refresh: func() { d.publish(func() { d.Runtime.sample(false) }) }, Intent: func(q mila.RuntimeIntent) { d.Runtime.Intents = append(d.Runtime.Intents, q) }}).Grow(1).MinHeight(0)
	case "inbox":
		d.Inbox.Header = d.toolHeader()
		d.Inbox.View(c)
	case "feedback":
		d.Feedback.Header = d.toolHeader()
		d.Feedback.View(c)
	case "usage":
		width, _ := c.Size()
		if d.Width > 0 {
			width = d.Width
		}
		d.Usage.HostActive = d.Visible && !d.ToolClosed && d.Tool == "usage" && (width >= 900 || d.Pane == mila.WorkbenchTool || d.Expanded)
		d.Usage.View(c)
	case "subscription":
		ui.Text(c, "订阅与额度新设计暂缓").FontSize(mila.FontSection)
	case "archive":
		v := &d.Archive.Views[0]
		mila.ArchiveList(c, &v.List, mila.ArchiveListOptions{Label: "归档", Rows: v.Rows, Height: 400})
	}
}
func (d *WorkbenchScenesDemo) terminalBody(c *ui.Context, p *terminalDemoPane, title string) {
	header := mila.PanelHeaderOptions{}
	if p == d.Shell {
		header = d.toolHeader()
	}
	p.surface.View(c, mila.TerminalSurfaceOptions{Ref: p.surface.Session.Ref, Title: title, Header: header, Unavailable: p.failure, Fit: func(ref mila.TerminalRef) {
		if original := d.terminalSlot(ref); original != nil {
			d.Terminal.ack(*original)
		}
	}, Reconnect: d.reconnectTerminal, Release: func(ref mila.TerminalRef) {
		if original := d.terminalSlot(ref); original != nil {
			d.Terminal.closePane(*original)
		}
	}})
	// Test feed and facts live behind a disclosure; no process is launched.
	ui.Collapsible(c, "合成终端测试", &d.TestOpen, func() {
		mila.QueryBar(c, func() {
			action(c, "wb-ansi", "送入合成 ANSI", mila.ButtonStyle{Size: mila.Small}, func() { p.conn.feed(terminalDemoANSI) })
			action(c, "wb-ack", "确认原尺寸", mila.ButtonStyle{Size: mila.Small}, func() { d.Terminal.ack(p) })
			action(c, "wb-unknown", "输入结果未知", mila.ButtonStyle{Size: mila.Small}, func() { p.conn.mu.Lock(); p.conn.known = false; p.conn.mu.Unlock(); d.Terminal.refresh(p) })
		})
	})
}

// Terminal actions resolve their captured source, never the current tab. A
// replaced source cannot release or acknowledge its successor.
func (d *WorkbenchScenesDemo) terminalSlot(ref mila.TerminalRef) **terminalDemoPane {
	if d.closed {
		return nil
	}
	if d.Shell.surface.Session.Ref == ref {
		return &d.Shell
	}
	for _, s := range d.Sessions {
		if s.Core.surface.Session.Ref == ref {
			return &s.Core
		}
	}
	return nil
}

func (d *WorkbenchScenesDemo) reconnectTerminal(ref mila.TerminalRef) {
	slot := d.terminalSlot(ref)
	if slot == nil {
		return
	}
	d.Terminal.closePane(*slot)
	d.Terminal.version++
	ref.Source = fmt.Sprintf("%s-reconnect-%d", ref.CoreOrShell, d.Terminal.version)
	ref.Version = fmt.Sprint(d.Terminal.version)
	*slot = d.Terminal.newPaneRef(ref)
	d.SetAppearance(d.Appearance)
}
func (d *WorkbenchScenesDemo) statistics(c *ui.Context, s *workbenchSession) {
	p := &s.Preferences
	for i, label := range []string{"工作中", "轮尾", "会话"} {
		c.Key(label)
		ui.Collapsible(c, label, &s.StatsOpen[i], func() {
			profile := p.Profiles[i]
			mila.StatisticsPreferences(c, profile, mila.StatisticsPreferencesOptions{OnChange: func(q mila.StatisticsPreferenceChange) {
				d.publish(func() { profile.Receive(q, mila.Confirmed, "合成本窗采用") })
			}})
		})
	}
	mila.WorkingBar(c, mila.WorkingBarOptions{MetricsOptions: mila.MetricsOptions{Slot: p.Working.Ref, Snapshot: p.Working, IDs: p.Profiles[0].IDs()}, Visible: true, Status: "运行中", AnimateActivity: d.Visible && !d.Home && !d.ToolClosed && d.Tool == "statistics", ReduceMotion: d.Reading.ReduceMotion})
	mila.RoundMetrics(c, mila.MetricsOptions{Slot: p.Round.Ref, Snapshot: p.Round, IDs: p.Profiles[1].IDs()})
	mila.SessionStatistics(c, mila.SessionStatisticsOptions{Slot: p.Session.Ref, State: p.SessionState, Snapshot: p.Session, IDs: p.Profiles[2].IDs()})
}

func (d *WorkbenchScenesDemo) toolHeader() mila.PanelHeaderOptions {
	return mila.PanelHeaderOptions{Expanded: d.Expanded, Expand: func() { d.Expanded = !d.Expanded }, Close: func() { d.ToolClosed = true; d.Expanded = false; d.Pane = mila.WorkbenchConversation }}
}
