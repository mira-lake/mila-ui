# Shared Library Maintenance

This guide records shared semantic styling, state/reader lifetime, and layout invariants across `ui/*`. For package layout, naming, and GoDoc rules, see [design-rationale.md](design-rationale.md); for component-specific styling and motion, see [custom-patterns.md](custom-patterns.md); for validation gates, see [../contributing/README.md](../contributing/README.md).

## Semantic Appearance & Surfaces

- Inspect all callers of a shared token in `ui/theme` before changing its value. Unrelated dimensions that happen to share the same pixel number keep distinct semantic roles.
- Shared overlay, popover, dialog, drawer, and header chrome lives in `ui/surface` ([dialog](../../ui/surface/dialog.go), [drawer](../../ui/surface/drawer.go), and [shared surfaces](../../ui/surface/surface.go)), while card and expandable disclosure containers live in `ui/card` (`expandable.go`). Reuse native MyGo widgets for focus, keyboard operation, and accessible disclosure.

## Reader & Snapshot Lifetime

- State belongs to the caller's domain object and window (`*State` structs). Retain stable keys while a view is temporarily hidden or switched to another tab.
- `Close()` invalidates in-flight async receipts while preserving user reading preferences where appropriate. On permanent disposal, close retained states such as `status.PreferenceField` and `codeeditor.FileDocument` with their `Close` methods and drop host references so callbacks and buffers can be collected. A standalone editing view takes a host-retained `*editor.State`. A file-backed tab owns a `*codeeditor.FileDocument` and closes the document on retirement.

## Shared Native Lifetime Primitives (`internal/uishared/*`)

When multiple component packages share a MyGo lifetime invariant, use the shared `internal/uishared/*` primitives instead of re-implementing ad-hoc locals or manual maps:

- **Window-lifetime handle reuse (`internal/uishared/handlepool`)**: `ui.Handle` IDs belong to the owning window. Never zero a bound handle on hide/reopen, and never accumulate fresh handles across dynamic item turnover. Use `handlepool.Local` for transient element-owned handles, or `handlepool.For(c)` (`Take`/`Put`) when a state struct preserves slot identity across dynamic lists or reels.
- **Mount-to-owner lifetime (`internal/uishared/mount`)**: Never capture a caller `*State` once inside a `ui.Local` closer—if the caller swaps state pointers on the same mounted element, the stale closer leaks or retires the wrong owner. Use `mount.Bind` so replacing an owner retires the previous one, unmounting retires the current one, and delayed exit cleanup cannot close a remounted owner.
- **Overlay instance, leave-grace & exit rhythm (`internal/uishared/overlay`)**:
  - Key window-scoped overlays by owning instance (`overlay.AnchorKey` or a dedicated key type) so two mounted instances of the same component cannot collide on shared overlay state. Wrap animated overlay panels inside a non-animated `overlay.Owner` layer so native exit copies cannot outlive the owning scope when the host unmounts.
  - Use `overlay.WatchAnchor` while presenting an anchored overlay that should retire on disable, route hide or window hide. Skip presentation if it returns nil and check its guard in deferred actions to catch ancestors disabled later in the build.
  - Reuse the shared hover-dwell, hover-dismissal, action-reveal, and floating-transition primitives instead of per-widget ad-hoc timers or curves:
    - **Cold-open hover dwell (`overlay.HoverDwell`)**: `ui/hovercard` and hover-triggered `ui/menu` share `HoverDwell` (`HoverOpenDelay = 160ms`) plus committed-anchor confirmation (`ConfirmAnchor`) before claiming open state; sibling warm-window handoff (`HoverWarmWindow = 320ms`, `HoverWarmEnterDuration = 110ms`, `HoverSwapDuration = 85ms`) remains HoverCard-only, while `ui/menu` retains its own keyboard focus suppression and in-panel takeover ownership.
    - **Enterable hover panels (`overlay.LeaveGrace`)**: `ui/hovercard`, `ui/quotapool`, and hover-triggered `ui/menu` share `HoverPanelCloseDelay` (`150ms`) so pointers can cross the trigger-to-panel corridor comfortably without sluggish tail lag.
    - **Pass-through read-only hover previews (`overlay.LeaveGrace`)**: `ui/messagenav` rail preview, `ui/composer` orchestration lens, and `ui/heatmap` cell readout share `HoverPreviewCloseDelay` (`80ms`) to bridge narrow rail/cell gaps cleanly while dismissing crisply on leave.
    - **Floating overlay enter & exit tempo**: `EnterEase` (`CubicBezier(.22, 1, .36, 1)`) for calm deceleration on entrance (`ui/hovercard`, `ui/notification`) and `ExitDuration` (`110ms`, `ui.EaseIn`) across hover panels, read-only hover previews, toasts, and anchored/floating popovers (`ui/floatingpanel`, `ui/filter`, `ui/colorpicker`, `ui/messagenav` directory).
    - **Retained hover/focus action reveal (`overlay.ApplyActionReveal`)**: `ui/card/expandable.go`, `ui/list/row.go`, `ui/taskmonitor/monitor.go`, and `ui/notificationcenter/row.go` share `ApplyActionReveal` (`ActionRevealDuration = 120ms`, `ui.EaseOut`, snapping under `ReduceMotion`, disabled ancestors, or hidden windows) without layout jitter; roving list hosts (`list.List`) and row-focus toolbars (`notificationcenter`) opt into `IgnoreInputWhenHidden`, while single-header cards, standalone `list.Row`, and `taskmonitor` rows place a non-focusable pointer shield over concealed slots so direct unhovered presses cannot fire invisible actions while Tab and Shift+Tab reach them cleanly.
    - **SDK boundary**: Native `ui.Element.Tooltip` (plain short hint, `600ms` open / `400ms` warm / immediate leave) and click-opened `surface.Popover` / `ui.PopoverBase` keep native MyGo lifecycle semantics. Explicit caller overrides (such as `hovercard.Options.CloseDelay`) continue to take precedence; `ReduceMotion` skips fade frames while still honoring pointer-gap leave grace; hidden windows or disabled/unmounted hosts clear active grace timers immediately.

