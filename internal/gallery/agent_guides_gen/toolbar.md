---
packages: ["ui/toolbar"]
---

# Toolbar (`ui/toolbar`)

Single-row adaptive command bar (`toolbar.Toolbar`) with one keyboard Tab stop, roving arrow focus, persistent toggles, immediate switches, dropdown submenus, and deterministic trailing-end overflow into a `More` menu.

## Use / Do Not Use

- Use `toolbar.Toolbar` for compact header strips, editor action bars, and session control bars where items must stay on one row and overflow cleanly into a trailing menu.
- Use `button.ActionGroup` when short button sets should wrap across lines with separate Tab stops, or `ui/menubar` for top-level application menus (`File`, `Edit`, `View`).
- Do not use `toolbar.Toolbar` for switchable view/document tab strips (`ui/tabs`).
- Do not duplicate state mutations inside `Item.OnClick` / `Options.OnAction` when `Item.Checked` is a writable `*ui.Signal[bool]`; the toolbar toggles it once before firing callbacks.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/toolbar`.
- Primary call & constructor: `toolbar.Toolbar(state, groups, o)` (`func Toolbar[V ui.ListValue[Group]](state *State, groups V, o Options) ui.Element`) and `toolbar.NewState() *State`.
- State & styling enums: `toolbar.State` (`MoreOpen *ui.Signal[bool]`, `IsMoreOpen`, `SetMoreOpen`, `Close`), `toolbar.Group`, `toolbar.Item`, `toolbar.Options`, `toolbar.AlignStart`, `toolbar.AlignEnd`, `toolbar.VariantQuiet`, `toolbar.VariantSubtle`, `toolbar.VariantPrimary`, `toolbar.VariantDanger`, `toolbar.VariantFilter`, `toolbar.OverflowSummaryDot`, `toolbar.OverflowSummaryNone`.
- Reactive inputs: `groups` accepts `[]toolbar.Group`, `func() []toolbar.Group`, `*ui.Signal[[]toolbar.Group]`, `*ui.Memo[[]toolbar.Group]`, or `*ui.Async[[]toolbar.Group]`. `Options` pairs static fields with reactive `*Func` overrides (`StateFunc`, `FontSizeFunc`, `LabelFunc`, `MoreLabelFunc`, `MoreIconFunc`, `MoreBadgeFunc`, `OverflowSummaryFunc`, `SizeFunc`, `AlignFunc`, `ChromeFunc`, `DisabledFunc`, `ReduceMotionFunc`, `WidthFunc`, `MenuWidthFunc`, `MenuMaxHeightFunc`, `OnActionFunc`).
- Forms: `Toolbar-01..04` (`toolbar-basic`, `toolbar-session-strip`, `toolbar-badges`, `toolbar-pinned`: adaptive grouped actions, compact session toggle/switch strip, badged inline/overflow rows, `Pinned` primary actions with cascading submenus).

## State, Identity & Host Ownership

- Give every `Item` and `Group` a stable, unique `ID` across dynamic edits (anonymous inline items fall back to source slot and label); while `More` is open, commands follow `Item.ID` across insertion, removal, locale changes, and badge updates. Set `Item.ID` to receive `Options.OnAction`; anonymous commands can use `Item.OnClick`.
- Retain one `*toolbar.State` per toolbar and window (or pass `nil` for element-local fallback state when external `MoreOpen` inspection or programmatic dismissal is unnecessary; use `Options.StateFunc` to swap state dynamically).
- Pass `Item.Checked` as a writable `*ui.Signal[bool]` to allow user edits (`Switch: true` renders an immediate pill switch inline or inside `More`), or a read-only `ui.Reader[bool]` for a live-synced disabled control. Both inline and overflow actions bind to the exact same signal.
- Call `State.Close()` (nil-safe; also bound automatically on unmount or `StateFunc` swap) to dismiss open overflow and inline dropdown menus.
- The host owns command execution (`Item.OnClick`, `Options.OnAction` / `OnActionFunc`), persistent preferences, and badge counts.

## Key Contracts & Pitfalls

- Setting `Item.Pinned: true` keeps primary items inline while earlier unpinned items fold from the trailing edge into `More` (pinned labeled items hide labels to icon-only before overflowing if space runs out).
- `Item.Children` (`[]menu.MenuGroup`) opens dropdown menus inline and automatically converts into cascading submenus inside `More`; `Item.KeepOpen: true` and `Item.Switch: true` keep `More` open after activation.
- `OverflowSummaryDot` (default) places a single highest-severity semantic dot on `More` when hidden enabled items carry visible badges without summing counts; use `OverflowSummaryNone` or `Options.MoreBadge` / `MoreBadgeFunc` to customize.
- Pressing `Escape` closes a cascading submenu first, then closes `More` and returns focus to the trigger; if narrowing moves a focused inline item into `More`, or removes/disables it, focus recovers automatically to `More` or the nearest surviving enabled item.
- `Options.Disabled` / `DisabledFunc` (and disabled ancestors or hidden windows) dismisses open popups and blocks activation.

## Layout & Sizing

- `Options.Width <= 0` uses `s.Width(s.Fill)` and adapts reactively to the toolbar's pre-transform layout box width. In a horizontal `ui.Row` with siblings, wrap the toolbar in a `s.Grow(1)` + `s.MinWidth(0)` slot or pass a positive `Options.Width` (or `WidthFunc`) budget in DIP.
- `Options.Chrome` adds a padded bordered frame (dropping padding and border when a positive budget cannot fit the frame). With a positive `Width`, `toolbar.AlignStart` applies `s.MaxWidth(Width)` to wrap to contents within the budget, and `toolbar.AlignEnd` applies `s.Width(Width)`.

## Related & Next Hop

- Inline multi-select toggle strips: [toggle-group.md](toggle-group.md)
- Overlays and popup menus: [patterns-overlays.md](../patterns-overlays.md)
