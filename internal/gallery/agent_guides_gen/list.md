---
packages: ["ui/list"]
---

# List & Timeline (`ui/list`)

Compact selectable information list and timeline rail built on native `ui.List` selection, stable item identity, finite expansion windows, and reserved trailing/action slots.

## Use / Do Not Use

- Use `list.List` for compact object rows with controlled selection, double-click/Enter activation, optional leading icons, and per-row trailing status or actions.
- Use `list.Options{Timeline: true}` for vertical event timelines sharing the same row identity and action slots.
- Use `list.Row` directly when composing custom standalone rows outside a `list.List` container.
- Do not use `Options.Limit` as a virtualization or server pagination API; use `ui/table` or host paging for large datasets.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/list`.
- Primary calls: `list.List(c, &state, items, o)` and `list.Row(c, item, rowOpts)` with `list.State`, `list.Item`, `list.Options`, and `list.RowOptions`.
- State helpers: `State.Focus(c)` and `State.Reveal(id)`.
- Forms: `List-01..List-03`, `Timeline-01` (compact rows, reserved trailing/action slots with hover reveal, finite expansion window, timeline markers and trimmed rails).

## State, Identity & Host Ownership

- Key `list.List` with `c.Key(...)` and retain one `list.State` per mount and window. `list.List(c, nil, items, o)` panics. Every `list.Item` must carry a unique, non-empty, stable `Item.ID` independent of title or sort order.
- No public `Close()` method exists on `ui/list`; unmount cleanup is automatic, and `Trailing`/`Actions` callbacks must never retain `*ui.Context` or elements.
- Caller owns the authoritative `Options.SelectedID`, item slice, expansion boolean (`Options.Expanded`), and mutation side effects for `Options.OnSelect`, `Options.OnActivate`, and `Options.OnExpandedChange`.

## Key Contracts & Pitfalls

- `Options.OnSelect` tracks inspection (arrow navigation or row click), whereas `Options.OnActivate` fires distinctly on title click, Enter, or double-click; nil `OnActivate` renders titles as plain text.
- `Item.Disabled` disables title/action controls and row activation while keeping the row inspectable; an absent `Options.SelectedID` renders no selection without mutating caller state.
- When adding custom buttons inside `Item.Actions`, bind Enter (`OnShortcut`) alongside `OnClick` because the native list owns an ancestor Enter binding.
- `Item.Leading` accepts an optional synchronous `func(*ui.Context)` builder for the leading 14 DIP slot (precedence: `Timeline` rail > `Item.Leading` > `Item.Icon` > `RowOptions.ReserveLeading`).
- `Options.RevealActions` hides action controls until hover or row/child focus while reserving `Options.ActionsWidth` so rows never reflow; `Options.Flush` disables `Options.Bordered`.

## Layout & Sizing

- Rows default to 28 DIP height with a 14 DIP icon/marker gutter; `Options.TrailingWidth` defaults to 44 DIP and `Options.ActionsWidth` to 28 DIP when their slots are populated. Bound `list.List` height for scrolling.

## Related & Next Hop

- Selection and action list patterns: [patterns-data.md](../patterns-data.md)
- Reorderable drag-and-drop lists: [reorder-list.md](reorder-list.md)
