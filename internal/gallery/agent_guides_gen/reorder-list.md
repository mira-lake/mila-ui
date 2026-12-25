---
packages: ["ui/reorderlist"]
---

# Reorderable List (`ui/reorderlist`)

Interactive drag-and-drop and keyboard-reorderable list (`List`) and finite grouped list (`Groups`) with grip-only or row-surface dragging, policy validation (`CanMove`), rolling ordinals, and bounded drag auto-scroll.

## Use / Do Not Use

- Use `reorderlist.List` for user-curated priority stacks or ordered sequences with explicit drag handles, `ArrowUp`/`ArrowDown` (or `Alt+ArrowUp`/`Alt+ArrowDown`) and `Home`/`End` keyboard moves, and rolling two-digit ordinals. Use `reorderlist.Grid` for drag sorting equally sized tiles across rows.
- Use `reorderlist.Groups` when items move across finite collapsible sections (`GroupOptions.OnMove`, `reorderlist.ApplyGroupMove`, `reorderlist.MoveToGroup`).
- Do not use `ui/reorderlist` for read-only selection lists (`list.md`) or unbounded multi-thousand-row datasets (`table.md`).
- Do not key items by slice index or mutate `items` during drag preview; adopt moves only inside `Options.OnReorder` or `GroupOptions.OnMove`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/reorderlist`.
- Primary calls: `reorderlist.List(&state, items, o)` and `reorderlist.Groups(&state, groups, groupOpts)` (accepting slices, `func() []...`, `*ui.Signal`, `*ui.Memo`, or `*ui.Async`).
- Helpers & state: `reorderlist.MoveSlice`, `reorderlist.ApplyGroupMove`, `reorderlist.MoveToGroup`, `reorderlist.State` (`State.Dragging`, `State.ActiveID`, `State.TargetIndex`, `State.TargetDisallowed`, `State.Cancel`, `State.FocusHandle`, `State.Reveal`).
- Types & enums: `reorderlist.Item`, `reorderlist.Group`, `reorderlist.Move`, `reorderlist.GroupMove`, `reorderlist.Options` (dynamic fields use `prop.Text`: `Label`, `EmptyMessage`, `SelectedID`, plus `Accent` and `HideNumbers`; disable via `.Disabled(...)` on the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`), `reorderlist.GroupOptions`, `reorderlist.Surface` (`reorderlist.SurfaceCards`, `SurfaceInset`, `SurfaceFlush`), `reorderlist.DragHandle` (`reorderlist.HandleGripOnly`, `HandleRow`, `HandleHeader`).
- Forms: `ReorderableList-01..ReorderableList-05` (priority stack with validation spring-back, scroll-bounded list with auto-scroll and switches, compact 40 DIP single-line rows, grouped commands, visibility transfer groups).

- `ReorderableList-06` uses `reorderlist.HandleHeader` to drag from the title or `Options.Header` slot while the body stays independent.
- `ReorderableGrid-01` uses `reorderlist.Grid(items, o)` with `reorderlist.GridItem` and `reorderlist.GridOptions`. Bound the viewport height. Keep `Content` presentational. Click, Space, or Enter activates, Alt+arrow moves one slot. Apply final indices with `reorderlist.MoveSlice`.

## State, Identity & Host Ownership

- Retain one `reorderlist.State` per mounted list and window (a `nil` `*State` normalizes safely to internal state; use `ui.DynamicOn` to swap `State` owners on a mounted list); assign every `Item` and `Group` a unique, non-empty, stable `ID` with no NUL bytes, and set non-zero `Item.Revision` / `Group.Revision` when custom slot subtrees (`Leading`, `Body`, `Trailing`, `Actions`, `HeaderActions`) should preserve mounted focus/local state across reorders and sibling updates until bumped.
- No public `Close()` method exists on `ui/reorderlist`; active drags cancel cleanly on `Escape`, `State.Cancel()`, disabling, external slice ID changes mid-drag, or unmount.
- Host owns authoritative slice order, collapse flags (`Group.Collapsed`, `GroupOptions.OnToggleCollapse`), `Options.SelectedID`, and row-local `Actions` state.

## Key Contracts & Pitfalls

- Default `DragHandle` is `reorderlist.HandleGripOnly` so `Item.Title` and `Item.Detail` stay selectable without fighting drags when `OnSelect == nil`; `reorderlist.HandleRow` or supplying `OnSelect` disables text selection on `Title` and `Detail` so row clicks and drags do not conflict.
- `Options.CanMove` and `GroupOptions.CanMove` gate landing slots during drag preview and keyboard navigation; declining a move inside `OnReorder` or `OnMove` springs the card back cleanly.
- If `items` has `< 2` items, the list element is disabled, `Options.OnReorder == nil`, or duplicate/empty `Item.ID`s exist, grip handles become non-interactive while body text and `Item.Actions` remain usable (`Groups` ignores `Options.OnReorder` and `Options.CanMove` in favor of `GroupOptions.OnMove` and `GroupOptions.CanMove`).
- Use `SurfaceFlush` inside settings sections or cards to avoid card-in-card nesting; set `Options.Height`, `Options.MaxHeight`, or `Options.Scroll` (`*ui.ScrollState`) for drag-edge auto-scrolling and `State.Reveal(id)`.

## Related & Next Hop

- Non-reorderable selectable lists: [list.md](list.md)
- Data list patterns: [patterns-data.md](../patterns-data.md)
