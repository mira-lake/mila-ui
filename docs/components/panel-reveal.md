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
use `PanelRevealState` for their A2 (`NavigationClosed`) and C1 (`ToolClosed`)
pane toggles.

Example imports for this page:

```go
import (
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

## Motion contract

- **Timing & curve**: opening runs `220 ms` and closing runs `150 ms` with
  `cubic-bezier(0.22, 1, 0.36, 1)`. Mid-flight reversals scale the remaining
  duration by `sqrt(distance)` (floored at `40 ms`) and blend blur and opacity
  continuously from the current pose.
- **Subtle blur without residual**: opening starts at `3.5 DIP` Gaussian blur
  sigma by default (`DisableBlur` suppresses blur) and clears completely to `0`
  at `72%` progress ahead of settlement. Closing uses a lighter envelope
  (`55%` peak). Settled open and settled closed panels apply zero blur, zero
  opacity grouping, release any temporary offscreen layer bitmap, and schedule
  zero idle frames.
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

[Implementation](../../ui/motion) · [Workbench layout](shell-layout.md)
