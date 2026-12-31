package gallery

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/approval"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/planreview"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
	"github.com/mira-lake/mila-ui/x/shell"
	"github.com/mira-lake/mila-ui/x/speechbubble"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func planReviewEntry() CatalogEntry {
	name := galleryText("zh-Hans", "catalog_plan_review_name")
	return CatalogEntry{key: "plan-review", Name: name, ShortName: name, Purpose: galleryText("zh-Hans", "catalog_plan_review_purpose"), Category: "Mila 专用组合", Topic: "plan-review", Guide: "plan-review", sourceFile: "plan_review.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		sections: func(st *State) documentDetail {
			l := planLanguage(i18n.IsChineseLocale(st.locale))
			return documentDetail{Stages: []documentStage{
				{ID: "review", OriginalSizeKey: "plan-review-original-size", DirectStage: true, Title: l.t("Review a proposal", "从计划到执行"), Preview: func(w float32) { localizedPlanDemo(func(lang planLanguage) { lang.workflow(st, w, false) }) }},
				{ID: "states", Title: l.t("Review states", "审阅状态"), Preview: func(w float32) { localizedPlanDemo(func(lang planLanguage) { lang.states() }) }},
			}, Code: compiledExample("PlanReview-01")}
		}}
}

func localizedPlanDemo(build func(planLanguage)) {
	c := ui.Current()
	ui.DynamicOn(func() planLanguage { return planLanguage(i18n.IsChineseLocale(c.Locale())) }, build)
}

type planLanguage bool

func (l planLanguage) t(en, zh string) string {
	if l {
		return zh
	}
	return en
}

func (l planLanguage) sample() planreview.Plan {
	title := l.t("Resume interrupted exports", "导出中断后继续下载")
	return planreview.Plan{ID: "exports", Version: "v1", Title: title, Phase: planreview.Ready, AllowReject: true, Choices: []planreview.Choice{{Action: planreview.NewSession}},
		Markdown: "# " + title + "\n\n" + l.t("Save progress after each chunk. On reconnect, resume from the last verified byte and skip completed chunks.", "每写完一段就保存进度。网络恢复后，从上一次校验通过的位置继续，不重复下载已完成的部分。") + "\n\n" +
			l.t("## 1. Record progress\n\nKeep the original file.\n\n- Store the file ID, offset and checksum.\n  - Write to a temporary file first.\n  - Rename after verification.\n- Show the last successful checkpoint.", "## 1. 记录进度\n\n保留原文件。\n\n- 保存文件标识、偏移和校验值。\n  - 先写进临时文件。\n  - 校验通过后再重命名。\n- 显示最近一次成功保存的位置。") + "\n\n" +
			l.t("## 2. Recover safely\n\n| Event | Response |\n| --- | --- |\n| Offline | Wait for connection |\n| File changed | Ask before restarting |\n| Disk full | Keep partial output |", "## 2. 恢复下载\n\n| 情况 | 处理方式 |\n| --- | --- |\n| 离线 | 等待恢复连接 |\n| 文件变化 | 询问是否重新开始 |\n| 空间不足 | 保留已写入的内容 |") + "\n\n" +
			"```go\nif saved.ID == file.ID {\n    return resume(saved.Offset)\n}\nreturn confirmRestart()\n```\n\n" +
			l.t("## 3. Verify the result\n\n- [x] Prepare a large sample file\n- [ ] Disconnect halfway and reconnect twice\n- [ ] Compare the checksums with a fresh export\n\n## 4. Roll out gradually\n\nStart with a single queue. Monitor retries and completion time for a day. Stop if failures increase.\n\n[Recovery checklist](#3-verify-the-result)", "## 3. 验证结果\n\n- [x] 准备大文件样本\n- [ ] 下载到一半断网，再连续重连两次\n- [ ] 与完整导出的文件比对校验值\n\n## 4. 分批启用\n\n先给一个队列开启，观察一天的重试次数和完成时间。若失败率上升，暂停扩大范围。\n\n[回看验证清单](#3-验证结果)")}
}

type planTurn struct {
	state planreview.State
	plan  *ui.Signal[*planreview.Plan]
}

func planReviewPreview(locale string) {
	p := planLanguage(i18n.IsChineseLocale(locale)).sample()
	p.Phase = planreview.Writing
	planreview.Card(&planreview.State{}, planreview.CardOptions{Plan: func() *planreview.Plan { return &p }})
}

