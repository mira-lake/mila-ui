# Workbench shell layout

`ShellLayout` is a reusable multi-region workbench shell. It supplies six stable
content slots without constructing application navigation, conversations,
projects, task cards or business panels. New product surfaces can adopt these
slots incrementally. It is a layout skeleton, not an application layout policy;
hosts choose their own content, breakpoints and widths.

| Slot | Geometry |
| --- | --- |
| `NavigationRail` | Up to 52 DIP wide rail, full height (shrinks to `min(52, width)` when container width is narrower than 52 DIP) |
| `Navigation` | Native resizable region; double-click reset width 220 DIP (recommended initial width 220 DIP) |
| `Conversation` | Remaining conversation surface |
| `Cards` | Floating inside `Conversation`, 16 DIP from top/right, up to 224 DIP wide and capped at 90% of `Conversation` width |
| `Tool` | Native resizable business region; double-click reset width 320 DIP (recommended initial width 320 DIP) |
| `ToolSwitch` | 44 DIP header, aligned right, reachable with `Tool` closed |

Example imports for this page:

```go
import (
    "github.com/mira-lake/mila-ui/ui/split"
)
```

```go
// Initialize NavigationWidth = 220 and ToolWidth = 320 on the window model.
c.Key("shell-layout")
split.ShellLayout(c, split.ShellLayoutOptions{
    Width: availableWidth,
    NavigationWidth: &model.NavigationWidth, ToolWidth: &model.ToolWidth,
    NavigationClosed: model.NavigationClosed, ToolClosed: model.ToolClosed,
    CardsClosed: model.CardsClosed, Pane: model.Pane,
}, split.ShellLayoutSlots{
    NavigationRail: buildNavigationRail, Navigation: buildNavigation,
    Conversation: buildConversation, Cards: buildCards,
    Tool: buildTool, ToolSwitch: buildToolSwitch,
}).Grow(1).MinHeight(0)
```

Supply actual bounded container width, excluding surrounding padding. Retain
finite `NavigationWidth` and `ToolWidth` pointers on the window model,
initialized at least to the theme's native minimum (220 DIP and 320 DIP are the
recommended initial values and double-click reset widths). When a width pointer
is `nil` or holds a non-finite or sub-minimum value, layout width falls back to
the theme's native minimum (40 DIP with the Mila theme); a `nil` pointer also
skips mounting that native divider. The zero `WorkbenchPane` is `WorkbenchAll`,
the default three-pane presentation (`Navigation`, `Conversation`, `Tool`).
Choose `WorkbenchNavigation`, `WorkbenchConversation` or `WorkbenchTool`
explicitly when there is insufficient room for all three. The layout does not
adopt a product-wide responsive breakpoint. Its gallery consumer uses 760 DIP,
keeps `NavigationRail` and `ToolSwitch` reachable and initially hides `Cards`
in this compact presentation.

`NavigationRail` and `ToolSwitch` remain in place in every presentation.
`Cards` is an absolute child over `Conversation`: showing/hiding it does not
change `Conversation`'s bounds. It has no background, scrolling, content or
drag behavior of its own; build appropriately bounded cards in that slot. Its
height is capped at 80% of `Conversation`, and both dimensions also respect the
space remaining after the inset. A host may supply its own scrolling card stack.
Surface appearance and all labels/content belong to the caller.

`Navigation` and `Tool` reuse `WorkbenchLayout` and native MyGo `Split`.
Drag/capture, Tab focus, arrow keys and double-click reset use the native
controls. Toggling `NavigationClosed` or `ToolClosed` in `WorkbenchAll`
animates `Navigation` and `Tool` using the shared `motion.PanelRevealState`
push reveal cadence while preserving each slot's keyed parent, drafts and
native undo history. While a pane is sliding, any mounted native `Split`
(present when visible, draggable, and backed by a non-nil width pointer) draws
at opacity `0` so its disabled watcher and keyboard focusability remain intact,
while the sliding gap paints a 1 DIP divider that lowers opacity to
`dividerColor.Alpha(frame.Opacity)` only while that pane's reveal `frame.Active`
and `frame.Opacity < 1`; if a visible native divider rail holds keyboard focus
(`FocusWithin`), reveal animations settle immediately to preserve native
divider focus. Container resizes, single-pane switches, active divider edits,
and `ReduceMotion` (instance or system) also settle immediately. Closing a rail
or switching to a single pane ends that rail's active drag. Widths are
window-owned user preferences. The layout keeps them through compression,
close/reopen, tool selection and single-pane presentation. With both side panes
visible, `Navigation` reserves room for `Tool`'s native minimum and divider.
Native minimum is 40 DIP with the Mila theme. `NavigationRail`, `Navigation`,
`Conversation`, and `Tool` keep their physical positions in an RTL host. Keep
recovery controls in `NavigationRail` and `ToolSwitch` outside the resizable
regions.

Each slot keeps the same keyed parent even while hidden. Callbacks run every
build and must not perform I/O. Keep object/window identity, focus policy,
execution, authoritative data, selection and persistence in the consuming host.
`ToolSwitch` only supplies a control slot: this skeleton does not define
business menus, retarget a session or decide which tool follows a session
change.

Find `ShellLayout-01` (`shell-layout`) in **Layout, Overlays & Settings → Workbench Layout**. The example contains region
identifiers and layout controls only. It does not implement an application.

On the detail page, **Original-size preview** opens the same live layout at
the available window width, below a 44 DIP return bar. At 760 DIP or wider,
the Gallery shows the three panes by default. Below 760 DIP it uses the
existing single-pane controls. The viewport readout reports the window
dimensions in DIP. **Back to details** or Escape restores the detail's scroll
and focuses the preview button. Pane widths, visibility and the selected tool
carry between the two views.

[Implementation](../../ui/split)
