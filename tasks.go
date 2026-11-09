package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"math"
)

// TaskRef identifies the original dispatch/input in a window incarnation.
// Worker identity alone cannot identify a result or a control target.
type TaskRef struct{ Task, Input, Window string }

// TaskKind selects presentation, never an execution state.
type TaskKind uint8

const (
	TaskMila TaskKind = iota
	TaskNative
	TaskQuestion
	TaskCommand
)

// TaskSummary is lightweight caller copy; no instruction/result body is needed.
type TaskSummary struct {
	Ref                     TaskRef
	Title, Status, Activity string
}

// TaskRow groups one real worker (or native/command object) with its actual
// original inputs. ID is unique within the supplied group, unrelated to title.
type TaskRow struct {
	ID, Title, Source string
	Inputs            []TaskSummary
}

// TaskListOptions supplies already filtered/windowed rows. Selection, counts,
// query/paging and availability belong to the caller. Open only views an input.
type TaskListOptions struct {
	Label    string
	Rows     []TaskRow
	Selected TaskRef
	Height   float32
	Open     func(TaskRef)
}

// TaskList uses native virtualization/focus and input-owned activation buttons.
// Retain one ListState per current/history window, including while hidden.
func TaskList(c *ui.Context, state *ui.ListState, o TaskListOptions) ui.Element {
	state.Key = func(i int) any { return o.Rows[i].ID }
	state.Label = func(i int) string { return o.Rows[i].Title + " · " + o.Rows[i].Source }
	return ui.List(c, state, len(o.Rows)).Height(o.Height).Label(o.Label).ItemKey(state.Key).Rows(func(row ui.ListRow) {
		r := o.Rows[row.Index]
		ui.Column(c).FillWidth().MinWidth(0).Padding(8).Gap(SpaceMicro).Children(func() {
			ui.Text(c, r.Title+" · "+r.Source).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
			for _, input := range r.Inputs {
				c.Key(input.Ref)
				b := styleButtonFace(c, ui.ButtonBase(c), ButtonStyle{Variant: Quiet}).FillWidth().MinWidth(0).Justify(ui.Start).Padding(8).Label(input.Title + " · " + input.Status).Selected(input.Ref == o.Selected)
				b.Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Gap(SpaceMicro).Children(func() {
						ui.Text(c, input.Title).FontWeight(600)
						ui.Text(c, input.Status).FontSize(FontCaption)
						if input.Activity != "" {
							ui.Text(c, input.Activity).FontSize(FontCaption)
						}
					})
				}).OnClick(func() {
					if o.Open != nil {
						o.Open(input.Ref)
					}
				})
			}
		})
	})
}

// TaskFact is one independently sourced phase. Missing evidence stays unknown.
type TaskFact struct {
	ID, Label, Value, Source string
	Known                    bool
}

// TaskAction is a capability supplied by the caller. DisabledReason is visible;
// no action implies no capability. ID must be unique within this detail.
type TaskAction struct{ ID, Label, DisabledReason string }

// TaskSnapshot captures original identity and instruction/result/source at the
// explicit action. It contains no current selection or worker-latest aliases.
type TaskSnapshot struct {
	Ref                                       TaskRef
	Action, Source, Instruction, Result, Link string
}

// TaskDetailOptions contains actual caller evidence for exactly one input.
// Facts can cover execution, saved result, delivery, native receipt, parent
// response and controller acceptance independently; no pipeline is inferred.
type TaskDetailOptions struct {
	// ProcessPage describes only the supplied process window, not task execution.
	ProcessPage                                                                 *PageOptions
	Ref                                                                         TaskRef
	Kind                                                                        TaskKind
	Title, Executor, Source, Instruction, Result, Error, Recent, WorkerActivity string
	Availability                                                                CollectionStatus
	Facts                                                                       []TaskFact
	Process                                                                     string
	Actions                                                                     []TaskAction
	Intent                                                                      func(TaskSnapshot)
}

// TaskDetailState retains only local reading state per original ref. Initialize
// Ref outside build and keep it when selection changes; do not rebind each frame.
type TaskDetailState struct {
	markdown               markdown.Options
	markdownReady          bool
	Ref                    TaskRef
	InputOpen, ProcessOpen bool
	Output, Input, Process ui.ScrollState
}

