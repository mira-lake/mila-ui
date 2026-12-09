---
packages: ["ui/sidebar"]
---

# Sidebar (`ui/sidebar`)

Grouped navigation lists and expandable tree sidebars with caller-owned nodes, selection, disclosure, optional tree guide rails, and row-local trailing actions.

## Use / Do Not Use

- Use `sidebar.Sidebar` for application navigation rails, collapsible section trees, and multi-level connected sidebars.
- Use `sidebar.StyleNavigationRow`, `sidebar.RowAction`, and `sidebar.StyleRowAction` when styling custom navigation rows or revealable row actions alongside `ui/sidebar`.
- Do not use `sidebar.Sidebar` for flat tab strips or arbitrary hierarchical data tables; use `ui/tabs` or `ui/treetable`.
- Do not run data fetching, filtering, or workspace side effects inside `Header`, `Footer`, or `Trailing` slot closures.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/sidebar`.
- Primary calls: `sidebar.Sidebar(c, nodes, o)` with `sidebar.SidebarNode` and `sidebar.Options`; `sidebar.NavRail(c, items, o)` (`sidebar.NavRailItem`, `sidebar.NavRailOptions` with `LowerItems`/`FooterItems` for a 44-DIP vertical icon navigation rail with optional 36-DIP web header, flexible middle slot, and 36-DIP bottom band); `sidebar.Header(c, o)` (`sidebar.HeaderOptions`) and `sidebar.Footer(c, o)` (`sidebar.FooterOptions`) for 36-DIP skyline-aligned sidebar top/bottom chrome.
- Row helpers: `sidebar.ActionRow(c, label, icon, o)` (`sidebar.ActionRowOptions` with optional `Count`/`ShowCount` for standalone full-width command rows aligned with sidebar/workspace rows), `sidebar.StyleNavigationRow(c, row, depth, selected)`, `sidebar.RowAction(c, row, label, icon)`, `sidebar.StyleRowAction(row, action, active)`.
- Forms: `Sidebar-01..09` (grouped destinations with `Section` and `SelectOnFocus`, icon destinations, nested tree, `Accordion` disclosure, badges/status/disabled/danger rows, bounded middle scroller with `Header`/`Footer`, connected `TreeGuides` collapsible sidebar, `HideDisclosure` arrowless variant, icon-led connected tree).

## State, Identity & Host Ownership

- Key the `sidebar.Sidebar` call and any slot children (such as contextual menus in `Trailing`) with `c.Key(...)`.
- Caller owns `[]sidebar.SidebarNode`, `Options.SelectedID`, `SidebarNode.Open` (`*bool`), `SidebarNode.Expanded`, and optional `Options.Scroll` (`*ui.ScrollState`). Retain nodes across frames rather than resetting `Expanded` every build.
- No public `Close()` method exists on `ui/sidebar`; lifecycle cleanup runs automatically on unmount.
- The host owns route navigation (`OnSelect`), command execution (`SidebarNode.OnActivate`), filtering, and persistence.

## Key Contracts & Pitfalls

- Every `SidebarNode.ID` must be nonempty and unique across the entire tree; `OnSelect` and `OnToggle` report the original node ID.
- Disclosure precedence: `Fixed: true` forces a branch open; non-nil `Open` reads and mutates `*Open`; otherwise `Expanded` persists the fold. Selecting a child never forces a collapsed parent open.
- Set `Selectable: true` on a branch to allow both navigation and disclosure; enable `SeparateBranchDisclosure: true` when activating a selectable branch should always re-emit `OnSelect` while only chevrons/arrow keys toggle disclosure.
- `SidebarNode.OnActivate` turns a leaf into a local command row (e.g. "Show more") that never changes `SelectedID` and never activates on `SelectOnFocus`.
- `SidebarNode.Heading: true` renders only the partition label, skipping child rows, icons, badges, status, activation and trailing slots. It adds a 1-DIP divider if rows precede it and reduces the next top-level section’s top margin from 12 to 2 DIP.
- Set `RevealSelected: true` (and increment `RevealEpoch` when re-revealing the same `SelectedID`) to scroll only the sidebar's own scroller without moving ancestor scroll containers.

## Layout & Sizing

- Set the sidebar height or use `.Grow(1).MinHeight(0)` in a bounded column. `sidebar.Sidebar` builds the visible tree rows each frame.

## Related & Next Hop

- Project and workspace tree composition (`WorkspaceTree`, `WorkspaceSectionBar`, `WorkspacePrefs`) in the same package: [project-navigation.md](project-navigation.md)
- Semantic tokens and selection surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
