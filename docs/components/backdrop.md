# Interactive backdrops

`backdrop.Hexagon` wraps a clipped container and paints a calm pointy-top
hexagonal honeycomb pattern behind caller-provided content. It is built for
empty workspaces, new-session welcome surfaces, and quiet landing panes where
the host mounts the backdrop at rest and omits it once active content replaces
the empty view.

Example imports for this page:

```go
import (
    "github.com/mira-lake/mila-ui/ui/backdrop"
)
```

```go
// Mount backdrop.Hexagon only while the empty welcome surface is visible.
c.Key("welcome-backdrop")
backdrop.Hexagon(c, backdrop.HexagonOptions{
    CellSize: 72,
    CellGap:  3,
}, func() {
    welcomeContent(c)
}).Grow(1).MinHeight(0)
```

`Hexagon` returns the clipped container element so the caller can chain layout
sizing such as `.Grow(1).MinHeight(0)` or `.Height(360)`. Passing `nil` for
`body` renders a standalone interactive backdrop box.

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `Backdrop-01` | Hexagon Backdrop | Adjust cell size, gap, soft perimeter falloff, and reduced motion on a live honeycomb canvas |

## Interaction and motion contract

- **Zero idle frames**: At rest—and once any previously lit trail cells finish fading while the pointer rests on a single hexagon—the backdrop schedules zero animation frames.
- **Single-cell lighting and dual-speed trail**: Moving a hover-capable pointer across open backdrop space and normal foreground controls immediately lights the hexagon directly under the pointer—both its soft interior fill and crisp inner rim—then fades the interior first (~45% of `FadeDuration`) while the outer rim lingers across the full `FadeDuration` (default `1s`, clamped to `[150ms, 4s]`).
- **Foreground preservation**: The honeycomb paints underneath `body` without intercepting clicks, typing, touch scrolling, or focus inside foreground controls. Descendants that attach their own raw `HandleInput` own pointer motion inside their bounds and release the backdrop's prior cell to fade cleanly; place custom raw-input controls inside `body` rather than wrapping `Hexagon` in an ancestor raw `HandleInput` handler.
- **Touch safety**: Touch taps, native touch points, and finger drags clear hover lighting immediately so cells never remain stuck in a lit state after release.
- **Reduced motion**: Setting `HexagonOptions.ReduceMotion`, window policy reduced motion, or system reduced motion suppresses hover lighting and trail transitions, leaving a static resting honeycomb.

## Geometry, appearance, and perimeter falloff

`CellSize` (default `72` DIP, clamped `[28, 160]`) and `CellGap` (default `3` DIP, clamped `[1, 16]`) together define the horizontal center-to-center lattice pitch (`CellSize + CellGap`). Adjacent tiles meet along one shared seam of width `clamp(0.75 * CellGap, 1, 8)` DIPs, with each tile inset flush against that seam.

Resting tile interiors remain transparent over the parent surface and meet
along single shared neutral seams derived exclusively from `theme.TokensOf(c)`
across Moon Light, Moon Dark, and OLED Pure Black (including High Contrast
variants), preserving true `#000000` resting depth on OLED displays.

By default, cells fade softly into the parent surface near the container edges
so the grid blends cleanly beside sidebars and headers. Set `NoEdgeFade: true`
to paint resting cells at full intensity up to the clipped bounds.

## Identity and state ownership

`backdrop.Hexagon` keeps only transient pointer trail state scoped to the
container element; there is no public state struct or `Close()` method. Key the
call with `c.Key(...)` when sibling order can change. Updating `CellSize` or
`CellGap` clears any in-flight trail cells so fading highlights never linger at
stale coordinates.

[Implementation](../../ui/backdrop)
