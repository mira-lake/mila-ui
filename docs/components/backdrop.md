# Interactive backdrops

`backdrop.Hexagon` wraps a clipped container and paints a calm pointy-top
hexagonal honeycomb pattern behind caller-provided content. It is built for
empty workspaces, new-session welcome surfaces, and quiet landing panes where
the host updates `Dismissed` (`prop.Bool`) in place to run a finite geometric exit
choreography before swapping or revealing active workspace content.

Pass a signal initialized with `ui.NewSignal(false)`. In the welcome action,
call `dismissed.Set(true)` and keep the backdrop mounted until completion.

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/backdrop"
)
```

```go
func welcome(dismissed *ui.Signal[bool], welcomeContent, onExitComplete func()) {
	backdrop.Hexagon(backdrop.HexagonOptions{
		CellSize:        72,
		CellGap:         3,
		Dismissed:       dismissed.Get,
		ExitStyle:       backdrop.HexagonExitZoomFade,
		OnExitComplete:  onExitComplete,
	}, welcomeContent).Style(s.Grow(1), s.MinHeight(0))
}
```

`Hexagon` returns the clipped container element so the caller can chain layout
sizing such as `s.Grow(1)` with `s.MinHeight(0)` or `s.Height(360)`. Passing `nil` for
`body` renders a standalone interactive backdrop box.

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `Backdrop-01` | Hexagon Backdrop | Adjust cell size, gap, perimeter falloff, exit style (`Ripple` / `ZoomFade` / `Sweep`), and reduced motion on a live honeycomb canvas |

## Interaction, exit choreography, and motion contract

- **Zero idle frames**: At rest, once pointer trail decay finishes, and once `Dismissed` settles, the backdrop schedules zero animation frames.
- **In-place dismissal (`Dismissed`)**: Keep the `Hexagon` mounted and change `Dismissed` from false to true to play one finite exit choreography selected by `ExitStyle` (`backdrop.HexagonExitStyle`: `HexagonExitRipple` default, `HexagonExitZoomFade`, or `HexagonExitSweep`) over `ExitDuration` (default `340ms`, clamped `[120ms, 1200ms]`), then invoke `OnExitComplete` once when the backdrop is visible and enabled. For `HexagonExitRipple`, `ExitOrigin` (`func() ui.Point`) optionally supplies a normalized ripple origin in `(0, 1] x (0, 1]`, sampled without tracking at the `false -> true` `Dismissed` edge only when an exit animation actually plays (immediate exits—such as reduced motion, disabled ancestors, hidden windows, or instant mode—skip sampling); non-positive, out-of-range, or non-finite X or Y coordinates fall back independently per axis to `0.5` and `0.48`. Mounting initially with `Dismissed: prop.True` skips animation and never invokes `OnExitComplete`. Setting the dismissal signal back to `false` restores the resting honeycomb cleanly (and cancels any in-flight or pending completion notification).
- **Body mount semantics**: `body` remains mounted while the signal changes so caller controls do not silently unmount mid-exit; when settled dismissed, grid painting and pointer-trail input are skipped completely.
- **Single-cell lighting and dual-speed trail**: Moving a hover-capable pointer across exposed backdrop space immediately lights the hexagon directly under the pointer—both its soft interior fill and crisp inner rim—then fades the interior first (~45% of `FadeDuration`) while the outer rim lingers across the full `FadeDuration` (default `1s`, clamped to `[150ms, 4s]`).
- **Foreground preservation**: The honeycomb paints underneath `body` without intercepting clicks, typing, touch scrolling, or focus inside foreground controls. When a foreground control takes hover, the previous cell fades.
- **Touch safety**: Touch taps, native touch points, and finger drags clear hover lighting immediately so cells never remain stuck in a lit state after release.
- **Reduced motion & disabled ancestors**: Scoped `theme.WithReducedMotion`, window policy reduced motion (`motion.Adopt`), or system reduced motion suppresses hover lighting and settles `Dismissed` `false -> true` immediately while still firing `OnExitComplete` once. If an ancestor is disabled during dismissal, the completion notification is held until the subtree re-enables (or cancelled if `Dismissed` reverts to `false` first).

## Geometry, appearance, and perimeter falloff

`CellSize` (default `72` DIP, clamped `[28, 160]`) and `CellGap` (default `3` DIP, clamped `[1, 16]`) together define the horizontal center-to-center lattice pitch (`CellSize + CellGap`). Adjacent tiles meet along one shared seam of width `clamp(0.40 * CellGap, 1, 6)` DIPs, with each tile inset flush against that seam.

Resting tile interiors remain transparent over the parent surface and meet
along single shared neutral seams derived from the active theme at paint time
across Moon Light, Moon Dark, and OLED Pure Black (including High Contrast
variants), preserving true `#000000` resting depth on OLED displays.

By default, cells fade softly into the parent surface near the container edges
so the grid blends cleanly beside sidebars and headers. Set `NoEdgeFade: true`
to paint resting cells at full intensity up to the clipped bounds.

## Identity and state ownership

`backdrop.Hexagon` keeps transient pointer trail and dismissal phase state
scoped to the container element; there is no public state struct or `Close()`
method, and internal state cleans up automatically on unmount. Keep
`backdrop.Hexagon` mounted and drive exit/restore through reactive
`HexagonOptions.Dismissed` (`prop.Bool`) so `body` preserves descendant state;
`ExitOrigin` (`func() ui.Point`) is sampled once at the `false -> true`
`Dismissed` edge only when an exit animation actually plays (immediate exits
skip sampling, and non-positive, out-of-range, or non-finite X or Y coordinates
fall back independently per axis to `0.5` and `0.48`). Structural geometry and motion options (`CellSize`,
`CellGap`, `NoEdgeFade`, `FadeDuration`, `ExitStyle`, and `ExitDuration`) are
static fields on `backdrop.HexagonOptions`; wrap `backdrop.Hexagon` in
`ui.DynamicOn` if those structural options change live, and key sibling
backdrops with `.Key(...)` when order changes.

[Implementation](../../ui/backdrop)