// TaskDetail builds a read-only detail body. question is an immediate content
// slot for the caller's original QuestionCard; neither it nor Context/Elements
// are retained. The caller owns the surrounding Surface/PanelHeader and scroll.
// Mismatched state is rejected so an old window cannot act on a new selection.
func TaskDetail(c *ui.Context, state *TaskDetailState, o TaskDetailOptions, question func(*ui.Context, TaskRef)) ui.Element {
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceSection).Children(func() {
		if state.Ref != o.Ref {
			ui.Text(c, "原任务与阅读窗口不匹配").Role(ui.RoleStatus)
			return
		}
		ui.Text(c, o.Title).FontSize(FontSection).FontWeight(600).Selectable()
		ui.Text(c, o.Executor).Selectable()
		ui.Text(c, "来源 · "+o.Source).FontSize(FontCaption).Selectable()
		ui.Collapsible(c, "本次原输入", &state.InputOpen, func() { c.Key("instruction"); RawBlock(c, o.Instruction, &state.Input, 150) })
		CollectionNotice(c, o.Availability)
		if o.Error != "" {
			ui.Text(c, "实际错误 · "+o.Error).TextColor(c.Theme().Danger).Selectable()
		}
		label := "本次输入结果"
		switch o.Kind {
		case TaskNative:
			label = "原生 agent 本次结果"
		case TaskQuestion:
			label = "具体问题"
		case TaskCommand:
			label = "命令输出 · 原文"
		}
		ui.Column(c).MinWidth(0).Gap(SpaceInline).Children(func() {
			ui.Text(c, label).FontWeight(600)
			if o.Kind == TaskCommand {
				c.Key("output")
				if state.Output.Y >= state.Output.MaxY {
					state.Output.Y = math.MaxFloat32
				}
				RawBlock(c, o.Result, &state.Output, 220)
				if state.Output.Y < state.Output.MaxY {
					StyleButton(c, ui.Button(c, "回到最新输出"), ButtonStyle{Variant: Quiet}).OnClick(func() { state.Output.Y = math.MaxFloat32 })
				}
			} else {
				c.Key("result")
				if !state.markdownReady {
					state.markdown = ReadingMarkdown()
					state.markdownReady = true
				}
				state.markdown.OnLink = func(link string) {
					if o.Intent != nil {
						o.Intent(TaskSnapshot{Ref: o.Ref, Action: "link", Source: o.Source, Instruction: o.Instruction, Result: o.Result, Link: link})
					}
				}
				markdown.View(c, o.Result, &state.markdown)
			}
			if o.Kind == TaskQuestion && question != nil {
				question(c, o.Ref)
			}
		})
		if o.Recent != "" {
			ui.Text(c, "本次最近活动 · "+o.Recent).Selectable()
		}
		if o.WorkerActivity != "" {
			ui.Text(c, "Worker 当前活动（独立于本输入）· "+o.WorkerActivity).Selectable()
		}
		for _, f := range o.Facts {
			c.Key(f.ID)
			StableValue(c, ValueOptions{Label: f.Label, Value: f.Value, Known: f.Known, Missing: "未知／未提供", Detail: f.Source})
		}
		if o.Process != "" {
			ui.Collapsible(c, "按需查看过程", &state.ProcessOpen, func() {
				c.Key("process")
				RawBlock(c, o.Process, &state.Process, 180)
				if o.ProcessPage != nil {
					Pagination(c, *o.ProcessPage)
				}
			})
		}
		QueryBar(c, func() {
			for _, a := range o.Actions {
				c.Key(a.ID)
				snap := TaskSnapshot{Ref: o.Ref, Action: a.ID, Source: o.Source, Instruction: o.Instruction, Result: o.Result}
				StyleButton(c, ui.Button(c, a.Label), ButtonStyle{}).Disabled(a.DisabledReason != "" || o.Intent == nil).OnClick(func() { o.Intent(snap) })
				if a.DisabledReason != "" {
					ui.Text(c, a.DisabledReason).FontSize(FontCaption)
				}
			}
		})
	})
}
