---
packages: ["ui/toolbar"]
---

# Toolbar (`ui/toolbar`)

Single-row adaptive command bar (`toolbar.Toolbar`) with one keyboard Tab stop, roving arrow focus, persistent toggles, immediate switches, dropdown submenus, and deterministic trailing-end overflow into a `More` menu.

## Use / Do Not Use

- Use `toolbar.Toolbar` for compact header strips, editor action bars, and session control bars where items must stay on one row and overflow cleanly into a trailing menu.
- Use `button.ActionGroup` when short button sets should wrap across lines with separate Tab stops, or `ui/menubar` for top-level application menus (`File`, `Edit`, `View`).
- Do not use `toolbar.Toolbar` for switchable view/document tab strips (`ui/tabs`).
- Do not duplicate state mutations inside `Item.OnClick` / `Options.OnAction` for `Checked != nil` items; native controls toggle `*Checked` once before firing callbacks.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/toolbar`.
- Primary call & types: `toolbar.Toolbar(c, state, groups, o)` with `*toolbar.State`, `[]toolbar.Group`, `toolbar.Item`, and `toolbar.Options`.
- State & styling enums: `State.Close()`, `toolbar.AlignStart`, `toolbar.AlignEnd`, `toolbar.VariantQuiet`, `toolbar.VariantSubtle`, `toolbar.VariantPrimary`, `toolbar.VariantDanger`, `toolbar.VariantFilter`, `toolbar.OverflowSummaryDot`, `toolbar.OverflowSummaryNone`.
- Forms: `Toolbar-01..04` (adaptive grouped actions, compact session toggle/switch strip, badged inline/overflow rows, `Pinned` primary actions with cascading submenus).

## State, Identity & Host Ownership

- Key `toolbar.Toolbar` with `c.Key(...)` and give every `toolbar.Item` and `toolbar.Group` a nonempty unique `ID` so overflow actions and dynamic edits dispatch by ID rather than slice index.
- Retain one `*toolbar.State` (`MoreOpen`) per toolbar and window (passing `nil` is allowed when external `MoreOpen` inspection or programmatic dismissal is unnecessary); caller owns all `Item.Checked` (`*bool`) pointers.
- Call `State.Close()` to dismiss an open overflow menu or active inline submenu programmatically.
- The host owns command execution (`Item.OnClick`, `Options.OnAction`), persistent preferences, and badge counts.

## Key Contracts & Pitfalls

- Setting `Item.Pinned: true` keeps primary items inline while unpinned items fold from the trailing edge into `More` (pinned labeled items hide labels to icon-only before overflowing if space runs out).
- `Item.Checked != nil` renders a toggle button (`Switch: true` renders an immediate pill switch inside `More`), binding to the exact same `*bool` inline and in overflow; `Item.Children` (`[]menu.MenuGroup`) opens inline dropdowns or cascading submenus in `More`.
- `OverflowSummaryDot` (default) places a single highest-severity semantic dot on `More` when hidden enabled items carry visible badges without summing counts; use `OverflowSummaryNone` or `Options.MoreBadge` to customize.
- Pressing `Escape` closes a cascading submenu first, then closes `More` and returns focus to the trigger; if narrowing moves a focused inline item into `More`, focus recovers automatically to `More` or the nearest surviving enabled item.

## SDK Differences

- With `Options.Width <= 0`, enhanced SDK builds observe committed toolbar width after parent-only layout changes; official MyGo v0.10.0 builds require passing a positive `Options.Width` DIP budget when a parent panel resizes independently of the window.

## Related & Next Hop

- Inline multi-select toggle strips: [toggle-group.md](toggle-group.md)
- Overlays and popup menus: [patterns-overlays.md](../patterns-overlays.md)
