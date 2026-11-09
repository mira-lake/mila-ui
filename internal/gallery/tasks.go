package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

type taskDemo struct {
	Rows                         [2][]mila.TaskRow
	Lists                        [2]ui.ListState
	Limits                       [2]int
	Query, Source, Status, Scene string
	History, Open, Expanded      bool
	Selected                     mila.TaskRef
	Details                      map[mila.TaskRef]mila.TaskDetailOptions
	Reading                      map[mila.TaskRef]*mila.TaskDetailState
	Scroll                       map[mila.TaskRef]*ui.ScrollState
	ProcessPages                 map[mila.TaskRef]int
	Width                        float32
	Intents                      []mila.TaskSnapshot
	QuestionIntents              []mila.QuestionSnapshot
	Questions                    map[mila.TaskRef]*taskQuestion
}

type taskQuestion struct {
	Ref   mila.QuestionRef
	Draft mila.QuestionDraft
	State mila.QuestionState
}

func newTasks() taskDemo {
	d := taskDemo{ProcessPages: map[mila.TaskRef]int{}, Limits: [2]int{6, 6}, Source: "全部来源", Status: "全部状态", Scene: "complete", Width: 600, Details: map[mila.TaskRef]mila.TaskDetailOptions{}, Reading: map[mila.TaskRef]*mila.TaskDetailState{}, Scroll: map[mila.TaskRef]*ui.ScrollState{}}
	for group := 0; group < 2; group++ {
		for i := 0; i < 16; i++ {
			kind := mila.TaskKind(i % 4)
			worker := fmt.Sprintf("worker-%d-%d", group, i)
			r := mila.TaskRow{ID: worker, Title: fmt.Sprintf("合成执行者 %02d", i), Source: []string{"Mila 子会话", "原生 agent", "原生问题", "后台 command"}[kind]}
			n := 1
			if group == 1 && i == 0 {
				n = 2
			}
			for input := 0; input < n; input++ {
				ref := mila.TaskRef{Task: worker, Input: fmt.Sprint("input-", input), Window: "demo-window-1"}
				title := []string{"核对窄屏交互", "检查输入区视觉层级", "核对任务阅读宽度", "构建预览与长输出"}[kind]
				if i == 4 {
					title = "核对长标题：保持原任务、原输入、来源与结果的准确关系，在窄屏上仍然可以完整阅读与返回，不因新增任务跳到别处"
				}
				status := "进行中"
				if kind == mila.TaskQuestion {
					status = "待处理"
				}
				if group == 1 {
					status = "已结束"
				}
				r.Inputs = append(r.Inputs, mila.TaskSummary{Ref: ref, Title: title, Status: status, Activity: fmt.Sprintf("本次输入 %d · 合成来源 %d", input+1, group)})
				detail := mila.TaskDetailOptions{Ref: ref, Kind: kind, Title: title, Executor: r.Source + " · 合成 CLI / model · 未选 Agent 为原生模式", Source: fmt.Sprintf("合成父会话 %d / %s / %s", group, worker, ref.Input), Instruction: fmt.Sprintf("仅核对 %s 的第 %d 次输入。\n保留长中文原始指令与准确目标，不执行任何真实任务。\nEND-ORIGINAL-%s", worker, input+1, ref.Input), Result: "已核对列表与详情之间的局部导航。**这是本次输入的固定结果**，不是 worker 后来输入的回复。", Recent: "本次最近已知事件：保存局部报告", WorkerActivity: "正在处理另一所属会话的新输入，不能计为本输入运行", Availability: mila.CollectionStatus{Count: 1}, Process: "合成过程 1：读取指定范围\n合成过程 2：核对局部交互\n过程按原输入归属；不读取真实日志。", Facts: []mila.TaskFact{{ID: "execution", Label: "本次执行", Value: status, Known: true}, {ID: "saved", Label: "保存结果", Value: "已保存", Known: group == 1}, {ID: "delivery", Label: "投递", Value: "已回传", Known: group == 1}, {ID: "native", Label: "原生接收"}, {ID: "parent", Label: "父响应"}, {ID: "accept", Label: "主控接收", Value: "待验收", Known: group == 1}}, Actions: []mila.TaskAction{{ID: "read", Label: "重读原结果"}, {ID: "check", Label: "核原投递"}, {ID: "locate", Label: "进入原来源"}, {ID: "stop", Label: "停止本次输入", DisabledReason: "合成展示未提供停止能力"}, {ID: "resume", Label: "恢复本次输入", DisabledReason: "合成展示未提供恢复能力"}}}
				if kind == mila.TaskCommand {
					detail.Result = "stdout · 合成固定输出\n" + strings.Repeat("building sample module… retained original output\n", 30) + "END-STDOUT"
					detail.Executor = "后台 command · synthetic-command · cwd /sample"
					detail.Actions[3].DisabledReason = ""
				}
				if kind == mila.TaskNative {
					detail.Process = "原生思考摘要（调用方提供）\n比较正文与操作区基线。\n工具事件（调用方提供）\nsynthetic.inspect → 已提供固定结果"
				}
				if kind == mila.TaskQuestion {
					detail.Result = "下一步优先检查哪个区域？请求仍属原生问题，不等于整个 worker 停止。"
				}
				d.Details[ref] = detail
				d.Reading[ref] = &mila.TaskDetailState{Ref: ref}
				d.Scroll[ref] = &ui.ScrollState{}
			}
			d.Rows[group] = append(d.Rows[group], r)
		}
	}
	d.Selected = d.Rows[0][0].Inputs[0].Ref
	d.Questions = map[mila.TaskRef]*taskQuestion{}
	for ref, detail := range d.Details {
		if detail.Kind == mila.TaskQuestion {
			qref := mila.QuestionRef{Session: ref.Task, Request: ref.Input, Version: "1", Window: ref.Window}
			d.Questions[ref] = &taskQuestion{Ref: qref, Draft: mila.NewQuestionDraft(qref, taskQuestions()), State: mila.QuestionState{Ref: qref}}
		}
	}
	return d
}
func taskQuestions() []mila.Question {
	return []mila.Question{{ID: "area", Title: "下一步优先检查哪个区域？", Options: []mila.QuestionOption{{ID: "narrow", Label: "窄屏输入"}, {ID: "wide", Label: "宽屏阅读"}}, AllowText: true}}
}
func (d *taskDemo) visible(group int) []mila.TaskRow {
	if d.Scene == "empty" {
		return nil
	}
	var rows []mila.TaskRow
	for _, r := range d.Rows[group] {
		if d.Source != "全部来源" && d.Source != r.Source {
			continue
		}
		copy := r
		copy.Inputs = nil
		for _, in := range r.Inputs {
			if (d.Status == "全部状态" || in.Status == d.Status) && strings.Contains(strings.ToLower(r.Title+r.Source+in.Title+in.Activity), strings.ToLower(d.Query)) {
				copy.Inputs = append(copy.Inputs, in)
			}
		}
		if len(copy.Inputs) > 0 {
			rows = append(rows, copy)
		}
	}
	return rows
}
func (d *taskDemo) open(ref mila.TaskRef)         { d.Selected = ref; d.Open = true }
func (d *taskDemo) record(snap mila.TaskSnapshot) { d.Intents = append(d.Intents, snap) }
func (d *taskDemo) add() {
	id := fmt.Sprint("added-", len(d.Rows[0]))
	ref := mila.TaskRef{Task: id, Input: "input-0", Window: "demo-window-1"}
	title := "新增任务（不抢选择）"
	d.Rows[0] = append(d.Rows[0], mila.TaskRow{
		ID: id, Title: "新增合成执行者", Source: "Mila 子会话",
		Inputs: []mila.TaskSummary{{Ref: ref, Title: title, Status: "进行中", Activity: "新增的独立原输入"}},
	})
	d.Details[ref] = mila.TaskDetailOptions{
		Ref: ref, Kind: mila.TaskMila, Title: title, Executor: "Mila 子会话 · 合成 CLI / model",
		Source: "合成父会话 0 / " + id + " / input-0", Instruction: "新增的合成原输入；不执行真实任务。",
		Recent: "已加入列表，尚未提供结果", Availability: mila.CollectionStatus{Unknown: true},
		Facts:   []mila.TaskFact{{ID: "execution", Label: "本次执行", Value: "进行中", Known: true}, {ID: "saved", Label: "保存结果"}, {ID: "delivery", Label: "投递"}},
		Actions: []mila.TaskAction{{ID: "read", Label: "重读原结果", DisabledReason: "尚未提供结果"}, {ID: "locate", Label: "进入原来源"}},
	}
	d.Reading[ref] = &mila.TaskDetailState{Ref: ref}
	d.Scroll[ref] = &ui.ScrollState{}
}
func (d *taskDemo) list(c *ui.Context) {
	mila.QueryBar(c, func() {
		c.Key("task-search")
		ui.TextInput(c, &d.Query).Placeholder("查找任务").Label("查找任务").FillWidth()
		ui.Select(c, &d.Source, []string{"全部来源", "Mila 子会话", "原生 agent", "原生问题", "后台 command"}).Label("任务来源")
		ui.Select(c, &d.Status, []string{"全部状态", "进行中", "待处理", "已结束"}).Label("任务状态")
	})
	for group := 0; group < 2; group++ {
		rows := d.visible(group)
		total := len(rows)
		known := d.Scene != "loading" && d.Scene != "unavailable" && d.Scene != "partial"
		count := fmt.Sprint(total)
		if !known {
			count = "未知"
		}
		if group == 0 {
			ui.Text(c, "当前需处理／进行中 · "+count+" 个组织").FontWeight(600)
		} else {
			ui.Checkbox(c, &d.History, "历史 · "+count+" 个组织（不计入运行）")
		}
		if group == 1 && !d.History {
			continue
		}
		status := mila.CollectionStatus{Count: total, Unknown: !known, Loading: d.Scene == "loading"}
		if d.Scene == "unavailable" {
			status.Error = "来源暂不可用"
		}
		if d.Scene == "refreshFailed" {
			status.Error = "合成刷新失败"
		}
		mila.CollectionNotice(c, status)
		if d.Scene == "partial" {
			ui.Text(c, "部分载入 · 来源保留；总数未知")
		}
		limit := min(d.Limits[group], total)
		c.Key(fmt.Sprint("task-list-", group))
		mila.TaskList(c, &d.Lists[group], mila.TaskListOptions{Label: []string{"当前任务", "历史任务"}[group], Rows: rows[:limit], Selected: d.Selected, Height: 240, Open: d.open})
		totalKnown := total
		if !known {
			totalKnown = -1
		}
		c.Key(fmt.Sprint("task-page-", group))
		mila.Pagination(c, mila.PageOptions{Page: 1, PageSize: 6, Loaded: limit, Total: totalKnown, HasMore: limit < total, More: true, Next: func() { d.Limits[group] += 12 }})
	}
}
func (s *State) tasks(c *ui.Context) {
	d := &s.Tasks
	ui.Text(c, "任务列表与四类详情").FontSize(mila.FontTitle).FontWeight(600)
	ui.Text(c, "固定合成任务 · 打开和关闭只观看 · 动作仅记录原输入意图")
	mila.QueryBar(c, func() {
		ui.Select(c, &d.Scene, []string{"complete", "partial", "empty", "loading", "unavailable", "refreshFailed"}).Label("列表可用性")
		action(c, "task-add", "模拟新增任务", mila.ButtonStyle{}, d.add)
		action(c, "task-update", "模拟原输入更新", mila.ButtonStyle{}, func() {
			ref := d.Rows[0][0].Inputs[0].Ref
			detail := d.Details[ref]
			detail.WorkerActivity = "后来输入更新 · 不替换本次原结果"
			d.Details[ref] = detail
		})
		action(c, "task-fail", "模拟刷新失败", mila.ButtonStyle{}, func() { d.Scene = "refreshFailed" })
		action(c, "task-reopen", "重开所选详情", mila.ButtonStyle{}, func() { d.Open = true })
	})
	width, _ := c.Size()
	available := width - 272
	if width < 720 {
		available = width - 40
	}
	mode := mila.SplitMain
	if d.Open {
		mode = mila.SplitSide
		if d.Expanded && available >= 900 {
			mode = mila.SplitBoth
		}
	}
	mila.PanelHeader(c, mila.PanelHeaderOptions{Title: "任务局部面板", Expanded: d.Expanded, Expand: func() { d.Expanded = !d.Expanded }, Close: func() { d.Open = false }})
	mila.SplitLayout(c, mila.SplitOptions{Width: available, SideWidth: &d.Width, Reset: 600, Mode: mode}, func() {
		ui.Scroll(c).Height(660).Gap(12).Children(func() { d.list(c) })
	}, func() {
		action(c, "task-back", "返回任务列表", mila.ButtonStyle{Variant: mila.Quiet}, func() { d.Open = false })
		ref := d.Selected
		detail := d.Details[ref]
		detail.Intent = d.record
		if detail.Process != "" {
			page := d.ProcessPages[ref]
			detail.Process = fmt.Sprintf("过程窗口 %d / 3\n", page+1) + detail.Process
			detail.ProcessPage = &mila.PageOptions{Page: page + 1, PageSize: 1, Loaded: 1, Total: 3, HasMore: page < 2, Previous: func() { d.ProcessPages[ref] = max(0, page-1) }, Next: func() { d.ProcessPages[ref] = min(2, page+1) }}
		}
		if d.Scene == "partial" || d.Scene == "refreshFailed" {
			detail.Availability.Error = "连接中断；输出可能不全，保留原输入结果"
		}
		c.Key(ref)
		ui.Scroll(c).TrackScroll(d.Scroll[ref]).Height(610).Gap(16).Padding(12).Children(func() {
			mila.TaskDetail(c, d.Reading[ref], detail, func(c *ui.Context, original mila.TaskRef) {
				q := d.Questions[original]
				mila.QuestionCard(c, &q.Draft, &q.State, mila.QuestionCardOptions{Ref: q.Ref, Title: "需要你的回答", Source: "原生问题 · synthetic-parent", Questions: taskQuestions(), CanAnswer: true, Answer: func(snap mila.QuestionSnapshot) {
					d.QuestionIntents = append(d.QuestionIntents, snap)
					source := d.Details[original]
					d.record(mila.TaskSnapshot{Ref: original, Action: "answer-intent", Source: source.Source, Instruction: source.Instruction, Result: source.Result})
				}, Locate: func(mila.QuestionRef) { d.record(mila.TaskSnapshot{Ref: original, Action: "locate-question"}) }})
			})
		})
	}).Height(660)
	ui.Text(c, fmt.Sprintf("本地意图 %d（不代表执行或投递）", len(d.Intents))).FontSize(mila.FontCaption)
}
