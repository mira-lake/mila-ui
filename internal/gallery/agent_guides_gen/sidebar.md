---
packages: ["x/sidebar"]
---

# Sidebar (`x/sidebar`)

Experimental grouped navigation lists and expandable tree sidebars with caller-owned nodes, selection, disclosure, optional tree guide rails, desktop rail/chrome helpers, and row-local trailing actions.

## Use / Do Not Use

- Use `sidebar.Sidebar` for both fixed and reactive navigation trees (pass a slice, getter function, signal, or memo for `nodes`, and a `prop.Text` getter for `Options.SelectedID`).
- Use `sidebar.StyleNavigationRow`, `sidebar.RowAction`, and `sidebar.StyleRowAction` when styling custom navigation rows or revealable row actions alongside `x/sidebar`.
- Do not use `sidebar.Sidebar` for flat tab strips or arbitrary hierarchical data tables; use `ui/tabs` or `ui/treetable`.
- Do not run data fetching, filtering, or workspace side effects inside `Header`, `Footer`, or `Trailing` slot closures.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/sidebar` (experimental `x/*` package; plus `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` and `prop.Bool`).
- Primary calls: `sidebar.Sidebar(state, nodes, o)` (`func Sidebar[V ui.ListValue[SidebarNode]](state *State, nodes V, o Options) ui.Element`; `state` may be `nil` or `*sidebar.State` with `RevealSelected()`; `Options.GuideGroupGap` overrides top-level group spacing under `TreeGuides` when positive), `sidebar.NavRail(items, o)` (`ui.ListValue[NavRailItem]`, `sidebar.NavRailOptions` with `ActiveID` `prop.Text`, `LowerItems`/`FooterItems` `func() []NavRailItem`, `FooterHeight` defaulting to `36` DIP when `<= 0`, plus `TopHeader`/`Middle`/`Lower`/`Footer` slots; pass `[]sidebar.NavRailItem(nil)` for an empty slice); `sidebar.Header(o)` and `sidebar.Footer(o)` for 36-DIP skyline chrome (chain `.Label(...)` for a11y).
- Row helpers: `sidebar.ActionRow(label, icon, o)` (`ui.StringValue` label, `sidebar.ActionRowOptions` with `Selected` as `prop.Bool`, `Count` as `func() int`, `ShowCount`, `Trailing`, `OnClick`; chain `.Disabled(...)` / `.Tooltip(...)` on the returned element), `sidebar.StyleNavigationRow(row, depth, selected)` (`ui.BoolValue`), `sidebar.RowAction(row, label, icon)` (`ui.StringValue`), `sidebar.StyleRowAction(row, action, active)` (`ui.BoolValue`).
- Forms: `Sidebar-01..09` (`sidebar-navigation`, `sidebar-icons`, `navigation-nested`, `navigation-accordion`, `navigation-decorated`, `navigation-scroll`, `sidebar-collapsible`, `sidebar-arrowless`, `sidebar-icon-tree`: grouped destinations with `Section` and `SelectOnFocus`, icon destinations, nested tree, `Accordion` disclosure, badges/status/disabled/danger rows, bounded middle scroller with `Header`/`Footer`, connected `TreeGuides` collapsible sidebar, `HideDisclosure` arrowless variant, icon-led connected tree).

## State, Identity & Host Ownership

- Retain `nodes` outside reactive closures so disclosure mutations write back to `SidebarNode.Expanded`, and publish external edits through a `ui.ListValue[SidebarNode]` (wrap `Sidebar` in `ui.DynamicOn` when switching independent navigation sources that reuse row IDs or changing mount-time display flags). `Header`, `Footer`, and `Trailing` slot builders run on mount and bind their own signals; `Trailing(id, row)` receives the original node ID and the retained row `ui.Element`.
- Caller owns `[]sidebar.SidebarNode`, `Options.SelectedID` (`prop.Text`), `SidebarNode.Open` (`*bool`), `SidebarNode.Expanded`, optional `*sidebar.State`, and optional `Options.Scroll` (`*ui.ScrollState` created via `ui.NewScrollState()`).
- No public `Close()` method exists on `x/sidebar` navigation trees (see [project-navigation.md](project-navigation.md) for `ArchivedSessionsState.Close()`); lifecycle cleanup runs automatically on unmount.
- The host owns route navigation (`OnSelect`), disclosure persistence (`OnToggle`), command execution (`SidebarNode.OnActivate`), filtering, and persistence.

## Key Contracts & Pitfalls

- Every `SidebarNode.ID` must be nonempty and unique across the entire tree; `OnSelect` and `OnToggle` report the original node ID.
- Disclosure precedence: `Fixed: true` forces a branch open; non-nil `Open` reads and mutates `*Open`; otherwise `Expanded` persists the fold. Selecting a child never forces a collapsed parent open.
- Set `Selectable: true` on a branch to allow both navigation and disclosure; enable `SeparateBranchDisclosure: true` when activating a selectable branch should always re-emit `OnSelect` while only chevrons/arrow keys toggle disclosure.
- `SidebarNode.OnActivate` turns a leaf into a local command row (e.g. "Show more") that never changes `SelectedID` and never activates on `SelectOnFocus`. `SidebarNode.IconColor`, `IconBadge`, and `TrailingBadge` optionally decorate rows without mutating shared SVGs.
- `SidebarNode.Heading: true` renders only the partition label, skipping child rows, icons, badges, status, activation, and trailing slots. It adds a 1-DIP divider if rows precede it and reduces the next top-level section's top margin from 12 to 2 DIP.
- Set `Options.RevealSelected: true` (and call `State.RevealSelected()` when re-revealing the same `SelectedID`) to scroll only the sidebar's own scroller without moving ancestor scroll containers. `Options.AnimateChanges` enables finite row/disclosure transitions (configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`), `Options.NeutralSelection` keeps selected titles/default icons in neutral foreground ink, and chaining native `.Disabled(...)` on the returned `ui.Element` disables tree interaction.

## Layout & Sizing

- Set the sidebar height or use `.Style(s.Grow(1), s.MinHeight(0))` inside a height-bounded parent (`Options.ContentPadding` customizes scroller padding). `sidebar.Sidebar` builds the visible tree rows and mounts `Header`/`Footer` slots outside the middle scroller.

## Related & Next Hop

- Project and workspace tree composition (`WorkspaceTree`, `WorkspaceSectionBar`, `WorkspacePrefs`) in the same package: [project-navigation.md](project-navigation.md)
- Semantic tokens and selection surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
