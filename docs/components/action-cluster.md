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

- **Layouts**: `LayoutAuto` chooses a safe fan or 90-degree corner quadrant
  from the trigger's current viewport position. Explicit layouts include
  `LayoutFanUp` / `LayoutFanDown` / `LayoutFanLeft` / `LayoutFanRight`,
  `LayoutCornerTopLeft` / `LayoutCornerTopRight` / `LayoutCornerBottomLeft` /
  `LayoutCornerBottomRight`, and `LayoutLineUp` / `LayoutLineDown` /
  `LayoutLineLeft` / `LayoutLineRight`.
- **Sizes and orbit**: `SizeSmall`, `SizeMedium` (default), and `SizeLarge`
  scale trigger and item diameters; positive `Orbit` overrides radial spacing.
- **Per-item state**: `Shortcut` binds an unmodified single alphanumeric key
  while expanded and renders a corner badge; `Active` highlights toggled items;
  `Status` (`StatusSuccess`, `StatusInfo`, `StatusWarning`, `StatusDanger`) with
  optional `Pulse` renders a semantic rim indicator; `KeepOpen` keeps the
  cluster expanded after activation; `Danger` applies destructive styling;
  `Disabled` skips keyboard traversal.
- **Motion and availability**: `ReduceMotion` (or system reduced-motion) snaps
  open and close immediately. Disabled triggers, hidden windows, or scrolled-off
  anchors close the cluster immediately.
