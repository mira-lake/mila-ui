package workbench

import (
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

type workingMetricsCacheKey struct {
	locale     string
	execution  working.ExecutionState
	round      int
	elapsedStr string
	model      string
	window     string
}

// sessionWorkingState owns per-session WorkingBar execution status, Goal,
// Todo popover, and background CLI/build task monitor state mounted inside
// the Composer's TopTray shoulder.
type sessionWorkingState struct {
	initialized bool
	execution   working.ExecutionState
	round       int
	startedAt   time.Time
	turnDue     time.Time
	elapsed     time.Duration
	goalStatus  composer.GoalStatus
	goal        composer.GoalState
	todo        checklist.TodoState
	tasks       taskmonitor.State
	taskItems   []taskmonitor.Task
	taskLocale  string
	snapKey     workingMetricsCacheKey
	snap        working.MetricsSnapshot
}

func (w *sessionWorkingState) ensureSeeded(locale string) {
	if !w.initialized {
		w.initialized = true
		w.execution = working.ExecutionCompleted
		w.round = 2
		w.elapsed = 18*time.Second + 400*time.Millisecond
		w.goalStatus = composer.GoalActive
		w.taskLocale = locale
		w.taskItems = defaultSessionBackgroundTasks(locale)
		return
	}
	if w.taskLocale != locale {
		w.taskLocale = locale
		localizeSessionBackgroundTasks(w.taskItems, locale)
	}
}

func (w *sessionWorkingState) startTurn(c *ui.Context) {
	now := c.Now()
	w.round++
	w.execution = working.ExecutionWorking
	w.startedAt = now
	delay := 4 * theme.DurationSlow
	w.turnDue = now.Add(delay)
	w.elapsed = 0
	if !c.WindowHidden() {
		c.After(min(time.Second, delay))
	}
}

func (w *sessionWorkingState) stopTurn(now time.Time) {
	if w.execution == working.ExecutionWorking || w.execution == working.ExecutionThinking {
		if !w.startedAt.IsZero() {
			w.elapsed = max(100*time.Millisecond, now.Sub(w.startedAt))
		}
		w.turnDue = time.Time{}
		w.execution = working.ExecutionStopped
	}
}

func (w *sessionWorkingState) advance(c *ui.Context) {
	if w.execution != working.ExecutionWorking && w.execution != working.ExecutionThinking {
		return
	}
	now := c.Now()
	if w.startedAt.IsZero() {
		w.startedAt = now
	}
	if !w.turnDue.IsZero() && !now.Before(w.turnDue) {
		w.elapsed = max(100*time.Millisecond, w.turnDue.Sub(w.startedAt))
		w.turnDue = time.Time{}
		w.execution = working.ExecutionCompleted
		return
	}
	w.elapsed = max(0, now.Sub(w.startedAt))
	if !c.WindowHidden() {
		next := time.Second - w.elapsed%time.Second
		if !w.turnDue.IsZero() {
			if rem := w.turnDue.Sub(now); rem < next {
				next = max(time.Millisecond, rem)
			}
		}
		c.After(next)
	}
}

func (w *sessionWorkingState) dismissTransient() {
	w.todo.Open = false
	w.goal.Close()
	w.tasks.Close()
}

func (w *sessionWorkingState) close() {
	w.dismissTransient()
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

func (w *sessionWorkingState) metricsSnapshot(locale string, ref working.MetricsRef, modelLabel string) working.MetricsSnapshot {
	running := w.execution == working.ExecutionWorking || w.execution == working.ExecutionThinking
	elapsedStr := fmt.Sprintf("%.1fs", max(0.1, w.elapsed.Seconds()))
	if running {
		elapsedStr = fmt.Sprintf("%ds", int(w.elapsed.Seconds()))
	}
	key := workingMetricsCacheKey{
		locale:     locale,
		execution:  w.execution,
		round:      w.round,
		elapsedStr: elapsedStr,
		model:      modelLabel,
		window:     ref.Window,
	}
	if w.snapKey == key && len(w.snap.Metrics) > 0 {
		return w.snap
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

	w.snapKey = key
	w.snap = working.MetricsSnapshot{
		Ref:      ref,
		Metrics:  metrics,
		Terminal: !running && w.execution != working.ExecutionWaiting,
		Outcome:  outcome,
		Source:   wbText(locale, "实时观测", "Live telemetry"),
		Observed: wbText(locale, "刚刚", "Just now"),
	}
	return w.snap
}

func renderSessionWorkingTray(
	c *ui.Context,
	state *sessionViewState,
	planItems []checklist.TodoItem,
	locale string,
	reduced bool,
) {
	w := &state.working
	running := w.execution == working.ExecutionWorking || w.execution == working.ExecutionThinking
	ref := working.MetricsRef{
		Session: "wb-session",
		Thread:  "main",
		Round:   strconv.Itoa(w.round),
		Window:  fmt.Sprintf("wb-%p", state),
	}
	snap := w.metricsSnapshot(locale, ref, state.exec.activeModelShortLabel())

	// Top shoulder wrapper matches Composer-05: 12-DIP horizontal inset so rounded
	// top corners seat cleanly flush above the Composer card.
	ui.Box(c.Key("session-working-tray")).FillWidth().MinWidth(0).Padding(0, 12, 0, 12).Children(func() {
		c.Key("session-working-bar")
		working.WorkingBar(c, working.WorkingBarOptions{
			Visible:         true,
			Docked:          true,
			Execution:       w.execution,
			Activity:        working.WorkingCodex,
			AnimateActivity: running,
			ReduceMotion:    reduced,
			MetricsOptions: working.MetricsOptions{
				Snapshot: snap,
				Slot:     ref,
				IDs: []string{
					working.MetricIDElapsed,
					working.MetricIDTotal,
					working.MetricIDSpeed,
				},
			},
			Trailing: func(c *ui.Context) {
				if len(planItems) > 0 {
					c.Key("wb-tray-todo")
					checklist.TodoPopover(c, &w.todo, checklist.TodoOptions{
						Title:        wbText(locale, "执行计划", "Execution plan"),
						Items:        planItems,
						HideCount:    true,
						ReduceMotion: reduced || !running,
					})
				}
				c.Key("wb-tray-goal")
				composer.GoalPopover(c, &w.goal, composer.GoalOptions{
					Status:       w.goalStatus,
					Title:        wbText(locale, "工作台壳层与辅助面板整理", "Workbench shell & companion layout"),
					Summary:      wbText(locale, "对齐多栏顶底栏并核对亮/暗/纯黑外观", "Align multi-pane chrome across light, dark, and OLED modes"),
					Elapsed:      "6m 12s",
					Rounds:       "2 / 4",
					Usage:        "36.8k tokens",
					BudgetRatio:  0.42,
					ReduceMotion: reduced,
					OnPause: func() {
						w.goalStatus = composer.GoalPaused
					},
					OnResume: func() {
						w.goalStatus = composer.GoalActive
					},
					OnCancel: func() {
						w.goalStatus = composer.GoalInactive
					},
					OnClear: func() {
						w.goalStatus = composer.GoalInactive
					},
				})
				c.Key("wb-tray-tasks")
				taskmonitor.Popover(c, &w.tasks, taskmonitor.Options{
					Tasks:         w.taskItems,
					HideWhenEmpty: true,
					ReduceMotion:  reduced,
					OnStop: func(id string) {
						for i := range w.taskItems {
							if w.taskItems[i].ID == id {
								w.taskItems[i].Status = taskmonitor.TaskCanceled
								w.taskItems[i].CanStop = false
								w.taskItems[i].CanDismiss = true
							}
						}
					},
					OnDismiss: func(id string) {
						kept := w.taskItems[:0]
						for _, t := range w.taskItems {
							if t.ID != id {
								kept = append(kept, t)
							}
						}
						w.taskItems = kept
					},
				})
			},
		})
	})
}
