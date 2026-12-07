# Background task monitor

`ui/taskmonitor` is a composite widget for inspecting and managing
host-owned background tasks — shell commands, build or publish jobs, and
scheduled tasks (for delegated agent conversations or session trees, use
`ui/taskcard` or `ui/threadpanel`). `TaskMonitor-01` (Background Task Monitor,
`task-monitor`, page 765) lives in **AI Agents & Sessions → Background Tasks**.

It provides two synchronized presentation surfaces over the same `Task` slice
and row layout:

- **`taskmonitor.Popover(c, state, opts)`**: a quiet 24-DIP ghost trigger with
  live status indicators and tabular-nums count badges that opens an upward
  floating panel above a composer toolbar or status bar.
- **`taskmonitor.Panel(c, state, opts)`**: a three-stage collapsible section
  (collapsed header, compact bounded scrollable list defaulting to 212 DIPs via
  `Options.CompactMaxHeight`, and full-height expansion toggled from the header
  action or `State.SetFullHeight`) in framed card or `Flat: true` sidebar stack
  appearance.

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
	theme.Adopt(c, m.Appearance)
	opts := taskmonitor.Options{
		Tasks:         m.Tasks,
		HideWhenEmpty: false,
		Flat:          true,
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
			m.Panel.SetFullHeight(true)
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
  and window. `State` holds only UI visibility (`Open`, `Expanded`,
  `FullHeight`), native trigger focus handle, and scroll positions.
- A zero-value `State` starts `Panel` expanded (`Expanded == true`,
  `FullHeight == false`) in compact bounded scroll mode on first render. Call
  `State.SetExpanded(false)` beforehand to start collapsed, or
  `State.SetFullHeight(true)` to lift the compact height cap so the list expands
  naturally to fit all rows and scrolls internally only when it reaches the
  parent container's height limit.
- Call `State.Close()` to dismiss an open popover programmatically.
- The host owns task lifecycle, elapsed formatting, log/output navigation
  (`OnOpen`), cancellation (`OnStop`), per-row removal (`OnDismiss`), and bulk
  cleanup (`OnClearFinished`). The package performs zero I/O and starts no
  timers or background goroutines.

## Status priority and row actions

- Rows are stably ordered by operational priority: `TaskRunning` →
  `TaskWaiting` → `TaskFailed` → `TaskCompleted` → `TaskCanceled`, preserving
  host order within each status group.
- Each row pairs its status mark with a fixed 16×16 `TaskKind` icon (with
  tooltip and accessible label) so titles align cleanly across all task kinds.
  Failed task titles use danger text contrast (`tok.Status.Danger.Text`).
- Quick row actions (`CanOpen`, `CanStop`, `CanDismiss`) float over the trailing
  edge on row hover or keyboard `FocusWithin` with a matching hover backdrop,
  leaving zero reserved dead space at rest and keeping buttons reachable via
  Tab without shifting row layout.
- Closed popovers build no task rows. `HideWhenEmpty: true` collapses `Open`
  and emits no trigger element when `Tasks` is empty.