func (st *State) planReviewOriginalSize() {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		st.originalSizeHeader("plan-review-original-size-back")
		localizedPlanDemo(func(l planLanguage) { l.workflow(st, c.Size().Peek().Width, true) })
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		if !c.ShortcutRepeated() {
			st.closeOriginalSize()
		}
	})
}

type planStep int

const (
	readExport planStep = iota
	readProgress
	searchOffsets
	reviewProposal
	editExport
	checkExport
	checkedExport
	declinedExport
)

type planReviewDemo struct {
	lang     planLanguage
	turns    *ui.Signal[[]*planTurn]
	open     *ui.Signal[*planTurn]
	step     *ui.Signal[planStep]
	approval approval.State
	timer    *ui.Signal[*planTimer]
}

type planTimer struct {
	delay time.Duration
	run   func()
}

func (d *planReviewDemo) after(delay time.Duration, run func()) {
	d.timer.Set(&planTimer{delay, run})
}

func newPlanDemo(l planLanguage) *planReviewDemo {
	d := &planReviewDemo{
		lang: l, open: ui.NewSignal[*planTurn](nil), turns: ui.NewSignalFunc([]*planTurn(nil), nil),
		step: ui.NewSignal(readExport),
	}
	d.approval.SetOpen(true)
	var inspect func()
	inspect = func() {
		d.step.Set(d.step.Peek() + 1)
		if d.step.Peek() == reviewProposal {
			d.write(l.sample())
		} else {
			d.after(360*time.Millisecond, inspect)
		}
	}
	d.timer = ui.NewSignal(&planTimer{360 * time.Millisecond, inspect})
	return d
}

func (d *planReviewDemo) write(p planreview.Plan) *planTurn {
	parts := strings.Split(p.Markdown, "\n\n")
	p.Phase = planreview.Writing
	p.Markdown = strings.Join(parts[:min(2, len(parts))], "\n\n")
	t := &planTurn{plan: ui.NewSignal(&p)}
	d.turns.Set(append(d.turns.Peek(), t))
	i := 2
	var next func()
	next = func() {
		i++
		update := p
		update.Markdown = strings.Join(parts[:min(i, len(parts))], "\n\n")
		if i >= len(parts) {
			update.Phase = planreview.Ready
		} else {
			d.after(240*time.Millisecond, next)
		}
		t.plan.Set(&update)
	}
	d.after(320*time.Millisecond, next)
	return t
}

func (d *planReviewDemo) decide(t *planTurn, choice planreview.Decision) {
	l := d.lang
	p := *t.plan.Peek()
	p.Phase, p.Action = planreview.Submitting, choice.Action
	t.plan.Set(&p)
	d.after(720*time.Millisecond, func() {
		result := p
		result.Phase = planreview.Decided
		if choice.Action == planreview.Revise {
			result.Phase = planreview.Replaced
		}
		t.plan.Set(&result)
		switch choice.Action {
		case planreview.Revise:
			fresh := l.sample()
			fresh.Version = fmt.Sprintf("v%d", len(d.turns.Peek())+1)
			fresh.Markdown = choice.Markdown + "\n\n" + l.t("## Recovery drill\n\nSimulate two consecutive disconnects. Verify that no bytes are written twice.", "## 断网演练\n\n模拟两次连续断网，确认恢复后不会重复写入。")
			latest := d.write(fresh)
			if d.open.Peek() == t {
				d.open.Set(latest)
			}
		case planreview.Execute:
			d.step.Set(editExport)
			d.after(1100*time.Millisecond, func() { d.step.Set(checkExport) })
		}
	})
}

func (d *planReviewDemo) tool(step planStep, name, summary, detail string, icon *ui.SVG, tone toolcall.IconTone) {
	ui.Show(func() bool { return d.step.Get() >= step }, func() {
		running := func() bool { return d.step.Get() == step }
		toolcall.ToolCall(ui.NewSignal(false), toolcall.Options{
			Name: prop.Str(name), Summary: prop.Str(summary), Icon: icon, IconTone: tone, Style: toolcall.Outlined,
			Busy: running, Succeeded: func() bool { return !running() },
			Status: func() string {
				if running() {
					return d.lang.t("Running", "进行中")
				}
				return d.lang.t("Done", "已完成")
			},
			Detail: func() { ui.Text(detail).Style(s.Width(s.Fill)) },
		})
	})
}

