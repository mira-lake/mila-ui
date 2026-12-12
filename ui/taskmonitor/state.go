package taskmonitor

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	TaskCommand TaskKind = 0
	// TaskBuild represents a build, test, or publish pipeline job.
	// Value 1 is reserved so retained TaskKind values keep stable numeric IDs.
	TaskBuild TaskKind = 2
	// TaskSchedule represents a scheduled or recurring background job.
	TaskSchedule TaskKind = 3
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
	open, expanded, fullHeight *ui.Signal[bool]
	scroll, panelScroll        *ui.ScrollState
}

func (s *State) init() {
	if s.open == nil {
		s.open = ui.NewSignal(false).OwnedWrite()
		s.expanded = ui.NewSignal(true)
		s.fullHeight = ui.NewSignal(false)
		s.scroll = ui.NewScrollState()
		s.panelScroll = ui.NewScrollState()
	}
}

// Open reports whether the popover is open. It tracks changes in a binding.
func (s *State) Open() bool {
	if s == nil {
		return false
	}
	s.init()
	return s.open.Get()
}

// SetOpen changes popover visibility.
func (s *State) SetOpen(open bool) {
	if s != nil {
		s.init()
		s.open.Set(open)
	}
}

// Close dismisses the floating task monitor popover.
func (s *State) Close() { s.SetOpen(false) }

// Expanded reports panel disclosure, defaulting to true.
func (s *State) Expanded() bool {
	if s == nil {
		return false
	}
	s.init()
	return s.expanded.Get()
}

// SetExpanded changes panel disclosure, preserving its height preference.
func (s *State) SetExpanded(expanded bool) {
	if s != nil {
		s.init()
		s.expanded.Set(expanded)
	}
}

// FullHeight reports whether the compact cap is lifted.
func (s *State) FullHeight() bool {
	if s == nil {
		return false
	}
	s.init()
	return s.fullHeight.Get()
}

// SetFullHeight lifts or restores the compact cap without changing disclosure.
func (s *State) SetFullHeight(full bool) {
	if s != nil {
		s.init()
		s.fullHeight.Set(full)
	}
}

// Options configures both Popover and Panel presentations over the same task list.
// All task facts, ordering stability within status groups, and action execution
// remain host-owned. CompactMaxHeight bounds the Panel task list in standard
// expanded mode (defaulting to 212 DIPs, roughly six rows, when zero or non-finite).
// Non-nil Func fields override their corresponding values. StateFunc replaces
// the owner passed to Panel or Popover. Publish task changes through TasksFunc.
// Action getters supply the current callback, including nil to revoke it.
type Options struct {
	StateFunc            func() *State
	TitleFunc            func() string
	TasksFunc            func() []Task
	HideWhenEmptyFunc    func() bool
	CompactMaxHeightFunc func() float32
	ReduceMotionFunc     func() bool
	OnOpenFunc           func() func(string)
	OnStopFunc           func() func(string)
	OnDismissFunc        func() func(string)
	OnClearFinishedFunc  func() func()
	OnExpandAllFunc      func() func()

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

func (m *monitor) resolveTitle(o Options) string {
	if title := readers.Resolve(o.Title, o.TitleFunc); title != "" {
		return title
	}
	return i18n.TextFor(m.locale(), "taskMonitorTitle", nil)
}

func (m *monitor) statusLabel(s TaskStatus) string {
	switch s {
	case TaskRunning:
		return i18n.TextFor(m.locale(), "taskMonitorStatusRunning", nil)
	case TaskWaiting:
		return i18n.TextFor(m.locale(), "taskMonitorStatusWaiting", nil)
	case TaskCompleted:
		return i18n.TextFor(m.locale(), "taskMonitorStatusCompleted", nil)
	case TaskFailed:
		return i18n.TextFor(m.locale(), "taskMonitorStatusFailed", nil)
	default:
		return i18n.TextFor(m.locale(), "taskMonitorStatusCanceled", nil)
	}
}

func (m *monitor) kindLabel(k TaskKind) string {
	switch k {
	case TaskCommand:
		return i18n.TextFor(m.locale(), "taskMonitorKindCommand", nil)
	case TaskBuild:
		return i18n.TextFor(m.locale(), "taskMonitorKindBuild", nil)
	case TaskSchedule:
		return i18n.TextFor(m.locale(), "taskMonitorKindSchedule", nil)
	default:
		return i18n.TextFor(m.locale(), "taskMonitorKindCommand", nil)
	}
}

func (m *monitor) triggerDescription(counts taskCounts) string {
	switch {
	case counts.total == 0:
		return i18n.TextFor(m.locale(), "taskMonitorEmpty", nil)
	case counts.running > 0 && counts.running < counts.total:
		return i18n.TextFor(m.locale(), "taskMonitorRunningOfTotal", map[string]any{"running": counts.running, "total": counts.total})
	case counts.running > 0:
		return i18n.TextFor(m.locale(), "taskMonitorRunningCount", map[string]any{"running": counts.running})
	case counts.failed > 0:
		return i18n.TextFor(m.locale(), "taskMonitorFailedCount", map[string]any{"failed": counts.failed})
	case counts.waiting > 0:
		return i18n.TextFor(m.locale(), "taskMonitorWaitingCount", map[string]any{"waiting": counts.waiting})
	default:
		return i18n.TextFor(m.locale(), "taskMonitorTotalCount", map[string]any{"total": counts.total})
	}
}
