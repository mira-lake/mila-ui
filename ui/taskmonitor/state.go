package taskmonitor

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
// scroll offset, collapsible panel disclosure, and full-height expansion. A
// zero-value State is ready to use; Panel defaults Expanded to true on first
// render unless SetExpanded was called beforehand. Retain one State per window
// or independent surface.
type State struct {
	Open         bool
	Expanded     bool
	FullHeight   bool
	expandedInit bool
	trigger      ui.Handle
	scroll       ui.ScrollState
	panelScroll  ui.ScrollState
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

// SetFullHeight toggles whether an expanded Panel lifts the CompactMaxHeight
// cap to show all tasks naturally, scrolling internally only when the list
// exceeds the parent container's remaining height.
func (s *State) SetFullHeight(full bool) {
	if s == nil {
		return
	}
	s.FullHeight = full
}

func (s *State) ensureExpanded() {
	if !s.expandedInit {
		s.expandedInit = true
		s.Expanded = true
	}
}

// Options configures both Popover and Panel presentations over the same task list.
// All task facts, ordering stability within status groups, and action execution
// remain host-owned. CompactMaxHeight bounds the Panel task list in standard
// expanded mode (defaulting to 212 DIPs, roughly six rows, when zero or non-finite).
type Options struct {
	Title            string
	Tasks            []Task
	HideWhenEmpty    bool
	Flat             bool
	CompactMaxHeight float32
	ReduceMotion     bool
	OnOpen           func(id string)
	OnStop           func(id string)
	OnDismiss        func(id string)
	OnClearFinished  func()
	OnExpandAll      func()
}

type taskCounts struct {
	total    int
	running  int
	waiting  int
	failed   int
	finished int
}

func (counts taskCounts) canClear(opts Options) bool {
	return counts.finished > 0 && opts.OnClearFinished != nil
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

type taskRowKey struct {
	id         string
	occurrence int
}

type taskFingerprint struct {
	id, title, summary           string
	kind                         TaskKind
	status                       TaskStatus
	canOpen, canStop, canDismiss bool
}

func fingerprint(task Task) taskFingerprint {
	return taskFingerprint{
		id:         task.ID,
		title:      task.Title,
		summary:    task.Summary,
		kind:       task.Kind,
		status:     task.Status,
		canOpen:    task.CanOpen,
		canStop:    task.CanStop,
		canDismiss: task.CanDismiss,
	}
}

type taskActionTarget struct {
	key         taskRowKey
	fingerprint taskFingerprint
	nonUnique   bool
	ambiguous   bool
}

// visitTaskRows groups rows by priority, preserving host order within a group.
// Row keys count IDs in display order. Action targets count them in host order
// and keep a fingerprint when a task lacks a unique ID.
func visitTaskRows(tasks []Task, visit func(task Task, rowKey taskRowKey, target taskActionTarget)) {
	type occurrences struct{ total, source, display int }
	byID := make(map[string]occurrences, len(tasks))
	ordered := true
	hasNonUniqueID := false
	for i, task := range tasks {
		n := byID[task.ID]
		n.total++
		byID[task.ID] = n
		hasNonUniqueID = hasNonUniqueID || task.ID == "" || n.total > 1
		if i > 0 && tasks[i-1].Status.priority() > task.Status.priority() {
			ordered = false
		}
	}
	var matches map[taskFingerprint]int
	if hasNonUniqueID {
		matches = make(map[taskFingerprint]int)
		for _, task := range tasks {
			if task.ID == "" || byID[task.ID].total > 1 {
				matches[fingerprint(task)]++
			}
		}
	}
	targetFor := func(task Task, key taskRowKey) taskActionTarget {
		if !hasNonUniqueID || task.ID != "" && byID[task.ID].total == 1 {
			return taskActionTarget{key: key}
		}
		facts := fingerprint(task)
		return taskActionTarget{key: key, fingerprint: facts, nonUnique: true, ambiguous: matches[facts] != 1}
	}
	nextOccurrence := func(id string) int {
		n := byID[id]
		if n.total == 1 {
			return 0
		}
		index := n.display
		n.display++
		byID[id] = n
		return index
	}
	if ordered {
		for _, task := range tasks {
			key := taskRowKey{id: task.ID, occurrence: nextOccurrence(task.ID)}
			visit(task, key, targetFor(task, key))
		}
		return
	}
	sourceOccurrences := make([]int, len(tasks))
	for i, task := range tasks {
		n := byID[task.ID]
		if n.total == 1 {
			continue
		}
		sourceOccurrences[i] = n.source
		n.source++
		byID[task.ID] = n
	}
	for prio := 0; prio <= 5; prio++ {
		for i, task := range tasks {
			if task.Status.priority() == prio {
				rowKey := taskRowKey{id: task.ID, occurrence: nextOccurrence(task.ID)}
				target := taskRowKey{id: task.ID, occurrence: sourceOccurrences[i]}
				visit(task, rowKey, targetFor(task, target))
			}
		}
	}
}

// lookup resolves the action's target after in-place edits to the host's tasks.
func (target taskActionTarget) lookup(tasks []Task) (Task, bool) {
	if target.ambiguous {
		return Task{}, false
	}
	key := target.key
	var found Task
	matches := 0
	for _, task := range tasks {
		if task.ID != key.id {
			continue
		}
		if !target.nonUnique {
			matches++
			if matches > 1 {
				return Task{}, false
			}
			found = task
			continue
		}
		sameTask := fingerprint(task) == target.fingerprint
		if sameTask {
			matches++
		}
		if key.occurrence == 0 {
			if !sameTask {
				return Task{}, false
			}
			found = task
		}
		key.occurrence--
	}
	return found, matches == 1 && (!target.nonUnique || key.occurrence < 0)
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
	default:
		return i18n.Text(c, "taskMonitorStatusCanceled", nil)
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