func (d *planReviewDemo) conversation() {
	l := d.lang
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceTight)).Children(func() {
		speechbubble.Bubble(speechbubble.Options{Text: prop.Str(l.t("Can we resume a large export after a network outage?", "大文件导出时如果断网，能接着下载吗？")), MaxWidth: 348})
		read := l.t("Read", "读取文件")
		d.tool(readExport, read, "export.go", l.t("Downloads restart at byte zero.", "下载中断后会从文件开头重试。"), icons.FileText(), toolcall.IconInspect)
		d.tool(readProgress, read, "progress.go", l.t("Each chunk has a checksum.", "每个分块都有校验值。"), icons.FileText(), toolcall.IconInspect)
		d.tool(searchOffsets, l.t("Search", "搜索"), "lastOffset", l.t("The queue stores the last verified offset.", "队列保存了上一次校验通过的位置。"), icons.Search(), toolcall.IconInspect)
		ui.Show(func() bool { return d.step.Get() >= reviewProposal }, func() {
			speechbubble.Bubble(speechbubble.Options{Text: prop.Str(l.t("Yes. We can resume from a saved checkpoint.", "可以。网络恢复后，从上次保存的位置接着下载。")), Alignment: speechbubble.Start, Unframed: true}).Style(s.Padding(theme.SpaceMicro, 0))
		})
		ui.For(d.turns.Get, func(t *planTurn) string { return t.plan.Peek().Version }, func(t *planTurn) {
			planreview.Card(&t.state, planreview.CardOptions{
				Plan: t.plan.Get, OnOpen: func() { d.open.Set(t) },
				OnDecide: func(choice planreview.Decision) { d.decide(t, choice) },
			})
		})
		d.tool(editExport, l.t("Edit", "修改文件"), "export.go", l.t("Resume from the last verified offset.", "从上次校验通过的位置继续下载。"), icons.FilePen(), toolcall.IconMutate)
		ui.Show(func() bool { return d.step.Get() >= checkExport }, d.check)
	})
}

func (d *planReviewDemo) check() {
	l := d.lang
	ui.DynamicOn(d.step.Get, func(step planStep) {
		o := approval.Options{
			Name: prop.Str(l.t("Command", "运行命令")), Summary: prop.Str(l.t("Test resuming downloads", "验证断网续传")),
			Icon: icons.Terminal(), IconTone: toolcall.IconExecute, Command: &approval.Command{CWD: "transfer-service", Text: "go test ./export -run TestResume"},
		}
		if step == checkExport {
			o.Attention = prop.Flag(true)
			o.Status = prop.Str(l.t("Needs approval", "等待审批"))
			finish := func(next planStep) func() {
				return func() {
					d.approval.SetOpen(true)
					d.step.Set(next)
				}
			}
			o.Actions = []approval.Action{
				{Key: "plan-deny", Label: l.t("Reject", "拒绝"), OnClick: finish(declinedExport)},
				{Key: "plan-allow", Label: l.t("Allow", "允许"), Primary: true, OnClick: finish(checkedExport)},
			}
		} else if step == declinedExport {
			o.Status = prop.Str(l.t("Rejected", "已拒绝"))
			o.Note = prop.Str(l.t("Command skipped. No tests were run.", "已跳过命令，未运行测试。"))
		} else {
			o.Succeeded = prop.Flag(true)
			o.Status = prop.Str(l.t("Passed", "已通过"))
			o.Note = prop.Str(l.t("Both reconnect tests passed.", "两次断网后都成功续传，测试通过。"))
		}
		approval.Card(&d.approval, o)
	})
}

