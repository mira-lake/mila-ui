---
packages: ["ui/menubar"]
---

# Menu Bar (`ui/menubar`)

Horizontal in-window application menu bar grouping top-level dropdown menus with roving keyboard focus, hover switching when open, and badge summaries.

## Use / Do Not Use

- Use `menubar.MenuBar` for multi-group desktop/web workbench command bars rendered inside the MyGo window.
- Use `ui/menu` (`components/menu.md`) for single dropdown triggers, row action menus, or right-click context menus.
- Do not use `ui/menubar` to install native OS window menus; it renders in-window rather than calling OS menu APIs.
- Do not populate top-level menus with unbounded histories or data catalogs; keep command trees finite.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/menubar` (with `github.com/mira-lake/mila-ui/ui/menu` for `menu.MenuGroup` and `menu.Entry`).
- Primary call: `menubar.MenuBar(c, &openID, menus, o)` with `menubar.MenuBarMenu` and `menubar.Options`.
- `menubar.Options` fields: `Label`, `Disabled`, `Width`, `MaxHeight`, `OnAction`.
- Forms: `MenuBar-01..MenuBar-04` (basic menus, nested submenus, leading icons and badges, inline checked items).

## State, Identity & Host Ownership

- Key `menubar.MenuBar` with `c.Key(...)` and retain one `*string` `openID` per window (empty string means closed; setting a valid enabled `MenuBarMenu.ID` opens that menu, and removing or disabling it closes it).
- No public `Close()` method exists on `ui/menubar`; popup dismissal and focus restoration run automatically.
- Host owns top-level menu IDs, checked `*bool` state (`menu.Entry.Checked`), command availability (`Disabled`), and `Options.OnAction(id)` execution.

## Key Contracts & Pitfalls

- The bar forms one `Tab` stop via native `FocusGroup`: `Left`/`Right`/`Home`/`End` rove across enabled top-level items, and `Enter`/`Space`/`Down`/`Up` opens a menu.
- Hovering a sibling top-level item switches menus only while the bar is already open; hovering a closed bar never opens it, and after `Escape` a stationary pointer does not steal highlight.
- At the root popup, backward arrow switches to the previous top-level menu, and forward arrow enters a highlighted submenu or advances to the next top-level menu.
- Displayed `menu.MenuShortcut` hints do not register global shortcuts; bind real commands in the host focus scope.

## Related & Next Hop

- Menu entries, checkboxes, and submenus: [menu.md](menu.md)
- Overlay layering and focus return: [patterns-overlays.md](../patterns-overlays.md)
