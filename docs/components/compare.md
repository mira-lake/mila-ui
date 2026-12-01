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
	Radius:      theme.TokensOf(c).Radius.Panel,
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
	Radius:      theme.TokensOf(c).Radius.Panel,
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
	Radius: theme.TokensOf(c).Radius.Panel,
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
  in `[0, 1]` (`0` shows only `after`, `1` shows only `before`). Out-of-range
  values clamp to `0` or `1`, and `NaN` renders as `0.5`, without mutating
  `*position` until the user edits it. A `nil` pointer falls back to local state
  initialized at `0.5` and still fires `OnChange` and `OnCommit` on user edits.
- **External writes, pointer rebinds, and disabled/hidden cuts**:
  - **Pointer rebind**: switching `position` to a different `*float64` pointer
    (or switching between `nil` and non-`nil`) clears uncommitted drag state,
    rotates control identity to release native pointer capture, and jumps
    immediately to the new source without gliding, leaving the previous
    pointer's last written preview value untouched.
  - **External host write**: modifying `*position` externally between builds
    supersedes any active drag (rotating control identity and clearing
    uncommitted state) and glides smoothly to the new value (or jumps under
    `ReduceMotion`, disabled, or hidden state).
  - **Disabled or hidden cut**: `Options.Disabled`, disabled ancestors, hidden
    routes, or hidden windows terminate active drags, settle immediately, and
    restore `*position` to the drag origin only if an uncommitted drag preview
    is still active and has not been externally overwritten by the host.
- **Write and callback timing (`OnChange` / `OnCommit`)**:
  - **Pointer and gesture path**: drag updates, slow-drag release, flick
    release, `SurfaceDrag` click-glides, handle double-click resets to `0.5`,
    and `PressCanceled` reverts all commit via tree-end `OnChange` so a late
    ancestor `Disabled(true)` vetoes them. During a drag past the 2.5 DIP
    threshold, `*position` writes and `OnChange` fires only when the clamped
    value changes. Releasing a slow drag fires `OnCommit` once if the value
    moved from the drag origin (without another `OnChange`). On a flick
    release, `*position` writes the target edge (`0` or `1`) and fires
    `OnChange` only if the target differs from `*position`, while `OnCommit`
    fires if the target differs from the drag origin—so either callback can
    fire without the other (while the visual divider glides with inertia). On a
    click-glide or double-click reset to `0.5`, `*position` writes the target
    and fires `OnChange` then `OnCommit` when the value changes. On
    `PressCanceled`, `*position` reverts to the drag origin and fires
    `OnChange` (never `OnCommit`) only when reverting actually changes
    `*position`.
  - **Keyboard shortcut path**: arrow keys, `Shift` + arrow,
    `PageUp`/`PageDown`, `Home`, and `End` write `*position` directly inside
    the shortcut callback and fire `OnChange` followed by `OnCommit` (before
    the visual glide settles) whenever the value changes.
- **Dual-viewport layout and `nil` safety**: Both `before` and `after` callbacks
  may be `nil`. Non-nil callbacks run on every frame inside absolutely
  positioned full-size layers so child scroll offsets and local state survive
  across drags and wipes; callbacks must not start side effects while building.
  Because both layers are absolutely positioned, callers must give the returned
  root element an explicit height (`Height`, `Size`, `Fill`, or `Grow`) or it
  will collapse to zero height. At `0` or `1`, the occluded pane is marked
  invisible (zero painting, pointer, focus or assistive exposure) while the
  active pane renders unclipped.
- **Drag modes**: `compare.SurfaceDrag` (default) lets pointer presses anywhere
  on the frame drag or click-glide the divider while disabling child pointer and
  keyboard input. `compare.HandleOnly` confines pointer hit-testing to the
  divider band (and a centered vertical edge band when docked with `EdgePeek`),
  leaving exposed controls in both panes interactive.
- **Flick, click and keyboard (`Step`)**: Slow drags stop precisely where
  released. Fast releases glide with critically damped inertia to `0` or `1`
  unless `DisableFlick` is set. Double-clicking the handle glides back to `0.5`.
  Focusing the slider supports `ArrowLeft`/`ArrowRight` (mirrored in RTL),
  `ArrowUp`/`ArrowDown` by `Options.Step` (defaults to `0.05` when `<= 0`, `> 1`,
  or non-finite), `Shift` + arrow and `PageUp`/`PageDown` by the coarse step
  `min(1.0, max(fine*3, 0.15))`, and `Home`/`End`.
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
  dual-contrast hairline across stationary viewports using a zero-bounce spring
  whose period is `WipeOptions.Duration` (defaulting to `theme.DurationRelease`
  when `<= 0`), reversing smoothly from its current position if toggled
  mid-flight. The hairline is painted in `DrawOver` with no input-blocking
  overlay, so each viewport's exposed clipped region stays interactive during
  the sweep while the resting inactive pane is marked invisible.
- **Disabled and reduced motion**: `Options.Disabled`, disabled ancestors,
  hidden routes, and hidden windows apply the cut behavior above, while
  `PressCanceled` reverts uncommitted drags as described above. Both `Compare`
  and `Wipe` converge `ReduceMotion` with the window's system preference.

[Implementation](../../ui/compare)
