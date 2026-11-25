# Background task monitor

`ui/taskmonitor` is an L3 composite widget for inspecting and managing
host-owned background tasks — shell commands, delegated subagents, build or
publish jobs, and scheduled tasks. `TaskMonitor-01` (Background Task Monitor,
`task-monitor`, page 765) lives in AI Components → Background Tasks.

It provides two synchronized presentation surfaces over the same `Task` slice
and row layout:

- **`taskmonitor.Popover(c, state, opts)`**: a quiet 26-DIP ghost trigger with
  live status indicators and tabular-nums count badges that opens an upward
  floating panel above a composer toolbar or status bar.
- **`taskmonitor.Panel(c, state, opts)`**: a collapsible section built on
  `card.ExpandableCard` (in either framed card or `Flat: true` sidebar stack
  appearance) for inspector sidebars.

## Usage

```go
package taskmonitorexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type Model struct {
	Popover    taskmonitor.State
	Panel      taskmonitor.State
	Tasks      []taskmonitor.Task
	Appearance *theme.Appearance
}

func (m *Model) View(c *ui.Context) {
	opts := taskmonitor.Options{
		Tasks:         m.Tasks,
		HideWhenEmpty: false,
		Flat:          true,
		Appearance:    m.Appearance,
		OnOpen:        func(id string) {},
		OnStop:        func(id string) {},
		OnDismiss:     func(id string) {},
		OnClearFinished: func() {
			kept := m.Tasks[:0]
			for _, task := range m.Tasks {
				if task.Status == taskmonitor.TaskRunning || task.Status == taskmonitor.TaskWaiting {
					kept = append(kept, task)
				}
			}
			m.Tasks = kept
		},
		OnExpandAll: func() {
			m.Panel.SetExpanded(true)
		},
	}
	ui.Row(c).FillWidth().Gap(16).Children(func() {
		c.Key("toolbar-popover")
		taskmonitor.Popover(c, &m.Popover, opts)
		c.Key("sidebar-panel")
		taskmonitor.Panel(c, &m.Panel, opts)
	})
}
```

## Ownership and state

- Retain one [`State`](../../ui/taskmonitor/state.go) per independent surface
  and window. `State` holds only UI visibility (`Open`, `Expanded`), native
  trigger focus handle, and scroll position.
- A zero-value `State` starts `Panel` expanded (`Expanded == true`) on first
  render. Call `State.SetExpanded(false)` beforehand to start collapsed.
- Call `State.Close()` to dismiss an open popover programmatically.
- The host owns task lifecycle, elapsed formatting, log/output navigation
  (`OnOpen`), cancellation (`OnStop`), per-row removal (`OnDismiss`), and bulk
  cleanup (`OnClearFinished`). The package performs zero I/O and starts no
  timers or background goroutines.

## Status priority and row actions

- Rows are stably ordered by operational priority: `TaskRunning` →
  `TaskWaiting` → `TaskFailed` → `TaskCompleted` → `TaskCanceled`, preserving
  host order within each status group.
- Quick row actions (`CanOpen`, `CanStop`, `CanDismiss`) remain in the semantic
  tree and reveal on row hover or keyboard `FocusWithin` without shifting row
  layout.
- Closed popovers build no task rows. `HideWhenEmpty: true` collapses `Open`
  and emits no trigger element when `Tasks` is empty.
