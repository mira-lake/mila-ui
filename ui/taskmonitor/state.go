package taskmonitor

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TaskStatus describes the caller-reported lifecycle phase of a background task.
type TaskStatus uint8

const (
	// TaskRunning indicates the task is actively executing. It is the zero value.
	TaskRunning TaskStatus = iota
	// TaskWaiting indicates the task is blocked or awaiting user confirmation.
	TaskWaiting
	// TaskCompleted indicates the task finished successfully.
	TaskCompleted
	// TaskFailed indicates the task terminated with an error.
	TaskFailed
	// TaskCanceled indicates the task was stopped before completion.
	TaskCanceled
)

func (s TaskStatus) isFinished() bool {
	return s == TaskCompleted || s == TaskFailed || s == TaskCanceled
}

func (s TaskStatus) priority() int {
	switch s {
	case TaskRunning:
		return 0
	case TaskWaiting:
		return 1
	case TaskFailed:
		return 2
	case TaskCompleted:
		return 3
	case TaskCanceled:
		return 4
	default:
		return 5
	}
}

// TaskKind classifies a background task for its compact row glyph and accessible label.
type TaskKind uint8

const (
	// TaskCommand represents a shell or terminal command. It is the zero value.
	TaskCommand TaskKind = iota
	// TaskAgent represents a delegated subagent or background worker.
	TaskAgent
	// TaskBuild represents a build, test, or publish pipeline job.
	TaskBuild
	// TaskSchedule represents a scheduled or recurring background job.
	TaskSchedule
)

// Task is a caller-owned snapshot of one background job. The component never
// mutates tasks, runs timers, or performs I/O.
type Task struct {
	ID         string
	Title      string
	Kind       TaskKind
	Status     TaskStatus
	Elapsed    string
	Summary    string
	CanStop    bool
	CanOpen    bool
	CanDismiss bool
}

// State retains per-window UI state for a task monitor: popover visibility,
// scroll offset, and collapsible panel disclosure. A zero-value State is ready
// to use; Panel defaults Expanded to true on first render unless SetExpanded
// was called beforehand. Retain one State per window or independent surface.
type State struct {
	Open         bool
	Expanded     bool
	expandedInit bool
	trigger      ui.Handle
	scroll       ui.ScrollState
}

// Close dismisses the floating task monitor popover.
func (s *State) Close() {
	if s == nil {
		return
	}
	s.Open = false
}

// SetExpanded sets the collapsible panel disclosure state explicitly, overriding
// the default expanded-on-first-render behavior of a zero-value State.
func (s *State) SetExpanded(expanded bool) {
	if s == nil {
		return
	}
	s.expandedInit = true
	s.Expanded = expanded
}

func (s *State) ensureExpanded() {
	if !s.expandedInit {
		s.expandedInit = true
		s.Expanded = true
	}
}

// Options configures both Popover and Panel presentations over the same task list.
// All task facts, ordering stability within status groups, and action execution
// remain host-owned.
type Options struct {
	Title           string
	Tasks           []Task
	HideWhenEmpty   bool
	Flat            bool
	Appearance      *theme.Appearance
	ReduceMotion    bool
	OnOpen          func(id string)
	OnStop          func(id string)
	OnDismiss       func(id string)
	OnClearFinished func()
	OnExpandAll     func()
}

type taskCounts struct {
	total    int
	running  int
	waiting  int
	failed   int
	finished int
}

func countTasks(tasks []Task) taskCounts {
	var out taskCounts
	out.total = len(tasks)
	for _, task := range tasks {
		switch task.Status {
		case TaskRunning:
			out.running++
		case TaskWaiting:
			out.waiting++
		case TaskFailed:
			out.failed++
			out.finished++
		case TaskCompleted, TaskCanceled:
			out.finished++
		}
	}
	return out
}

// orderedTasks stably sorts tasks by operational priority: running, waiting,
// failed, completed, then canceled, preserving host order within each group.
func orderedTasks(tasks []Task) []Task {
	if len(tasks) <= 1 {
		return tasks
	}
	ordered := true
	for i := 1; i < len(tasks); i++ {
		if tasks[i-1].Status.priority() > tasks[i].Status.priority() {
			ordered = false
			break
		}
	}
	if ordered {
		return tasks
	}
	out := make([]Task, 0, len(tasks))
	for prio := 0; prio <= 5; prio++ {
		for _, task := range tasks {
			if task.Status.priority() == prio {
				out = append(out, task)
			}
		}
	}
	return out
}

func resolveTitle(c *ui.Context, o Options) string {
	if o.Title != "" {
		return o.Title
	}
	return i18n.Text(c, "taskMonitorTitle", nil)
}

func statusLabel(c *ui.Context, s TaskStatus) string {
	switch s {
	case TaskRunning:
		return i18n.Text(c, "taskMonitorStatusRunning", nil)
	case TaskWaiting:
		return i18n.Text(c, "taskMonitorStatusWaiting", nil)
	case TaskCompleted:
		return i18n.Text(c, "taskMonitorStatusCompleted", nil)
	case TaskFailed:
		return i18n.Text(c, "taskMonitorStatusFailed", nil)
	case TaskCanceled:
		return i18n.Text(c, "taskMonitorStatusCanceled", nil)
	default:
		return i18n.Text(c, "taskMonitorStatusRunning", nil)
	}
}

func kindLabel(c *ui.Context, k TaskKind) string {
	switch k {
	case TaskCommand:
		return i18n.Text(c, "taskMonitorKindCommand", nil)
	case TaskAgent:
		return i18n.Text(c, "taskMonitorKindAgent", nil)
	case TaskBuild:
		return i18n.Text(c, "taskMonitorKindBuild", nil)
	case TaskSchedule:
		return i18n.Text(c, "taskMonitorKindSchedule", nil)
	default:
		return i18n.Text(c, "taskMonitorKindCommand", nil)
	}
}

func kindIcon(k TaskKind) *ui.SVG {
	switch k {
	case TaskAgent:
		return icons.Bot()
	case TaskBuild:
		return icons.Hammer()
	case TaskSchedule:
		return icons.Clock()
	default:
		return icons.Terminal()
	}
}

func triggerDescription(c *ui.Context, counts taskCounts) string {
	switch {
	case counts.total == 0:
		return i18n.Text(c, "taskMonitorEmpty", nil)
	case counts.running > 0 && counts.running < counts.total:
		return i18n.Text(c, "taskMonitorRunningOfTotal", map[string]any{"running": counts.running, "total": counts.total})
	case counts.running > 0:
		return i18n.Text(c, "taskMonitorRunningCount", map[string]any{"running": counts.running})
	case counts.failed > 0:
		return i18n.Text(c, "taskMonitorFailedCount", map[string]any{"failed": counts.failed})
	case counts.waiting > 0:
		return i18n.Text(c, "taskMonitorWaitingCount", map[string]any{"waiting": counts.waiting})
	default:
		return i18n.Text(c, "taskMonitorTotalCount", map[string]any{"total": counts.total})
	}
}
