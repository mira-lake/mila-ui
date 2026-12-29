# Action menus

For a row of application command groups, use [MenuBar](menubar.md), which
shares these same menu entries and popup appearance.

The product-specific session command menu `ActionMenu-03` lives under
**AI Agents & Sessions → Session Action Menu**. Reusable row actions (`ActionMenu-01`) and
hold-to-confirm actions (`ActionMenu-02`) live under **Actions & Navigation → Menu**;
`Sidebar-10` lives separately under **AI Agents & Sessions → Projects & Sessions**.

Use `DropdownMenu` for finite grouped actions, and `ActionMenu` when an action
belongs to an original row/object and may need a second explicit confirmation.
Both use MyGo v1.0.0-beta.17 native menu parts. Mila owns the shared content and
surface; MyGo owns item navigation, focus, submenu activation and dismissal.
The existing `button.MenuButton`, `button.SplitButton`, `menu.StyleMenuPanel` and
`menu.StyleMenuItem` remain available to callers composing native parts directly.

Example imports for this page:

```go
import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)
```

```go
func sessionMenu(open *ui.Signal[bool], requestOriginalAction func(string)) {
	menu.DropdownMenu(open, []menu.MenuGroup{{
		ID: "edit", Label: "Session",
		Items: []menu.Entry{
			{ID: "rename", Label: "Rename", Prefix: "/rename", Icon: icons.Pencil()},
			{ID: "export", Label: "Export", Icon: icons.Download()},
		},
	}, {
		ID:    "lifecycle",
		Items: []menu.Entry{{ID: "delete", Label: "Delete…", Danger: true}},
	}}, menu.Options{
		Label: prop.Str("Session actions"), OnAction: requestOriginalAction,
	})
}
```

`OnAction` receives the original stable action ID; opening/highlighting never
invokes it. The host owns authoritative availability, execution and receipts.
A generic delete entry emits intent; use `ActionMenu`'s existing `ConfirmLabel`
policy, or a host confirmation, when that flow needs a separate confirmation.
Caller-supplied IDs, values and action ownership do not depend on translations.
Each group ID is unique among its sibling groups; give distinct actions unique
entry IDs throughout the menu. Create a separate
`ui.NewSignal(false)` for each object's open state. For changing commands,
pass a signal of groups or a function returning `[]menu.MenuGroup` that reads
signals. Use `ui.DynamicOn` to switch open signals on a mounted trigger.

## Content and groups

`MenuGroup.Label` is an optional heading. Empty groups draw neither heading nor
separator. The shared row has a 16 DIP leading mark/icon slot, then optional
leading CLI `Prefix` in secondary ink and a semibold main label. Command-bearing
rows share a measured command column within that menu level; commands stay first and unabridged,
while labels begin at a common anchor. Rows without commands retain the normal
label position. A description wraps below that label. A
faint shortcut hint and optional `TrailingIcon` occupy the row's end. Labels
ellipsis within the available width while keeping their full native accessible
name and typeahead text. Use readable action labels; decorative icons and
prefixes do not substitute for the action's name.

`menu.Entry.Disabled` keeps a row readable but excludes it from activation and
native navigation. Ordinary leaf actions without an `OnAction` callback are
also disabled. `Checked` accepts a `ui.Reader[bool]`. A writable
`*ui.Signal[bool]` lets the leaf toggle itself before calling `OnAction(id)`.
The callback sees the new value. These leaves also work without a callback.
With a read-only source, supply `OnAction` and update the underlying state there.
Set `KeepOpen` to leave the menu open after activation. `Children: []MenuGroup{...}` creates a native submenu; the parent
opens it and does not invoke an action. In a cascading dropdown, the focused row
shows what Enter will activate. Hover can open a child panel while focus stays on
the parent. Once focus moves into the child, the parent keeps a quieter outline
and a mark on the edge facing the child. The open submenu arrow follows the
panel's actual placement, even when it flips at a window edge.

`menu.Options.Title`, `Detail` and `HeaderIcon` optionally identify the target.
The ordinary header's 16 DIP icon and 10 DIP gap share the action-row grid.
Keep a program name in readable caller copy when a decorative brand mark would
otherwise be the only indication of a different capability or source.

## Trigger, placement and scrolling

