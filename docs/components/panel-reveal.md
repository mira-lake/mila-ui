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
native dividers, `motion.PanelRevealController` exposes the same cadence and
pose through its `Frame()` reader. `shell.Layout` (`x/shell`) uses
`motion.NewPanelReveal` for its navigation and tool sidebar toggles.

Example imports for this page:

```go
import (
	s "github.com/egoist/mygo/style"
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

Choose the layout mode at mount time. Keep `open` in a host signal and call
`open.Set(true)` or `open.Set(false)` to toggle the mounted panel.
Keep the direct flex parent's `Gap` at `0` in `PanelRevealPush` mode so hiding
the closed slot does not introduce a sudden flex gap jump, and paint the panel's
surface, border, radius and shadow inside `body`:

```go
func renderWorkspace(open *ui.Signal[bool], overlay bool) {
	body := func() {
		surface := ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8), s.BorderWidth(0, 0, 0, 1))
		surface.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
			if overlay {
				return s.Of(s.Background(tok.Surface.Overlay), s.BorderColor(tok.Border.Floating), tok.Shadow.Floating.Attr())
			}
			return s.Of(s.Background(tok.Surface.Subtle), s.BorderColor(tok.Border.Hairline))
		}))
		surface.Children(func() {
			ui.Text("Inspector").Style(s.FontWeight(s.Semibold))
		})
	}
	canvas := s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas }))
	if overlay {
		ui.Box().Style(s.Size(s.Fill), s.Overflow(s.Clip)).Children(func() {
			ui.Box().Style(s.Size(s.Fill), canvas)
			motion.PanelReveal(open, motion.PanelRevealOptions{
				Mode: motion.PanelRevealOverlay,
				Edge: motion.PanelEdgeRight,
				Size: 260,
			}, body)
		})
		return
	}
	ui.Row().Style(s.Size(s.Fill), s.Gap(0), s.Align(s.Stretch)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), canvas)
		motion.PanelReveal(open, motion.PanelRevealOptions{
			Mode: motion.PanelRevealPush,
			Edge: motion.PanelEdgeRight,
			Size: 260,
		}, body)
	})
}
```

## Motion and layout contract

If `open` reads a pending `ui.Async`, its first resolved value sets the initial panel position without an entrance animation.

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
    `s.Height(s.Fill)` slot that belongs in a horizontal `ui.Row` (`s.Gap(0)`,
    `s.Align(s.Stretch)`); `PanelEdgeTop` and `PanelEdgeBottom` return a
    `s.Width(s.Fill)` slot that belongs in a vertical `ui.Column` (`s.Gap(0)`,
    `s.Align(s.Stretch)`). Leaving `Size <= 0` measures `body`'s intrinsic
    bounds along the reveal axis: the first cold open from closed settles
    immediately in normal flow to harvest the measurement, and subsequent
    toggles animate using that measured extent (use an explicit `Size` whenever
    `body` relies on `s.Fill` or must animate on its
    first cold open).
  - In `PanelRevealOverlay` mode, `PanelReveal` returns an absolutely positioned,
    clipped `PassThrough(true)` host filling its positioned parent (`ZIndex`
    defaults to `2` when `0`). Chain inset or stacking modifiers (such as
    `s.Top` or `s.ZIndex`) on the returned host element, keep the
    parent bounded (and `s.Overflow(s.Clip)` if rounded corners apply), and paint the
    panel surface, border, radius, and shadow inside `body`. Leaving `Size <= 0`
    sizes the overlay layer to `body`'s intrinsic extent clamped to `100%` of
    the host axis.
- **State retention & inert close**: by default `body` stays mounted while
  closed so local signals, scroll positions, drafts and native undo history
  survive toggles. On the first frame of closing, the panel drops keyboard
  focus, hides descendants from assistive technology, and ignores new pointer
  and scroll input while finishing its glide. Set `UnmountOnClose: true` to
  unmount `body` once closed.
- **Suppression gates**: instance `ReduceMotion`, system `ReduceMotion`,
  disabled ancestors (including late `Disabled(true)` applied after `Children`),
  hidden routes, and hidden or inactive windows settle immediately without
  replaying stale off-window changes upon resume.

## Host-coordinated integration (`PanelRevealController`)

For a custom multi-pane layout, create a controller once with
`motion.NewPanelReveal(host, open, motion.PanelRevealStepOptions{})`.
Keep the host mounted and visible while the panel is closed so the controller
can observe route visibility. Unmounting the owner releases the controller
automatically.

1. **Bind the pose.** Read `ctrl.Frame().Get()` in a reactive property. The
   `motion.PanelRevealFrame` contains `Open`, `Progress`, `Opacity`, `Blur`,
   `Active`, `Visible`, `Closing` and `Edge`. For a push layout, multiply the
   target extent by `Progress`. For an overlay, call `ctrl.ApplyOverlayPose(layer)`
   once to bind the signed translation from `frame.SlidePercent()` at paint time.
2. **Watch ancestor disablement.** Call `ctrl.WatchDisabled(probe)` once on an
   enabled element outside the closing subtree. The observer preserves the
   probe's own drawing callbacks.
3. **Keep the layer mounted.** Call `ctrl.ApplyContent(layer)` once to bind blur,
   opacity and closing behavior. During close, the layer drops focus, ignores
   input and hides its descendants from assistive technology. Bind
   `layer.Hidden(func() bool { return !ctrl.Frame().Get().Visible })` to hide
   the layer after the glide finishes. A resize or divider drag handler can
   call `ctrl.Snap()` to settle immediately without suppressing the next toggle.

[Implementation](../../ui/motion) · [Workbench layout](shell-layout.md)
