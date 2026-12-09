---
packages: ["ui/menu"]
extended: true
---

# Menu & Action Menu (`ui/menu`)

Grouped dropdown menus, right-click context menus, object-scoped action menus with hold-to-confirm or two-step confirmation, inline switches/checkboxes, submenu live search, and native menu styling helpers.

## Use / Do Not Use

- Use `menu.DropdownMenu` for finite grouped command triggers with optional submenus, inline toggles (`MenuControlSwitch`, `MenuControlCheckbox`, `MenuControlVisibility`), and footer actions.
- Use `menu.ActionMenu` when actions belong to a specific object (`ObjectID`) and need two-step confirmation (`ActionItem.ConfirmLabel`), hold-to-confirm (`ActionItem.HoldDuration`), or both an inline `...` button and row right-click (`contextTarget`).
- Use `menu.ContextMenu` to attach a grouped menu directly to a current-build `ui.Element` for secondary click, context-menu key, or `Shift+F10`.
- Do not use `ui/menu` for application-wide horizontal command bars (`components/menubar.md`) or searchable option pickers (`components/picker.md`).
- Do not build unbounded histories or large catalogs inside `ui/menu`; menus are finite command lists, not virtualized lists.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/menu`.
- Primary calls: `menu.DropdownMenu(c, &open, groups, o)`, `menu.ActionMenu(c, &state, o, contextTarget)`, `menu.ContextMenu(c, target, &open, groups, ctxOpts)`.
- Low-level native stylers: `menu.BuildPopup`, `menu.BuildPopupNavigation`, `menu.StyleMenuPanel`, `menu.StyleMenuItem`.
- Types & options: `menu.Options`, `menu.ActionMenuOptions`, `menu.ActionMenuState`, `menu.ContextMenuOptions`, `menu.MenuGroup`, `menu.Entry`, `menu.ActionItem`, `menu.MenuShortcut`, `menu.MenuIdentity`, `menu.MenuFooterAction`, `menu.MenuHighlight`, `menu.Placement` (`menu.MenuBelowStart`..`menu.MenuBefore`), `menu.TrailingIconMode` (`menu.TrailingIconWatermark`, `menu.TrailingIconHoverOnly`, `menu.TrailingIconOff`), and inline controls `menu.MenuControlDefault`, `menu.MenuControlSwitch`, `menu.MenuControlCheckbox`, `menu.MenuControlVisibility`.
- Forms: `Menu-01..Menu-12` (basic, grouped/check, hover, placement, custom highlight, capped height, icons/shortcuts, nested submenus, inline switch/checkbox/visibility controls, searchable submenu, group header actions, footer/identity), `ContextMenu-01`, `ActionMenu-01..ActionMenu-02` (row actions, hold-to-confirm), `SessionMenu-01`, `WorktreeMenu-01`.

## State, Identity & Host Ownership

- Key every menu trigger, row, and context menu call with `c.Key(...)`; give every `MenuGroup` and `Entry` / `ActionItem` a unique, stable `ID`.
- Retain `*bool` open pointers (`DropdownMenu`, `ContextMenu`), `*bool` checked pointers (`Entry.Checked`), and one `menu.ActionMenuState` per object/window (`ActionMenuState.ArmedID`, `ActionMenuState.DispatchedID` reset per opening).
- No public `Close()` method exists on `ui/menu`; dismissal and focus return to the trigger run automatically on Escape, outside click, or activation.
- Host owns business execution (`Options.OnAction`, `ActionItem.OnInvoke`, `MenuGroup.OnAction`), availability (`Disabled`, `Outcome`), and real scoped shortcut handlers (`c.OnShortcut`).

## Key Contracts & Pitfalls

- `Entry.Checked` toggles the caller-owned `*bool` before invoking `OnAction(id)` — never toggle it a second time inside `OnAction`; non-default `MenuControl` entries keep the menu open automatically so multiple toggles can be adjusted in one pass.
- `Entry.Selected` renders a read-only radio mark without auto-toggling; `Entry.Children` opens a native submenu without invoking parent `OnAction`.
- `MenuShortcut` only renders the hint and attaches native accessibility metadata; the host must still register the real `c.OnShortcut` handler in the active focus scope.
- In `ActionMenu`, setting a positive `ActionItem.HoldDuration` overrides `ConfirmLabel`; short clicks keep the menu open without firing `OnInvoke`, switching openings clears armed/dispatched guards, and `ActionMenuOptions.Disabled` closes any open menu while disabling both inline and context triggers (`Options.ReduceMotion` and `ActionMenuOptions.ReduceMotion` snap control motion alongside system reduced motion).
- Setting `Entry.SearchPlaceholder` mounts a live case-insensitive filter input at the top of that submenu; `Escape` clears the search query before closing the submenu.
- `TrailingIconMode` controls decorative trailing source/vendor icons across `Options`, `ActionMenuOptions`, and `ContextMenuOptions`: `TrailingIconWatermark` (default) paints a quiet hairline watermark at rest that brightens on hover/focus, `TrailingIconHoverOnly` reveals only on hover/focus, and `TrailingIconOff` omits them; `ContextMenuOptions.Disabled` suppresses the context menu without disabling left-click or keyboard focus on the target element.

## Layout & Sizing

- `Options.Width: 0` auto-sizes simple menus within `120`–`280` DIP (wider when command prefixes or badges require it); `Options.MaxHeight` defaults to `360` DIP and shrinks to available vertical space, while button-opened `ActionMenu` switches to `menu.MenuAfter` when neither vertical side fits.

## Related & Next Hop

- Overlay placement, focus return, and popovers: [patterns-overlays.md](../patterns-overlays.md)
- Horizontal application menu bar: [menubar.md](menubar.md)