Click is the default. Enter, Space, Up and Down open from the focused trigger;
Up/Down/Home/End and typeahead navigate enabled items. Right/Left enter and leave
submenus (mirrored for RTL), regardless of which side has more room.
Enter/Space chooses, Escape closes one level, Tab
or an outside press dismisses. Final dismissal returns focus to the trigger.
The returned element is the actual native trigger, valid while mounted. The
composition keeps the trigger and its hover area at content width inside
columns while centering vertically inside centered rows; position the
composition with its parent row/layout. `Trigger` accepts the existing public
`button.Options`.

`menu.BuildPopup` and `menu.BuildPopupNavigation` build popup content only.
The caller controls the trigger and dismissal. These builders ignore
`Options.Hover` and `Options.OnDismiss`.

On `menu.DropdownMenu`, `Hover: true` adds 160 ms pointer entry and 150 ms leave grace. Moving into the
menu or any submenu retains it. Navigation and typeahead, including Page Up
and Page Down, take over from hover auto-close.
Escape, click dismissal and disabled changes do not immediately reopen it under
a stationary pointer. Devices reporting no hover retain click/keyboard operation.
Scheduling uses bounded native frames, without a goroutine or persistent timer.
`theme.WithReducedMotion` disables trigger, inline-control, and clear-button motion
alongside the system reduced-motion preference.

`Placement` supports `BelowStart`, `BelowEnd`, `AboveStart`,
`AboveEnd`, `After` and `Before`. Start/End follow layout direction. Side menus use the current direction when reopened.
Native attachment flips at window edges and follows the trigger as the
window resizes. A panel can overlap its trigger when neither side has
enough room. Menus with submenus use at most half the window width (minus margins) per level, except that default
auto-width measurement for ordinary command-bearing menus applies a minimum
panel-width floor based on their leading command column (within the available
window width minus edge margins, without overriding an explicit narrower `Width`,
while searchable or inline-control submenus continue to respect the half-window
cap). Later levels can
overlap ancestors on narrow windows while each active panel stays in bounds.

`Width: 0` lets short vertical action menus fit their content, starting at 120 DIP
and capped at 280 DIP (or half the available window on narrow surfaces). Group
headings, target headers, descriptions, commands, shortcut hints, badges,
submenus and side placement retain a 280 DIP starting width; measured command
columns, inline descriptions and visible trailing badges can widen the panel
further while omitting unused leading-slot width when no item carries an icon,
avatar or checkbox. An explicit `Width` continues to take precedence.
`MaxHeight` defaults to 360. Panels keep a 12 DIP window edge margin and a 4 DIP
gap from their trigger; native flipping carries the gap to the other side.
Vertical placements clamp `MaxHeight` against the available space above or below
the trigger so upward menus in short viewports shrink cleanly and scroll without
clipping; when a button-opened `ActionMenu` does not fit in the available space
either above or below its trigger, it automatically switches to side attachment
(`After`) to avoid excessive vertical compression. The panel itself scrolls; nested scroll containers are unnecessary.
Pointer scrolling and native keyboard reveal reach later actions. This is a
finite action list, not a virtual list; avoid building thousands of actions as a
menu.

The lower-level `StyleMenuPanel` also fits short content within the same 120–280
DIP range, narrowed for adjacent native levels. For an upward or side attachment,
pass a `ui.Placement` with the desired side and `Offset: 4` to
`MenuParts.Popup`. Style the panel in its callback and apply explicit width
overrides there. Menu triggers retain a visible
expanded face and update their default chevron immediately; this does not add an
entrance delay or replace native menu behavior.

## Highlight and real shortcut hints

Ordinary rows, lower-level `StyleMenuItem` rows and footer actions all use the
theme's subtle `SurfaceHover` surface with primary text ink for enabled pointer
and keyboard highlights. Each dropdown or context popup level reserves a leading
column only when its own entries use icons, avatars or check marks. Checkable
rows without a custom icon or avatar show an empty box when unchecked. `Danger`
uses the danger text role at rest and the shared
`DangerSurfaceHover` / `DangerText` roles for a filled
highlight. `menu.Entry.Highlight` can override that highlight with a
caller-provided `MenuHighlight{Background, Text}` pair. Choose sufficient
contrast; disabled rows do not acquire an actionable highlight.

