# Action cluster

`actioncluster.Cluster` renders a circular trigger button that expands a
floating cluster of secondary icon actions with continuous liquid metaball
adhesion across Light, Dark, and OLED Pure Black appearances.

Callers own the `open` signal and handle actions through
`Item.OnAction` or `Options.OnSelect`. The cluster floats above surrounding
content without shifting layout. Escape, outside clicks and anchor loss dismiss
it. Activating an item also dismisses it unless `Item.KeepOpen` is set.

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `ActionCluster-01` | Liquid Fan Cluster | Symmetric fan, 90-degree corner quadrant, or straight-line expansion with optional single-key shortcut badges and hover dwell |
| `ActionCluster-02` | Bottom-Right Corner Cluster | Anchored workspace corner cluster using `LayoutCornerTopLeft` and `LayoutAuto` edge clamping |
| `ActionCluster-03` | Vertical Action Cluster | Compact vertical action stack with `KeepOpen`, `Active` toggles, and semantic `Status` dots |

## Usage

Mount `Cluster` once with a Boolean signal and give each item a stable, unique
ID and an accessible label. In this example, open the bottom-right trigger
and click an action or press `1`, `2` or `3` to update the last action shown.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func quickActions() {
	open := ui.NewSignal(false)
	last := ui.NewSignal("none")
	items := []actioncluster.Item{
		{ID: "note", Label: "Quick note", Icon: icons.StickyNote(), Shortcut: "1"},
		{ID: "term", Label: "Open terminal", Icon: icons.Terminal(), Shortcut: "2"},
		{ID: "task", Label: "New task", Icon: icons.ListPlus(), Shortcut: "3"},
	}
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Padding(theme.SpaceSection),
		s.Align(s.End), s.Justify(s.SpaceBetween),
	).Children(func() {
		ui.Textf("Last action: %s", last).Role(ui.RoleStatus)
		actioncluster.Cluster(open, items, actioncluster.Options{
			Label:    prop.Str("Quick actions"),
			Layout:   actioncluster.LayoutCornerTopLeft,
			OnSelect: last.Set,
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Quick actions",
			Width:   480,
			Height:  360,
			Content: ui.View(quickActions),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## Options and contracts

### Open state

Pass a `*ui.Signal[bool]` and call `open.Set(true)` or
`open.Set(false)` to control expansion. `Cluster` returns the trigger element.
A nil signal renders nothing and returns a zero `ui.Element`.

### Live updates

Pass a slice for fixed items. For changing items, pass a
function returning `[]actioncluster.Item` that reads signals, or a list
signal created with `ui.NewSignalFunc`. For live labels or glyphs, pass reactive
readers directly to `Label`, `CloseLabel`, `Icon`, or `CloseIcon`, and chain
native `.Disabled(...)` on the returned trigger element. Wrap structural
`Layout` or `Size` changes in `ui.DynamicOn`. If a list
of clusters can reorder, use `ui.For` with a stable key for each cluster.

### Labels and localization

An empty or whitespace-only `Label` or
`CloseLabel` selects a localized accessible name and tooltip. Chinese
locales use the Chinese catalog. Other locales prefer matching
host-registered `mila.*` messages and fall back to English.

### Trigger glyphs (`Icon` / `CloseIcon`)

When both `Icon` and `CloseIcon`
are `nil`, the built-in vector `+` smoothly rotates 45 degrees into `×`. When
only one side is supplied, the omitted side keeps the built-in `+` or `×` and
cross-fades with rotation between states. Items with a `nil` `Icon` draw a
minimal fallback dot.

### Layouts

`LayoutAuto` chooses a safe fan or 90-degree corner quadrant
from the trigger's current viewport position. Explicit layouts include
`LayoutFanUp` / `LayoutFanDown` / `LayoutFanLeft` / `LayoutFanRight`,
`LayoutCornerTopLeft` / `LayoutCornerTopRight` / `LayoutCornerBottomLeft` /
`LayoutCornerBottomRight`, and `LayoutLineUp` / `LayoutLineDown` /
`LayoutLineLeft` / `LayoutLineRight`. The floating close button stays centered
on the trigger when a parent scales or translates it.

In a narrow viewport, the cluster can stagger actions along opposite edges
when a single row or column runs out of room. On long strips, placement
starts at the edge nearer the trigger and favors the expansion direction
when the trigger is centered. Only actions that fit clear of
the trigger and one another are available.

### Sizes and `Orbit`

`SizeSmall`, `SizeMedium` (default), and `SizeLarge`
scale trigger and item diameters. Positive finite `Orbit` overrides radial
spacing for fan and corner layouts (including `LayoutAuto` when it resolves
to a fan or corner), expanding automatically when needed to avoid overlap.
Straight-line layouts (`LayoutLine*`) ignore `Orbit` and space circles
sequentially from `Size`.

### Hover and click interaction (`HoverOpen`)

When `HoverOpen` is true and
hover input is available, dwelling on the trigger calls `open.Set(true)`
without a click-blocking backdrop. Leaving the trigger and item corridor
starts a short grace period before the cluster calls `open.Set(false)`.
An explicit click or keyboard toggle clears hover mode. Outside clicks then
dismiss the cluster. Closing it explicitly suppresses hover reopening until
the pointer leaves the trigger. During expansion a pointer press can activate
an item only where its visible circle overlaps its final button and its glyph
has started to appear. A press on empty space stays outside the item even
if the circle arrives before release.

### Appearance

The cluster and its floating items inherit the appearance set by
`theme.Adopt`, `theme.AdoptAppearance` or `theme.WithAppearance`.

### Per-item state and shortcuts

`Shortcut` accepts an unmodified single
ASCII letter or digit after trimming whitespace, folding letters to uppercase
for both key binding and badge text. Only the first enabled item
claiming a key receives the binding and badge. Shortcuts are active while
expanded and yield to text entry. Keyboard navigation skips disabled items.
In straight lines the arrow keys along the line follow visual order, including
when the layout flips near a window edge. `Active` highlights toggled items.
Assistive technology treats an item with
`KeepOpen` or `Active` as a checkable menu item. Only `Active` sets its checked state.
`Status` (`StatusSuccess`, `StatusInfo`,
`StatusWarning`, `StatusDanger`) with optional `Pulse` renders a semantic rim
indicator at the lower trailing edge, clear of the shortcut badge. Unknown
status values draw no indicator and request no pulse frames.
`Danger` applies destructive styling.

### Activation order and `KeepOpen`

When an enabled item is activated with
`KeepOpen: false`, `Cluster` calls `open.Set(false)` first (and queues focus
return to the trigger), then invokes `Options.OnSelect(item.ID)`, and finally
invokes `Item.OnAction()`. If a callback synchronously reopens the cluster or
moves focus to another control, the cluster cancels the queued focus return.
Setting `KeepOpen: true` leaves `open` unchanged.

### Motion and availability

Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or system
reduced-motion) snaps open and close immediately. Disabled triggers
(`.Disabled(...)` or a disabled ancestor), hidden windows, or scrolled-off
anchors close the cluster immediately.
