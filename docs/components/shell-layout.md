# Workbench shell layout

`ShellLayout` is a reusable multi-region workbench shell. It supplies six stable
content slots without constructing application navigation, conversations,
projects, task cards or business panels. New product surfaces can adopt these
slots incrementally. It is a layout skeleton, not an application layout policy;
hosts choose their own content, breakpoints and widths.

| Slot | Geometry |
| --- | --- |
| `NavigationRail` | Up to 52 DIP wide rail (`RailWidth`, default `52`), full height (shrinks to `min(RailWidth, width)` when container width is narrower) |
| `Navigation` | Resizable full-height region (`Top=0` in `WorkbenchAll`, beneath `ToolSwitch` in single-pane `WorkbenchNavigation`); default reset width `260` DIP (`NavigationReset`) |
| `Conversation` | Remaining main workspace surface beneath `ToolSwitch` |
| `Cards` | Floating inside `Conversation`, 16 DIP from top/right, up to `CardsMaxWidth` (default `280` DIP) and capped at 90% of `Conversation` width |
| `Tool` | Resizable right tool pane beneath `ToolSwitch`; default reset width `340` DIP (`ToolReset`) |
| `ToolSwitch` | Right-wing top header strip (`HeaderHeight`, default `38` DIP) spanning above `Conversation` and `Tool` (or full workspace in single-pane mode), reachable even when `Tool` is closed |

Example imports for this page:

```go
import (
    "github.com/mira-lake/mila-ui/ui/split"
)
```

```go
// Initialize NavigationWidth = 260 and ToolWidth = 340 on the window model.
c.Key("shell-layout")
split.ShellLayout(c, split.ShellLayoutOptions{
    Width: availableWidth,
    NavigationWidth: &model.NavigationWidth, ToolWidth: &model.ToolWidth,
    DragCollapse: model.DragCollapse,
    OnNavigationCollapse: func() { model.NavigationClosed = true },
    OnToolCollapse: func() { model.ToolClosed = true },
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
initialized at least to their configured minimum (`260` DIP and `340` DIP are the
recommended initial values and default double-click reset widths). When a width
pointer is `nil` or holds a non-finite or sub-minimum value, layout width falls
back to the configured minimum (or `40` DIP with the Mila theme when
unconstrained); a `nil` pointer also skips mounting that divider. Optional
`NavigationMin`/`NavigationMax`/`NavigationMaxRatio`,
`ToolMin`/`ToolMax`/`ToolMaxRatio`, and `ConversationMin` add desktop pane
clamps and narrow-window compression without mutating caller-saved widths, and
opt-in `DragCollapse` collapses a pane when dragged past its threshold and
released. The zero `WorkbenchPane` is `WorkbenchAll`, the default three-pane
presentation (`Navigation`, `Conversation`, `Tool`). Choose
`WorkbenchNavigation`, `WorkbenchConversation` or `WorkbenchTool` explicitly
when there is insufficient room for all three. The layout does not adopt a
product-wide responsive breakpoint. Its gallery consumer uses 760 DIP, keeps
`NavigationRail` and `ToolSwitch` reachable and initially hides `Cards` in this
compact presentation.

`NavigationRail` and `ToolSwitch` remain in place in every presentation.
`Cards` is an absolute child over `Conversation`: showing/hiding it does not
change `Conversation`'s bounds. It has no background, scrolling, content or
drag behavior of its own; build appropriately bounded cards in that slot. Its
height is capped at 80% of `Conversation`, and both dimensions also respect the
space remaining after the inset. A host may supply its own scrolling card stack.
Surface appearance and all labels/content belong to the caller.

`Navigation` and `Tool` use flush-seam 1 DIP dividers with 9 DIP hit targets,
sharing reveal and clamp logic with `WorkbenchLayout`. Drag/capture, Tab focus,
arrow keys and double-click reset work natively on each divider (`RoleSplitter`).
Toggling `NavigationClosed` or `ToolClosed` in `WorkbenchAll` animates
`Navigation` and `Tool` using the shared `motion.PanelRevealState` push reveal
cadence while preserving each slot's keyed parent, drafts and native undo
history. While a pane is sliding, its flush-seam divider hides its visual stroke
while keeping its disabled watcher and keyboard focusability intact, and the
sliding gap paints a 1 DIP hairline that lowers opacity to
`seamColor.Alpha(frame.Opacity)` only while `frame.Active` and
`frame.Opacity < 1`; if a visible divider holds keyboard focus (`FocusWithin`),
reveal animations settle immediately to preserve focus. Container resizes,
single-pane switches, active divider edits, and `ReduceMotion` (instance or
system) also settle immediately. Closing a rail or switching to a single pane
ends that rail's active drag. Widths are window-owned user preferences. The
layout keeps them through compression, close/reopen, tool selection and
single-pane presentation. With both side panes visible, `Navigation` reserves
room for `Tool`'s minimum and divider. Native minimum is 40 DIP with the Mila
theme. `NavigationRail`, `Navigation`, `Conversation`, and `Tool` keep their
physical positions in an RTL host. Keep recovery controls in `NavigationRail`
and `ToolSwitch` outside the resizable regions.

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