In pure black, pointer and keyboard highlights use a 1-DIP neutral outline.
Radio and checkbox marks remain visible independently. Destructive rows retain
danger ink, and custom fill highlights use the same neutral outline.
Neutral and quiet triggers use a neutral edge for hover, focus or open state.

```go
func renameEntry(scope ui.Element, renameOriginal func()) menu.Entry {
	renameBinding := &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2}
	scope.OnShortcut(renameBinding.Modifiers, renameBinding.Key, renameOriginal)
	return menu.Entry{ID: "rename", Label: "Rename", Shortcut: renameBinding}
}
```

`MenuShortcut` draws its caller-formatted Hint and exposes Modifiers/Key through
native shortcut metadata. It does not register a global command. Pass the
original object's focusable element or containing panel as `scope`. The shortcut runs while that element or a descendant has focus.
Apply the same availability checks in the shortcut and menu handlers.
This keeps a hidden menu from claiming unrelated commands. Gallery F2 / Alt+E examples use real scoped bindings, not placeholder
hints. Escape and menu navigation remain native.

## Object/session composition

`ActionItem.LeadingIcon` accepts a typed SVG and receives the same native
highlight/soft glow as dropdown icons. It takes precedence over the existing
`Icon` callback when both are provided; callers using only the callback retain
their content. `Shortcut`, `TrailingIcon` and `Highlight` remain available
alongside Command/Icon. `ActionMenuOptions.HeaderIcon` and `MaxHeight`
use the same header and panel owner. For this existing composition, zero
MaxHeight preserves its viewport-constrained height; a positive value adds the
explicit cap. Rows, disabled reasons, danger highlight
and cancel-confirmation share the same row implementation as `DropdownMenu`.
Original-ID dispatch, two explicit activations, cancellation and duplicate
suppression keep their existing contracts in [sessions](session-status.md).

`ActionMenu-03` shows the original session title and quieter program/project
metadata beside its trigger and in the popup header. Its grouped local
capabilities retain command prefixes, program marks and faint shortcuts, while
typed leading SVGs share pointer/keyboard feedback. Archive (`/archive`,
neutral) and delete (`/delete`, danger) each require one 600 ms hold through
`HoldDuration`; other actions stay single-activation. Release, leaving,
dismissal and native focus changes cancel the hold. F2 and Alt+E still request
rename/export in the original session scope. Both languages and generated usage
show the same behavior. It emits synthetic requests only. No session service,
native-command executor, storage or deletion mechanism is included.

This session form uses the native available-height limit rather than a fixed
640 DIP cap. When the attachment space fits the content, every action is visible;
smaller windows retain native scrolling and keyboard reveal of the last action.

Gallery routes 145–153 enumerate basic, grouped/check, hover, placement, custom
highlight, capped height, decorations/shortcuts, nested and session forms.
Each has independent state and matching code. Native Tester metadata does not
repair the pinned SDK's [Web accessibility bridge](../architecture/publish-web.md#web-accessibility-support) limitation.

## Right-click targets

`ContextMenu` attaches a grouped menu to a mounted target. A secondary click
opens the menu near the pointer. When the target or a descendant has focus,
the context-menu key or Shift+F10 opens it at the target's leading edge and
focuses the first available command. Escape returns focus to the control
that opened the menu.

While enabled, the binding handles both entry methods across the target,
including descendants with their own native `ContextMenuBase`. A focused
child can still handle the key in `OnKey` first. To give a child its own
context menu, bind the menus to separate regions. Disabling or removing the
binding restores the native handlers.

Mount the target and its menu in the same window. Use `ui.DynamicOn` to
follow a changing target or switch open signals.

```go
func sessionArea(title string, open *ui.Signal[bool], groups []menu.MenuGroup, requestOriginalAction func(string)) {
	target := surface.InfoCard().Focusable().Label("Session area")
	target.Children(func() { ui.Text(title) })
	menu.ContextMenu(target, open, groups, menu.ContextMenuOptions{
		Label: prop.Str("Session actions"), MaxHeight: 280,
		OnAction: requestOriginalAction,
	})
}
```

