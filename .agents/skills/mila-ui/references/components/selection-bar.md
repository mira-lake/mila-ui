---
packages: ["ui/selectionbar"]
---

# Selection Bar (`ui/selectionbar`)

Contextual bulk-action toolbar (`selectionbar.Bar`) that enters smoothly when host selection count is positive, stabilizes action positions across digit/plural changes, and restores focus on clear.

## Use / Do Not Use

- Use `selectionbar.Bar` as an embedded bottom/header strip or bounded floating bar (`Options.Floating: true`) over selectable tables, lists, or grids.
- Mount `selectionbar.Bar(count, actions, o)` once inside the view that owns the selection, even when `*count` starts at zero, so the exit transition can finish.
- Do not use `ui/selectionbar` to store selected IDs, confirm destructive actions, or infer request completion; the host owns selection storage and `Action.OnClick` mutations.
- Do not pass mutable or non-unique `Action.ID` values; each action's `ID` preserves layout identity across label or busy updates.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/selectionbar`.
- Primary call: `selectionbar.Bar(count, actions, o)` (`count` is `*ui.Signal[int]`, `actions` satisfies `ui.ListValue[selectionbar.Action]`) with `selectionbar.Options` and `selectionbar.Action`.
- `selectionbar.Options` fields: `Total func() int`, `Noun prop.Text`, `NounPlural prop.Text`, `OnClear func()`, `Floating bool`, and `ReturnFocus *ui.Element`. Configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `SelectionToolbar-01` (embedded and bounded floating contextual bulk-action bar over a selectable table).

## State, Identity & Host Ownership

- Give each action a unique `Action.ID` and retain the selection in the host.
- No retained widget state struct or public `Close()` method exists on `ui/selectionbar`; exit animations settle and unmount via a single native wake-up.
- Host owns the selection set (`count` `*ui.Signal[int]`, `Options.Total`), `Options.OnClear` (clearing selection), `Action.Busy` / `Action.Disabled`, and `Options.ReturnFocus` (receiving focus if focus is inside the bar when cleared).

## Key Contracts & Pitfalls

- `Options.Total` reserves the maximum digit width of the count slot and `Options.Noun` / `Options.NounPlural` reserve the wider pluralization width so bulk action buttons never shift horizontally as `count` changes (negative counts are treated as zero; empty nouns fall back to localized `"item"`/`"items"`).
- Actions with `Action.Disabled`, `Action.Busy`, or nil `Action.OnClick` remain readable without accepting activation or focus.
- `Options.Floating: true` styles the bar with raised overlay elevation without pinning it to the window edge; the host positions it inside a bounded container (such as `Absolute().Bottom(12)`).
- Appearing never steals focus, and `Escape` does nothing (the bar is not a modal popup); scoped `theme.WithReducedMotion`, window `motion.Adopt`, and system reduced motion disable surface travel and digit rolling while keeping opacity fades.

## Related & Next Hop

- Selectable lists and tables: [list.md](list.md)
- Data bulk-action patterns: [patterns-data.md](../patterns-data.md)
