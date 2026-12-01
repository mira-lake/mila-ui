---
packages: ["ui/reorderlist"]
---

# Reorderable List (`ui/reorderlist`)

Interactive drag-and-drop and keyboard-reorderable list (`List`) and finite grouped list (`Groups`) with grip-only or row-surface dragging, policy validation (`CanMove`), rolling ordinals, and bounded drag auto-scroll.

## Use / Do Not Use

- Use `reorderlist.List` for user-curated priority stacks or ordered sequences with explicit drag handles, `Alt+Up`/`Alt+Down` keyboard moves, and rolling two-digit ordinals.
- Use `reorderlist.Groups` when items move across finite collapsible sections (`GroupOptions.OnMove`, `reorderlist.ApplyGroupMove`, `reorderlist.MoveToGroup`).
- Do not use `ui/reorderlist` for read-only selection lists (`components/list.md`) or multi-column Kanban boards.
- Do not key items by slice index or mutate `items` during drag preview; adopt moves only inside `Options.OnReorder` or `GroupOptions.OnMove`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/reorderlist`.
- Primary calls: `reorderlist.List(c, &state, items, o)` and `reorderlist.Groups(c, &state, groups, groupOpts)`.
- Helpers & state: `reorderlist.MoveSlice`, `reorderlist.ApplyGroupMove`, `reorderlist.MoveToGroup`, `reorderlist.State` (`State.Dragging`, `State.ActiveID`, `State.TargetIndex`, `State.TargetDisallowed`, `State.Cancel`, `State.FocusHandle`, `State.Reveal`).
- Types & enums: `reorderlist.Item`, `reorderlist.Group`, `reorderlist.Move`, `reorderlist.GroupMove`, `reorderlist.Options`, `reorderlist.GroupOptions`, `reorderlist.Surface` (`reorderlist.SurfaceCards`, `SurfaceInset`, `SurfaceFlush`), `reorderlist.DragHandle` (`reorderlist.HandleGripOnly`, `HandleRow`).
- Forms: `ReorderableList-01..ReorderableList-05` (priority stack with validation spring-back, scroll-bounded list with auto-scroll and switches, compact 40 DIP single-line rows, grouped commands, visibility transfer groups).

## State, Identity & Host Ownership

- Key `reorderlist.List` / `reorderlist.Groups` with `c.Key(...)` and retain one `reorderlist.State` per list and window; assign every `Item` and `Group` a unique, non-empty, stable `ID`.
- No public `Close()` method exists on `ui/reorderlist`; active drags cancel cleanly on `Escape`, `State.Cancel()`, disabling, external slice ID changes mid-drag, or unmount.
- Host owns authoritative slice order, collapse flags (`Group.Collapsed`, `GroupOptions.OnToggleCollapse`), `SelectedID`, and row-local `Actions` state.

## Key Contracts & Pitfalls

- Default `DragHandle` is `reorderlist.HandleGripOnly` so `Item.Title` and `Item.Detail` stay selectable without fighting drags; `reorderlist.HandleRow` allows dragging from the non-action row surface while disabling text selection.
- `Options.CanMove` and `GroupOptions.CanMove` gate landing slots during drag preview and keyboard navigation; declining a move inside `OnReorder` springs the card back cleanly.
- If `items` has `< 2` items, `Options.Disabled: true`, `Options.OnReorder == nil`, or duplicate/empty `Item.ID`s, grip handles become non-interactive while body text and `Item.Actions` remain usable.
- Use `SurfaceFlush` inside settings sections or cards to avoid card-in-card nesting; set `Options.Height`, `Options.MaxHeight`, or `Options.Scroll` for drag-edge auto-scrolling.

## Related & Next Hop

- Non-reorderable selectable lists: [list.md](list.md)
- Data list patterns: [patterns-data.md](../patterns-data.md)