`ContextMenuOptions` supports `Title`, `Detail`, `HeaderIcon`, action and dimension options. `HeaderIdentity` and `Footer` belong to dropdowns. Disabling context input does not
disable the target's left-click or focus behavior. Menu groups, row decoration,
checkbox state and action IDs share the existing dropdown implementation.
There is no hover or preferred-side option for context placement.

For a row with both a more button and right click, pass the mounted row
as the final `contextTarget` argument of `ActionMenu`. Set `ContextOnly: true`
with a valid `contextTarget` to omit the inline `⋯` trigger button (returning a
zero `ui.Element`) while keeping row context opening. Keep one ActionMenuState
per original object/window. Both entry points use its same capabilities and
original ObjectID; opening context input does not select or navigate the row.
When context targets nest, the nearest enabled binding handles the context-menu key and Shift+F10.
When the `contextTarget` element is replaced or unmounted, the menu clears
`ContextOpen` and cancels any pending confirmation, even if the button menu
stays open. Changing targets does not call `OnDismiss`. Request a new opening
for the new target.

`ActionItem.Section` accepts 0 through 3. The menu omits other sections.

Switching entries replaces the previous panel and clears old confirmation and
dispatch state. `ActionMenuOptions.Disabled` closes any open panel and disables
both the inline trigger and row context opening, while
`theme.WithReducedMotion` snaps trigger and hold-to-confirm motion
alongside system reduced motion. The read-only `ArmedID()` and `DispatchedID()` report the action awaiting confirmation or guarded against repeat dispatch for this opening. Each returns an empty string when inactive. A new opening requires fresh confirmation.
If a live update leaves no reachable confirmable action with the armed ID,
the menu clears confirmation. An empty action ID disables its entire branch.
A dispatched action reused as a parent stays disabled for that opening.
For an ordinary leaf, the menu publishes the closed state before `OnInvoke`.
The callback can reopen it synchronously. Two-step confirmation keeps the
menu open and respects any focus change made by the callback.
A held Space activates once on release. Repeated Enter events and pointer
multi-clicks cannot provide a second confirmation.

`ContextMenu-01` and `ActionMenu-01` separately show a
focusable area and two session rows. The latter retains a separate current row,
lets a different row own the right-click request, and uses the same scoped real
shortcut bindings as its displayed hints. It remains a local intent example.

Menus use the shared floating surface and a restrained shadow. In pure black,
a full-strength perimeter separates the menu from the canvas.
Panels inherit the material of the appearance bound with `theme.Adopt` or `theme.WithAppearance`.

## Hold-to-confirm object actions

Set a positive `ActionItem.HoldDuration` on a leaf action to require one
continuous hold on the whole native menu row:

```go
func deleteMenu(objectID string, requestDeleteOriginal func(string)) {
	state := menu.NewActionMenuState()
	menu.ActionMenu(state, menu.ActionMenuOptions{
		ObjectID:     prop.Str(objectID),
		TriggerLabel: prop.Str("Session actions"),
		Actions: func() []menu.ActionItem {
			return []menu.ActionItem{{
				ID: "delete", Label: "Hold to delete", Danger: true, Section: 2,
				HoldDuration: 600 * time.Millisecond,
				OnInvoke:     requestDeleteOriginal,
			}}
		},
	}, ui.Element{})
}
```

The row remains a native menu item; neutral hold rows keep ordinary row styling
while `Danger` rows use the shared danger highlight. Short clicks keep the menu
open and perform no action. Primary-pointer, Space or Enter holds run the action
once at the threshold and close the menu. The menu panel retains native arrows,
typeahead, Tab, Escape and focus return; there is no nested button or second
menu navigation model. The menu shares its progress painting with
`holdbutton.Button`, whose default duration is 600 ms. The fill requests
paint-only updates at the display's refresh rate; the view wakes once at the
confirmation deadline.

Release, navigation keys, leaving the row, changing its highlight, dismissal, disable, hidden
window, or replacing the original object cancels the hold. Reopening requires
a fresh press; partial progress never accumulates. Button and right-click
entries have the same behavior. `OnInvoke` receives the original `ObjectID`,
independently of the selected row; the callback is a confirmation intent and
runs when the hold reaches its deadline. Keep I/O and collection mutation scheduling
with the host, as for `holdbutton.Options.OnConfirm`.

