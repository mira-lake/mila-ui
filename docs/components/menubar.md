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
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

```go
func applicationMenu(openID *ui.Signal[string], showTime *ui.Signal[bool], requestAction func(string)) {
	menubar.MenuBar(openID, []menubar.MenuBarMenu{
		{ID: "file", Label: "File", Groups: []menu.MenuGroup{{
			ID: "documents", Items: []menu.Entry{
				{ID: "new", Label: "New file", Icon: icons.Plus()},
				{ID: "open", Label: "Open folder", Icon: icons.FolderOpen()},
			},
		}}},
		{ID: "view", Label: "View", Groups: []menu.MenuGroup{{
			ID: "display", Items: []menu.Entry{
				{ID: "timestamps", Label: "Show timestamps",
					Checked: showTime, KeepOpen: true},
			},
		}}},
	}, menubar.Options{Label: prop.Str("Application"), OnAction: requestAction})
}
```

The host owns the stable top-level IDs, `openID` and command data. Empty `openID`
means closed; setting a valid enabled ID opens its menu, and removing/disabling
that ID closes it. Labels and icons can change without replacing the original
identity. Create `openID` with `ui.NewSignal("")` and `showTime`
with `ui.NewSignal(false)` per window. Supply a signal of menus or a function
that reads signals and returns `[]menubar.MenuBarMenu` for changing commands.
The returned bar element stays valid while mounted.

`MenuBarMenu.Icon` decorates the top-level label. Its `Groups` use exactly the
same `MenuGroup` / `menu.Entry` model as [action menus](menu.md): optional group
headings, separators, icons, command prefixes, descriptions, faint shortcut
hints, checked values, danger/custom highlights and native nested submenus.
Top-level labels remain visible and name their native menu items. `Disabled`
on a menu item disables that top-level menu; chain `.Disabled(...)` on the
returned element to disable the complete bar.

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
  a command. Tab closes a popup and returns to the trigger.
  The next Tab leaves the bar. Shift+Tab can return to the remembered trigger.

Top-level menus can display an `IconBadge` and a trailing `Badge`; distinct accessible summaries describe the trigger. With zero `Width`, simple leaf menus fit their content within 120–280 DIP and complex menus start at 280 DIP. Width and the default 360 DIP height cap respect available window space. Native popups flip/shift near edges.
The bar remains one horizontally scrollable row in a narrow container, and
focused/open triggers are revealed. Keep top-level labels concise. The height
cap limits visible rows, not the number of constructed commands: use bounded
command trees, not unbounded histories or data catalogs.

`OnAction` receives the original leaf ID, including nested actions. Opening,
hovering and navigation invoke no action. A writable `Checked` signal updates
before `OnAction`. For a read-only binding, update its source in the callback.
Register the shortcut on the host element with `OnShortcut`. The hint and
native shortcut metadata alone do not register a command.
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
