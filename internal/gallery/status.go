package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type localObject struct {
	Content string
	Notice  mila.CollectionStatus
}
type statusDemo struct {
	Key                            ui.Key
	Hits                           int
	Amount                         int
	Total                          int
	Task                           int
	Paused, Interrupted, Estimated bool
	Value                          int
	TaskUnknown, Reduced           bool
	Missing, Stale                 bool
	Target                         int
	Objects                        [2]localObject
	Draft                          string
	Receipt                        mila.SaveState
	Transient                      bool
	Intent                         string
}

func newStatus() statusDemo {
	return statusDemo{Key: ui.KeyF6, Amount: 30, Total: 100, Task: 25, Value: 999, Draft: "相邻输入保留", Objects: [2]localObject{{Content: "甲对象的合成旧内容", Notice: mila.CollectionStatus{Count: 1}}, {Notice: mila.CollectionStatus{Unknown: true}}}}
}
func (d *statusDemo) keyHint() string {
	if d.Key == 0 {
		return "未分配"
	}
	return fmt.Sprintf("F%d", int(d.Key-ui.KeyF1)+1)
}
func (s *State) status(c *ui.Context) {
	d := &s.Status
	trigger := func() { d.Hits++ }
	if s.Page == 16 && d.Key != 0 {
		c.OnWindowShortcut(0, d.Key, trigger)
	}
	title := pageNames[s.Page]
	if s.Page == 18 {
		title = "稳定值与时间来源"
	}
	ui.Text(c, title).FontSize(mila.FontTitle).FontWeight(600)
	switch s.Page {
	case 16:
		section(c, "文字说明状态", "静态标记没有点击动作；合成数量未知与真0分别表达。", func() {
			mila.ActionGroup(c).Children(func() {
				ui.Badge(c, "已观测")
				ui.Badge(c, "数量未知")
				ui.Badge(c, "0 项")
				ui.Badge(c, "未实现")
			})
			ui.Text(c, "! 暂时无法读取这个具有较长中文名称的对象；请保留当前内容并稍后核对").TextColor(c.Theme().Warning)
			mila.ActionGroup(c).Children(func() {
				c.Key("local-key")
				b := mila.StyleButton(c, ui.Button(c, "本地计数动作"), mila.ButtonStyle{}).OnClick(trigger)
				if d.Key != 0 {
					b.KeyShortcuts(0, d.Key)
				}
				mila.Kbd(c, d.keyHint())
				action(c, "rebind", "换绑 F6 / F7", mila.ButtonStyle{}, func() {
					if d.Key == ui.KeyF7 {
						d.Key = ui.KeyF6
					} else {
						d.Key = ui.KeyF7
					}
				})
				action(c, "unassign", "取消分配", mila.ButtonStyle{}, func() { d.Key = 0 })
			})
			ui.Text(c, fmt.Sprintf("本地动作次数：%d", d.Hits)).FontFeatures("tnum")
		})
	case 17:
		section(c, "容量不是完成率", "明确合成样本 · MiB；组成、剩余与任务分母分别给出。", func() {
			mila.ActionGroup(c).Children(func() {
				action(c, "capacity-zero", "占用设为0", mila.ButtonStyle{}, func() { d.Amount = 0 })
				action(c, "capacity-add", "占用增加10", mila.ButtonStyle{Disabled: d.Total <= 0}, func() { d.Amount = min(d.Total, d.Amount+10) })
				action(c, "denominator", "总量已知 / 未知 / 0", mila.ButtonStyle{}, func() {
					switch d.Total {
					case 100:
						d.Total = -1
					case -1:
						d.Total = 0
						d.Amount = 0
					default:
						d.Total = 100
					}
				})
			})
			if d.Total > 0 {
				ui.Text(c, fmt.Sprintf("占用 %d / %d MiB · 剩余 %d MiB", d.Amount, d.Total, d.Total-d.Amount))
				ui.Meter(c, float64(d.Amount), 0, float64(d.Total), nil).FillWidth().Label("容量占用")
			} else {
				ui.Text(c, fmt.Sprintf("占用 %d MiB · 总量%s", d.Amount, map[bool]string{true: "未知", false: "0 MiB，比例不适用"}[d.Total < 0])).Role(ui.RoleStatus)
			}
			cache := min(10, d.Amount)
			data := d.Amount - cache
			mila.CompositionBar(c, float64(d.Total), []mila.CompositionPart{{Text: fmt.Sprintf("资料 %d MiB", data), Amount: float64(data), Color: c.Theme().Accent}, {Text: fmt.Sprintf("缓存 %d MiB", cache), Amount: float64(cache), Color: c.Theme().Warning}}, "组成比例不可用；分母未知或为0")
			taskLabel := fmt.Sprintf("本地任务 %d / 100 项", d.Task)
			if d.TaskUnknown {
				taskLabel = fmt.Sprintf("已完成 %d 项 · 执行总量未知", d.Task)
			}
			ui.Text(c, taskLabel).FontFeatures("tnum")
			if d.TaskUnknown {
				ui.Text(c, "执行总量未知 · 不表示已完成")
				if !d.Reduced && !c.Preferences().ReduceMotion && !d.Paused && !d.Interrupted {
					ui.Progress(c, -1).FillWidth().Label("合成任务总量未知")
				}
			} else {
				ui.Progress(c, float64(d.Task)/100).FillWidth().Label("合成任务完成量")
			}
			ui.Text(c, fmt.Sprintf("暂停：%t · 中断：%t · 估算：%t", d.Paused, d.Interrupted, d.Estimated))
			mila.ActionGroup(c).Children(func() {
				action(c, "step-task", "完成10项", mila.ButtonStyle{Disabled: d.Paused || d.Interrupted}, func() { d.Task = min(100, d.Task+10) })
				ui.Checkbox(c, &d.TaskUnknown, "执行总量未知")
				ui.Checkbox(c, &d.Reduced, "减少活动动画")
				ui.Checkbox(c, &d.Paused, "暂停")
				ui.Checkbox(c, &d.Interrupted, "中断")
				ui.Checkbox(c, &d.Estimated, "估算")
			})
		})
	case 18:
		section(c, "稳定字段，来源可查", "固定合成快照；没有时钟、后台计量或入场动画。", func() {
			mila.ActionGroup(c).Children(func() {
				action(c, "value-update", "更新合成值", mila.ButtonStyle{}, func() {
					if d.Value == 999 {
						d.Value = 1000
					} else {
						d.Value = 999
					}
				})
				action(c, "value-zero", "值设为0", mila.ButtonStyle{}, func() { d.Value = 0; d.Missing = false })
				ui.Checkbox(c, &d.Missing, "值缺失")
				ui.Checkbox(c, &d.Stale, "样本过期")
			})
			q := "观测 · 合成快照"
			if d.Stale {
				q = "过期 · 最后合成快照"
			}
			ui.Row(c).Wrap().Gap(24).Children(func() {
				c.Key("stable-count")
				mila.StableValue(c, mila.ValueOptions{Label: "条目数", Value: fmt.Sprint(d.Value), Known: !d.Missing, Missing: "未提供", Quality: q, MinWidth: 120, Detail: "单位：项 · 整数精度 · 来源：本地合成样本"})
				c.Key("stable-duration")
				mila.StableValue(c, mila.ValueOptions{Label: "时长", Value: (186200 * time.Millisecond).String(), Known: true, Quality: "估算", MinWidth: 120, Detail: "精确值：186200 ms · 精度：100 ms · 合成样本"})
			})
			c.Key("stable-time")
			mila.StableValue(c, mila.ValueOptions{Label: "采样时间", Value: time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC).Format(time.RFC3339), Known: true, Detail: "时区：UTC · 秒精度 · 来源：固定合成快照，不表示当前时间"})
			c.Key("stable-exact")
			mila.StableValue(c, mila.ValueOptions{Label: "长精确值", Known: true, Value: "12345678901234567890.123456789", Detail: "单位：合成单位 · 原始精度：9位小数 · 来源：本地固定字符串，无浮点转换"})
		})
	case 19:
		section(c, "局部回执保留编辑现场", "所有动作与回包均为手动本地模拟；换目标只显示该对象数据。", func() {
			c.Key("adjacent-draft")
			mila.StyleInput(c, ui.TextInput(c, &d.Draft)).Label("相邻当前输入")
			mila.ActionGroup(c).Children(func() {
				action(c, "target", "切换甲 / 乙", mila.ButtonStyle{}, func() { d.Target = 1 - d.Target; d.Intent = "" })
				action(c, "read", "请求重读", mila.ButtonStyle{}, func() {
					d.Objects[d.Target].Notice.Loading = true
					d.Objects[d.Target].Notice.Error = ""
					d.Intent = fmt.Sprintf("请求重读对象%d · 等待注入回执", d.Target)
				})
				action(c, "fail", "注入读取失败", mila.ButtonStyle{}, func() {
					d.Objects[d.Target].Notice.Loading = false
					d.Objects[d.Target].Notice.Error = "本地合成失败"
				})
				action(c, "empty", "注入已知空", mila.ButtonStyle{}, func() { d.Objects[d.Target] = localObject{} })
				action(c, "loaded", "注入本地内容", mila.ButtonStyle{}, func() {
					d.Objects[d.Target] = localObject{Content: fmt.Sprintf("对象%d的合成内容", d.Target), Notice: mila.CollectionStatus{Count: 1}}
				})
			})
			ui.Text(c, fmt.Sprintf("当前对象：%s", []string{"甲", "乙"}[d.Target])).FontWeight(600)
			o := &d.Objects[d.Target]
			mila.CollectionNotice(c, o.Notice)
			if o.Content != "" {
				ui.Text(c, o.Content).Selectable()
			}
			mila.SaveFeedback(c, d.Receipt, "仅为本地保存回执示范，与读取状态独立")
			mila.ActionGroup(c).Children(func() {
				action(c, "save-intent", "请求保存", mila.ButtonStyle{Busy: d.Receipt == mila.Saving}, func() { d.Receipt = mila.Saving })
				action(c, "save-fail", "注入保存失败", mila.ButtonStyle{Disabled: d.Receipt != mila.Saving}, func() { d.Receipt = mila.SaveFailed; d.Transient = true })
				action(c, "hide-feedback", "隐藏短提示", mila.ButtonStyle{}, func() { d.Transient = false })
			})
			if d.Transient {
				mila.LocalFeedback(c, mila.LocalFeedbackOptions{Message: "本地反馈：修改仍在", Detail: "恢复按钮只请求核对，不修改保存回执。", ActionLabel: "请求核对", Action: func() { d.Intent = "已请求核对 · 尚无结果" }})
			}
			ui.Text(c, d.Intent)
		})
	}
	code(c, "// docs/status.md\n// ui.Badge / ui.Meter / ui.Progress\n// mila.Kbd / CompositionBar / StableValue / LocalFeedback\n// CollectionNotice / SaveFeedback")
}
