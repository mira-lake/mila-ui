---
packages: ["ui/selectionbar"]
---

# Selection Bar (`ui/selectionbar`)

Contextual bulk-action toolbar (`selectionbar.Bar`) that enters smoothly when host selection count is positive, stabilizes action positions across digit/plural changes, and restores focus on clear.

## Use / Do Not Use

- Use `selectionbar.Bar` as an embedded bottom/header strip or bounded floating bar (`Options.Floating: true`) over selectable tables, lists, or grids.
- Call `selectionbar.Bar(c, o)` on every view build even when `Options.Count == 0` so exit transitions can finish cleanly and local state remains attached.
- Do not use `ui/selectionbar` to store selected IDs, confirm destructive actions, or infer request completion; the host owns selection storage and `Action.OnClick` mutations.
- Do not pass mutable or non-unique `Action.ID` values; each action's `ID` preserves layout identity across label or busy updates.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/selectionbar`.
- Primary call: `selectionbar.Bar(c, o)` with `selectionbar.Options` and `selectionbar.Action`.
- `selectionbar.Options` fields: `Count`, `Total`, `Actions`, `Noun`, `NounPlural`, `OnClear`, `Floating`, `ReturnFocus`, `ReduceMotion`.
- Forms: `SelectionToolbar-01` (embedded and bounded floating contextual bulk-action bar over a selectable table).

## State, Identity & Host Ownership

- Key `selectionbar.Bar` with `c.Key(...)` among siblings and supply unique `Action.ID` values.
- No retained widget state struct or public `Close()` method exists on `ui/selectionbar`; exit animations settle and unmount via a single native wake-up.
- Host owns the selection set (`Options.Count`, `Options.Total`), `Options.OnClear` (clearing selection), `Action.Busy` / `Action.Disabled`, and `Options.ReturnFocus` (`*ui.Handle` receiving focus if focus is inside the bar when cleared).

## Key Contracts & Pitfalls

- `Options.Total` reserves the maximum digit width of the count slot and `Noun` / `NounPlural` reserves the wider pluralization width so bulk action buttons never shift horizontally as `Count` changes.
- Actions with `Action.Disabled`, `Action.Busy`, or nil `Action.OnClick` remain readable without accepting activation or focus.
- `Options.Floating: true` styles the bar with raised overlay elevation without pinning it to the window edge; the host positions it inside a bounded container (such as `Absolute().Bottom(12)`).
- Appearing never steals focus, and `Escape` does nothing (the bar is not a modal popup); `Options.ReduceMotion` disables surface travel and digit rolling while keeping opacity fades.

## Related & Next Hop

- Selectable lists and tables: [list.md](list.md)
- Data bulk-action patterns: [patterns-data.md](../patterns-data.md)