## Reduced Motion & State Hygiene

- **Effective reduced motion**: Components that animate transitions, reveals, smooth scrolling, or continuous spinners must converge on `o.ReduceMotion || c.Preferences().ReduceMotion` (or read `c.Preferences().ReduceMotion` directly when no component option exists), including during an in-flight transition. New public motion options must be named `ReduceMotion` (enforced in `tests/architecture`).
- **Unified numeric rolling (`ui/motion`)**: Dynamic numeric readouts (`ui/badge`, `ui/input.NumberInput`, `ui/notificationcenter`, `ui/taskmonitor`, `ui/meter`, `ui/checklist`, `ui/progressring`, `ui/quotapool`, `ui/chart`, `ui/reorderlist`) share `motion.NumericText` / `motion.ApplyNumeric` with tabular figures (`tnum`), automatic direction tracking, shared spring tempos (`NumericDefault`, `NumericCompact`, `NumericMetric`), non-finite baseline resets, and immediate settlement under `ReduceMotion`, disabled ancestors, or hidden windows. Keep distinct contracts separate (such as `ui/selectionbar`, which preserves cross-fade under `ReduceMotion`, and pinned native `ui/input.DecimalInput`).
- **Complete gesture resets & live state**: Any drag/press/hover reset helper must clear every gesture-scoped offset and anchor field together. Delete write-only or zero-read state fields instead of carrying dead fields across refactors.

## Bounded Readers Below Toolbars

A scrollable reader below a fixed toolbar must use `FillWidth().Grow(1).MinHeight(0)` rather than full-parent `Fill()`, keeping its body bounded within the remaining viewport height. Verify committed bounds inside real composite consumers at `1280×900` in light and dark themes.

## Key Domain Packages

- **Sidebars (`ui/sidebar`)**: `Sidebar` (`sidebar.go`) uses MyGo `TreeBase` + `Scroll` and composes `menu.ActionMenu` for row-local context actions. `WorkspaceTree` (`workspace_tree.go`) virtualizes lists above 48 visible rows using `workspace_virtual.go`. See [Sidebar](../components/sidebar.md) and [Project Navigation](../components/project-navigation.md).
- **Splits & Shell Layout (`ui/split`)**: `SplitLayout` (`split.go`), `WorkbenchLayout` (`workbench.go`) and `ShellLayout` (`shell.go`) provide draggable rails and multi-slot application geometry with floating/docked recovery; see [../components/split.md](../components/split.md) and [../components/shell-layout.md](../components/shell-layout.md).
- **Calendars (`ui/calendar`)**: `Calendar`, `DatePicker`, and `DateRangePicker` (`calendar.go`, `state.go`, `datepicker.go`) compose native `ButtonBase` and `PopoverBase`; see [../components/calendar.md](../components/calendar.md).
- **File Trees (`ui/filetree`)**: `FileTree` (`filetree.go`, `state.go`, `view.go`, `toolbar.go`, `appearance.go`, `ref.go`) owns directory snapshots, inline drafts, and explorer commands while keeping filesystem/Git I/O in the caller; see [../components/file-tree.md](../components/file-tree.md).
- **Code, Diff & Markdown (`ui/codeblock`, `ui/codeeditor`, `ui/diffviewer`, `ui/markdown`)**: Share syntax palettes (`ui/codeblock/theme.go`) and compact header chrome (`internal/uishared/codechrome/chrome.go`) over official MyGo `editor` and `markdown` engines; see [../components/code-block.md](../components/code-block.md), [../components/code-editor.md](../components/code-editor.md), [../components/diff-viewer.md](../components/diff-viewer.md), and [../components/markdown-reader.md](../components/markdown-reader.md).