func (l planLanguage) workflow(st *State, w float32, full bool) {
	const (
		sidebarBreakpoint = 1010
		splitBreakpoint   = 716
		planShare         = .45
	)
	c := ui.Current()
	restart := ui.NewSignal(0)
	ui.DynamicOn(restart.Get, func(int) {
		// The gallery remounts a detail when it moves into the full window.
		demo := st.planReview
		if demo == nil || demo.lang != l || st.Browser.ModuleStageOnly {
			demo = newPlanDemo(l)
			if !st.Browser.ModuleStageOnly {
				st.planReview = demo
			}
		}
		open := demo.open
		ui.OnCleanup(func() {
			if st.planReview == demo {
				if !full && st.Browser.OriginalSizeOpen || full && st.Browser.RestoreOriginalSizeFocus {
					return
				}
				st.planReview = nil
			}
		})
		// Retain the next step across preview switches, but only run its timer while mounted.
		ui.Watch(demo.timer.Get, func(timer, _ *planTimer) {
			if timer != nil {
				ui.OnCleanup(c.After(timer.delay, func() {
					demo.timer.Set(nil)
					timer.run()
				}))
			}
		})
		stage := ui.Column().Key("plan-window").Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip))
		if full {
			stage.Style(s.Grow(1))
		} else {
			stage.Style(s.Height(720), theme.Style(func(t *theme.Tokens) s.Attr {
				return s.Of(s.BorderWidth(1), s.BorderColor(t.PanelBorder()), s.Radius(t.Radius.Panel))
			}))
		}
		size := stage.Size()
		width := func() float32 {
			if actual := size.Get().Width; actual > 0 {
				return actual
			}
			return w
		}
		sidebar := ui.NewSignal(float32(176))
		initial := w
		if w >= sidebarBreakpoint {
			initial -= sidebar.Peek()
		}
		tool := ui.NewSignal(initial * planShare)
		navToggle := ui.NewSignal(false)
		navClosed := func() bool { return (width() < sidebarBreakpoint) != navToggle.Get() }
		ui.Watch(width, func(next, prev float32) {
			if (next < sidebarBreakpoint) != (prev < sidebarBreakpoint) {
				navToggle.Set(false)
			}
		})
		availableWidth := func() float32 {
			if navClosed() {
				return width()
			}
			return width() - sidebar.Get()
		}
		ui.Watch(availableWidth, func(next, prev float32) { tool.Set(next * planShare) })
		overlay := func() bool {
			return availableWidth() < splitBreakpoint
		}
		coverConversation := func() bool { return overlay() && open.Get() != nil }
		panel := func() {
			ui.DynamicOn(open.Get, func(t *planTurn) {
				if t != nil {
					pane := planreview.Panel(&t.state, planreview.PanelOptions{Plan: t.plan.Get, OnClose: func() { open.Set(nil) }})
					if ui.Untrack(overlay) {
						pane.TabStop(false).Focus(ui.FocusOptions{PreventScroll: true})
					}
				}
			})
		}
		stage.Children(func() {
			shell.Layout(shell.Options{
				RailWidth: theme.BorderWidthBase, TitleBarHeight: 40, NavigationWidth: sidebar, NavigationReset: 176, NavigationMin: 146, NavigationMax: 240, NavigationClosed: navClosed,
				ToolWidth: tool, ToolReset: initial * planShare, ToolMin: 320, ToolMaxRatio: .58, ConversationMin: 380,
				ToolClosed: func() bool { return open.Get() == nil || overlay() },
			}, shell.Slots{
				TitleBar: func() {
					l.titleBar(func() { navToggle.Set(!navToggle.Peek()) }, func() {
						if st.planReview == demo {
							st.planReview = nil
						}
						restart.Set(restart.Peek() + 1)
					})
				},
				Navigation: func() { l.sessions() },
				Conversation: func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.Overflow(s.Clip), s.Background(theme.Color(func(t *theme.Tokens) s.Color { return t.Surface.Canvas }))).Children(func() {
						var canvas sessioncanvas.State
						canvas.FollowLatest()
						sessioncanvas.Canvas(&canvas, sessioncanvas.Options{
							MaxWidth: 600, BodyPaddingX: theme.SpaceGroup, BodyPaddingTop: theme.SpaceSection, Body: demo.conversation,
							BottomDock: func() {
								input := composer.NewState()
								ui.OnCleanup(func() { input.Close() })
								hint := prop.Str(l.t("Message", "输入消息"))
								composer.Composer(input, composer.Options{Label: hint, Placeholder: hint, MinLines: 1, MaxLines: 3, DisableExpand: true, DisablePlanMode: true, SubmitDisabled: prop.Flag(true)})
							},
						}).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).IgnoreInput(coverConversation).AccessHidden(coverConversation)
						ui.Show(coverConversation, func() {
							ui.Column().Key("plan-overlay").Style(s.Position(s.Absolute), s.InsetEnd(0), s.Top(0), s.Bottom(0), s.Width(s.Percent(95)), s.MaxWidth(480), s.ZIndex(5), s.BorderWidth(0, 0, 0, 1), s.BorderColor(theme.Color(func(t *theme.Tokens) s.Color { return t.PanelBorder() }))).Children(panel)
						})
					})
				},
				Tool: func() { ui.Show(func() bool { return !overlay() }, panel) },
			}).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	})
}

