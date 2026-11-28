# Application menu bars

`MenuBar` gathers a finite set of application commands into one horizontal row.
Use it for file tools and editors with several command groups. `DropdownMenu`
remains appropriate for a single action menu; `ContextMenu` attaches those same
commands to a target. This component draws inside the MyGo window and works in
the gallery's native and Web builds. It does not install the operating system's
application menu (`mygo.App.SetMenu` / `Window.SetMenu`).

Example imports for this page:

```go
import (
    "github.com/mira-lake/mila-ui/ui/icons"
    "github.com/mira-lake/mila-ui/ui/menu"
    "github.com/mira-lake/mila-ui/ui/menubar"
)
```

```go
// Retain model.OpenMenuID (string) and model.ShowTime (bool) per window.
c.Key("application-menu")
menubar.MenuBar(c, &model.OpenMenuID, []menubar.MenuBarMenu{
    {ID: "file", Label: "File", Groups: []menu.MenuGroup{{
        ID: "documents", Items: []menu.Entry{
            {ID: "new", Label: "New file", Icon: icons.Plus()},
            {ID: "open", Label: "Open folder", Icon: icons.FolderOpen()},
        },
    }}},
    {ID: "view", Label: "View", Groups: []menu.MenuGroup{{
        ID: "display", Items: []menu.Entry{
            {ID: "timestamps", Label: "Show timestamps",
                Checked: &model.ShowTime, KeepOpen: true},
        },
    }}},
}, menubar.Options{Label: "Application", OnAction: requestAction})
```

The host owns the stable top-level IDs, `openID` and command data. Empty `openID`
means closed; setting a valid enabled ID opens its menu, and removing/disabling
that ID closes it. Labels and icons can change without replacing the original
identity. Keep state independent for each window and key the component before
construction. Returned elements and menu parts are build-scoped, never retained.

`MenuBarMenu.Icon` decorates the top-level label. Its `Groups` use exactly the
same `MenuGroup` / `menu.Entry` model as [action menus](menu.md): optional group
headings, separators, icons, command prefixes, descriptions, faint shortcut
hints, checked values, danger/custom highlights and native nested submenus.
Top-level labels remain visible and name their native menu items. `Disabled`
applies either to a top-level menu or to the complete bar.

## Interaction

- The native horizontal `FocusGroup` makes the closed bar one Tab stop, retaining
  its last focused item. Left/Right, Home/End move among enabled top-level items;
  direction follows the containing UI. Enter, Space, Down or Up opens a menu.
- Opening a different top-level menu replaces the previous popup. With hover
  available, moving onto another enabled top-level item switches an already
  open bar. Only the open trigger is emphasized while a popup shows. Hover alone
  does not open a closed bar. After Escape, the returned trigger shows keyboard
  focus and a stationary pointer does not highlight a sibling. Click works
  without hover.
- At the root popup, the backward arrow switches to the previous enabled menu.
  The forward arrow opens a highlighted submenu first; otherwise it switches
  to the next enabled top-level menu. In a submenu these arrows stay native:
  forward enters a child, backward returns to its parent. A menu opened by a
  cross-menu switch has no item highlighted until an item-navigation key or
  pointer movement selects one, matching native programmatic opening.
- Up/Down, Home/End, typeahead, activation, checked items and disabled-item
  skipping remain native. Escape closes one submenu level, then the root and
  returns focus to its surviving trigger. Outside click closes without invoking
  a command. In pinned MyGo v0.10.0, Tab closes a popup and returns to the trigger;
  the next Tab leaves the bar. Shift+Tab can return to the remembered trigger.

Top-level menus can display an `IconBadge` and a trailing `Badge`; distinct accessible summaries describe the trigger. With zero `Width`, simple leaf menus fit their content within 120–280 DIP and complex menus start at 280 DIP. Width and the default 360 DIP height cap respect available window space. Native popups flip/shift near edges.
The bar remains one horizontally scrollable row in a narrow container, and
focused/open triggers are revealed. Keep top-level labels concise. The height
cap limits visible rows, not the number of constructed commands: use bounded
command trees, not unbounded histories or data catalogs.

`OnAction` receives the original leaf ID, including nested actions. Opening,
hovering and navigation invoke no action. Checked items update caller-owned
bools on explicit activation. The host registers the real shortcut in its own
focus scope; the hint and native shortcut metadata do not register a command.
Availability, confirmation, execution, persistence and actual receipts remain
host responsibilities. The gallery only reports requested actions.

## Discovery and verification

Four independent forms (`menubar-basic`, `menubar-submenu`, `menubar-icons`,
`menubar-checks`) share one public implementation and configuration-matched
cached usage. Each has independent preview/settings state. Native Tester
regressions exercise roving focus, pointer/keyboard switching, two submenu
levels, checks, disabled roots, removal, narrow RTL layout, focus return and
idle settling. Software rendering and builds are separate from browser/device
and assistive-technology validation.

[Implementation](../../ui/menubar)
