---
packages: ["ui/sidebar"]
---

# Sidebar (`ui/sidebar`)

Grouped navigation lists and expandable tree sidebars with caller-owned nodes, selection, disclosure, optional tree guide rails, desktop rail/chrome helpers, and row-local trailing actions.

## Use / Do Not Use

- Use `sidebar.Sidebar` for fixed navigation trees and `sidebar.SidebarFunc` for reactive trees whose `SelectedID` or `nodes` change while mounted.
- Use `sidebar.StyleNavigationRow`, `sidebar.RowAction`, and `sidebar.StyleRowAction` when styling custom navigation rows or revealable row actions alongside `ui/sidebar`.
- Do not use `sidebar.Sidebar` for flat tab strips or arbitrary hierarchical data tables; use `ui/tabs` or `ui/treetable`.
- Do not run data fetching, filtering, or workspace side effects inside `Header`, `Footer`, or `Trailing` slot closures.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/sidebar`.
- Primary calls: `sidebar.Sidebar(nodes, o)` (`[]sidebar.SidebarNode`, `sidebar.Options`), `sidebar.SidebarFunc(source)` (`func() ([]sidebar.SidebarNode, sidebar.Options)`), `sidebar.NavRail(items, o)` (`[]sidebar.NavRailItem`, `sidebar.NavRailOptions` with `ActiveIDFunc`, `DisabledFunc`, `LowerItems`/`Lower`, and `FooterItems`/`Footer` for a 44-DIP vertical icon navigation rail with optional 36-DIP web `TopHeader`, flexible `Middle` slot, and 36-DIP bottom band); `sidebar.Header(o)` (`sidebar.HeaderOptions`) and `sidebar.Footer(o)` (`sidebar.FooterOptions`) for 36-DIP skyline-aligned sidebar top/bottom chrome.
- Row helpers: `sidebar.ActionRow(label, icon, o)` (`sidebar.ActionRowOptions` with `SelectedFunc`, `DisabledFunc`, optional `Count`/`ShowCount`, `Trailing`, and `OnClick` for standalone full-width command rows aligned with sidebar/workspace rows), `sidebar.StyleNavigationRow(row, depth, selected)`, `sidebar.RowAction(row, label, icon)`, `sidebar.StyleRowAction(row, action, active)` (`func StyleRowAction[B ui.BoolValue](row, action ui.Element, active B) ui.Element`).
- Forms: `Sidebar-01..09` (`sidebar-navigation`, `sidebar-icons`, `navigation-nested`, `navigation-accordion`, `navigation-decorated`, `navigation-scroll`, `sidebar-collapsible`, `sidebar-arrowless`, `sidebar-icon-tree`: grouped destinations with `Section` and `SelectOnFocus`, icon destinations, nested tree, `Accordion` disclosure, badges/status/disabled/danger rows, bounded middle scroller with `Header`/`Footer`, connected `TreeGuides` collapsible sidebar, `HideDisclosure` arrowless variant, icon-led connected tree).

## State, Identity & Host Ownership

- Keep `nodes` outside the `SidebarFunc` closure so node disclosure persists across updates, and publish external tree edits through a signal read by `source` (and use `Options.SourceID` when separate navigation sources share row IDs). `Header`, `Footer`, and `Trailing` slot builders run on mount and bind their own signals; `Trailing(id, row)` receives the original node ID and the retained row `ui.Element`.
- Caller owns `[]sidebar.SidebarNode`, `Options.SelectedID`, `SidebarNode.Open` (`*bool`), `SidebarNode.Expanded`, and optional `Options.Scroll` (`*ui.ScrollState` created via `ui.NewScrollState()`).
- No public `Close()` method exists on `ui/sidebar`; lifecycle cleanup runs automatically on unmount.
- The host owns route navigation (`OnSelect`), disclosure persistence (`OnToggle`), command execution (`SidebarNode.OnActivate`), filtering, and persistence.

## Key Contracts & Pitfalls

- Every `SidebarNode.ID` must be nonempty and unique across the entire tree; `OnSelect` and `OnToggle` report the original node ID.
- Disclosure precedence: `Fixed: true` forces a branch open; non-nil `Open` reads and mutates `*Open`; otherwise `Expanded` persists the fold. Selecting a child never forces a collapsed parent open.
- Set `Selectable: true` on a branch to allow both navigation and disclosure; enable `SeparateBranchDisclosure: true` when activating a selectable branch should always re-emit `OnSelect` while only chevrons/arrow keys toggle disclosure.
- `SidebarNode.OnActivate` turns a leaf into a local command row (e.g. "Show more") that never changes `SelectedID` and never activates on `SelectOnFocus`. `SidebarNode.IconColor`, `IconBadge`, and `TrailingBadge` optionally decorate rows without mutating shared SVGs.
- `SidebarNode.Heading: true` renders only the partition label, skipping child rows, icons, badges, status, activation, and trailing slots. It adds a 1-DIP divider if rows precede it and reduces the next top-level section’s top margin from 12 to 2 DIP.
- Set `RevealSelected: true` (and increment `RevealEpoch` when re-revealing the same `SelectedID`) to scroll only the sidebar's own scroller without moving ancestor scroll containers. `Options.AnimateChanges` enables finite row/disclosure transitions (`Options.ReduceMotion` or system reduced motion snaps immediately), `Options.NeutralSelection` keeps selected titles/default icons in neutral foreground ink, and `Options.Disabled` disables tree interaction.

## Layout & Sizing

- Set the sidebar height or use `.Style(s.Grow(1), s.MinHeight(0))` inside a height-bounded parent (`Options.ContentPadding` customizes scroller padding). `sidebar.Sidebar` builds the visible tree rows and mounts `Header`/`Footer` slots outside the middle scroller.

## Related & Next Hop

- Project and workspace tree composition (`WorkspaceTree`, `WorkspaceSectionBar`, `WorkspacePrefs`) in the same package: [project-navigation.md](project-navigation.md)
- Semantic tokens and selection surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