func (l planLanguage) titleBar(toggle, replay func()) {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Padding(0, theme.SpaceTight), s.Gap(theme.SpaceTight), s.Background(theme.Color(func(t *theme.Tokens) s.Color { return t.Surface.Subtle }))).Children(func() {
		quiet := button.Style{Variant: button.Quiet, Size: button.Small}
		button.IconButton(l.t("Toggle conversations", "展开或收起会话列表"), icons.PanelLeft(), quiet).Key("plan-sessions").OnClick(toggle)
		ui.Text(l.t("Conversation", "对话")).Style(theme.TextRoleStyle(theme.TextLabel), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		button.Button(l.t("Replay", "重新演示"), button.Options{Icon: icons.RotateCcw, Style: quiet}).OnClick(replay)
	})
}

func (l planLanguage) sessions() {
	label := l.t("Conversations", "会话")
	ui.Column().Role(ui.RoleNavigation).Label(label).Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(theme.SpaceMicro), s.Padding(theme.SpaceGroup, theme.SpaceTight), s.Background(theme.Color(func(t *theme.Tokens) s.Color { return t.Surface.Subtle }))).Children(func() {
		ui.Text(label).Style(theme.TextRoleStyle(theme.TextCaption), s.Padding(theme.SpaceMicro, theme.SpaceTight), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Muted })))
		for i, name := range []string{l.t("Resume downloads", "断网续传"), l.t("Export queue", "导出队列排序"), l.t("Cache cleanup", "清理过期缓存"), l.t("Retry limits", "重试次数上限")} {
			list.Row(list.Item{ID: name, Title: name, Icon: icons.MessageSquare()}, list.RowOptions{Selected: prop.Flag(i == 0)})
		}
	})
}

func (l planLanguage) states() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceControl)).Children(func() {
		for i := range 8 {
			p := l.sample()
			st := &planreview.State{}
			switch i {
			case 0:
				p.Phase = planreview.Writing
			case 1:
				quote := l.t("Save progress after each chunk", "每写完一段就保存进度")
				ui.Current().Post(func() {
					st.Restore(&p, planreview.Decision{
						ID: p.ID, Version: p.Version,
						Edits:    []planreview.Edit{{Original: "# " + p.Title, Replacement: "# " + l.t("Resume exports safely", "安全地恢复导出")}},
						Comments: []planreview.Comment{{Offset: strings.Index(p.Markdown, quote), End: utf8.RuneCountInString(quote), Quote: quote, Text: l.t("Which fields should we save?", "要保存哪些字段？")}},
					})
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.SpaceControl)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						planreview.Card(st, planreview.CardOptions{Plan: func() *planreview.Plan { return &p }, OnDecide: func(planreview.Decision) {}})
					})
					ui.Column().Style(s.Width(s.Percent(50)), s.MinWidth(0), s.Height(420)).Children(func() {
						planreview.Panel(st, planreview.PanelOptions{Plan: func() *planreview.Plan { return &p }})
					})
				})
				continue
			case 2:
				ui.Current().Post(func() {
					st.Restore(&p, planreview.Decision{ID: p.ID, Version: p.Version, Overall: l.t("Add a test for low disk space.", "补一项磁盘空间不足的测试。")})
				})
			case 3:
				p.Phase, p.Action = planreview.Submitting, planreview.Execute
			case 4:
				p.Error = l.t("Could not send. Try again.", "提交失败，请重试。")
			case 5:
				p.Phase, p.Action = planreview.Decided, planreview.Execute
				p.Result = l.t("Executed", "已执行")
			case 6:
				p.Phase, p.Action = planreview.Replaced, planreview.Revise
				p.Result = l.t("Revision requested", "已要求修改")
			case 7:
				p.Choices = append(p.Choices, planreview.Choice{Action: "pilot", Label: l.t("Pilot", "小范围试用"), Description: l.t("Enable for one queue", "只给一个队列启用")}, planreview.Choice{Action: "all", Label: l.t("Full rollout", "全部启用"), Description: l.t("Enable for all queues", "给所有队列启用")})
			}
			planreview.Card(st, planreview.CardOptions{Plan: func() *planreview.Plan { return &p }, OnDecide: func(planreview.Decision) {}})
		}
	})
}
