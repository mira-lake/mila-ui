---
packages: ["ui/menu"]
extended: true
---

# Menu & Action Menu (`ui/menu`)

Grouped dropdown menus, right-click context menus, object-scoped action menus with hold-to-confirm or two-step confirmation, inline switches/checkboxes, submenu live search, and native menu styling helpers.

## Use / Do Not Use

- Use `menu.DropdownMenu` for finite grouped command triggers with optional submenus, inline toggles (`ControlSwitch`, `ControlCheckbox`, `ControlVisibility`), identity headers, and footer actions.
- Use `menu.ActionMenu` when actions belong to a specific object (`ObjectID`) and need two-step confirmation (`ActionItem.ConfirmLabel`), hold-to-confirm (`ActionItem.HoldDuration`), or both an inline `...` button and row right-click (`contextTarget`; set `ActionMenuOptions.ContextOnly: true` with a valid `contextTarget` to omit the inline button and return a zero `ui.Element`).
- Use `menu.ContextMenu` for a mounted region. It handles secondary clicks and keyboard entry (context-menu key or `Shift+F10`) across descendants, taking precedence over native context menus. Keyboard entry uses the nearest enabled target. Escape restores focus to the invoking control.
- Do not use `ui/menu` for application-wide horizontal command bars ([menubar.md](menubar.md)) or searchable option pickers ([picker.md](picker.md)).
- Do not build unbounded histories or large catalogs inside `ui/menu`; menus are finite command lists, not virtualized lists.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/menu`.
- Primary calls: `menu.DropdownMenu(open, groups, o)` (`func DropdownMenu[V ui.ListValue[MenuGroup]](open *ui.Signal[bool], groups V, o Options) ui.Element`), `menu.ActionMenu(st, o, contextTarget)`, `menu.ContextMenu(target, open, groups, ctxOpts)` (`func ContextMenu[V ui.ListValue[MenuGroup]](target ui.Element, open *ui.Signal[bool], groups V, o ContextMenuOptions)`), `menu.NewActionMenuState() *ActionMenuState`.
- Low-level native stylers: `menu.BuildPopup`, `menu.BuildPopupNavigation`, `menu.StyleMenuPanel`, `menu.StyleMenuItem`.
- Types & options: `menu.Options`, `menu.ActionMenuOptions`, `menu.ActionMenuState` (`Open *ui.Signal[bool]`, `ContextOpen *ui.Signal[bool]`, `IsOpen`, `IsContextOpen`, `ArmedID`, `DispatchedID`, `ActionMenuState.Dismiss`), `menu.ContextMenuOptions`, `menu.MenuGroup` (`ID`, `Label`, `ActionLabel`, `OnAction`, `Items`), `menu.Entry`, `menu.ActionItem`, `menu.MenuShortcut`, `menu.MenuIdentity`, `menu.MenuFooterAction`, `menu.MenuHighlight`, `menu.Placement` (`menu.BelowStart`..`menu.Before`), `menu.TrailingIconMode` (`menu.TrailingIconWatermark`, `menu.TrailingIconHoverOnly`, `menu.TrailingIconOff`), and inline controls `menu.ControlDefault`, `menu.ControlSwitch`, `menu.ControlCheckbox`, `menu.ControlVisibility`.
- Reactive inputs: `groups` accepts any `ui.ListValue[MenuGroup]`. Dynamic option fields use `prop.Text`, `prop.Bool`, and getter functions directly (`Label`, `Title`, `Detail`, `HeaderIcon`, `TriggerIdentity`, `HeaderIdentity`, `Footer` on `Options`; `ObjectID`, `Title`, `Detail`, `TriggerLabel`, `CancelLabel`, `Outcome`, `Actions`, `HeaderIcon`, `Disabled` on `ActionMenuOptions`; `Label`, `Title`, `Detail`, `HeaderIcon`, `Disabled` on `ContextMenuOptions`). Swap open/state/target owners with `ui.DynamicOn`, disable `DropdownMenu` via `.Disabled(...)`, and control reduced motion via `theme.WithReducedMotion`.
- Forms: `Menu-01..Menu-12` (basic, grouped/check, hover, placement, custom highlight, capped height, icons/shortcuts, nested submenus, workspace identity, account switcher, inline descriptive, view/filter control), `ContextMenu-01`, `ActionMenu-01..ActionMenu-03` (row actions, hold-to-confirm, session action menu), `WorktreeActionMenu-01`.

## State, Identity & Host Ownership

- Give every `MenuGroup` a unique `ID` among sibling groups and every `Entry` / `ActionItem` a unique, stable `ID`. An empty action ID disables its branch. Pending confirmation clears when no reachable confirmable action retains the armed ID. Dispatched IDs stay disabled for that opening.
- Retain `*ui.Signal[bool]` open signals (`DropdownMenu`, `ContextMenu`), `ui.Reader[bool]` check/radio bindings (`Entry.Checked`, `Entry.Selected`), and one `*menu.ActionMenuState` per object and window (`ActionMenuState.ArmedID()` and `ActionMenuState.DispatchedID()` subscribe reactively and reset per opening). Passing `nil` for `open` or `nil` `st` renders nothing / returns an empty `ui.Element`.
- No public `Close()` method exists on `ui/menu`. Call `menu.ActionMenuState.Dismiss()` to close both button and context popups and clear confirmation/dispatch guards while keeping the state reusable (also called automatically on unmount, state swap, or `ObjectID` change).
- Replacing or unmounting `contextTarget` clears `ContextOpen` and cancels pending confirmation without calling `OnDismiss`. Open the new target explicitly. The menu skips items outside `ActionItem.Section` 0 through 3.
- Host owns business execution (`Options.OnAction`, `ActionItem.OnInvoke`, `MenuGroup.OnAction`), dismissal hooks (`OnDismiss`), availability (`Disabled`, `Outcome`), and real scoped shortcut handlers (`scope.OnShortcut`).

## Key Contracts & Pitfalls

- `Entry.Checked` accepts a `ui.Reader[bool]`: a writable `*ui.Signal[bool]` toggles itself before invoking `OnAction(id)` (never toggle it a second time inside `OnAction`, and leaves can omit `OnAction`); a read-only `ui.Reader[bool]` leaves state updates to `OnAction`. Non-default `MenuControl` entries require non-nil `Checked` and keep the menu open automatically so multiple controls can be adjusted in one pass.
- `Entry.Selected` accepts a read-only `ui.Reader[bool]` to render a radio mark without auto-toggling (`Checked` takes precedence over `Selected`, `Children` takes precedence over selection); `Entry.Children` opens a native submenu without invoking parent `OnAction`.
- `MenuShortcut` only renders the hint and attaches native accessibility metadata; the host must still register the real `scope.OnShortcut` handler on the owning focus scope element. `menu.BuildPopup` and `menu.BuildPopupNavigation` leave trigger behavior and dismissal to the caller and ignore `Options.Hover` and `Options.OnDismiss`. With `Options.Hover` on `menu.DropdownMenu`, Page Up and Page Down keep the menu open after pointer exit.
- Ordinary leaves publish the closed state before `OnInvoke`, which may reopen the menu. Two-step confirmation keeps it open and respects callback focus. Space activates once on release. Enter repeats and pointer multi-clicks cannot confirm. A positive `ActionItem.HoldDuration` overrides `ConfirmLabel`. Navigation cancels a hold. Short clicks keep the menu open without firing `OnInvoke`, switching openings or `ObjectID` clears armed/dispatched guards, and `ActionMenuOptions.Disabled` closes any open menu while disabling both inline and context triggers (`theme.WithReducedMotion` alongside system reduced motion snaps control motion).
- Setting `Entry.SearchPlaceholder` mounts a sticky live case-insensitive filter input at the top of that submenu (flattening matching nested leaves with parent category badges); letters, digits and paging keys keep focus in the field. Direction changes preserve the query. Removing the placeholder clears the query. Field focus returns to the nearest surviving menu when the field or its branch disappears. Outside IME preedit, `Escape` clears a non-empty query before releasing focus to the submenu panel. `MenuGroup.ActionLabel` + `OnAction` places a keep-open trailing header action beside `Label`. Renaming it cancels a pending press.
- `TrailingIconMode` controls decorative trailing source/vendor icons across `Options`, `ActionMenuOptions`, and `ContextMenuOptions`: `TrailingIconWatermark` (default) paints a quiet hairline watermark at rest that brightens on hover/focus, `TrailingIconHoverOnly` reveals only on hover/focus, and `TrailingIconOff` omits them; `ContextMenuOptions.Disabled` suppresses the context menu without disabling left-click or keyboard focus on the target element. `OnDismiss` runs on user dismissal (`Escape`, outside press, or hover leave-grace), not on programmatic `Dismiss()`, `Set(false)`, unavailability retirement, or item activation.

## Layout & Sizing

- Promoted search results with commands share a prefix column, even when the longest label and prefix appear on separate rows.
- `Options.Width: 0` auto-sizes simple menus within `120`–`280` DIP (wider when command prefixes, descriptions, or badges require it); `Options.MaxHeight` defaults to `360` DIP and shrinks to available vertical space, while button-opened `ActionMenu` switches to `menu.After` when neither vertical side fits.

## Related & Next Hop

- Overlay placement, focus return, and popovers: [patterns-overlays.md](../patterns-overlays.md)
- Horizontal application menu bar: [menubar.md](menubar.md)
