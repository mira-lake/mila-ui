# Action cluster

`actioncluster.Cluster` renders a circular trigger button that expands a
floating cluster of secondary icon actions with continuous liquid metaball
adhesion across Light, Dark, and OLED Pure Black appearances.

Callers retain the `open *bool` state and own all side effects through
`Item.OnAction` or `Options.OnSelect`. Opening floats above surrounding content
without shifting layout and dismisses on `Escape`, outside clicks, anchor loss,
or item activation unless `Item.KeepOpen` is set.

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `ActionCluster-01` | Liquid Fan Cluster | Symmetric fan, 90-degree corner quadrant, or straight-line expansion with optional single-key shortcut badges and hover dwell |
| `ActionCluster-02` | Bottom-Right Corner Cluster | Anchored workspace corner cluster using `LayoutCornerTopLeft` and `LayoutAuto` edge clamping |
| `ActionCluster-03` | Corner Stack & Guard Cluster | Compact vertical action stack with `KeepOpen`, `Active` toggles, and semantic `Status` dots |

## Usage

Key each `Cluster` when sibling order can change and pass stable item IDs and
labels:

```go
package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/icons"
)

type quickModel struct {
	Open bool
	Last string
}

func (m *quickModel) View(c *ui.Context) {
	items := []actioncluster.Item{
		{ID: "note", Label: "Quick note", Icon: icons.StickyNote(), Shortcut: "1"},
		{ID: "term", Label: "Open terminal", Icon: icons.Terminal(), Shortcut: "2"},
		{ID: "task", Label: "New task", Icon: icons.ListPlus(), Shortcut: "3"},
	}
	actioncluster.Cluster(c.Key("quick-actions"), &m.Open, items, actioncluster.Options{
		Label:    "Quick actions",
		Layout:   actioncluster.LayoutCornerTopLeft,
		OnSelect: func(id string) { m.Last = id },
	})
}
```

## Options and contracts

- **Open state (`open *bool`)**: When `open` is `nil`, `Cluster` renders nothing
  and returns a zero `ui.Element`. Otherwise the caller retains `open` across
  builds.
- **Labels and localization**: When `Label` or `CloseLabel` is empty or
  whitespace-only, `Cluster` resolves localized accessible/tooltip defaults:
  Chinese locales (`zh*`) use the Chinese catalog, other locales prefer any
  host-registered `mila.*` catalog override matching `c.Locale()`, and
  unmatched locales fall back to English.
- **Trigger glyphs (`Icon` / `CloseIcon`)**: When both `Icon` and `CloseIcon`
  are `nil`, the built-in vector `+` smoothly rotates 45 degrees into `×`. When
  only one side is supplied, the omitted side keeps the built-in `+` or `×` and
  cross-fades with rotation between states. Items with a `nil` `Icon` draw a
  minimal fallback dot.
- **Layouts**: `LayoutAuto` chooses a safe fan or 90-degree corner quadrant
  from the trigger's current viewport position. Explicit layouts include
  `LayoutFanUp` / `LayoutFanDown` / `LayoutFanLeft` / `LayoutFanRight`,
  `LayoutCornerTopLeft` / `LayoutCornerTopRight` / `LayoutCornerBottomLeft` /
  `LayoutCornerBottomRight`, and `LayoutLineUp` / `LayoutLineDown` /
  `LayoutLineLeft` / `LayoutLineRight`.
- **Sizes and `Orbit`**: `SizeSmall`, `SizeMedium` (default), and `SizeLarge`
  scale trigger and item diameters. Positive finite `Orbit` overrides radial
  spacing for fan and corner layouts (including `LayoutAuto` when it resolves
  to a fan or corner), expanding automatically when needed to avoid overlap;
  straight-line layouts (`LayoutLine*`) ignore `Orbit` and space circles
  sequentially from `Size`.
- **Hover and click interaction (`HoverOpen`)**: When `HoverOpen` is true and
  hover input is available (`c.Preferences().Hover()`), dwelling on the trigger
  sets `*open = true` without a click-blocking backdrop and retracts (`*open =
  false`) after a short grace period once the pointer leaves the trigger and
  item corridor. Clicking the trigger or opening via keyboard toggles `*open`
  explicitly (clearing hover-open mode so outside clicks dismiss it), and
  closing explicitly suppresses immediate hover re-opening until the pointer
  leaves the trigger.
- **Appearance**: Non-nil `Appearance` overrides theme tokens only when
  `Appearance.Theme` matches the window theme `c.Theme()`; otherwise tokens
  resolve from `c.Theme()`.
- **Per-item state and shortcuts**: `Shortcut` accepts an unmodified single
  ASCII letter or digit after trimming whitespace, folding letters to uppercase
  for both key binding and badge text. Disabled items are skipped without
  claiming a key, duplicate keys are ignored after the first enabled item
  claims them (no binding or badge), and expanded single-key shortcuts are
  suppressed whenever `c.FocusTakesText()` is true so text inputs are never
  hijacked. `Active` highlights toggled items; `Status` (`StatusSuccess`,
  `StatusInfo`, `StatusWarning`, `StatusDanger`) with optional `Pulse` renders
  a semantic rim indicator; `Danger` applies destructive styling; `Disabled`
  skips keyboard traversal.
- **Activation order and `KeepOpen`**: When an enabled item is activated with
  `KeepOpen: false`, `Cluster` writes `*open = false` first (and queues focus
  return to the trigger), then invokes `Options.OnSelect(item.ID)`, and finally
  invokes `Item.OnAction()`. If a callback synchronously sets `*open = true`,
  the queued focus return is cancelled. Setting `KeepOpen: true` leaves `*open`
  unchanged.
- **Motion and availability**: `ReduceMotion` (or system reduced-motion) snaps
  open and close immediately. Disabled triggers, hidden windows, or scrolled-off
  anchors close the cluster immediately.
