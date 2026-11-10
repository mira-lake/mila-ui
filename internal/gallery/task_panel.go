package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

type taskPanelDemo struct {
	Header mila.PanelHeaderOptions
	Panel  mila.TaskPanelState
	Tasks  taskDemo
}

func newTaskPanelDemo() taskPanelDemo {
	d := taskPanelDemo{Tasks: newTasks(), Panel: mila.TaskPanelState{Ref: mila.TaskPanelRef{Program: "synthetic", Session: "parent-a", Window: "gallery", Source: "tasks", Version: "1"}}}
	d.filter()
	return d
}
func (d *taskPanelDemo) filter() {
	var groups [2]mila.TaskPanelGroup
	for i, rows := range d.Tasks.Rows {
		g := mila.TaskPanelGroup{Total: len(rows)}
		for _, r := range rows {
			if d.Panel.Source != "" && d.Panel.Source != "全部来源" && d.Panel.Source != r.Source {
				continue
			}
			rr := r
			rr.Inputs = nil
			for _, in := range r.Inputs {
				if strings.Contains(in.Title, d.Panel.Query) && (d.Panel.Status == "" || d.Panel.Status == "全部状态" || d.Panel.Status == in.Status) {
					rr.Inputs = append(rr.Inputs, in)
					if in.Status == "待处理" {
						g.Attention = append(g.Attention, r.ID)
					}
				}
			}
			if len(rr.Inputs) > 0 {
				g.Rows = append(g.Rows, rr)
			}
		}
		g.Status.Count = len(g.Rows)
		groups[i] = g
	}
	r := d.Panel.Begin("synthetic-list")
	d.Panel.Apply(r, groups)
}
func (d *taskPanelDemo) View(c *ui.Context) {
	w, _ := c.Size()
	d.view(c, w)
}
func (d *taskPanelDemo) view(c *ui.Context, w float32) {
	mila.TaskPanel(c, &d.Panel, mila.TaskPanelOptions{Header: d.Header, Width: w, Statuses: []string{"全部状态", "进行中", "待处理", "已结束"}, StatusChanged: func(string) { d.filter() }, Sources: []string{"全部来源", "Mila 子会话", "原生 agent", "原生问题", "后台 command"}, Read: d.filter, QueryChanged: func(q, source string) { d.filter() }, DetailBody: func(c *ui.Context, ref mila.TaskRef) {
		detail, ok := d.Tasks.Details[ref]
		if !ok {
			return
		}
		detail.Intent = d.Tasks.record
		mila.TaskDetail(c, d.Tasks.Reading[ref], detail, func(c *ui.Context, original mila.TaskRef) {
			q := d.Tasks.Questions[original]
			if q == nil {
				return
			}
			mila.QuestionCard(c, &q.Draft, &q.State, mila.QuestionCardOptions{Ref: q.Ref, Title: "需要你的回答", Source: "原生问题 · synthetic-parent", Questions: taskQuestions(), CanAnswer: true, Answer: func(snap mila.QuestionSnapshot) { d.Tasks.QuestionIntents = append(d.Tasks.QuestionIntents, snap) }})
		})
	}})
}
