---
packages: ["ui/menubar"]
---

# Menu Bar (`ui/menubar`)

Horizontal in-window application menu bar grouping top-level dropdown menus with roving keyboard focus, hover switching when open, and badge summaries.

## Use / Do Not Use

- Use `menubar.MenuBar` for multi-group desktop/web workbench command bars rendered inside the MyGo window.
- Use `ui/menu` ([menu.md](menu.md)) for single dropdown triggers, row action menus, or right-click context menus.
- Do not use `ui/menubar` to install native OS window menus; it renders in-window rather than calling OS menu APIs.
- Do not populate top-level menus with unbounded histories or data catalogs; keep command trees finite.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/menubar` (with `github.com/mira-lake/mila-ui/ui/menu` for `menu.MenuGroup` and `menu.Entry`, and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text`).
- Primary call: `menubar.MenuBar(openID, menus, o)` (`func MenuBar[V ui.ListValue[MenuBarMenu]](openID *ui.Signal[string], menus V, o Options) ui.Element`) with `menubar.MenuBarMenu` (`ID`, `Label`, `Icon`, `IconBadge`, `Badge`, `Disabled`, `Groups`) and `menubar.Options`.
- Reactive inputs: `menus` accepts any `ui.ListValue[MenuBarMenu]` (slice, getter function, signal, or memo). `menubar.Options.Label` is a `prop.Text` (`prop.Str` or `func() string`); `Width`, `MaxHeight`, and `OnAction` are mount-time static options (wrap in `ui.DynamicOn` if they or the `openID` signal identity change dynamically).
- Forms: `MenuBar-01..MenuBar-04` (`menubar-basic`, `menubar-submenu`, `menubar-icons`, `menubar-checks`: basic menus, nested submenus, leading icons and badges, inline checked items).

## State, Identity & Host Ownership

- Give every `MenuBarMenu` a unique, stable `ID` (and unique `menu.Entry.ID`s within menus). Retain one `*ui.Signal[string]` `openID` per window (`""` means closed; setting a valid enabled `MenuBarMenu.ID` opens that menu, and removing or disabling it closes it). Passing `nil` for `openID` renders nothing safely; wrap in `ui.DynamicOn` to swap the bound signal.
- The bar clears the bound `openID` signal on unmount. Set the signal to `""` to close an active menu programmatically.
- Host owns top-level menu IDs, checked `ui.Reader[bool]` state (`menu.Entry.Checked`), command availability (`Disabled`), and `Options.OnAction(id)` execution.

## Key Contracts & Pitfalls

- The bar forms one `Tab` stop via native `FocusGroup(ui.Horizontal)`: `Left`/`Right`/`Home`/`End` rove across enabled top-level items, and `Enter`/`Space`/`Down`/`Up` opens a menu.
- Hovering a sibling top-level item switches menus only while the bar is already open; hovering a closed bar never opens it, and after `Escape` a stationary pointer does not steal highlight.
- At the root popup, backward arrow switches to the previous enabled top-level menu, and forward arrow enters a highlighted submenu or advances to the next enabled top-level menu.
- A writable `*ui.Signal[bool]` in `menu.Entry.Checked` toggles before calling `OnAction`; for a read-only `ui.Reader[bool]`, update its backing source inside `OnAction`.
- Displayed `menu.MenuShortcut` hints do not register global shortcuts; bind real commands on the host element with `OnShortcut`. Chain native `.Disabled(...)` on the returned `ui.Element` (or an ancestor) to disable the entire bar and dismiss any open popup.

## Related & Next Hop

- Menu entries, checkboxes, and submenus: [menu.md](menu.md)
- Overlay layering and focus return: [patterns-overlays.md](../patterns-overlays.md)
