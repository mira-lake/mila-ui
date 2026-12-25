# Workbench shell layout

`ShellLayout` is a reusable multi-region workbench shell. It supplies an
optional full-width top `TitleBar` slot plus six body slots without constructing
application navigation, conversations, projects, task cards or business panels.
New product surfaces can adopt these slots incrementally across Windows, macOS,
and Web hosts. It is a layout skeleton, not an application layout policy; hosts
choose their own content, breakpoints and widths.

| Slot | Geometry |
| --- | --- |
| `TitleBar` | Optional full-width top window/system bar (`TitleBarHeight`, default `34` DIP) above all four columns. Leave `nil` on web hosts so all four columns start at `Top=0`. |
| `NavigationRail` | Fixed rail (`RailWidth`, default `52`), full body height beneath `TitleBar` (shrinks to `min(RailWidth, width)` when container width is narrower) |
| `Navigation` | Resizable region (`Top=0` beneath `TitleBar` in `WorkbenchAll`, beneath `ToolSwitch` in single-pane `WorkbenchNavigation`); default reset width `280` DIP (`NavigationReset`) |
| `Conversation` | Remaining main workspace surface beneath `TitleBar` (and beneath `ToolSwitch` when supplied) |
| `Cards` | Floating inside `Conversation`, `CardsTopInset` (default `16` DIP) from top and `16` DIP from right, up to `CardsMaxWidth` (default `280` DIP) and capped at 90% of `Conversation` width |
| `Tool` | Resizable right tool pane beneath `TitleBar` (and beneath `ToolSwitch` when supplied); default reset width `340` DIP (`ToolReset`) |
| `ToolSwitch` | Optional right-wing header strip (`HeaderHeight`, default `38` DIP) spanning above `Conversation` and `Tool` (or full workspace in single-pane mode). Leave `nil` when `Conversation` and `Tool` render their own aligned headers/tabs. |

Example imports for this page:

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/split"
)
```

```go
// Leave Width zero to fill the container automatically.
split.ShellLayout(split.ShellLayoutOptions{
	NavigationWidth:      model.NavigationWidth,
	ToolWidth:            model.ToolWidth,
	DragCollapse:         model.DragCollapse.Get,
	OnNavigationCollapse: func() { model.NavigationClosed.Set(true) },
	OnToolCollapse:       func() { model.ToolClosed.Set(true) },
	NavigationClosed:     model.NavigationClosed.Get,
	ToolClosed:           model.ToolClosed.Get,
	CardsClosed:          model.CardsClosed.Get,
	Pane:                 model.Pane.Get,
}, split.ShellLayoutSlots{
	NavigationRail: buildNavigationRail, Navigation: buildNavigation,
	Conversation: buildConversation, Cards: buildCards,
	Tool: buildTool, ToolSwitch: buildToolSwitch,
}).Style(s.Grow(1), s.MinHeight(0))
```

Keep the collapse and visibility flags as boolean signals and initialize
`Pane` with `ui.NewSignal(split.WorkbenchAll)`. Leave `Width` zero to adapt
to the container width automatically, or pass a positive DIP value for a fixed
nested shell width.
Retain `NavigationWidth` and `ToolWidth` as `*ui.Signal[float32]` on the window model,
initialized at least to their configured minimum (`280` DIP and `340` DIP are the
recommended initial values and default double-click reset widths). When a width
signal is `nil` or holds a non-finite or sub-minimum value, layout width falls
back to the configured minimum (or `40` DIP with the Mila theme when
unconstrained); a `nil` signal also omits that divider.
Alternatively, pass a `Prefs` signal of type `*ui.Signal[split.ShellLayoutPrefs]`
to store widths and closed flags together. In this mode zero widths use the
reset defaults. Use `OnPrefsChange` for resize commits and drag-collapse. Optional
`NavigationMin`/`NavigationMax`/`NavigationMaxRatio`,
`ToolMin`/`ToolMax`/`ToolMaxRatio`, and `ConversationMin` add desktop pane
clamps and narrow-window compression without mutating caller-saved widths, and
opt-in `DragCollapse` collapses a pane when dragged past `NavigationCollapseThreshold`
or `ToolCollapseThreshold` (in DIPs; `<= 0` uses the built-in threshold) and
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

`Navigation` and `Tool` use flush-seam 1 DIP dividers with 9 DIP hit targets
and shared reveal and clamp logic. Drag/capture, Tab focus,
arrow keys and double-click reset work natively on each divider (`RoleSplitter`).
Toggling `NavigationClosed` or `ToolClosed` in `WorkbenchAll` animates
`Navigation` and `Tool` using the shared `motion.NewPanelReveal` push reveal
cadence while preserving each mounted slot, drafts and native undo
history. While a pane is sliding, its flush-seam divider hides its visual stroke
while keeping its disabled watcher and keyboard focusability intact, and the
sliding gap paints a 1 DIP hairline that lowers opacity to
`seamColor.Alpha(frame.Opacity)` only while `frame.Active` and
`frame.Opacity < 1`; if a visible divider holds keyboard focus (`FocusWithin`),
reveal animations settle immediately to preserve focus. Container resizes,
single-pane switches, active divider edits, and reduced motion
(`theme.WithReducedMotion`, `motion.Adopt`, or system reduced motion) also
settle immediately. Closing a rail or switching to a single pane
ends that rail's active drag. Widths are window-owned user preferences. The
layout keeps them through compression, close/reopen, tool selection and
single-pane presentation. With both side panes visible, `Navigation` reserves
room for `Tool`'s minimum and divider. Native minimum is 40 DIP with the Mila
theme. `NavigationRail`, `Navigation`, `Conversation`, and `Tool` keep their
physical positions in an RTL host. Keep recovery controls in `NavigationRail`
and `ToolSwitch` outside the resizable regions.

The five body slots (`NavigationRail`, `Navigation`, `Conversation`, `Cards`, and
`Tool`) stay mounted while hidden and across changes to the optional bars.
Their builders run at mount. Bind changing content to signals inside each
slot. Non-nil `TitleBar` and `ToolSwitch` slots mount by default.
`HideTitleBar` and `HideToolSwitch` (`prop.Bool`) hide or show them reactively
while preserving all body slot identities. Keep all
callbacks free of I/O. Keep object/window identity, focus policy,
execution, authoritative data, selection and persistence in the consuming host.
`ToolSwitch` only supplies a control slot: this skeleton does not define
business menus, retarget a session or decide which tool follows a session
change.

Find `ShellLayout-01` (`Windows`, `shell-layout`), `ShellLayout-02` (`Mac`,
`shell-layout-mac`), and `ShellLayout-03` (`Web`, `shell-layout-web`) in
**Layout, Overlays & Settings → Workbench Layout**. Each form demonstrates the
same `split.ShellLayout` skeleton configured for its target host chrome without
implementing an application.

On the detail page, **Original-size preview** opens the same live layout at
the available window width, below a 44 DIP return bar. At 760 DIP or wider,
the Gallery shows the three panes by default. Below 760 DIP it uses the
existing single-pane controls. The viewport readout reports the window
dimensions in DIP. **Back to details** or Escape restores the detail's scroll
and focuses the preview button. Pane widths, visibility and the selected tool
carry between the two views.

[Implementation](../../ui/split)
