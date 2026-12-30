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
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/planreview"
)

func planReviewEntry() CatalogEntry {
	name := galleryText("zh-Hans", "catalog_plan_review_name")
	return CatalogEntry{key: "plan-review", Name: name, ShortName: name, Purpose: galleryText("zh-Hans", "catalog_plan_review_purpose"), Category: "Mila 专用组合", Topic: "plan-review", Guide: "plan-review", sourceFile: "plan_review.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		sections: func(st *State) documentDetail {
			l := planLanguage(i18n.IsChineseLocale(st.locale))
			return documentDetail{Stages: []documentStage{
				{ID: "review", Inset: 8, Title: l.t("Review a proposal", "从计划到执行"), Preview: func(w float32) { localizedPlanDemo(func(lang planLanguage) { lang.workflow(w) }) }},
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
			l.t("## 1. Record progress\n\nKeep the original file. Keep the original file.\n\n- Store the file ID, offset and checksum.\n  - Write to a temporary file first.\n  - Rename after verification.\n- Show the last successful checkpoint.", "## 1. 记录进度\n\n保留原文件。保留原文件。\n\n- 保存文件标识、偏移和校验值。\n  - 先写进临时文件。\n  - 校验通过后再重命名。\n- 显示最近一次成功保存的位置。") + "\n\n" +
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

func (l planLanguage) workflow(w float32) {
	c := ui.Current()
	restart := ui.NewSignal(0)
	ui.DynamicOn(restart.Get, func(int) {
		open := ui.NewSignal[*planTurn](nil)
		var turns *ui.Signal[[]*planTurn]
		var cancel func()
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
		write := func(p planreview.Plan) *planTurn {
			full := p.Markdown
			parts := strings.Split(full, "\n\n")
			p.Phase = planreview.Writing
			p.Markdown = strings.Join(parts[:min(2, len(parts))], "\n\n")
			t := &planTurn{plan: ui.NewSignal(&p)}
			if turns == nil {
				turns = ui.NewSignalFunc([]*planTurn{t}, nil)
			} else {
				turns.Set(append(turns.Peek(), t))
			}
			i := 2
			var next func()
			next = func() {
				i++
				update := p
				update.Markdown = strings.Join(parts[:min(i, len(parts))], "\n\n")
				if i >= len(parts) {
					update.Phase = planreview.Ready
				} else {
					cancel = c.After(240*time.Millisecond, next)
				}
				t.plan.Set(&update)
			}
			cancel = c.After(320*time.Millisecond, next)
			return t
		}
		write(l.sample())
		ui.Row().Style(s.Width(s.Fill), s.Height(640), s.Gap(theme.SpaceControl)).Children(func() {
			chat := ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).FollowEnd()
			chat.Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceControl)).Children(func() {
					ui.Text(l.t("Can we resume a large export after a network outage?", "大文件导出时如果断网，能接着下载吗？")).Style(theme.TextRoleStyle(theme.TextSubheading))
					ui.For(turns.Get, func(t *planTurn) string { return t.plan.Peek().Version }, func(t *planTurn) {
						planreview.Card(&t.state, planreview.CardOptions{Plan: t.plan.Get, OnOpen: func() { open.Set(t) }, OnDecide: func(d planreview.Decision) {
							p := *t.plan.Peek()
							p.Phase = planreview.Submitting
							t.plan.Set(&p)
							cancel = c.After(720*time.Millisecond, func() {
								result := p
								result.Phase = planreview.Decided
								result.Result = l.t("Execution started", "已开始执行")
								switch d.Action {
								case planreview.Reject:
									result.Result = l.t("Rejected", "已拒绝")
								case planreview.NewSession:
									result.Result = l.t("Started in a new session", "已在新会话中开始执行")
								case planreview.Revise:
									result.Phase = planreview.Replaced
									result.Result = l.t("Revision requested", "已要求修改")
								}
								t.plan.Set(&result)
								if d.Action == planreview.Revise {
									fresh := l.sample()
									fresh.Version = fmt.Sprintf("v%d", len(turns.Peek())+1)
									fresh.Markdown = d.Markdown + "\n\n" + l.t("## Recovery drill\n\nSimulate two consecutive disconnects. Verify that no bytes are written twice.", "## 断网演练\n\n模拟两次连续断网，确认恢复后不会重复写入。")
									latest := write(fresh)
									if open.Peek() == t {
										open.Set(latest)
									}
								}
							})
						}})
					})
					button.ActionGroup().Children(func() {
						button.Button(l.t("Replay", "重新演示"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() { restart.Set(restart.Peek() + 1) })
					})
				})
			})
			ui.DynamicOn(open.Get, func(t *planTurn) {
				if t == nil {
					return
				}
				surface.InfoCard().Style(s.Padding(0), s.Width(s.Percent(50)), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
					planreview.Panel(&t.state, planreview.PanelOptions{Plan: t.plan.Get, OnClose: func() { open.Set(nil) }})
				})
			})
		})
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
					surface.InfoCard().Style(s.Padding(0), s.Width(s.Percent(50)), s.MinWidth(0), s.Height(420)).Children(func() {
						planreview.Panel(st, planreview.PanelOptions{Plan: func() *planreview.Plan { return &p }})
					})
				})
				continue
			case 2:
				ui.Current().Post(func() {
					st.Restore(&p, planreview.Decision{ID: p.ID, Version: p.Version, Overall: l.t("Add a test for low disk space.", "补一项磁盘空间不足的测试。")})
				})
			case 3:
				p.Phase = planreview.Submitting
			case 4:
				p.Error = l.t("Could not send. Try again.", "提交失败，请重试。")
			case 5:
				p.Phase = planreview.Decided
				p.Result = l.t("Executed", "已执行")
			case 6:
				p.Phase = planreview.Replaced
				p.Result = l.t("Revision requested", "已要求修改")
			case 7:
				p.Choices = append(p.Choices, planreview.Choice{Action: "pilot", Label: l.t("Pilot", "小范围试用"), Description: l.t("Enable for one queue", "只给一个队列启用")}, planreview.Choice{Action: "all", Label: l.t("Full rollout", "全部启用"), Description: l.t("Enable for all queues", "给所有队列启用")})
			}
			planreview.Card(st, planreview.CardOptions{Plan: func() *planreview.Plan { return &p }, OnDecide: func(planreview.Decision) {}})
		}
	})
}
