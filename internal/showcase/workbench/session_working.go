package workbench

import (
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

// A turn is a single observation. Its deadline survives a tab switch, but
// the timer that delivers the next observation belongs to the mounted view.
type sessionTurn struct {
	execution      working.ExecutionState
	round          int
	startedAt, due time.Time
	elapsed        time.Duration
}

func (t sessionTurn) running() bool {
	return t.execution == working.ExecutionWorking || t.execution == working.ExecutionThinking
}

type sessionWorkingState struct {
	turn       *ui.Signal[*sessionTurn]
	goalStatus *ui.Signal[uint8]
	goal       composer.GoalState
	todo       checklist.TodoState
	tasks      taskmonitor.State
	taskItems  *ui.Signal[*[]taskmonitor.Task]
}

func initialSessionTurn() sessionTurn {
	return sessionTurn{
		execution: working.ExecutionCompleted, round: 2,
		elapsed: 18*time.Second + 400*time.Millisecond,
	}
}

func (w *sessionWorkingState) ensureSeeded(locale string) {
	if w.turn == nil {
		w.turn = ui.NewSignalFunc(new(initialSessionTurn()), func(a, b *sessionTurn) bool { return *a == *b })
		w.goalStatus = ui.NewSignal(uint8(composer.GoalActive))
		w.taskItems = ui.NewSignalFunc(new(defaultSessionBackgroundTasks(locale)), func(a, b *[]taskmonitor.Task) bool {
			la, lb := *a, *b
			if len(la) != len(lb) {
				return false
			}
			for i := range la {
				if la[i] != lb[i] {
					return false
				}
			}
			return true
		})
	}
}

func (w *sessionWorkingState) startTurn() {
	now := ui.Current().Now()
	w.turn.Set(&sessionTurn{
		round: w.turn.Peek().round + 1, execution: working.ExecutionWorking,
		startedAt: now, due: now.Add(4 * theme.DurationSlow),
	})
}

func (w *sessionWorkingState) stopTurn(now time.Time) {
	t := *w.turn.Peek()
	if t.running() {
		t.elapsed = max(100*time.Millisecond, now.Sub(t.startedAt))
		t.due = time.Time{}
		t.execution = working.ExecutionStopped
		w.turn.Set(new(t))
	}
}

func (w *sessionWorkingState) advance(now time.Time) {
	t := *w.turn.Peek()
	if !t.running() {
		return
	}
	if !now.Before(t.due) {
		t.elapsed = t.due.Sub(t.startedAt)
		t.due = time.Time{}
		t.execution = working.ExecutionCompleted
	} else {
		t.elapsed = max(0, now.Sub(t.startedAt)).Truncate(time.Second)
	}
	w.turn.Set(new(t))
}

func (w *sessionWorkingState) dismissTransient() {
	if w.turn != nil {
		w.todo.Close()
		w.goal.Close()
		w.tasks.Close()
	}
}

func localizeSessionBackgroundTasks(tasks []taskmonitor.Task, locale string) {
	for i := range tasks {
		switch tasks[i].ID {
		case "bg-quick-test":
			tasks[i].Summary = wbText(locale, "正在验证工作台布局与交互回归", "Running workbench layout and interaction tests")
		case "bg-locale-check":
			tasks[i].Title = wbText(locale, "check-locales.py 术语扫描", "check-locales.py glossary scan")
			tasks[i].Summary = wbText(locale, "0 缺失键 · 0 孤立键", "0 missing keys · 0 orphan keys")
		}
	}
}

func defaultSessionBackgroundTasks(locale string) []taskmonitor.Task {
	return []taskmonitor.Task{
		{
			ID:         "bg-quick-test",
			Title:      "go test ./internal/showcase/workbench/...",
			Kind:       taskmonitor.TaskBuild,
			Status:     taskmonitor.TaskRunning,
			Elapsed:    "14s",
			Summary:    wbText(locale, "正在验证工作台布局与交互回归", "Running workbench layout and interaction tests"),
			CanStop:    true,
			CanDismiss: false,
		},
		{
			ID:         "bg-locale-check",
			Title:      wbText(locale, "check-locales.py 术语扫描", "check-locales.py glossary scan"),
			Kind:       taskmonitor.TaskCommand,
			Status:     taskmonitor.TaskCompleted,
			Elapsed:    "2.1s",
			Summary:    wbText(locale, "0 缺失键 · 0 孤立键", "0 missing keys · 0 orphan keys"),
			CanDismiss: true,
		},
	}
}

func (w sessionTurn) metricsSnapshot(locale string, ref working.MetricsRef, modelLabel string) working.MetricsSnapshot {
	running := w.running()
	elapsedStr := fmt.Sprintf("%.1fs", max(0.1, w.elapsed.Seconds()))
	if running {
		elapsedStr = fmt.Sprintf("%ds", int(w.elapsed.Seconds()))
	}
	outcome := wbText(locale, "已完成", "Completed")
	switch w.execution {
	case working.ExecutionStopped:
		outcome = wbText(locale, "已停止", "Stopped")
	case working.ExecutionFailed:
		outcome = wbText(locale, "失败", "Failed")
	}

	groupExec := wbText(locale, "执行", "Execution")
	groupTok := wbText(locale, "Token", "Tokens")
	metrics := []working.Metric{
		{
			ID:      working.MetricIDModel,
			Label:   wbText(locale, "模型", "Model"),
			Value:   modelLabel,
			Compact: modelLabel,
			Known:   modelLabel != "",
			Group:   groupExec,
		},
		{
			ID:      working.MetricIDElapsed,
			Label:   wbText(locale, "耗时", "Elapsed"),
			Value:   elapsedStr,
			Compact: elapsedStr,
			Known:   true,
			Group:   groupExec,
		},
		{
			ID:      working.MetricIDTotal,
			Label:   wbText(locale, "总计", "Total"),
			Value:   "18.4k",
			Compact: "18.4k",
			Unit:    "tokens",
			Known:   true,
			Group:   groupTok,
		},
		{
			ID:      working.MetricIDSpeed,
			Label:   wbText(locale, "速度", "Speed"),
			Value:   "64",
			Compact: "64",
			Unit:    "tok/s",
			Known:   true,
			Group:   groupExec,
		},
		{
			ID:      working.MetricIDHit,
			Label:   wbText(locale, "缓存命中", "Cache hit"),
			Value:   "78%",
			Compact: "78%",
			Known:   true,
			Group:   groupTok,
		},
		{
			ID:    working.MetricIDInput,
			Label: wbText(locale, "输入", "Input"),
			Value: "14.2k",
			Unit:  "tokens",
			Known: true,
			Group: groupTok,
		},
		{
			ID:    working.MetricIDOutput,
			Label: wbText(locale, "输出", "Output"),
			Value: "4.2k",
			Unit:  "tokens",
			Known: true,
			Group: groupTok,
		},
	}

	return working.MetricsSnapshot{
		Ref:      ref,
		Metrics:  metrics,
		Terminal: !running && w.execution != working.ExecutionWaiting,
		Outcome:  outcome,
		Source:   wbText(locale, "实时观测", "Live telemetry"),
		Observed: wbText(locale, "刚刚", "Just now"),
	}
}

func renderSessionWorkingTray(state *sessionViewState, o sessionViewOptions, locale string) {
	w := &state.working
	window := fmt.Sprintf("wb-%p", state)
	trailing := func() { w.renderActions(o.B2Data.PlanItems, locale, o.ReduceMotion) }
	wbWithReduced(o.ReduceMotion, func() {
		working.WorkingBar(func() working.BarData {
			turn := *w.turn.Get()
			ref := working.MetricsRef{
				Session: "wb-session",
				Thread:  "main",
				Round:   strconv.Itoa(turn.round),
				Window:  window,
			}
			return working.BarData{
				Snapshot:        turn.metricsSnapshot(locale, ref, state.modelLabel()),
				Slot:            ref,
				Visible:         true,
				Execution:       turn.execution,
				AnimateActivity: turn.running(),
			}
		}, working.BarOptions{
			Docked:        true,
			ShoulderInset: true,
			Minimal:       o.WorkingMinimal,
			HideActivity:  o.WorkingHideAct,
			MetricsOptions: working.MetricsOptions{
				IDs: []string{working.MetricIDElapsed, working.MetricIDTotal, working.MetricIDSpeed},
			},
			Trailing: trailing,
		}).Key("session-working-bar")
	}, style.Width(style.Fill), style.MinWidth(0))
}

func (w *sessionWorkingState) renderActions(planItems []checklist.TodoItem, locale string, reduced bool) {
	if len(planItems) > 0 {
		todoReduced := ui.NewMemo(func() bool { return reduced || !w.turn.Get().running() })
		theme.WithReducedMotion(todoReduced, func() {
			checklist.TodoPopover(&w.todo, planItems, checklist.TodoOptions{
				Title:     wbProp(locale, "执行计划", "Execution plan"),
				HideCount: true,
			}).Key("wb-tray-todo")
		})
	}
	wbWithReduced(reduced, func() {
		composer.GoalPopover(&w.goal, composer.GoalOptions{
			Status:      func() composer.GoalStatus { return composer.GoalStatus(w.goalStatus.Get()) },
			Title:       wbProp(locale, "工作台壳层与辅助面板整理", "Workbench shell & companion layout"),
			Summary:     wbProp(locale, "对齐多栏顶底栏并核对亮/暗/纯黑外观", "Align multi-pane chrome across light, dark, and OLED modes"),
			Elapsed:     prop.Str("6m 12s"),
			Rounds:      prop.Str("2 / 4"),
			Usage:       prop.Str("36.8k tokens"),
			BudgetRatio: func() float64 { return 0.42 },
			OnPause:     func() { w.goalStatus.Set(uint8(composer.GoalPaused)) },
			OnResume:    func() { w.goalStatus.Set(uint8(composer.GoalActive)) },
			OnCancel:    func() { w.goalStatus.Set(uint8(composer.GoalInactive)) },
			OnClear:     func() { w.goalStatus.Set(uint8(composer.GoalInactive)) },
		}).Key("wb-tray-goal")
	})
	wbWithReduced(reduced, func() {
		taskmonitor.Popover(&w.tasks, func() []taskmonitor.Task {
			items := append([]taskmonitor.Task(nil), (*w.taskItems.Get())...)
			localizeSessionBackgroundTasks(items, locale)
			return items
		}, taskmonitor.Options{
			HideWhenEmpty: true,
			OnStop: func(id string) {
				items := append([]taskmonitor.Task(nil), (*w.taskItems.Peek())...)
				for i, t := range items {
					if t.ID == id && t.CanStop {
						items[i].Status = taskmonitor.TaskCanceled
						items[i].CanStop = false
						items[i].CanDismiss = true
						w.taskItems.Set(new(items))
						return
					}
				}
			},
			OnDismiss: func(id string) {
				src := *w.taskItems.Peek()
				kept := make([]taskmonitor.Task, 0, len(src))
				for _, t := range src {
					if !(t.ID == id && t.CanDismiss) {
						kept = append(kept, t)
					}
				}
				w.taskItems.Set(new(kept))
			},
		}).Key("wb-tray-tasks")
	})
}
