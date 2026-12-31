# Background processes (`x/taskmonitor`)

The **Status Bar Entries** example (`StatusEntry-01`) shows the trigger alongside [plans](todo.md) and [goals](goal.md).

Keep the popover mounted to animate changes in visibility. Existing entries appear immediately on mount. Hiding an entry dismisses its panel and removes it from keyboard navigation immediately. Reduced motion skips the transition.

`github.com/mira-lake/mila-ui/x/taskmonitor` is a composite widget for inspecting and managing
host-owned background tasks and background processes — shell commands, build or
publish jobs, long-running scripts or preview servers, and scheduled jobs (for
delegated subagents or session trees, use `x/taskcard` or `x/threadpanel`).
Packages under `x/*` are experimental, are not covered by the stable `ui/*` v1
compatibility commitment, and may change as domain patterns evolve.
`TaskMonitor-01` (Background processes) lives in
**AI Agents & Sessions → Background processes**.

By default (`Options.ProcessMode: false`), the monitor preserves generic
background-task wording and fallback badge counts. Set `Options.ProcessMode: true`
for host-tracked background processes (such as a composer working-bar entry):
default titles, tooltips, descriptions, empty states, and action labels align to
background processes, and the `Popover` trigger badge counts only confirmed
`TaskRunning` items (omitting any number at zero instead of falling back to
failed, waiting, or total counts).

It provides two synchronized presentation surfaces over the same `Task` slice
and row layout:

- **`taskmonitor.Popover(state, tasks, opts)`**: a quiet 24-DIP ghost trigger with
  live status indicators and tabular-nums count badges that opens a floating
  panel. It prefers the space above the trigger and can flip below.
- **`taskmonitor.Panel(state, tasks, opts)`**: a three-stage collapsible section
  (collapsed header, compact bounded scrollable list defaulting to 212 DIPs via
  `Options.CompactMaxHeight`, and full-height expansion toggled from the header
  action or `State.SetFullHeight`) in framed card or `Flat: true` sidebar stack
  appearance.

## Usage

```go
package taskmonitorexample

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type Model struct {
	Popover    taskmonitor.State
	Panel      taskmonitor.State
	Tasks      *ui.Signal[[]taskmonitor.Task]
	Appearance *ui.Signal[*theme.Appearance]
	OnOpen     func(string)
	OnStop     func(string)
	OnDismiss  func(string)
}

func NewModel(tasks []taskmonitor.Task, appearance *theme.Appearance) *Model {
	return &Model{
		Tasks:      ui.NewSignalFunc(tasks, nil),
		Appearance: ui.NewSignal(appearance),
	}
}

func (m *Model) View() {
	theme.AdoptAppearance(m.Appearance)
	opts := taskmonitor.Options{
		ProcessMode:   true,
		HideWhenEmpty: false,
		Flat:          true,
		OnOpen:        m.OnOpen,
		OnStop:        m.OnStop,
		OnDismiss:     m.OnDismiss,
		OnClearFinished: func() {
			tasks := m.Tasks.Peek()
			kept := make([]taskmonitor.Task, 0, len(tasks))
			for _, task := range tasks {
				if task.Status == taskmonitor.TaskRunning || task.Status == taskmonitor.TaskWaiting || task.Status == taskmonitor.TaskUnknown {
					kept = append(kept, task)
				}
			}
			m.Tasks.Set(kept)
		},
		OnExpandAll: func() {
			m.Panel.SetExpanded(true)
			m.Panel.SetFullHeight(true)
		},
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.SpaceGroup)).Children(func() {
		taskmonitor.Popover(&m.Popover, m.Tasks, opts)
		taskmonitor.Panel(&m.Panel, m.Tasks, opts).Style(s.Width(0), s.Grow(1))
	})
}
```

Install the row callbacks on the model before mounting `m.View`. Both
surfaces read `m.Tasks` directly as the second argument. Publish a fresh slice
with `m.Tasks.Set(next)` on the UI thread when tasks or elapsed labels change.
The clear action reads the latest snapshot and leaves the previous slice intact.

## Ownership and state

- Retain one [`State`](../../x/taskmonitor/state.go) per independent surface
  and window. `Open()`, `Expanded()`, and `FullHeight()` track changes in
  bindings. Each state also retains the surface's scroll positions.
  Wrap `Popover` or `Panel` in `ui.DynamicOn` to switch state owners. A nil
  state renders nothing.
- A zero-value `State` starts `Panel` expanded with a compact scrolling list.
  `Expanded()` returns true and `FullHeight()` returns false. Call
  `State.SetExpanded(false)` before mounting to start collapsed, or
  `State.SetFullHeight(true)` to lift the compact height cap so the list expands
  naturally to fit all rows and scrolls internally only when it reaches the
  parent container's height limit.
- Use `State.SetOpen(true)` to open a popover and `State.Dismiss()` to close
  it. Disabling, hiding or unmounting its trigger closes the popover. Set
  `Options.PreferAboveCompact: true` when `Popover` sits above a composer or
  bottom bar to keep it anchored above the trigger whenever at least 220 DIPs of
  space remain above it (capping height to fit instead of flipping below over
  adjacent controls; false uses the full 340-DIP budget).
- The host owns task lifecycle, elapsed formatting, log/output navigation
  (`OnOpen`), cancellation (`OnStop`), per-row removal (`OnDismiss`), and bulk
  cleanup (`OnClearFinished`). The monitor performs no task I/O. Running
  indicators animate while visible.

## Status priority and row actions

- Rows are stably ordered by operational priority: `TaskRunning` →
  `TaskWaiting` → `TaskUnknown` → `TaskFailed` → `TaskCompleted` →
  `TaskCanceled`, preserving host order within each status group.
- `TaskUnknown` marks entries whose state cannot be confirmed (for example, when
  the host connection is lost). It is neither running nor finished, displays an
  explicit unknown-status readout without stale elapsed text, and blocks stop,
  dismiss, and clear-finished actions while still allowing `OnOpen` when
  `CanOpen` is true.
- Each row pairs its status mark with a 12-DIP `TaskKind` icon in a fixed
  16×16 DIP slot with a tooltip and accessible label. The slot keeps titles
  aligned across task kinds.
  Failed task titles use danger text contrast (`tok.Status.Danger.Text`).
- Give tasks stable, unique IDs. Each action needs its matching callback
  and permission flag. Stop applies to `TaskRunning` (and `TaskWaiting` when
  `Options.ProcessMode` is false), and dismiss applies to finished statuses
  (`TaskCompleted`, `TaskFailed`, `TaskCanceled`). Wrap the surface in
  `ui.DynamicOn` if callbacks or static options (`ProcessMode`, `HideWhenEmpty`,
  `Flat`, `CompactMaxHeight`) change across mounts.
- Quick row actions (`CanOpen`, `CanStop`, `CanDismiss`) float over the trailing
  edge on row hover or keyboard `FocusWithin` with a matching hover backdrop,
  leaving zero reserved dead space at rest and keeping buttons reachable via
  Tab without shifting row layout.
- Closed popovers build no task rows. `HideWhenEmpty: true` closes the
  popover and hides its trigger when the list empties. The panel remains
  available.
