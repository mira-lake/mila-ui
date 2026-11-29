# Viewport comparison and curtain wipe

`ui/compare` stacks two aligned full-size horizontal viewports without squeezing
either layout. Use `compare.Compare` for interactive before/after comparison
with drag, flick-to-edge inertia and keyboard stepping, and use `compare.Wipe`
for programmatic button-driven curtain sweeps between two live viewports.

Example imports for this page:

```go
import (
	"github.com/mira-lake/mila-ui/ui/compare"
	"github.com/mira-lake/mila-ui/ui/theme"
)
```

```go
// Caller retains Position in [0, 1]; 0 reveals only after and 1 reveals only before.
c.Key("scene-compare")
compare.Compare(c, &model.Position, compare.Options{
	Label:       "Scene comparison",
	BeforeLabel: "Wireframe",
	AfterLabel:  "Rendered",
	Radius:      theme.RadiusPanel,
}, func() {
	wireframeView(c)
}, func() {
	renderedView(c)
}).Height(300)
```

For two live interactive viewports (such as a structured card view and a console
view), switch `Interaction` to `compare.HandleOnly` so only the divider rail
takes pointer drags while controls in both exposed regions stay clickable and
scrollable:

```go
c.Key("workspace-compare")
compare.Compare(c, &model.Split, compare.Options{
	Label:       "Workspace comparison",
	Interaction: compare.HandleOnly,
	Edge:        compare.EdgePeek,
	Radius:      theme.RadiusPanel,
}, func() {
	structuredView(c)
}, func() {
	consoleView(c)
}).Height(320)
```

For one-click programmatic switching with no resting handle or edge chrome, use
`compare.Wipe`:

```go
c.Key("workspace-wipe")
compare.Wipe(c, model.ActivePane, compare.WipeOptions{
	Radius: theme.RadiusPanel,
}, func() {
	structuredView(c)
}, func() {
	consoleView(c)
}).Height(320)
```

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `Compare-01` | Comparison Slider | Surface-wide drag, flick-to-edge inertia, corner labels, radius and edge presets |
| `Compare-02` | Interactive Dual Viewport | `HandleOnly` pass-through across two clickable, scrollable live viewports |
| `Compare-03` | Curtain Wipe Transition | Button-driven pure-hairline sweep between stationary viewports with mid-flight reversal |

## Interaction and state contract

- **Caller-owned position (`Compare`)**: `position` is a caller-owned `*float64`
  in `[0, 1]` (`0` shows only `after`, `1` shows only `before`). Non-finite or
  out-of-range values are clamped for rendering without mutating `*position`
  until the user edits it. A `nil` pointer falls back to local state at `0.5`.
- **Dual-viewport clipping**: Both `before` and `after` callbacks run on every
  frame so child scroll offsets and local state survive across drags and wipes;
  callbacks must not start side effects while building. At `0` or `1`, the
  occluded pane is marked invisible (zero painting, pointer, focus or assistive
  exposure) while the active pane renders unclipped.
- **Drag modes**: `compare.SurfaceDrag` (default) lets pointer presses anywhere
  on the frame drag or click-glide the divider while disabling child pointer and
  keyboard input. `compare.HandleOnly` confines pointer hit-testing to the
  divider band (and a centered vertical edge band when docked with `EdgePeek`),
  leaving exposed controls in both panes interactive.
- **Flick, click and keyboard**: Slow drags stop precisely where released. Fast
  releases glide with critically damped inertia to `0` or `1` unless
  `DisableFlick` is set. Double-clicking the handle glides back to `0.5`.
  Focusing the slider supports `ArrowLeft`/`ArrowRight` (mirrored in RTL),
  `ArrowUp`/`ArrowDown`, `Shift` + arrow and `PageUp`/`PageDown` coarse steps,
  and `Home`/`End`.
- **Edge resting**: `compare.EdgePeek` (default) collapses the divider into a
  compact centered edge tab at `0` and `1` so edge scrollbars and corner buttons
  stay unobstructed. `compare.EdgeHide` fades the divider and handle out at `0`
  and `1`; in `HandleOnly` mode it also passes all edge input through until host
  controls move the position back.
- **Corner labels**: Non-empty `BeforeLabel` and `AfterLabel` strings render
  input-transparent corner badges that fade smoothly away before the divider
  reaches them.
- **Curtain wipe (`Wipe`)**: Initial mounts settle immediately without motion.
  Switching between `compare.Before` and `compare.After` sweeps a pure
  dual-contrast hairline across stationary viewports and reverses smoothly from
  its current position if toggled mid-flight.
- **Safety and reduced motion**: Pointer rebinds, `PressCanceled`, disabled
  ancestors, hidden routes and hidden windows terminate active drags and settle
  immediately. Both `Compare` and `Wipe` converge `ReduceMotion` with the
  window's system preference.

[Implementation](../../ui/compare)
