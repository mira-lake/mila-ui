# Sidebar

`sidebar.Sidebar` (in the experimental `github.com/mira-lake/mila-ui/x/sidebar`
package) provides grouped destination lists,
expandable navigation trees and connected sidebars. Caller-owned nodes retain
identity, selection and disclosure; the component runs no application tasks.
Packages under `x/*` are experimental, are not covered by the stable `ui/*` v1
compatibility commitment, and may change as domain patterns evolve.

Example imports for this page:

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/sidebar"
)
```

Discoverable showcase forms:

- `Sidebar-01` (`sidebar-navigation`, `-page 85`): section-grouped destinations (`Section: true`, `SelectOnFocus: true`).
- `Sidebar-02` (`sidebar-icons`, `-page 95`): aligned decorative leaf icons and toggleable presentation.
- `Sidebar-03` (`navigation-nested`, `-page 182`): multi-level tree branches with independent focus and activation.
- `Sidebar-04` (`navigation-accordion`, `-page 183`): sibling-closing `Accordion` disclosure.
- `Sidebar-05` (`navigation-decorated`, `-page 184`): supplied icons, badges/statuses, disabled and danger destinations.
- `Sidebar-06` (`navigation-scroll`, `-page 185`): fixed header and footer slots framing a bounded middle scroller with overflowed destinations.
- `Sidebar-07` (`sidebar-collapsible`, `-page 421`): connected collapsible sidebar, with text-only group headings and icons on destinations.
- `Sidebar-08` (`sidebar-arrowless`, `-page 422`): the same nodes, spacing and guides as `Sidebar-07`, with only the disclosure chevron hidden.
- `Sidebar-09` (`sidebar-icon-tree`, `-page 429`): compact connected navigation with leading icons on groups and destinations.

## Public API

Signatures in package `sidebar`

```go
func Sidebar[V ui.ListValue[SidebarNode]](state *State, nodes V, o Options) ui.Element
func NavRail[V ui.ListValue[NavRailItem]](items V, o NavRailOptions) ui.Element
func Header(o HeaderOptions) ui.Element
func Footer(o FooterOptions) ui.Element
func ActionRow[L ui.StringValue](label L, icon *ui.SVG, o ActionRowOptions) ui.Element
func StyleNavigationRow[B ui.BoolValue](row ui.Element, depth int, selected B) ui.Element
func RowAction[L ui.StringValue](row ui.Element, label L, icon *ui.SVG) ui.Element
func StyleRowAction[B ui.BoolValue](row, action ui.Element, active B) ui.Element
```

## Ownership & Interaction Rules

1. **Stable identity**: IDs must be nonempty and unique across the tree.
2. **Disclosure**: `Fixed: true` keeps a branch open; `Open != nil` reads and
   mutates `*Open`; otherwise `Expanded` on the retained nodes persists the fold.
   A selected child never forces its parent open.
3. **Selection**: `SelectedID` identifies the destination; `OnSelect` requests
   navigation with the original ID. `Selectable` branches can also navigate,
   with a separate disclosure target. By default, activating a different
   selectable branch opens it and requests navigation; activating the selected
   branch toggles disclosure. Enable `SeparateBranchDisclosure` for directory
   rows. Only selectable branches in this mode re-emit `OnSelect` on repeat activation. A selected ordinary row leaves selection unchanged. A repeated branch callback lets the host dismiss a drawer.
   The chevron and tree arrow keys control disclosure. The
   [Gallery](../architecture/gallery.md#navigation-disclosure) also toggles
   a top-level group's caller-owned `Open` value from `OnSelect`.
4. **Object actions**: `Trailing(id, row)` attaches row-local actions to the
   original object. For contextual actions, compose `menu.ActionMenu` with
   `ContextOnly: true`; the action does not navigate or collapse its row.
5. **Host responsibilities**: The caller owns data, filtering, loading,
   persistence and execution. Bound the middle scroller by applying
   `.Style(s.Height(320))` to the pane or `.Style(s.Grow(1))` inside a parent
   with a bounded height. Header and footer slots stay outside the scroller.

`SidebarNode.IconColor` optionally overrides icon ink without changing its SVG
or the title color. Transparent uses the normal themed row colors; danger
keeps priority. The caller can derive this generic presentation value from
independent facts such as unread replies.

`sidebar.Options.NeutralSelection` keeps the selected geometry, weight and native
selection/focus semantics while using normal foreground ink for its title and
default icon. Supplied `IconColor` and danger ink retain priority. Its zero value
keeps the accent-colored selection. Plain navigation uses the same selected title color for leaves and navigable
branches. It blends the accent toward the theme foreground on the tinted row. The keyboard
focus outline is independent of selection. Long titles stay on one line with an ellipsis;
their full text remains in the row's accessible name. A tooltip supplies the
full title when the available row width truncates it. Unconnected rows use a
compact 34-DIP height with borderless section headings; nested rows align icons
under their parent's label and step text-only children cleanly past it.

In pure black, the sidebar shares the host's black canvas while selected rows
use the theme's restrained charcoal selection fill (`tok.Selection.Surface`,
stepping through `SurfaceHover` and `SurfacePressed`), unselected pointer hover
uses a quieter charcoal wash, keyboard focus draws `tok.Focus.Ring`, and high
contrast adds a crisp `tok.Selection.Border` outline; status chips use a black
interior with a hairline perimeter. Connected sidebars keep their selected path
and marker treatment. The chapter keeps its existing heading marker and spacing.

`SidebarNode.OnActivate` makes a leaf a local command, such as Show more,
instead of a navigation destination. It is never selected and does not invoke
`OnSelect`, including when keyboard focus moves over it. Command rows use a
compact 32-DIP face and stay outside the connector rail.

`SidebarNode.Heading` renders a non-interactive visual partition label above
sibling groups without entering tree keyboard navigation, disclosure, or
selection (the heading row does not render `Children`, `Icon`, `Badge`,
`Status`, `OnActivate`, or `Trailing`). When preceding
rows exist, it automatically inserts a 1-DIP horizontal hairline divider above
the heading and tightens a directly following top-level section with children's
top margin from 12 DIP to 2 DIP.

`sidebar.Options.AnimateChanges` opts into 200ms native row insertion/removal
and branch disclosure transitions; sibling rows follow the animated layout. Removed copies are inert and do not
retain input targets. System reduced motion makes the transitions immediate.
The zero value keeps existing immediate behavior.

## Basic collapsible menu

`Sidebar-07` is the connected basic sidebar: enable `sidebar.Options.TreeGuides`
to draw parent/child rails, elbows and a terminal elbow at the last child.
The shared painter mirrors in RTL. Connected rows use a 32-DIP pitch with no
extra row gap, 40-DIP progressive indentation and 20-DIP separation before the
next top-level group. Set `GuideRowHeight` for roomier connected navigation. The
extra row height also increases the group separation, while command rows keep
their compact height. Relative to a plain group title, its trunk is inset 14 DIP.
When a branch supplies a leading `Icon`, its trunk centers under that 16-DIP
icon, including when a section marker precedes it.
Branches end at 32 DIP, icons start at 40 DIP, and labels at 64 DIP. The two
8-DIP gaps separate branches from icons and icons from labels. Child groups have
6-DIP top/bottom breathing room; all rows retain full-width native hit areas.
Connected `ContentPadding` reserves at least 10 DIP on the leading side for
group markers in either reading direction.

Muted structural lines end at the last real child. The complete current path uses
primary ink, independently of any status color. A 260ms reveal starts from the
current trunk endpoint on each selection change. As siblings reflow, the
junctions follow their rows. Reduced motion updates immediately. Every
top-level group keeps a short marker in the same slot when open or closed:
muted for ordinary groups and primary ink for the current item's group.
The marker never forces disclosure. Nested rows paint their hover, press,
selection and focus shapes inside an indented pill starting just before their
content (preserving the tree guide rail outside the pill, mirrored in RTL);
top-level rows span full width. In light and dark appearances, a quiet pill
surface appears on hover and deepens on press (including on arrowless group
headings), while the selected row uses a persistent `tok.Selection.Surface`
pill (`SurfaceHover` / `SurfacePressed` on interaction). In pure black, the
selected row keeps the same selection fills beneath a 1-DIP outline.
The outline uses `tok.Selection.Border` at rest, `tok.Text.Secondary` on hover
and `tok.Text.Primary` on press. Unselected rows stay black with a 1-DIP
`tok.Border.Subtle` outline on hover and `tok.Border.Strong` on press.
Keyboard focus replaces the row outline with `tok.Focus.Ring` and preserves
the selection fill. Selected weight and ink identify
the destination, and a `tok.Focus.Ring` outline (full-width on top-level rows,
indented on nested rows) identifies keyboard focus across all appearances. Full titles are
available in accessibility and in a tooltip when the title is truncated.
The example uses text-only group headings and keeps icons on destinations.
A branch with no `Icon` starts at the title inset, without an empty icon slot.
Both connected examples enable `AnimateChanges` and `NeutralSelection`.
In `Sidebar-07`, a group click toggles `Expanded`, a leaf
click requests `OnSelect`, and the selected ID survives folding. A selected child
never forces a group open. Groups are independent unless the host explicitly
chooses `Accordion`; focus follows native tree keyboard behavior.

Use `Sidebar` for both fixed and reactive inputs (passing a slice, getter
function, signal, or memo for `nodes`, and a `prop.Text` getter for
`SelectedID`). Keep the nodes slice outside reactive closures so disclosure
writes back to `Expanded`, and publish external edits through a reactive
`ui.ListValue[SidebarNode]`. Header, footer and trailing builders run on mount
and can bind their own signals.

```go
func navigation() {
	nodes := []sidebar.SidebarNode{{
		ID: "files", Label: "Files", Expanded: true,
		Children: []sidebar.SidebarNode{
			{ID: "recent", Label: "Recent"},
			{ID: "saved", Label: "Saved"},
		},
	}}
	selected := ui.NewSignal("recent")
	sidebar.Sidebar(nil, nodes, sidebar.Options{
		TreeGuides: true, NeutralSelection: true, AnimateChanges: true,
		SelectedID: selected.Get, OnSelect: func(id string) { selected.Set(id) },
	}).Style(s.Height(320))
}
```

The example has two levels of navigation with ordinary group rows and leaves. Applications can compose
additional presentation through the existing slots; filtering, loading and
execution remain caller-owned.

## Arrowless connected sidebar

`Sidebar-08` uses the same caller-owned nodes and presentation as `Sidebar-07`.
The only additional option is `HideDisclosure: true`; group-row presses and
native tree keys still expand or collapse the group. It adds no status or actions.

`StyleRowAction` applies the existing reveal and Tab behavior to a supplied
mounted action, including `undobutton.Button`. Bind `active` to a boolean signal
or function that stays true during the undo window or feedback. Reserve a
fixed layout slot so the row stays aligned when the pointer leaves.
The supplied control owns activation.

## Connected sidebar with leading icons

`Sidebar-09` supplies `SidebarNode.Icon` on each branch and destination. The
branch trunk follows the folder icon's center in either reading direction. To switch between
`icons.Folder()` and `icons.FolderOpen()` on a row press or arrow key, use
`OnToggle` to publish the new disclosure state to a signal. Read that signal
in the nodes getter passed to `Sidebar` when choosing the icon.

The connected layout uses `GuideRowHeight: 34`, 40 DIP of progressive
indentation and a 6-DIP top margin on each group after the first (overrideable
with positive finite `Options.GuideGroupGap` in DIP; zero/non-positive uses the
row-height default). The tree
supplies a further 6 DIP after an open group's last child. Use `HideDisclosure`
to let the folder indicate expansion. `NeutralSelection` keeps the selected
title and icon in normal foreground ink while the tree guides mark the selected
path. The Gallery's copied usage includes the retained nodes, folder icon
update and group margin.

## Desktop rail and sidebar chrome

- `sidebar.NavRail` renders a fixed-width vertical icon navigation rail (default `44 DIP`, `ui.RoleNavigation`) with an optional `TopHeader` slot (`36 DIP` default with a theme-aware bottom seam border), primary `ui.ListValue[NavRailItem]` icon buttons (`button.Quiet`, `button.Small`, `ActiveID` as `prop.Text`), a flexible `Middle` region, a `Lower` utility slot directly above the footer divider, and a `Footer` band (`NavRailOptions.FooterHeight`, `<= 0` defaults to `36 DIP`, acting as a minimum height when `FooterItems` are supplied) below a theme-aware `divider.Divider` (hairline in Dark/Black, subtle in Light).
- `sidebar.Header` renders a skyline-aligned `36 DIP` top bar with a theme-aware bottom seam border (`HideBottomBorder` to omit), `Leading` and `Trailing` slots, and a flexible middle spacer that enables native window dragging by default (`NoDrag: true` to disable).
- `sidebar.Footer` renders a theme-aware top divider paired with a `36 DIP` vertically centered content band (`HideTopDivider` to omit) aligned horizontally with `NavRail`'s bottom band.
- `sidebar.ActionRow` accepts optional `Count` / `ShowCount` fields on `ActionRowOptions` to display a tabular-numeral trailing count when `Trailing` is nil (preserving full precedence for explicit `Trailing` builders).

The [ordinary Gallery examples](../../internal/gallery/sidebar.go) retain their own
destination trees. For an example that adds conversation status, archive actions
and a per-project display limit, see the [project and session navigation composition](project-navigation.md).

[Implementation](../../x/sidebar)
