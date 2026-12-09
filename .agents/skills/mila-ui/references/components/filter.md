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

- Import `github.com/mira-lake/mila-ui/ui/filter`.
- Primary calls: `filter.Editor(c, s, conditions, fields, o)` and `filter.Validate(fields, conditions)`.
- Configuration & predicate types: `filter.State`, `filter.Options`, `filter.Condition`, `filter.Field`, `filter.Option`, `filter.Operator`, `filter.Labels`, `filter.Problem`, `filter.Kind` (`filter.Text`, `filter.Choice`, `filter.Multiple`, `filter.Date`), and `filter.MenuStyle` (`filter.ClickMenu`, `filter.CascadingMenu`).
- Forms: `Filter-01..03` (condition filter toolbar, stacked sidebar condition filter, cascading condition filter).

## State, Identity & Host Ownership

- Key `filter.Editor` with `c.Key(...)` and retain one `*filter.State` per mounted toolbar instance; never share a `State` concurrently across views.
- No public `Close()` method exists on `ui/filter`.
- The host owns `conditions` (`[]filter.Condition`), `fields`, `Options.Scope`, `Options.Revision`, and persistence; `Options.OnChange` delivers a detached replacement slice on add/replace, remove, or clear.

## Key Contracts & Pitfalls

- `Options.OnChange` must be adopted synchronously into `conditions` by the host; opening, menu navigation, dismissal (`Escape` / outside click), and external updates never emit `OnChange`.
- Bump `Options.Revision` whenever the host replaces `conditions` explicitly—even for equal values—and change `Options.Scope` across datasets; external scope, revision, or value changes dismiss any open menu.
- `filter.Editor` lets users add/replace `filter.Choice` facets using each field's `DefaultOperator` (or first operator); legacy `filter.Text`, `filter.Date`, and `filter.Multiple` conditions stay visible and removable without conversion.
- `filter.CascadingMenu` automatically falls back to `filter.ClickMenu` in windows narrower than 800 DIP, `Options.Stacked` forces the compact stacked layout, and `Options.ReduceMotion` snaps anchored chip/menu transitions alongside system reduced motion.

## Related & Next Hop

- Forms and picker composition: [patterns-forms.md](../patterns-forms.md)
- Overlay menus and popovers: [patterns-overlays.md](../patterns-overlays.md)