A positive duration takes precedence over `ConfirmLabel`; a nonpositive value
keeps the existing ordinary click / two-activation confirmation contract.
It applies only to leaf actions, never to submenu parents. Name the action as
an instruction, such as “Hold to archive” or “Hold to delete”. Real shortcut
bindings still belong to the host and must preserve its confirmation policy;
shortcut metadata never registers a bypass. Original disabled reasons remain in
the native description alongside the duration/keyboard hint.

`ActionMenu-02` demonstrates the
original session row, button and context-menu entries, normal rename/pin and a
600 ms hold-to-delete row. Its local feedback never deletes a real session.

## Identity and account menus

`Menu-09` (Workspace Identity Menu) and `Menu-10` (Account Switcher Menu)
use the same native popup as ordinary actions. Menus use 6 DIP panel padding,
a 6 DIP outer radius (`tok.Radius.Panel`) and the theme item radius (4 DIP by default); 2 DIP row gaps and quiet dividers
separate groups without turning every row into a card. Primary labels use
14 DIP semibold text (600), headings use 12 DIP muted text, and icons are muted at rest, reaching primary ink when their native row
is highlighted. The active appearance supplies the surface material.

`TriggerIdentity` and `HeaderIdentity` independently accept `*MenuIdentity`.
The former replaces the ordinary trigger face with a 32 DIP avatar, name,
optional detail and disclosure glyph; `Label` remains its accessible purpose.
The latter replaces `Title`, `Detail` and `HeaderIcon` with a 36 DIP avatar and
two-level identity header. Text truncates without changing the supplied identity.
No resource is loaded by the menu: `badge.PresenceAvatarOptions.Image` remains
a caller-owned native bitmap, with monogram/icon fallback from the existing
avatar component. Trigger style variants are intended for ordinary buttons;
identity triggers use a neutral face and preserve Disabled/Busy behavior.

`menu.Entry.Avatar` replaces its leading icon slot with a 28 DIP avatar; Name,
image and colors are supplied using `badge.PresenceAvatarOptions`. Size and
decorative accessibility are owned by the menu. The row label supplies its name;
any supplied presence is appended to the row description. Descriptions normally remain
below the primary label. An explicit `AvatarItem.CutoutColor` overrides the presence ring background. An avatar and `Checked` show the check at the row end.

`menu.Entry.Selected` is an optional **read-only** `ui.Reader[bool]` that creates
a native radio item and trailing selected mark. Derive it with
`ui.NewMemo(func() bool { return selectedID.Get() == "workspace" })` and
update the selected ID signal in `OnAction`. The host controls radio
selection and exclusivity. `Children`
takes precedence over selection; `Checked` takes precedence over `Selected`.
Opening, highlighting, header content and avatar content dispatch no action.

`Footer: []MenuFooterAction` adds a separated wrapping row of leaf commands.
Footer IDs share the menu's action namespace and dispatch through `OnAction`.
They are native menu items, **not independently tabbed buttons**: Up/Down,
Home/End and typeahead traverse them after the body; Enter/Space activates and
closes; Escape/outside press dismisses and restores trigger focus. A disabled
footer action or absent callback cannot activate. Popup headers (`Title`/`Detail`
and `HeaderIdentity`) stay pinned sticky at the top of the panel while scrolling;
only the footer scrolls with the panel body.

```go
func workspaceMenu(open *ui.Signal[bool], requestOriginalAction func(string)) {
	identity := &menu.MenuIdentity{Name: "Studio team", Detail: "studio@example.com"}
	menu.DropdownMenu(open, []menu.MenuGroup{{
		ID: "workspace", Items: []menu.Entry{{ID: "settings", Label: "Settings"}},
	}}, menu.Options{
		Label: prop.Str("Workspace menu"), TriggerIdentity: func() *menu.MenuIdentity { return identity }, HeaderIdentity: func() *menu.MenuIdentity { return identity },
		Footer:   func() []menu.MenuFooterAction { return []menu.MenuFooterAction{{ID: "manage", Label: "Manage"}} },
		OnAction: requestOriginalAction,
	})
}
```

Native focus/navigation and immediate menu opening are retained. The menu opens at its native position.

## Inline descriptive actions

