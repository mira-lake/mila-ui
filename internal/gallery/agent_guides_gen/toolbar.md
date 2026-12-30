---
packages: ["ui/toolbar"]
---

# Toolbar (`ui/toolbar`)

Single-row adaptive command bar (`toolbar.Toolbar`) with one keyboard Tab stop, roving arrow focus, persistent toggles, immediate switches, dropdown submenus, and deterministic trailing-end overflow into a `More` menu.

## Use / Do Not Use

- Use `toolbar.Toolbar` for compact header strips, editor action bars, and session control bars where items must stay on one row and overflow cleanly into a trailing menu.
- Use `button.ActionGroup` when short button sets should wrap across lines with separate Tab stops, or `ui/menubar` for top-level application menus (`File`, `Edit`, `View`).
- Do not use `toolbar.Toolbar` for switchable view/document tab strips (`ui/tabs`).
- For a leaf with a writable `Item.Checked` signal, the toolbar toggles it once before `Item.OnClick` and `Options.OnAction`. Let callbacks observe the new value.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/toolbar` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text`).
- Primary call & constructor: `toolbar.Toolbar(state, groups, o)` (`func Toolbar[V ui.ListValue[Group]](state *State, groups V, o Options) ui.Element`) and `toolbar.NewState() *State`.
- State & styling enums: `toolbar.State` (`IsMoreOpen`, `SetMoreOpen`, `State.Dismiss`), `toolbar.Group`, `toolbar.Item`, `toolbar.Options`, `toolbar.AlignStart`, `toolbar.AlignEnd`, `toolbar.VariantQuiet`, `toolbar.VariantSubtle`, `toolbar.VariantPrimary`, `toolbar.VariantDanger`, `toolbar.VariantFilter`, `toolbar.OverflowSummaryDot`, `toolbar.OverflowSummaryNone`.
- Reactive inputs: `groups` accepts `[]toolbar.Group`, `func() []toolbar.Group`, `*ui.Signal[[]toolbar.Group]`, `*ui.Memo[[]toolbar.Group]`, or `*ui.Async[[]toolbar.Group]` (for an interface `ui.Reader[[]toolbar.Group]`, pass its Get method as the getter). `Options.Label` and `Options.MoreLabel` are `prop.Text` (`prop.Str` or `func() string`), `Options.MoreBadge` is a `func() *badge.Item` getter, and display config (`FontSize`, `MoreIcon`, `OverflowSummary`, `Size`, `Align`, `Chrome`, `Width`, `MenuWidth`, `MenuMaxHeight`, `OnAction`) is mount-time static (wrap in `ui.DynamicOn` to reconfigure dynamically).
- Forms: `Toolbar-01..04` (adaptive grouped actions, compact session toggle/switch strip, badged inline/overflow rows, `Pinned` primary actions with cascading submenus).

## State, Identity & Host Ownership

- Give every `Item` and `Group` a stable, unique `ID` across dynamic edits (anonymous inline items fall back to source slot and label); while `More` is open, commands follow `Item.ID` across insertion, removal, locale changes, and badge updates. Anonymous leaves also dispatch `Options.OnAction("")` after `Item.OnClick`. Holding Enter on a stable leaf can repeat the action.
- Retain one `*toolbar.State` per toolbar and window (or pass `nil` for element-local fallback state when external `State.IsMoreOpen` / `State.SetMoreOpen` control or programmatic dismissal is unnecessary; wrap in `ui.DynamicOn` to swap state owners).
- On leaf items, pass a writable `*ui.Signal[bool]` as `Item.Checked` for a toggle or a read-only `ui.Reader[bool]` for a disabled display. `Switch: true` shows a switch. Inline and overflow controls share the signal. Losing focus or replacing `Checked` during a press cancels that activation.
- No public `Close()` method exists on `ui/toolbar`. Call `State.Dismiss()` (nil-safe and idempotent; also bound automatically on unmount) to close open overflow and inline dropdown menus while keeping the state reusable.
- The host owns command execution (`Item.OnClick`, `Options.OnAction`), persistent preferences, and badge counts.

## Key Contracts & Pitfalls

- Setting `Item.Pinned: true` keeps primary items inline while earlier unpinned items fold from the trailing edge into `More` (pinned labeled items hide labels to icon-only before overflowing if space runs out).
- Nonempty `Item.Children` take precedence over `Checked`, opening a dropdown inline or a submenu in `More`. Set `Disabled` or `Busy` on the parent to block its children. `Item.KeepOpen` or `Item.Switch` keeps `More` open after leaf activation.
- `OverflowSummaryDot` (default) places a single highest-severity semantic dot on `More` when hidden enabled items carry visible badges without summing counts; use `OverflowSummaryNone` or `Options.MoreBadge` to customize.
- Pressing `Escape` closes a cascading submenu first, then closes `More` and returns focus to the trigger; if narrowing moves a focused inline item into `More`, or removes/disables it, focus recovers automatically to `More` or the nearest surviving enabled item.
- Chain native `.Disabled(...)` on the returned `ui.Element` (or an ancestor) to dismiss open popups and block activation; configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.

## Layout & Sizing

- `Options.Width <= 0` uses `s.Width(s.Fill)` and adapts reactively to the toolbar's pre-transform layout box width. In a horizontal `ui.Row` with siblings, wrap the toolbar in a `s.Grow(1)` + `s.MinWidth(0)` slot or pass a positive `Options.Width` budget in DIP.
- `Options.Chrome` adds a padded bordered frame (dropping padding and border when a positive budget cannot fit the frame). With a positive `Width`, `Options.Chrome: true` combined with `toolbar.AlignStart` applies `s.MaxWidth(Width)` to wrap to contents within the budget; other positive-`Width` combinations (including `Chrome: false` or `toolbar.AlignEnd`) apply a fixed `s.Width(Width)`.

## Related & Next Hop

- Inline multi-select toggle strips: [toggle-group.md](toggle-group.md)
- Overlays and popup menus: [patterns-overlays.md](../patterns-overlays.md)
