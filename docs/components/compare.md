# Viewport comparison and curtain wipe

`ui/compare` stacks two aligned full-size horizontal viewports without squeezing
either layout. Use `compare.Compare` for interactive before/after comparison
with drag, flick-to-edge inertia and keyboard stepping, and use `compare.Wipe`
for programmatic button-driven curtain sweeps between two live viewports.

Initialize the divider with `ui.NewSignal(0.5)`. Pass the signal and two
viewport builders to the comparison when mounting the view.

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/compare"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)
```

```go
func sceneComparison(position *ui.Signal[float64], wireframeView, renderedView func()) {
	tok := theme.TokensOf()
	compare.Compare(position, compare.Options{
		Label:       prop.Str("Scene comparison"),
		BeforeLabel: prop.Str("Wireframe"),
		AfterLabel:  prop.Str("Rendered"),
		Radius:      tok.Peek().Radius.Panel,
	}, wireframeView, renderedView).Style(s.Height(300))
}
```

For two live interactive viewports (such as a structured card view and a console
view), switch `Interaction` to `compare.HandleOnly` so only the divider rail
takes pointer drags while controls in both exposed regions stay clickable and
scrollable:

```go
func workspaceComparison(split *ui.Signal[float64], structuredView, consoleView func()) {
	tok := theme.TokensOf()
	compare.Compare(split, compare.Options{
		Label:       prop.Str("Workspace comparison"),
		Interaction: compare.HandleOnly,
		Edge:        compare.EdgePeek,
		Radius:      tok.Peek().Radius.Panel,
	}, structuredView, consoleView).Style(s.Height(320))
}
```

For one-click programmatic switching with no resting handle or edge chrome, use
`compare.Wipe`. Initialize `activePane` with `ui.NewSignal(compare.Before)`
and call `activePane.Set(compare.After)` in the button handler.

```go
func workspaceWipe(activePane *ui.Signal[compare.Pane], structuredView, consoleView func()) {
	tok := theme.TokensOf()
	compare.Wipe(activePane.Get, compare.WipeOptions{
		Radius: tok.Peek().Radius.Panel,
	}, structuredView, consoleView).Style(s.Height(320))
}
```

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `Compare-01` | Comparison Slider | Surface-wide drag, flick-to-edge inertia, corner labels, radius and edge presets |
| `Compare-02` | Interactive Dual Viewport | `HandleOnly` pass-through across two clickable, scrollable live viewports |
| `Compare-03` | Curtain Wipe Transition | Button-driven pure-hairline sweep between stationary viewports with mid-flight reversal |

## Interaction and state contract

A `Wipe` pane getter can read a pending `ui.Async`. The first resolved pane replaces the initial selection if it differs.

- **Caller-owned position (`Compare`)**. Pass a `*ui.Signal[float64]` in
  `[0, 1]`. At `0` only `after` is visible and at `1` only `before` is visible.
  Out-of-range values clamp to the nearest edge and `NaN` renders as `0.5`.
  The signal retains the original value until edited. A nil signal uses local
  state initialized at `0.5` and still supports `OnChange` and `OnCommit`.
- **External writes, rebinding and interrupted drags**.
  - **Rebinding**. Wrap `Compare` in `ui.DynamicOn` to switch between distinct
    position signals cleanly; unmounting cancels any active drag and rolls back
    an uncommitted preview on the old signal unless the host has overwritten it.
  - **External writes**. Calling `position.Set` with a new value supersedes an
    active drag and glides to that value. Reduced motion, disabled controls
    and hidden views settle immediately.
  - **Disabled or hidden views**. Chaining `.Disabled(...)`, disabled ancestors,
    hidden routes and hidden windows terminate active drags. Only a pending
    preview still owned by the drag can revert to the origin.
- **Write and callback timing (`OnChange` / `OnCommit`)**. The control checks
  the current binding and disabled state before applying pointer edits. It
  writes the signal before invoking callbacks.
  - **Pointer and gesture input**. Past the 2.5 DIP drag threshold, each
    change in clamped position fires `OnChange`. A slow release commits once
    if the divider moved from the origin. A flick targets an edge. It fires
    `OnChange` if the target differs from the preview and `OnCommit` if the
    target differs from the origin. Either callback can fire alone. A surface
    click or a double-click reset to `0.5` fires both in that order when the
    value changes. Pointer cancellation that reverts a changed preview fires
    `OnChange` without `OnCommit`.
  - **Keyboard input**. Arrow keys, Shift + arrow, PageUp, PageDown, Home and
    End write the signal and fire `OnChange` followed by `OnCommit` when the
    value changes, before the visual glide settles.
- **Dual-viewport layout and nil safety**. Both viewport builders may be nil.
  Each supplied builder runs once in an absolutely positioned full-size layer.
  Bind live content to signals so scroll offsets and local state survive drags
  and wipes. Give the root a height with `s.Height`, `s.Size`, `s.Height(s.Fill)`
  or `s.Grow` in a bounded column. At either endpoint the occluded pane retains
  its layout but stops painting, taking input or exposing accessible content.
  The active pane renders unclipped. At intermediate split positions (or mid-sweep
  in `Wipe`), visual clipping does not exclude occluded child buttons from Tab
  focus; keep destructive or commit buttons outside the split or bind their
  `.Disabled(...)` state to the split position.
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
  mid-flight. A passive overlay paints the hairline. Both exposed regions
  stay interactive during the sweep. At rest the inactive pane is invisible.
- **Disabled and reduced motion**: Chaining `.Disabled(...)`, disabled ancestors,
  hidden routes, and hidden windows interrupt drags as described above. Both
  `Compare` and `Wipe` honor reduced motion (`theme.WithReducedMotion`,
  `motion.Adopt`, and the system preference). A flick commits the same edge
  under reduced motion and reaches it immediately.

[Implementation](../../ui/compare)
