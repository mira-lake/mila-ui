---
packages: ["ui/filter"]
---

# Filter (`ui/filter`)

Controlled flat AND facet-filter toolbar (`Editor`) with finite-choice add/replace menus, removable condition chips, and host validation (`Validate`).

## Use / Do Not Use

- Use `filter.Editor` for flat AND predicate toolbars over finite `filter.Choice` facets with click-through (`filter.ClickMenu`) or adjacent cascading (`filter.CascadingMenu`) menus.
- Use `filter.Validate(fields, conditions)` to reject incomplete or unavailable predicates atomically before applying queries.
- Do not use for free-form full-text workspace search; use `ui/commandpalette` ([command-palette.md](command-palette.md)) or `ui/searchresults`.
- Do not use for arbitrary nested boolean OR/NOT expression trees; `ui/filter` models flat AND conditions only.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/filter` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` overrides in `filter.Labels`).
- Primary calls: `filter.Editor(st, conditions, fields, o)` (`func Editor[C ui.ListValue[Condition], F ui.ListValue[Field]](st *State, conditions C, fields F, o Options) ui.Element`) and `filter.Validate(fields, conditions)`. `conditions` and `fields` accept slices, getter functions, signals, memos, or asynchronous lists (`ui.ListValue`); `Options.Stacked` and `Options.MenuStyle` are mount-time static options (wrap in `ui.DynamicOn` to switch dynamically), while each `filter.Labels` field is a `prop.Text` (`prop.Str` or `func() string`).
- Configuration & predicate types: `filter.State` (`Dismiss()`, `Open()`), `filter.Options`, `filter.Condition`, `filter.Field`, `filter.Option`, `filter.Operator`, `filter.Labels`, `filter.Problem`, `filter.Kind` (`filter.Text`, `filter.Choice`, `filter.Multiple`, `filter.Date`), and `filter.MenuStyle` (`filter.ClickMenu`, `filter.CascadingMenu`).
- Forms: `Filter-01..03` (condition filter toolbar, stacked sidebar condition filter, cascading condition filter).

## State, Identity & Host Ownership

- Retain one `*filter.State` per mounted toolbar instance and never share a `State` concurrently across views; passing a `nil` `st` panics on entry. Use a stable `.Key(...)` on the returned element when switching or listing distinct toolbars, or wrap in `ui.DynamicOn` to swap `*filter.State` instances.
- No public `Close()` method exists on `ui/filter`; call `State.Dismiss()` whenever the host switches datasets or explicitly replaces `conditions` to dismiss any open add/replace menu.
- The host owns `conditions` (`[]filter.Condition` or reactive `ui.ListValue[Condition]`), `fields`, and persistence; `Options.OnChange` (nil disables mutations) delivers a detached replacement slice on add/replace, remove, or clear.

## Key Contracts & Pitfalls

- `Options.OnChange` must be adopted synchronously into `conditions` by the host; opening, menu navigation, dismissal (`Escape` / outside click), and external updates never emit `OnChange`.
- Call `State.Dismiss()` whenever switching datasets or explicitly resetting `conditions` (even to equal values); external value changes also dismiss any open menu, and reactive reads of `State.Open()` follow the retained state across remounts.
- Use distinct `Option.Hint` values to distinguish identical labels. Both menu styles expose hints as accessible descriptions and omit hints that repeat the label. Hover moves the click menu highlight. Enter and Space confirm once per press. Enter ignores offscreen replacements after a refresh. Disabling an active cascading field closes its submenu. In Add filter, only a single matching primary-operator condition with one value and no text checks a choice.
- Select a Choice chip or press Enter, Space or Down to open its options directly in either menu style. Choosing a new value keeps the condition's ID, position and non-unary operator, even among same-field conditions. Reselecting the current value in a chip menu only dismisses. Reselecting it through Add filter still calls `OnChange`. Selection and Escape restore chip focus. The separate × removes the condition. `State.Open()` covers either entry point.
- Add filter lets users add/replace `filter.Choice` facets using each field's `DefaultOperator` (or first operator); legacy `filter.Text`, `filter.Date`, and `filter.Multiple` conditions stay visible and removable without conversion.
- Invalid conditions retain their host data and display an attention indicator; their chip tooltip and remove-button accessible description combine the `Labels.Invalid` prefix (defaulting to the localized needs-attention text) with the localized validation issue and a summary. Unavailable choices omit raw value IDs and retain any known labels from the current dataset.
- `filter.CascadingMenu` automatically falls back to `filter.ClickMenu` in windows narrower than 800 DIP, `Options.Stacked` forces the compact stacked layout, chain native `.Disabled(...)` on the returned `ui.Element` to disable the toolbar, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.

## Related & Next Hop

- Forms and picker composition: [patterns-forms.md](../patterns-forms.md)
- Overlay menus and popovers: [patterns-overlays.md](../patterns-overlays.md)
