# Panel reveal

`motion.PanelReveal` animates collapsible edge panels with a brisk slide, light
cross-blur that sharpens ahead of settlement, and faster closing cadence. It
supports two layout modes across all four physical edges (`PanelEdgeRight`,
`PanelEdgeLeft`, `PanelEdgeTop`, `PanelEdgeBottom`):

- **`PanelRevealPush`** (default) — animates the panel slot's width or height
  in normal flex flow so adjacent workspace panes yield and reclaim space
  smoothly while keeping the panel content laid out at its full target extent
  inside a clipped slot.
- **`PanelRevealOverlay`** — slides the panel persistently from its anchored
  edge over the host container without shifting sibling layout, dimming the
  backdrop, or intercepting pointer and scroll input outside the panel bounds.

For multi-pane shells that compute explicit pane widths alongside draggable
native dividers, `motion.PanelRevealState` shares the same cadence and pose via
`Step` and `PanelRevealFrame`. `split.WorkbenchLayout` and `split.ShellLayout`
use `PanelRevealState` for their navigation and tool sidebar toggles.

Example imports for this page:

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)
```

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `PanelReveal-01` | Panel Reveal | Toggle push-layout and persistent edge overlay panels across all four edges with retained drafts and reduced motion |

## Push and overlay usage

Key each `PanelReveal` call site and retain the `open` flag on host state.
Keep the direct flex parent's `Gap` at `0` in `PanelRevealPush` mode so hiding
the closed slot does not introduce a sudden flex gap jump, and paint the panel's
surface, border, radius and shadow inside `body`:

```go
func renderWorkspace(c *ui.Context, open bool, overlay bool) {
	tok := theme.TokensFor(c.Theme())
	body := func() {
		surface := ui.Column(c).Fill().Padding(12).Gap(8)
		if overlay {
			surface.Background(tok.Surface.Overlay).BorderWidth(0, 0, 0, 1).BorderColor(tok.Border.Floating)
			tok.Shadow.Floating.Apply(surface)
		} else {
			surface.Background(tok.Surface.Subtle).BorderWidth(0, 0, 0, 1).BorderColor(tok.Border.Hairline)
		}
		surface.Children(func() {
			ui.Text(c, "Inspector").FontWeight(600)
		})
	}

	if overlay {
		ui.Box(c).Fill().Clip().Children(func() {
			ui.Box(c.Key("main")).Fill().Background(tok.Surface.Canvas)
			c.Key("inspector")
			motion.PanelReveal(c, open, motion.PanelRevealOptions{
				Mode: motion.PanelRevealOverlay,
				Edge: motion.PanelEdgeRight,
				Size: 260,
			}, body)
		})
		return
	}

	ui.Row(c).Fill().Gap(0).AlignItems(ui.Stretch).Children(func() {
		ui.Box(c.Key("main")).Grow(1).MinWidth(0).FillHeight().Background(tok.Surface.Canvas)
		c.Key("inspector")
		motion.PanelReveal(c, open, motion.PanelRevealOptions{
			Mode: motion.PanelRevealPush,
			Edge: motion.PanelEdgeRight,
			Size: 260,
		}, body)
	})
}
```

## Motion and layout contract

- **Initial mount and `body == nil`**: Initial mounts settle quietly at the
  requested `open` state (including `open: true`) with `Active: false` and zero
  entrance motion. Passing `body == nil` is safe in both push and overlay modes.
- **Timing & curve**: `OpenDuration` defaults to `220 ms` and `CloseDuration`
  defaults to `150 ms` (when `<= 0`), both using
  `cubic-bezier(0.22, 1, 0.36, 1)`. Mid-flight reversals scale the remaining
  duration by `sqrt(distance)` (floored at `40 ms`, or the base duration if
  shorter) and blend blur and opacity continuously from the current pose.
- **Subtle blur without residual**: `Blur` overrides peak Gaussian blur sigma
  in DIPs (non-positive or non-finite values default to `3.5 DIP`, positive
  values clamp to `24 DIP`, and `DisableBlur: true` forces `0` blur). Blur
  clears completely to `0` at `72%` progress ahead of open settlement, while
  closing uses a lighter envelope (`55%` peak). Settled open and settled closed
  panels apply zero blur, zero opacity grouping, release any temporary offscreen
  layer bitmap, and schedule zero idle frames.
- **Sizing (`Size`) and parent container preconditions**:
  - In `PanelRevealPush` mode, `PanelEdgeLeft` and `PanelEdgeRight` return a
    `FillHeight()` slot that belongs in a horizontal `ui.Row` (`Gap(0)`,
    `AlignItems(ui.Stretch)`); `PanelEdgeTop` and `PanelEdgeBottom` return a
    `FillWidth()` slot that belongs in a vertical `ui.Column` (`Gap(0)`,
    `AlignItems(ui.Stretch)`). Leaving `Size <= 0` measures `body`'s intrinsic
    bounds along the reveal axis: the first cold open from closed settles
    immediately in normal flow to harvest the measurement, and subsequent
    toggles animate using that measured extent (use an explicit `Size` whenever
    `body` relies on `Fill`/`FillWidth`/`FillHeight` or must animate on its
    first cold open).
  - In `PanelRevealOverlay` mode, `PanelReveal` returns an `Absolute()`
    `PassThrough().Clip()` host filling its positioned parent (`ZIndex`
    defaults to `2` when `0`). Chain inset or stacking modifiers (such as
    `.Top(...)` or `.ZIndex(...)`) on the returned host element, keep the
    parent bounded (and `.Clip()` if rounded corners apply), and paint the
    panel surface, border, radius, and shadow inside `body`. Leaving `Size <= 0`
    sizes the overlay layer to `body`'s intrinsic extent clamped to `100%` of
    the host axis.
- **State retention & inert close**: by default `body` stays mounted while
  closed so `ui.Local` values, scroll positions, drafts and native undo history
  survive toggles. On the first frame of closing, the panel drops keyboard
  focus, hides descendants from assistive technology, and ignores new pointer
  and scroll input while finishing its glide. Set `UnmountOnClose: true` to
  unmount `body` once closed.
- **Suppression gates**: instance `ReduceMotion`, system `ReduceMotion`,
  disabled ancestors (including late `Disabled(true)` applied after `Children`),
  hidden routes, and hidden or inactive windows settle immediately without
  replaying stale off-window changes upon resume.

## Host-coordinated integration (`PanelRevealState`)

Custom multi-pane hosts can share the same reveal timing, blur, and cleanup
semantics without `PanelReveal` by retaining a `motion.PanelRevealState` in
`ui.Local` on a stable visible host element (no `Close()` needed):

1. **`state.Step(c, host, key, open, stepOpts) PanelRevealFrame`** — advances
   the reveal channel `key` on `host` (which must stay mounted while closed so
   `host.InView()` reflects route visibility) and returns the pose for this
   build (`Open`, `Progress`, `Opacity`, `Blur`, `Active`, `Visible`,
   `Closing`, `Edge`).
2. **`frame.NeedsDisabledWatch()` + `state.WatchDisabled(c, probe)`** — while
   `NeedsDisabledWatch()` is true (animating or recovering from a late-disabled
   ancestor), mount a tiny `PassThrough().IgnoreInput(true).AccessHidden(true)`
   probe outside any self-disabled closing subtree and pass it to
   `WatchDisabled`.
3. **Three-branch rendering on the same keyed panel layer**:
   - **Visible (`frame.Visible`)**: size push panes from `frame.Progress` or
     translate overlay layers via `dx, dy := frame.SlidePercent()` (signed
     percentages in `[-100, 100]`, `(0, 0)` when settled open) passed to
     `Element.TranslatePercent`, then call `frame.ApplyContent(layer)` to apply
     `Opacity`, `Blur`, and closing inertness (`Disabled(true).DimDisabled(false).
     IgnoreInput(true).AccessHidden(true)` without attaching `Draw` callbacks;
     zero-overhead no-op when settled open).
   - **Closed awaiting layer flush (`!frame.Visible && frame.NeedsLayerFlush()`)**:
     keep the **same keyed layer** mounted as a paintable, effect-free `1×1`
     pass-through/inert box (with the retained body content itself marked
     `Hidden(true)`) and call `frame.MarkLayerFlushed()` inside that layer's
     `Draw` callback so MyGo actually paints the layer effect-free and releases
     its offscreen blur/opacity bitmap.
   - **Settled closed (`!frame.Visible && !frame.NeedsLayerFlush()`)**: mark
     the keyed layer `Hidden(true)` (along with inert flags).

[Implementation](../../ui/motion) · [Workbench layout](shell-layout.md)
