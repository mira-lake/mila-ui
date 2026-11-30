# Workbench shell layout

`ShellLayout` is a reusable multi-region workbench shell. It supplies six stable
content slots without constructing application navigation, conversations,
projects, task cards or business panels. New product surfaces can adopt these
slots incrementally. It is a layout skeleton, not an application layout policy;
hosts choose their own content, breakpoints and widths.

| Slot | Region | Geometry |
| --- | --- | --- |
| NavigationRail | A1 | Fixed 52 DIP rail, full height |
| Navigation | A2 | Native resizable region, initial/reset width 220 DIP |
| Conversation | B1 | Remaining conversation surface |
| Cards | B2 | Floating inside B1, 16 DIP from top/right, up to 224 DIP wide and capped at 90% of B1 |
| Tool | C1 | Native resizable business region, initial/reset width 320 DIP |
| ToolSwitch | C2 | 44 DIP header, aligned right, reachable with C1 closed |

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
    NavigationRail: buildA1, Navigation: buildA2,
    Conversation: buildB1, Cards: buildB2,
    Tool: buildC1, ToolSwitch: buildC2,
}).Grow(1).MinHeight(0)
```

Supply actual bounded container width, excluding surrounding padding. Both width
pointers are required, finite and initialized at least to the theme's native
minimum. The zero `WorkbenchPane` is `WorkbenchAll`, the default ABC presentation.
Choose `WorkbenchNavigation`, `WorkbenchConversation` or `WorkbenchTool`
explicitly when there is insufficient room for all three. The layout does not
adopt a product-wide responsive breakpoint. Its gallery consumer uses 760 DIP,
keeps A1/C2 reachable and initially hides B2 in this compact presentation.

A1 and C2 remain in place in every presentation. B2 is an absolute child over
B1: showing/hiding it does not change B1's bounds. It has no background, scrolling,
content or drag behavior of its own; build appropriately bounded cards in that
slot. Its height is capped at 80% of B1, and both dimensions also respect the
space remaining after the inset. A host may supply its own scrolling card stack.
Surface appearance and all labels/content belong to the caller.

A2/C1 reuse `WorkbenchLayout` and native MyGo `Split`. Drag/capture, Tab focus,
arrow keys and double-click reset use the native controls. Toggling
`NavigationClosed` or `ToolClosed` in `WorkbenchAll` animates A2 and C1 using
the shared `motion.PanelRevealState` push reveal cadence while preserving each
slot's keyed parent, drafts and native undo history. While a pane is sliding,
the native `Split` draws at opacity `0` so its disabled watcher and keyboard
focusability remain intact while the sliding gap paints a translucent divider
(`dividerColor.Alpha(frame.Opacity)`); if a visible native divider rail holds
keyboard focus (`FocusWithin`), reveal animations settle immediately to preserve
native divider focus. Container resizes, single-pane switches, active divider
edits, and `ReduceMotion` (instance or system) also settle immediately. Closing
a rail or switching to a single pane ends that rail's active drag. Widths are
window-owned user preferences. The layout keeps them through compression,
close/reopen, tool selection and single-pane presentation. With both rails
visible, A2 reserves room for C1's native minimum and divider. Native minimum is
40 DIP with the Mila theme. A1/A2/B1/C1 keep their physical positions in an RTL
host. Keep recovery controls in A1/C2 outside the resizable regions.

Each slot keeps the same keyed parent even while hidden. Callbacks run every
build and must not perform I/O. Keep object/window identity, focus policy,
execution, authoritative data, selection and persistence in the consuming host.
C2 only supplies a control slot: this skeleton does not define business menus,
retarget a session or decide which tool follows a session change.

Find `ShellLayout-01` (`shell-layout`) in Workbench & Scenarios → Workbench Layout. The example contains region
identifiers and layout controls only. It does not implement an application.

On the detail page, **Original-size preview** opens the same live layout at
the available window width, below a 44 DIP return bar. At 760 DIP or wider,
the Gallery shows the three panes by default. Below 760 DIP it uses the
existing single-pane controls. The viewport readout reports the window
dimensions in DIP. **Back to details** or Escape restores the detail's scroll
and focuses the preview button. Pane widths, visibility and the selected tool
carry between the two views.

[Implementation](../../ui/split)
