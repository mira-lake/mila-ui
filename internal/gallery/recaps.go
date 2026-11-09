package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type recapsDemo struct {
	Scenario    string
	State       *mila.RecapState
	Snapshot    mila.RecapSnapshot
	Input       string
	Attachments []string
	Generated   int
	Adopted     int
	InputHandle ui.Handle
}

func newRecapsDemo() recapsDemo {
	ref := mila.RecapRef{Program: "Codex", Session: "sample-a", Round: "round-2", Event: "recap-1", Window: "gallery", Source: "synthetic", Version: "1"}
	return recapsDemo{State: mila.NewRecapState(ref), Snapshot: mila.RecapSnapshot{Ref: ref, Status: "回顾已生成", Body: "### 首页界面打磨\n\n已精简会话页头，补齐轮次与章节导航，文件区、输入框和逐次工具过程继续保留。", Suggestion: "检查 Todo 与 Goal 弹层，完成变更阅读页和真实 Git 差异读取。"}, Input: "已有正文", Attachments: []string{"原附件"}}
}
func (d *recapsDemo) View(c *ui.Context) {
	if d.Scenario == "" {
		d.Scenario = "完成"
	}
	ui.Select(c, &d.Scenario, []string{"完成", "等待", "中断", "失败", "资源未收尾"}).Label("回顾合成状态").OnChange(func() {
		d.Snapshot.Status = d.Scenario
		d.Snapshot.Running = d.Scenario == "等待"
		d.Snapshot.ResourcesUnsettled = d.Scenario == "资源未收尾"
	})
	ui.Text(c, "原轮即时回顾").FontSize(mila.FontSection).FontWeight(600)
	mila.RecapGenerate(c, d.Snapshot.Running || d.Snapshot.ResourcesUnsettled, func() {
		d.Generated++
		ref := d.Snapshot.Ref
		ref.Event = fmt.Sprintf("new-recap-%d", d.Generated)
		d.State = mila.NewRecapState(ref)
		d.Snapshot = mila.RecapSnapshot{Ref: ref, Running: true, Status: "等待生成", Missing: "等待本次回顾结果"}
	})
	mila.RecapCard(c, d.State, d.Snapshot, func(i mila.RecapAdoption) {
		if i.Ref != d.State.Ref {
			return
		}
		d.Input = i.Body
		d.Adopted++
		d.InputHandle.Focus(c)
	})
	ui.Text(c, "本地合成输入正文（采用保留原附件）").FontSize(mila.FontCaption)
	mila.StyleInput(c, ui.TextArea(c, &d.Input)).Bind(&d.InputHandle).Height(100).Label("回顾所属正文")
}
