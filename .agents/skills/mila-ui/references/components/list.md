---
packages: ["ui/list"]
---

# List & Timeline (`ui/list`)

Compact selectable information list and timeline rail built on native `ui.List` selection, stable item identity, finite expansion windows, and reserved leading/trailing/action slots.

## Use / Do Not Use

- Use `list.List` for compact object rows with controlled selection, double-click/Enter activation, optional leading icons or custom graphics, and per-row trailing status or actions.
- Use `list.Options{Timeline: true}` for vertical event timelines sharing the same row identity and action slots.
- Use `list.Row` directly when composing custom standalone rows outside a `list.List` container.
- Do not use `Options.Limit` as a virtualization or server pagination API; use `ui/table` or host paging for large datasets.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/list`.
- Primary calls: `list.List(&state, items, o)` (accepting `[]list.Item`, `func() []list.Item`, `*ui.Signal[[]list.Item]`, `*ui.Memo[[]list.Item]`, or `*ui.Async[[]list.Item]`) and `list.Row(item, rowOpts)` with `list.State`, `list.Item`, `list.Options` (dynamic fields use `prop.Text`, `prop.Bool`, and getter functions directly: `Label`, `SelectedID`, `EmptyMessage`, `Limit`, `Expanded`, `MoreLabel`, `LessLabel`; disable via `.Disabled(...)` on the returned `ui.Element`), and `list.RowOptions`.
- State helpers: `State.Focus()` and `State.Reveal(id)`.
- Forms: `List-01..List-04` (compact rows, reserved trailing/action slots with hover reveal, finite expansion window, timeline markers and trimmed rails).

## State, Identity & Host Ownership

- Retain one `list.State` per simultaneous mount and window (`list.List(nil, items, o)` panics). Every `list.Item` must carry a unique, non-empty, stable `Item.ID` independent of title, context, order, or locale; wrap dynamic view switches in `ui.DynamicOn` or use separate `State` owners.
- No public `Close()` method exists on `ui/list`; unmount cleanup is automatic, and synchronous `Leading`/`Trailing`/`Actions` callbacks must never retain elements.
- Caller owns the authoritative `Options.SelectedID`, item source, expansion boolean (`Options.Expanded`), and mutation side effects for `Options.OnSelect`, `Options.OnActivate`, and `Options.OnExpandedChange`.

## Key Contracts & Pitfalls

- `Options.OnSelect` tracks inspection by keyboard or row click. `Options.OnActivate` handles title clicks, Enter and double-clicks. By default only `Timeline` titles request selection before activation. With `Options.ActivateOnClick`, a single click on a row or title in either layout requests selection if the ID changed, then activates the item. Disabled rows only request selection. Each click counts independently. Embedded buttons keep their own actions and arrow keys only select. A nil `OnActivate` leaves titles as plain text.
- `Item.Disabled` disables title/action controls and row activation while keeping the row inspectable; disabling the returned list element disables the entire list and expansion button. An absent `Options.SelectedID` renders no selection without mutating caller state.
- When adding custom buttons inside `Item.Actions`, bind Enter (`OnShortcut(0, ui.KeyEnter, ...)`) alongside `OnClick` because the native list owns an ancestor Enter binding.
- `Item.Leading` accepts an optional synchronous `func()` builder for the leading 14 DIP slot (precedence: `Timeline` rail > `Item.Leading` > `Item.Icon` > `RowOptions.ReserveLeading`).
- `Options.RevealActions` hides action controls until hover or row/child focus while reserving `Options.ActionsWidth` so rows never reflow; `Options.Flush` disables `Options.Bordered`.
- `State.Reveal(id)` scrolls by original ID after explicit expansion without moving selection or focus; an empty or missing ID cancels any pending reveal.

## Layout & Sizing

- Set `Options.TruncateMiddle` or `RowOptions.TruncateMiddle` for path titles whose first and last segments must stay visible.
- Set `Options.FitTrailing` or `RowOptions.FitTrailing` for short custom `Item.Trailing` content that should resize in place. Plain `Item.Time` keeps its reserved width.
- Rows default to 28 DIP height with a 14 DIP icon/marker gutter; `Options.TrailingWidth` defaults to 44 DIP and `Options.ActionsWidth` to 28 DIP when their slots are populated. Set `Height` (or `Grow`) on the returned `ui.Element` for a bounded scrolling viewport.

## Related & Next Hop

- Selection and action list patterns: [patterns-data.md](../patterns-data.md)
- Reorderable drag-and-drop lists: [reorder-list.md](reorder-list.md)