`Menu-11` demonstrates `menu.Entry.InlineDescription: true`. A single native
RichText line uses 14 DIP / 600 primary labels followed by 14 DIP / 400 muted
explanations on the same baseline. This expresses hierarchy through weight and
color instead of shrinking or moving the explanation below the label. Native
single-line truncation removes the end of the explanation first; the full label
and description remain in the menu item's accessibility metadata and typeahead
continues to use the action label. Long copy does not increase row height.

The default false value preserves stacked descriptions (12 DIP / 400), useful
for account email addresses and longer action details. All shared action labels
now use weight 600; disabled, danger and custom-highlight colors retain their
existing contracts. Inline descriptions add no focusable child or extra action.

## Icon highlight and soft glow

Enabled native row highlights brighten action SVGs from muted ink to the row's
primary ink. Pointer hover and keyboard navigation use the same `Highlighted`
state. A small 1.6 DIP blurred copy sits beneath the sharp icon: 24% opacity in
dark mode, 10% in light mode. The effect is static, local to the icon, and painted
only while highlighted. It requests no animation frames or persistent timer.

Leading SVGs/checkmarks, optional trailing SVGs and footer-action SVGs share this
paint treatment. Disabled entries never acquire it. Avatars, descriptive text,
shortcut hints and submenu arrows retain their existing treatment. Custom and
destructive highlight foregrounds remain authoritative. Legacy action icon
callbacks inherit the row's muted/primary ink but are invoked only once and keep
their caller-owned rendering, without a second blurred invocation.

## View and filter control menu

`Menu-12` combines one-shot actions, exclusive
cascading radio selections, searchable multi-level checkbox filters, eye
visibility toggles, and inline switches inside a single `menu.DropdownMenu`:

- **Group header actions (`MenuGroup.ActionLabel` / `OnAction`)**: places a
  quiet right-aligned keep-open native menu item (such as `Reset` or `Show all`)
  beside the group heading, reachable by both pointer and keyboard without
  closing the popup. Changing the action label cancels a pending press. Rendered group header rows reserve a `30 DIP` minimum
  height so showing or hiding the inline action on a retained heading never
  shifts sibling items or attached submenus vertically.
- **Current value & modified tint (`Entry.Value` / `Active`)**: displays the
  active selection or filter count beside submenu chevrons, exposes it in the
  item's accessible description, and tints modified rows with restrained accent
  ink.
- **Keep-open inline controls (`Entry.Control`)**: `ControlSwitch` renders
  a compact trailing toggle switch while preserving the leading icon;
  `ControlCheckbox` renders a leading multi-select checkbox; and
  `ControlVisibility` renders a trailing eye / eye-off toggle whose hidden
  state (`Checked` reads false) dims the row's label, icon, secondary text and
  eye-off glyph to muted ink (`tok.Text.Muted`). On highlight of an ordinary
  enabled hidden item, the label, leading icon and eye-off glyph brighten to
  `tok.Text.Secondary` while secondary metadata stays `tok.Text.Muted` (`Danger`,
  custom `Highlight` and `Disabled` retain priority). All three require a
  non-nil `Checked` to render the control and keep the menu open on activation
  so users can adjust multiple controls in one pass.
- **Searchable submenus (`Entry.SearchPlaceholder`)**: mounts a sticky
  top-pinned per-opener search input (with a clear button when nonempty) that
  auto-focuses when the submenu opens so typing filters immediately without
  leaking keys to the parent menu. Letters, digits and paging keys keep
  focus in the editor. Changing layout direction preserves the current query.
  Removing the placeholder clears the query. If the field or its clear button
  had focus, keyboard navigation stays in that submenu. If a live update
  removes the branch being searched, navigation resumes in the nearest
  menu still open unless another control took focus.
  Pressing `Up` or `Down` releases focus from
  the search bar into the submenu list for keyboard navigation, while `Tab`
  dismisses the menu; `/` or `Ctrl+F` (or clicking the input) refocuses the
  search field. Outside IME preedit, `Escape` in the field clears a nonempty
  query first and, when empty, releases focus to the submenu panel. Matching is
  case-insensitive across label, value and description: matching descendant
  leaves inside nested branches are flattened and promoted into the current
  panel with a neutral trailing category badge naming their parent branch (also
  appended to the item's accessible description, preserving any ancestor
  disabled state). Promoted command rows share the widest prefix column,
  even when another row has the longest label.

[Implementation](../../ui/menu)
